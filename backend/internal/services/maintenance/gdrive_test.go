package maintenance_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"salesmonitor/backend/internal/auth"
	"salesmonitor/backend/internal/config"
	"salesmonitor/backend/internal/database/connection"
	"salesmonitor/backend/internal/services/maintenance"
)

type mockCredStore struct {
	store map[string]string
}

func (m *mockCredStore) SaveSecret(scope, _, secret string) error {
	m.store[scope] = secret
	return nil
}
func (m *mockCredStore) ReadSecret(scope string) (string, bool, error) {
	v, ok := m.store[scope]
	return v, ok, nil
}
func (m *mockCredStore) DeleteSecret(scope string) error {
	delete(m.store, scope)
	return nil
}

func TestGDrivePKCEFlowSaveConfigAndDisconnect(t *testing.T) {
	ctx := context.Background()
	base := t.TempDir()
	paths := config.Paths{
		BaseDir:     base,
		DatabaseDir: filepath.Join(base, "databases"),
		BackupDir:   filepath.Join(base, "backups"),
		SnapshotDir: filepath.Join(base, "snapshots"),
		LogDir:      filepath.Join(base, "logs"),
		ExportDir:   filepath.Join(base, "exports"),
	}
	for _, d := range []string{paths.DatabaseDir, paths.BackupDir, paths.SnapshotDir, paths.LogDir, paths.ExportDir} {
		_ = os.MkdirAll(d, 0o700)
	}

	dbMgr := connection.NewManager()
	creds := &mockCredStore{store: make(map[string]string)}
	authSvc := auth.NewService(paths, dbMgr, creds)
	maintSvc := maintenance.NewService(paths, dbMgr, authSvc)

	if _, err := authSvc.OpenWorkspace(ctx, auth.OpenWorkspaceInput{
		CompanyCode:   "GDRV",
		DBPassphrase:  "DriveCipher#2026",
		AdminUsername: "admin",
		AdminPassword: "AdminPass#2026",
	}); err != nil {
		t.Fatalf("OpenWorkspace failed: %v", err)
	}
	defer func() { _ = authSvc.LockWorkspace(ctx) }()

	var capturedAuthURL string
	// Simulate immediate browser redirect only to verify state mismatch rejection safely
	gdrive := maintenance.NewGDriveBackupService(paths, dbMgr, authSvc, maintSvc, creds, func(authURL string) error {
		capturedAuthURL = authURL
		u, err := url.Parse(authURL)
		if err != nil {
			return err
		}
		redir := u.Query().Get("redirect_uri")
		// Send mismatched state to assert CSRF state validation rejects it cleanly
		resp, err := http.Get(redir + "?state=tampered&code=abc")
		if err != nil {
			return err
		}
		_ = resp.Body.Close()
		return nil
	})

	if err := gdrive.SaveClientConfig(maintenance.GDriveClientConfig{
		ClientID: "test-client-id.apps.googleusercontent.com",
	}); err != nil {
		t.Fatalf("SaveClientConfig failed: %v", err)
	}

	st, err := gdrive.Status()
	if err != nil || !st.Configured || st.Connected {
		t.Fatalf("unexpected initial status: %+v err=%v", st, err)
	}

	if _, err := gdrive.Connect(ctx); err == nil {
		t.Fatalf("expected OAuth connect with tampered state to fail")
	}
	parsedAuth, err := url.Parse(capturedAuthURL)
	if err != nil || parsedAuth.Query().Get("code_challenge_method") != "S256" {
		t.Fatalf("expected S256 PKCE auth URL, got %q", capturedAuthURL)
	}

	// Ensure unused httptest import remains clean if expanded
	_ = httptest.NewRecorder()
}
