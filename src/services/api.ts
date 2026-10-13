import { invoke } from "@tauri-apps/api/core";
import { ImportMode } from "../types/bindings/ImportMode";
import { ImportPreview } from "../types/bindings/ImportPreview";
import { ImportTemplateRow } from "../types/bindings/ImportTemplateRow";
import { InvoiceSummary } from "../types/bindings/InvoiceSummary";
import { InvoiceRow } from "../types/bindings/InvoiceRow";
import { InvoiceItemRow } from "../types/bindings/InvoiceItemRow";
import { InvoiceUpdatePayload } from "../types/bindings/InvoiceUpdatePayload";
import { InvoiceItemUpdatePayload } from "../types/bindings/InvoiceItemUpdatePayload";
import { AuditLogRow } from "../types/bindings/AuditLogRow";
import { SupplierPriceRevisionRow } from "../types/bindings/SupplierPriceRevisionRow";
import { DebitNoteRow } from "../types/bindings/DebitNoteRow";
import { DebitNoteItemRow } from "../types/bindings/DebitNoteItemRow";
import { CreditNoteHeader } from "../types/bindings/CreditNoteHeader";
import { CreditNoteDetails } from "../types/bindings/CreditNoteDetails";
import { CreditNoteUpdatePayload } from "../types/bindings/CreditNoteUpdatePayload";
import { SupplierRow } from "../types/bindings/SupplierRow";
import { CustomerRow } from "../types/bindings/CustomerRow";
// Phase 5: Export & Report types
import { TallyExportRow } from "../types/bindings/TallyExportRow";
import { ExportResult } from "../types/bindings/ExportResult";
import { MonthlySalesRow } from "../types/bindings/MonthlySalesRow";
import { GstRateSummaryRow } from "../types/bindings/GstRateSummaryRow";
import { RankingRow } from "../types/bindings/RankingRow";
import { DashboardMetrics } from "../types/bindings/DashboardMetrics";
import { FinancialYearRow } from "../types/bindings/FinancialYearRow";
// Phase 6: Maintenance & Backup types
import { MaintenanceResult } from "../types/bindings/MaintenanceResult";
import { BackupMetadata } from "../types/bindings/BackupMetadata";
import { BackupStatus } from "../types/bindings/BackupStatus";
import { CustomerCategoryRow } from "../types/bindings/CustomerCategoryRow";
import { CustomerMasterRow } from "../types/bindings/CustomerMasterRow";
import { CustomerImportPreview } from "../types/bindings/CustomerImportPreview";
import { CustomerImportResult } from "../types/bindings/CustomerImportResult";
import { CompanyProfileRow } from "../types/bindings/CompanyProfileRow";
import { CategoryReportFilter } from "../types/bindings/CategoryReportFilter";
import { CategorySalesRow } from "../types/bindings/CategorySalesRow";
import { CategoryCustomerBreakdownRow } from "../types/bindings/CategoryCustomerBreakdownRow";
import { CategoryGrandTotals } from "../types/bindings/CategoryGrandTotals";
import { HsnReportFilter } from "../types/bindings/HsnReportFilter";
import { HsnSalesRow } from "../types/bindings/HsnSalesRow";
import { HsnItemBreakdownRow } from "../types/bindings/HsnItemBreakdownRow";
import { HsnInvoiceBreakdownRow } from "../types/bindings/HsnInvoiceBreakdownRow";
import { HsnGrandTotals } from "../types/bindings/HsnGrandTotals";
import { ReportResult } from "../types/bindings/ReportResult";
import { CustomerPartRow } from "../types/bindings/CustomerPartRow";
import { PartSearchResult } from "../types/bindings/PartSearchResult";
import { PartInvoiceHistoryRow } from "../types/bindings/PartInvoiceHistoryRow";

export type {
  HsnReportFilter,
  HsnSalesRow,
  HsnItemBreakdownRow,
  HsnInvoiceBreakdownRow,
  HsnGrandTotals,
};
export type { CustomerPartRow };


export type { CompanyProfileRow };
export type { CustomerCategoryRow };
export type { CustomerMasterRow };
export type { CustomerImportPreview, CustomerImportResult };
export type { InvoiceUpdatePayload, InvoiceItemUpdatePayload };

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

export interface CompanyProfilePayload {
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

export class ApiService {
  /**
   * Switch the active database connection to another company db file.
   */
  static async switchCompanyProfile(companyCode: string, encryptionKey: string): Promise<void> {
    await invoke("switch_company_profile", { companyCode, encryptionKey });
  }

  /**
   * Close the active database connection pool.
   */
  static async closeActiveProfile(): Promise<void> {
    await invoke("close_active_profile");
  }

  /**
   * Fetch all configured templates in the database.
   */
  static async getImportTemplates(): Promise<ImportTemplateRow[]> {
    return await invoke<ImportTemplateRow[]>("get_import_templates");
  }

  /**
   * Preview a selected Excel file against a template before committing.
   */
  static async previewImportFile(
    filePath: string,
    templateId: number,
    userName: string
  ): Promise<ImportPreview> {
    return await invoke<ImportPreview>("preview_import_file", {
      filePath,
      templateId,
      userName,
    });
  }

  /**
   * Commit a previewed import file into database transactions.
   */
  static async commitImportBatch(
    filePath: string,
    templateId: number,
    userName: string,
    userRemarks?: string,
    mode?: ImportMode
  ): Promise<number> {
    return await invoke<number>("commit_import_batch", {
      filePath,
      templateId,
      userName,
      userRemarks: userRemarks || null,
      mode: mode || "Append",
    });
  }

  /**
   * Fetch invoices paginated using index-friendly cursor pagination.
   */
  static async listInvoices(
    cursorDate?: string | null,
    cursorNo?: string | null,
    limit: number = 10000
  ): Promise<InvoiceSummary[]> {
    return await invoke<InvoiceSummary[]>("list_invoices_paginated", {
      cursorDate: cursorDate || null,
      cursorNo: cursorNo || null,
      limit,
    });
  }

  /**
   * Fetch details (header + line items) of a single invoice.
   */
  static async getInvoiceDetails(invoiceNumber: string): Promise<[InvoiceRow, InvoiceItemRow[]]> {
    return await invoke<[InvoiceRow, InvoiceItemRow[]]>("get_invoice_details", { invoiceNumber });
  }

  /**
   * Validate if an invoice is eligible to be edited (pre-flight check).
   */
  static async validateInvoiceEditEligibility(invoiceNumber: string): Promise<void> {
    await invoke("validate_invoice_edit_eligibility", { invoiceNumber });
  }

  /**
   * Fully update an invoice record (header + line items) with version control and audit logging.
   */
  static async updateInvoiceRecord(
    payload: InvoiceUpdatePayload,
    userName: string = "System User"
  ): Promise<[InvoiceRow, InvoiceItemRow[]]> {
    return await invoke<[InvoiceRow, InvoiceItemRow[]]>("update_invoice_record", { payload, userName });
  }

  /**
   * Update the status of an invoice (e.g. Cancelled, Verified).
   */
  static async updateInvoiceStatus(invoiceNumber: string, status: string, userName: string): Promise<void> {
    await invoke("update_invoice_status", { invoiceNumber, status, userName });
  }

  /**
   * Bulk verify invoices using IPC selection mode (Direct or ServerResolved).
   */
  static async bulkVerifyInvoices(
    selection: any,
    userName: string = "System User"
  ): Promise<any> {
    return await invoke("bulk_verify_invoices", { selection, userName });
  }


  /**
   * Permanently delete an invoice record and its lines, logging audit info.
   */
  static async deleteInvoiceRecord(invoiceNumber: string, userName: string): Promise<void> {
    await invoke("delete_invoice_record", { invoiceNumber, userName });
  }

  /**
   * Fetch audit logs history for a specific database record.
   */
  static async getRecordAuditLogs(tableName: string, recordId: string): Promise<AuditLogRow[]> {
    return await invoke<AuditLogRow[]>("get_record_audit_logs", { tableName, recordId });
  }

  /**
   * Retrieve the list of suppliers from the database.
   */
  static async getSuppliers(): Promise<SupplierRow[]> {
    return await invoke<SupplierRow[]>("get_suppliers_list");
  }

  /**
   * Retrieve the list of customers from the database.
   */
  static async getCustomers(): Promise<CustomerRow[]> {
    return await invoke<CustomerRow[]>("get_customers_list");
  }

  /**
   * Fetch all customers as full master records.
   */
  static async getCustomerMaster(): Promise<CustomerMasterRow[]> {
    return await invoke<CustomerMasterRow[]>("get_customer_master");
  }

  /**
   * Fetch all customer categories.
   */
  static async getCustomerCategories(): Promise<CustomerCategoryRow[]> {
    return await invoke<CustomerCategoryRow[]>("get_customer_categories");
  }

  /**
   * Create a new customer category.
   */
  static async createCustomerCategory(name: string, description?: string): Promise<CustomerCategoryRow> {
    return await invoke<CustomerCategoryRow>("create_customer_category", {
      name,
      description: description || null,
    });
  }

  /**
   * Delete a customer category by ID.
   */
  static async deleteCustomerCategory(categoryId: number): Promise<void> {
    await invoke("delete_customer_category", { categoryId });
  }

  /**
   * Create a new customer master record. Returns the new row id.
   */
  static async createCustomerMaster(payload: CustomerMasterPayload): Promise<number> {
    return await invoke<number>("create_customer_master", { payload });
  }

  /**
   * Update an existing customer master record (identified by id).
   */
  static async updateCustomerMaster(payload: CustomerMasterPayload): Promise<void> {
    await invoke("update_customer_master", { payload });
  }

  /**
   * Preview a customer master Excel/xlsx file against the DB without writing anything.
   */
  static async previewCustomerMasterImport(filePath: string): Promise<CustomerImportPreview> {
    return await invoke<CustomerImportPreview>("preview_customer_master_import", { filePath });
  }

  /**
   * Commit a customer master import: upserts valid rows inside one auditable transaction.
   */
  static async commitCustomerMasterImport(filePath: string, user: string): Promise<CustomerImportResult> {
    return await invoke<CustomerImportResult>("commit_customer_master_import", { filePath, user });
  }

  /**
   * Write a blank customer master import template (.xlsx) with the expected header row.
   */
  static async exportCustomerMasterTemplate(outputPath: string): Promise<void> {
    await invoke("export_customer_master_template", { outputPath });
  }

  // --- Phase 4: Price Revisions & Recovery Notes ---

  /**
   * Create a new price revision record for a supplier's item.
   */
  static async createPriceRevision(
    supplierId: number,
    partCode: string,
    oldPrice: number,
    newPrice: number,
    effectiveDate: string,
    remarks?: string
  ): Promise<number> {
    return await invoke<number>("create_price_revision", {
      supplierId,
      partCode,
      oldPrice,
      newPrice,
      effectiveDate,
      remarks: remarks || null,
    });
  }

  /**
   * Retrieve all price revisions entered.
   */
  static async getPriceRevisions(): Promise<SupplierPriceRevisionRow[]> {
    return await invoke<SupplierPriceRevisionRow[]>("get_price_revisions");
  }

  /**
   * Preview the debit note recovery items before generating the debit note.
   */
  static async previewRevisionRecovery(revisionId: number): Promise<DebitNoteItemRow[]> {
    return await invoke<DebitNoteItemRow[]>("preview_revision_recovery", { revisionId });
  }

  /**
   * Generate a debit note and its details for a revision ID.
   */
  static async generateDebitNote(
    revisionId: number,
    debitNoteNumber: string,
    remarks?: string
  ): Promise<void> {
    await invoke("generate_debit_note", {
      revisionId,
      debitNoteNumber,
      remarks: remarks || null,
    });
  }

  /**
   * Fetch all debit notes from the database.
   */
  static async listDebitNotes(): Promise<DebitNoteRow[]> {
    return await invoke<DebitNoteRow[]>("list_debit_notes");
  }

  /**
   * Approve a debit note, changing its state to Approved.
   */
  static async approveDebitNote(debitNoteNumber: string, userName: string): Promise<void> {
    await invoke("approve_debit_note", { debitNoteNumber, userName });
  }

  /**
   * Auto-generate a Credit Note for a cancelled invoice.
   */
  static async autoGenerateCreditNote(invoiceNumber: string, remarks?: string): Promise<string> {
    return await invoke<string>("auto_generate_credit_note", {
      invoiceNumber,
      remarks: remarks || null,
    });
  }

  /**
   * Fetch all credit notes from the database.
   */
  static async listCreditNotes(includeDeleted: boolean = false): Promise<CreditNoteHeader[]> {
    return await invoke<CreditNoteHeader[]>("list_credit_notes", { includeDeleted });
  }

  /**
   * Fetch details, capabilities, and audit logs of a single credit note.
   */
  static async getCreditNoteDetails(creditNoteNumber: string): Promise<CreditNoteDetails | null> {
    return await invoke<CreditNoteDetails | null>("get_credit_note_details", { creditNoteNumber });
  }

  /**
   * Manually generate a credit note for a cancelled invoice.
   */
  static async generateCreditNoteRecord(
    invoiceNumber: string,
    date: string,
    remarks: string | null,
    reason: string | null,
    userName: string
  ): Promise<string> {
    return await invoke<string>("generate_credit_note_record", {
      invoiceNumber,
      date,
      remarks,
      reason,
      userName,
    });
  }

  /**
   * Update details/remarks of a Draft credit note.
   */
  static async updateCreditNoteRecord(payload: CreditNoteUpdatePayload, userName: string): Promise<void> {
    await invoke("update_credit_note_record", { payload, userName });
  }

  /**
   * Submit a Draft credit note for review.
   */
  static async submitCreditNoteForReview(creditNoteNumber: string, userName: string): Promise<void> {
    await invoke("submit_credit_note_for_review", { creditNoteNumber, userName });
  }

  /**
   * Reject a credit note in Review status back to Draft.
   */
  static async rejectCreditNoteToDraft(creditNoteNumber: string, userName: string): Promise<void> {
    await invoke("reject_credit_note_to_draft", { creditNoteNumber, userName });
  }

  /**
   * Approve a credit note.
   */
  static async approveCreditNoteRecord(creditNoteNumber: string, userName: string): Promise<void> {
    await invoke("approve_credit_note_record", { creditNoteNumber, userName });
  }

  /**
   * Export an Approved credit note.
   */
  static async exportCreditNoteRecord(creditNoteNumber: string, userName: string): Promise<void> {
    await invoke("export_credit_note_record", { creditNoteNumber, userName });
  }

  /**
   * Soft-delete a credit note.
   */
  static async deleteCreditNoteRecord(
    creditNoteNumber: string,
    userName: string,
    confirmationNumber: string
  ): Promise<void> {
    await invoke("delete_credit_note_record", {
      creditNoteNumber,
      userName,
      confirmationNumber,
    });
  }

  /**
   * Restore a soft-deleted credit note.
   */
  static async restoreCreditNoteRecord(creditNoteNumber: string, userName: string): Promise<void> {
    await invoke("restore_credit_note_record", { creditNoteNumber, userName });
  }

  /**
   * Log distinct print events.
   */
  static async logCreditNotePrint(
    creditNoteNumber: string,
    userName: string,
    actionType: "PreviewOpened" | "PrintDialogInvoked" | "PdfExported"
  ): Promise<void> {
    await invoke("log_credit_note_print", { creditNoteNumber, userName, actionType });
  }

  // --- Phase 5: Exporters & Report Center ---

  /**
   * Query raw Tally export rows for a date range (before export).
   */
  static async queryTallyExportRows(
    dateFrom: string,
    dateTo: string,
    statusFilter?: string
  ): Promise<TallyExportRow[]> {
    return await invoke<TallyExportRow[]>("query_tally_export_rows", {
      dateFrom,
      dateTo,
      statusFilter: statusFilter || null,
    });
  }

  /**
   * Export invoices to Tally-format Excel with multi-rate splitting.
   */
  static async exportTallyExcel(
    dateFrom: string,
    dateTo: string,
    outputPath: string
  ): Promise<ExportResult> {
    return await invoke<ExportResult>("export_tally_excel", {
      dateFrom,
      dateTo,
      outputPath,
    });
  }

  /**
   * Export invoices to standard flat Excel.
   */
  static async exportStandardExcel(
    dateFrom: string,
    dateTo: string,
    outputPath: string
  ): Promise<ExportResult> {
    return await invoke<ExportResult>("export_standard_excel", {
      dateFrom,
      dateTo,
      outputPath,
    });
  }

  /**
   * Export invoices to CSV.
   */
  static async exportCsv(
    dateFrom: string,
    dateTo: string,
    outputPath: string
  ): Promise<ExportResult> {
    return await invoke<ExportResult>("export_csv", {
      dateFrom,
      dateTo,
      outputPath,
    });
  }

  /**
   * Export invoices to a print-layout PDF report.
   */
  static async exportPdf(
    dateFrom: string,
    dateTo: string,
    outputPath: string
  ): Promise<ExportResult> {
    return await invoke<ExportResult>("export_pdf", {
      dateFrom,
      dateTo,
      outputPath,
    });
  }

  /**
   * Export credit notes to E-Invoice JSON format.
   */
  static async exportCreditNotesEInvoiceJson(
    dateFrom: string,
    dateTo: string,
    outputPath: string
  ): Promise<ExportResult> {
    return await invoke<ExportResult>("export_credit_notes_einvoice_json", {
      dateFrom,
      dateTo,
      outputPath,
    });
  }


  /**
   * Get monthly sales summary for charts.
   */
  static async getMonthlySalesSummary(
    financialYearId?: number | null
  ): Promise<MonthlySalesRow[]> {
    return await invoke<MonthlySalesRow[]>("get_monthly_sales_summary", {
      financialYearId: financialYearId || null,
    });
  }

  /**
   * Get GST breakdown by rate tier for a date range.
   */
  static async getGstRateSummary(
    dateFrom: string,
    dateTo: string
  ): Promise<GstRateSummaryRow[]> {
    return await invoke<GstRateSummaryRow[]>("get_gst_rate_summary", {
      dateFrom,
      dateTo,
    });
  }

  /**
   * Get top-N customers by total invoice value.
   */
  static async getTopCustomers(
    dateFrom: string,
    dateTo: string,
    limit: number = 10
  ): Promise<RankingRow[]> {
    return await invoke<RankingRow[]>("get_top_customers", {
      dateFrom,
      dateTo,
      limit,
    });
  }

  /**
   * Get top-N items by total sales value.
   */
  static async getTopItems(
    dateFrom: string,
    dateTo: string,
    limit: number = 20
  ): Promise<RankingRow[]> {
    return await invoke<RankingRow[]>("get_top_items", {
      dateFrom,
      dateTo,
      limit,
    });
  }

  /**
   * Get Category Sales Summary Report.
   */
  static async getCategoryReport(
    filter: CategoryReportFilter
  ): Promise<ReportResult<CategorySalesRow, CategoryGrandTotals, CategoryReportFilter>> {
    return await invoke<ReportResult<CategorySalesRow, CategoryGrandTotals, CategoryReportFilter>>(
      "get_category_report",
      { filter }
    );
  }

  /**
   * Get Category Customer Sales Breakdown (Level 2 Drilldown).
   */
  static async getCategoryCustomerBreakdown(
    filter: CategoryReportFilter,
    categoryId?: number | null,
    categoryName?: string
  ): Promise<CategoryCustomerBreakdownRow[]> {
    return await invoke<CategoryCustomerBreakdownRow[]>("get_category_customer_breakdown", {
      filter,
      categoryId: categoryId || null,
      categoryName: categoryName || "Uncategorized",
    });
  }

  /**
   * Get HSN Wise Sales & GST Summary Report (Level 1 Matrix).
   */
  static async getHsnReport(
    filter: HsnReportFilter
  ): Promise<ReportResult<HsnSalesRow, HsnGrandTotals, HsnReportFilter>> {
    return await invoke<ReportResult<HsnSalesRow, HsnGrandTotals, HsnReportFilter>>(
      "get_hsn_report",
      { filter }
    );
  }

  /**
   * Get HSN Item Breakdown (Level 2 Drilldown).
   */
  static async getHsnItemBreakdown(
    filter: HsnReportFilter,
    hsnCode: string
  ): Promise<HsnItemBreakdownRow[]> {
    return await invoke<HsnItemBreakdownRow[]>("get_hsn_item_breakdown", {
      filter,
      hsnCode,
    });
  }

  /**
   * Get HSN Invoice Line Items Breakdown (Level 3 Drilldown).
   */
  static async getHsnInvoiceBreakdown(
    filter: HsnReportFilter,
    hsnCode: string,
    partCode?: string | null
  ): Promise<HsnInvoiceBreakdownRow[]> {
    return await invoke<HsnInvoiceBreakdownRow[]>("get_hsn_invoice_breakdown", {
      filter,
      hsnCode,
      partCode: partCode || null,
    });
  }


  /**
   * Load aggregated dashboard metrics.
   */
  static async getDashboardMetrics(): Promise<DashboardMetrics> {
    return await invoke<DashboardMetrics>("get_dashboard_metrics");
  }

  /**
   * Get financial years list for dropdowns.
   */
  static async getFinancialYears(): Promise<FinancialYearRow[]> {
    return await invoke<FinancialYearRow[]>("get_financial_years_list");
  }

  // --- Phase 6: Maintenance & Backup ---

  /**
   * Run SQLite PRAGMA integrity_check.
   */
  static async checkDbIntegrity(): Promise<MaintenanceResult> {
    return await invoke<MaintenanceResult>("check_db_integrity");
  }

  /**
   * Run VACUUM & ANALYZE to defragment database storage.
   */
  static async vacuumDatabase(): Promise<MaintenanceResult> {
    return await invoke<MaintenanceResult>("vacuum_database");
  }

  /**
   * Create database backup file with metadata header.
   */
  static async createDbBackup(
    companyCode: string,
    financialYear: string,
    outputPath: string
  ): Promise<BackupMetadata> {
    return await invoke<BackupMetadata>("create_db_backup", {
      companyCode,
      financialYear,
      outputPath,
    });
  }

  /**
   * Fetch backup status & check if backup is due.
   */
  static async getBackupStatus(companyCode: string): Promise<BackupStatus> {
    return await invoke<BackupStatus>("get_backup_status", { companyCode });
  }

  /**
   * Fetch an app setting value by key.
   */
  static async getAppSetting(settingKey: string, defaultVal?: string): Promise<string> {
    return await invoke<string>("get_app_setting", { settingKey, defaultVal: defaultVal || null });
  }

  /**
   * Set an app setting value by key.
   */
  static async setAppSetting(settingKey: string, settingValue: string): Promise<void> {
    await invoke("set_app_setting", { settingKey, settingValue });
  }

  /**
   * Fetch the single company profile row, or empty defaults if unset.
   */
  static async getCompanyProfile(): Promise<CompanyProfileRow> {
    return await invoke<CompanyProfileRow>("get_company_profile");
  }

  /**
   * Insert or update the single company profile row.
   */
  static async saveCompanyProfile(payload: CompanyProfilePayload): Promise<void> {
    await invoke("save_company_profile", { payload });
  }

  /**
   * Read a picked image file and return it as a base64 `data:` URL.
   * Enforces a 512 KB cap and an image-extension allowlist server-side.
   */
  /**
   * Read a picked image file and return it as a base64 `data:` URL.
   * Enforces a 512 KB cap and an image-extension allowlist server-side.
   */
  static async readLogoAsDataUrl(filePath: string): Promise<string> {
    return await invoke<string>("read_logo_as_data_url", { filePath });
  }

  // --- Customer Price Revision & Debit Notes API Wrappers ---

  static async getCustomerParts(customerId: number): Promise<CustomerPartRow[]> {
    return await invoke<CustomerPartRow[]>("get_customer_parts", { customerId });
  }

  static async getAllItems(): Promise<CustomerPartRow[]> {
    return await invoke<CustomerPartRow[]>("get_all_items");
  }

  static async getCustomerPriceMaster(customerId?: number): Promise<any[]> {
    return await invoke<any[]>("get_customer_price_master", { customerId: customerId || null });
  }

  static async saveCustomerPriceMaster(
    customerId: number,
    partNumber: string,
    newPrice: number,
    effectiveDate: string,
    userName: string
  ): Promise<void> {
    await invoke("save_customer_price_master", {
      customerId,
      partNumber,
      newPrice,
      effectiveDate,
      userName,
    });
  }

  static async getCustomerPriceHistory(customerId?: number, partNumber?: string): Promise<any[]> {
    return await invoke<any[]>("get_customer_price_history", {
      customerId: customerId || null,
      partNumber: partNumber || null,
    });
  }

  static async createCustomerPriceRevision(
    customerId: number,
    revisionNo: string,
    effectiveFrom: string,
    customerReference: string | null,
    customerReferenceDate: string | null,
    customerPo: string | null,
    remarks: string | null,
    items: any[],
    userName: string
  ): Promise<number> {
    return await invoke<number>("create_customer_price_revision", {
      customerId,
      revisionNo,
      effectiveFrom,
      customerReference,
      customerReferenceDate,
      customerPo,
      remarks,
      items,
      userName,
    });
  }

  static async getCustomerPriceRevisions(customerId?: number): Promise<any[]> {
    return await invoke<any[]>("get_customer_price_revisions", { customerId: customerId || null });
  }

  static async getCustomerPriceRevisionDetails(revisionId: number): Promise<[any, any[]]> {
    return await invoke<[any, any[]]>("get_customer_price_revision_details", { revisionId });
  }

  static async parseCustomerRevisionExcel(filePath: string): Promise<any> {
    return await invoke<any>("parse_customer_revision_excel", { filePath });
  }

  static async exportCustomerRevisionTemplate(outputPath: string): Promise<void> {
    await invoke("export_customer_revision_template", { outputPath });
  }

  static async simulateCustomerDebitNoteRecovery(
    customerId: number,
    periodFrom: string,
    periodTo: string,
    items: any[],
    currency: string = "INR",
    exchangeRate: number = 1.0,
    excludedInvoiceItemIds: number[] = []
  ): Promise<any> {
    return await invoke<any>("simulate_customer_debit_note_recovery", {
      customerId,
      periodFrom,
      periodTo,
      items,
      currency,
      exchangeRate,
      excludedInvoiceItemIds,
    });
  }

  static async generateCustomerDebitNote(
    customerId: number,
    revisionId: number | null,
    periodFrom: string,
    periodTo: string,
    debitNoteDate: string,
    reference: string | null,
    currency: string,
    exchangeRate: number,
    remarks: string | null,
    idempotencyKey: string | null,
    userName: string,
    items: any[]
  ): Promise<any> {
    return await invoke<any>("generate_customer_debit_note", {
      customerId,
      revisionId,
      periodFrom,
      periodTo,
      debitNoteDate,
      reference,
      currency,
      exchangeRate,
      remarks,
      idempotencyKey,
      userName,
      items,
    });
  }

  static async listCustomerDebitNotes(customerId?: number, statusFilter?: string): Promise<any[]> {
    return await invoke<any[]>("list_customer_debit_notes", {
      customerId: customerId || null,
      statusFilter: statusFilter || null,
    });
  }

  static async getCustomerDebitNoteDetails(debitNoteId: number): Promise<[any, any[], any[], any[]]> {
    return await invoke<[any, any[], any[], any[]]>("get_customer_debit_note_details", { debitNoteId });
  }

  static async updateCustomerDebitNoteStatus(
    debitNoteId: number,
    newStatus: string,
    actionName: string,
    remarks: string | null,
    userName: string
  ): Promise<void> {
    await invoke("update_customer_debit_note_status", {
      debitNoteId,
      newStatus,
      actionName,
      remarks,
      userName,
    });
  }

  static async cancelCustomerDebitNote(
    debitNoteId: number,
    cancelReason: string,
    userName: string
  ): Promise<void> {
    await invoke("cancel_customer_debit_note", {
      debitNoteId,
      cancelReason,
      userName,
    });
  }

  static async updateCustomerDebitNoteLines(
    debitNoteId: number,
    remainingMapIds: number[],
    remarks: string | null = null,
    userName: string = "Admin User"
  ): Promise<any> {
    return await invoke<any>("update_customer_debit_note_lines", {
      debitNoteId,
      remainingMapIds,
      remarks: remarks || null,
      userName: userName || "Admin User",
    });
  }

  static async recordCustomerDebitNotePayment(
    debitNoteId: number,
    paymentAmount: number,
    paymentDate: string,
    remarks: string | null,
    userName: string
  ): Promise<void> {
    await invoke("record_customer_debit_note_payment", {
      debitNoteId,
      paymentAmount,
      paymentDate,
      remarks,
      userName,
    });
  }

  static async getCustomerDebitNoteReports(
    reportType: string,
    customerId?: number,
    dateFrom?: string,
    dateTo?: string
  ): Promise<any> {
    return await invoke<any>("get_customer_debit_note_reports", {
      reportType,
      customerId: customerId || null,
      dateFrom: dateFrom || null,
      dateTo: dateTo || null,
    });
  }

  /**
   * Search parts catalog and sales summary by part number, description, or HSN code,
   * optionally filtered by supplier, start date, and end date.
   */
  static async searchParts(
    query?: string,
    supplierId?: number | null,
    startDate?: string | null,
    endDate?: string | null,
    limit?: number
  ): Promise<PartSearchResult[]> {
    return await invoke<PartSearchResult[]>("search_parts", {
      query: query || null,
      supplierId: supplierId ?? null,
      startDate: startDate || null,
      endDate: endDate || null,
      limit: limit || null,
    });
  }

  /**
   * Get complete invoice sales history for a specific part code,
   * optionally filtered by date range.
   */
  static async getPartInvoiceHistory(
    partCode: string,
    startDate?: string | null,
    endDate?: string | null,
    limit?: number
  ): Promise<PartInvoiceHistoryRow[]> {
    return await invoke<PartInvoiceHistoryRow[]>("get_part_invoice_history", {
      partCode,
      startDate: startDate || null,
      endDate: endDate || null,
      limit: limit || null,
    });
  }
}


