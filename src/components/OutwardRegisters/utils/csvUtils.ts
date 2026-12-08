import { InvoiceSummary } from "../../../types";
import { TableFilters } from "../types/register";
import { formatCsvCell } from "../../../utils/exportSanitizer";

export function generateCSVContent(
  invoices: InvoiceSummary[],
  filters?: TableFilters
): string {
  const headers = [
    "Invoice No",
    "Invoice Date",
    "Customer Code",
    "Customer Name",
    "Taxable Value (INR)",
    "Tax Amount (INR)",
    "Total Value (INR)",
    "Status",
  ];

  const metaRows: string[] = [];
  metaRows.push(`"SALES INVOICE REGISTER REPORT"`);
  metaRows.push(`"Generated At:",${formatCsvCell(new Date().toLocaleString("en-IN"))}`);

  if (filters) {
    metaRows.push(`"Status Filter:",${formatCsvCell(filters.statusFilter)}`);
    if (filters.searchQuery) metaRows.push(`"Search Query:",${formatCsvCell(filters.searchQuery)}`);
    if (filters.dateRange.preset !== "all") {
      metaRows.push(`"Date Range:",${formatCsvCell(`${filters.dateRange.from} to ${filters.dateRange.to}`)}`);
    }
  }

  metaRows.push(`""`); // Empty line separator

  const dataRows = invoices.map((inv) => [
    formatCsvCell(inv.invoice_number),
    formatCsvCell(inv.invoice_date),
    formatCsvCell(inv.customer_code),
    formatCsvCell(inv.customer_name),
    formatCsvCell(inv.total_taxable),
    formatCsvCell(inv.total_tax),
    formatCsvCell(inv.total_value),
    formatCsvCell(inv.status),
  ]);

  // Total summary footer
  const totalTaxable = invoices.reduce((acc, i) => acc + i.total_taxable, 0);
  const totalTax = invoices.reduce((acc, i) => acc + i.total_tax, 0);
  const totalVal = invoices.reduce((acc, i) => acc + i.total_value, 0);

  const summaryRow = [
    formatCsvCell(`TOTAL (${invoices.length} Invoices)`),
    `""`,
    `""`,
    `""`,
    formatCsvCell(totalTaxable),
    formatCsvCell(totalTax),
    formatCsvCell(totalVal),
    `""`,
  ];

  const csvLines = [
    ...metaRows,
    headers.map((h) => formatCsvCell(h)).join(","),
    ...dataRows.map((r) => r.join(",")),
    summaryRow.join(","),
  ];

  return csvLines.join("\n");
}

export function downloadCSV(filename: string, content: string) {
  const blob = new Blob([content], { type: "text/csv;charset=utf-8;" });
  const url = URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.setAttribute("href", url);
  link.setAttribute("download", filename);
  document.body.appendChild(link);
  link.click();
  document.body.removeChild(link);
}
