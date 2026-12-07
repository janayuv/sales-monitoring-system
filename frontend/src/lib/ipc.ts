import { Call } from "@wailsio/runtime";

export type UserRole = "Admin" | "Accountant" | "Auditor" | "Viewer";

export interface SessionInfo {
  authenticated: boolean;
  user_id: number;
  username: string;
  display_name: string;
  role: UserRole;
  company_code: string;
  database_path: string;
  schema_version: number;
}

export interface WorkspaceSummary {
  company_code: string;
  file_name: string;
  size_bytes: number;
  modified_at: string;
  has_saved_key: boolean;
}

export interface OpenWorkspaceInput {
  company_code: string;
  db_passphrase: string;
  use_saved_passphrase: boolean;
  remember_in_credman: boolean;
  admin_username?: string;
  admin_display_name?: string;
  admin_password?: string;
}

export interface OpenWorkspaceResult {
  company_code: string;
  database_path: string;
  schema_version: number;
  cipher_version: string;
  journal_mode: string;
  needs_setup: boolean;
  session?: SessionInfo;
}

export interface IntegrityCheckResult {
  integrity_ok: boolean;
  integrity_messages: string[];
  foreign_key_errors: number;
  schema_version: number;
  cipher_version: string;
  journal_mode: string;
}

export interface BackupMetadata {
  format_version: number;
  company_code: string;
  schema_version: number;
  app_version: string;
  created_at_utc: string;
  plaintext_sha256: string;
  payload_bytes: number;
}

export interface BackupStatus {
  company_code: string;
  last_backup_at?: string;
  last_backup_path?: string;
  days_since_backup: number;
  is_backup_due: boolean;
}

export interface GDriveStatus {
  configured: boolean;
  connected: boolean;
  account_email?: string;
}

export interface GDriveBackupFile {
  id: string;
  name: string;
  size: string;
  modified_time: string;
}

export interface DiagnosticsInfo {
  app_version: string;
  build_date: string;
  git_commit: string;
  go_version: string;
  os: string;
  arch: string;
  base_dir: string;
  database_dir: string;
  backup_dir: string;
  log_dir: string;
  cipher_version: string;
  journal_mode: string;
  schema_version: number;
  webview_version: string;
}

export interface CompanyProfile {
  id: number;
  company_name: string | null;
  legal_name: string | null;
  gstin: string | null;
  pan: string | null;
  address1: string | null;
  address2: string | null;
  location: string | null;
  pincode: string | null;
  state_code: string | null;
  phone: string | null;
  email: string | null;
  logo: string | null;
}

export interface CustomerCategory {
  id: number;
  name: string;
  created_at: string;
}

export interface CustomerMasterRow {
  id: number;
  customer_code: string;
  report_name: string;
  tally_name: string | null;
  legal_name: string | null;
  gstin: string | null;
  address1: string | null;
  address2: string | null;
  location: string | null;
  pincode: string | null;
  state_code: string | null;
  place_of_supply: string | null;
  phone: string | null;
  email: string | null;
  category_id: number | null;
  category_name: string | null;
  remarks: string | null;
  status: string;
  match_status: string;
}

export interface CustomerMasterPayload {
  id: number | null;
  customer_code: string;
  report_name: string;
  tally_name: string | null;
  legal_name: string | null;
  gstin: string | null;
  address1: string | null;
  address2: string | null;
  location: string | null;
  pincode: string | null;
  state_code: string | null;
  place_of_supply: string | null;
  phone: string | null;
  email: string | null;
  category_name: string | null;
  remarks: string | null;
  status: "Approved" | "Pending_Review";
}

export interface CustomerImportIssue {
  row_number: number;
  field: string;
  message: string;
}

export interface CustomerImportPreview {
  file_name: string;
  file_hash: string;
  is_duplicate: boolean;
  row_count: number;
  to_insert: number;
  to_update: number;
  errors: CustomerImportIssue[];
  warnings: CustomerImportIssue[];
}

export interface CustomerImportResult {
  batch_id: number;
  inserted: number;
  updated: number;
  skipped: number;
}

export interface SupplierRow {
  id: number;
  supplier_code: string;
  supplier_name: string;
  gstin: string | null;
  state_code: string | null;
  address: string | null;
}

export interface PartSearchResult {
  id: number;
  part_code: string;
  part_name: string;
  hsn_code: string | null;
  uom_code: string;
  supplier_id: number | null;
  supplier_name: string | null;
  default_gst_rate: number;
  default_rate: number;
  invoice_count: number;
  customer_count: number;
  total_quantity_sold: number;
  total_sales_value: number;
  last_sold_rate: number | null;
}

export interface PartInvoiceHistoryRow {
  invoice_number: string;
  invoice_date: string;
  customer_code: string;
  customer_name: string;
  quantity: number;
  rate_pre_unit: number;
  assessable_value: number;
  cgst_amount: number;
  SGSTAmount?: number;
  sgst_amount: number;
  igst_amount: number;
  total_value: number;
  status: string;
}

export interface ImportTemplateMapping {
  id: number;
  template_id: number;
  source_column: string;
  target_field: string;
  is_required: boolean;
}

export interface ImportTemplate {
  id: number;
  template_name: string;
  source_type: string;
  header_row_index: number;
  data_start_row_index: number;
  mappings: ImportTemplateMapping[];
}

export interface SpreadsheetHeaderColumn {
  index: number;
  name: string;
  sample_values: string[];
}

export interface TargetFieldSpec {
  key: string;
  label: string;
  required: boolean;
  description: string;
  default_aliases: string[];
}

export interface SpreadsheetInspection {
  file_name: string;
  total_rows: number;
  header_row_index: number;
  data_start_row_index: number;
  headers: SpreadsheetHeaderColumn[];
  target_fields: TargetFieldSpec[];
  suggested_mappings: ImportTemplateMapping[];
  unmapped_columns: string[];
}

export interface ImportValidationIssue {
  row_number: number;
  severity: string;
  field: string;
  message: string;
}

export interface ImportPreviewRow {
  row_number: number;
  invoice_number: string;
  invoice_date: string;
  customer_code: string;
  customer_name: string;
  part_code: string;
  hsn_code: string;
  quantity: number;
  rate_pre_unit: number;
  assessable_value: number;
  total_value: number;
}

export interface ImportPreview {
  file_name: string;
  file_hash: string;
  is_duplicate: boolean;
  existing_batch_at?: string;
  row_count: number;
  valid_count: number;
  unique_invoices: number;
  total_taxable: number;
  total_value: number;
  errors: ImportValidationIssue[];
  warnings: ImportValidationIssue[];
  sample_rows: ImportPreviewRow[];
}

export interface ImportResult {
  batch_id: number;
  batch_uuid: string;
  mode: string;
  inserted_invoices: number;
  updated_invoices: number;
  inserted_items: number;
  updated_items: number;
  total_value: number;
}

export interface ImportBatchSummary {
  id: number;
  batch_uuid: string;
  source_type: string;
  file_name: string;
  import_mode: string;
  row_count: number;
  inserted_count: number;
  updated_count: number;
  error_count: number;
  total_value: number;
  status: string;
  imported_by: string;
  created_at: string;
}

export interface HSNRecoveryReport {
  scanned_missing: number;
  tier1_exact: number;
  tier2_part: number;
  tier3_amount: number;
  updated_rows: number;
  unmatched_rows: number;
}

export interface InvoiceFilter {
  search_query: string;
  status_filter: string;
  statuses: string[];
  customer_id: number | null;
  supplier_id: number | null;
  date_from: string;
  date_to: string;
  min_value: number | null;
  max_value: number | null;
  sort_by: string;
  sort_dir: string;
  page: number;
  page_size: number;
}

export interface InvoiceSummary {
  id: number;
  invoice_number: string;
  invoice_date: string;
  customer_id: number;
  customer_code: string;
  customer_name: string;
  supplier_id: number | null;
  supplier_name: string | null;
  place_of_supply: string | null;
  status: string;
  version: number;
  item_count: number;
  total_taxable: number;
  total_cgst: number;
  total_sgst: number;
  total_igst: number;
  total_tax: number;
  total_value: number;
}

export interface InvoiceRegisterSummary {
  total_count: number;
  verified_count: number;
  pending_count: number;
  cancelled_count: number;
  total_taxable: number;
  total_tax: number;
  total_value: number;
}

export interface InvoicePageResult {
  rows: InvoiceSummary[] | null;
  summary: InvoiceRegisterSummary;
  page: number;
  page_size: number;
}

export interface InvoiceHeader {
  id: number;
  invoice_number: string;
  invoice_date: string;
  customer_id: number;
  customer_code: string;
  customer_name: string;
  supplier_id: number | null;
  place_of_supply: string | null;
  reverse_charge: string;
  invoice_type: string;
  irn: string | null;
  irn_date: string | null;
  status: string;
  version: number;
  total_taxable: number;
  total_cgst: number;
  total_sgst: number;
  total_igst: number;
  total_value: number;
}

export interface InvoiceItemRow {
  id: number;
  invoice_number: string;
  item_id: number | null;
  part_code: string;
  description: string | null;
  hsn_code: string | null;
  uom_code: string;
  quantity: number;
  rate_pre_unit: number;
  assessable_value: number;
  cgst_rate: number;
  cgst_amount: number;
  sgst_rate: number;
  sgst_amount: number;
  igst_rate: number;
  igst_amount: number;
  total_value: number;
}

export interface InvoiceDetails {
  header: InvoiceHeader;
  items: InvoiceItemRow[];
}

export interface InvoiceItemUpdatePayload {
  id: number | null;
  part_code: string;
  description: string;
  hsn_code: string;
  uom_code: string;
  quantity: number;
  rate_pre_unit: number;
  cgst_rate: number;
  sgst_rate: number;
  igst_rate: number;
}

export interface InvoiceUpdatePayload {
  invoice_number: string;
  expected_version: number;
  customer_id: number;
  place_of_supply: string | null;
  reverse_charge: string;
  invoice_type: string;
  irn: string | null;
  irn_date: string | null;
  status: string;
  edit_reason: string;
  items: InvoiceItemUpdatePayload[];
}

export interface BulkSelectionPayload {
  mode: "explicit" | "filtered" | "filtered_except";
  invoice_numbers: string[];
  excluded: string[];
  filter: InvoiceFilter;
}

export interface BulkActionResult {
  batch_id: string;
  updated: number;
  skipped: number;
  failed: number;
  execution_time_ms: number;
}

export interface AuditLogRow {
  id: number;
  timestamp: string;
  actor_username: string;
  user_action: string;
  table_name: string;
  record_id: string;
  old_value: string | null;
  new_value: string | null;
}

const PKG = "salesmonitor/backend/internal/wails/bindings";

export const WorkspaceApi = {
  listWorkspaces: () => Call.ByName(`${PKG}.WorkspaceBinding.ListWorkspaces`) as Promise<WorkspaceSummary[]>,
  openWorkspace: (input: OpenWorkspaceInput) =>
    Call.ByName(`${PKG}.WorkspaceBinding.OpenWorkspace`, input) as Promise<OpenWorkspaceResult>,
  setupInitialAdmin: (username: string, displayName: string, password: string) =>
    Call.ByName(`${PKG}.WorkspaceBinding.SetupInitialAdmin`, username, displayName, password) as Promise<SessionInfo>,
  login: (username: string, password: string) =>
    Call.ByName(`${PKG}.WorkspaceBinding.Login`, username, password) as Promise<SessionInfo>,
  currentSession: () => Call.ByName(`${PKG}.WorkspaceBinding.CurrentSession`) as Promise<SessionInfo | null>,
  logout: () => Call.ByName(`${PKG}.WorkspaceBinding.Logout`) as Promise<void>,
  lockWorkspace: () => Call.ByName(`${PKG}.WorkspaceBinding.LockWorkspace`) as Promise<void>,
};

export const MaintenanceApi = {
  checkIntegrity: () => Call.ByName(`${PKG}.MaintenanceBinding.CheckIntegrity`) as Promise<IntegrityCheckResult>,
  optimizeDatabase: () => Call.ByName(`${PKG}.MaintenanceBinding.OptimizeDatabase`) as Promise<void>,
  getBackupStatus: () => Call.ByName(`${PKG}.MaintenanceBinding.GetBackupStatus`) as Promise<BackupStatus>,
  listLocalBackups: () => Call.ByName(`${PKG}.MaintenanceBinding.ListLocalBackups`) as Promise<string[]>,
  createEncryptedBackup: (passphrase: string, useSaveDialog: boolean) =>
    Call.ByName(`${PKG}.MaintenanceBinding.CreateEncryptedBackup`, passphrase, useSaveDialog) as Promise<BackupMetadata | null>,
  restoreEncryptedBackup: (passphrase: string) =>
    Call.ByName(`${PKG}.MaintenanceBinding.RestoreEncryptedBackup`, passphrase) as Promise<BackupMetadata | null>,
  getDiagnostics: () => Call.ByName(`${PKG}.MaintenanceBinding.GetDiagnostics`) as Promise<DiagnosticsInfo>,
  saveGDriveClientConfig: (clientId: string, clientSecret: string) =>
    Call.ByName(`${PKG}.MaintenanceBinding.SaveGDriveClientConfig`, { client_id: clientId, client_secret: clientSecret }) as Promise<void>,
  getGDriveStatus: () => Call.ByName(`${PKG}.MaintenanceBinding.GetGDriveStatus`) as Promise<GDriveStatus>,
  connectGDrive: () => Call.ByName(`${PKG}.MaintenanceBinding.ConnectGDrive`) as Promise<GDriveStatus>,
  uploadGDriveBackup: (passphrase: string) =>
    Call.ByName(`${PKG}.MaintenanceBinding.UploadGDriveBackup`, passphrase) as Promise<GDriveBackupFile>,
  listGDriveBackups: () => Call.ByName(`${PKG}.MaintenanceBinding.ListGDriveBackups`) as Promise<GDriveBackupFile[]>,
  restoreGDriveBackup: (fileId: string, passphrase: string) =>
    Call.ByName(`${PKG}.MaintenanceBinding.RestoreGDriveBackup`, fileId, passphrase) as Promise<BackupMetadata>,
  disconnectGDrive: () => Call.ByName(`${PKG}.MaintenanceBinding.DisconnectGDrive`) as Promise<void>,
};

export const CompanyApi = {
  getProfile: () => Call.ByName(`${PKG}.CompanyBinding.GetProfile`) as Promise<CompanyProfile>,
  saveProfile: (p: CompanyProfile) => Call.ByName(`${PKG}.CompanyBinding.SaveProfile`, p) as Promise<CompanyProfile>,
  pickLogoAsDataURL: () => Call.ByName(`${PKG}.CompanyBinding.PickLogoAsDataURL`) as Promise<string>,
};

export const CustomerApi = {
  listCustomers: () => Call.ByName(`${PKG}.CustomerBinding.ListCustomers`) as Promise<CustomerMasterRow[]>,
  listCategories: () => Call.ByName(`${PKG}.CustomerBinding.ListCategories`) as Promise<CustomerCategory[]>,
  createCategory: (name: string) => Call.ByName(`${PKG}.CustomerBinding.CreateCategory`, name) as Promise<CustomerCategory>,
  deleteCategory: (id: number) => Call.ByName(`${PKG}.CustomerBinding.DeleteCategory`, id) as Promise<void>,
  createCustomer: (p: CustomerMasterPayload) => Call.ByName(`${PKG}.CustomerBinding.CreateCustomer`, p) as Promise<CustomerMasterRow>,
  updateCustomer: (p: CustomerMasterPayload) => Call.ByName(`${PKG}.CustomerBinding.UpdateCustomer`, p) as Promise<CustomerMasterRow>,
  exportTemplate: () => Call.ByName(`${PKG}.CustomerBinding.ExportTemplate`) as Promise<string>,
  pickAndPreviewImport: () =>
    Call.ByName(`${PKG}.CustomerBinding.PickAndPreviewImport`) as Promise<[string, CustomerImportPreview | null]>,
  commitImportFile: (filePath: string) =>
    Call.ByName(`${PKG}.CustomerBinding.CommitImportFile`, filePath) as Promise<CustomerImportResult>,
};

export const CatalogApi = {
  listSuppliers: () => Call.ByName(`${PKG}.CatalogBinding.ListSuppliers`) as Promise<SupplierRow[]>,
  searchParts: (query: string, supplierId: number | null, dateFrom: string, dateTo: string) =>
    Call.ByName(`${PKG}.CatalogBinding.SearchParts`, query, supplierId, dateFrom, dateTo) as Promise<PartSearchResult[]>,
  getPartInvoiceHistory: (partCode: string, dateFrom: string, dateTo: string) =>
    Call.ByName(`${PKG}.CatalogBinding.GetPartInvoiceHistory`, partCode, dateFrom, dateTo) as Promise<PartInvoiceHistoryRow[]>,
};

export const ImportApi = {
  listTemplates: () => Call.ByName(`${PKG}.ImportBinding.ListTemplates`) as Promise<ImportTemplate[]>,
  saveTemplate: (tpl: ImportTemplate) => Call.ByName(`${PKG}.ImportBinding.SaveTemplate`, tpl) as Promise<ImportTemplate>,
  deleteTemplate: (templateId: number) => Call.ByName(`${PKG}.ImportBinding.DeleteTemplate`, templateId) as Promise<void>,
  inspectSpreadsheetHeaders: (filePath: string, headerRowIndex: number, dataStartRowIndex: number, templateId: number) =>
    Call.ByName(
      `${PKG}.ImportBinding.InspectSpreadsheetHeaders`,
      filePath,
      headerRowIndex,
      dataStartRowIndex,
      templateId
    ) as Promise<SpreadsheetInspection>,
  pickSalesSpreadsheet: () => Call.ByName(`${PKG}.ImportBinding.PickSalesSpreadsheet`) as Promise<string>,
  previewSalesImport: (filePath: string, templateId: number) =>
    Call.ByName(`${PKG}.ImportBinding.PreviewSalesImport`, filePath, templateId) as Promise<ImportPreview>,
  previewSalesImportWithTemplate: (filePath: string, tpl: ImportTemplate) =>
    Call.ByName(`${PKG}.ImportBinding.PreviewSalesImportWithTemplate`, filePath, tpl) as Promise<ImportPreview>,
  commitSalesImport: (filePath: string, templateId: number, mode: "Append" | "ReSync") =>
    Call.ByName(`${PKG}.ImportBinding.CommitSalesImport`, filePath, templateId, mode) as Promise<ImportResult>,
  commitSalesImportWithTemplate: (filePath: string, tpl: ImportTemplate, mode: "Append" | "ReSync") =>
    Call.ByName(`${PKG}.ImportBinding.CommitSalesImportWithTemplate`, filePath, tpl, mode) as Promise<ImportResult>,
  listBatches: () => Call.ByName(`${PKG}.ImportBinding.ListBatches`) as Promise<ImportBatchSummary[]>,
  rollbackBatch: (batchId: number) => Call.ByName(`${PKG}.ImportBinding.RollbackBatch`, batchId) as Promise<void>,
  recoverHSNFromSpreadsheet: (filePath: string, templateId: number) =>
    Call.ByName(`${PKG}.ImportBinding.RecoverHSNFromSpreadsheet`, filePath, templateId) as Promise<HSNRecoveryReport>,
};

export const InvoiceApi = {
  listPaginated: (filter: InvoiceFilter) => Call.ByName(`${PKG}.InvoiceBinding.ListPaginated`, filter) as Promise<InvoicePageResult>,
  getDetails: (invoiceNumber: string) => Call.ByName(`${PKG}.InvoiceBinding.GetDetails`, invoiceNumber) as Promise<InvoiceDetails>,
  validateEditEligibility: (invoiceNumber: string) => Call.ByName(`${PKG}.InvoiceBinding.ValidateEditEligibility`, invoiceNumber) as Promise<void>,
  updateStatus: (invoiceNumber: string, newStatus: string) => Call.ByName(`${PKG}.InvoiceBinding.UpdateStatus`, invoiceNumber, newStatus) as Promise<void>,
  updateRecord: (payload: InvoiceUpdatePayload) => Call.ByName(`${PKG}.InvoiceBinding.UpdateRecord`, payload) as Promise<void>,
  bulkVerify: (sel: BulkSelectionPayload) => Call.ByName(`${PKG}.InvoiceBinding.BulkVerify`, sel) as Promise<BulkActionResult>,
  deleteRecord: (invoiceNumber: string) => Call.ByName(`${PKG}.InvoiceBinding.DeleteRecord`, invoiceNumber) as Promise<void>,
  getAuditLogs: (tableName: string, recordID: string) => Call.ByName(`${PKG}.InvoiceBinding.GetAuditLogs`, tableName, recordID) as Promise<AuditLogRow[]>,
};

// --- Phase 3: Customer Credit Notes ---

export type CreditNoteStatus = "Draft" | "Review" | "Approved" | "Exported";

export interface CreditNoteHeader {
  id: number;
  credit_note_number: string;
  invoice_number: string;
  customer_id: number;
  credit_note_date: string;
  status: CreditNoteStatus;
  reason: string | null;
  remarks: string | null;
  revision_no: number;
  snapshot_version: number;
  is_deleted: boolean;
  deleted_at: string | null;
  deleted_by: string | null;
  submitted_at: string | null;
  submitted_by: string | null;
  approved_at: string | null;
  approved_by: string | null;
  exported_at: string | null;
  exported_by: string | null;
  print_count: number;
  frozen_company_name: string | null;
  frozen_company_address: string | null;
  frozen_company_gstin: string | null;
  frozen_company_pan: string | null;
  frozen_customer_name: string | null;
  frozen_customer_address: string | null;
  frozen_customer_gstin: string | null;
  frozen_customer_pan: string | null;
  frozen_customer_state: string | null;
  frozen_customer_pincode: string | null;
  frozen_place_of_supply: string | null;
  frozen_currency: string;
  created_by: string;
  created_at: string;
  updated_at: string;
}

export interface CreditNoteItemRow {
  id: number;
  credit_note_number: string;
  invoice_item_id: number;
  part_code: string;
  frozen_unit_of_measure: string;
  quantity: number;
  rate_pre_unit: number;
  assessable_value: number;
  cgst_rate: number;
  cgst_amount: number;
  sgst_rate: number;
  sgst_amount: number;
  igst_rate: number;
  igst_amount: number;
  total_value: number;
  original_quantity: number;
  original_rate_pre_unit: number;
}

export interface CreditNoteTaxSummary {
  total_taxable: number;
  total_cgst: number;
  total_sgst: number;
  total_igst: number;
  total_value: number;
}

export interface CreditNoteCapabilities {
  can_edit: boolean;
  can_submit: boolean;
  can_approve: boolean;
  can_reject: boolean;
  can_export: boolean;
  can_delete: boolean;
  can_restore: boolean;
  can_print: boolean;
}

export interface CreditNoteListRow {
  id: number;
  credit_note_number: string;
  invoice_number: string;
  customer_name: string;
  credit_note_date: string;
  status: CreditNoteStatus;
  revision_no: number;
  print_count: number;
  is_deleted: boolean;
  total_taxable: number;
  total_tax: number;
  total_value: number;
}

export interface CreditNoteDetails {
  header: CreditNoteHeader;
  items: CreditNoteItemRow[];
  tax_summary: CreditNoteTaxSummary;
  capabilities: CreditNoteCapabilities;
}

export interface CreditNoteUpdatePayload {
  credit_note_number: string;
  new_credit_note_number: string | null;
  credit_note_date: string;
  remarks: string | null;
  reason: string | null;
  items: { invoice_item_id: number; quantity: number; rate_pre_unit: number }[];
  expected_revision_no: number;
}

export const CreditNoteApi = {
  list: (includeDeleted: boolean) =>
    Call.ByName(`${PKG}.CreditNoteBinding.ListCreditNotes`, includeDeleted) as Promise<CreditNoteListRow[]>,
  getDetails: (cnNo: string) =>
    Call.ByName(`${PKG}.CreditNoteBinding.GetDetails`, cnNo) as Promise<CreditNoteDetails>,
  generate: (invoiceNumber: string, cnDate: string, remarks: string | null, reason: string | null) =>
    Call.ByName(`${PKG}.CreditNoteBinding.GenerateCreditNote`, invoiceNumber, cnDate, remarks, reason) as Promise<CreditNoteDetails>,
  updateRecord: (payload: CreditNoteUpdatePayload) =>
    Call.ByName(`${PKG}.CreditNoteBinding.UpdateRecord`, payload) as Promise<CreditNoteDetails>,
  submitForReview: (cnNo: string) =>
    Call.ByName(`${PKG}.CreditNoteBinding.SubmitForReview`, cnNo) as Promise<CreditNoteDetails>,
  rejectToDraft: (cnNo: string) =>
    Call.ByName(`${PKG}.CreditNoteBinding.RejectToDraft`, cnNo) as Promise<CreditNoteDetails>,
  approve: (cnNo: string) =>
    Call.ByName(`${PKG}.CreditNoteBinding.ApproveRecord`, cnNo) as Promise<CreditNoteDetails>,
  markExported: (cnNo: string) =>
    Call.ByName(`${PKG}.CreditNoteBinding.MarkExported`, cnNo) as Promise<CreditNoteDetails>,
  softDelete: (cnNo: string, typedConfirmation: string) =>
    Call.ByName(`${PKG}.CreditNoteBinding.SoftDelete`, cnNo, typedConfirmation) as Promise<void>,
  restore: (cnNo: string) =>
    Call.ByName(`${PKG}.CreditNoteBinding.RestoreRecord`, cnNo) as Promise<CreditNoteDetails>,
  logPrint: (cnNo: string, eventType: string) =>
    Call.ByName(`${PKG}.CreditNoteBinding.LogPrint`, cnNo, eventType) as Promise<number>,
  exportEInvoiceJSON: (cnNumbers: string[]) =>
    Call.ByName(`${PKG}.CreditNoteBinding.ExportEInvoiceJSONWithDialog`, cnNumbers) as Promise<number>,
  exportXLSX: (cnNo: string) =>
    Call.ByName(`${PKG}.CreditNoteBinding.ExportCreditNoteXLSXWithDialog`, cnNo) as Promise<string>,
};

// --- Phase 3: Customer Price Revisions & Debit Notes ---

export interface CustomerPartRow {
  part_number: string;
  part_description: string;
  current_price: number;
  source: string;
}

export interface CustomerPriceMasterRow {
  id: number;
  customer_id: number;
  customer_name: string;
  part_number: string;
  part_description: string | null;
  current_price: number;
  effective_date: string;
  effective_to: string | null;
  is_active: boolean;
}

export interface CustomerPriceHistoryRow {
  id: number;
  customer_id: number;
  part_number: string;
  old_price: number;
  new_price: number;
  effective_date: string;
  changed_by: string;
  created_at: string;
}

export interface CustomerPriceRevisionInputItem {
  revision_id: number;
  part_number: string;
  old_price: number;
  new_price: number;
  difference: number;
  price_source: string;
  remarks: string | null;
}

export interface CustomerPriceRevisionParseResult {
  items: CustomerPriceRevisionInputItem[];
  valid_count: number;
  validation_errors: string[];
}

export interface CustomerPriceRevisionRow {
  id: number;
  revision_no: string;
  customer_id: number;
  customer_name: string;
  effective_from: string;
  customer_po: string | null;
  customer_ref: string | null;
  remarks: string | null;
  status: string;
  created_by: string;
  created_at: string;
}

export interface SimulatedDebitNoteLine {
  id: number;
  invoice_id: number;
  invoice_item_id: number;
  invoice_number: string;
  invoice_date: string;
  part_code: string;
  frozen_part_description: string | null;
  original_qty: number;
  previously_recovered: number;
  recovered_qty: number;
  rate_pre_unit: number;
  new_price: number;
  difference: number;
  assessable_difference: number;
  gst_type: string;
  cgst_rate: number;
  cgst_amount: number;
  sgst_rate: number;
  sgst_amount: number;
  igst_rate: number;
  igst_amount: number;
  total_difference: number;
  status: string;
}

export interface CustomerDebitNoteSimulation {
  customer_id: number;
  period_from: string;
  period_to: string;
  total_invoices: number;
  total_quantity: number;
  total_taxable: number;
  total_cgst: number;
  total_sgst: number;
  total_igst: number;
  grand_total: number;
  warnings: string[];
  items: SimulatedDebitNoteLine[];
}

export interface CustomerDebitNoteRow {
  id: number;
  debit_note_no: string;
  annexure_no: string;
  customer_id: number;
  revision_id: number | null;
  case_id: number | null;
  debit_note_date: string;
  period_from: string;
  period_to: string;
  reference: string | null;
  currency: string;
  exchange_rate: number;
  remarks: string | null;
  status: string;
  total_taxable: number;
  total_cgst: number;
  total_sgst: number;
  total_igst: number;
  total_value: number;
  paid_amount: number;
  outstanding_amount: number;
  frozen_company_name: string | null;
  frozen_company_address: string | null;
  frozen_company_gstin: string | null;
  frozen_company_pan: string | null;
  frozen_customer_name: string | null;
  frozen_customer_gstin: string | null;
  frozen_customer_address: string | null;
  frozen_customer_state: string | null;
  created_by: string;
  created_at: string;
}

export interface CustomerDebitNoteDetails {
  header: CustomerDebitNoteRow;
  items: SimulatedDebitNoteLine[];
  events: { id: number; debit_note_id: number; event_type: string; details: string | null; actor: string; created_at: string }[];
  approvals: { id: number; debit_note_id: number; action: string; comments: string | null; actor: string; created_at: string }[];
  journal_entries: { id: number; debit_note_id: number; account_code: string; account_name: string; debit: number; credit: number; narration: string | null; created_at: string }[];
}

export interface CustomerDebitNoteReportRow {
  key: string;
  label: string;
  sub_label: string;
  count: number;
  quantity: number;
  taxable: number;
  total_gst: number;
  total_value: number;
  outstanding: number;
}

export const DebitNoteApi = {
  getCustomerParts: (customerId: number) =>
    Call.ByName(`${PKG}.DebitNoteBinding.GetCustomerParts`, customerId) as Promise<CustomerPartRow[]>,
  getAllItems: () =>
    Call.ByName(`${PKG}.DebitNoteBinding.GetAllItems`) as Promise<CustomerPartRow[]>,
  getPriceMaster: (customerId: number) =>
    Call.ByName(`${PKG}.DebitNoteBinding.GetPriceMaster`, customerId) as Promise<CustomerPriceMasterRow[]>,
  savePriceMaster: (input: {
    customer_id: number;
    part_number: string;
    part_description: string | null;
    new_price: number;
    effective_date: string;
  }) => Call.ByName(`${PKG}.DebitNoteBinding.SavePriceMaster`, input) as Promise<CustomerPriceMasterRow>,
  getPriceHistory: (customerId: number, partNumber: string) =>
    Call.ByName(`${PKG}.DebitNoteBinding.GetPriceHistory`, customerId, partNumber) as Promise<CustomerPriceHistoryRow[]>,
  exportRevisionTemplate: (customerId: number) =>
    Call.ByName(`${PKG}.DebitNoteBinding.ExportRevisionTemplateWithDialog`, customerId) as Promise<string>,
  parseRevisionExcel: (customerId: number) =>
    Call.ByName(`${PKG}.DebitNoteBinding.ParseRevisionExcelWithDialog`, customerId) as Promise<CustomerPriceRevisionParseResult | null>,
  createPriceRevision: (input: {
    customer_id: number;
    effective_from: string;
    customer_po: string | null;
    customer_ref: string | null;
    remarks: string | null;
    items: CustomerPriceRevisionInputItem[];
  }) => Call.ByName(`${PKG}.DebitNoteBinding.CreatePriceRevision`, input) as Promise<CustomerPriceRevisionRow>,
  listPriceRevisions: (customerId: number) =>
    Call.ByName(`${PKG}.DebitNoteBinding.ListPriceRevisions`, customerId) as Promise<CustomerPriceRevisionRow[]>,
  getRevisionItems: (revisionId: number) =>
    Call.ByName(`${PKG}.DebitNoteBinding.GetRevisionItems`, revisionId) as Promise<CustomerPriceRevisionInputItem[]>,
  simulateRecovery: (input: {
    customer_id: number;
    period_from: string;
    period_to: string;
    items: CustomerPriceRevisionInputItem[];
  }) => Call.ByName(`${PKG}.DebitNoteBinding.SimulateRecovery`, input) as Promise<CustomerDebitNoteSimulation>,
  generateDebitNote: (input: {
    customer_id: number;
    revision_id: number | null;
    period_from: string;
    period_to: string;
    debit_note_date: string;
    reference: string | null;
    currency: string;
    exchange_rate: number;
    remarks: string | null;
    idempotency_key: string;
    items: SimulatedDebitNoteLine[];
  }) => Call.ByName(`${PKG}.DebitNoteBinding.GenerateDebitNote`, input) as Promise<CustomerDebitNoteDetails>,
  listDebitNotes: (customerId: number, status: string, search: string) =>
    Call.ByName(`${PKG}.DebitNoteBinding.ListDebitNotes`, customerId, status, search) as Promise<CustomerDebitNoteRow[]>,
  getDebitNoteDetails: (debitNoteId: number) =>
    Call.ByName(`${PKG}.DebitNoteBinding.GetDebitNoteDetails`, debitNoteId) as Promise<CustomerDebitNoteDetails>,
  updateDebitNoteLines: (debitNoteId: number, keepMapIds: number[]) =>
    Call.ByName(`${PKG}.DebitNoteBinding.UpdateDebitNoteLines`, debitNoteId, keepMapIds) as Promise<CustomerDebitNoteDetails>,
  updateDebitNoteStatus: (debitNoteId: number, targetStatus: string, comments: string) =>
    Call.ByName(`${PKG}.DebitNoteBinding.UpdateDebitNoteStatus`, debitNoteId, targetStatus, comments) as Promise<CustomerDebitNoteDetails>,
  cancelDebitNote: (debitNoteId: number, reason: string) =>
    Call.ByName(`${PKG}.DebitNoteBinding.CancelDebitNote`, debitNoteId, reason) as Promise<CustomerDebitNoteDetails>,
  recordPayment: (debitNoteId: number, amount: number, reference: string) =>
    Call.ByName(`${PKG}.DebitNoteBinding.RecordPayment`, debitNoteId, amount, reference) as Promise<CustomerDebitNoteDetails>,
  getReports: (reportType: string, customerId: number, fromDate: string, toDate: string) =>
    Call.ByName(`${PKG}.DebitNoteBinding.GetReports`, reportType, customerId, fromDate, toDate) as Promise<CustomerDebitNoteReportRow[]>,
};

// --- Phase 4: Dashboard, Category/HSN Reports, Unified Exports & Statutory Audits ---

export interface FinancialYearRow {
  id: number;
  fy_label: string;
  start_date: string;
  end_date: string;
  is_active: boolean;
}

export interface MonthlySalesRow {
  month_label: string;
  total_taxable: number;
  total_cgst: number;
  total_sgst: number;
  total_igst: number;
  total_value: number;
  invoice_count: number;
}

export interface GstRateSummaryRow {
  gst_rate: number;
  taxable_amount: number;
  cgst_amount: number;
  sgst_amount: number;
  igst_amount: number;
  total_tax: number;
  invoice_count: number;
}

export interface RankingRow {
  rank: number;
  code: string;
  name: string;
  total_value: number;
  total_qty: number;
  invoice_count: number;
}

export interface DashboardMetrics {
  period_from: string;
  period_to: string;
  today_sales: number;
  mtd_sales: number;
  ytd_sales: number;
  comparative_growth_percent: number;
  pending_credit_notes_count: number;
  pending_debit_notes_count: number;
  cancelled_invoices_count: number;
  active_invoices_count: number;
  import_errors_count: number;
  gst_payable_summary: {
    total_taxable: number;
    total_cgst: number;
    total_sgst: number;
    total_igst: number;
    total_gross: number;
  };
  monthly_series: MonthlySalesRow[] | null;
  gst_rate_summary: GstRateSummaryRow[] | null;
  top_customers: RankingRow[] | null;
  top_suppliers: RankingRow[] | null;
  top_parts: RankingRow[] | null;
  recent_activity: string[] | null;
}

export interface CategoryReportFilter {
  date_from: string;
  date_to: string;
  include_cancelled: boolean;
  category_ids: number[];
  show_empty_categories: boolean;
}

export interface CategorySalesRow {
  category_id: number | null;
  category_name: string;
  customer_count: number;
  invoice_count: number;
  total_taxable: number;
  total_cgst: number;
  total_sgst: number;
  total_igst: number;
  total_value: number;
}

export interface CategoryCustomerBreakdownRow {
  customer_id: number;
  customer_code: string;
  report_name: string;
  invoice_count: number;
  last_invoice_date: string | null;
  total_taxable: number;
  total_gst: number;
  total_value: number;
}

export interface CategoryReportResult {
  rows: CategorySalesRow[] | null;
  totals: {
    total_categories: number;
    total_customers: number;
    total_invoices: number;
    total_taxable: number;
    total_cgst: number;
    total_sgst: number;
    total_igst: number;
    grand_total_value: number;
    largest_category_name: string;
    largest_category_share: number;
  };
  filter: CategoryReportFilter;
  generated_at: string;
}

export interface HsnReportFilter {
  date_from: string;
  date_to: string;
  include_cancelled: boolean;
  hsn_codes: string[];
  show_empty_hsn: boolean;
}

export interface HsnSalesRow {
  hsn_code: string;
  description: string;
  uom_code: string;
  uqc: string;
  gst_rate: number;
  total_quantity: number;
  item_count: number;
  customer_count: number;
  invoice_count: number;
  total_taxable: number;
  total_cgst: number;
  total_sgst: number;
  total_igst: number;
  total_tax: number;
  total_value: number;
}

export interface HsnItemBreakdownRow {
  hsn_code: string;
  part_code: string;
  part_name: string;
  uom_code: string;
  default_gst_rate: number;
  total_quantity: number;
  avg_rate: number;
  customer_count: number;
  invoice_count: number;
  total_taxable: number;
  total_cgst: number;
  total_sgst: number;
  total_igst: number;
  total_tax: number;
  total_value: number;
}

export interface HsnInvoiceBreakdownRow {
  invoice_number: string;
  invoice_date: string;
  customer_code: string;
  customer_name: string;
  part_code: string;
  part_name: string;
  quantity: number;
  uom_code: string;
  rate_pre_unit: number;
  assessable_value: number;
  cgst_rate: number;
  cgst_amount: number;
  sgst_rate: number;
  sgst_amount: number;
  igst_rate: number;
  igst_amount: number;
  total_value: number;
  status: string;
}

export interface HsnReportResult {
  rows: HsnSalesRow[] | null;
  totals: {
    total_hsn_codes: number;
    total_items: number;
    total_customers: number;
    total_invoices: number;
    total_quantity: number;
    total_taxable: number;
    total_cgst: number;
    total_sgst: number;
    total_igst: number;
    total_tax: number;
    grand_total_value: number;
    top_hsn_code: string;
    top_hsn_description: string;
    top_hsn_share: number;
  };
  filter: HsnReportFilter;
  generated_at: string;
}

export interface TallyExportRow {
  cust_code: string;
  cust_name: string;
  inv_date: string;
  re_type: string;
  inv_no: string;
  part_code: string;
  part_name: string;
  tariff: string;
  qty: number;
  bas_price: number;
  ass_val: number;
  cgst: number;
  sgst: number;
  igst: number;
  amot: number;
  inv_val: number;
  igst_yes_no: string;
  percentage: number;
}

export interface TallyExportOptions {
  date_from: string;
  date_to: string;
  status_filter: string;
  split_mode: "merge" | "suffix";
  block_unmapped_customers: boolean;
}

export interface ExportResult {
  format: string;
  output_path: string;
  row_count: number;
  message: string;
}

export interface ReconInvoiceSide {
  invoice_number: string;
  invoice_date: string;
  customer_name: string;
  customer_gstin: string;
  place_of_supply: string;
  status: string;
  irn: string;
  taxable_value: number;
  cgst_value: number;
  sgst_value: number;
  igst_value: number;
  total_tax: number;
  total_value: number;
}

export interface ReconItem {
  key: string;
  status: string;
  status_label: string;
  severity: string;
  books: ReconInvoiceSide | null;
  portal: ReconInvoiceSide | null;
  diff_taxable: number;
  diff_cgst: number;
  diff_sgst: number;
  diff_igst: number;
  diff_total_tax: number;
  diff_total_value: number;
  diagnosis: string;
  action: string;
}

export interface AuditReconciliationResult {
  audit_type: "GSTR1" | "EINVOICE";
  date_from: string;
  date_to: string;
  tolerance: number;
  metrics: {
    total_books: number;
    total_portal: number;
    matched_count: number;
    mismatch_count: number;
    books_only_count: number;
    portal_only_count: number;
    cancelled_mismatch_count: number;
    irn_missing_in_books_count: number;
    duplicate_count: number;
    books_total_taxable: number;
    books_total_tax: number;
    portal_total_taxable: number;
    portal_total_tax: number;
    net_variance: number;
    compliance_score: number;
  };
  items: ReconItem[] | null;
  generated_at: string;
}

export interface BenfordDigitStat {
  digit: number;
  observed_count: number;
  observed_percent: number;
  expected_percent: number;
  deviation: number;
}

export interface StatutoryFinding {
  id: string;
  rule_code: string;
  category: string;
  category_label: string;
  severity: "CRITICAL" | "HIGH" | "MEDIUM" | "LOW";
  title: string;
  description: string;
  reference_no: string;
  voucher_date: string;
  customer_name: string;
  customer_gstin: string;
  amount: number;
  tax_amount: number;
  statutory_reference: string;
  recommendation: string;
}

export interface ProfessionalAuditReport {
  date_from: string;
  date_to: string;
  sampling_method: string;
  metrics: {
    total_vouchers: number;
    audited_turnover: number;
    audited_tax: number;
    critical_count: number;
    high_count: number;
    medium_count: number;
    low_count: number;
    risk_score: number;
    benford_mad: number;
    benford_conformity: string;
    numbering_exceptions: number;
    gstin_exceptions: number;
    pos_exceptions: number;
    rate_exceptions: number;
    outlier_exceptions: number;
    void_exceptions: number;
  };
  benford_stats: BenfordDigitStat[];
  findings: StatutoryFinding[] | null;
  generated_at: string;
}

export const DashboardApi = {
  getFinancialYears: () => Call.ByName(`${PKG}.DashboardBinding.GetFinancialYears`) as Promise<FinancialYearRow[]>,
  getMetrics: (dateFrom: string, dateTo: string) =>
    Call.ByName(`${PKG}.DashboardBinding.GetMetrics`, dateFrom, dateTo) as Promise<DashboardMetrics>,
};

export const ReportApi = {
  getCategoryReport: (filter: CategoryReportFilter) =>
    Call.ByName(`${PKG}.ReportBinding.GetCategoryReport`, filter) as Promise<CategoryReportResult>,
  getCategoryCustomerBreakdown: (filter: CategoryReportFilter, categoryId: number | null) =>
    Call.ByName(`${PKG}.ReportBinding.GetCategoryCustomerBreakdown`, filter, categoryId) as Promise<CategoryCustomerBreakdownRow[]>,
  getHSNReport: (filter: HsnReportFilter) =>
    Call.ByName(`${PKG}.ReportBinding.GetHSNReport`, filter) as Promise<HsnReportResult>,
  getHSNItemBreakdown: (filter: HsnReportFilter, hsnCode: string) =>
    Call.ByName(`${PKG}.ReportBinding.GetHSNItemBreakdown`, filter, hsnCode) as Promise<HsnItemBreakdownRow[]>,
  getHSNInvoiceBreakdown: (filter: HsnReportFilter, hsnCode: string, partCode: string) =>
    Call.ByName(`${PKG}.ReportBinding.GetHSNInvoiceBreakdown`, filter, hsnCode, partCode) as Promise<HsnInvoiceBreakdownRow[]>,
  exportCategoryReport: (filter: CategoryReportFilter) =>
    Call.ByName(`${PKG}.ReportBinding.ExportCategoryReportWithDialog`, filter) as Promise<ExportResult | null>,
  exportHSNReport: (filter: HsnReportFilter) =>
    Call.ByName(`${PKG}.ReportBinding.ExportHSNReportWithDialog`, filter) as Promise<ExportResult | null>,
};

export const ExportApi = {
  queryTallyRows: (opts: TallyExportOptions) =>
    Call.ByName(`${PKG}.ExportBinding.QueryTallyRows`, opts) as Promise<TallyExportRow[]>,
  exportTallyExcel: (opts: TallyExportOptions) =>
    Call.ByName(`${PKG}.ExportBinding.ExportTallyExcelWithDialog`, opts) as Promise<ExportResult | null>,
  exportStandardExcel: (opts: TallyExportOptions) =>
    Call.ByName(`${PKG}.ExportBinding.ExportStandardExcelWithDialog`, opts) as Promise<ExportResult | null>,
  exportCSV: (opts: TallyExportOptions) =>
    Call.ByName(`${PKG}.ExportBinding.ExportCSVWithDialog`, opts) as Promise<ExportResult | null>,
  exportPDF: (opts: TallyExportOptions) =>
    Call.ByName(`${PKG}.ExportBinding.ExportPDFWithDialog`, opts) as Promise<ExportResult | null>,
};

export const AuditApi = {
  runGstr1Audit: (dateFrom: string, dateTo: string, tolerance: number) =>
    Call.ByName(`${PKG}.AuditBinding.RunGstr1AuditWithDialog`, dateFrom, dateTo, tolerance) as Promise<AuditReconciliationResult | null>,
  runEInvoiceAudit: (dateFrom: string, dateTo: string, tolerance: number) =>
    Call.ByName(`${PKG}.AuditBinding.RunEInvoiceAuditWithDialog`, dateFrom, dateTo, tolerance) as Promise<AuditReconciliationResult | null>,
  runProfessionalAudit: (dateFrom: string, dateTo: string, samplingMethod: string, materialityThreshold: number) =>
    Call.ByName(`${PKG}.AuditBinding.RunProfessionalAudit`, dateFrom, dateTo, samplingMethod, materialityThreshold) as Promise<ProfessionalAuditReport>,
  exportReconCSV: (res: AuditReconciliationResult) =>
    Call.ByName(`${PKG}.AuditBinding.ExportReconCSVWithDialog`, res) as Promise<string>,
  exportFindingsCSV: (findings: StatutoryFinding[]) =>
    Call.ByName(`${PKG}.AuditBinding.ExportFindingsCSVWithDialog`, findings) as Promise<string>,
};

// --- Phase 5: Signed Application Updater & App Settings ---

export interface BuildConstants {
  app_version: string;
  build_date: string;
  git_commit: string;
  build_number: string;
  go_version: string;
  target_os: string;
  target_arch: string;
  update_key_configured: boolean;
}

export interface UpdateInfo {
  available: boolean;
  current_version: string;
  latest_version: string;
  channel: string;
  pub_date: string;
  release_notes: string;
  download_url: string;
  expected_sha256: string;
  signature: string;
  staged_file_path: string;
  verified: boolean;
}

export const UpdaterApi = {
  getBuildConstants: () => Call.ByName(`${PKG}.UpdaterBinding.GetBuildConstants`) as Promise<BuildConstants>,
  checkForUpdates: (channel: string) =>
    Call.ByName(`${PKG}.UpdaterBinding.CheckForUpdates`, channel) as Promise<UpdateInfo>,
  downloadAndStageUpdate: () => Call.ByName(`${PKG}.UpdaterBinding.DownloadAndStageUpdate`) as Promise<UpdateInfo>,
  launchStagedInstaller: () => Call.ByName(`${PKG}.UpdaterBinding.LaunchStagedInstaller`) as Promise<void>,
  getAppSetting: (key: string, defaultVal: string) =>
    Call.ByName(`${PKG}.UpdaterBinding.GetAppSetting`, key, defaultVal) as Promise<string>,
  setAppSetting: (key: string, value: string) =>
    Call.ByName(`${PKG}.UpdaterBinding.SetAppSetting`, key, value) as Promise<void>,
};
