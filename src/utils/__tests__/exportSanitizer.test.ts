import { describe, it, expect, vi, beforeEach } from "vitest";
import { generateCSVContent } from "../../components/OutwardRegisters/utils/csvUtils";
import { ReportExportService } from "../../services/reportExportService";
import { TableExportService } from "../../components/Table/services/tableExportService";
import { ExportService } from "../../components/OutwardRegisters/services/exportService";

describe("Export CSV & HTML Print Sanitization", () => {
  beforeEach(() => {
    vi.restoreAllMocks();
  });

  it("neutralizes CSV formula prefixes and escapes quotes in csvUtils", () => {
    const csv = generateCSVContent([
      {
        invoice_number: "=CMD|'/C calc'!A0",
        invoice_date: "2026-04-01",
        customer_code: "+C01",
        customer_name: 'Acme "Best" Motors',
        total_taxable: 100,
        total_tax: 18,
        total_value: 118,
        status: "@Verified",
      } as any,
    ]);

    expect(csv).toContain(`"'=CMD|'/C calc'!A0"`);
    expect(csv).toContain(`"'+C01"`);
    expect(csv).toContain(`"Acme ""Best"" Motors"`);
    expect(csv).toContain(`"'@Verified"`);
  });

  it("neutralizes CSV formula prefixes in ReportExportService.buildCsvContent", () => {
    const csv = ReportExportService.buildCsvContent(
      "Test Report",
      null,
      [{ header: "Name", accessor: (r: { name: string }) => r.name }],
      [{ name: "=HYPERLINK(\"http://evil\")" }, { name: "-1+1" }],
      "Acme <Company>",
    );

    expect(csv).toContain(`"'=HYPERLINK(""http://evil"")"`);
    expect(csv).toContain(`"'-1+1"`);
  });

  it("escapes HTML in ReportExportService.printReport", () => {
    const writes: string[] = [];
    vi.spyOn(window, "open").mockReturnValue({
      document: {
        open: vi.fn(),
        write: (html: string) => writes.push(html),
        close: vi.fn(),
      },
    } as any);

    ReportExportService.printReport(
      "<script>alert(1)</script>",
      null,
      [{ header: "<th-xss>", accessor: (r: { val: string }) => r.val }],
      [{ val: "<img src=x onerror=alert(2)>" }],
      "<Corp & Co>",
    );

    expect(writes).toHaveLength(1);
    const html = writes[0];
    expect(html).not.toContain("<script>alert(1)</script>");
    expect(html).not.toContain("<img src=x onerror=alert(2)>");
    expect(html).not.toContain("<th-xss>");
    expect(html).toContain("&lt;script&gt;alert(1)&lt;/script&gt;");
    expect(html).toContain("&lt;img src=x onerror=alert(2)&gt;");
    expect(html).toContain("&lt;Corp &amp; Co&gt;");
  });

  it("escapes HTML in TableExportService.printView", () => {
    const writes: string[] = [];
    vi.spyOn(window, "open").mockReturnValue({
      document: {
        open: vi.fn(),
        write: (html: string) => writes.push(html),
        close: vi.fn(),
      },
      focus: vi.fn(),
      print: vi.fn(),
    } as any);

    TableExportService.printView({
      filename: "<xss-title>",
      columns: [{ id: "name", title: "<b>Col</b>" } as any],
      data: [{ name: "<svg onload=alert(1)>" }],
    });

    expect(writes).toHaveLength(1);
    expect(writes[0]).not.toContain("<svg onload=alert(1)>");
    expect(writes[0]).toContain("&lt;svg onload=alert(1)&gt;");
    expect(writes[0]).toContain("&lt;xss-title&gt;");
  });

  it("escapes HTML in OutwardRegisters ExportService.exportPrint", () => {
    const writes: string[] = [];
    vi.spyOn(window, "open").mockReturnValue({
      document: {
        write: (html: string) => writes.push(html),
        close: vi.fn(),
      },
    } as any);

    ExportService.exportPrint(
      [
        {
          invoice_number: "<script>bad</script>",
          invoice_date: "2026-04-01",
          customer_name: "Foo <img src=x onerror=1>",
          customer_code: "C1",
          total_taxable: 100,
          total_tax: 18,
          total_value: 118,
          status: "Verified",
        } as any,
      ],
      {
        searchQuery: "<b onmouseover=1>",
        statusFilter: "ALL",
        customerFilter: "ALL",
        supplierFilter: "ALL",
        dateRange: { from: "", to: "", preset: "all" },
        valueRange: { min: null, max: null },
      },
      "ACME<1>",
    );

    expect(writes).toHaveLength(1);
    expect(writes[0]).not.toContain("<script>bad</script>");
    expect(writes[0]).not.toContain("<img src=x onerror=1>");
    expect(writes[0]).toContain("&lt;script&gt;bad&lt;/script&gt;");
    expect(writes[0]).toContain("ACME&lt;1&gt;");
  });
});
