use serde::{Deserialize, Serialize};
use ts_rs::TS;

#[derive(Debug, Serialize, Deserialize, Clone, TS)]
#[ts(export, export_to = "../../src/types/bindings/TallyExportRow.ts")]
pub struct TallyExportRow {
    pub cust_code: String,
    pub cust_name: String,
    pub inv_date: String,
    pub re_type: String,
    pub inv_no: String,
    pub part_code: String,
    pub part_name: String,
    pub tariff: String,
    pub qty: f64,
    pub bas_price: f64,
    pub ass_val: f64,
    pub cgst: f64,
    pub sgst: f64,
    pub igst: f64,
    pub amot: f64,
    pub inv_val: f64,
    pub igst_yes_no: String,
    pub percentage: f64,
}

#[derive(Debug, Serialize, Deserialize, Clone, TS)]
#[ts(export, export_to = "../../src/types/bindings/SupplierRecovery.ts")]
pub struct SupplierRecovery {
    pub supplier_id: i64,
    pub supplier_name: String,
    pub part_code: String,
    pub old_price: f64,
    pub new_price: f64,
    pub effective_date: String,
    pub affected_invoice_count: u32,
    pub total_quantity: f64,
    pub assessable_difference: f64,
    pub tax_difference: f64,
    pub net_recovery_amount: f64,
}

#[derive(Debug, Serialize, Deserialize, Clone, TS)]
#[ts(
    export,
    export_to = "../../src/types/bindings/ValidationErrorDetail.ts"
)]
pub struct ValidationErrorDetail {
    pub row_no: i32,
    pub invoice_no: Option<String>,
    pub field_name: String,
    pub error_type: String,
    pub actual_value: String,
    pub expected_value: String,
}

#[derive(Debug, Serialize, Deserialize, Clone, TS)]
#[ts(
    export,
    export_to = "../../src/types/bindings/ValidationWarningDetail.ts"
)]
pub struct ValidationWarningDetail {
    pub row_no: i32,
    pub invoice_no: Option<String>,
    pub field_name: String,
    pub warning_type: String,
    pub actual_value: String,
    pub expected_value: String,
}

#[derive(Debug, Serialize, Deserialize, Clone, Copy, PartialEq, Eq, TS)]
#[ts(export, export_to = "../../src/types/bindings/ImportMode.ts")]
pub enum ImportMode {
    Append,
    ReSync,
}

impl Default for ImportMode {
    fn default() -> Self {
        ImportMode::Append
    }
}

#[derive(Debug, Serialize, Deserialize, Clone, TS)]
#[ts(export, export_to = "../../src/types/bindings/ImportPreview.ts")]
pub struct ImportPreview {
    pub batch_hash: String,
    pub file_name: String,
    pub row_count: u32,
    pub mapped_template_name: String,
    pub errors: Vec<ValidationErrorDetail>,
    pub warnings: Vec<ValidationWarningDetail>,
    pub proposed_inserts: u32,
    pub proposed_updates: u32,
    #[serde(default)]
    pub is_duplicate: bool,
    #[serde(default)]
    pub existing_batch_id: Option<i64>,
    #[serde(default)]
    pub existing_batch_imported_at: Option<String>,
}

#[derive(Debug, Serialize, Deserialize, Clone, TS)]
#[ts(export, export_to = "../../src/types/bindings/GstSummaryBreakdown.ts")]
pub struct GstSummaryBreakdown {
    pub total_taxable: f64,
    pub total_cgst: f64,
    pub total_sgst: f64,
    pub total_igst: f64,
    pub total_gross: f64,
}

#[derive(Debug, Serialize, Deserialize, Clone, TS)]
#[ts(export, export_to = "../../src/types/bindings/DashboardMetrics.ts")]
pub struct DashboardMetrics {
    pub today_sales: f64,
    pub mtd_sales: f64,
    pub ytd_sales: f64,
    pub comparative_growth_percent: f64,
    pub pending_credit_notes_count: u32,
    pub pending_debit_notes_count: u32,
    pub cancelled_invoices_count: u32,
    pub active_invoices_count: u32,
    pub top_10_customers: Vec<(String, f64)>,
    pub top_10_suppliers: Vec<(String, f64)>,
    pub top_20_parts: Vec<(String, f64)>,
    pub gst_payable_summary: GstSummaryBreakdown,
    pub import_errors_count: u32,
    pub recent_activity: Vec<String>,
}

#[derive(Debug, Serialize, Deserialize, Clone, TS)]
#[ts(export, export_to = "../../src/types/bindings/CustomerMasterRow.ts")]
pub struct CustomerMasterRow {
    pub id: i64,
    pub customer_code: String,
    pub report_name: String,
    pub tally_name: Option<String>,
    pub legal_name: Option<String>,
    pub gstin: Option<String>,
    pub address1: Option<String>,
    pub address2: Option<String>,
    pub location: Option<String>,
    pub pincode: Option<String>,
    pub state_code: Option<String>,
    pub place_of_supply: Option<String>,
    pub phone: Option<String>,
    pub email: Option<String>,
    pub category_name: Option<String>,
    pub remarks: Option<String>,
    pub status: String,
    pub match_status: String,
}

#[derive(Debug, Serialize, Deserialize, Clone, TS)]
#[ts(export, export_to = "../../src/types/bindings/InvoiceSummary.ts")]
pub struct InvoiceSummary {
    pub invoice_number: String,
    pub invoice_date: String,
    pub customer_code: String,
    pub customer_name: String,
    pub total_taxable: f64,
    pub total_tax: f64,
    pub total_value: f64,
    pub status: String,
    #[ts(optional = nullable)]
    #[serde(default)]
    pub part_codes: Option<String>,
    #[ts(optional = nullable)]
    #[serde(default)]
    pub part_descriptions: Option<String>,
    #[ts(optional = nullable)]
    #[serde(default)]
    pub supplier_names: Option<String>,
}

#[derive(Debug, Serialize, Deserialize, Clone, TS)]
#[ts(export, export_to = "../../src/types/bindings/PartSearchResult.ts")]
pub struct PartSearchResult {
    pub part_code: String,
    pub part_name: String,
    pub hsn_code: String,
    pub uom_code: String,
    pub default_gst_rate: f64,
    pub total_quantity_sold: f64,
    pub total_sales_value: f64,
    pub invoice_count: u32,
    pub customer_count: u32,
    pub last_sold_date: Option<String>,
    pub last_sold_rate: Option<f64>,
    #[ts(optional = nullable)]
    pub supplier_id: Option<i64>,
    #[ts(optional = nullable)]
    pub supplier_name: Option<String>,
    #[ts(optional = nullable)]
    pub supplier_code: Option<String>,
}

#[derive(Debug, Serialize, Deserialize, Clone, TS)]
#[ts(export, export_to = "../../src/types/bindings/PartInvoiceHistoryRow.ts")]
pub struct PartInvoiceHistoryRow {
    pub invoice_number: String,
    pub invoice_date: String,
    pub customer_code: String,
    pub customer_name: String,
    pub quantity: f64,
    pub rate_pre_unit: f64,
    pub assessable_value: f64,
    pub cgst_amount: f64,
    pub sgst_amount: f64,
    pub igst_amount: f64,
    pub total_value: f64,
    pub status: String,
    pub hsn_code: Option<String>,
    #[ts(optional = nullable)]
    pub supplier_name: Option<String>,
}

#[derive(Debug, Serialize, Deserialize, Clone, TS)]
#[ts(export, export_to = "../../src/types/bindings/CustomerImportIssue.ts")]
pub struct CustomerImportIssue {
    pub row_no: i32,
    pub customer_code: Option<String>,
    pub severity: String, // "error" | "warning"
    pub message: String,
}

#[derive(Debug, Serialize, Deserialize, Clone, TS)]
#[ts(
    export,
    export_to = "../../src/types/bindings/CustomerImportPreview.ts"
)]
pub struct CustomerImportPreview {
    pub file_name: String,
    pub row_count: u32,
    pub to_insert: u32,
    pub to_update: u32,
    pub errors: Vec<CustomerImportIssue>,
    pub warnings: Vec<CustomerImportIssue>,
}

#[derive(Debug, Serialize, Deserialize, Clone, TS)]
#[ts(export, export_to = "../../src/types/bindings/CustomerImportResult.ts")]
pub struct CustomerImportResult {
    pub batch_id: i64,
    pub inserted: u32,
    pub updated: u32,
    pub skipped: u32,
    pub errors: Vec<CustomerImportIssue>,
}

#[derive(Debug, Serialize, Deserialize, Clone, TS)]
#[ts(export, export_to = "../../src/types/bindings/CompanyProfileRow.ts")]
pub struct CompanyProfileRow {
    pub id: i64,
    pub company_name: Option<String>,
    pub legal_name: Option<String>,
    pub gstin: Option<String>,
    pub pan: Option<String>,
    pub address1: Option<String>,
    pub address2: Option<String>,
    pub location: Option<String>,
    pub pincode: Option<String>,
    pub state_code: Option<String>,
    pub phone: Option<String>,
    pub email: Option<String>,
    pub logo: Option<String>,
}
