package auth

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"salesmonitor/backend/internal/config"
	"salesmonitor/backend/internal/database/connection"
	"salesmonitor/backend/internal/database/migrations"
	apperrors "salesmonitor/backend/internal/domain/errors"
	"salesmonitor/backend/internal/domain/models"
	"salesmonitor/backend/internal/domain/validation"
	"salesmonitor/backend/internal/security"
)

const (
	maxFailedLogins = 5
	lockoutDuration = 15 * time.Minute
)

// SecretStore abstracts OS credential storage (Windows Credential Manager in production).
type SecretStore interface {
	SaveSecret(scope, username, secret string) error
	ReadSecret(scope string) (string, bool, error)
	DeleteSecret(scope string) error
}

// OpenWorkspaceInput collects parameters for unlocking or provisioning a SQLCipher workspace.
type OpenWorkspaceInput struct {
	CompanyCode          string `json:"company_code"`
	DBPassphrase         string `json:"db_passphrase"`
	UseSavedPassphrase   bool   `json:"use_saved_passphrase"`
	RememberInCredMan    bool   `json:"remember_in_credman"`
	AdminUsername        string `json:"admin_username,omitempty"`
	AdminDisplayName     string `json:"admin_display_name,omitempty"`
	AdminPassword        string `json:"admin_password,omitempty"`
}

// OpenWorkspaceResult describes workspace initialization state after unlocking SQLCipher.
type OpenWorkspaceResult struct {
	CompanyCode   string              `json:"company_code"`
	DatabasePath  string              `json:"database_path"`
	SchemaVersion int                 `json:"schema_version"`
	CipherVersion string              `json:"cipher_version"`
	JournalMode   string              `json:"journal_mode"`
	NeedsSetup    bool                `json:"needs_setup"`
	Session       *models.SessionInfo `json:"session,omitempty"`
}

// CreateUserInput carries parameters for provisioning a new workspace user account.
type CreateUserInput struct {
	Username    string      `json:"username"`
	DisplayName string      `json:"display_name"`
	Password    string      `json:"password"`
	Role        models.Role `json:"role"`
}

// Service owns workspace unlock, Argon2id user authentication, and backend RBAC enforcement.
type Service struct {
	mu           sync.RWMutex
	paths        config.Paths
	dbMgr        *connection.Manager
	secrets      SecretStore
	session      *models.SessionInfo
	activeDBKey  string
	companyCode  string
	databasePath string
	schemaVer    int
}

// NewService constructs the authentication and workspace lifecycle service.
func NewService(paths config.Paths, dbMgr *connection.Manager, secrets SecretStore) *Service {
	return &Service{
		paths:   paths,
		dbMgr:   dbMgr,
		secrets: secrets,
	}
}

// ListWorkspaces discovers local encrypted company_<CODE>.db databases.
func (s *Service) ListWorkspaces() ([]models.WorkspaceSummary, error) {
	if err := os.MkdirAll(s.paths.DatabaseDir, 0o700); err != nil {
		return nil, apperrors.Wrap(apperrors.CodeInternal, "failed to inspect databases directory", err)
	}
	entries, err := os.ReadDir(s.paths.DatabaseDir)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeInternal, "failed to read databases directory", err)
	}

	var out []models.WorkspaceSummary
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if !strings.HasPrefix(name, "company_") || !strings.HasSuffix(name, ".db") {
			continue
		}
		code := strings.TrimSuffix(strings.TrimPrefix(name, "company_"), ".db")
		info, statErr := e.Info()
		if statErr != nil {
			continue
		}
		hasSaved := false
		if s.secrets != nil {
			_, ok, _ := s.secrets.ReadSecret("workspace/" + code)
			hasSaved = ok
		}
		out = append(out, models.WorkspaceSummary{
			CompanyCode: code,
			FileName:    name,
			SizeBytes:   info.Size(),
			ModifiedAt:  info.ModTime().UTC().Format(time.RFC3339),
			HasSavedKey: hasSaved,
		})
	}
	return out, nil
}

// OpenWorkspace unlocks or initializes an encrypted company SQLCipher database, executes migrations,
// and optionally bootstraps the initial Admin user on brand-new workspaces.
func (s *Service) OpenWorkspace(ctx context.Context, in OpenWorkspaceInput) (*OpenWorkspaceResult, error) {
	code, err := validation.NormalizeCompanyCode(in.CompanyCode)
	if err != nil {
		return nil, err
	}

	passphrase := in.DBPassphrase
	if in.UseSavedPassphrase && passphrase == "" && s.secrets != nil {
		saved, found, err := s.secrets.ReadSecret("workspace/" + code)
		if err != nil {
			return nil, err
		}
		if !found || saved == "" {
			return nil, apperrors.New(apperrors.CodeNotFound, "no saved workspace key found in Windows Credential Manager")
		}
		passphrase = saved
	}
	if len(passphrase) < 8 {
		return nil, apperrors.New(apperrors.CodeValidation, "database passphrase must be at least 8 characters")
	}

	for _, dir := range []string{s.paths.BaseDir, s.paths.DatabaseDir, s.paths.BackupDir, s.paths.SnapshotDir, s.paths.LogDir, s.paths.ExportDir} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return nil, apperrors.Wrap(apperrors.CodeInternal, "failed to create application directory", err)
		}
	}

	dbPath := filepath.Join(s.paths.DatabaseDir, fmt.Sprintf("company_%s.db", code))
	_, statErr := os.Stat(dbPath)
	isNew := os.IsNotExist(statErr)

	handle, err := connection.OpenEncrypted(ctx, connection.OpenOptions{
		Path:         dbPath,
		Passphrase:   passphrase,
		CreateIfMiss: true,
		TestWALMode:  true,
	})
	if err != nil {
		return nil, err
	}
	handle.CompanyCode = code

	migStatus, err := migrations.Run(ctx, handle.DB, dbPath, s.paths.SnapshotDir, code, passphrase, config.AppVersion)
	if err != nil {
		_ = handle.DB.Close()
		return nil, err
	}

	var userCount int
	if err := handle.DB.QueryRowContext(ctx, "SELECT count(*) FROM users;").Scan(&userCount); err != nil {
		_ = handle.DB.Close()
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed to query workspace users", err)
	}

	var autoSession *models.SessionInfo
	if userCount == 0 && strings.TrimSpace(in.AdminUsername) != "" {
		sess, err := s.bootstrapAdmin(ctx, handle.DB, code, dbPath, migStatus.CurrentVersion, in)
		if err != nil {
			_ = handle.DB.Close()
			if isNew {
				_ = os.Remove(dbPath)
				_ = os.Remove(dbPath + "-wal")
				_ = os.Remove(dbPath + "-shm")
			}
			return nil, err
		}
		autoSession = sess
		userCount = 1
	}

	if in.RememberInCredMan && s.secrets != nil {
		if err := s.secrets.SaveSecret("workspace/"+code, "sqlcipher-key", passphrase); err != nil {
			_ = handle.DB.Close()
			return nil, err
		}
	}

	if err := s.dbMgr.SetActive(handle); err != nil {
		return nil, err
	}

	s.mu.Lock()
	s.companyCode = code
	s.databasePath = dbPath
	s.schemaVer = migStatus.CurrentVersion
	s.activeDBKey = passphrase
	s.session = autoSession
	s.mu.Unlock()

	return &OpenWorkspaceResult{
		CompanyCode:   code,
		DatabasePath:  dbPath,
		SchemaVersion: migStatus.CurrentVersion,
		CipherVersion: handle.CipherVer,
		JournalMode:   handle.JournalMode,
		NeedsSetup:    userCount == 0,
		Session:       autoSession,
	}, nil
}

// SetupInitialAdmin creates the first Admin user when an encrypted workspace has zero users.
func (s *Service) SetupInitialAdmin(ctx context.Context, username, displayName, password string) (*models.SessionInfo, error) {
	handle, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}

	var userCount int
	if err := handle.DB.QueryRowContext(ctx, "SELECT count(*) FROM users;").Scan(&userCount); err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed to verify initial setup state", err)
	}
	if userCount > 0 {
		return nil, apperrors.New(apperrors.CodeConflict, "workspace already has user accounts configured")
	}

	s.mu.RLock()
	code := s.companyCode
	dbPath := s.databasePath
	schemaVer := s.schemaVer
	s.mu.RUnlock()

	sess, err := s.bootstrapAdmin(ctx, handle.DB, code, dbPath, schemaVer, OpenWorkspaceInput{
		AdminUsername:    username,
		AdminDisplayName: displayName,
		AdminPassword:    password,
	})
	if err != nil {
		return nil, err
	}

	s.mu.Lock()
	s.session = sess
	s.mu.Unlock()
	return sess, nil
}

func (s *Service) bootstrapAdmin(
	ctx context.Context,
	db *sql.DB,
	companyCode, dbPath string,
	schemaVer int,
	in OpenWorkspaceInput,
) (*models.SessionInfo, error) {
	uname := strings.ToLower(strings.TrimSpace(in.AdminUsername))
	if len(uname) < 3 {
		return nil, apperrors.New(apperrors.CodeValidation, "admin username must be at least 3 characters")
	}
	dname := strings.TrimSpace(in.AdminDisplayName)
	if dname == "" {
		dname = uname
	}
	hash, err := security.HashPassword(in.AdminPassword)
	if err != nil {
		return nil, err
	}

	res, err := db.ExecContext(ctx, `
		INSERT INTO users (username, display_name, password_hash, role, is_active, last_login_at)
		VALUES (?, ?, ?, 'Admin', 1, datetime('now'));
	`, uname, dname, hash)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed to create initial admin user", err)
	}
	uid, _ := res.LastInsertId()

	_, _ = db.ExecContext(ctx, `
		INSERT INTO audit_log (actor_user_id, actor_username, user_action, table_name, record_id, new_value)
		VALUES (?, ?, 'ADMIN_BOOTSTRAP', 'users', ?, ?);
	`, uid, uname, fmt.Sprintf("%d", uid), "Initial Admin account created")

	return &models.SessionInfo{
		Authenticated: true,
		UserID:        uid,
		Username:      uname,
		DisplayName:   dname,
		Role:          models.RoleAdmin,
		CompanyCode:   companyCode,
		DatabasePath:  dbPath,
		SchemaVersion: schemaVer,
	}, nil
}

// Login authenticates a user against the active workspace's Argon2id password hash and establishes a backend session.
func (s *Service) Login(ctx context.Context, username, password string) (*models.SessionInfo, error) {
	handle, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	uname := strings.ToLower(strings.TrimSpace(username))
	if uname == "" || password == "" {
		return nil, apperrors.New(apperrors.CodeValidation, "username and password are required")
	}

	var (
		uid          int64
		displayName  string
		passwordHash string
		roleStr      string
		isActive     int
		failedCount  int
		lockedUntil  sql.NullString
	)
	err = handle.DB.QueryRowContext(ctx, `
		SELECT id, display_name, password_hash, role, is_active, failed_attempts, locked_until
		FROM users WHERE username = ?;
	`, uname).Scan(&uid, &displayName, &passwordHash, &roleStr, &isActive, &failedCount, &lockedUntil)
	if err == sql.ErrNoRows {
		return nil, apperrors.New(apperrors.CodeInvalidCredentials, "invalid username or password")
	}
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed to load user record", err)
	}
	if isActive != 1 {
		return nil, apperrors.New(apperrors.CodeForbidden, "user account is disabled")
	}
	if lockedUntil.Valid && lockedUntil.String != "" {
		if until, parseErr := time.Parse(time.RFC3339, lockedUntil.String); parseErr == nil && time.Now().UTC().Before(until) {
			return nil, apperrors.New(apperrors.CodeAccountLocked, "account is temporarily locked due to repeated failed attempts")
		}
	}

	ok, err := security.VerifyPassword(password, passwordHash)
	if err != nil {
		return nil, err
	}
	if !ok {
		newFails := failedCount + 1
		var lockStr *string
		if newFails >= maxFailedLogins {
			t := time.Now().UTC().Add(lockoutDuration).Format(time.RFC3339)
			lockStr = &t
		}
		_, _ = handle.DB.ExecContext(ctx, `
			UPDATE users SET failed_attempts = ?, locked_until = ?, updated_at = datetime('now') WHERE id = ?;
		`, newFails, lockStr, uid)
		return nil, apperrors.New(apperrors.CodeInvalidCredentials, "invalid username or password")
	}

	_, _ = handle.DB.ExecContext(ctx, `
		UPDATE users SET failed_attempts = 0, locked_until = NULL, last_login_at = datetime('now'), updated_at = datetime('now')
		WHERE id = ?;
	`, uid)
	_, _ = handle.DB.ExecContext(ctx, `
		INSERT INTO audit_log (actor_user_id, actor_username, user_action, table_name, record_id, new_value)
		VALUES (?, ?, 'USER_LOGIN', 'users', ?, 'Desktop session authenticated');
	`, uid, uname, fmt.Sprintf("%d", uid))

	s.mu.Lock()
	sess := &models.SessionInfo{
		Authenticated: true,
		UserID:        uid,
		Username:      uname,
		DisplayName:   displayName,
		Role:          models.Role(roleStr),
		CompanyCode:   s.companyCode,
		DatabasePath:  s.databasePath,
		SchemaVersion: s.schemaVer,
	}
	s.session = sess
	s.mu.Unlock()
	return sess, nil
}

// CurrentSession returns the active authenticated session or nil if unauthenticated.
func (s *Service) CurrentSession() *models.SessionInfo {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.session == nil {
		return nil
	}
	cp := *s.session
	return &cp
}

// ActivePassphrase returns the in-memory SQLCipher passphrase for internal backup/restore verification.
func (s *Service) ActivePassphrase() (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.activeDBKey == "" {
		return "", apperrors.New(apperrors.CodeAuthRequired, "workspace is not unlocked")
	}
	return s.activeDBKey, nil
}

// RequireRole validates that a session is active and possesses one of the permitted roles.
func (s *Service) RequireRole(allowed ...models.Role) (*models.SessionInfo, error) {
	sess := s.CurrentSession()
	if sess == nil || !sess.Authenticated {
		return nil, apperrors.New(apperrors.CodeAuthRequired, "authentication required")
	}
	if len(allowed) == 0 {
		return sess, nil
	}
	for _, r := range allowed {
		if sess.Role == r {
			return sess, nil
		}
	}
	return nil, apperrors.New(apperrors.CodeForbidden, fmt.Sprintf("role %s is not authorized for this operation", sess.Role))
}

// CreateUser provisions a new workspace user (Admin role required).
func (s *Service) CreateUser(ctx context.Context, in CreateUserInput) (*models.User, error) {
	actor, err := s.RequireRole(models.RoleAdmin)
	if err != nil {
		return nil, err
	}
	handle, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	uname := strings.ToLower(strings.TrimSpace(in.Username))
	if len(uname) < 3 {
		return nil, apperrors.New(apperrors.CodeValidation, "username must be at least 3 characters")
	}
	dname := strings.TrimSpace(in.DisplayName)
	if dname == "" {
		dname = uname
	}
	switch in.Role {
	case models.RoleAdmin, models.RoleAccountant, models.RoleAuditor, models.RoleViewer:
	default:
		return nil, apperrors.New(apperrors.CodeValidation, "invalid role")
	}

	hash, err := security.HashPassword(in.Password)
	if err != nil {
		return nil, err
	}
	res, err := handle.DB.ExecContext(ctx, `
		INSERT INTO users (username, display_name, password_hash, role, is_active)
		VALUES (?, ?, ?, ?, 1);
	`, uname, dname, hash, string(in.Role))
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeConflict, "failed to create user (username may already exist)", err)
	}
	uid, _ := res.LastInsertId()

	_, _ = handle.DB.ExecContext(ctx, `
		INSERT INTO audit_log (actor_user_id, actor_username, user_action, table_name, record_id, new_value)
		VALUES (?, ?, 'USER_CREATED', 'users', ?, ?);
	`, actor.UserID, actor.Username, fmt.Sprintf("%d", uid), fmt.Sprintf("username=%s role=%s", uname, in.Role))

	return &models.User{
		ID:          uid,
		Username:    uname,
		DisplayName: dname,
		Role:        in.Role,
		IsActive:    true,
		CreatedAt:   time.Now().UTC().Format(time.RFC3339),
	}, nil
}

// ListUsers returns all users in the current workspace (Admin role required).
func (s *Service) ListUsers(ctx context.Context) ([]models.User, error) {
	if _, err := s.RequireRole(models.RoleAdmin); err != nil {
		return nil, err
	}
	handle, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	rows, err := handle.DB.QueryContext(ctx, `
		SELECT id, username, display_name, role, is_active, failed_attempts, locked_until, last_login_at, created_at
		FROM users ORDER BY id ASC;
	`)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed to list users", err)
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var u models.User
		var roleStr string
		var activeInt int
		var locked, lastLogin sql.NullString
		if err := rows.Scan(&u.ID, &u.Username, &u.DisplayName, &roleStr, &activeInt, &u.FailedAttempts, &locked, &lastLogin, &u.CreatedAt); err != nil {
			return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed to scan user row", err)
		}
		u.Role = models.Role(roleStr)
		u.IsActive = activeInt == 1
		if locked.Valid {
			u.LockedUntil = &locked.String
		}
		if lastLogin.Valid {
			u.LastLoginAt = &lastLogin.String
		}
		users = append(users, u)
	}
	return users, nil
}

// Logout clears the authenticated session while keeping the database open until LockWorkspace.
func (s *Service) Logout() {
	s.mu.Lock()
	s.session = nil
	s.mu.Unlock()
}

// LockWorkspace clears session state, wipes in-memory passphrase, and closes the SQLCipher handle.
func (s *Service) LockWorkspace(ctx context.Context) error {
	s.mu.Lock()
	s.session = nil
	s.activeDBKey = ""
	s.companyCode = ""
	s.databasePath = ""
	s.schemaVer = 0
	s.mu.Unlock()
	return s.dbMgr.Close(ctx)
}

// ForgetSavedPassphrase deletes any saved workspace key from Windows Credential Manager.
func (s *Service) ForgetSavedPassphrase(companyCode string) error {
	if s.secrets == nil {
		return nil
	}
	code, err := validation.NormalizeCompanyCode(companyCode)
	if err != nil {
		return err
	}
	return s.secrets.DeleteSecret("workspace/" + code)
}
