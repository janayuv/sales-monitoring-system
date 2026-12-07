package models

// CreditNoteStatus enumerates allowed Credit Note workflow stages.
type CreditNoteStatus string

const (
	CreditNoteDraft    CreditNoteStatus = "Draft"
	CreditNoteReview   CreditNoteStatus = "Review"
	CreditNoteApproved CreditNoteStatus = "Approved"
	CreditNoteExported CreditNoteStatus = "Exported"
)

// CreditNoteHeader represents a Credit Note record with frozen statutory snapshots.
type CreditNoteHeader struct {
	ID                    int64            `json:"id"`
	CreditNoteNumber      string           `json:"credit_note_number"`
	InvoiceNumber         string           `json:"invoice_number"`
	CustomerID            int64            `json:"customer_id"`
	CreditNoteDate        string           `json:"credit_note_date"`
	Status                CreditNoteStatus `json:"status"`
	Reason                *string          `json:"reason"`
	Remarks               *string          `json:"remarks"`
	RevisionNo            int              `json:"revision_no"`
	SnapshotVersion       int              `json:"snapshot_version"`
	IsDeleted             bool             `json:"is_deleted"`
	DeletedAt             *string          `json:"deleted_at"`
	DeletedBy             *string          `json:"deleted_by"`
	SubmittedAt           *string          `json:"submitted_at"`
	SubmittedBy           *string          `json:"submitted_by"`
	ApprovedAt            *string          `json:"approved_at"`
	ApprovedBy            *string          `json:"approved_by"`
	ExportedAt            *string          `json:"exported_at"`
	ExportedBy            *string          `json:"exported_by"`
	PrintCount            int              `json:"print_count"`
	FrozenCompanyName     *string          `json:"frozen_company_name"`
	FrozenCompanyAddress  *string          `json:"frozen_company_address"`
	FrozenCompanyGSTIN    *string          `json:"frozen_company_gstin"`
	FrozenCompanyPAN      *string          `json:"frozen_company_pan"`
	FrozenCustomerName    *string          `json:"frozen_customer_name"`
	FrozenCustomerAddress *string          `json:"frozen_customer_address"`
	FrozenCustomerGSTIN   *string          `json:"frozen_customer_gstin"`
	FrozenCustomerPAN     *string          `json:"frozen_customer_pan"`
	FrozenCustomerState   *string          `json:"frozen_customer_state"`
	FrozenCustomerPincode *string          `json:"frozen_customer_pincode"`
	FrozenPlaceOfSupply   *string          `json:"frozen_place_of_supply"`
	FrozenCurrency        string           `json:"frozen_currency"`
	CreatedBy             string           `json:"created_by"`
	CreatedAt             string           `json:"created_at"`
	UpdatedAt             string           `json:"updated_at"`
}

// CreditNoteItemRow represents one credited invoice item computed in integer paise.
type CreditNoteItemRow struct {
	ID                  int64   `json:"id"`
	CreditNoteNumber    string  `json:"credit_note_number"`
	InvoiceItemID       int64   `json:"invoice_item_id"`
	PartCode            string  `json:"part_code"`
	FrozenUnitOfMeasure string  `json:"frozen_unit_of_measure"`
	Quantity            float64 `json:"quantity"`
	RatePreUnit         float64 `json:"rate_pre_unit"`
	AssessableValue     float64 `json:"assessable_value"`
	CGSTRate            float64 `json:"cgst_rate"`
	CGSTAmount          float64 `json:"cgst_amount"`
	SGSTRate            float64 `json:"sgst_rate"`
	SGSTAmount          float64 `json:"sgst_amount"`
	IGSTRate            float64 `json:"igst_rate"`
	IGSTAmount          float64 `json:"igst_amount"`
	TotalValue          float64 `json:"total_value"`
	OriginalQuantity    float64 `json:"original_quantity"`
	OriginalRatePreUnit float64 `json:"original_rate_pre_unit"`
}

// CreditNoteTaxSummary holds rolled-up totals for a Credit Note.
type CreditNoteTaxSummary struct {
	TotalTaxable float64 `json:"total_taxable"`
	TotalCGST    float64 `json:"total_cgst"`
	TotalSGST    float64 `json:"total_sgst"`
	TotalIGST    float64 `json:"total_igst"`
	TotalValue   float64 `json:"total_value"`
}

// CreditNoteCapabilities describes backend-enforced permissions for the current session + status.
type CreditNoteCapabilities struct {
	CanEdit    bool `json:"can_edit"`
	CanSubmit  bool `json:"can_submit"`
	CanApprove bool `json:"can_approve"`
	CanReject  bool `json:"can_reject"`
	CanExport  bool `json:"can_export"`
	CanDelete  bool `json:"can_delete"`
	CanRestore bool `json:"can_restore"`
	CanPrint   bool `json:"can_print"`
}

// CreditNoteListRow summarizes a Credit Note in the register list.
type CreditNoteListRow struct {
	ID               int64            `json:"id"`
	CreditNoteNumber string           `json:"credit_note_number"`
	InvoiceNumber    string           `json:"invoice_number"`
	CustomerName     string           `json:"customer_name"`
	CreditNoteDate   string           `json:"credit_note_date"`
	Status           CreditNoteStatus `json:"status"`
	RevisionNo       int              `json:"revision_no"`
	PrintCount       int              `json:"print_count"`
	IsDeleted        bool             `json:"is_deleted"`
	TotalTaxable     float64          `json:"total_taxable"`
	TotalTax         float64          `json:"total_tax"`
	TotalValue       float64          `json:"total_value"`
}

// CreditNoteDetails bundles header, line items, live tax summary, and capabilities.
type CreditNoteDetails struct {
	Header       CreditNoteHeader       `json:"header"`
	Items        []CreditNoteItemRow    `json:"items"`
	TaxSummary   CreditNoteTaxSummary   `json:"tax_summary"`
	Capabilities CreditNoteCapabilities `json:"capabilities"`
}

// CreditNoteItemUpdatePayload carries controlled edits to a line item.
type CreditNoteItemUpdatePayload struct {
	InvoiceItemID int64   `json:"invoice_item_id"`
	Quantity      float64 `json:"quantity"`
	RatePreUnit   float64 `json:"rate_pre_unit"`
}

// CreditNoteUpdatePayload carries controlled Credit Note edits with optimistic concurrency lock.
type CreditNoteUpdatePayload struct {
	CreditNoteNumber    string                        `json:"credit_note_number"`
	NewCreditNoteNumber *string                       `json:"new_credit_note_number"`
	CreditNoteDate      string                        `json:"credit_note_date"`
	Remarks             *string                       `json:"remarks"`
	Reason              *string                       `json:"reason"`
	Items               []CreditNoteItemUpdatePayload `json:"items"`
	ExpectedRevisionNo  int                           `json:"expected_revision_no"`
}

// ---------------------------------------------------------------------------
// Customer Price Revisions & Customer Debit Notes
// ---------------------------------------------------------------------------

// CustomerPartRow describes a part previously sold to or mastered for a customer.
type CustomerPartRow struct {
	PartNumber      string  `json:"part_number"`
	PartDescription string  `json:"part_description"`
	CurrentPrice    float64 `json:"current_price"`
	Source          string  `json:"source"`
}

// CustomerPriceMasterRow represents an active selling price rule.
type CustomerPriceMasterRow struct {
	ID              int64   `json:"id"`
	CustomerID      int64   `json:"customer_id"`
	CustomerName    string  `json:"customer_name"`
	PartNumber      string  `json:"part_number"`
	PartDescription *string `json:"part_description"`
	CurrentPrice    float64 `json:"current_price"`
	EffectiveDate   string  `json:"effective_date"`
	EffectiveTo     *string `json:"effective_to"`
	IsActive        bool    `json:"is_active"`
}

// CustomerPriceHistoryRow records an immutable master selling price change.
type CustomerPriceHistoryRow struct {
	ID            int64   `json:"id"`
	CustomerID    int64   `json:"customer_id"`
	PartNumber    string  `json:"part_number"`
	OldPrice      float64 `json:"old_price"`
	NewPrice      float64 `json:"new_price"`
	EffectiveDate string  `json:"effective_date"`
	ChangedBy     string  `json:"changed_by"`
	CreatedAt     string  `json:"created_at"`
}

// CustomerPriceRevisionInputItem captures one part price change for simulation or revision saving.
type CustomerPriceRevisionInputItem struct {
	RevisionID  int64   `json:"revision_id"`
	PartNumber  string  `json:"part_number"`
	OldPrice    float64 `json:"old_price"`
	NewPrice    float64 `json:"new_price"`
	Difference  float64 `json:"difference"`
	PriceSource string  `json:"price_source"`
	Remarks     *string `json:"remarks"`
}

// CustomerPriceRevisionParseResult reports items and validation issues from Excel upload.
type CustomerPriceRevisionParseResult struct {
	Items            []CustomerPriceRevisionInputItem `json:"items"`
	ValidCount       int                              `json:"valid_count"`
	ValidationErrors []string                         `json:"validation_errors"`
}

// CustomerPriceRevisionRow represents a stored revision header.
type CustomerPriceRevisionRow struct {
	ID            int64   `json:"id"`
	RevisionNo    string  `json:"revision_no"`
	CustomerID    int64   `json:"customer_id"`
	CustomerName  string  `json:"customer_name"`
	EffectiveFrom string  `json:"effective_from"`
	CustomerPO    *string `json:"customer_po"`
	CustomerRef   *string `json:"customer_ref"`
	Remarks       *string `json:"remarks"`
	Status        string  `json:"status"`
	CreatedBy     string  `json:"created_by"`
	CreatedAt     string  `json:"created_at"`
}

// SimulatedDebitNoteLine holds computed retrospective recovery amounts for a matched invoice item.
type SimulatedDebitNoteLine struct {
	ID                    int64   `json:"id"`
	InvoiceID             int64   `json:"invoice_id"`
	InvoiceItemID         int64   `json:"invoice_item_id"`
	InvoiceNumber         string  `json:"invoice_number"`
	InvoiceDate           string  `json:"invoice_date"`
	PartCode              string  `json:"part_code"`
	FrozenPartDescription *string `json:"frozen_part_description"`
	OriginalQty           float64 `json:"original_qty"`
	PreviouslyRecovered   float64 `json:"previously_recovered"`
	RecoveredQty          float64 `json:"recovered_qty"`
	RatePreUnit           float64 `json:"rate_pre_unit"`
	NewPrice              float64 `json:"new_price"`
	Difference            float64 `json:"difference"`
	AssessableDifference  float64 `json:"assessable_difference"`
	GSTType               string  `json:"gst_type"`
	CGSTRate              float64 `json:"cgst_rate"`
	CGSTAmount            float64 `json:"cgst_amount"`
	SGSTRate              float64 `json:"sgst_rate"`
	SGSTAmount            float64 `json:"sgst_amount"`
	IGSTRate              float64 `json:"igst_rate"`
	IGSTAmount            float64 `json:"igst_amount"`
	TotalDifference       float64 `json:"total_difference"`
	Status                string  `json:"status"`
}

// CustomerDebitNoteSimulation holds aggregate simulation KPIs, warnings, and matched lines.
type CustomerDebitNoteSimulation struct {
	CustomerID    int64                    `json:"customer_id"`
	PeriodFrom    string                   `json:"period_from"`
	PeriodTo      string                   `json:"period_to"`
	TotalInvoices int                      `json:"total_invoices"`
	TotalQuantity float64                  `json:"total_quantity"`
	TotalTaxable  float64                  `json:"total_taxable"`
	TotalCGST     float64                  `json:"total_cgst"`
	TotalSGST     float64                  `json:"total_sgst"`
	TotalIGST     float64                  `json:"total_igst"`
	GrandTotal    float64                  `json:"grand_total"`
	Warnings      []string                 `json:"warnings"`
	Items         []SimulatedDebitNoteLine `json:"items"`
}

// GenerateCustomerDebitNoteInput collects wizard parameters and retained simulated lines.
type GenerateCustomerDebitNoteInput struct {
	CustomerID     int64                    `json:"customer_id"`
	RevisionID     *int64                   `json:"revision_id"`
	PeriodFrom     string                   `json:"period_from"`
	PeriodTo       string                   `json:"period_to"`
	DebitNoteDate  string                   `json:"debit_note_date"`
	Reference      *string                  `json:"reference"`
	Currency       string                   `json:"currency"`
	ExchangeRate   float64                  `json:"exchange_rate"`
	Remarks        *string                  `json:"remarks"`
	IdempotencyKey string                   `json:"idempotency_key"`
	Items          []SimulatedDebitNoteLine `json:"items"`
}

// CustomerDebitNoteRow represents a persisted Customer Debit Note header + frozen snapshots.
type CustomerDebitNoteRow struct {
	ID                    int64   `json:"id"`
	DebitNoteNo           string  `json:"debit_note_no"`
	AnnexureNo            string  `json:"annexure_no"`
	CustomerID            int64   `json:"customer_id"`
	RevisionID            *int64  `json:"revision_id"`
	CaseID                *int64  `json:"case_id"`
	DebitNoteDate         string  `json:"debit_note_date"`
	PeriodFrom            string  `json:"period_from"`
	PeriodTo              string  `json:"period_to"`
	Reference             *string `json:"reference"`
	Currency              string  `json:"currency"`
	ExchangeRate          float64 `json:"exchange_rate"`
	Remarks               *string `json:"remarks"`
	Status                string  `json:"status"`
	TotalTaxable          float64 `json:"total_taxable"`
	TotalCGST             float64 `json:"total_cgst"`
	TotalSGST             float64 `json:"total_sgst"`
	TotalIGST             float64 `json:"total_igst"`
	TotalValue            float64 `json:"total_value"`
	PaidAmount            float64 `json:"paid_amount"`
	OutstandingAmount     float64 `json:"outstanding_amount"`
	FrozenCompanyName     *string `json:"frozen_company_name"`
	FrozenCompanyAddress  *string `json:"frozen_company_address"`
	FrozenCompanyGSTIN    *string `json:"frozen_company_gstin"`
	FrozenCompanyPAN      *string `json:"frozen_company_pan"`
	FrozenCustomerName    *string `json:"frozen_customer_name"`
	FrozenCustomerGSTIN   *string `json:"frozen_customer_gstin"`
	FrozenCustomerAddress *string `json:"frozen_customer_address"`
	FrozenCustomerState   *string `json:"frozen_customer_state"`
	CreatedBy             string  `json:"created_by"`
	CreatedAt             string  `json:"created_at"`
}

// CustomerDebitNoteEventRow records one timeline event on a Customer Debit Note.
type CustomerDebitNoteEventRow struct {
	ID          int64   `json:"id"`
	DebitNoteID int64   `json:"debit_note_id"`
	EventType   string  `json:"event_type"`
	Details     *string `json:"details"`
	Actor       string  `json:"actor"`
	CreatedAt   string  `json:"created_at"`
}

// CustomerDebitNoteApprovalRow records a workflow transition approval/comment.
type CustomerDebitNoteApprovalRow struct {
	ID          int64   `json:"id"`
	DebitNoteID int64   `json:"debit_note_id"`
	Action      string  `json:"action"`
	Comments    *string `json:"comments"`
	Actor       string  `json:"actor"`
	CreatedAt   string  `json:"created_at"`
}

// CustomerDebitNoteJournalEntryRow represents one double-entry posting line.
type CustomerDebitNoteJournalEntryRow struct {
	ID          int64   `json:"id"`
	DebitNoteID int64   `json:"debit_note_id"`
	AccountCode string  `json:"account_code"`
	AccountName string  `json:"account_name"`
	Debit       float64 `json:"debit"`
	Credit      float64 `json:"credit"`
	Narration   *string `json:"narration"`
	CreatedAt   string  `json:"created_at"`
}

// CustomerDebitNoteDetails bundles full details for history inspection, edit, and print voucher.
type CustomerDebitNoteDetails struct {
	Header         CustomerDebitNoteRow             `json:"header"`
	Items          []SimulatedDebitNoteLine         `json:"items"`
	Events         []CustomerDebitNoteEventRow      `json:"events"`
	Approvals      []CustomerDebitNoteApprovalRow   `json:"approvals"`
	JournalEntries []CustomerDebitNoteJournalEntryRow `json:"journal_entries"`
}

// CustomerDebitNoteReportRow holds structured analytical rows replacing legacy raw JSON output.
type CustomerDebitNoteReportRow struct {
	Key         string  `json:"key"`
	Label       string  `json:"label"`
	SubLabel    string  `json:"sub_label"`
	Count       int64   `json:"count"`
	Quantity    float64 `json:"quantity"`
	Taxable     float64 `json:"taxable"`
	TotalGST    float64 `json:"total_gst"`
	TotalValue  float64 `json:"total_value"`
	Outstanding float64 `json:"outstanding"`
}
