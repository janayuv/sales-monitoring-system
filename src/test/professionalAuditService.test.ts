import { describe, it, expect } from "vitest";
import { ProfessionalAuditService } from "../services/professionalAuditService";
import { InvoiceSummary } from "../types/bindings/InvoiceSummary";

describe("ProfessionalAuditService", () => {
  it("validates GSTIN structure and formats correctly", () => {
    // Missing/Empty
    expect(ProfessionalAuditService.validateGstin("").isValid).toBe(false);
    expect(ProfessionalAuditService.validateGstin(null).isValid).toBe(false);

    // Invalid length
    expect(ProfessionalAuditService.validateGstin("33AAACA1234").isValid).toBe(false);

    // Invalid state code
    expect(ProfessionalAuditService.validateGstin("90AAACA1234F1Z1").isValid).toBe(false);

    // Structural failure
    expect(ProfessionalAuditService.validateGstin("33123451234F1Z1").isValid).toBe(false);
  });

  it("calculates Benford's Law distribution and MAD score", () => {
    // Large array of random exponential values conforming to Benford's Law
    const values: number[] = [];
    for (let i = 1; i <= 100; i++) {
      values.push(Math.pow(1.5, i));
    }

    const benford = ProfessionalAuditService.calculateBenfordLaw(values);
    expect(benford.stats.length).toBe(9);
    expect(benford.stats[0].digit).toBe(1);
    expect(benford.stats[0].expected_percent).toBeCloseTo(30.1, 0.5);
    expect(benford.mad).toBeGreaterThan(0);
  });

  it("detects consecutive invoice numbering gaps", () => {
    const invoices: InvoiceSummary[] = [
      {
        invoice_number: "INV-101",
        invoice_date: "2025-05-01",
        customer_code: "C1",
        customer_name: "Customer 1",
        total_taxable: 10000,
        total_tax: 1800,
        total_value: 11800,
        status: "Active",
      },
      // GAP: INV-102 and INV-103 are missing!
      {
        invoice_number: "INV-104",
        invoice_date: "2025-05-04",
        customer_code: "C2",
        customer_name: "Customer 2",
        total_taxable: 20000,
        total_tax: 3600,
        total_value: 23600,
        status: "Active",
      },
    ];

    const { findings, metrics } = ProfessionalAuditService.runAudit(invoices, "33AAAAA0000A1Z5");
    const gapFinding = findings.find((f) => f.rule_code === "CGST-SEC31-GAP");

    expect(gapFinding).toBeDefined();
    expect(gapFinding?.title).toContain("Missing Invoice Number Sequence Gap");
    expect(metrics.total_exceptions_count).toBeGreaterThan(0);
  });

  it("detects duplicate invoice numbers", () => {
    const invoices: InvoiceSummary[] = [
      {
        invoice_number: "INV-201",
        invoice_date: "2025-05-01",
        customer_code: "C1",
        customer_name: "Customer 1",
        total_taxable: 10000,
        total_tax: 1800,
        total_value: 11800,
        status: "Active",
      },
      {
        invoice_number: "INV-201", // Duplicate!
        invoice_date: "2025-05-02",
        customer_code: "C2",
        customer_name: "Customer 2",
        total_taxable: 15000,
        total_tax: 2700,
        total_value: 17700,
        status: "Active",
      },
    ];

    const { findings, metrics } = ProfessionalAuditService.runAudit(invoices, "33AAAAA0000A1Z5");
    const dupFinding = findings.find((f) => f.rule_code === "CGST-SEC31-DUP");

    expect(dupFinding).toBeDefined();
    expect(dupFinding?.severity).toBe("CRITICAL");
    expect(metrics.opinion).toBe("ADVERSE");
  });

  it("detects date chronological inversions", () => {
    const invoices: InvoiceSummary[] = [
      {
        invoice_number: "INV-301",
        invoice_date: "2025-05-10",
        customer_code: "C1",
        customer_name: "Customer 1",
        total_taxable: 10000,
        total_tax: 1800,
        total_value: 11800,
        status: "Active",
      },
      {
        invoice_number: "INV-302",
        invoice_date: "2025-05-05", // Earlier than INV-301!
        customer_code: "C2",
        customer_name: "Customer 2",
        total_taxable: 10000,
        total_tax: 1800,
        total_value: 11800,
        status: "Active",
      },
    ];

    const { findings } = ProfessionalAuditService.runAudit(invoices, "33AAAAA0000A1Z5");
    const dateFinding = findings.find((f) => f.rule_code === "CGST-RULE46-DATE");

    expect(dateFinding).toBeDefined();
    expect(dateFinding?.severity).toBe("MEDIUM");
  });

  it("detects abnormal tax rates", () => {
    const invoices: InvoiceSummary[] = [
      {
        invoice_number: "INV-401",
        invoice_date: "2025-05-01",
        customer_code: "C1",
        customer_name: "Customer 1",
        total_taxable: 100000,
        total_tax: 7300, // 7.3% (non-standard rate)
        total_value: 107300,
        status: "Active",
      },
    ];

    const { findings } = ProfessionalAuditService.runAudit(invoices, "33AAAAA0000A1Z5");
    const rateFinding = findings.find((f) => f.rule_code === "GST-RATE-ABNORMAL");

    expect(rateFinding).toBeDefined();
    expect(rateFinding?.title).toContain("7.3%");
  });

  it("detects threshold bunching just below ₹50,000", () => {
    const invoices: InvoiceSummary[] = [
      {
        invoice_number: "INV-501",
        invoice_date: "2025-05-01",
        customer_code: "C1",
        customer_name: "Customer 1",
        total_taxable: 42000,
        total_tax: 7560,
        total_value: 49560, // Sits right below 50,000!
        status: "Active",
      },
    ];

    const { findings } = ProfessionalAuditService.runAudit(invoices, "33AAAAA0000A1Z5");
    const tholdFinding = findings.find((f) => f.rule_code === "AUD-THOLD-EWAY");

    expect(tholdFinding).toBeDefined();
    expect(tholdFinding?.severity).toBe("LOW");
  });
});
