export type EInvoiceAuditStatus =
  | "MATCHED"
  | "IRN_MISSING_IN_BOOKS"
  | "PENDING_IRN_GENERATION"
  | "IRP_ONLY"
  | "CANCELLED_MISMATCH"
  | "VALUE_MISMATCH"
  | "GST_MISMATCH"
  | "DUPLICATE_IRN";

export interface EInvoicePortalRecord {
  id?: string;
  irn: string;
  ack_no?: string;
  ack_date?: string;
  invoice_number: string;
  invoice_date: string;
  document_type: "INV" | "CRN" | "DBN" | string;
  customer_gstin?: string;
  customer_name?: string;
  place_of_supply?: string;
  taxable_value: number;
  cgst_value: number;
  sgst_value: number;
  igst_value: number;
  cess_value: number;
  total_tax: number;
  total_value: number;
  status: "ACT" | "CNL" | "Active" | "Cancelled" | string;
  cancel_date?: string;
  is_cancelled?: boolean;
}

export interface EInvoiceBooksRecord {
  id?: string;
  invoice_number: string;
  invoice_date: string;
  customer_code?: string;
  customer_name?: string;
  customer_gstin?: string;
  place_of_supply?: string;
  taxable_value: number;
  cgst_value: number;
  sgst_value: number;
  igst_value: number;
  cess_value: number;
  total_tax: number;
  total_value: number;
  status: "Active" | "Cancelled" | "Deleted" | "Draft" | string;
  irn?: string;
  irn_date?: string;
  invoice_type?: string;
}

export interface EInvoiceReconItem {
  key: string;
  normalized_invoice_number: string;
  status: EInvoiceAuditStatus;
  status_label: string;
  status_severity: "success" | "warning" | "error" | "info" | "purple";

  // Books Data
  books?: EInvoiceBooksRecord;

  // IRP Portal Data
  einvoice?: EInvoicePortalRecord;

  // Variances (Books - IRP)
  diff_taxable: number;
  diff_cgst: number;
  diff_sgst: number;
  diff_igst: number;
  diff_cess: number;
  diff_tax: number;
  diff_total: number;

  // Flags & Findings
  is_irn_valid: boolean;
  is_cancelled_in_books: boolean;
  is_cancelled_in_irp: boolean;
  has_rate_mismatch: boolean;
  is_within_tolerance: boolean;
  irn_sync_needed: boolean;
  audit_diagnosis: string;
  recommended_action: string;
  user_notes?: string;
}

export interface EInvoiceSummaryMetrics {
  total_records: number;
  matched_count: number;
  matched_percent: number;
  irn_missing_in_books_count: number;
  pending_irn_generation_count: number;
  irp_only_count: number;
  cancelled_mismatch_count: number;
  value_mismatch_count: number;
  gst_mismatch_count: number;
  duplicate_count: number;

  // Books Totals
  books_total_taxable: number;
  books_total_tax: number;
  books_total_value: number;

  // IRP Portal Totals
  irp_total_taxable: number;
  irp_total_tax: number;
  irp_total_value: number;

  // Variances (Books - IRP)
  net_diff_taxable: number;
  net_diff_tax: number;
  net_diff_total: number;

  // Risk & Compliance Exposure
  unregistered_irn_turnover: number;
  unregistered_irn_tax: number;
  cancelled_irn_risk_tax: number;
}

export interface EInvoiceFilterConfig {
  selected_status: EInvoiceAuditStatus | "ALL";
  search_query: string;
  tolerance_amount: number; // e.g. 0, 1, 2, 5
  date_from?: string;
  date_to?: string;
  doc_type_filter?: string;
  hide_tolerated_matches?: boolean;
}
