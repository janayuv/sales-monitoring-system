import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { CreditNotesPage } from "@/pages/CreditNotesPage";
import { CustomerDebitNotesPage } from "@/pages/CustomerDebitNotesPage";
import { CreditNoteApi, CustomerApi, DebitNoteApi } from "@/lib/ipc";

vi.mock("@/lib/ipc", () => ({
  CreditNoteApi: {
    list: vi.fn(),
    getDetails: vi.fn(),
    generate: vi.fn(),
    updateRecord: vi.fn(),
    submitForReview: vi.fn(),
    rejectToDraft: vi.fn(),
    approve: vi.fn(),
    markExported: vi.fn(),
    softDelete: vi.fn(),
    restore: vi.fn(),
    logPrint: vi.fn(),
    exportEInvoiceJSON: vi.fn(),
    exportXLSX: vi.fn(),
  },
  InvoiceApi: {
    listPaginated: vi.fn(),
  },
  CustomerApi: {
    listCustomers: vi.fn(),
  },
  DebitNoteApi: {
    getCustomerParts: vi.fn(),
    getAllItems: vi.fn(),
    getPriceMaster: vi.fn(),
    savePriceMaster: vi.fn(),
    getPriceHistory: vi.fn(),
    exportRevisionTemplate: vi.fn(),
    parseRevisionExcel: vi.fn(),
    createPriceRevision: vi.fn(),
    listPriceRevisions: vi.fn(),
    getRevisionItems: vi.fn(),
    simulateRecovery: vi.fn(),
    generateDebitNote: vi.fn(),
    listDebitNotes: vi.fn(),
    getDebitNoteDetails: vi.fn(),
    updateDebitNoteLines: vi.fn(),
    updateDebitNoteStatus: vi.fn(),
    cancelDebitNote: vi.fn(),
    recordPayment: vi.fn(),
    getReports: vi.fn(),
  },
}));

const sampleCNDetails = {
  header: {
    id: 1,
    credit_note_number: "CN-INV-301",
    invoice_number: "INV-301",
    customer_id: 1,
    credit_note_date: "2026-04-20",
    status: "Draft" as const,
    reason: "Quality Return",
    remarks: null,
    revision_no: 1,
    snapshot_version: 1,
    is_deleted: false,
    deleted_at: null,
    deleted_by: null,
    submitted_at: null,
    submitted_by: null,
    approved_at: null,
    approved_by: null,
    exported_at: null,
    exported_by: null,
    print_count: 0,
    frozen_company_name: "Apex Precision Pvt Ltd",
    frozen_company_address: "Chennai TN",
    frozen_company_gstin: "33AAACH2364M1ZM",
    frozen_company_pan: "AAACH2364M",
    frozen_customer_name: "Brakes India Ltd",
    frozen_customer_address: "Ambattur",
    frozen_customer_gstin: "33AAACH2364M1ZM",
    frozen_customer_pan: "AAACH2364M",
    frozen_customer_state: "33",
    frozen_customer_pincode: "600058",
    frozen_place_of_supply: "33-Tamil Nadu",
    frozen_currency: "INR",
    created_by: "admin",
    created_at: "2026-04-20",
    updated_at: "2026-04-20",
  },
  items: [
    {
      id: 11,
      credit_note_number: "CN-INV-301",
      invoice_item_id: 101,
      part_code: "P-100",
      frozen_unit_of_measure: "NOS",
      quantity: 10,
      rate_pre_unit: 120.5,
      assessable_value: 1205,
      cgst_rate: 9,
      cgst_amount: 108.45,
      sgst_rate: 9,
      sgst_amount: 108.45,
      igst_rate: 0,
      igst_amount: 0,
      total_value: 1421.9,
      original_quantity: 10,
      original_rate_pre_unit: 120.5,
    },
  ],
  tax_summary: {
    total_taxable: 1205,
    total_cgst: 108.45,
    total_sgst: 108.45,
    total_igst: 0,
    total_value: 1421.9,
  },
  capabilities: {
    can_edit: true,
    can_submit: true,
    can_approve: false,
    can_reject: false,
    can_export: false,
    can_delete: true,
    can_restore: false,
    can_print: true,
  },
};

describe("Phase 3 UI Workflows", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    window.print = vi.fn();
  });

  it("supports Credit Note controlled edit, typed-confirmation soft delete, and watermark print", async () => {
    const user = userEvent.setup();
    vi.mocked(CreditNoteApi.list).mockResolvedValue([
      {
        id: 1,
        credit_note_number: "CN-INV-301",
        invoice_number: "INV-301",
        customer_name: "Brakes India Ltd",
        credit_note_date: "2026-04-20",
        status: "Draft",
        revision_no: 1,
        print_count: 0,
        is_deleted: false,
        total_taxable: 1205,
        total_tax: 216.9,
        total_value: 1421.9,
      },
    ]);
    vi.mocked(CreditNoteApi.getDetails).mockResolvedValue(sampleCNDetails);
    vi.mocked(CreditNoteApi.updateRecord).mockResolvedValue({
      ...sampleCNDetails,
      header: { ...sampleCNDetails.header, revision_no: 2 },
    });
    vi.mocked(CreditNoteApi.softDelete).mockResolvedValue(undefined);
    vi.mocked(CreditNoteApi.logPrint).mockResolvedValue(1);

    render(<CreditNotesPage />);

    await waitFor(() => expect(screen.getByText("CN-INV-301")).toBeInTheDocument());
    await user.click(screen.getByText("CN-INV-301"));
    await waitFor(() => expect(screen.getByText("Edit")).toBeInTheDocument());

    // Open Print Voucher modal -> Draft watermark + LogPrint trigger
    await user.click(screen.getByText("Print Voucher"));
    expect(screen.getByText("DRAFT")).toBeInTheDocument();
    await user.click(screen.getByText("Print & Increment Count"));
    await waitFor(() => expect(CreditNoteApi.logPrint).toHaveBeenCalledWith("CN-INV-301", "PrintDialogInvoked"));
    await user.click(screen.getByText("Close"));

    // Controlled edit
    await user.click(screen.getByText("Edit"));
    const qtyInput = screen.getByLabelText("Qty P-100");
    await user.clear(qtyInput);
    await user.type(qtyInput, "5");
    await user.click(screen.getByText("Save Controlled Edit"));
    await waitFor(() =>
      expect(CreditNoteApi.updateRecord).toHaveBeenCalledWith(
        expect.objectContaining({
          credit_note_number: "CN-INV-301",
          expected_revision_no: 1,
          items: [{ invoice_item_id: 101, quantity: 5, rate_pre_unit: 120.5 }],
        })
      )
    );

    // Typed confirmation soft-delete
    await user.click(screen.getByText("Delete"));
    const confirmBtn = screen.getByRole("button", { name: "Confirm Delete" });
    expect(confirmBtn).toBeDisabled();
    await user.type(screen.getByPlaceholderText("Type CN-INV-301"), "CN-INV-301");
    expect(confirmBtn).toBeEnabled();
    await user.click(confirmBtn);
    await waitFor(() => expect(CreditNoteApi.softDelete).toHaveBeenCalledWith("CN-INV-301", "CN-INV-301"));
  });

  it("supports Customer Debit Note Step 7 line exclusion and live KPI recalculation", async () => {
    const user = userEvent.setup();
    vi.mocked(CustomerApi.listCustomers).mockResolvedValue([
      {
        id: 1,
        customer_code: "C100",
        report_name: "Brakes India Ltd",
        tally_name: "BRAKES INDIA LTD",
        legal_name: null,
        gstin: "33AAACH2364M1ZM",
        address1: "Ambattur",
        address2: null,
        location: null,
        pincode: null,
        state_code: "33",
        place_of_supply: "33",
        phone: null,
        email: null,
        category_id: null,
        category_name: null,
        remarks: null,
        status: "Approved",
        match_status: "Complete",
      },
    ]);
    vi.mocked(DebitNoteApi.getCustomerParts).mockResolvedValue([
      { part_number: "P-100", part_description: "Brake Drum", current_price: 120.5, source: "Latest Invoice" },
    ]);
    vi.mocked(DebitNoteApi.createPriceRevision).mockResolvedValue({
      id: 9,
      revision_no: "CPR-2026-0001",
      customer_id: 1,
      customer_name: "Brakes India Ltd",
      effective_from: "2026-04-01",
      customer_po: null,
      customer_ref: null,
      remarks: null,
      status: "Active",
      created_by: "admin",
      created_at: "2026-04-30",
    });
    vi.mocked(DebitNoteApi.simulateRecovery).mockResolvedValue({
      customer_id: 1,
      period_from: "2026-04-01",
      period_to: "2026-04-30",
      total_invoices: 2,
      total_quantity: 30,
      total_taxable: 450,
      total_cgst: 40.5,
      total_sgst: 40.5,
      total_igst: 0,
      grand_total: 531,
      warnings: [],
      items: [
        {
          id: 0,
          invoice_id: 1,
          invoice_item_id: 101,
          invoice_number: "INV-301",
          invoice_date: "2026-04-10",
          part_code: "P-100",
          frozen_part_description: "Brake Drum",
          original_qty: 10,
          previously_recovered: 0,
          recovered_qty: 10,
          rate_pre_unit: 120.5,
          new_price: 135.5,
          difference: 15,
          assessable_difference: 150,
          gst_type: "CGST+SGST",
          cgst_rate: 9,
          cgst_amount: 13.5,
          sgst_rate: 9,
          sgst_amount: 13.5,
          igst_rate: 0,
          igst_amount: 0,
          total_difference: 177,
          status: "Active",
        },
        {
          id: 0,
          invoice_id: 2,
          invoice_item_id: 102,
          invoice_number: "INV-302",
          invoice_date: "2026-04-15",
          part_code: "P-100",
          frozen_part_description: "Brake Drum",
          original_qty: 20,
          previously_recovered: 0,
          recovered_qty: 20,
          rate_pre_unit: 120.5,
          new_price: 135.5,
          difference: 15,
          assessable_difference: 300,
          gst_type: "CGST+SGST",
          cgst_rate: 9,
          cgst_amount: 27,
          sgst_rate: 9,
          sgst_amount: 27,
          igst_rate: 0,
          igst_amount: 0,
          total_difference: 354,
          status: "Active",
        },
      ],
    });
    vi.mocked(DebitNoteApi.generateDebitNote).mockResolvedValue({
      header: {
        id: 1,
        debit_note_no: "CDN-2026-0001",
        annexure_no: "ANN-CDN-2026-0001",
        customer_id: 1,
        revision_id: 9,
        case_id: 1,
        debit_note_date: "2026-04-30",
        period_from: "2026-04-01",
        period_to: "2026-04-30",
        reference: null,
        currency: "INR",
        exchange_rate: 1,
        remarks: null,
        status: "Created",
        total_taxable: 150,
        total_cgst: 13.5,
        total_sgst: 13.5,
        total_igst: 0,
        total_value: 177,
        paid_amount: 0,
        outstanding_amount: 177,
        frozen_company_name: "Apex",
        frozen_company_address: null,
        frozen_company_gstin: null,
        frozen_company_pan: null,
        frozen_customer_name: "Brakes India Ltd",
        frozen_customer_gstin: null,
        frozen_customer_address: null,
        frozen_customer_state: null,
        created_by: "admin",
        created_at: "2026-04-30",
      },
      items: [],
      events: [],
      approvals: [],
      journal_entries: [],
    });
    vi.mocked(DebitNoteApi.listDebitNotes).mockResolvedValue([]);

    render(<CustomerDebitNotesPage />);

    await waitFor(() => expect(screen.getByLabelText("Wizard Customer")).toHaveValue("1"));
    await user.click(screen.getByText("Load Customer Billed Parts"));
    await waitFor(() => expect(screen.getByLabelText("New Price P-100")).toBeInTheDocument());

    const priceInput = screen.getByLabelText("New Price P-100");
    await user.clear(priceInput);
    await user.type(priceInput, "135.50");

    await user.click(screen.getByText("Save Revision & Run Simulation"));
    await waitFor(() => expect(screen.getByText("₹531.00")).toBeInTheDocument());

    // Step 7 exclusion: uncheck INV-302 -> live Grand Total drops from ₹531.00 to ₹177.00
    await user.click(screen.getByLabelText("Include line INV-302 P-100"));
    expect(screen.getAllByText("₹177.00").length).toBeGreaterThan(0);

    await user.click(screen.getByText(/Generate Annexure CDN-A Debit Note/));
    await waitFor(() =>
      expect(DebitNoteApi.generateDebitNote).toHaveBeenCalledWith(
        expect.objectContaining({
          items: [expect.objectContaining({ invoice_item_id: 101 })],
        })
      )
    );
  });
});
