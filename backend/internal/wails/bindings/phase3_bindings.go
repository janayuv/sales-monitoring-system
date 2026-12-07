package bindings

import (
	"context"
	"fmt"

	"salesmonitor/backend/internal/app"
	"salesmonitor/backend/internal/domain/models"
	"salesmonitor/backend/internal/services/debitnotes"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// CreditNoteBinding exposes Customer Credit Note lifecycle, editing, printing, and export operations.
type CreditNoteBinding struct {
	c   *app.Container
	app *application.App
}

func NewCreditNoteBinding(c *app.Container) *CreditNoteBinding { return &CreditNoteBinding{c: c} }
func (b *CreditNoteBinding) SetApp(a *application.App)         { b.app = a }

func (b *CreditNoteBinding) ListCreditNotes(ctx context.Context, includeDeleted bool) ([]models.CreditNoteListRow, error) {
	return b.c.CreditNotes.ListCreditNotes(ctx, includeDeleted)
}

func (b *CreditNoteBinding) GetDetails(ctx context.Context, cnNo string) (*models.CreditNoteDetails, error) {
	return b.c.CreditNotes.GetDetails(ctx, cnNo)
}

func (b *CreditNoteBinding) GenerateCreditNote(ctx context.Context, invoiceNumber, cnDate string, remarks, reason *string) (*models.CreditNoteDetails, error) {
	return b.c.CreditNotes.GenerateCreditNote(ctx, invoiceNumber, cnDate, remarks, reason)
}

func (b *CreditNoteBinding) UpdateRecord(ctx context.Context, payload models.CreditNoteUpdatePayload) (*models.CreditNoteDetails, error) {
	return b.c.CreditNotes.UpdateRecord(ctx, payload)
}

func (b *CreditNoteBinding) SubmitForReview(ctx context.Context, cnNo string) (*models.CreditNoteDetails, error) {
	return b.c.CreditNotes.SubmitForReview(ctx, cnNo)
}

func (b *CreditNoteBinding) RejectToDraft(ctx context.Context, cnNo string) (*models.CreditNoteDetails, error) {
	return b.c.CreditNotes.RejectToDraft(ctx, cnNo)
}

func (b *CreditNoteBinding) ApproveRecord(ctx context.Context, cnNo string) (*models.CreditNoteDetails, error) {
	return b.c.CreditNotes.ApproveRecord(ctx, cnNo)
}

func (b *CreditNoteBinding) MarkExported(ctx context.Context, cnNo string) (*models.CreditNoteDetails, error) {
	return b.c.CreditNotes.MarkExported(ctx, cnNo)
}

func (b *CreditNoteBinding) SoftDelete(ctx context.Context, cnNo, typedConfirmation string) error {
	return b.c.CreditNotes.SoftDelete(ctx, cnNo, typedConfirmation)
}

func (b *CreditNoteBinding) RestoreRecord(ctx context.Context, cnNo string) (*models.CreditNoteDetails, error) {
	return b.c.CreditNotes.RestoreRecord(ctx, cnNo)
}

func (b *CreditNoteBinding) LogPrint(ctx context.Context, cnNo, eventType string) (int, error) {
	return b.c.CreditNotes.LogPrint(ctx, cnNo, eventType)
}

// ExportEInvoiceJSONWithDialog prompts for a .json destination and exports E-Invoice payloads for the specified CN numbers.
func (b *CreditNoteBinding) ExportEInvoiceJSONWithDialog(ctx context.Context, cnNumbers []string) (int, error) {
	if b.app == nil {
		return 0, nil
	}
	chosen, err := b.app.Dialog.SaveFile().
		SetMessage("Export Credit Notes E-Invoice JSON").
		SetFilename("credit_notes_einvoice.json").
		AddFilter("JSON (*.json)", "*.json").
		PromptForSingleSelection()
	if err != nil || chosen == "" {
		return 0, err
	}
	return b.c.CreditNotes.ExportEInvoiceJSON(ctx, chosen, cnNumbers)
}

// ExportCreditNoteXLSXWithDialog prompts for a .xlsx path and writes a formatted single Credit Note workbook.
func (b *CreditNoteBinding) ExportCreditNoteXLSXWithDialog(ctx context.Context, cnNo string) (string, error) {
	if b.app == nil {
		return "", nil
	}
	chosen, err := b.app.Dialog.SaveFile().
		SetMessage(fmt.Sprintf("Export Credit Note %s to Excel", cnNo)).
		SetFilename(cnNo + ".xlsx").
		AddFilter("Excel Workbook (*.xlsx)", "*.xlsx").
		PromptForSingleSelection()
	if err != nil || chosen == "" {
		return "", err
	}
	if err := b.c.CreditNotes.ExportCreditNoteXLSX(ctx, cnNo, chosen); err != nil {
		return "", err
	}
	return chosen, nil
}

// DebitNoteBinding exposes Customer Price Master, Revisions, Recovery Simulation, and Customer Debit Notes.
type DebitNoteBinding struct {
	c   *app.Container
	app *application.App
}

func NewDebitNoteBinding(c *app.Container) *DebitNoteBinding { return &DebitNoteBinding{c: c} }
func (b *DebitNoteBinding) SetApp(a *application.App)        { b.app = a }

func (b *DebitNoteBinding) GetCustomerParts(ctx context.Context, customerID int64) ([]models.CustomerPartRow, error) {
	return b.c.DebitNotes.GetCustomerParts(ctx, customerID)
}

func (b *DebitNoteBinding) GetAllItems(ctx context.Context) ([]models.CustomerPartRow, error) {
	return b.c.DebitNotes.GetAllItems(ctx)
}

func (b *DebitNoteBinding) GetPriceMaster(ctx context.Context, customerID int64) ([]models.CustomerPriceMasterRow, error) {
	return b.c.DebitNotes.GetPriceMaster(ctx, customerID)
}

func (b *DebitNoteBinding) SavePriceMaster(ctx context.Context, input debitnotes.SavePriceMasterInput) (*models.CustomerPriceMasterRow, error) {
	return b.c.DebitNotes.SavePriceMaster(ctx, input)
}

func (b *DebitNoteBinding) GetPriceHistory(ctx context.Context, customerID int64, partNumber string) ([]models.CustomerPriceHistoryRow, error) {
	return b.c.DebitNotes.GetPriceHistory(ctx, customerID, partNumber)
}

// ExportRevisionTemplateWithDialog opens a Save File dialog and exports an Excel price revision template for a customer.
func (b *DebitNoteBinding) ExportRevisionTemplateWithDialog(ctx context.Context, customerID int64) (string, error) {
	if b.app == nil {
		return "", nil
	}
	chosen, err := b.app.Dialog.SaveFile().
		SetMessage("Save Customer Price Revision Template").
		SetFilename("customer_price_revision_template.xlsx").
		AddFilter("Excel Workbook (*.xlsx)", "*.xlsx").
		PromptForSingleSelection()
	if err != nil || chosen == "" {
		return "", err
	}
	if err := b.c.DebitNotes.ExportRevisionTemplate(ctx, customerID, chosen); err != nil {
		return "", err
	}
	return chosen, nil
}

// ParseRevisionExcelWithDialog prompts for an Excel/CSV price revision sheet and validates its lines.
func (b *DebitNoteBinding) ParseRevisionExcelWithDialog(ctx context.Context, customerID int64) (*models.CustomerPriceRevisionParseResult, error) {
	if b.app == nil {
		return nil, nil
	}
	chosen, err := b.app.Dialog.OpenFile().
		SetTitle("Import Customer Price Revision Spreadsheet").
		AddFilter("Spreadsheets (*.xlsx, *.xls, *.csv)", "*.xlsx;*.xls;*.csv").
		PromptForSingleSelection()
	if err != nil || chosen == "" {
		return nil, err
	}
	return b.c.DebitNotes.ParseRevisionExcel(ctx, customerID, chosen)
}

func (b *DebitNoteBinding) CreatePriceRevision(ctx context.Context, input debitnotes.CreatePriceRevisionInput) (*models.CustomerPriceRevisionRow, error) {
	return b.c.DebitNotes.CreatePriceRevision(ctx, input)
}

func (b *DebitNoteBinding) ListPriceRevisions(ctx context.Context, customerID int64) ([]models.CustomerPriceRevisionRow, error) {
	return b.c.DebitNotes.ListPriceRevisions(ctx, customerID)
}

func (b *DebitNoteBinding) GetRevisionItems(ctx context.Context, revisionID int64) ([]models.CustomerPriceRevisionInputItem, error) {
	return b.c.DebitNotes.GetRevisionItems(ctx, revisionID)
}

func (b *DebitNoteBinding) SimulateRecovery(ctx context.Context, input debitnotes.SimulateRecoveryInput) (*models.CustomerDebitNoteSimulation, error) {
	return b.c.DebitNotes.SimulateRecovery(ctx, input)
}

func (b *DebitNoteBinding) GenerateDebitNote(ctx context.Context, input models.GenerateCustomerDebitNoteInput) (*models.CustomerDebitNoteDetails, error) {
	return b.c.DebitNotes.GenerateDebitNote(ctx, input)
}

func (b *DebitNoteBinding) ListDebitNotes(ctx context.Context, customerID int64, status, search string) ([]models.CustomerDebitNoteRow, error) {
	return b.c.DebitNotes.ListDebitNotes(ctx, customerID, status, search)
}

func (b *DebitNoteBinding) GetDebitNoteDetails(ctx context.Context, debitNoteID int64) (*models.CustomerDebitNoteDetails, error) {
	return b.c.DebitNotes.GetDebitNoteDetails(ctx, debitNoteID)
}

func (b *DebitNoteBinding) UpdateDebitNoteLines(ctx context.Context, debitNoteID int64, keepMapIDs []int64) (*models.CustomerDebitNoteDetails, error) {
	return b.c.DebitNotes.UpdateDebitNoteLines(ctx, debitNoteID, keepMapIDs)
}

func (b *DebitNoteBinding) UpdateDebitNoteStatus(ctx context.Context, debitNoteID int64, targetStatus, comments string) (*models.CustomerDebitNoteDetails, error) {
	return b.c.DebitNotes.UpdateDebitNoteStatus(ctx, debitNoteID, targetStatus, comments)
}

func (b *DebitNoteBinding) CancelDebitNote(ctx context.Context, debitNoteID int64, reason string) (*models.CustomerDebitNoteDetails, error) {
	return b.c.DebitNotes.CancelDebitNote(ctx, debitNoteID, reason)
}

func (b *DebitNoteBinding) RecordPayment(ctx context.Context, debitNoteID int64, amount float64, reference string) (*models.CustomerDebitNoteDetails, error) {
	return b.c.DebitNotes.RecordPayment(ctx, debitNoteID, amount, reference)
}

func (b *DebitNoteBinding) GetReports(ctx context.Context, reportType string, customerID int64, fromDate, toDate string) ([]models.CustomerDebitNoteReportRow, error) {
	return b.c.DebitNotes.GetReports(ctx, reportType, customerID, fromDate, toDate)
}
