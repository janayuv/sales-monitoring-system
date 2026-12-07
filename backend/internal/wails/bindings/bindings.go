package bindings

import (
	"context"

	"salesmonitor/backend/internal/app"
	"salesmonitor/backend/internal/auth"
	"salesmonitor/backend/internal/database/backup"
	"salesmonitor/backend/internal/database/integrity"
	"salesmonitor/backend/internal/domain/models"
	"salesmonitor/backend/internal/services/maintenance"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// WorkspaceBinding exposes thin Wails 3 RPC methods for workspace unlocking, authentication, and user management.
type WorkspaceBinding struct {
	c *app.Container
}

// NewWorkspaceBinding constructs the WorkspaceBinding.
func NewWorkspaceBinding(c *app.Container) *WorkspaceBinding {
	return &WorkspaceBinding{c: c}
}

func (b *WorkspaceBinding) ListWorkspaces() ([]models.WorkspaceSummary, error) {
	return b.c.Auth.ListWorkspaces()
}

func (b *WorkspaceBinding) OpenWorkspace(ctx context.Context, in auth.OpenWorkspaceInput) (*auth.OpenWorkspaceResult, error) {
	return b.c.Auth.OpenWorkspace(ctx, in)
}

func (b *WorkspaceBinding) SetupInitialAdmin(ctx context.Context, username, displayName, password string) (*models.SessionInfo, error) {
	return b.c.Auth.SetupInitialAdmin(ctx, username, displayName, password)
}

func (b *WorkspaceBinding) Login(ctx context.Context, username, password string) (*models.SessionInfo, error) {
	return b.c.Auth.Login(ctx, username, password)
}

func (b *WorkspaceBinding) CurrentSession() *models.SessionInfo {
	return b.c.Auth.CurrentSession()
}

func (b *WorkspaceBinding) Logout() {
	b.c.Auth.Logout()
}

func (b *WorkspaceBinding) LockWorkspace(ctx context.Context) error {
	return b.c.Auth.LockWorkspace(ctx)
}

func (b *WorkspaceBinding) ForgetSavedPassphrase(companyCode string) error {
	return b.c.Auth.ForgetSavedPassphrase(companyCode)
}

func (b *WorkspaceBinding) CreateUser(ctx context.Context, in auth.CreateUserInput) (*models.User, error) {
	return b.c.Auth.CreateUser(ctx, in)
}

func (b *WorkspaceBinding) ListUsers(ctx context.Context) ([]models.User, error) {
	return b.c.Auth.ListUsers(ctx)
}

// MaintenanceBinding exposes database integrity checks, optimization, encrypted local backups,
// Google Drive OAuth backups, and diagnostics through native Wails dialogs where file paths are picked.
type MaintenanceBinding struct {
	c   *app.Container
	app *application.App
}

// NewMaintenanceBinding constructs the MaintenanceBinding.
func NewMaintenanceBinding(c *app.Container) *MaintenanceBinding {
	return &MaintenanceBinding{c: c}
}

// SetApp attaches the initialized Wails application for native dialog prompts.
func (b *MaintenanceBinding) SetApp(wailsApp *application.App) {
	b.app = wailsApp
}

func (b *MaintenanceBinding) CheckIntegrity(ctx context.Context) (*integrity.CheckResult, error) {
	return b.c.Maintenance.CheckIntegrity(ctx)
}

func (b *MaintenanceBinding) OptimizeDatabase(ctx context.Context) error {
	return b.c.Maintenance.OptimizeDatabase(ctx)
}

func (b *MaintenanceBinding) GetBackupStatus(ctx context.Context) (*maintenance.BackupStatus, error) {
	return b.c.Maintenance.GetBackupStatus(ctx)
}

func (b *MaintenanceBinding) ListLocalBackups() ([]string, error) {
	return b.c.Maintenance.ListLocalBackups()
}

// CreateEncryptedBackup prompts via native OS Save File dialog or defaults into AppData backups directory.
func (b *MaintenanceBinding) CreateEncryptedBackup(ctx context.Context, passphrase string, useSaveDialog bool) (*backup.BackupMetadata, error) {
	var outPath string
	if useSaveDialog && b.app != nil {
		chosen, err := b.app.Dialog.SaveFile().
			SetFilename("workspace_backup.smsbak").
			AddFilter("Encrypted Backup (*.smsbak)", "*.smsbak").
			PromptForSingleSelection()
		if err != nil {
			return nil, err
		}
		if chosen == "" {
			return nil, nil
		}
		outPath = chosen
	}
	meta, _, err := b.c.Maintenance.CreateBackup(ctx, outPath, passphrase)
	return meta, err
}

// RestoreEncryptedBackup prompts via native OS Open File dialog to select a .smsbak archive.
func (b *MaintenanceBinding) RestoreEncryptedBackup(ctx context.Context, backupPassphrase string) (*backup.BackupMetadata, error) {
	if b.app == nil {
		return nil, nil
	}
	chosen, err := b.app.Dialog.OpenFile().
		SetTitle("Select Encrypted Backup Archive").
		AddFilter("Encrypted Backup (*.smsbak)", "*.smsbak").
		PromptForSingleSelection()
	if err != nil || chosen == "" {
		return nil, err
	}
	return b.c.Maintenance.RestoreBackup(ctx, chosen, backupPassphrase)
}

func (b *MaintenanceBinding) GetDiagnostics(ctx context.Context) (*maintenance.DiagnosticsInfo, error) {
	return b.c.Maintenance.GetDiagnostics(ctx)
}

func (b *MaintenanceBinding) SaveGDriveClientConfig(cfg maintenance.GDriveClientConfig) error {
	return b.c.GDrive.SaveClientConfig(cfg)
}

func (b *MaintenanceBinding) GetGDriveStatus() (*maintenance.GDriveStatus, error) {
	return b.c.GDrive.Status()
}

func (b *MaintenanceBinding) ConnectGDrive(ctx context.Context) (*maintenance.GDriveStatus, error) {
	return b.c.GDrive.Connect(ctx)
}

func (b *MaintenanceBinding) UploadGDriveBackup(ctx context.Context, backupPassphrase string) (*maintenance.GDriveBackupFile, error) {
	return b.c.GDrive.UploadEncryptedBackup(ctx, backupPassphrase)
}

func (b *MaintenanceBinding) ListGDriveBackups(ctx context.Context) ([]maintenance.GDriveBackupFile, error) {
	return b.c.GDrive.ListBackups(ctx)
}

func (b *MaintenanceBinding) RestoreGDriveBackup(ctx context.Context, fileID, backupPassphrase string) (*backup.BackupMetadata, error) {
	return b.c.GDrive.DownloadAndRestore(ctx, fileID, backupPassphrase)
}

func (b *MaintenanceBinding) DisconnectGDrive() error {
	return b.c.GDrive.Disconnect()
}
