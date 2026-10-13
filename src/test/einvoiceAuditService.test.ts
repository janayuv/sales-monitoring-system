import { describe, it, expect } from "vitest";
import { EInvoiceAuditService } from "../services/einvoiceAuditService";
import { EInvoiceBooksRecord, EInvoicePortalRecord } from "../types/einvoiceAuditTypes";

describe("EInvoiceAuditService", () => {
  it("normalizes document numbers correctly", () => {
    expect(EInvoiceAuditService.normalizeInvoiceNo("INV-2025/101")).toBe("INV2025101");
    expect(EInvoiceAuditService.normalizeInvoiceNo("inv_2025-101 ")).toBe("INV2025101");
    expect(EInvoiceAuditService.normalizeInvoiceNo(" INV.2025.101 ")).toBe("INV2025101");
    expect(EInvoiceAuditService.normalizeInvoiceNo("")).toBe("");
    expect(EInvoiceAuditService.normalizeInvoiceNo(null)).toBe("");
  });

  it("validates 64-character hexadecimal IRN hashes correctly", () => {
    // Valid 64-char hex
    const validIrn = "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08";
    expect(EInvoiceAuditService.isValidIrn(validIrn)).toBe(true);

    // Invalid length
    expect(EInvoiceAuditService.isValidIrn("9f86d081884c7d65")).toBe(false);

    // Invalid non-hex characters
    expect(EInvoiceAuditService.isValidIrn("9z86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08")).toBe(false);

    // Null and empty
    expect(EInvoiceAuditService.isValidIrn("")).toBe(false);
    expect(EInvoiceAuditService.isValidIrn(null)).toBe(false);
  });

  it("reconciles exact matching records with valid IRN", () => {
    const validIrn = "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08";
    const books: EInvoiceBooksRecord[] = [
      {
        invoice_number: "INV-001",
        invoice_date: "2025-05-01",
        customer_name: "Customer A",
        customer_gstin: "33AAACA1234F1Z1",
        taxable_value: 100000,
        cgst_value: 9000,
        sgst_value: 9000,
        igst_value: 0,
        cess_value: 0,
        total_tax: 18000,
        total_value: 118000,
        status: "Active",
        irn: validIrn,
      },
    ];

    const irp: EInvoicePortalRecord[] = [
      {
        invoice_number: "INV-001",
        invoice_date: "2025-05-01",
        document_type: "INV",
        irn: validIrn,
        ack_no: "112510001234",
        customer_gstin: "33AAACA1234F1Z1",
        taxable_value: 100000,
        cgst_value: 9000,
        sgst_value: 9000,
        igst_value: 0,
        cess_value: 0,
        total_tax: 18000,
        total_value: 118000,
        status: "ACT",
      },
    ];

    const { items, metrics } = EInvoiceAuditService.reconcile(books, irp, 1.0);
    expect(items.length).toBe(1);
    expect(items[0].status).toBe("MATCHED");
    expect(items[0].is_within_tolerance).toBe(true);
    expect(metrics.matched_count).toBe(1);
    expect(metrics.net_diff_taxable).toBe(0);
  });

  it("flags IRN_MISSING_IN_BOOKS when IRP has IRN but ERP books lack it", () => {
    const validIrn = "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08";
    const books: EInvoiceBooksRecord[] = [
      {
        invoice_number: "INV-002",
        invoice_date: "2025-05-02",
        customer_name: "Customer B",
        taxable_value: 50000,
        cgst_value: 4500,
        sgst_value: 4500,
        igst_value: 0,
        cess_value: 0,
        total_tax: 9000,
        total_value: 59000,
        status: "Active",
        // No IRN in books!
      },
    ];

    const irp: EInvoicePortalRecord[] = [
      {
        invoice_number: "INV-002",
        invoice_date: "2025-05-02",
        document_type: "INV",
        irn: validIrn,
        ack_no: "112510005555",
        taxable_value: 50000,
        cgst_value: 4500,
        sgst_value: 4500,
        igst_value: 0,
        cess_value: 0,
        total_tax: 9000,
        total_value: 59000,
        status: "ACT",
      },
    ];

    const { items, metrics } = EInvoiceAuditService.reconcile(books, irp, 1.0);
    expect(items[0].status).toBe("IRN_MISSING_IN_BOOKS");
    expect(items[0].irn_sync_needed).toBe(true);
    expect(metrics.irn_missing_in_books_count).toBe(1);
  });

  it("identifies un-generated e-invoices with statutory penalty exposure", () => {
    const books: EInvoiceBooksRecord[] = [
      {
        invoice_number: "INV-003",
        invoice_date: "2025-05-03",
        customer_name: "Customer C",
        taxable_value: 80000,
        cgst_value: 7200,
        sgst_value: 7200,
        igst_value: 0,
        cess_value: 0,
        total_tax: 14400,
        total_value: 94400,
        status: "Active",
      },
    ];

    const irp: EInvoicePortalRecord[] = []; // Not on portal

    const { items, metrics } = EInvoiceAuditService.reconcile(books, irp, 1.0);
    expect(items[0].status).toBe("PENDING_IRN_GENERATION");
    expect(metrics.pending_irn_generation_count).toBe(1);
    expect(metrics.unregistered_irn_turnover).toBe(80000);
    expect(metrics.unregistered_irn_tax).toBe(14400);
  });

  it("identifies cancellation conflicts (Active on IRP vs Void in Books)", () => {
    const validIrn = "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08";
    const books: EInvoiceBooksRecord[] = [
      {
        invoice_number: "INV-004",
        invoice_date: "2025-05-04",
        customer_name: "Customer D",
        taxable_value: 60000,
        cgst_value: 5400,
        sgst_value: 5400,
        igst_value: 0,
        cess_value: 0,
        total_tax: 10800,
        total_value: 70800,
        status: "Cancelled", // Voided in books
      },
    ];

    const irp: EInvoicePortalRecord[] = [
      {
        invoice_number: "INV-004",
        invoice_date: "2025-05-04",
        document_type: "INV",
        irn: validIrn,
        taxable_value: 60000,
        cgst_value: 5400,
        sgst_value: 5400,
        igst_value: 0,
        cess_value: 0,
        total_tax: 10800,
        total_value: 70800,
        status: "ACT", // Active on portal
      },
    ];

    const { items, metrics } = EInvoiceAuditService.reconcile(books, irp, 1.0);
    expect(items[0].status).toBe("CANCELLED_MISMATCH");
    expect(metrics.cancelled_mismatch_count).toBe(1);
  });

  it("detects taxable turnover and tax head discrepancies", () => {
    const validIrn = "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08";
    const books: EInvoiceBooksRecord[] = [
      {
        invoice_number: "INV-005",
        invoice_date: "2025-05-05",
        customer_name: "Customer E",
        taxable_value: 120000,
        cgst_value: 10800,
        sgst_value: 10800,
        igst_value: 0,
        cess_value: 0,
        total_tax: 21600,
        total_value: 141600,
        status: "Active",
        irn: validIrn,
      },
    ];

    const irp: EInvoicePortalRecord[] = [
      {
        invoice_number: "INV-005",
        invoice_date: "2025-05-05",
        document_type: "INV",
        irn: validIrn,
        taxable_value: 100000, // 20,000 difference
        cgst_value: 9000,
        sgst_value: 9000,
        igst_value: 0,
        cess_value: 0,
        total_tax: 18000,
        total_value: 118000,
        status: "ACT",
      },
    ];

    const { items, metrics } = EInvoiceAuditService.reconcile(books, irp, 1.0);
    expect(items[0].status).toBe("VALUE_MISMATCH");
    expect(items[0].diff_taxable).toBe(20000);
    expect(metrics.value_mismatch_count).toBe(1);
  });

  it("parses official NIC E-Invoice JSON correctly", () => {
    const sampleJson = JSON.stringify({
      Version: "1.1",
      Irn: "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08",
      AckNo: "112510009999",
      AckDt: "2025-05-10 12:00:00",
      DocDtls: {
        Typ: "INV",
        No: "INV-2025-999",
        Dt: "10/05/2025",
      },
      BuyerDtls: {
        Gstin: "33AAACA1234F1Z1",
        LglNm: "Test Buyer Corp",
        Pos: "33",
      },
      ValDtls: {
        AssVal: 200000,
        CgstVal: 18000,
        SgstVal: 18000,
        IgstVal: 0,
        CesVal: 0,
        TotInvVal: 236000,
      },
      Status: "ACT",
    });

    const parsed = EInvoiceAuditService.parseEInvoiceJson(sampleJson);
    expect(parsed.length).toBe(1);
    expect(parsed[0].invoice_number).toBe("INV-2025-999");
    expect(parsed[0].irn).toBe("9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08");
    expect(parsed[0].taxable_value).toBe(200000);
    expect(parsed[0].total_tax).toBe(36000);
    expect(parsed[0].customer_name).toBe("Test Buyer Corp");
  });
});
