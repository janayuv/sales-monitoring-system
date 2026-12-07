package models

// CompanyProfile holds the seller's GST registration and branding singleton record (id = 1).
type CompanyProfile struct {
	ID          int64   `json:"id"`
	CompanyName *string `json:"company_name"`
	LegalName   *string `json:"legal_name"`
	GSTIN       *string `json:"gstin"`
	PAN         *string `json:"pan"`
	Address1    *string `json:"address1"`
	Address2    *string `json:"address2"`
	Location    *string `json:"location"`
	Pincode     *string `json:"pincode"`
	StateCode   *string `json:"state_code"`
	Phone       *string `json:"phone"`
	Email       *string `json:"email"`
	Logo        *string `json:"logo"`
}

// CustomerCategory represents a customer grouping for sales analytics.
type CustomerCategory struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	CreatedAt string `json:"created_at"`
}

// CustomerMasterRow represents a customer master directory record with derived match_status.
type CustomerMasterRow struct {
	ID            int64   `json:"id"`
	CustomerCode  string  `json:"customer_code"`
	ReportName    string  `json:"report_name"`
	TallyName     *string `json:"tally_name"`
	LegalName     *string `json:"legal_name"`
	GSTIN         *string `json:"gstin"`
	Address1      *string `json:"address1"`
	Address2      *string `json:"address2"`
	Location      *string `json:"location"`
	Pincode       *string `json:"pincode"`
	StateCode     *string `json:"state_code"`
	PlaceOfSupply *string `json:"place_of_supply"`
	Phone         *string `json:"phone"`
	Email         *string `json:"email"`
	CategoryID    *int64  `json:"category_id"`
	CategoryName  *string `json:"category_name"`
	Remarks       *string `json:"remarks"`
	Status        string  `json:"status"`
	MatchStatus   string  `json:"match_status"`
}

// CustomerMasterPayload carries create/update fields for a customer record.
type CustomerMasterPayload struct {
	ID            *int64  `json:"id"`
	CustomerCode  string  `json:"customer_code"`
	ReportName    string  `json:"report_name"`
	TallyName     *string `json:"tally_name"`
	LegalName     *string `json:"legal_name"`
	GSTIN         *string `json:"gstin"`
	Address1      *string `json:"address1"`
	Address2      *string `json:"address2"`
	Location      *string `json:"location"`
	Pincode       *string `json:"pincode"`
	StateCode     *string `json:"state_code"`
	PlaceOfSupply *string `json:"place_of_supply"`
	Phone         *string `json:"phone"`
	Email         *string `json:"email"`
	CategoryName  *string `json:"category_name"`
	Remarks       *string `json:"remarks"`
	Status        string  `json:"status"`
}

// CustomerImportIssue captures a row-level error or warning during customer import preview/commit.
type CustomerImportIssue struct {
	RowNumber int    `json:"row_number"`
	Field     string `json:"field"`
	Message   string `json:"message"`
}

// CustomerImportPreview summarizes pending inserts, updates, and validation findings before commit.
type CustomerImportPreview struct {
	FileName    string                `json:"file_name"`
	FileHash    string                `json:"file_hash"`
	IsDuplicate bool                  `json:"is_duplicate"`
	RowCount    int                   `json:"row_count"`
	ToInsert    int                   `json:"to_insert"`
	ToUpdate    int                   `json:"to_update"`
	Errors      []CustomerImportIssue `json:"errors"`
	Warnings    []CustomerImportIssue `json:"warnings"`
}

// CustomerImportResult reports counts committed by customer master import.
type CustomerImportResult struct {
	BatchID  int64 `json:"batch_id"`
	Inserted int   `json:"inserted"`
	Updated  int   `json:"updated"`
	Skipped  int   `json:"skipped"`
}

// SupplierRow represents a supplier record.
type SupplierRow struct {
	ID           int64   `json:"id"`
	SupplierCode string  `json:"supplier_code"`
	SupplierName string  `json:"supplier_name"`
	GSTIN        *string `json:"gstin"`
	StateCode    *string `json:"state_code"`
	Address      *string `json:"address"`
}

// PartSearchResult summarizes catalog metadata and aggregated sales activity for a part.
type PartSearchResult struct {
	ID                int64    `json:"id"`
	PartCode          string   `json:"part_code"`
	PartName          string   `json:"part_name"`
	HSNCode           *string  `json:"hsn_code"`
	UOMCode           string   `json:"uom_code"`
	SupplierID        *int64   `json:"supplier_id"`
	SupplierName      *string  `json:"supplier_name"`
	DefaultGSTRate    float64  `json:"default_gst_rate"`
	DefaultRate       float64  `json:"default_rate"`
	InvoiceCount      int64    `json:"invoice_count"`
	CustomerCount     int64    `json:"customer_count"`
	TotalQuantitySold float64  `json:"total_quantity_sold"`
	TotalSalesValue   float64  `json:"total_sales_value"`
	LastSoldRate      *float64 `json:"last_sold_rate"`
}

// PartInvoiceHistoryRow represents a single invoice line where a part was billed.
type PartInvoiceHistoryRow struct {
	InvoiceNumber   string  `json:"invoice_number"`
	InvoiceDate     string  `json:"invoice_date"`
	CustomerCode    string  `json:"customer_code"`
	CustomerName    string  `json:"customer_name"`
	Quantity        float64 `json:"quantity"`
	RatePreUnit     float64 `json:"rate_pre_unit"`
	AssessableValue float64 `json:"assessable_value"`
	CGSTAmount      float64 `json:"cgst_amount"`
	SGSTAmount      float64 `json:"sgst_amount"`
	IGSTAmount      float64 `json:"igst_amount"`
	TotalValue      float64 `json:"total_value"`
	Status          string  `json:"status"`
}

// PartPriceHistoryRow records a historical price change on a catalog part.
type PartPriceHistoryRow struct {
	ID            int64   `json:"id"`
	ItemID        int64   `json:"item_id"`
	OldRate       float64 `json:"old_rate"`
	NewRate       float64 `json:"new_rate"`
	EffectiveFrom string  `json:"effective_from"`
	ChangedBy     string  `json:"changed_by"`
	CreatedAt     string  `json:"created_at"`
}

// ImportMode controls Append vs ReSync behavior during ERP invoice imports.
type ImportMode string

const (
	ImportModeAppend ImportMode = "Append"
	ImportModeReSync ImportMode = "ReSync"
)

// ImportTemplate defines header/start rows and column mappings for an Excel/CSV layout.
type ImportTemplate struct {
	ID                int64                   `json:"id"`
	TemplateName      string                  `json:"template_name"`
	SourceType        string                  `json:"source_type"`
	HeaderRowIndex    int                     `json:"header_row_index"`
	DataStartRowIndex int                     `json:"data_start_row_index"`
	Mappings          []ImportTemplateMapping `json:"mappings"`
}

// ImportTemplateMapping maps a spreadsheet column name to a canonical system field.
type ImportTemplateMapping struct {
	ID           int64  `json:"id"`
	TemplateID   int64  `json:"template_id"`
	SourceColumn string `json:"source_column"`
	TargetField  string `json:"target_field"`
	IsRequired   bool   `json:"is_required"`
}

// SpreadsheetHeaderColumn describes one detected header column and sample data values.
type SpreadsheetHeaderColumn struct {
	Index        int      `json:"index"`
	Name         string   `json:"name"`
	SampleValues []string `json:"sample_values"`
}

// TargetFieldSpec defines a canonical import target field and its matching aliases.
type TargetFieldSpec struct {
	Key            string   `json:"key"`
	Label          string   `json:"label"`
	Required       bool     `json:"required"`
	Description    string   `json:"description"`
	DefaultAliases []string `json:"default_aliases"`
}

// SpreadsheetInspection returns detected headers, target field specs, and suggested column mappings.
type SpreadsheetInspection struct {
	FileName          string                    `json:"file_name"`
	TotalRows         int                       `json:"total_rows"`
	HeaderRowIndex    int                       `json:"header_row_index"`
	DataStartRowIndex int                       `json:"data_start_row_index"`
	Headers           []SpreadsheetHeaderColumn `json:"headers"`
	TargetFields      []TargetFieldSpec         `json:"target_fields"`
	SuggestedMappings []ImportTemplateMapping   `json:"suggested_mappings"`
	UnmappedColumns   []string                  `json:"unmapped_columns"`
}

// ImportValidationIssue describes an error or warning found during spreadsheet validation.
type ImportValidationIssue struct {
	RowNumber int    `json:"row_number"`
	Severity  string `json:"severity"`
	Field     string `json:"field"`
	Message   string `json:"message"`
}

// ImportPreviewRow displays parsed row values prior to commit.
type ImportPreviewRow struct {
	RowNumber       int     `json:"row_number"`
	InvoiceNumber   string  `json:"invoice_number"`
	InvoiceDate     string  `json:"invoice_date"`
	CustomerCode    string  `json:"customer_code"`
	CustomerName    string  `json:"customer_name"`
	PartCode        string  `json:"part_code"`
	HSNCode         string  `json:"hsn_code"`
	Quantity        float64 `json:"quantity"`
	RatePreUnit     float64 `json:"rate_pre_unit"`
	AssessableValue float64 `json:"assessable_value"`
	TotalValue      float64 `json:"total_value"`
}

// ImportPreview summarizes parsed ERP rows, duplicates, and validation issues.
type ImportPreview struct {
	FileName        string                  `json:"file_name"`
	FileHash        string                  `json:"file_hash"`
	IsDuplicate     bool                    `json:"is_duplicate"`
	ExistingBatchAt *string                 `json:"existing_batch_at,omitempty"`
	RowCount        int                     `json:"row_count"`
	ValidCount      int                     `json:"valid_count"`
	UniqueInvoices  int                     `json:"unique_invoices"`
	TotalTaxable    float64                 `json:"total_taxable"`
	TotalValue      float64                 `json:"total_value"`
	Errors          []ImportValidationIssue `json:"errors"`
	Warnings        []ImportValidationIssue `json:"warnings"`
	SampleRows      []ImportPreviewRow      `json:"sample_rows"`
}

// ImportResult reports the persisted outcome of committing an ERP import batch.
type ImportResult struct {
	BatchID          int64   `json:"batch_id"`
	BatchUUID        string  `json:"batch_uuid"`
	Mode             string  `json:"mode"`
	InsertedInvoices int     `json:"inserted_invoices"`
	UpdatedInvoices  int     `json:"updated_invoices"`
	InsertedItems    int     `json:"inserted_items"`
	UpdatedItems     int     `json:"updated_items"`
	TotalValue       float64 `json:"total_value"`
}

// ImportBatchSummary describes historical import batches for audit and rollback.
type ImportBatchSummary struct {
	ID            int64   `json:"id"`
	BatchUUID     string  `json:"batch_uuid"`
	SourceType    string  `json:"source_type"`
	FileName      string  `json:"file_name"`
	ImportMode    string  `json:"import_mode"`
	RowCount      int     `json:"row_count"`
	InsertedCount int     `json:"inserted_count"`
	UpdatedCount  int     `json:"updated_count"`
	ErrorCount    int     `json:"error_count"`
	TotalValue    float64 `json:"total_value"`
	Status        string  `json:"status"`
	ImportedBy    string  `json:"imported_by"`
	CreatedAt     string  `json:"created_at"`
}

// HSNRecoveryReport summarizes deterministic 3-tier HSN backfill matches.
type HSNRecoveryReport struct {
	ScannedMissing int `json:"scanned_missing"`
	Tier1Exact     int `json:"tier1_exact"`
	Tier2Part      int `json:"tier2_part"`
	Tier3Amount    int `json:"tier3_amount"`
	UpdatedRows    int `json:"updated_rows"`
	UnmatchedRows  int `json:"unmatched_rows"`
}

// InvoiceFilter drives server-side Outward Register filtering, sorting, and pagination.
type InvoiceFilter struct {
	SearchQuery  string   `json:"search_query"`
	StatusFilter string   `json:"status_filter"`
	Statuses     []string `json:"statuses"`
	CustomerID   *int64   `json:"customer_id"`
	SupplierID   *int64   `json:"supplier_id"`
	DateFrom     string   `json:"date_from"`
	DateTo       string   `json:"date_to"`
	MinValue     *float64 `json:"min_value"`
	MaxValue     *float64 `json:"max_value"`
	SortBy       string   `json:"sort_by"`
	SortDir      string   `json:"sort_dir"`
	Page         int      `json:"page"`
	PageSize     int      `json:"page_size"`
}

// InvoiceSummary represents a single outward invoice row in the paginated register.
type InvoiceSummary struct {
	ID            int64   `json:"id"`
	InvoiceNumber string  `json:"invoice_number"`
	InvoiceDate   string  `json:"invoice_date"`
	CustomerID    int64   `json:"customer_id"`
	CustomerCode  string  `json:"customer_code"`
	CustomerName  string  `json:"customer_name"`
	SupplierID    *int64  `json:"supplier_id"`
	SupplierName  *string `json:"supplier_name"`
	PlaceOfSupply *string `json:"place_of_supply"`
	Status        string  `json:"status"`
	Version       int     `json:"version"`
	ItemCount     int     `json:"item_count"`
	TotalTaxable  float64 `json:"total_taxable"`
	TotalCGST     float64 `json:"total_cgst"`
	TotalSGST     float64 `json:"total_sgst"`
	TotalIGST     float64 `json:"total_igst"`
	TotalTax      float64 `json:"total_tax"`
	TotalValue    float64 `json:"total_value"`
}

// InvoiceRegisterSummary provides server-computed KPI totals across the active filter.
type InvoiceRegisterSummary struct {
	TotalCount    int64   `json:"total_count"`
	VerifiedCount int64   `json:"verified_count"`
	PendingCount  int64   `json:"pending_count"`
	CancelledCount int64  `json:"cancelled_count"`
	TotalTaxable  float64 `json:"total_taxable"`
	TotalTax      float64 `json:"total_tax"`
	TotalValue    float64 `json:"total_value"`
}

// InvoicePageResult packages paginated rows plus filtered aggregates and KPIs.
type InvoicePageResult struct {
	Rows    []InvoiceSummary       `json:"rows"`
	Summary InvoiceRegisterSummary `json:"summary"`
	Page    int                    `json:"page"`
	PageSize int                   `json:"page_size"`
}

// InvoiceHeader represents full header metadata when inspecting or editing an invoice.
type InvoiceHeader struct {
	ID            int64   `json:"id"`
	InvoiceNumber string  `json:"invoice_number"`
	InvoiceDate   string  `json:"invoice_date"`
	CustomerID    int64   `json:"customer_id"`
	CustomerCode  string  `json:"customer_code"`
	CustomerName  string  `json:"customer_name"`
	SupplierID    *int64  `json:"supplier_id"`
	PlaceOfSupply *string `json:"place_of_supply"`
	ReverseCharge string  `json:"reverse_charge"`
	InvoiceType   string  `json:"invoice_type"`
	IRN           *string `json:"irn"`
	IRNDate       *string `json:"irn_date"`
	Status        string  `json:"status"`
	Version       int     `json:"version"`
	TotalTaxable  float64 `json:"total_taxable"`
	TotalCGST     float64 `json:"total_cgst"`
	TotalSGST     float64 `json:"total_sgst"`
	TotalIGST     float64 `json:"total_igst"`
	TotalValue    float64 `json:"total_value"`
}

// InvoiceItemRow represents one line item of an invoice.
type InvoiceItemRow struct {
	ID              int64   `json:"id"`
	InvoiceNumber   string  `json:"invoice_number"`
	ItemID          *int64  `json:"item_id"`
	PartCode        string  `json:"part_code"`
	Description     *string `json:"description"`
	HSNCode         *string `json:"hsn_code"`
	UOMCode         string  `json:"uom_code"`
	Quantity        float64 `json:"quantity"`
	RatePreUnit     float64 `json:"rate_pre_unit"`
	AssessableValue float64 `json:"assessable_value"`
	CGSTRate        float64 `json:"cgst_rate"`
	CGSTAmount      float64 `json:"cgst_amount"`
	SGSTRate        float64 `json:"sgst_rate"`
	SGSTAmount      float64 `json:"sgst_amount"`
	IGSTRate        float64 `json:"igst_rate"`
	IGSTAmount      float64 `json:"igst_amount"`
	TotalValue      float64 `json:"total_value"`
}

// InvoiceDetails bundles header and line items.
type InvoiceDetails struct {
	Header InvoiceHeader    `json:"header"`
	Items  []InvoiceItemRow `json:"items"`
}

// InvoiceItemUpdatePayload carries edited line fields submitted from the Invoice Editor.
type InvoiceItemUpdatePayload struct {
	ID          *int64  `json:"id"`
	PartCode    string  `json:"part_code"`
	Description string  `json:"description"`
	HSNCode     string  `json:"hsn_code"`
	UOMCode     string  `json:"uom_code"`
	Quantity    float64 `json:"quantity"`
	RatePreUnit float64 `json:"rate_pre_unit"`
	CGSTRate    float64 `json:"cgst_rate"`
	SGSTRate    float64 `json:"sgst_rate"`
	IGSTRate    float64 `json:"igst_rate"`
}

// InvoiceUpdatePayload carries controlled edits with optimistic locking and audit justification.
type InvoiceUpdatePayload struct {
	InvoiceNumber   string                     `json:"invoice_number"`
	ExpectedVersion int                        `json:"expected_version"`
	CustomerID      int64                      `json:"customer_id"`
	PlaceOfSupply   *string                    `json:"place_of_supply"`
	ReverseCharge   string                     `json:"reverse_charge"`
	InvoiceType     string                     `json:"invoice_type"`
	IRN             *string                    `json:"irn"`
	IRNDate         *string                    `json:"irn_date"`
	Status          string                     `json:"status"`
	EditReason      string                     `json:"edit_reason"`
	Items           []InvoiceItemUpdatePayload `json:"items"`
}

// BulkSelectionPayload targets either explicit invoice numbers or all filtered unverified invoices.
type BulkSelectionPayload struct {
	Mode           string        `json:"mode"` // "explicit" | "filtered" | "filtered_except"
	InvoiceNumbers []string      `json:"invoice_numbers"`
	Excluded       []string      `json:"excluded"`
	Filter         InvoiceFilter `json:"filter"`
}

// BulkActionResult summarizes bulk verification outcomes and timing.
type BulkActionResult struct {
	BatchID         string `json:"batch_id"`
	Updated         int64  `json:"updated"`
	Skipped         int64  `json:"skipped"`
	Failed          int64  `json:"failed"`
	ExecutionTimeMs int64  `json:"execution_time_ms"`
}

// AuditLogRow represents one immutable record change entry in audit_log.
type AuditLogRow struct {
	ID            int64   `json:"id"`
	Timestamp     string  `json:"timestamp"`
	ActorUsername string  `json:"actor_username"`
	UserAction    string  `json:"user_action"`
	TableName     string  `json:"table_name"`
	RecordID      string  `json:"record_id"`
	OldValue      *string `json:"old_value"`
	NewValue      *string `json:"new_value"`
}
