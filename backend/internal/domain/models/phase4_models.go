package models

// FinancialYearRow represents a fiscal year window configured in the workspace.
type FinancialYearRow struct {
	ID        int64  `json:"id"`
	FYLabel   string `json:"fy_label"`
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
	IsActive  bool   `json:"is_active"`
}

// MonthlySalesRow represents aggregated monthly sales & GST metrics.
type MonthlySalesRow struct {
	MonthLabel   string  `json:"month_label"`
	TotalTaxable float64 `json:"total_taxable"`
	TotalCGST    float64 `json:"total_cgst"`
	TotalSGST    float64 `json:"total_sgst"`
	TotalIGST    float64 `json:"total_igst"`
	TotalValue   float64 `json:"total_value"`
	InvoiceCount int64   `json:"invoice_count"`
}

// GstRateSummaryRow breaks down taxable turnover and taxes across GST rate slabs.
type GstRateSummaryRow struct {
	GstRate      float64 `json:"gst_rate"`
	TaxableAmt   float64 `json:"taxable_amount"`
	CGSTAmount   float64 `json:"cgst_amount"`
	SGSTAmount   float64 `json:"sgst_amount"`
	IGSTAmount   float64 `json:"igst_amount"`
	TotalTax     float64 `json:"total_tax"`
	InvoiceCount int64   `json:"invoice_count"`
}

// RankingRow represents a ranked customer, supplier, or part entry.
type RankingRow struct {
	Rank         int     `json:"rank"`
	Code         string  `json:"code"`
	Name         string  `json:"name"`
	TotalValue   float64 `json:"total_value"`
	TotalQty     float64 `json:"total_qty"`
	InvoiceCount int64   `json:"invoice_count"`
}

// GstSummaryBreakdown totals GST liabilities by tax head.
type GstSummaryBreakdown struct {
	TotalTaxable float64 `json:"total_taxable"`
	TotalCGST    float64 `json:"total_cgst"`
	TotalSGST    float64 `json:"total_sgst"`
	TotalIGST    float64 `json:"total_igst"`
	TotalGross   float64 `json:"total_gross"`
}

// DashboardMetrics holds all executive KPIs, rankings, charts, and audit activity.
type DashboardMetrics struct {
	PeriodFrom               string              `json:"period_from"`
	PeriodTo                 string              `json:"period_to"`
	TodaySales               float64             `json:"today_sales"`
	MTDSales                 float64             `json:"mtd_sales"`
	YTDSales                 float64             `json:"ytd_sales"`
	ComparativeGrowthPercent float64             `json:"comparative_growth_percent"`
	PendingCreditNotesCount  int64               `json:"pending_credit_notes_count"`
	PendingDebitNotesCount   int64               `json:"pending_debit_notes_count"`
	CancelledInvoicesCount   int64               `json:"cancelled_invoices_count"`
	ActiveInvoicesCount      int64               `json:"active_invoices_count"`
	ImportErrorsCount        int64               `json:"import_errors_count"`
	GSTPayableSummary        GstSummaryBreakdown `json:"gst_payable_summary"`
	MonthlySeries            []MonthlySalesRow   `json:"monthly_series"`
	GSTRateSummary           []GstRateSummaryRow `json:"gst_rate_summary"`
	TopCustomers             []RankingRow        `json:"top_customers"`
	TopSuppliers             []RankingRow        `json:"top_suppliers"`
	TopParts                 []RankingRow        `json:"top_parts"`
	RecentActivity           []string            `json:"recent_activity"`
}

// --- Category Report (3-Level Drilldown) ---

type CategoryReportFilter struct {
	DateFrom         string  `json:"date_from"`
	DateTo           string  `json:"date_to"`
	IncludeCancelled bool    `json:"include_cancelled"`
	CategoryIDs      []int64 `json:"category_ids"`
	ShowEmpty        bool    `json:"show_empty_categories"`
}

type CategorySalesRow struct {
	CategoryID    *int64  `json:"category_id"`
	CategoryName  string  `json:"category_name"`
	CustomerCount int64   `json:"customer_count"`
	InvoiceCount  int64   `json:"invoice_count"`
	TotalTaxable  float64 `json:"total_taxable"`
	TotalCGST     float64 `json:"total_cgst"`
	TotalSGST     float64 `json:"total_sgst"`
	TotalIGST     float64 `json:"total_igst"`
	TotalValue    float64 `json:"total_value"`
}

type CategoryCustomerBreakdownRow struct {
	CustomerID      int64   `json:"customer_id"`
	CustomerCode    string  `json:"customer_code"`
	ReportName      string  `json:"report_name"`
	InvoiceCount    int64   `json:"invoice_count"`
	LastInvoiceDate *string `json:"last_invoice_date"`
	TotalTaxable    float64 `json:"total_taxable"`
	TotalGST        float64 `json:"total_gst"`
	TotalValue      float64 `json:"total_value"`
}

type CategoryGrandTotals struct {
	TotalCategories      int     `json:"total_categories"`
	TotalCustomers       int64   `json:"total_customers"`
	TotalInvoices        int64   `json:"total_invoices"`
	TotalTaxable         float64 `json:"total_taxable"`
	TotalCGST            float64 `json:"total_cgst"`
	TotalSGST            float64 `json:"total_sgst"`
	TotalIGST            float64 `json:"total_igst"`
	GrandTotalValue      float64 `json:"grand_total_value"`
	LargestCategoryName  string  `json:"largest_category_name"`
	LargestCategoryShare float64 `json:"largest_category_share"`
}

type CategoryReportResult struct {
	Rows        []CategorySalesRow   `json:"rows"`
	Totals      CategoryGrandTotals  `json:"totals"`
	Filter      CategoryReportFilter `json:"filter"`
	GeneratedAt string               `json:"generated_at"`
}

// --- HSN Report & GSTR-1 Table 12 (3-Level Drilldown) ---

type HsnReportFilter struct {
	DateFrom         string   `json:"date_from"`
	DateTo           string   `json:"date_to"`
	IncludeCancelled bool     `json:"include_cancelled"`
	HSNCodes         []string `json:"hsn_codes"`
	ShowEmpty        bool     `json:"show_empty_hsn"`
}

type HsnSalesRow struct {
	HSNCode       string  `json:"hsn_code"`
	Description   string  `json:"description"`
	UOMCode       string  `json:"uom_code"`
	UQC           string  `json:"uqc"`
	GSTRate       float64 `json:"gst_rate"`
	TotalQuantity float64 `json:"total_quantity"`
	ItemCount     int64   `json:"item_count"`
	CustomerCount int64   `json:"customer_count"`
	InvoiceCount  int64   `json:"invoice_count"`
	TotalTaxable  float64 `json:"total_taxable"`
	TotalCGST     float64 `json:"total_cgst"`
	TotalSGST     float64 `json:"total_sgst"`
	TotalIGST     float64 `json:"total_igst"`
	TotalTax      float64 `json:"total_tax"`
	TotalValue    float64 `json:"total_value"`
}

type HsnItemBreakdownRow struct {
	HSNCode       string  `json:"hsn_code"`
	PartCode      string  `json:"part_code"`
	PartName      string  `json:"part_name"`
	UOMCode       string  `json:"uom_code"`
	GSTRate       float64 `json:"default_gst_rate"`
	TotalQuantity float64 `json:"total_quantity"`
	AvgRate       float64 `json:"avg_rate"`
	CustomerCount int64   `json:"customer_count"`
	InvoiceCount  int64   `json:"invoice_count"`
	TotalTaxable  float64 `json:"total_taxable"`
	TotalCGST     float64 `json:"total_cgst"`
	TotalSGST     float64 `json:"total_sgst"`
	TotalIGST     float64 `json:"total_igst"`
	TotalTax      float64 `json:"total_tax"`
	TotalValue    float64 `json:"total_value"`
}

type HsnInvoiceBreakdownRow struct {
	InvoiceNumber   string  `json:"invoice_number"`
	InvoiceDate     string  `json:"invoice_date"`
	CustomerCode    string  `json:"customer_code"`
	CustomerName    string  `json:"customer_name"`
	PartCode        string  `json:"part_code"`
	PartName        string  `json:"part_name"`
	Quantity        float64 `json:"quantity"`
	UOMCode         string  `json:"uom_code"`
	RatePreUnit     float64 `json:"rate_pre_unit"`
	AssessableValue float64 `json:"assessable_value"`
	CGSTRate        float64 `json:"cgst_rate"`
	CGSTAmount      float64 `json:"cgst_amount"`
	SGSTRate        float64 `json:"sgst_rate"`
	SGSTAmount      float64 `json:"sgst_amount"`
	IGSTRate        float64 `json:"igst_rate"`
	IGSTAmount      float64 `json:"igst_amount"`
	TotalValue      float64 `json:"total_value"`
	Status          string  `json:"status"`
}

type HsnGrandTotals struct {
	TotalHSNCodes     int     `json:"total_hsn_codes"`
	TotalItems        int64   `json:"total_items"`
	TotalCustomers    int64   `json:"total_customers"`
	TotalInvoices     int64   `json:"total_invoices"`
	TotalQuantity     float64 `json:"total_quantity"`
	TotalTaxable      float64 `json:"total_taxable"`
	TotalCGST         float64 `json:"total_cgst"`
	TotalSGST         float64 `json:"total_sgst"`
	TotalIGST         float64 `json:"total_igst"`
	TotalTax          float64 `json:"total_tax"`
	GrandTotalValue   float64 `json:"grand_total_value"`
	TopHSNCode        string  `json:"top_hsn_code"`
	TopHSNDescription string  `json:"top_hsn_description"`
	TopHSNShare       float64 `json:"top_hsn_share"`
}

type HsnReportResult struct {
	Rows        []HsnSalesRow   `json:"rows"`
	Totals      HsnGrandTotals  `json:"totals"`
	Filter      HsnReportFilter `json:"filter"`
	GeneratedAt string          `json:"generated_at"`
}

// --- Exports & Tally ---

type TallyExportRow struct {
	CustCode   string  `json:"cust_code"`
	CustName   string  `json:"cust_name"`
	InvDate    string  `json:"inv_date"`
	ReType     string  `json:"re_type"`
	InvNo      string  `json:"inv_no"`
	PartCode   string  `json:"part_code"`
	PartName   string  `json:"part_name"`
	Tariff     string  `json:"tariff"`
	Qty        float64 `json:"qty"`
	BasPrice   float64 `json:"bas_price"`
	AssVal     float64 `json:"ass_val"`
	CGST       float64 `json:"cgst"`
	SGST       float64 `json:"sgst"`
	IGST       float64 `json:"igst"`
	Amot       float64 `json:"amot"`
	InvVal     float64 `json:"inv_val"`
	IGSTYesNo  string  `json:"igst_yes_no"`
	Percentage float64 `json:"percentage"`
}

// TallyExportOptions configures Tally export behavior including split_multi_rate mode.
type TallyExportOptions struct {
	DateFrom               string `json:"date_from"`
	DateTo                 string `json:"date_to"`
	StatusFilter           string `json:"status_filter"`
	SplitMode              string `json:"split_mode"` // "merge" | "suffix"
	BlockUnmappedCustomers bool   `json:"block_unmapped_customers"`
}

type ExportResult struct {
	Format     string `json:"format"`
	OutputPath string `json:"output_path"`
	RowCount   int    `json:"row_count"`
	Message    string `json:"message"`
}

// --- Compliance & Statutory Audits ---

type PortalInvoiceRecord struct {
	InvoiceNumber   string  `json:"invoice_number"`
	InvoiceDate     string  `json:"invoice_date"`
	CustomerGSTIN   string  `json:"customer_gstin"`
	CustomerName    string  `json:"customer_name"`
	PlaceOfSupply   string  `json:"place_of_supply"`
	TaxableValue    float64 `json:"taxable_value"`
	CGSTValue       float64 `json:"cgst_value"`
	SGSTValue       float64 `json:"sgst_value"`
	IGSTValue       float64 `json:"igst_value"`
	CessValue       float64 `json:"cess_value"`
	TotalTax        float64 `json:"total_tax"`
	TotalValue      float64 `json:"total_value"`
	IRN             string  `json:"irn"`
	AckNo           string  `json:"ack_no"`
	AckDate         string  `json:"ack_date"`
	Section         string  `json:"section"`
	IsAutoPopulated bool    `json:"is_auto_populated"`
	IsCancelled     bool    `json:"is_cancelled"`
}

type ReconInvoiceSide struct {
	InvoiceNumber string  `json:"invoice_number"`
	InvoiceDate   string  `json:"invoice_date"`
	CustomerName  string  `json:"customer_name"`
	CustomerGSTIN string  `json:"customer_gstin"`
	PlaceOfSupply string  `json:"place_of_supply"`
	Status        string  `json:"status"`
	IRN           string  `json:"irn"`
	TaxableValue  float64 `json:"taxable_value"`
	CGSTValue     float64 `json:"cgst_value"`
	SGSTValue     float64 `json:"sgst_value"`
	IGSTValue     float64 `json:"igst_value"`
	TotalTax      float64 `json:"total_tax"`
	TotalValue    float64 `json:"total_value"`
}

type ReconItem struct {
	Key            string            `json:"key"`
	Status         string            `json:"status"`
	StatusLabel    string            `json:"status_label"`
	Severity       string            `json:"severity"` // success, warning, error, info, purple
	Books          *ReconInvoiceSide `json:"books"`
	Portal         *ReconInvoiceSide `json:"portal"`
	DiffTaxable    float64           `json:"diff_taxable"`
	DiffCGST       float64           `json:"diff_cgst"`
	DiffSGST       float64           `json:"diff_sgst"`
	DiffIGST       float64           `json:"diff_igst"`
	DiffTotalTax   float64           `json:"diff_total_tax"`
	DiffTotalValue float64           `json:"diff_total_value"`
	Diagnosis      string            `json:"diagnosis"`
	Action         string            `json:"action"`
}

type ReconSummaryMetrics struct {
	TotalBooks         int     `json:"total_books"`
	TotalPortal        int     `json:"total_portal"`
	MatchedCount       int     `json:"matched_count"`
	MismatchCount      int     `json:"mismatch_count"`
	BooksOnlyCount     int     `json:"books_only_count"`
	PortalOnlyCount    int     `json:"portal_only_count"`
	CancelledMismatch  int     `json:"cancelled_mismatch_count"`
	IRNMissingInBooks  int     `json:"irn_missing_in_books_count"`
	DuplicateCount     int     `json:"duplicate_count"`
	BooksTotalTaxable  float64 `json:"books_total_taxable"`
	BooksTotalTax      float64 `json:"books_total_tax"`
	PortalTotalTaxable float64 `json:"portal_total_taxable"`
	PortalTotalTax     float64 `json:"portal_total_tax"`
	NetVariance        float64 `json:"net_variance"`
	ComplianceScore    float64 `json:"compliance_score"`
}

type AuditReconciliationResult struct {
	AuditType   string              `json:"audit_type"` // "GSTR1" | "EINVOICE"
	DateFrom    string              `json:"date_from"`
	DateTo      string              `json:"date_to"`
	Tolerance   float64             `json:"tolerance"`
	Metrics     ReconSummaryMetrics `json:"metrics"`
	Items       []ReconItem         `json:"items"`
	GeneratedAt string              `json:"generated_at"`
}

type BenfordDigitStat struct {
	Digit           int     `json:"digit"`
	ObservedCount   int     `json:"observed_count"`
	ObservedPercent float64 `json:"observed_percent"`
	ExpectedPercent float64 `json:"expected_percent"`
	Deviation       float64 `json:"deviation"`
}

type StatutoryFinding struct {
	ID                 string  `json:"id"`
	RuleCode           string  `json:"rule_code"`
	Category           string  `json:"category"`
	CategoryLabel      string  `json:"category_label"`
	Severity           string  `json:"severity"` // CRITICAL, HIGH, MEDIUM, LOW
	Title              string  `json:"title"`
	Description        string  `json:"description"`
	ReferenceNo        string  `json:"reference_no"`
	VoucherDate        string  `json:"voucher_date"`
	CustomerName       string  `json:"customer_name"`
	CustomerGSTIN      string  `json:"customer_gstin"`
	Amount             float64 `json:"amount"`
	TaxAmount          float64 `json:"tax_amount"`
	StatutoryReference string  `json:"statutory_reference"`
	Recommendation     string  `json:"recommendation"`
}

type ProfessionalAuditMetrics struct {
	TotalVouchers      int     `json:"total_vouchers"`
	AuditedTurnover    float64 `json:"audited_turnover"`
	AuditedTax         float64 `json:"audited_tax"`
	CriticalCount      int     `json:"critical_count"`
	HighCount          int     `json:"high_count"`
	MediumCount        int     `json:"medium_count"`
	LowCount           int     `json:"low_count"`
	RiskScore          float64 `json:"risk_score"`
	BenfordMAD         float64 `json:"benford_mad"`
	BenfordConformity  string  `json:"benford_conformity"`
	NumberingExceptions int    `json:"numbering_exceptions"`
	GSTINExceptions     int    `json:"gstin_exceptions"`
	POSExceptions       int    `json:"pos_exceptions"`
	RateExceptions      int    `json:"rate_exceptions"`
	OutlierExceptions   int    `json:"outlier_exceptions"`
	VoidExceptions      int    `json:"void_exceptions"`
}

type ProfessionalAuditReport struct {
	DateFrom       string                   `json:"date_from"`
	DateTo         string                   `json:"date_to"`
	SamplingMethod string                   `json:"sampling_method"`
	Metrics        ProfessionalAuditMetrics `json:"metrics"`
	BenfordStats   []BenfordDigitStat       `json:"benford_stats"`
	Findings       []StatutoryFinding       `json:"findings"`
	GeneratedAt    string                   `json:"generated_at"`
}
