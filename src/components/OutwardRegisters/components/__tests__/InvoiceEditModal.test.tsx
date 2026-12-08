import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, it, expect, vi, beforeEach } from "vitest";
import { InvoiceEditModal } from "../InvoiceEditModal";
import { ApiService } from "../../../../services/api";

vi.mock("../../../../services/api", () => ({
  ApiService: {
    getCustomers: vi.fn(),
    getInvoiceDetails: vi.fn(),
    updateInvoiceRecord: vi.fn(),
  },
}));

describe("InvoiceEditModal IPC serialization", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    vi.mocked(ApiService.getCustomers).mockResolvedValue([
      {
        id: 1n,
        customer_code: "CUST-01",
        customer_name: "Acme Motors",
        report_name: "Acme Motors",
        tally_customer_name: null,
        legal_name: null,
        gstin: "27AAACA1234A1Z5",
        address1: null,
        address2: null,
        location: null,
        pincode: null,
        state_code: "27",
        place_of_supply: "27-Maharashtra",
        phone: null,
        email: null,
        category_name: null,
        remarks: null,
        status: "Approved",
      } as any,
    ]);

    vi.mocked(ApiService.getInvoiceDetails).mockResolvedValue([
      {
        invoice_number: "INV-001",
        invoice_no_long: null,
        invoice_date: "2026-04-01",
        customer_id: 1n,
        financial_year_id: 1n,
        total_taxable: 1000,
        total_cgst: 90,
        total_sgst: 90,
        total_igst: 0,
        total_cess: 0,
        total_value: 1180,
        irn: null,
        irn_date: null,
        place_of_supply: "27-Maharashtra",
        reverse_charge: "N",
        invoice_type: "Regular B2B",
        status: "Imported",
        cancellation_date: null,
        import_batch_id: null,
        created_at: "2026-04-01",
        updated_at: "2026-04-01",
        version: 1,
      } as any,
      [
        {
          id: 42n,
          invoice_number: "INV-001",
          part_code: "PART-01",
          description: "Brake Shoe",
          quantity: 10,
          rate_pre_unit: 100,
          assessable_value: 1000,
          cgst_rate: 9,
          cgst_amount: 90,
          sgst_rate: 9,
          sgst_amount: 90,
          igst_rate: 0,
          igst_amount: 0,
          total_value: 1180,
          hsn_code: "8708",
        } as any,
      ],
    ]);

    // Simulate Tauri IPC JSON.stringify behavior
    vi.mocked(ApiService.updateInvoiceRecord).mockImplementation(async (payload) => {
      JSON.stringify(payload);
      return [{} as any, []];
    });
  });

  it("serializes updateInvoiceRecord payload cleanly without BigInt JSON errors", async () => {
    const user = userEvent.setup();
    const onSaved = vi.fn();

    render(
      <InvoiceEditModal
        invoiceNumber="INV-001"
        userName="Tester"
        onClose={vi.fn()}
        onSaved={onSaved}
      />
    );

    const reasonInput = await screen.findByPlaceholderText(/Explain why this invoice is being edited/i);
    await user.type(reasonInput, "Rate correction");

    const saveBtn = screen.getByRole("button", { name: /Save Invoice Changes/i });
    await user.click(saveBtn);

    await waitFor(() => {
      expect(ApiService.updateInvoiceRecord).toHaveBeenCalledTimes(1);
    });

    const sentPayload = vi.mocked(ApiService.updateInvoiceRecord).mock.calls[0][0];
    expect(() => JSON.stringify(sentPayload)).not.toThrow();
    expect(onSaved).toHaveBeenCalledTimes(1);
  });
});
