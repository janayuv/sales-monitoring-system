package bindings

import (
	"context"

	"salesmonitor/backend/internal/app"
	"salesmonitor/backend/internal/domain/models"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// DashboardBinding exposes KPI metrics and fiscal year lookups.
type DashboardBinding struct {
	c *app.Container
}

func NewDashboardBinding(c *app.Container) *DashboardBinding { return &DashboardBinding{c: c} }

func (b *DashboardBinding) GetFinancialYears(ctx context.Context) ([]models.FinancialYearRow, error) {
	return b.c.Dashboard.GetFinancialYears(ctx)
}

func (b *DashboardBinding) GetMetrics(ctx context.Context, dateFrom, dateTo string) (*models.DashboardMetrics, error) {
	return b.c.Dashboard.GetMetrics(ctx, dateFrom, dateTo)
}

// ReportBinding exposes 3-level Category and HSN GSTR-1 Table 12 drilldown reports.
type ReportBinding struct {
	c   *app.Container
	app *application.App
}

func NewReportBinding(c *app.Container) *ReportBinding { return &ReportBinding{c: c} }
func (b *ReportBinding) SetApp(a *application.App)    { b.app = a }

func (b *ReportBinding) GetCategoryReport(ctx context.Context, filter models.CategoryReportFilter) (*models.CategoryReportResult, error) {
	return b.c.Reports.GetCategoryReport(ctx, filter)
}

func (b *ReportBinding) GetCategoryCustomerBreakdown(ctx context.Context, filter models.CategoryReportFilter, categoryID *int64) ([]models.CategoryCustomerBreakdownRow, error) {
	return b.c.Reports.GetCategoryCustomerBreakdown(ctx, filter, categoryID)
}

func (b *ReportBinding) GetHSNReport(ctx context.Context, filter models.HsnReportFilter) (*models.HsnReportResult, error) {
	return b.c.Reports.GetHSNReport(ctx, filter)
}

func (b *ReportBinding) GetHSNItemBreakdown(ctx context.Context, filter models.HsnReportFilter, hsnCode string) ([]models.HsnItemBreakdownRow, error) {
	return b.c.Reports.GetHSNItemBreakdown(ctx, filter, hsnCode)
}

func (b *ReportBinding) GetHSNInvoiceBreakdown(ctx context.Context, filter models.HsnReportFilter, hsnCode, partCode string) ([]models.HsnInvoiceBreakdownRow, error) {
	return b.c.Reports.GetHSNInvoiceBreakdown(ctx, filter, hsnCode, partCode)
}

// ExportCategoryReportWithDialog prompts for .xlsx destination and exports Category sales summary.
func (b *ReportBinding) ExportCategoryReportWithDialog(ctx context.Context, filter models.CategoryReportFilter) (*models.ExportResult, error) {
	if b.app == nil {
		return nil, nil
	}
	chosen, err := b.app.Dialog.SaveFile().
		SetMessage("Export Category Sales Report").
		SetFilename("category_sales_report.xlsx").
		AddFilter("Excel Workbook (*.xlsx)", "*.xlsx").
		PromptForSingleSelection()
	if err != nil || chosen == "" {
		return nil, err
	}
	return b.c.Exports.ExportCategoryReportXLSX(ctx, filter, chosen)
}

// ExportHSNReportWithDialog prompts for .xlsx destination and exports GSTR-1 Table 12 HSN Summary.
func (b *ReportBinding) ExportHSNReportWithDialog(ctx context.Context, filter models.HsnReportFilter) (*models.ExportResult, error) {
	if b.app == nil {
		return nil, nil
	}
	chosen, err := b.app.Dialog.SaveFile().
		SetMessage("Export HSN Summary (GSTR-1 Table 12)").
		SetFilename("hsn_summary_table12.xlsx").
		AddFilter("Excel Workbook (*.xlsx)", "*.xlsx").
		PromptForSingleSelection()
	if err != nil || chosen == "" {
		return nil, err
	}
	return b.c.Exports.ExportHSNReportXLSX(ctx, filter, chosen)
}

// ExportBinding exposes Tally, Standard Excel, CSV, and PDF register exports.
type ExportBinding struct {
	c   *app.Container
	app *application.App
}

func NewExportBinding(c *app.Container) *ExportBinding { return &ExportBinding{c: c} }
func (b *ExportBinding) SetApp(a *application.App)    { b.app = a }

func (b *ExportBinding) QueryTallyRows(ctx context.Context, opts models.TallyExportOptions) ([]models.TallyExportRow, error) {
	return b.c.Exports.QueryTallyRows(ctx, opts)
}

func (b *ExportBinding) ExportTallyExcelWithDialog(ctx context.Context, opts models.TallyExportOptions) (*models.ExportResult, error) {
	if b.app == nil {
		return nil, nil
	}
	chosen, err := b.app.Dialog.SaveFile().
		SetMessage("Export Tally Import Excel").
		SetFilename("tally_sales_import.xlsx").
		AddFilter("Excel Workbook (*.xlsx)", "*.xlsx").
		PromptForSingleSelection()
	if err != nil || chosen == "" {
		return nil, err
	}
	return b.c.Exports.ExportTallyExcel(ctx, opts, chosen)
}

func (b *ExportBinding) ExportStandardExcelWithDialog(ctx context.Context, opts models.TallyExportOptions) (*models.ExportResult, error) {
	if b.app == nil {
		return nil, nil
	}
	chosen, err := b.app.Dialog.SaveFile().
		SetMessage("Export Standard Excel").
		SetFilename("sales_register_export.xlsx").
		AddFilter("Excel Workbook (*.xlsx)", "*.xlsx").
		PromptForSingleSelection()
	if err != nil || chosen == "" {
		return nil, err
	}
	return b.c.Exports.ExportStandardExcel(ctx, opts, chosen)
}

func (b *ExportBinding) ExportCSVWithDialog(ctx context.Context, opts models.TallyExportOptions) (*models.ExportResult, error) {
	if b.app == nil {
		return nil, nil
	}
	chosen, err := b.app.Dialog.SaveFile().
		SetMessage("Export Sales Register CSV").
		SetFilename("sales_register_export.csv").
		AddFilter("CSV File (*.csv)", "*.csv").
		PromptForSingleSelection()
	if err != nil || chosen == "" {
		return nil, err
	}
	return b.c.Exports.ExportCSV(ctx, opts, chosen)
}

func (b *ExportBinding) ExportPDFWithDialog(ctx context.Context, opts models.TallyExportOptions) (*models.ExportResult, error) {
	if b.app == nil {
		return nil, nil
	}
	chosen, err := b.app.Dialog.SaveFile().
		SetMessage("Export Printable PDF Report").
		SetFilename("sales_register_report.pdf").
		AddFilter("PDF Document (*.pdf)", "*.pdf").
		PromptForSingleSelection()
	if err != nil || chosen == "" {
		return nil, err
	}
	return b.c.Exports.ExportPDF(ctx, opts, chosen)
}

// AuditBinding exposes GSTR-1 reconciliation, IRP E-Invoice IRN verification, and Statutory CA Audit engines.
type AuditBinding struct {
	c   *app.Container
	app *application.App
}

func NewAuditBinding(c *app.Container) *AuditBinding { return &AuditBinding{c: c} }
func (b *AuditBinding) SetApp(a *application.App)   { b.app = a }

func (b *AuditBinding) RunGstr1AuditWithDialog(ctx context.Context, dateFrom, dateTo string, tolerance float64) (*models.AuditReconciliationResult, error) {
	if b.app == nil {
		return nil, nil
	}
	chosen, err := b.app.Dialog.OpenFile().
		SetTitle("Select GST Portal GSTR-1 File (JSON, CSV, Excel)").
		AddFilter("GSTR-1 Files (*.json, *.csv, *.xlsx)", "*.json;*.csv;*.xlsx").
		PromptForSingleSelection()
	if err != nil || chosen == "" {
		return nil, err
	}
	return b.c.Audits.RunGstr1Audit(ctx, dateFrom, dateTo, chosen, tolerance)
}

func (b *AuditBinding) RunEInvoiceAuditWithDialog(ctx context.Context, dateFrom, dateTo string, tolerance float64) (*models.AuditReconciliationResult, error) {
	if b.app == nil {
		return nil, nil
	}
	chosen, err := b.app.Dialog.OpenFile().
		SetTitle("Select IRP E-Invoice Download (JSON, CSV, Excel)").
		AddFilter("E-Invoice Files (*.json, *.csv, *.xlsx)", "*.json;*.csv;*.xlsx").
		PromptForSingleSelection()
	if err != nil || chosen == "" {
		return nil, err
	}
	return b.c.Audits.RunEInvoiceAudit(ctx, dateFrom, dateTo, chosen, tolerance)
}

func (b *AuditBinding) RunProfessionalAudit(ctx context.Context, dateFrom, dateTo, samplingMethod string, materialityThreshold float64) (*models.ProfessionalAuditReport, error) {
	return b.c.Audits.RunProfessionalAudit(ctx, dateFrom, dateTo, samplingMethod, materialityThreshold)
}

func (b *AuditBinding) ExportReconCSVWithDialog(ctx context.Context, res models.AuditReconciliationResult) (string, error) {
	if b.app == nil {
		return "", nil
	}
	chosen, err := b.app.Dialog.SaveFile().
		SetMessage("Save Reconciliation Audit CSV").
		SetFilename(res.AuditType + "_reconciliation.csv").
		AddFilter("CSV File (*.csv)", "*.csv").
		PromptForSingleSelection()
	if err != nil || chosen == "" {
		return "", err
	}
	if err := b.c.Audits.ExportReconCSV(ctx, res, chosen); err != nil {
		return "", err
	}
	return chosen, nil
}

func (b *AuditBinding) ExportFindingsCSVWithDialog(ctx context.Context, findings []models.StatutoryFinding) (string, error) {
	if b.app == nil {
		return "", nil
	}
	chosen, err := b.app.Dialog.SaveFile().
		SetMessage("Save Statutory Audit Findings CSV").
		SetFilename("ca_audit_findings.csv").
		AddFilter("CSV File (*.csv)", "*.csv").
		PromptForSingleSelection()
	if err != nil || chosen == "" {
		return "", err
	}
	if err := b.c.Audits.ExportFindingsCSV(ctx, findings, chosen); err != nil {
		return "", err
	}
	return chosen, nil
}
