package tests

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"salesmonitor/backend/internal/auth"
	"salesmonitor/backend/internal/config"
	"salesmonitor/backend/internal/database/backup"
	"salesmonitor/backend/internal/database/connection"
	"salesmonitor/backend/internal/database/integrity"
	"salesmonitor/backend/internal/database/migrations"
	apperrors "salesmonitor/backend/internal/domain/errors"
	"salesmonitor/backend/internal/domain/models"
	"salesmonitor/backend/internal/platform"
	"salesmonitor/backend/internal/services/maintenance"
)

type memSecretStore struct {
	data map[string]string
}

func newMemSecretStore() *memSecretStore {
	return &memSecretStore{data: make(map[string]string)}
}

func (m *memSecretStore) SaveSecret(scope, _, secret string) error {
	m.data[scope] = secret
	return nil
}

func (m *memSecretStore) ReadSecret(scope string) (string, bool, error) {
	v, ok := m.data[scope]
	return v, ok, nil
}

func (m *memSecretStore) DeleteSecret(scope string) error {
	delete(m.data, scope)
	return nil
}

func testPaths(t *testing.T) config.Paths {
	t.Helper()
	base := t.TempDir()
	p := config.Paths{
		BaseDir:     base,
		DatabaseDir: filepath.Join(base, "databases"),
		BackupDir:   filepath.Join(base, "backups"),
		SnapshotDir: filepath.Join(base, "snapshots"),
		LogDir:      filepath.Join(base, "logs"),
		ExportDir:   filepath.Join(base, "exports"),
		UpdateDir:   filepath.Join(base, "updates"),
	}
	for _, d := range []string{p.DatabaseDir, p.BackupDir, p.SnapshotDir, p.LogDir, p.ExportDir, p.UpdateDir} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatalf("mkdir %s: %v", d, err)
		}
	}
	return p
}

func TestSQLCipherEncryptionWALForeignKeysAndNoPlaintextFallback(t *testing.T) {
	ctx := context.Background()
	paths := testPaths(t)
	dbPath := filepath.Join(paths.DatabaseDir, "company_TESTCO.db")
	pass := "StrongDBKey#2026"

	h, err := connection.OpenEncrypted(ctx, connection.OpenOptions{
		Path:         dbPath,
		Passphrase:   pass,
		CreateIfMiss: true,
		TestWALMode:  true,
	})
	if err != nil {
		t.Fatalf("OpenEncrypted failed: %v", err)
	}
	if h.CipherVer == "" {
		t.Fatalf("expected active SQLCipher version, got empty")
	}
	if h.JournalMode != "WAL" {
		t.Fatalf("expected WAL journal mode, got %s", h.JournalMode)
	}
	if !h.ForeignKeys {
		t.Fatalf("expected PRAGMA foreign_keys = ON")
	}

	mig, err := migrations.Run(ctx, h.DB, dbPath, paths.SnapshotDir, "TESTCO", pass, "2.0.0-test")
	if err != nil {
		t.Fatalf("migrations.Run failed: %v", err)
	}
	if mig.CurrentVersion != 3 || mig.AppliedCount != 3 {
		t.Fatalf("unexpected migration status: %+v", mig)
	}

	// Verify foreign keys strictly reject orphan invoice_items row
	if _, err := h.DB.ExecContext(ctx, `
		INSERT INTO invoice_items (invoice_number, part_code, quantity_e4, rate_pre_unit_e4, assessable_paise, total_paise)
		VALUES ('NONEXISTENT-INV', 'PART-1', 10000, 1000000, 10000, 10000);
	`); err == nil {
		t.Fatalf("expected foreign key constraint error for orphan invoice_item")
	}

	check, err := integrity.Verify(ctx, h.DB)
	if err != nil || !check.IntegrityOK || check.ForeignKeyErrors != 0 {
		t.Fatalf("integrity check failed: %+v err=%v", check, err)
	}
	_ = h.DB.Close()

	// Verify file bytes do NOT start with plaintext SQLite magic
	raw, err := os.ReadFile(dbPath)
	if err != nil {
		t.Fatalf("read db bytes: %v", err)
	}
	if len(raw) >= 15 && string(raw[:15]) == "SQLite format 3" {
		t.Fatalf("database header appears unencrypted plaintext SQLite!")
	}

	// Verify wrong passphrase fails cleanly
	if _, err := connection.OpenEncrypted(ctx, connection.OpenOptions{
		Path:         dbPath,
		Passphrase:   "WrongDBKey#2026",
		CreateIfMiss: false,
		TestWALMode:  true,
	}); !apperrors.HasCode(err, apperrors.CodeEncryption) {
		t.Fatalf("expected CodeEncryption for wrong key, got %v", err)
	}

	// Verify downgrade protection blocks newer schema_migrations version
	h2, err := connection.OpenEncrypted(ctx, connection.OpenOptions{
		Path:         dbPath,
		Passphrase:   pass,
		CreateIfMiss: false,
		TestWALMode:  true,
	})
	if err != nil {
		t.Fatalf("reopen failed: %v", err)
	}
	defer h2.DB.Close()
	if _, err := h2.DB.ExecContext(ctx, "INSERT INTO schema_migrations (version, description, checksum_sha256, app_version) VALUES (999, 'future', 'abc', '9.9.9');"); err != nil {
		t.Fatalf("insert future migration failed: %v", err)
	}
	if _, err := migrations.Run(ctx, h2.DB, dbPath, paths.SnapshotDir, "TESTCO", pass, "2.0.0-test"); !apperrors.HasCode(err, apperrors.CodeDowngrade) {
		t.Fatalf("expected CodeDowngrade, got %v", err)
	}
}

func TestRejectsUnencryptedPlaintextSQLiteFile(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	plainPath := filepath.Join(dir, "plain.db")
	// Simulate plain SQLite file header
	header := append([]byte("SQLite format 3\x00"), make([]byte, 128)...)
	if err := os.WriteFile(plainPath, header, 0o600); err != nil {
		t.Fatalf("write fake plain header: %v", err)
	}
	if _, err := connection.OpenEncrypted(ctx, connection.OpenOptions{
		Path:         plainPath,
		Passphrase:   "ValidKey123!",
		CreateIfMiss: false,
	}); !apperrors.HasCode(err, apperrors.CodeEncryption) {
		t.Fatalf("expected refusal of plaintext SQLite header, got %v", err)
	}
}

func TestAuthRBACAndEncryptedBackupRestoreCycle(t *testing.T) {
	ctx := context.Background()
	paths := testPaths(t)
	dbMgr := connection.NewManager()
	secrets := newMemSecretStore()
	authSvc := auth.NewService(paths, dbMgr, secrets)
	maintSvc := maintenance.NewService(paths, dbMgr, authSvc)

	res, err := authSvc.OpenWorkspace(ctx, auth.OpenWorkspaceInput{
		CompanyCode:       "ACME",
		DBPassphrase:      "AcmeCipherKey#99",
		RememberInCredMan: true,
		AdminUsername:     "owner",
		AdminDisplayName:  "Plant Admin",
		AdminPassword:     "OwnerSecret#2026",
	})
	if err != nil {
		t.Fatalf("OpenWorkspace failed: %v", err)
	}
	if res.NeedsSetup || res.Session == nil || res.Session.Role != models.RoleAdmin {
		t.Fatalf("expected authenticated admin bootstrap, got %+v", res)
	}

	// Admin creates a Viewer user and inserts sample customer data
	if _, err := authSvc.CreateUser(ctx, auth.CreateUserInput{
		Username:    "auditor_ro",
		DisplayName: "Read Only Viewer",
		Password:    "ViewerSecret#2026",
		Role:        models.RoleViewer,
	}); err != nil {
		t.Fatalf("CreateUser failed: %v", err)
	}

	handle, _ := dbMgr.Active()
	if _, err := handle.DB.ExecContext(ctx, `INSERT INTO customers (customer_code, report_name) VALUES ('C001', 'Alpha Motors');`); err != nil {
		t.Fatalf("insert customer failed: %v", err)
	}

	// Admin creates encrypted .smsbak backup
	bakPath := filepath.Join(paths.BackupDir, "acme_test.smsbak")
	meta, _, err := maintSvc.CreateBackup(ctx, bakPath, "ArchiveKey#2026")
	if err != nil {
		t.Fatalf("CreateBackup failed: %v", err)
	}
	if meta.CompanyCode != "ACME" || meta.PayloadBytes == 0 {
		t.Fatalf("unexpected backup metadata: %+v", meta)
	}

	// Verify Viewer cannot optimize DB or restore backup (backend RBAC check)
	authSvc.Logout()
	if _, err := authSvc.Login(ctx, "auditor_ro", "ViewerSecret#2026"); err != nil {
		t.Fatalf("viewer login failed: %v", err)
	}
	if err := maintSvc.OptimizeDatabase(ctx); !apperrors.HasCode(err, apperrors.CodeForbidden) {
		t.Fatalf("expected CodeForbidden for Viewer DB optimize, got %v", err)
	}
	if _, err := maintSvc.RestoreBackup(ctx, bakPath, "ArchiveKey#2026"); !apperrors.HasCode(err, apperrors.CodeForbidden) {
		t.Fatalf("expected CodeForbidden for Viewer restore, got %v", err)
	}

	// Switch back to Admin, mutate DB (delete customer), and restore from .smsbak
	authSvc.Logout()
	if _, err := authSvc.Login(ctx, "owner", "OwnerSecret#2026"); err != nil {
		t.Fatalf("admin login failed: %v", err)
	}
	if _, err := handle.DB.ExecContext(ctx, `DELETE FROM customers WHERE customer_code = 'C001';`); err != nil {
		t.Fatalf("delete customer failed: %v", err)
	}
	if _, err := maintSvc.RestoreBackup(ctx, bakPath, "ArchiveKey#2026"); err != nil {
		t.Fatalf("RestoreBackup failed: %v", err)
	}

	// Verify restored DB contains C001 again cleanly
	restoredHandle, err := dbMgr.Active()
	if err != nil {
		t.Fatalf("active handle missing after restore: %v", err)
	}
	var reportName string
	if err := restoredHandle.DB.QueryRowContext(ctx, `SELECT report_name FROM customers WHERE customer_code = 'C001';`).Scan(&reportName); err != nil {
		t.Fatalf("expected restored C001 customer row, got err: %v", err)
	}
	if reportName != "Alpha Motors" {
		t.Fatalf("expected 'Alpha Motors', got %s", reportName)
	}

	// Reopen via saved key in SecretStore cleanly
	if err := authSvc.LockWorkspace(ctx); err != nil {
		t.Fatalf("LockWorkspace failed: %v", err)
	}
	res2, err := authSvc.OpenWorkspace(ctx, auth.OpenWorkspaceInput{
		CompanyCode:        "ACME",
		UseSavedPassphrase: true,
	})
	if err != nil {
		t.Fatalf("OpenWorkspace via saved secret failed: %v", err)
	}
	if res2.NeedsSetup || res2.Session != nil {
		t.Fatalf("existing workspace must require explicit user Login, got %+v", res2)
	}
	_ = authSvc.LockWorkspace(ctx)
	_ = sql.Drivers()
	_ = backup.BackupMetadata{}
}

func TestWindowsCredentialManagerRoundtrip(t *testing.T) {
	store := platform.NewWinCredStore()
	scope := "test_unit_ephemeral_scope_2026"
	defer func() { _ = store.DeleteSecret(scope) }()

	if err := store.SaveSecret(scope, "tester", "SecretValue#2026"); err != nil {
		t.Fatalf("SaveSecret failed: %v", err)
	}
	got, ok, err := store.ReadSecret(scope)
	if err != nil || !ok || got != "SecretValue#2026" {
		t.Fatalf("ReadSecret mismatch: got=%q ok=%v err=%v", got, ok, err)
	}
	if err := store.DeleteSecret(scope); err != nil {
		t.Fatalf("DeleteSecret failed: %v", err)
	}
	_, okAfter, err := store.ReadSecret(scope)
	if err != nil || okAfter {
		t.Fatalf("expected secret deleted, okAfter=%v err=%v", okAfter, err)
	}
}
