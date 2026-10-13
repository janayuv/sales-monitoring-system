export type AuditSeverity = "CRITICAL" | "HIGH" | "MEDIUM" | "LOW" | "PASSED";

export type AuditCheckCategory =
  | "NUMBERING_SEQUENCE"
  | "GSTIN_COMPLIANCE"
  | "POS_TAX_HEAD"
  | "HSN_CLASSIFICATION"
  | "TAX_RATE_INTEGRITY"
  | "CREDIT_NOTE_COMPLIANCE"
  | "OUTLIER_AND_BENFORD"
  | "CANCELLED_VOIDS";

export type WorkpaperStatus =
  | "UNREVIEWED"
  | "VERIFIED"
  | "QUERY_RAISED"
  | "ACCEPTED_EXPLANATION"
  | "EXCEPTION_CONFIRMED";

export type AuditOpinionType = "CLEAN" | "QUALIFIED" | "ADVERSE";

export interface AuditFinding {
  id: string;
  rule_code: string;
  category: AuditCheckCategory;
  category_label: string;
  severity: AuditSeverity;
  title: string;
  description: string;
  reference_no: string;
  voucher_date: string;
  customer_name?: string;
  customer_gstin?: string;
  amount?: number;
  tax_amount?: number;
  statutory_reference: string; // e.g. "CGST Act Sec 31 / Rule 46"
  auditor_recommendation: string;
  workpaper_status: WorkpaperStatus;
  auditor_notes?: string;
}

export interface AuditProcedureResult {
  code: string;
  category: AuditCheckCategory;
  title: string;
  description: string;
  statutory_section: string;
  status: "PASSED" | "FAILED" | "WARNING";
  exceptions_count: number;
  critical_count: number;
  total_examined: number;
}

export interface BenfordDigitStat {
  digit: number;
  observed_count: number;
  observed_percent: number;
  expected_percent: number; // log10(1 + 1/d)
  deviation: number;
}

export interface ProfessionalAuditMetrics {
  total_vouchers_examined: number;
  total_audited_turnover: number;
  total_audited_tax: number;
  compliance_score: number; // 0 - 100%
  opinion: AuditOpinionType;
  opinion_label: string;
  total_exceptions_count: number;
  critical_exceptions_count: number;
  high_exceptions_count: number;
  medium_exceptions_count: number;
  low_exceptions_count: number;
  benford_conformity_score: number; // Mean Absolute Deviation (MAD)
  procedures_summary: AuditProcedureResult[];
}

export interface SamplingConfig {
  sampling_method: "100_PERCENT" | "MATERIALITY_THRESHOLD" | "HIGH_RISK_ONLY" | "RANDOM_SAMPLE";
  materiality_threshold: number; // e.g. ₹50,000 or ₹1,00,000
  sample_size_percent?: number; // e.g. 20%
}

export interface ProfessionalAuditFilterConfig {
  selected_category: AuditCheckCategory | "ALL";
  selected_severity: AuditSeverity | "ALL";
  selected_workpaper_status: WorkpaperStatus | "ALL";
  search_query: string;
}
