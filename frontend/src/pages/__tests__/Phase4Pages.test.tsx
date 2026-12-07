import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { DashboardPage } from "@/pages/DashboardPage";
import { ReportsExportsPage } from "@/pages/ReportsExportsPage";
import { ComplianceAuditsPage } from "@/pages/ComplianceAuditsPage";
import { AuditApi, DashboardApi, ExportApi, ReportApi } from "@/lib/ipc";

vi.mock("recharts", () => ({
  ResponsiveContainer: ({ children }: { children: React.ReactNode }) => <div>{children}</div>,
  BarChart: ({ children }: { children: React.ReactNode }) => <div>{children}</div>,
  Bar: () => <div />,
  XAxis: () => <div />,
  YAxis: () => <div />,
  CartesianGrid: () => <div />,
  Tooltip: () => <div />,
  Legend: () => <div />,
}));

vi.mock("@/lib/ipc", () => ({
  DashboardApi: {
    getFinancialYears: vi.fn(),
    getMetrics: vi.fn(),
  },
  ReportApi: {
    getCategoryReport: vi.fn(),
    getCategoryCustomerBreakdown: vi.fn(),
    getHSNReport: vi.fn(),
    getHSNItemBreakdown: vi.fn(),
    getHSNInvoiceBreakdown: vi.fn(),
    exportCategoryReport: vi.fn(),
    exportHSNReport: vi.fn(),
  },
  ExportApi: {
    queryTallyRows: vi.fn(),
    exportTallyExcel: vi.fn(),
    exportStandardExcel: vi.fn(),
    exportCSV: vi.fn(),
    exportPDF: vi.fn(),
  },
  AuditApi: {
    runGstr1Audit: vi.fn(),
    runEInvoiceAudit: vi.fn(),
    runProfessionalAudit: vi.fn(),
    exportReconCSV: vi.fn(),
    exportFindingsCSV: vi.fn(),
  },
}));

describe("Phase 4 Dashboard, Reports, Exports & Audits UI", () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it("renders Dashboard KPIs and toggles card customization", async () => {
    const user = userEvent.setup();
    vi.mocked(DashboardApi.getFinancialYears).mockResolvedValue([
      { id: 1, fy_label: "FY 2026-27", start_date: "2026-04-01", end_date: "2027-03-31", is_active: true },
    ]);
    vi.mocked(DashboardApi.getMetrics).mockResolvedValue({
      period_from: "2026-04-01",
      period_to: "2027-03-31",
      today_sales: 1000,
      mtd_sales: 5000,
      ytd_sales: 52909.82,
      comparative_growth_percent: 12.5,
      pending_credit_notes_count: 1,
      pending_debit_notes_count: 2,
      cancelled_invoices_count: 0,
      active_invoices_count: 2,
      import_errors_count: 0,
      gst_payable_summary: {
        total_taxable: 44949,
        total_cgst: 3980.41,
        total_sgst: 3980.41,
        total_igst: 0,
        total_gross: 52909.82,
      },
      monthly_series: [{ month_label: "2026-05", total_taxable: 44949, total_cgst: 3980.41, total_sgst: 3980.41, total_igst: 0, total_value: 52909.82, invoice_count: 2 }],
      gst_rate_summary: [{ gst_rate: 18, taxable_amount: 43949, cgst_amount: 3955.41, sgst_amount: 3955.41, igst_amount: 0, total_tax: 7910.82, invoice_count: 2 }],
      top_customers: [{ rank: 1, code: "C402", name: "Bangalore Spares Co", total_value: 49499.82, total_qty: 100, invoice_count: 1 }],
      top_suppliers: [],
      top_parts: [],
      recent_activity: ["2026-05-10 — COMMIT_IMPORT (admin: INV-401)"],
    });

    render(<DashboardPage />);
    await waitFor(() => expect(screen.getByText("₹52,909.82")).toBeInTheDocument());

    await user.click(screen.getByText("Customize"));
    await user.click(screen.getByLabelText("Audit Activity Feed"));
    expect(screen.queryByText("Recent Audit Activity")).not.toBeInTheDocument();
  });

  it("supports Tally split_multi_rate mode selection and HSN 3-level drilldown", async () => {
    const user = userEvent.setup();
    vi.mocked(ExportApi.exportTallyExcel).mockResolvedValue({
      format: "Tally Excel",
      output_path: "D:/out/tally.xlsx",
      row_count: 3,
      message: "Exported 3 Tally voucher rows (mode: suffix)",
    });
    vi.mocked(ReportApi.getHSNReport).mockResolvedValue({
      rows: [
        {
          hsn_code: "87083000",
          description: "Brake Parts",
          uom_code: "NOS",
          uqc: "NOS-NUMBERS",
          gst_rate: 18,
          total_quantity: 10,
          item_count: 1,
          customer_count: 1,
          invoice_count: 1,
          total_taxable: 2000,
          total_cgst: 180,
          total_sgst: 180,
          total_igst: 0,
          total_tax: 360,
          total_value: 2360,
        },
      ],
      totals: {
        total_hsn_codes: 1,
        total_items: 1,
        total_customers: 1,
        total_invoices: 1,
        total_quantity: 10,
        total_taxable: 2000,
        total_cgst: 180,
        total_sgst: 180,
        total_igst: 0,
        total_tax: 360,
        grand_total_value: 2360,
        top_hsn_code: "87083000",
        top_hsn_description: "Brake Parts",
        top_hsn_share: 100,
      },
      filter: { date_from: "2026-04-01", date_to: "2027-03-31", include_cancelled: false, hsn_codes: [], show_empty_hsn: false },
      generated_at: "2026-05-15",
    });
    vi.mocked(ReportApi.getHSNItemBreakdown).mockResolvedValue([
      {
        hsn_code: "87083000",
        part_code: "P-BRAKE",
        part_name: "Brake Drum",
        uom_code: "NOS",
        default_gst_rate: 18,
        total_quantity: 10,
        avg_rate: 200,
        customer_count: 1,
        invoice_count: 1,
        total_taxable: 2000,
        total_cgst: 180,
        total_sgst: 180,
        total_igst: 0,
        total_tax: 360,
        total_value: 2360,
      },
    ]);

    render(<ReportsExportsPage />);
    await user.selectOptions(screen.getByLabelText("Tally Multi-Rate Mode"), "suffix");
    await user.click(screen.getByText("Export Tally Excel"));
    await waitFor(() =>
      expect(ExportApi.exportTallyExcel).toHaveBeenCalledWith(expect.objectContaining({ split_mode: "suffix" }))
    );

    await user.click(screen.getByText("HSN (Table 12)"));
    await waitFor(() => expect(screen.getAllByText("87083000").length).toBeGreaterThan(1));
    await user.click(screen.getAllByText("87083000")[1]!);
    await waitFor(() => expect(screen.getByText("P-BRAKE")).toBeInTheDocument());
  });

  it("runs Statutory CA Audit and displays Benford conformity and findings", async () => {
    const user = userEvent.setup();
    vi.mocked(AuditApi.runProfessionalAudit).mockResolvedValue({
      date_from: "2026-04-01",
      date_to: "2027-03-31",
      sampling_method: "100_PERCENT",
      metrics: {
        total_vouchers: 2,
        audited_turnover: 44949,
        audited_tax: 7960.82,
        critical_count: 0,
        high_count: 2,
        medium_count: 0,
        low_count: 1,
        risk_score: 15,
        benford_mad: 0.008,
        benford_conformity: "ACCEPTABLE",
        numbering_exceptions: 1,
        gstin_exceptions: 0,
        pos_exceptions: 1,
        rate_exceptions: 0,
        outlier_exceptions: 1,
        void_exceptions: 0,
      },
      benford_stats: [{ digit: 1, observed_count: 1, observed_percent: 50, expected_percent: 30.1, deviation: 19.9 }],
      findings: [
        {
          id: "POS-INTER-INV-403",
          rule_code: "CGST-SEC77-INTER",
          category: "POS_TAX_HEAD",
          category_label: "POS vs Tax Head",
          severity: "HIGH",
          title: "CGST/SGST Charged on Interstate Supply",
          description: "POS 29 != 33",
          reference_no: "INV-403",
          voucher_date: "2026-05-12",
          customer_name: "Bangalore Spares Co",
          customer_gstin: "29AAACH2364M1ZB",
          amount: 41949,
          tax_amount: 7550.82,
          statutory_reference: "IGST Act Sec 19",
          recommendation: "Pay IGST and claim refund under Sec 77.",
        },
      ],
      generated_at: "2026-05-15",
    });

    render(<ComplianceAuditsPage />);
    await user.click(screen.getByText("Professional CA Audit"));
    await user.click(screen.getByText("Run Statutory Audit"));
    await waitFor(() => expect(screen.getByText("ACCEPTABLE")).toBeInTheDocument());
    expect(screen.getByText("CGST-SEC77-INTER")).toBeInTheDocument();
  });
});
