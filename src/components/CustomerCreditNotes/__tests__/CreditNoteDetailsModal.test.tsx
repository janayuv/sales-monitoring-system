import { describe, it, expect, vi } from "vitest";
import { render, screen, fireEvent } from "@testing-library/react";
import { CreditNoteDetailsModal } from "../CreditNoteDetailsModal";
import { CreditNoteDetails } from "../../../types/bindings/CreditNoteDetails";

const sampleDetails: CreditNoteDetails = {
  header: {
    credit_note_number: "CN-2025-001",
    invoice_number: "INV-2025-100",
    customer_id: 1n,
    credit_note_date: "2025-05-12",
    status: "Approved",
    remarks: "Verified with buyer",
    reason: "Rate difference",
    revision_no: 2,
    updated_at: "2025-05-12T10:00:00Z",
    created_at: "2025-05-11T09:00:00Z",
    is_deleted: false,
    deleted_by: null,
    deleted_at: null,
    snapshot_version: 1,
    frozen_company_name: "Test Co",
    frozen_company_gstin: "33AAAAA0000A1Z5",
    frozen_company_address: "1 Main St",
    frozen_company_state: "Tamil Nadu",
    frozen_company_state_code: "33",
    frozen_company_pan: "AAAAA0000A",
    frozen_company_bank_details: null,
    frozen_customer_name: "Acme Motors Ltd",
    frozen_customer_gstin: "33BBBBB0000B1Z6",
    frozen_customer_address: "2 Industrial Ave",
    frozen_customer_state: "Tamil Nadu",
    frozen_customer_pincode: "600001",
    frozen_customer_pan: "BBBBB0000B",
    frozen_place_of_supply: "33",
    frozen_currency: "INR",
    approved_by: "Finance Lead",
    approved_at: "2025-05-12T09:30:00Z",
    exported_by: null,
    exported_at: null,
    print_count: 3,
    last_printed_at: null,
    last_printed_by: null,
    total_taxable: 1000,
    total_value: 1180,
  },
  tax_summary: {
    total_taxable: 1000,
    total_cgst: 90,
    total_sgst: 90,
    total_igst: 0,
    total_value: 1180,
  },
  items: [
    {
      id: 1n,
      credit_note_number: "CN-2025-001",
      invoice_item_id: 10n,
      part_code: "PART-01",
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
      original_quantity: 10,
      original_rate_pre_unit: 120,
      frozen_unit_of_measure: "NOS",
    },
  ],
  audit_timeline: [
    {
      id: 7n,
      timestamp: "2025-05-12T09:30:00Z",
      user_action: "Approved",
      table_name: "credit_notes",
      record_id: "CN-2025-001",
      old_value: "Submitted",
      new_value: "Approved by Finance Lead",
    },
  ],
  capabilities: {
    can_edit: false,
    reason_edit_disabled: null,
    can_delete: false,
    reason_delete_disabled: null,
    can_restore: false,
    reason_restore_disabled: null,
    can_submit: false,
    can_approve: false,
    can_print: true,
  },
};

describe("CreditNoteDetailsModal", () => {
  it("renders credit note header, items, tax summary, and fires print/close callbacks", () => {
    const onPrint = vi.fn();
    const onClose = vi.fn();

    render(
      <CreditNoteDetailsModal
        creditNoteNo="CN-2025-001"
        details={sampleDetails}
        onPrint={onPrint}
        onClose={onClose}
      />
    );

    expect(screen.getByText("CN-2025-001")).toBeTruthy();
    expect(screen.getByText("INV-2025-100")).toBeTruthy();
    expect(screen.getByText("Acme Motors Ltd")).toBeTruthy();
    expect(screen.getByText("PART-01")).toBeTruthy();
    expect(screen.getAllByText("₹1180.00", { exact: false }).length).toBe(2);
    expect(screen.getByText("Approved by Finance Lead")).toBeTruthy();

    fireEvent.click(screen.getByRole("button", { name: /View Voucher/i }));
    expect(onPrint).toHaveBeenCalledWith("CN-2025-001");

    fireEvent.click(screen.getByRole("button", { name: /Close View/i }));
    expect(onClose).toHaveBeenCalledTimes(1);
  });
});
