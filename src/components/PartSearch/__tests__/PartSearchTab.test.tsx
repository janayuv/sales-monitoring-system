import { describe, it, expect, vi, beforeEach } from "vitest";
import { render, screen, fireEvent, waitFor } from "@testing-library/react";
import { PartSearchTab } from "../PartSearchTab";
import { ApiService } from "../../../services/api";
import { PartSearchResult } from "../../../types/bindings/PartSearchResult";
import { PartInvoiceHistoryRow } from "../../../types/bindings/PartInvoiceHistoryRow";

vi.mock("../../../services/api", () => ({
  ApiService: {
    searchParts: vi.fn(),
    getPartInvoiceHistory: vi.fn(),
    getSuppliers: vi.fn(),
  },
}));

const MOCK_SUPPLIERS = [
  {
    id: 1n,
    supplier_code: "SUP-01",
    supplier_name: "Bosch Ltd",
    gstin: null,
    state_code: null,
    address: null,
    status: "Approved",
  },
];

const MOCK_PARTS: PartSearchResult[] = [
  {
    part_code: "P-101",
    part_name: "Brake Disc Pad",
    hsn_code: "8708.29.00",
    uom_code: "PCS",
    default_gst_rate: 18,
    total_quantity_sold: 120,
    total_sales_value: 36000,
    invoice_count: 5,
    customer_count: 3,
    last_sold_date: "2026-07-29",
    last_sold_rate: 300,
    supplier_id: 1n,
    supplier_name: "Bosch Ltd",
    supplier_code: "SUP-01",
  },
  {
    part_code: "P-102",
    part_name: "Radiator Fan Motor",
    hsn_code: "8414.59.30",
    uom_code: "NOS",
    default_gst_rate: 18,
    total_quantity_sold: 40,
    total_sales_value: 48000,
    invoice_count: 2,
    customer_count: 1,
    last_sold_date: "2026-07-28",
    last_sold_rate: 1200,
    supplier_id: null,
    supplier_name: null,
    supplier_code: null,
  },
];

const MOCK_HISTORY: PartInvoiceHistoryRow[] = [
  {
    invoice_number: "INV-9001",
    invoice_date: "2026-07-29",
    customer_code: "C-1",
    customer_name: "Super Motors",
    quantity: 50,
    rate_pre_unit: 300,
    assessable_value: 15000,
    cgst_amount: 1350,
    sgst_amount: 1350,
    igst_amount: 0,
    total_value: 17700,
    status: "Verified",
    hsn_code: "8708.29.00",
    supplier_name: "Bosch Ltd",
  },
];

describe("PartSearchTab Component", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    (ApiService.getSuppliers as any).mockResolvedValue(MOCK_SUPPLIERS);
    (ApiService.searchParts as any).mockResolvedValue(MOCK_PARTS);
    (ApiService.getPartInvoiceHistory as any).mockResolvedValue(MOCK_HISTORY);
  });

  it("renders part catalog table, suppliers and KPI metrics on mount", async () => {
    render(<PartSearchTab />);

    expect(screen.getByText("Part & Item Search Catalog")).toBeInTheDocument();

    await waitFor(() => {
      expect(screen.getByText("P-101")).toBeInTheDocument();
      expect(screen.getByText("Brake Disc Pad")).toBeInTheDocument();
      expect(screen.getByText("Bosch Ltd")).toBeInTheDocument();
      expect(screen.getByText("P-102")).toBeInTheDocument();
      expect(screen.getByText("Radiator Fan Motor")).toBeInTheDocument();
    });

    expect(ApiService.searchParts).toHaveBeenCalledWith(undefined, null, null, null, 1000);
  });

  it("searches and debounces user query", async () => {
    render(<PartSearchTab />);

    const searchInput = screen.getByTestId("part-search-input");
    fireEvent.change(searchInput, { target: { value: "Radiator" } });

    await waitFor(() => {
      expect(ApiService.searchParts).toHaveBeenCalledWith("Radiator", null, null, null, 1000);
    });
  });

  it("filters by supplier dropdown", async () => {
    render(<PartSearchTab />);

    await waitFor(() => {
      expect(screen.getByText("All Suppliers (1)")).toBeInTheDocument();
    });

    const supplierSelect = screen.getByRole("combobox");
    fireEvent.change(supplierSelect, { target: { value: "1" } });

    await waitFor(() => {
      expect(ApiService.searchParts).toHaveBeenCalledWith(undefined, 1, null, null, 1000);
    });
  });

  it("opens invoice history modal when clicking on a part", async () => {
    const handleOpenInvoice = vi.fn();
    render(<PartSearchTab onOpenInvoice={handleOpenInvoice} />);

    await waitFor(() => {
      expect(screen.getByText("P-101")).toBeInTheDocument();
    });

    // Click on P-101
    fireEvent.click(screen.getByText("P-101"));

    await waitFor(() => {
      expect(ApiService.getPartInvoiceHistory).toHaveBeenCalledWith("P-101", null, null, 500);
      expect(screen.getByText("INV-9001")).toBeInTheDocument();
      expect(screen.getByText("Super Motors")).toBeInTheDocument();
    });

    // Click View invoice button
    const viewBtn = screen.getByRole("button", { name: "View" });
    fireEvent.click(viewBtn);
    expect(handleOpenInvoice).toHaveBeenCalledWith("INV-9001");
  });
});
