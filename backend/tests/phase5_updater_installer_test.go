package tests

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"salesmonitor/backend/internal/auth"
	"salesmonitor/backend/internal/database/connection"
	apperrors "salesmonitor/backend/internal/domain/errors"
	"salesmonitor/backend/internal/platform"
	"salesmonitor/backend/internal/services/maintenance"
	"salesmonitor/backend/internal/services/updater"
)

func TestSignedUpdaterEd25519VerificationTamperAndRejection(t *testing.T) {
	ctx := context.Background()
	paths := testPaths(t)
	if err := paths.EnsureDirectories(); err != nil {
		t.Fatalf("EnsureDirectories failed: %v", err)
	}
	dbMgr := connection.NewManager()
	authSvc := auth.NewService(paths, dbMgr, newMemSecretStore())
	if _, err := authSvc.OpenWorkspace(ctx, auth.OpenWorkspaceInput{
		CompanyCode:   "PH5",
		DBPassphrase:  "Phase5Key#2026!",
		AdminUsername: "admin",
		AdminPassword: "AdminPass#2026",
	}); err != nil {
		t.Fatalf("OpenWorkspace failed: %v", err)
	}
	t.Cleanup(func() { _ = authSvc.LockWorkspace(context.Background()) })

	// 1. Semver ordering checks
	if updater.CompareSemver("2.1.0", "2.0.0") <= 0 || updater.CompareSemver("2.0.0-preview.1", "2.0.0") >= 0 {
		t.Fatalf("unexpected semver comparison result")
	}

	// 2. WebView2 detection & app_settings roundtrip
	wv := platform.DetectWebView2Version()
	if wv == "" {
		t.Fatalf("DetectWebView2Version returned empty string")
	}
	maintSvc := maintenance.NewService(paths, dbMgr, authSvc)
	diag, err := maintSvc.GetDiagnostics(ctx)
	if err != nil || diag.WebViewVersion == "" {
		t.Fatalf("GetDiagnostics failed: %+v err=%v", diag, err)
	}
	if err := maintSvc.SetAppSetting(ctx, "tally_register_code", "RG37"); err != nil {
		t.Fatalf("SetAppSetting failed: %v", err)
	}
	gotSetting, err := maintSvc.GetAppSetting(ctx, "tally_register_code", "TF")
	if err != nil || gotSetting != "RG37" {
		t.Fatalf("GetAppSetting expected RG37 got %q err=%v", gotSetting, err)
	}

	// 3. Signed Updater test server with genuine Ed25519 keypair
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("GenerateKey failed: %v", err)
	}
	pubB64 := base64.StdEncoding.EncodeToString(pub)

	payloadBytes := []byte("MZ-SIMULATED-SIGNED-WINDOWS-INSTALLER-PAYLOAD-V2.1.0")
	sum := sha256.Sum256(payloadBytes)
	hexHash := hex.EncodeToString(sum[:])
	sigB64 := base64.StdEncoding.EncodeToString(ed25519.Sign(priv, []byte(hexHash)))

	var manifest updater.UpdateManifest
	var srv *httptest.Server
	serveTampered := false
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/preview-latest.json", "/latest.json":
			_ = json.NewEncoder(w).Encode(manifest)
		case "/setup.exe":
			if serveTampered {
				_, _ = w.Write([]byte("TAMPERED-MALICIOUS-PAYLOAD"))
				return
			}
			_, _ = w.Write(payloadBytes)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	manifest = updater.UpdateManifest{
		Version:         "2.1.0",
		PubDate:         "2026-12-07T00:00:00Z",
		Notes:           "Security & Audit Release 2.1.0",
		ManifestVersion: 1,
		Platforms: map[string]updater.PlatformUpdateAsset{
			"windows-x86_64": {
				URL:       srv.URL + "/setup.exe",
				SHA256:    hexHash,
				Signature: sigB64,
			},
		},
	}

	updSvc := updater.NewService(paths, authSvc)
	updSvc.ConfigureTestOverrides(srv.URL, pubB64, srv.Client())

	info, err := updSvc.CheckForUpdates(ctx, "Preview")
	if err != nil || !info.Available || info.LatestVersion != "2.1.0" {
		t.Fatalf("CheckForUpdates failed: %+v err=%v", info, err)
	}

	// 4. Genuine payload succeeds verification & staging
	staged, err := updSvc.DownloadAndStageUpdate(ctx)
	if err != nil || !staged.Verified || staged.StagedFilePath == "" {
		t.Fatalf("DownloadAndStageUpdate expected success, got %+v err=%v", staged, err)
	}
	if _, err := os.Stat(staged.StagedFilePath); err != nil {
		t.Fatalf("staged file missing on disk: %v", err)
	}

	// 5. Tampered payload MUST fail SHA-256 verification and clean up .tmp
	_ = os.Remove(staged.StagedFilePath)
	serveTampered = true
	if _, err := updSvc.DownloadAndStageUpdate(ctx); !apperrors.HasCode(err, apperrors.CodeEncryption) {
		t.Fatalf("expected ERR_ENCRYPTION on tampered download, got %v", err)
	}
	if _, err := os.Stat(staged.StagedFilePath + ".tmp"); !os.IsNotExist(err) {
		t.Fatalf("expected failed .tmp artifact cleaned up")
	}

	// 6. Forged signature (signed by wrong key) MUST fail Ed25519 verification
	serveTampered = false
	_, wrongPriv, _ := ed25519.GenerateKey(rand.Reader)
	manifest.Platforms["windows-x86_64"] = updater.PlatformUpdateAsset{
		URL:       srv.URL + "/setup.exe",
		SHA256:    hexHash,
		Signature: base64.StdEncoding.EncodeToString(ed25519.Sign(wrongPriv, []byte(hexHash))),
	}
	if _, err := updSvc.CheckForUpdates(ctx, "Production"); err != nil {
		t.Fatalf("CheckForUpdates forged setup failed: %v", err)
	}
	if _, err := updSvc.DownloadAndStageUpdate(ctx); !apperrors.HasCode(err, apperrors.CodeEncryption) {
		t.Fatalf("expected ERR_ENCRYPTION on forged signature, got %v", err)
	}
}

func TestInstallerDefinitionsPresent(t *testing.T) {
	root := filepath.Clean(filepath.Join("..", ".."))
	for _, rel := range []string{
		filepath.Join("build", "windows", "installer.nsi"),
		filepath.Join("build", "windows", "product.wxs"),
		filepath.Join("scripts", "build-installers.ps1"),
		filepath.Join(".github", "workflows", "ci.yml"),
		filepath.Join(".github", "workflows", "release.yml"),
	} {
		if _, err := os.Stat(filepath.Join(root, rel)); err != nil {
			t.Fatalf("expected packaging/CI file %s missing: %v", rel, err)
		}
	}
}
