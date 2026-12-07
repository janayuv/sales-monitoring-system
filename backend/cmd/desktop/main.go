package main

import (
	"context"
	"log"
	"net/http"

	assets "salesmonitor"
	"salesmonitor/backend/internal/app"
	"salesmonitor/backend/internal/config"
	"salesmonitor/backend/internal/wails/bindings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func main() {
	var wailsApp *application.App

	container, err := app.NewContainer(func(authURL string) error {
		return wailsApp.Browser.OpenURL(authURL)
	})
	if err != nil {
		log.Fatalf("failed to initialize application container: %v", err)
	}
	defer func() {
		_ = container.Shutdown(context.Background())
	}()

	workspaceBinding := bindings.NewWorkspaceBinding(container)
	maintenanceBinding := bindings.NewMaintenanceBinding(container)
	companyBinding := bindings.NewCompanyBinding(container)
	customerBinding := bindings.NewCustomerBinding(container)
	catalogBinding := bindings.NewCatalogBinding(container)
	importBinding := bindings.NewImportBinding(container)
	invoiceBinding := bindings.NewInvoiceBinding(container)
	creditNoteBinding := bindings.NewCreditNoteBinding(container)
	debitNoteBinding := bindings.NewDebitNoteBinding(container)
	dashboardBinding := bindings.NewDashboardBinding(container)
	reportBinding := bindings.NewReportBinding(container)
	exportBinding := bindings.NewExportBinding(container)
	auditBinding := bindings.NewAuditBinding(container)
	updaterBinding := bindings.NewUpdaterBinding(container)

	wailsApp = application.New(application.Options{
		Name:        config.AppDisplayName,
		Description: "Enterprise GST Sales Monitoring, Revisions & Compliance Desktop System",
		Services: []application.Service{
			application.NewService(workspaceBinding),
			application.NewService(maintenanceBinding),
			application.NewService(companyBinding),
			application.NewService(customerBinding),
			application.NewService(catalogBinding),
			application.NewService(importBinding),
			application.NewService(invoiceBinding),
			application.NewService(creditNoteBinding),
			application.NewService(debitNoteBinding),
			application.NewService(dashboardBinding),
			application.NewService(reportBinding),
			application.NewService(exportBinding),
			application.NewService(auditBinding),
			application.NewService(updaterBinding),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets.Frontend),
			Middleware: func(next http.Handler) http.Handler {
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					// Strict Content-Security-Policy and WebView hardening headers
					w.Header().Set("Content-Security-Policy",
						"default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; font-src 'self' data:; connect-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'")
					w.Header().Set("X-Content-Type-Options", "nosniff")
					next.ServeHTTP(w, r)
				})
			},
		},
		Windows: application.WindowsOptions{
			WndProcInterceptor: nil,
		},
	})

	maintenanceBinding.SetApp(wailsApp)
	companyBinding.SetApp(wailsApp)
	customerBinding.SetApp(wailsApp)
	importBinding.SetApp(wailsApp)
	creditNoteBinding.SetApp(wailsApp)
	debitNoteBinding.SetApp(wailsApp)
	reportBinding.SetApp(wailsApp)
	exportBinding.SetApp(wailsApp)
	auditBinding.SetApp(wailsApp)

	wailsApp.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            config.AppDisplayName,
		Width:            1360,
		Height:           840,
		MinWidth:         1024,
		MinHeight:        680,
		DevToolsEnabled:  false,
		BackgroundColour: application.NewRGB(15, 23, 42),
		URL:              "/",
	})

	if err := wailsApp.Run(); err != nil {
		log.Fatalf("application runtime error: %v", err)
	}
}
