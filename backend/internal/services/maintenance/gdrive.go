package maintenance

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"net/textproto"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"salesmonitor/backend/internal/auth"
	"salesmonitor/backend/internal/config"
	"salesmonitor/backend/internal/database/backup"
	"salesmonitor/backend/internal/database/connection"
	apperrors "salesmonitor/backend/internal/domain/errors"
	"salesmonitor/backend/internal/domain/models"
	"salesmonitor/backend/internal/security"
)

const (
	gdriveScope          = "https://www.googleapis.com/auth/drive.file"
	gdriveAuthEndpoint   = "https://accounts.google.com/o/oauth2/v2/auth"
	gdriveTokenEndpoint  = "https://oauth2.googleapis.com/token"
	gdriveFilesEndpoint  = "https://www.googleapis.com/drive/v3/files"
	gdriveUploadEndpoint = "https://www.googleapis.com/upload/drive/v3/files?uploadType=multipart"
	gdriveCredScope      = "gdrive/oauth_tokens"
	gdriveConfigScope    = "gdrive/oauth_client"
)

// GDriveClientConfig holds Desktop OAuth client settings (never hardcoded production secrets).
type GDriveClientConfig struct {
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret,omitempty"`
}

// GDriveTokens represents OAuth 2.0 credentials persisted exclusively in Windows Credential Manager.
type GDriveTokens struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresAtUTC string `json:"expires_at_utc"`
	AccountEmail string `json:"account_email,omitempty"`
}

// GDriveStatus describes whether Google Drive backup is configured and linked.
type GDriveStatus struct {
	Configured   bool   `json:"configured"`
	Connected    bool   `json:"connected"`
	AccountEmail string `json:"account_email,omitempty"`
}

// GDriveBackupFile represents an encrypted .smsbak backup stored in Google Drive.
type GDriveBackupFile struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Size         string `json:"size"`
	ModifiedTime string `json:"modified_time"`
}

// GDriveBackupService implements OAuth 2.0 PKCE loopback auth and AES-256-GCM encrypted backup sync to Google Drive.
type GDriveBackupService struct {
	mu          sync.Mutex
	paths       config.Paths
	dbMgr       *connection.Manager
	authSvc     *auth.Service
	maintSvc    *Service
	secrets     auth.SecretStore
	httpClient  *http.Client
	openBrowser func(authURL string) error
}

// NewGDriveBackupService creates a Google Drive encrypted backup coordinator.
func NewGDriveBackupService(
	paths config.Paths,
	dbMgr *connection.Manager,
	authSvc *auth.Service,
	maintSvc *Service,
	secrets auth.SecretStore,
	openBrowser func(authURL string) error,
) *GDriveBackupService {
	return &GDriveBackupService{
		paths:       paths,
		dbMgr:       dbMgr,
		authSvc:     authSvc,
		maintSvc:    maintSvc,
		secrets:     secrets,
		httpClient:  &http.Client{Timeout: 45 * time.Second},
		openBrowser: openBrowser,
	}
}

// SaveClientConfig stores the user's Google OAuth desktop client configuration in Windows Credential Manager.
func (g *GDriveBackupService) SaveClientConfig(cfg GDriveClientConfig) error {
	if _, err := g.authSvc.RequireRole(models.RoleAdmin); err != nil {
		return err
	}
	if strings.TrimSpace(cfg.ClientID) == "" {
		return apperrors.New(apperrors.CodeValidation, "Google OAuth Client ID is required")
	}
	if g.secrets == nil {
		return apperrors.New(apperrors.CodeInternal, "credential store unavailable")
	}
	raw, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	return g.secrets.SaveSecret(gdriveConfigScope, "oauth-client", string(raw))
}

// Status checks whether Google Drive client credentials and user OAuth tokens exist.
func (g *GDriveBackupService) Status() (*GDriveStatus, error) {
	if _, err := g.authSvc.RequireRole(); err != nil {
		return nil, err
	}
	st := &GDriveStatus{}
	if g.secrets == nil {
		return st, nil
	}
	if _, ok, _ := g.secrets.ReadSecret(gdriveConfigScope); ok {
		st.Configured = true
	}
	if tokRaw, ok, _ := g.secrets.ReadSecret(gdriveCredScope); ok && tokRaw != "" {
		var tok GDriveTokens
		if err := json.Unmarshal([]byte(tokRaw), &tok); err == nil && tok.RefreshToken != "" {
			st.Connected = true
			st.AccountEmail = tok.AccountEmail
		}
	}
	return st, nil
}

// Connect starts a loopback OAuth 2.0 PKCE flow using the OS browser and stores resulting tokens in Windows Credential Manager.
func (g *GDriveBackupService) Connect(ctx context.Context) (*GDriveStatus, error) {
	if _, err := g.authSvc.RequireRole(models.RoleAdmin); err != nil {
		return nil, err
	}
	cfg, err := g.loadClientConfig()
	if err != nil {
		return nil, err
	}
	if g.openBrowser == nil {
		return nil, apperrors.New(apperrors.CodeOAuth, "system browser launcher is not configured")
	}

	state, err := security.RandomURLSafeToken(24)
	if err != nil {
		return nil, err
	}
	verifier, err := security.RandomURLSafeToken(48)
	if err != nil {
		return nil, err
	}
	challenge := security.PKCEChallengeS256(verifier)

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeOAuth, "failed to bind loopback OAuth callback listener", err)
	}
	defer listener.Close()

	redirectURI := fmt.Sprintf("http://%s/oauth/callback", listener.Addr().String())
	codeCh := make(chan string, 1)
	errCh := make(chan error, 1)

	mux := http.NewServeMux()
	mux.HandleFunc("/oauth/callback", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("state") != state {
			http.Error(w, "Invalid OAuth state", http.StatusBadRequest)
			select {
			case errCh <- apperrors.New(apperrors.CodeOAuth, "OAuth state verification failed"):
			default:
			}
			return
		}
		if errParam := q.Get("error"); errParam != "" {
			http.Error(w, "Authorization declined", http.StatusBadRequest)
			select {
			case errCh <- apperrors.New(apperrors.CodeOAuth, "Google authorization failed: "+errParam):
			default:
			}
			return
		}
		code := q.Get("code")
		if code == "" {
			http.Error(w, "Missing authorization code", http.StatusBadRequest)
			select {
			case errCh <- apperrors.New(apperrors.CodeOAuth, "missing OAuth authorization code"):
			default:
			}
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, "<html><body><h3>Google Drive Connected</h3><p>You can close this browser window and return to Sales Monitoring System Next.</p></body></html>")
		select {
		case codeCh <- code:
		default:
		}
	})

	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	go func() {
		_ = srv.Serve(listener)
	}()
	defer func() {
		shutCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutCtx)
	}()

	authURL := g.buildAuthURL(cfg.ClientID, redirectURI, state, challenge)
	if err := g.openBrowser(authURL); err != nil {
		return nil, apperrors.Wrap(apperrors.CodeOAuth, "failed to open browser for Google OAuth", err)
	}

	var authCode string
	select {
	case authCode = <-codeCh:
	case oauthErr := <-errCh:
		return nil, oauthErr
	case <-time.After(3 * time.Minute):
		return nil, apperrors.New(apperrors.CodeOAuth, "Google OAuth login timed out after 3 minutes")
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	tok, err := g.exchangeAuthCode(ctx, cfg, authCode, redirectURI, verifier)
	if err != nil {
		return nil, err
	}
	if err := g.saveTokens(tok); err != nil {
		return nil, err
	}
	return g.Status()
}

// UploadEncryptedBackup creates an AES-256-GCM .smsbak file and uploads it to Google Drive.
func (g *GDriveBackupService) UploadEncryptedBackup(ctx context.Context, backupPassphrase string) (*GDriveBackupFile, error) {
	actor, err := g.authSvc.RequireRole(models.RoleAdmin, models.RoleAccountant)
	if err != nil {
		return nil, err
	}
	handle, err := g.dbMgr.Active()
	if err != nil {
		return nil, err
	}

	tok, err := g.validAccessToken(ctx)
	if err != nil {
		return nil, err
	}

	ts := time.Now().UTC().Format("20060102T150405Z")
	fileName := fmt.Sprintf("SMSNext_%s_%s.smsbak", handle.CompanyCode, ts)
	tempBak := filepath.Join(g.paths.BackupDir, fileName)

	if _, _, err := g.maintSvc.CreateBackup(ctx, tempBak, backupPassphrase); err != nil {
		return nil, err
	}
	payloadBytes, err := os.ReadFile(tempBak)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeBackup, "failed reading encrypted backup for upload", err)
	}

	var body bytes.Buffer
	mw := multipart.NewWriter(&body)

	metaPartHdr := make(textproto.MIMEHeader)
	metaPartHdr.Set("Content-Type", "application/json; charset=UTF-8")
	metaPart, err := mw.CreatePart(metaPartHdr)
	if err != nil {
		return nil, err
	}
	_ = json.NewEncoder(metaPart).Encode(map[string]any{
		"name":     fileName,
		"mimeType": "application/octet-stream",
		"appProperties": map[string]string{
			"app":     config.AppName,
			"company": handle.CompanyCode,
			"format":  "smsbak-v1",
		},
	})

	filePartHdr := make(textproto.MIMEHeader)
	filePartHdr.Set("Content-Type", "application/octet-stream")
	filePart, err := mw.CreatePart(filePartHdr)
	if err != nil {
		return nil, err
	}
	if _, err := filePart.Write(payloadBytes); err != nil {
		return nil, err
	}
	_ = mw.Close()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, gdriveUploadEndpoint, &body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+tok)
	req.Header.Set("Content-Type", "multipart/related; boundary="+mw.Boundary())

	resp, err := g.httpClient.Do(req)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeExternalService, "Google Drive upload request failed", err)
	}
	defer resp.Body.Close()

	respRaw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return nil, apperrors.New(apperrors.CodeExternalService, fmt.Sprintf("Google Drive upload failed (%d): %s", resp.StatusCode, string(respRaw)))
	}

	var uploaded GDriveBackupFile
	if err := json.Unmarshal(respRaw, &uploaded); err != nil {
		return nil, apperrors.Wrap(apperrors.CodeExternalService, "invalid Google Drive upload response", err)
	}

	_, _ = handle.DB.ExecContext(ctx, `
		INSERT INTO audit_log (actor_user_id, actor_username, user_action, table_name, record_id, new_value)
		VALUES (?, ?, 'GDRIVE_BACKUP_UPLOADED', 'backup', ?, ?);
	`, actor.UserID, actor.Username, uploaded.ID, fileName)
	return &uploaded, nil
}

// ListBackups returns encrypted .smsbak backups uploaded to Google Drive by this application.
func (g *GDriveBackupService) ListBackups(ctx context.Context) ([]GDriveBackupFile, error) {
	if _, err := g.authSvc.RequireRole(models.RoleAdmin, models.RoleAccountant, models.RoleAuditor); err != nil {
		return nil, err
	}
	tok, err := g.validAccessToken(ctx)
	if err != nil {
		return nil, err
	}

	q := url.QueryEscape(fmt.Sprintf("trashed = false and appProperties has { key='app' and value='%s' }", config.AppName))
	endpoint := fmt.Sprintf("%s?q=%s&fields=files(id,name,size,modifiedTime)&orderBy=modifiedTime desc", gdriveFilesEndpoint, q)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+tok)

	resp, err := g.httpClient.Do(req)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeExternalService, "failed listing Google Drive backups", err)
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return nil, apperrors.New(apperrors.CodeExternalService, fmt.Sprintf("Google Drive list failed (%d)", resp.StatusCode))
	}

	var wrapper struct {
		Files []struct {
			ID           string `json:"id"`
			Name         string `json:"name"`
			Size         string `json:"size"`
			ModifiedTime string `json:"modifiedTime"`
		} `json:"files"`
	}
	if err := json.Unmarshal(raw, &wrapper); err != nil {
		return nil, apperrors.Wrap(apperrors.CodeExternalService, "invalid Google Drive response", err)
	}
	out := make([]GDriveBackupFile, 0, len(wrapper.Files))
	for _, f := range wrapper.Files {
		out = append(out, GDriveBackupFile{
			ID:           f.ID,
			Name:         f.Name,
			Size:         f.Size,
			ModifiedTime: f.ModifiedTime,
		})
	}
	return out, nil
}

// DownloadAndRestore downloads an encrypted .smsbak file from Google Drive and restores it with integrity verification.
func (g *GDriveBackupService) DownloadAndRestore(ctx context.Context, fileID, backupPassphrase string) (*backup.BackupMetadata, error) {
	if _, err := g.authSvc.RequireRole(models.RoleAdmin); err != nil {
		return nil, err
	}
	tok, err := g.validAccessToken(ctx)
	if err != nil {
		return nil, err
	}

	endpoint := fmt.Sprintf("%s/%s?alt=media", gdriveFilesEndpoint, url.PathEscape(fileID))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+tok)

	resp, err := g.httpClient.Do(req)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeExternalService, "failed downloading Google Drive backup", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return nil, apperrors.New(apperrors.CodeExternalService, fmt.Sprintf("Google Drive download failed (%d)", resp.StatusCode))
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 512*1024*1024))
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeBackup, "failed reading Google Drive payload", err)
	}

	stagingFile := filepath.Join(g.paths.BackupDir, fmt.Sprintf("gdrive_restore_%d.smsbak", time.Now().UnixNano()))
	if err := os.WriteFile(stagingFile, raw, 0o600); err != nil {
		return nil, apperrors.Wrap(apperrors.CodeBackup, "failed staging downloaded backup", err)
	}
	defer os.Remove(stagingFile)

	return g.maintSvc.RestoreBackup(ctx, stagingFile, backupPassphrase)
}

// Disconnect deletes stored Google Drive OAuth tokens from Windows Credential Manager.
func (g *GDriveBackupService) Disconnect() error {
	if _, err := g.authSvc.RequireRole(models.RoleAdmin); err != nil {
		return err
	}
	if g.secrets == nil {
		return nil
	}
	return g.secrets.DeleteSecret(gdriveCredScope)
}

func (g *GDriveBackupService) buildAuthURL(clientID, redirectURI, state, challenge string) string {
	v := url.Values{}
	v.Set("client_id", clientID)
	v.Set("redirect_uri", redirectURI)
	v.Set("response_type", "code")
	v.Set("scope", gdriveScope)
	v.Set("access_type", "offline")
	v.Set("prompt", "consent")
	v.Set("state", state)
	v.Set("code_challenge", challenge)
	v.Set("code_challenge_method", "S256")
	return gdriveAuthEndpoint + "?" + v.Encode()
}

func (g *GDriveBackupService) loadClientConfig() (*GDriveClientConfig, error) {
	if g.secrets == nil {
		return nil, apperrors.New(apperrors.CodeInternal, "credential store unavailable")
	}
	raw, ok, err := g.secrets.ReadSecret(gdriveConfigScope)
	if err != nil {
		return nil, err
	}
	if !ok || raw == "" {
		return nil, apperrors.New(apperrors.CodeNotFound, "Google Drive OAuth Client ID is not configured")
	}
	var cfg GDriveClientConfig
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		return nil, apperrors.Wrap(apperrors.CodeValidation, "corrupt Google OAuth client config", err)
	}
	return &cfg, nil
}

func (g *GDriveBackupService) saveTokens(tok *GDriveTokens) error {
	raw, err := json.Marshal(tok)
	if err != nil {
		return err
	}
	return g.secrets.SaveSecret(gdriveCredScope, "google-drive", string(raw))
}

func (g *GDriveBackupService) validAccessToken(ctx context.Context) (string, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	raw, ok, err := g.secrets.ReadSecret(gdriveCredScope)
	if err != nil {
		return "", err
	}
	if !ok || raw == "" {
		return "", apperrors.New(apperrors.CodeOAuth, "Google Drive is not connected")
	}
	var tok GDriveTokens
	if err := json.Unmarshal([]byte(raw), &tok); err != nil {
		return "", apperrors.Wrap(apperrors.CodeOAuth, "invalid saved Google Drive tokens", err)
	}
	if exp, parseErr := time.Parse(time.RFC3339, tok.ExpiresAtUTC); parseErr == nil && time.Now().UTC().Add(time.Minute).Before(exp) && tok.AccessToken != "" {
		return tok.AccessToken, nil
	}
	if tok.RefreshToken == "" {
		return "", apperrors.New(apperrors.CodeOAuth, "Google Drive refresh token missing; please reconnect")
	}
	cfg, err := g.loadClientConfig()
	if err != nil {
		return "", err
	}

	form := url.Values{}
	form.Set("client_id", cfg.ClientID)
	if cfg.ClientSecret != "" {
		form.Set("client_secret", cfg.ClientSecret)
	}
	form.Set("refresh_token", tok.RefreshToken)
	form.Set("grant_type", "refresh_token")

	refreshed, err := g.postTokenRequest(ctx, form)
	if err != nil {
		return "", err
	}
	if refreshed.RefreshToken == "" {
		refreshed.RefreshToken = tok.RefreshToken
	}
	if err := g.saveTokens(refreshed); err != nil {
		return "", err
	}
	return refreshed.AccessToken, nil
}

func (g *GDriveBackupService) exchangeAuthCode(ctx context.Context, cfg *GDriveClientConfig, code, redirectURI, verifier string) (*GDriveTokens, error) {
	form := url.Values{}
	form.Set("client_id", cfg.ClientID)
	if cfg.ClientSecret != "" {
		form.Set("client_secret", cfg.ClientSecret)
	}
	form.Set("code", code)
	form.Set("code_verifier", verifier)
	form.Set("redirect_uri", redirectURI)
	form.Set("grant_type", "authorization_code")
	return g.postTokenRequest(ctx, form)
}

func (g *GDriveBackupService) postTokenRequest(ctx context.Context, form url.Values) (*GDriveTokens, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, gdriveTokenEndpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := g.httpClient.Do(req)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeOAuth, "Google OAuth token exchange failed", err)
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return nil, apperrors.New(apperrors.CodeOAuth, fmt.Sprintf("Google OAuth error (%d): %s", resp.StatusCode, string(raw)))
	}

	var parsed struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		TokenType    string `json:"token_type"`
		ExpiresIn    int    `json:"expires_in"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, apperrors.Wrap(apperrors.CodeOAuth, "invalid Google OAuth token JSON", err)
	}
	exp := time.Now().UTC().Add(time.Duration(parsed.ExpiresIn) * time.Second).Format(time.RFC3339)
	return &GDriveTokens{
		AccessToken:  parsed.AccessToken,
		RefreshToken: parsed.RefreshToken,
		TokenType:    parsed.TokenType,
		ExpiresAtUTC: exp,
	}, nil
}
