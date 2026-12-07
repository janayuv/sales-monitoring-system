package bindings

import (
	"context"

	"salesmonitor/backend/internal/app"
	"salesmonitor/backend/internal/services/updater"
)

// UpdaterBinding exposes release metadata, channel update checking, cryptographic verification,
// installer launching, and workspace app settings.
type UpdaterBinding struct {
	c *app.Container
}

func NewUpdaterBinding(c *app.Container) *UpdaterBinding { return &UpdaterBinding{c: c} }

func (b *UpdaterBinding) GetBuildConstants() updater.BuildConstants {
	return b.c.Updater.GetBuildConstants()
}

func (b *UpdaterBinding) CheckForUpdates(ctx context.Context, channel string) (*updater.UpdateInfo, error) {
	return b.c.Updater.CheckForUpdates(ctx, channel)
}

func (b *UpdaterBinding) DownloadAndStageUpdate(ctx context.Context) (*updater.UpdateInfo, error) {
	return b.c.Updater.DownloadAndStageUpdate(ctx)
}

func (b *UpdaterBinding) LaunchStagedInstaller(ctx context.Context) error {
	return b.c.Updater.LaunchStagedInstaller(ctx)
}

func (b *UpdaterBinding) GetAppSetting(ctx context.Context, key, defaultVal string) (string, error) {
	return b.c.Maintenance.GetAppSetting(ctx, key, defaultVal)
}

func (b *UpdaterBinding) SetAppSetting(ctx context.Context, key, value string) error {
	return b.c.Maintenance.SetAppSetting(ctx, key, value)
}
