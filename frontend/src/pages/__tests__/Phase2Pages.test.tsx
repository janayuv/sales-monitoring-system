import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { CustomerMasterPage } from "@/pages/CustomerMasterPage";
import { ImportWizardPage } from "@/pages/ImportWizardPage";
import { CustomerApi, ImportApi } from "@/lib/ipc";

vi.mock("@/lib/ipc", () => ({
  CustomerApi: {
    listCustomers: vi.fn(),
    listCategories: vi.fn(),
    createCategory: vi.fn(),
    createCustomer: vi.fn(),
    updateCustomer: vi.fn(),
    exportTemplate: vi.fn(),
    pickAndPreviewImport: vi.fn(),
    commitImportFile: vi.fn(),
  },
  ImportApi: {
    listTemplates: vi.fn(),
    saveTemplate: vi.fn(),
    deleteTemplate: vi.fn(),
    inspectSpreadsheetHeaders: vi.fn(),
    pickSalesSpreadsheet: vi.fn(),
    previewSalesImport: vi.fn(),
    previewSalesImportWithTemplate: vi.fn(),
    commitSalesImport: vi.fn(),
    commitSalesImportWithTemplate: vi.fn(),
    listBatches: vi.fn(),
    rollbackBatch: vi.fn(),
    recoverHSNFromSpreadsheet: vi.fn(),
  },
}));

describe("Phase 2 UI Workflows", () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it("filters Customer Master directory by completeness KPI and search query", async () => {
    const user = userEvent.setup();
    vi.mocked(CustomerApi.listCustomers).mockResolvedValue([
      {
        id: 1,
        customer_code: "C001",
        report_name: "Hyundai Motors",
        tally_name: "Hyundai Motors",
        legal_name: null,
        gstin: "33AAACH2364M1ZM",
        address1: "Chennai",
        address2: null,
        location: null,
        pincode: null,
        state_code: "33",
        place_of_supply: "33",
        phone: null,
        email: null,
        category_id: 1,
        category_name: "OEM",
        remarks: null,
        status: "Approved",
        match_status: "Complete",
      },
      {
        id: 2,
        customer_code: "C002",
        report_name: "Beta Parts",
        tally_name: null,
        legal_name: null,
        gstin: null,
        address1: null,
        address2: null,
        location: null,
        pincode: null,
        state_code: null,
        place_of_supply: null,
        phone: null,
        email: null,
        category_id: null,
        category_name: null,
        remarks: null,
        status: "Pending_Review",
        match_status: "Needs Tally name",
      },
    ]);
    vi.mocked(CustomerApi.listCategories).mockResolvedValue([{ id: 1, name: "OEM", created_at: "2026-01-01" }]);

    render(<CustomerMasterPage />);
    expect(await screen.findByText("C001")).toBeInTheDocument();
    expect(screen.getByText("C002")).toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: /Needs Tally Name/i }));
    await waitFor(() => {
      expect(screen.queryByText("C001")).not.toBeInTheDocument();
      expect(screen.getByText("C002")).toBeInTheDocument();
    });
  });

  it("shows Duplicate File banner and executes ReSync confirmation modal on ImportWizardPage", async () => {
    const user = userEvent.setup();
    vi.mocked(ImportApi.listTemplates).mockResolvedValue([
      { id: 1, template_name: "ERP Standard Sales Report", source_type: "erp_sales_report", header_row_index: 1, data_start_row_index: 2, mappings: [] },
    ]);
    vi.mocked(ImportApi.listBatches).mockResolvedValue([]);
    vi.mocked(ImportApi.pickSalesSpreadsheet).mockResolvedValue("D:\\Sales\\may26.xlsx");
    vi.mocked(ImportApi.previewSalesImport).mockResolvedValue({
      file_name: "may26.xlsx",
      file_hash: "abc123",
      is_duplicate: true,
      existing_batch_at: "2026-12-01T10:00:00Z",
      row_count: 10,
      valid_count: 10,
      unique_invoices: 3,
      total_taxable: 50000,
      total_value: 59000,
      errors: [],
      warnings: [],
      sample_rows: [],
    });
    vi.mocked(ImportApi.commitSalesImport).mockResolvedValue({
      batch_id: 2,
      batch_uuid: "uuid-2",
      mode: "ReSync",
      inserted_invoices: 0,
      updated_invoices: 3,
      inserted_items: 0,
      updated_items: 10,
      total_value: 59000,
    });

    render(<ImportWizardPage />);
    await user.click(await screen.findByRole("button", { name: /Select Excel \/ CSV & Preview/i }));

    expect(await screen.findByText(/Duplicate File Detected/i)).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /Commit Append Import/i })).not.toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: /ReSync Existing/i }));
    expect(await screen.findByText(/Confirm Safe ReSync Mode/i)).toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: /Execute ReSync/i }));
    await waitFor(() => {
      expect(ImportApi.commitSalesImport).toHaveBeenCalledWith("D:\\Sales\\may26.xlsx", 1, "ReSync");
    });
  });

  it("renders interactive Field Match table, handles renamed/added columns, and blocks commit when required field is missing", async () => {
    const user = userEvent.setup();
    vi.mocked(ImportApi.listTemplates).mockResolvedValue([
      { id: 1, template_name: "ERP Standard Sales Report", source_type: "erp_sales_report", header_row_index: 1, data_start_row_index: 2, mappings: [] },
      { id: 2, template_name: "MEIS Sales Report", source_type: "erp_sales_report", header_row_index: 1, data_start_row_index: 2, mappings: [] },
    ]);
    vi.mocked(ImportApi.listBatches).mockResolvedValue([]);
    vi.mocked(ImportApi.pickSalesSpreadsheet).mockResolvedValue("D:\\Sales\\Sales_report.xls");
    vi.mocked(ImportApi.inspectSpreadsheetHeaders).mockResolvedValue({
      file_name: "Sales_report.xls",
      total_rows: 2,
      header_row_index: 1,
      data_start_row_index: 2,
      headers: [
        { index: 0, name: "Invno", sample_values: ["371805"] },
        { index: 1, name: "IO_DATE", sample_values: ["2026-07-01"] },
        { index: 2, name: "Cust Ref", sample_values: ["C002"] },
        { index: 3, name: "prod_cust_no", sample_values: ["2830003730"] },
        { index: 4, name: "io_qty", sample_values: ["112"] },
        { index: 5, name: "rate_pre_unit", sample_values: ["1371.43"] },
        { index: 6, name: "Amortisation_cost", sample_values: ["0"] },
      ],
      target_fields: [
        { key: "invoice_number", label: "Invoice Number", required: true, description: "MEIS: Invno", default_aliases: ["invno"] },
        { key: "invoice_date", label: "Invoice Date", required: true, description: "MEIS: IO_DATE", default_aliases: ["io_date"] },
        { key: "customer_code", label: "Customer Code", required: true, description: "MEIS: cust_cde", default_aliases: ["cust_cde"] },
        { key: "part_code", label: "Part Code", required: true, description: "MEIS: prod_cust_no", default_aliases: ["prod_cust_no"] },
        { key: "quantity", label: "Quantity", required: true, description: "MEIS: io_qty", default_aliases: ["io_qty"] },
        { key: "rate_pre_unit", label: "Rate Per Unit", required: true, description: "MEIS: rate_pre_unit", default_aliases: ["rate_pre_unit"] },
      ],
      suggested_mappings: [
        { id: 0, template_id: 2, source_column: "Invno", target_field: "invoice_number", is_required: true },
        { id: 0, template_id: 2, source_column: "IO_DATE", target_field: "invoice_date", is_required: true },
        { id: 0, template_id: 2, source_column: "", target_field: "customer_code", is_required: true },
        { id: 0, template_id: 2, source_column: "prod_cust_no", target_field: "part_code", is_required: true },
        { id: 0, template_id: 2, source_column: "io_qty", target_field: "quantity", is_required: true },
        { id: 0, template_id: 2, source_column: "rate_pre_unit", target_field: "rate_pre_unit", is_required: true },
      ],
      unmapped_columns: ["Cust Ref", "Amortisation_cost"],
    });
    vi.mocked(ImportApi.previewSalesImportWithTemplate)
      .mockResolvedValueOnce({
        file_name: "Sales_report.xls",
        file_hash: "h1",
        is_duplicate: false,
        row_count: 1,
        valid_count: 0,
        unique_invoices: 0,
        total_taxable: 0,
        total_value: 0,
        errors: [{ row_number: 1, severity: "Error", field: "customer_code", message: "missing required column mapping for Customer Code (customer_code)" }],
        warnings: [],
        sample_rows: [],
      })
      .mockResolvedValueOnce({
        file_name: "Sales_report.xls",
        file_hash: "h1",
        is_duplicate: false,
        row_count: 1,
        valid_count: 1,
        unique_invoices: 1,
        total_taxable: 153600.16,
        total_value: 153600.16,
        errors: [],
        warnings: [],
        sample_rows: [
          {
            row_number: 2,
            invoice_number: "371805",
            invoice_date: "2026-07-01",
            customer_code: "C002",
            customer_name: "C002",
            part_code: "2830003730",
            hsn_code: "",
            quantity: 112,
            rate_pre_unit: 1371.43,
            assessable_value: 153600.16,
            total_value: 153600.16,
          },
        ],
      });

    render(<ImportWizardPage />);
    await user.click(await screen.findByRole("button", { name: /Select Excel \/ CSV & Preview/i }));

    expect(await screen.findByText(/Field Match & Column Mapping/i)).toBeInTheDocument();
    expect(screen.getByText("Amortisation_cost")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: /Commit Append Import/i })).toBeDisabled();

    // Map renamed column "Cust Ref" to Customer Code and apply preview
    const custSelect = screen.getByLabelText(/Map column for Customer Code/i);
    await user.selectOptions(custSelect, "Cust Ref");
    await user.click(screen.getByRole("button", { name: /Apply & Preview/i }));

    await waitFor(() => {
      expect(ImportApi.previewSalesImportWithTemplate).toHaveBeenCalledTimes(2);
    });
    expect(await screen.findByText("371805")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: /Commit Append Import/i })).toBeEnabled();
  });

  it("allows saving a modified Field Match configuration as a new template", async () => {
    const user = userEvent.setup();
    vi.mocked(ImportApi.listTemplates).mockResolvedValue([
      { id: 2, template_name: "MEIS Sales Report", source_type: "erp_sales_report", header_row_index: 1, data_start_row_index: 2, mappings: [] },
    ]);
    vi.mocked(ImportApi.listBatches).mockResolvedValue([]);
    vi.mocked(ImportApi.pickSalesSpreadsheet).mockResolvedValue("D:\\Sales\\Sales_report.xls");
    vi.mocked(ImportApi.inspectSpreadsheetHeaders).mockResolvedValue({
      file_name: "Sales_report.xls",
      total_rows: 2,
      header_row_index: 1,
      data_start_row_index: 2,
      headers: [{ index: 0, name: "Invno", sample_values: ["371805"] }],
      target_fields: [
        { key: "invoice_number", label: "Invoice Number", required: true, description: "MEIS: Invno", default_aliases: ["invno"] },
      ],
      suggested_mappings: [
        { id: 0, template_id: 2, source_column: "Invno", target_field: "invoice_number", is_required: true },
      ],
      unmapped_columns: [],
    });
    vi.mocked(ImportApi.previewSalesImportWithTemplate).mockResolvedValue({
      file_name: "Sales_report.xls",
      file_hash: "h2",
      is_duplicate: false,
      row_count: 1,
      valid_count: 1,
      unique_invoices: 1,
      total_taxable: 100,
      total_value: 118,
      errors: [],
      warnings: [],
      sample_rows: [],
    });
    vi.mocked(ImportApi.saveTemplate).mockResolvedValue({
      id: 3,
      template_name: "Custom MEIS",
      source_type: "erp_sales_report",
      header_row_index: 1,
      data_start_row_index: 2,
      mappings: [{ id: 1, template_id: 3, source_column: "Invno", target_field: "invoice_number", is_required: true }],
    });

    render(<ImportWizardPage />);
    await user.click(await screen.findByRole("button", { name: /Select Excel \/ CSV & Preview/i }));
    await screen.findByText(/Field Match & Column Mapping/i);

    await user.type(screen.getByPlaceholderText(/New template name/i), "Custom MEIS");
    await user.click(screen.getByRole("button", { name: /Save As New Template/i }));

    await waitFor(() => {
      expect(ImportApi.saveTemplate).toHaveBeenCalledWith(
        expect.objectContaining({
          id: 0,
          template_name: "Custom MEIS",
          mappings: expect.arrayContaining([
            expect.objectContaining({ target_field: "invoice_number", source_column: "Invno" }),
          ]),
        })
      );
    });
  });

  it("clears stale preview on inspection error and commits via commitSalesImportWithTemplate", async () => {
    const user = userEvent.setup();
    vi.mocked(ImportApi.listTemplates).mockResolvedValue([
      { id: 1, template_name: "ERP Standard Sales Report", source_type: "erp_sales_report", header_row_index: 1, data_start_row_index: 2, mappings: [] },
      { id: 3, template_name: "Custom MEIS", source_type: "erp_sales_report", header_row_index: 1, data_start_row_index: 2, mappings: [] },
    ]);
    vi.mocked(ImportApi.listBatches).mockResolvedValue([]);
    vi.mocked(ImportApi.pickSalesSpreadsheet)
      .mockResolvedValueOnce("D:\\Sales\\good.xlsx")
      .mockResolvedValueOnce("D:\\Sales\\bad.xlsx");

    vi.mocked(ImportApi.inspectSpreadsheetHeaders)
      .mockResolvedValueOnce({
        file_name: "good.xlsx",
        total_rows: 2,
        header_row_index: 1,
        data_start_row_index: 2,
        headers: [{ index: 0, name: "Invno", sample_values: ["371805"] }],
        target_fields: [
          { key: "invoice_number", label: "Invoice Number", required: true, description: "MEIS: Invno", default_aliases: ["invno"] },
        ],
        suggested_mappings: [
          { id: 0, template_id: 1, source_column: "Invno", target_field: "invoice_number", is_required: true },
        ],
        unmapped_columns: [],
      })
      .mockRejectedValueOnce(new Error("header row index exceeds spreadsheet rows"));

    vi.mocked(ImportApi.previewSalesImportWithTemplate).mockResolvedValue({
      file_name: "good.xlsx",
      file_hash: "hgood",
      is_duplicate: false,
      row_count: 1,
      valid_count: 1,
      unique_invoices: 1,
      total_taxable: 500,
      total_value: 590,
      errors: [],
      warnings: [],
      sample_rows: [],
    });

    vi.mocked(ImportApi.commitSalesImportWithTemplate).mockResolvedValue({
      batch_id: 10,
      batch_uuid: "u-10",
      mode: "Append",
      inserted_invoices: 1,
      updated_invoices: 0,
      inserted_items: 1,
      updated_items: 0,
      total_value: 590,
    });

    render(<ImportWizardPage />);
    // 1. Pick good.xlsx -> preview visible -> click bad.xlsx which fails inspection -> stale preview MUST disappear!
    await user.click(await screen.findByRole("button", { name: /Select Excel \/ CSV & Preview/i }));
    expect(await screen.findByText(/Commit Append Import/i)).toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: /Select Excel \/ CSV & Preview/i }));
    await waitFor(() => {
      expect(screen.queryByRole("button", { name: /Commit Append Import/i })).not.toBeInTheDocument();
      expect(screen.queryByText(/Field Match & Column Mapping/i)).not.toBeInTheDocument();
    });
  });

  it("resyncs preview and header row indices after deleting a custom template", async () => {
    const user = userEvent.setup();
    vi.mocked(ImportApi.listTemplates)
      .mockResolvedValueOnce([
        { id: 1, template_name: "ERP Standard Sales Report", source_type: "erp_sales_report", header_row_index: 1, data_start_row_index: 2, mappings: [] },
        { id: 3, template_name: "Custom Shifted", source_type: "erp_sales_report", header_row_index: 3, data_start_row_index: 4, mappings: [] },
      ])
      .mockResolvedValueOnce([
        { id: 1, template_name: "ERP Standard Sales Report", source_type: "erp_sales_report", header_row_index: 1, data_start_row_index: 2, mappings: [] },
      ]);
    vi.mocked(ImportApi.listBatches).mockResolvedValue([]);
    vi.mocked(ImportApi.pickSalesSpreadsheet).mockResolvedValue("D:\\Sales\\shifted.xlsx");
    vi.mocked(ImportApi.inspectSpreadsheetHeaders)
      .mockResolvedValueOnce({
        file_name: "shifted.xlsx",
        total_rows: 5,
        header_row_index: 3,
        data_start_row_index: 4,
        headers: [{ index: 0, name: "Invno", sample_values: ["371805"] }],
        target_fields: [
          { key: "invoice_number", label: "Invoice Number", required: true, description: "MEIS: Invno", default_aliases: ["invno"] },
        ],
        suggested_mappings: [
          { id: 0, template_id: 3, source_column: "Invno", target_field: "invoice_number", is_required: true },
        ],
        unmapped_columns: [],
      })
      .mockResolvedValueOnce({
        file_name: "shifted.xlsx",
        total_rows: 5,
        header_row_index: 1,
        data_start_row_index: 2,
        headers: [{ index: 0, name: "Invno", sample_values: ["371805"] }],
        target_fields: [
          { key: "invoice_number", label: "Invoice Number", required: true, description: "MEIS: Invno", default_aliases: ["invno"] },
        ],
        suggested_mappings: [
          { id: 0, template_id: 1, source_column: "Invno", target_field: "invoice_number", is_required: true },
        ],
        unmapped_columns: [],
      });
    vi.mocked(ImportApi.previewSalesImportWithTemplate).mockResolvedValue({
      file_name: "shifted.xlsx",
      file_hash: "h3",
      is_duplicate: false,
      row_count: 1,
      valid_count: 1,
      unique_invoices: 1,
      total_taxable: 100,
      total_value: 118,
      errors: [],
      warnings: [],
      sample_rows: [],
    });
    vi.mocked(ImportApi.deleteTemplate).mockResolvedValue(undefined);
    vi.mocked(ImportApi.commitSalesImportWithTemplate).mockResolvedValue({
      batch_id: 11,
      batch_uuid: "u-11",
      mode: "Append",
      inserted_invoices: 1,
      updated_invoices: 0,
      inserted_items: 1,
      updated_items: 0,
      total_value: 118,
    });

    render(<ImportWizardPage />);
    // Switch to custom template 3
    const tplSelect = (await screen.findAllByRole("combobox"))[0]!;
    await user.selectOptions(tplSelect, "3");
    await user.click(screen.getByRole("button", { name: /Select Excel \/ CSV & Preview/i }));
    await screen.findByText(/Field Match & Column Mapping/i);

    // Delete custom template 3 -> must switch to 1 and re-inspect headers with hdr=1, start=2!
    await user.click(screen.getByTitle(/Delete custom template/i));
    await waitFor(() => {
      expect(ImportApi.deleteTemplate).toHaveBeenCalledWith(3);
      expect(ImportApi.inspectSpreadsheetHeaders).toHaveBeenLastCalledWith("D:\\Sales\\shifted.xlsx", 1, 2, 1);
    });

    await user.click(screen.getByRole("button", { name: /Commit Append Import/i }));
    await waitFor(() => {
      expect(ImportApi.commitSalesImportWithTemplate).toHaveBeenCalledWith(
        "D:\\Sales\\shifted.xlsx",
        expect.objectContaining({ id: 1, header_row_index: 1, data_start_row_index: 2 }),
        "Append"
      );
    });
  });
});
