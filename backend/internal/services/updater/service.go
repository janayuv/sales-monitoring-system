package updater

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"salesmonitor/backend/internal/auth"
	"salesmonitor/backend/internal/config"
	apperrors "salesmonitor/backend/internal/domain/errors"
	"salesmonitor/backend/internal/domain/models"
)

// UpdateManifest matches the release CI schema (latest.json / preview-latest.json / internal-latest.json).
type UpdateManifest struct {
	Version         string                         `json:"version"`
	PubDate         string                         `json:"pub_date"`
	Notes           string                         `json:"notes"`
	ManifestVersion int                            `json:"manifestVersion"`
	Platforms       map[string]PlatformUpdateAsset `json:"platforms"`
}

// PlatformUpdateAsset holds download URL, SHA-256 digest, and Ed25519 signature over the digest.
type PlatformUpdateAsset struct {
	URL       string `json:"url"`
	SHA256    string `json:"sha256"`
	Signature string `json:"signature"`
}

// UpdateInfo describes an available signed update returned to the UI.
type UpdateInfo struct {
	Available       bool   `json:"available"`
	CurrentVersion  string `json:"current_version"`
	LatestVersion   string `json:"latest_version"`
	Channel         string `json:"channel"`
	PubDate         string `json:"pub_date"`
	ReleaseNotes    string `json:"release_notes"`
	DownloadURL     string `json:"download_url"`
	ExpectedSHA256  string `json:"expected_sha256"`
	SignatureB64    string `json:"signature"`
	StagedFilePath  string `json:"staged_file_path"`
	Verified        bool   `json:"verified"`
}

// BuildConstants summarizes compile-time release metadata injected via -ldflags.
type BuildConstants struct {
	AppVersion        string `json:"app_version"`
	BuildDate         string `json:"build_date"`
	GitCommit         string `json:"git_commit"`
	BuildNumber       string `json:"build_number"`
	GoVersion         string `json:"go_version"`
	TargetOS          string `json:"target_os"`
	TargetArch        string `json:"target_arch"`
	UpdateKeyConfigured bool `json:"update_key_configured"`
}

// Service handles channel-aware release checking, Ed25519 + SHA-256 signature verification,
// restricted staging, and elevated installer execution.
type Service struct {
	paths     config.Paths
	authSvc   *auth.Service
	baseURL   string
	pubKeyB64 string
	client    *http.Client

	mu      sync.Mutex
	pending *UpdateInfo
}

// NewService constructs the signed Updater service.
func NewService(paths config.Paths, authSvc *auth.Service) *Service {
	return &Service{
		paths:     paths,
		authSvc:   authSvc,
		baseURL:   config.DefaultUpdateBase,
		pubKeyB64: config.UpdaterPublicKey,
		client:    &http.Client{Timeout: 45 * time.Second},
	}
}

// ConfigureTestOverrides allows unit/integration tests to inject local HTTP test endpoints and Ed25519 public keys.
func (s *Service) ConfigureTestOverrides(baseURL, pubKeyB64 string, client *http.Client) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if strings.TrimSpace(baseURL) != "" {
		s.baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	}
	if strings.TrimSpace(pubKeyB64) != "" {
		s.pubKeyB64 = strings.TrimSpace(pubKeyB64)
	}
	if client != nil {
		s.client = client
	}
}

// GetBuildConstants returns build-time version, commit, and key configuration status.
func (s *Service) GetBuildConstants() BuildConstants {
	_, err := decodePublicKey(s.pubKeyB64)
	return BuildConstants{
		AppVersion:          config.AppVersion,
		BuildDate:           config.BuildDate,
		GitCommit:           config.GitCommit,
		BuildNumber:         config.BuildNumber,
		GoVersion:           runtime.Version(),
		TargetOS:            runtime.GOOS,
		TargetArch:          runtime.GOARCH,
		UpdateKeyConfigured: err == nil,
	}
}

// ChannelManifestEndpoint resolves Production / Preview / Internal update manifest URLs.
func (s *Service) ChannelManifestEndpoint(channel string) string {
	file := "latest.json"
	switch strings.ToLower(strings.TrimSpace(channel)) {
	case "preview":
		file = "preview-latest.json"
	case "internal":
		file = "internal-latest.json"
	}
	return strings.TrimRight(s.baseURL, "/") + "/" + file
}

// CheckForUpdates fetches the channel manifest and compares Semver against config.AppVersion.
func (s *Service) CheckForUpdates(ctx context.Context, channel string) (*UpdateInfo, error) {
	if _, err := s.authSvc.RequireRole(); err != nil {
		return nil, err
	}
	if channel == "" {
		channel = "Production"
	}
	endpoint := s.ChannelManifestEndpoint(channel)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeValidation, "failed querying update endpoint", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, apperrors.New(apperrors.CodeValidation, fmt.Sprintf("update server returned HTTP %d", resp.StatusCode))
	}

	var manifest UpdateManifest
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2*1024*1024)).Decode(&manifest); err != nil {
		return nil, apperrors.Wrap(apperrors.CodeValidation, "invalid update manifest JSON", err)
	}
	asset, ok := manifest.Platforms["windows-x86_64"]
	if !ok || strings.TrimSpace(asset.URL) == "" {
		return nil, apperrors.New(apperrors.CodeNotFound, "no windows-x86_64 release asset listed in manifest")
	}

	available := CompareSemver(manifest.Version, config.AppVersion) > 0
	info := &UpdateInfo{
		Available:      available,
		CurrentVersion: config.AppVersion,
		LatestVersion:  manifest.Version,
		Channel:        channel,
		PubDate:        manifest.PubDate,
		ReleaseNotes:   manifest.Notes,
		DownloadURL:    asset.URL,
		ExpectedSHA256: strings.ToLower(strings.TrimSpace(asset.SHA256)),
		SignatureB64:   strings.TrimSpace(asset.Signature),
	}

	s.mu.Lock()
	if available {
		s.pending = info
	} else {
		s.pending = nil
	}
	s.mu.Unlock()
	return info, nil
}

// DownloadAndStageUpdate downloads the installer to a temp file in updates/, verifies BOTH SHA-256 and
// Ed25519 signature using the pinned public key, and atomically stages the verified installer.
func (s *Service) DownloadAndStageUpdate(ctx context.Context) (*UpdateInfo, error) {
	if _, err := s.authSvc.RequireRole(models.RoleAdmin); err != nil {
		return nil, err
	}
	s.mu.Lock()
	pending := s.pending
	pubB64 := s.pubKeyB64
	s.mu.Unlock()

	if pending == nil || !pending.Available {
		return nil, apperrors.New(apperrors.CodeValidation, "no pending update available; check for updates first")
	}
	pubKey, err := decodePublicKey(pubB64)
	if err != nil {
		return nil, err
	}
	if err := s.paths.EnsureDirectories(); err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, pending.DownloadURL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeValidation, "failed downloading update installer", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, apperrors.New(apperrors.CodeValidation, fmt.Sprintf("download returned HTTP %d", resp.StatusCode))
	}

	fileName := filepath.Base(strings.Split(pending.DownloadURL, "?")[0])
	if fileName == "" || fileName == "." || fileName == "/" {
		fileName = fmt.Sprintf("SalesMonitoringSystemNext-%s-setup.exe", pending.LatestVersion)
	}
	finalPath := filepath.Join(s.paths.UpdateDir, fileName)
	tmpPath := finalPath + ".tmp"

	f, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return nil, err
	}
	hasher := sha256.New()
	_, copyErr := io.Copy(io.MultiWriter(f, hasher), io.LimitReader(resp.Body, 500*1024*1024))
	_ = f.Close()
	if copyErr != nil {
		_ = os.Remove(tmpPath)
		return nil, apperrors.Wrap(apperrors.CodeInternal, "failed writing update payload", copyErr)
	}

	actualHash := hex.EncodeToString(hasher.Sum(nil))
	if err := VerifyUpdateArtifact(actualHash, pending.ExpectedSHA256, pending.SignatureB64, pubKey); err != nil {
		_ = os.Remove(tmpPath)
		return nil, err
	}
	if err := os.Rename(tmpPath, finalPath); err != nil {
		_ = os.Remove(tmpPath)
		return nil, err
	}

	s.mu.Lock()
	pending.StagedFilePath = finalPath
	pending.Verified = true
	s.pending = pending
	s.mu.Unlock()
	return pending, nil
}

// LaunchStagedInstaller re-verifies SHA-256 and Ed25519 signature of the staged installer on disk
// and launches it via OS process execution (Admin only).
func (s *Service) LaunchStagedInstaller(ctx context.Context) error {
	if _, err := s.authSvc.RequireRole(models.RoleAdmin); err != nil {
		return err
	}
	s.mu.Lock()
	pending := s.pending
	pubB64 := s.pubKeyB64
	s.mu.Unlock()

	if pending == nil || !pending.Verified || pending.StagedFilePath == "" {
		return apperrors.New(apperrors.CodeValidation, "no verified update installer staged")
	}
	pubKey, err := decodePublicKey(pubB64)
	if err != nil {
		return err
	}
	f, err := os.Open(pending.StagedFilePath)
	if err != nil {
		return err
	}
	h := sha256.New()
	_, err = io.Copy(h, f)
	_ = f.Close()
	if err != nil {
		return err
	}
	actualHash := hex.EncodeToString(h.Sum(nil))
	if err := VerifyUpdateArtifact(actualHash, pending.ExpectedSHA256, pending.SignatureB64, pubKey); err != nil {
		return err
	}

	cmd := exec.Command(pending.StagedFilePath)
	return cmd.Start()
}

// VerifyUpdateArtifact enforces SHA-256 checksum match and Ed25519 signature validity over the SHA-256 hex digest.
func VerifyUpdateArtifact(actualSHA256, expectedSHA256, sigB64 string, pubKey ed25519.PublicKey) error {
	normActual := strings.ToLower(strings.TrimSpace(actualSHA256))
	normExpected := strings.ToLower(strings.TrimSpace(expectedSHA256))
	if normExpected == "" || normActual != normExpected {
		return apperrors.New(apperrors.CodeEncryption, fmt.Sprintf("update SHA-256 mismatch: expected %s got %s", normExpected, normActual))
	}
	sig, err := base64.StdEncoding.DecodeString(strings.TrimSpace(sigB64))
	if err != nil || len(sig) != ed25519.SignatureSize {
		return apperrors.New(apperrors.CodeEncryption, "invalid Ed25519 signature encoding")
	}
	if !ed25519.Verify(pubKey, []byte(normActual), sig) {
		return apperrors.New(apperrors.CodeEncryption, "Ed25519 signature verification failed for update installer")
	}
	return nil
}

func decodePublicKey(b64 string) (ed25519.PublicKey, error) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(b64))
	if err != nil || len(raw) != ed25519.PublicKeySize {
		return nil, apperrors.New(apperrors.CodeEncryption, "valid Ed25519 updater public key is not configured")
	}
	return ed25519.PublicKey(raw), nil
}

// CompareSemver compares semantic versions a and b (returning 1 if a>b, -1 if a<b, 0 if equal).
func CompareSemver(a, b string) int {
	pa, preA := splitSemver(a)
	pb, preB := splitSemver(b)
	for i := 0; i < 3; i++ {
		if pa[i] > pb[i] {
			return 1
		}
		if pa[i] < pb[i] {
			return -1
		}
	}
	if preA == "" && preB != "" {
		return 1
	}
	if preA != "" && preB == "" {
		return -1
	}
	if preA > preB {
		return 1
	}
	if preA < preB {
		return -1
	}
	return 0
}

func splitSemver(raw string) ([3]int, string) {
	s := strings.TrimPrefix(strings.TrimSpace(raw), "v")
	var pre string
	if idx := strings.IndexByte(s, '-'); idx >= 0 {
		pre = s[idx+1:]
		s = s[:idx]
	}
	var out [3]int
	parts := strings.Split(s, ".")
	for i := 0; i < len(parts) && i < 3; i++ {
		n, _ := strconv.Atoi(parts[i])
		out[i] = n
	}
	return out, pre
}
