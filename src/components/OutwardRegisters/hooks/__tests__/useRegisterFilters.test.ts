import { describe, it, expect } from "vitest";
import { renderHook, act } from "@testing-library/react";
import { useRegisterFilters } from "../useRegisterFilters";
import { InvoiceSummary } from "../../../../types";

const MOCK_INVOICES: InvoiceSummary[] = [
  {
    invoice_number: "INV-1001",
    invoice_date: "2026-07-28",
    customer_code: "CUST-01",
    customer_name: "Acme Motors",
    total_taxable: 1000,
    total_tax: 180,
    total_value: 1180,
    status: "Verified",
    part_codes: "PART-100,PART-200",
    part_descriptions: "Gear Box Assembly, Clutch Plate",
    supplier_names: "Bosch Automotive, Delphi",
  },
  {
    invoice_number: "INV-1002",
    invoice_date: "2026-07-29",
    customer_code: "CUST-02",
    customer_name: "Bharat Industries",
    total_taxable: 500,
    total_tax: 90,
    total_value: 590,
    status: "Imported",
    part_codes: "PART-300",
    part_descriptions: "Oil Filter Element",
    supplier_names: "Minda Corporation",
  },
  {
    invoice_number: "INV-1003",
    invoice_date: "2026-07-30",
    customer_code: "CUST-03",
    customer_name: "Champion Auto",
    total_taxable: 800,
    total_tax: 144,
    total_value: 944,
    status: "Imported",
    part_codes: "PART-100",
    part_descriptions: "Gear Box Assembly",
    supplier_names: "Bosch Automotive",
  },
];

describe("useRegisterFilters with Part No, Description, Date & Supplier", () => {
  it("filters invoices by Part Number", () => {
    const { result } = renderHook(() => useRegisterFilters(MOCK_INVOICES));

    expect(result.current.filteredInvoices).toHaveLength(3);

    act(() => {
      result.current.setSearchQuery("PART-300");
    });

    expect(result.current.filteredInvoices).toHaveLength(1);
    expect(result.current.filteredInvoices[0].invoice_number).toBe("INV-1002");

    act(() => {
      result.current.setSearchQuery("PART-100");
    });

    expect(result.current.filteredInvoices).toHaveLength(2);
    expect(result.current.filteredInvoices.map((i) => i.invoice_number)).toEqual(["INV-1001", "INV-1003"]);
  });

  it("filters invoices by Part Description (case-insensitive)", () => {
    const { result } = renderHook(() => useRegisterFilters(MOCK_INVOICES));

    act(() => {
      result.current.setSearchQuery("clutch");
    });

    expect(result.current.filteredInvoices).toHaveLength(1);
    expect(result.current.filteredInvoices[0].invoice_number).toBe("INV-1001");

    act(() => {
      result.current.setSearchQuery("oil filter");
    });

    expect(result.current.filteredInvoices).toHaveLength(1);
    expect(result.current.filteredInvoices[0].invoice_number).toBe("INV-1002");
  });

  it("filters invoices by Supplier via dropdown and search query", () => {
    const { result } = renderHook(() => useRegisterFilters(MOCK_INVOICES));

    // Unique suppliers should be extracted
    expect(result.current.uniqueSuppliers).toEqual(["Bosch Automotive", "Delphi", "Minda Corporation"]);

    // Filter by supplier dropdown
    act(() => {
      result.current.setSupplierFilter("Minda Corporation");
    });

    expect(result.current.filteredInvoices).toHaveLength(1);
    expect(result.current.filteredInvoices[0].invoice_number).toBe("INV-1002");

    act(() => {
      result.current.setSupplierFilter("Bosch Automotive");
    });

    expect(result.current.filteredInvoices).toHaveLength(2);
    expect(result.current.filteredInvoices.map((i) => i.invoice_number)).toEqual(["INV-1001", "INV-1003"]);

    // Reset supplier filter
    act(() => {
      result.current.setSupplierFilter("ALL");
    });
    expect(result.current.filteredInvoices).toHaveLength(3);

    // Search query matches supplier
    act(() => {
      result.current.setSearchQuery("Delphi");
    });
    expect(result.current.filteredInvoices).toHaveLength(1);
    expect(result.current.filteredInvoices[0].invoice_number).toBe("INV-1001");
  });

  it("filters invoices by Date Range", () => {
    const { result } = renderHook(() => useRegisterFilters(MOCK_INVOICES));

    act(() => {
      result.current.setDateRange({ from: "2026-07-29", to: "2026-07-30" });
    });

    expect(result.current.filteredInvoices).toHaveLength(2);
    expect(result.current.filteredInvoices.map((i) => i.invoice_number)).toEqual(["INV-1002", "INV-1003"]);
  });

  it("continues to filter by Invoice No or Customer Name", () => {
    const { result } = renderHook(() => useRegisterFilters(MOCK_INVOICES));

    act(() => {
      result.current.setSearchQuery("INV-1003");
    });
    expect(result.current.filteredInvoices).toHaveLength(1);
    expect(result.current.filteredInvoices[0].customer_name).toBe("Champion Auto");

    act(() => {
      result.current.setSearchQuery("Bharat");
    });
    expect(result.current.filteredInvoices).toHaveLength(1);
    expect(result.current.filteredInvoices[0].invoice_number).toBe("INV-1002");
  });
});
