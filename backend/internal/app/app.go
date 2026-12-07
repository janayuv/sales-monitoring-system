package app

import (
	"context"

	"salesmonitor/backend/internal/auth"
	"salesmonitor/backend/internal/config"
	"salesmonitor/backend/internal/database/connection"
	"salesmonitor/backend/internal/platform"
	"salesmonitor/backend/internal/services/audits"
	"salesmonitor/backend/internal/services/company"
	"salesmonitor/backend/internal/services/creditnotes"
	"salesmonitor/backend/internal/services/customers"
	"salesmonitor/backend/internal/services/dashboard"
	"salesmonitor/backend/internal/services/debitnotes"
	"salesmonitor/backend/internal/services/exports"
	"salesmonitor/backend/internal/services/imports"
	"salesmonitor/backend/internal/services/invoices"
	"salesmonitor/backend/internal/services/maintenance"
	"salesmonitor/backend/internal/services/parts"
	"salesmonitor/backend/internal/services/reports"
	"salesmonitor/backend/internal/services/suppliers"
	"salesmonitor/backend/internal/services/updater"
)

// Container owns the core backend services and lifecycle dependencies.
type Container struct {
	Paths       config.Paths
	DBManager   *connection.Manager
	CredStore   auth.SecretStore
	Auth        *auth.Service
	Maintenance *maintenance.Service
	GDrive      *maintenance.GDriveBackupService
	Company     *company.Service
	Customers   *customers.Service
	Suppliers   *suppliers.Service
	Parts       *parts.Service
	Imports     *imports.Service
	Invoices    *invoices.Service
	CreditNotes *creditnotes.Service
	DebitNotes  *debitnotes.Service
	Dashboard   *dashboard.Service
	Reports     *reports.Service
	Exports     *exports.Service
	Audits      *audits.Service
	Updater     *updater.Service
}

// NewContainer initializes desktop services with Windows Credential Manager, SQLCipher,
// Argon2id auth, AES-256-GCM backups, Google Drive OAuth, and Phase 2 operational modules.
func NewContainer(openBrowser func(string) error) (*Container, error) {
	paths, err := config.ResolvePaths()
	if err != nil {
		return nil, err
	}
	if err := paths.EnsureDirectories(); err != nil {
		return nil, err
	}

	dbMgr := connection.NewManager()
	credStore := platform.NewWinCredStore()
	authSvc := auth.NewService(paths, dbMgr, credStore)
	maintSvc := maintenance.NewService(paths, dbMgr, authSvc)
	gdriveSvc := maintenance.NewGDriveBackupService(paths, dbMgr, authSvc, maintSvc, credStore, openBrowser)

	return &Container{
		Paths:       paths,
		DBManager:   dbMgr,
		CredStore:   credStore,
		Auth:        authSvc,
		Maintenance: maintSvc,
		GDrive:      gdriveSvc,
		Company:     company.NewService(dbMgr, authSvc),
		Customers:   customers.NewService(dbMgr, authSvc),
		Suppliers:   suppliers.NewService(dbMgr, authSvc),
		Parts:       parts.NewService(dbMgr, authSvc),
		Imports:     imports.NewService(dbMgr, authSvc),
		Invoices:    invoices.NewService(dbMgr, authSvc),
		CreditNotes: creditnotes.NewService(dbMgr, authSvc),
		DebitNotes:  debitnotes.NewService(dbMgr, authSvc),
		Dashboard:   dashboard.NewService(dbMgr, authSvc),
		Reports:     reports.NewService(dbMgr, authSvc),
		Exports:     exports.NewService(dbMgr, authSvc),
		Audits:      audits.NewService(dbMgr, authSvc),
		Updater:     updater.NewService(paths, authSvc),
	}, nil
}

// Shutdown cleanly closes active databases and checkpoints WAL before process exit.
func (c *Container) Shutdown(ctx context.Context) error {
	return c.Auth.LockWorkspace(ctx)
}
