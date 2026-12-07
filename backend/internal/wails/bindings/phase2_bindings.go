package bindings

import (
	"context"

	"salesmonitor/backend/internal/app"
	"salesmonitor/backend/internal/domain/models"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// CompanyBinding exposes Company Profile CRUD and native logo selection.
type CompanyBinding struct {
	c   *app.Container
	app *application.App
}

func NewCompanyBinding(c *app.Container) *CompanyBinding { return &CompanyBinding{c: c} }
func (b *CompanyBinding) SetApp(a *application.App)      { b.app = a }

func (b *CompanyBinding) GetProfile(ctx context.Context) (*models.CompanyProfile, error) {
	return b.c.Company.GetProfile(ctx)
}

func (b *CompanyBinding) SaveProfile(ctx context.Context, p models.CompanyProfile) (*models.CompanyProfile, error) {
	return b.c.Company.SaveProfile(ctx, p)
}

// PickLogoAsDataURL opens a native OS file picker for PNG/JPG/SVG and returns a validated data URL.
func (b *CompanyBinding) PickLogoAsDataURL() (string, error) {
	if b.app == nil {
		return "", nil
	}
	chosen, err := b.app.Dialog.OpenFile().
		SetTitle("Select Company Logo").
		AddFilter("Images (*.png, *.jpg, *.jpeg, *.svg)", "*.png;*.jpg;*.jpeg;*.svg").
		PromptForSingleSelection()
	if err != nil || chosen == "" {
		return "", err
	}
	return b.c.Company.ReadLogoAsDataURL(chosen)
}

// CustomerBinding exposes Customer Master CRUD, categories, and bulk Excel/CSV import.
type CustomerBinding struct {
	c   *app.Container
	app *application.App
}

func NewCustomerBinding(c *app.Container) *CustomerBinding { return &CustomerBinding{c: c} }
func (b *CustomerBinding) SetApp(a *application.App)       { b.app = a }

func (b *CustomerBinding) ListCustomers(ctx context.Context) ([]models.CustomerMasterRow, error) {
	return b.c.Customers.ListCustomers(ctx)
}

func (b *CustomerBinding) ListCategories(ctx context.Context) ([]models.CustomerCategory, error) {
	return b.c.Customers.ListCategories(ctx)
}

func (b *CustomerBinding) CreateCategory(ctx context.Context, name string) (*models.CustomerCategory, error) {
	return b.c.Customers.CreateCategory(ctx, name)
}

func (b *CustomerBinding) DeleteCategory(ctx context.Context, id int64) error {
	return b.c.Customers.DeleteCategory(ctx, id)
}

func (b *CustomerBinding) CreateCustomer(ctx context.Context, p models.CustomerMasterPayload) (*models.CustomerMasterRow, error) {
	return b.c.Customers.CreateCustomer(ctx, p)
}

func (b *CustomerBinding) UpdateCustomer(ctx context.Context, p models.CustomerMasterPayload) (*models.CustomerMasterRow, error) {
	return b.c.Customers.UpdateCustomer(ctx, p)
}

func (b *CustomerBinding) ExportTemplate() (string, error) {
	if b.app == nil {
		return "", nil
	}
	chosen, err := b.app.Dialog.SaveFile().
		SetFilename("customer_master_template.xlsx").
		AddFilter("Excel Workbook (*.xlsx)", "*.xlsx").
		PromptForSingleSelection()
	if err != nil || chosen == "" {
		return "", err
	}
	if err := b.c.Customers.ExportTemplate(chosen); err != nil {
		return "", err
	}
	return chosen, nil
}

// PickAndPreviewImport opens a file picker for a Customer Master spreadsheet and previews inserts/updates.
func (b *CustomerBinding) PickAndPreviewImport(ctx context.Context) (string, *models.CustomerImportPreview, error) {
	if b.app == nil {
		return "", nil, nil
	}
	chosen, err := b.app.Dialog.OpenFile().
		SetTitle("Select Customer Master Spreadsheet").
		AddFilter("Spreadsheets (*.xlsx, *.xls, *.csv)", "*.xlsx;*.xls;*.csv").
		PromptForSingleSelection()
	if err != nil || chosen == "" {
		return "", nil, err
	}
	prev, err := b.c.Customers.PreviewImport(ctx, chosen)
	return chosen, prev, err
}

func (b *CustomerBinding) PreviewImportFile(ctx context.Context, filePath string) (*models.CustomerImportPreview, error) {
	return b.c.Customers.PreviewImport(ctx, filePath)
}

func (b *CustomerBinding) CommitImportFile(ctx context.Context, filePath string) (*models.CustomerImportResult, error) {
	return b.c.Customers.CommitImport(ctx, filePath)
}

// CatalogBinding exposes Supplier and Part Search queries.
type CatalogBinding struct {
	c *app.Container
}

func NewCatalogBinding(c *app.Container) *CatalogBinding { return &CatalogBinding{c: c} }

func (b *CatalogBinding) ListSuppliers(ctx context.Context) ([]models.SupplierRow, error) {
	return b.c.Suppliers.ListSuppliers(ctx)
}

func (b *CatalogBinding) SearchParts(ctx context.Context, query string, supplierID *int64, dateFrom, dateTo string) ([]models.PartSearchResult, error) {
	return b.c.Parts.SearchParts(ctx, query, supplierID, dateFrom, dateTo)
}

func (b *CatalogBinding) GetPartInvoiceHistory(ctx context.Context, partCode, dateFrom, dateTo string) ([]models.PartInvoiceHistoryRow, error) {
	return b.c.Parts.GetPartInvoiceHistory(ctx, partCode, dateFrom, dateTo)
}

func (b *CatalogBinding) GetPartPriceHistory(ctx context.Context, itemID int64) ([]models.PartPriceHistoryRow, error) {
	return b.c.Parts.GetPartPriceHistory(ctx, itemID)
}

// ImportBinding exposes ERP Sales Import Wizard, Templates, ReSync, Batch Rollback, and HSN Recovery.
type ImportBinding struct {
	c   *app.Container
	app *application.App
}

func NewImportBinding(c *app.Container) *ImportBinding { return &ImportBinding{c: c} }
func (b *ImportBinding) SetApp(a *application.App)     { b.app = a }

func (b *ImportBinding) ListTemplates(ctx context.Context) ([]models.ImportTemplate, error) {
	return b.c.Imports.ListTemplates(ctx)
}

func (b *ImportBinding) SaveTemplate(ctx context.Context, tpl models.ImportTemplate) (*models.ImportTemplate, error) {
	return b.c.Imports.SaveTemplate(ctx, tpl)
}

func (b *ImportBinding) DeleteTemplate(ctx context.Context, templateID int64) error {
	return b.c.Imports.DeleteTemplate(ctx, templateID)
}

func (b *ImportBinding) InspectSpreadsheetHeaders(ctx context.Context, filePath string, headerRowIndex int, dataStartRowIndex int, templateID int64) (*models.SpreadsheetInspection, error) {
	return b.c.Imports.InspectSpreadsheetHeaders(ctx, filePath, headerRowIndex, dataStartRowIndex, templateID)
}

func (b *ImportBinding) PickSalesSpreadsheet() (string, error) {
	if b.app == nil {
		return "", nil
	}
	return b.app.Dialog.OpenFile().
		SetTitle("Select ERP Sales Spreadsheet").
		AddFilter("Spreadsheets (*.xlsx, *.xls, *.csv)", "*.xlsx;*.xls;*.csv").
		PromptForSingleSelection()
}

func (b *ImportBinding) PreviewSalesImport(ctx context.Context, filePath string, templateID int64) (*models.ImportPreview, error) {
	return b.c.Imports.PreviewSalesImport(ctx, filePath, templateID)
}

func (b *ImportBinding) PreviewSalesImportWithTemplate(ctx context.Context, filePath string, tpl models.ImportTemplate) (*models.ImportPreview, error) {
	return b.c.Imports.PreviewSalesImportWithTemplate(ctx, filePath, tpl)
}

func (b *ImportBinding) CommitSalesImport(ctx context.Context, filePath string, templateID int64, mode models.ImportMode) (*models.ImportResult, error) {
	return b.c.Imports.CommitSalesImport(ctx, filePath, templateID, mode)
}

func (b *ImportBinding) CommitSalesImportWithTemplate(ctx context.Context, filePath string, tpl models.ImportTemplate, mode models.ImportMode) (*models.ImportResult, error) {
	return b.c.Imports.CommitSalesImportWithTemplate(ctx, filePath, tpl, mode)
}

func (b *ImportBinding) ListBatches(ctx context.Context) ([]models.ImportBatchSummary, error) {
	return b.c.Imports.ListBatches(ctx)
}

func (b *ImportBinding) RollbackBatch(ctx context.Context, batchID int64) error {
	return b.c.Imports.RollbackBatch(ctx, batchID)
}

func (b *ImportBinding) RecoverHSNFromSpreadsheet(ctx context.Context, filePath string, templateID int64) (*models.HSNRecoveryReport, error) {
	return b.c.Imports.RecoverHSNFromSpreadsheet(ctx, filePath, templateID)
}

// InvoiceBinding exposes Outward Register queries, details, controlled edits, bulk verify, and audit logs.
type InvoiceBinding struct {
	c *app.Container
}

func NewInvoiceBinding(c *app.Container) *InvoiceBinding { return &InvoiceBinding{c: c} }

func (b *InvoiceBinding) ListPaginated(ctx context.Context, filter models.InvoiceFilter) (*models.InvoicePageResult, error) {
	return b.c.Invoices.ListPaginated(ctx, filter)
}

func (b *InvoiceBinding) GetDetails(ctx context.Context, invoiceNumber string) (*models.InvoiceDetails, error) {
	return b.c.Invoices.GetDetails(ctx, invoiceNumber)
}

func (b *InvoiceBinding) ValidateEditEligibility(ctx context.Context, invoiceNumber string) error {
	return b.c.Invoices.ValidateEditEligibility(ctx, invoiceNumber)
}

func (b *InvoiceBinding) UpdateStatus(ctx context.Context, invoiceNumber, newStatus string) error {
	return b.c.Invoices.UpdateStatus(ctx, invoiceNumber, newStatus)
}

func (b *InvoiceBinding) UpdateRecord(ctx context.Context, payload models.InvoiceUpdatePayload) error {
	return b.c.Invoices.UpdateRecord(ctx, payload)
}

func (b *InvoiceBinding) BulkVerify(ctx context.Context, sel models.BulkSelectionPayload) (*models.BulkActionResult, error) {
	return b.c.Invoices.BulkVerify(ctx, sel)
}

func (b *InvoiceBinding) DeleteRecord(ctx context.Context, invoiceNumber string) error {
	return b.c.Invoices.DeleteRecord(ctx, invoiceNumber)
}

func (b *InvoiceBinding) GetAuditLogs(ctx context.Context, tableName, recordID string) ([]models.AuditLogRow, error) {
	return b.c.Invoices.GetAuditLogs(ctx, tableName, recordID)
}
