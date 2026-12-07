package maintenance

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"salesmonitor/backend/internal/auth"
	"salesmonitor/backend/internal/config"
	"salesmonitor/backend/internal/database/backup"
	"salesmonitor/backend/internal/database/connection"
	"salesmonitor/backend/internal/database/integrity"
	"salesmonitor/backend/internal/database/migrations"
	apperrors "salesmonitor/backend/internal/domain/errors"
	"salesmonitor/backend/internal/domain/models"
	"salesmonitor/backend/internal/platform"
)

// BackupStatus reports backup freshness against the 7-day compliance interval.
type BackupStatus struct {
	CompanyCode     string  `json:"company_code"`
	LastBackupAt    *string `json:"last_backup_at,omitempty"`
	LastBackupPath  *string `json:"last_backup_path,omitempty"`
	DaysSinceBackup int     `json:"days_since_backup"`
	IsBackupDue     bool    `json:"is_backup_due"`
}

// DiagnosticsInfo summarizes runtime, security, and storage health for diagnostics screens.
type DiagnosticsInfo struct {
	AppVersion    string `json:"app_version"`
	BuildDate     string `json:"build_date"`
	GitCommit     string `json:"git_commit"`
	GoVersion     string `json:"go_version"`
	OS            string `json:"os"`
	Arch          string `json:"arch"`
	BaseDir       string `json:"base_dir"`
	DatabaseDir   string `json:"database_dir"`
	BackupDir     string `json:"backup_dir"`
	LogDir        string `json:"log_dir"`
	CipherVersion string `json:"cipher_version"`
	JournalMode    string `json:"journal_mode"`
	SchemaVersion  int    `json:"schema_version"`
	WebViewVersion string `json:"webview_version"`
}

// Service manages DB integrity verification, optimization, encrypted local backups/restores, and diagnostics.
type Service struct {
	paths   config.Paths
	dbMgr   *connection.Manager
	authSvc *auth.Service
}

// NewService constructs the maintenance service.
func NewService(paths config.Paths, dbMgr *connection.Manager, authSvc *auth.Service) *Service {
	return &Service{
		paths:   paths,
		dbMgr:   dbMgr,
		authSvc: authSvc,
	}
}

// CheckIntegrity verifies PRAGMA integrity_check and foreign_key_check on the active workspace DB.
func (s *Service) CheckIntegrity(ctx context.Context) (*integrity.CheckResult, error) {
	if _, err := s.authSvc.RequireRole(models.RoleAdmin, models.RoleAuditor, models.RoleAccountant); err != nil {
		return nil, err
	}
	handle, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	return integrity.Verify(ctx, handle.DB)
}

// OptimizeDatabase runs WAL checkpoint, VACUUM, and ANALYZE (Admin only).
func (s *Service) OptimizeDatabase(ctx context.Context) error {
	actor, err := s.authSvc.RequireRole(models.RoleAdmin)
	if err != nil {
		return err
	}
	handle, err := s.dbMgr.Active()
	if err != nil {
		return err
	}
	if err := integrity.Optimize(ctx, handle.DB); err != nil {
		return err
	}
	_, _ = handle.DB.ExecContext(ctx, `
		INSERT INTO audit_log (actor_user_id, actor_username, user_action, table_name, record_id, new_value)
		VALUES (?, ?, 'DB_OPTIMIZE', 'system', ?, 'VACUUM + ANALYZE completed');
	`, actor.UserID, actor.Username, handle.CompanyCode)
	return nil
}

// CreateBackup writes a genuine AES-256-GCM encrypted .smsbak backup of the SQLCipher database.
func (s *Service) CreateBackup(ctx context.Context, outputPath, backupPassphrase string) (*backup.BackupMetadata, string, error) {
	actor, err := s.authSvc.RequireRole(models.RoleAdmin, models.RoleAccountant)
	if err != nil {
		return nil, "", err
	}
	handle, err := s.dbMgr.Active()
	if err != nil {
		return nil, "", err
	}

	target := outputPath
	if target == "" {
		ts := time.Now().UTC().Format("20060102T150405Z")
		target = filepath.Join(s.paths.BackupDir, fmt.Sprintf("company_%s_%s.smsbak", handle.CompanyCode, ts))
	}
	cleanTarget := filepath.Clean(target)

	meta, err := backup.CreateEncryptedBackup(ctx, handle.DB, handle.Path, cleanTarget, handle.CompanyCode, backupPassphrase, config.AppVersion)
	if err != nil {
		return nil, "", err
	}

	_, _ = handle.DB.ExecContext(ctx, `
		INSERT INTO app_settings (key, value, updated_at) VALUES ('last_backup_at', ?, datetime('now'))
		ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = datetime('now');
	`, meta.CreatedAtUTC)
	_, _ = handle.DB.ExecContext(ctx, `
		INSERT INTO app_settings (key, value, updated_at) VALUES ('last_backup_path', ?, datetime('now'))
		ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = datetime('now');
	`, cleanTarget)
	_, _ = handle.DB.ExecContext(ctx, `
		INSERT INTO audit_log (actor_user_id, actor_username, user_action, table_name, record_id, new_value)
		VALUES (?, ?, 'BACKUP_CREATED', 'backup', ?, ?);
	`, actor.UserID, actor.Username, handle.CompanyCode, cleanTarget)

	return meta, cleanTarget, nil
}

// RestoreBackup decrypts and verifies a .smsbak archive, replaces the active company database safely,
// and reopens the workspace connection.
func (s *Service) RestoreBackup(ctx context.Context, backupPath, backupPassphrase string) (*backup.BackupMetadata, error) {
	if _, err := s.authSvc.RequireRole(models.RoleAdmin); err != nil {
		return nil, err
	}
	handle, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	dbPassphrase, err := s.authSvc.ActivePassphrase()
	if err != nil {
		return nil, err
	}
	destPath := handle.Path
	code := handle.CompanyCode

	// Create safety pre-restore encrypted snapshot first.
	if _, snapErr := backup.CreateSnapshotFile(ctx, handle.DB, destPath, s.paths.SnapshotDir, code, 0, dbPassphrase, config.AppVersion); snapErr != nil {
		return nil, apperrors.Wrap(apperrors.CodeBackup, "failed creating safety snapshot prior to restore", snapErr)
	}

	if err := s.dbMgr.Close(ctx); err != nil {
		return nil, apperrors.Wrap(apperrors.CodeBackup, "failed closing active database before restore", err)
	}

	meta, restoreErr := backup.RestoreEncryptedBackup(ctx, filepath.Clean(backupPath), destPath, backupPassphrase, dbPassphrase)

	// Always attempt to reopen the workspace connection (whether restore succeeded or rolled back).
	reopened, openErr := connection.OpenEncrypted(ctx, connection.OpenOptions{
		Path:         destPath,
		Passphrase:   dbPassphrase,
		CreateIfMiss: false,
		TestWALMode:  true,
	})
	if openErr != nil {
		return nil, apperrors.Wrap(apperrors.CodeBackup, "database reopen failed after restore attempt", openErr)
	}
	reopened.CompanyCode = code
	if migErr := func() error {
		_, err := migrations.Run(ctx, reopened.DB, destPath, s.paths.SnapshotDir, code, dbPassphrase, config.AppVersion)
		return err
	}(); migErr != nil {
		_ = reopened.DB.Close()
		return nil, migErr
	}
	_ = s.dbMgr.SetActive(reopened)

	if restoreErr != nil {
		return nil, restoreErr
	}
	return meta, nil
}

// GetBackupStatus returns the latest encrypted backup status and 7-day due flag.
func (s *Service) GetBackupStatus(ctx context.Context) (*BackupStatus, error) {
	if _, err := s.authSvc.RequireRole(); err != nil {
		return nil, err
	}
	handle, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}

	var lastAt, lastPath sql.NullString
	_ = handle.DB.QueryRowContext(ctx, "SELECT value FROM app_settings WHERE key = 'last_backup_at';").Scan(&lastAt)
	_ = handle.DB.QueryRowContext(ctx, "SELECT value FROM app_settings WHERE key = 'last_backup_path';").Scan(&lastPath)

	status := &BackupStatus{
		CompanyCode: handle.CompanyCode,
		IsBackupDue: true,
	}
	if lastPath.Valid {
		status.LastBackupPath = &lastPath.String
	}
	if lastAt.Valid && lastAt.String != "" {
		status.LastBackupAt = &lastAt.String
		if t, err := time.Parse(time.RFC3339, lastAt.String); err == nil {
			days := int(time.Since(t).Hours() / 24)
			status.DaysSinceBackup = days
			status.IsBackupDue = days >= config.BackupIntervalDays
		}
	}
	return status, nil
}

// GetDiagnostics returns build, runtime, directory, and SQLCipher diagnostics.
func (s *Service) GetDiagnostics(ctx context.Context) (*DiagnosticsInfo, error) {
	info := &DiagnosticsInfo{
		AppVersion:  config.AppVersion,
		BuildDate:   config.BuildDate,
		GitCommit:   config.GitCommit,
		GoVersion:   runtime.Version(),
		OS:          runtime.GOOS,
		Arch:        runtime.GOARCH,
		BaseDir:        s.paths.BaseDir,
		DatabaseDir:    s.paths.DatabaseDir,
		BackupDir:      s.paths.BackupDir,
		LogDir:         s.paths.LogDir,
		WebViewVersion: platform.DetectWebView2Version(),
	}

	if handle, err := s.dbMgr.Active(); err == nil {
		info.CipherVersion = handle.CipherVer
		info.JournalMode = handle.JournalMode
		var ver sql.NullInt64
		_ = handle.DB.QueryRowContext(ctx, "SELECT COALESCE(MAX(version), 0) FROM schema_migrations;").Scan(&ver)
		info.SchemaVersion = int(ver.Int64)
	}
	return info, nil
}

// ListLocalBackups enumerates local .smsbak backup files in BackupDir.
func (s *Service) ListLocalBackups() ([]string, error) {
	if _, err := s.authSvc.RequireRole(models.RoleAdmin, models.RoleAccountant, models.RoleAuditor); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(s.paths.BackupDir, 0o700); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(s.paths.BackupDir)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range entries {
		if !e.IsDir() && filepath.Ext(e.Name()) == ".smsbak" {
			out = append(out, filepath.Join(s.paths.BackupDir, e.Name()))
		}
	}
	return out, nil
}

// GetAppSetting retrieves a configuration preference from app_settings.
func (s *Service) GetAppSetting(ctx context.Context, key, defaultVal string) (string, error) {
	if _, err := s.authSvc.RequireRole(); err != nil {
		return "", err
	}
	h, err := s.dbMgr.Active()
	if err != nil {
		return "", err
	}
	var val string
	if err := h.DB.QueryRowContext(ctx, `SELECT value FROM app_settings WHERE key = ?;`, key).Scan(&val); err != nil {
		return defaultVal, nil
	}
	return val, nil
}

// SetAppSetting persists a workspace configuration preference in app_settings (Admin only).
func (s *Service) SetAppSetting(ctx context.Context, key, value string) error {
	if _, err := s.authSvc.RequireRole(models.RoleAdmin); err != nil {
		return err
	}
	h, err := s.dbMgr.Active()
	if err != nil {
		return err
	}
	_, err = h.DB.ExecContext(ctx, `
		INSERT INTO app_settings (key, value, updated_at)
		VALUES (?, ?, datetime('now'))
		ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = datetime('now');
	`, key, value)
	return err
}
