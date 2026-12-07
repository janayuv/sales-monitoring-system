package config

import (
	"os"
	"path/filepath"
)

// Application metadata injected optionally at link time via -ldflags.
var (
	AppVersion         = "2.0.0"
	BuildDate          = "unknown"
	GitCommit          = "unknown"
	BuildNumber        = "0"
	UpdaterPublicKey   = ""
	DefaultUpdateBase  = "https://github.com/janayuv/sales-monitoring-system/releases/latest/download"
)

const (
	AppName           = "SalesMonitoringSystemNext"
	AppDisplayName    = "Sales Monitoring System Next"
	ProductIdentifier = "com.salesmonitor.next"

	// Financial & validation constants preserved from legacy config.rs
	GSTTolerancePaise    int64 = 5   // ₹0.05 tolerance in minor units
	DefaultPageSize      int   = 50
	MaxPageSize          int   = 500
	BackupIntervalDays   int   = 7
	MaxUploadSizeBytes   int64 = 50 * 1024 * 1024 // 50 MB
	MaxLogoBytes         int   = 2 * 1024 * 1024  // 2 MB
	PreMigRetentionCount int   = 5
	StorageDateFormat          = "2006-01-02"
)

// Paths holds resolved local application directories under the user profile.
type Paths struct {
	BaseDir     string
	DatabaseDir string
	BackupDir   string
	SnapshotDir string
	LogDir      string
	ExportDir   string
	UpdateDir   string
}

// ResolvePaths determines application directories under LocalAppData (Windows) or UserConfigDir.
func ResolvePaths() (Paths, error) {
	root := os.Getenv("LOCALAPPDATA")
	if root == "" {
		cfgDir, err := os.UserConfigDir()
		if err != nil {
			return Paths{}, err
		}
		root = cfgDir
	}
	base := filepath.Join(root, AppName)
	p := Paths{
		BaseDir:     base,
		DatabaseDir: filepath.Join(base, "databases"),
		BackupDir:   filepath.Join(base, "backups"),
		SnapshotDir: filepath.Join(base, "snapshots"),
		LogDir:      filepath.Join(base, "logs"),
		ExportDir:   filepath.Join(base, "exports"),
		UpdateDir:   filepath.Join(base, "updates"),
	}
	return p, nil
}

// EnsureDirectories creates restricted 0700 application subdirectories.
func (p Paths) EnsureDirectories() error {
	for _, d := range []string{p.BaseDir, p.DatabaseDir, p.BackupDir, p.SnapshotDir, p.LogDir, p.ExportDir, p.UpdateDir} {
		if d == "" {
			continue
		}
		if err := os.MkdirAll(d, 0o700); err != nil {
			return err
		}
	}
	return nil
}
