import { useCallback, useEffect, useState } from "react";
import { toast } from "sonner";
import { BarChart3, ChevronRight, Download, FileSpreadsheet, FileText, Layers } from "lucide-react";
import {
  ExportApi,
  ReportApi,
  type CategoryCustomerBreakdownRow,
  type CategoryReportResult,
  type CategorySalesRow,
  type HsnInvoiceBreakdownRow,
  type HsnItemBreakdownRow,
  type HsnReportResult,
  type TallyExportRow,
} from "@/lib/ipc";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";

const INR = new Intl.NumberFormat("en-IN", { minimumFractionDigits: 2, maximumFractionDigits: 2 });

type ReportTab = "exports" | "category" | "hsn";

export function ReportsExportsPage() {
  const [tab, setTab] = useState<ReportTab>("exports");
  const [dateFrom, setDateFrom] = useState("2026-04-01");
  const [dateTo, setDateTo] = useState("2027-03-31");

  // --- Exports & Tally state ---
  const [statusFilter, setStatusFilter] = useState("ALL");
  const [splitMode, setSplitMode] = useState<"merge" | "suffix">("merge");
  const [blockUnmapped, setBlockUnmapped] = useState(true);
  const [previewRows, setPreviewRows] = useState<TallyExportRow[]>([]);

  // --- Category Report 3-level state ---
  const [catIncludeCancelled, setCatIncludeCancelled] = useState(false);
  const [catReport, setCatReport] = useState<CategoryReportResult | null>(null);
  const [selectedCat, setSelectedCat] = useState<CategorySalesRow | null>(null);
  const [catCustomers, setCatCustomers] = useState<CategoryCustomerBreakdownRow[]>([]);

  // --- HSN Report 3-level state ---
  const [hsnIncludeCancelled, setHsnIncludeCancelled] = useState(false);
  const [hsnReport, setHsnReport] = useState<HsnReportResult | null>(null);
  const [selectedHsn, setSelectedHsn] = useState<string | null>(null);
  const [hsnItems, setHsnItems] = useState<HsnItemBreakdownRow[]>([]);
  const [selectedPart, setSelectedPart] = useState<string | null>(null);
  const [hsnInvoices, setHsnInvoices] = useState<HsnInvoiceBreakdownRow[]>([]);

  const loadCategory = useCallback(async () => {
    try {
      const res = await ReportApi.getCategoryReport({
        date_from: dateFrom,
        date_to: dateTo,
        include_cancelled: catIncludeCancelled,
        category_ids: [],
        show_empty_categories: false,
      });
      setCatReport(res);
      setSelectedCat(null);
      setCatCustomers([]);
    } catch (err) {
      toast.error(String(err));
    }
  }, [dateFrom, dateTo, catIncludeCancelled]);

  const loadHSN = useCallback(async () => {
    try {
      const res = await ReportApi.getHSNReport({
        date_from: dateFrom,
        date_to: dateTo,
        include_cancelled: hsnIncludeCancelled,
        hsn_codes: [],
        show_empty_hsn: false,
      });
      setHsnReport(res);
      setSelectedHsn(null);
      setHsnItems([]);
      setSelectedPart(null);
      setHsnInvoices([]);
    } catch (err) {
      toast.error(String(err));
    }
  }, [dateFrom, dateTo, hsnIncludeCancelled]);

  useEffect(() => {
    if (tab === "category") void loadCategory();
    if (tab === "hsn") void loadHSN();
  }, [tab, loadCategory, loadHSN]);

  const currentExportOpts = {
    date_from: dateFrom,
    date_to: dateTo,
    status_filter: statusFilter,
    split_mode: splitMode,
    block_unmapped_customers: blockUnmapped,
  };

  const handlePreviewTally = async () => {
    try {
      const rows = await ExportApi.queryTallyRows(currentExportOpts);
      setPreviewRows(rows ?? []);
      toast.success(`Loaded ${(rows ?? []).length} outward register lines`);
    } catch (err) {
      toast.error(String(err));
    }
  };

  const runExport = async (fn: (opts: typeof currentExportOpts) => Promise<{ message: string } | null>) => {
    try {
      const res = await fn(currentExportOpts);
      if (res) toast.success(res.message);
    } catch (err) {
      toast.error(String(err));
    }
  };

  const handleDrillCategory = async (row: CategorySalesRow) => {
    setSelectedCat(row);
    try {
      const custs = await ReportApi.getCategoryCustomerBreakdown(
        {
          date_from: dateFrom,
          date_to: dateTo,
          include_cancelled: catIncludeCancelled,
          category_ids: [],
          show_empty_categories: false,
        },
        row.category_id
      );
      setCatCustomers(custs ?? []);
    } catch (err) {
      toast.error(String(err));
    }
  };

  const handleDrillHsn = async (hsnCode: string) => {
    setSelectedHsn(hsnCode);
    setSelectedPart(null);
    setHsnInvoices([]);
    try {
      const items = await ReportApi.getHSNItemBreakdown(
        { date_from: dateFrom, date_to: dateTo, include_cancelled: hsnIncludeCancelled, hsn_codes: [], show_empty_hsn: false },
        hsnCode
      );
      setHsnItems(items ?? []);
    } catch (err) {
      toast.error(String(err));
    }
  };

  const handleDrillHsnInvoices = async (hsnCode: string, partCode: string) => {
    setSelectedPart(partCode);
    try {
      const invs = await ReportApi.getHSNInvoiceBreakdown(
        { date_from: dateFrom, date_to: dateTo, include_cancelled: hsnIncludeCancelled, hsn_codes: [], show_empty_hsn: false },
        hsnCode,
        partCode
      );
      setHsnInvoices(invs ?? []);
    } catch (err) {
      toast.error(String(err));
    }
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-xl font-bold text-slate-100 flex items-center gap-2">
            <BarChart3 className="w-5 h-5 text-amber-400" />
            Reports & Tally Export Center
          </h1>
          <p className="text-xs text-slate-400 mt-1">
            Dual-mode Tally vouchers (Merge vs Multi-Rate Suffix Split), Standard Excel/CSV/PDF, Category 3-Level & GSTR-1 Table 12 HSN Reports.
          </p>
        </div>

        <div className="flex flex-wrap gap-2">
          <Button variant={tab === "exports" ? "default" : "outline"} size="sm" onClick={() => setTab("exports")} className="gap-1.5">
            <FileSpreadsheet className="w-3.5 h-3.5" /> Exports & Tally
          </Button>
          <Button variant={tab === "category" ? "default" : "outline"} size="sm" onClick={() => setTab("category")} className="gap-1.5">
            <Layers className="w-3.5 h-3.5" /> Category Reports
          </Button>
          <Button variant={tab === "hsn" ? "default" : "outline"} size="sm" onClick={() => setTab("hsn")} className="gap-1.5">
            <FileText className="w-3.5 h-3.5" /> HSN (Table 12)
          </Button>
        </div>
      </div>

      {/* Shared Period Filters */}
      <Card>
        <CardContent className="pt-4 flex flex-wrap items-center gap-3 text-xs">
          <span>Period:</span>
          <Input type="date" aria-label="Report From" value={dateFrom} onChange={(e) => setDateFrom(e.target.value)} className="w-36" />
          <span>to</span>
          <Input type="date" aria-label="Report To" value={dateTo} onChange={(e) => setDateTo(e.target.value)} className="w-36" />
          {tab === "category" && (
            <label className="flex items-center gap-2 cursor-pointer">
              <input type="checkbox" checked={catIncludeCancelled} onChange={(e) => setCatIncludeCancelled(e.target.checked)} />
              Include Cancelled
            </label>
          )}
          {tab === "hsn" && (
            <label className="flex items-center gap-2 cursor-pointer">
              <input type="checkbox" checked={hsnIncludeCancelled} onChange={(e) => setHsnIncludeCancelled(e.target.checked)} />
              Include Cancelled
            </label>
          )}
        </CardContent>
      </Card>

      {/* TAB 1: EXPORTS & TALLY */}
      {tab === "exports" && (
        <div className="space-y-4">
          <Card>
            <CardHeader>
              <CardTitle className="text-base">Export Configuration & Tally Rules</CardTitle>
              <CardDescription>Choose multi-rate voucher behavior and export directly to Excel, CSV, or printable A4 PDF.</CardDescription>
            </CardHeader>
            <CardContent className="space-y-4 text-xs">
              <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
                <div>
                  <label className="block text-slate-400 mb-1">Invoice Status Filter</label>
                  <select
                    aria-label="Export Status Filter"
                    value={statusFilter}
                    onChange={(e) => setStatusFilter(e.target.value)}
                    className="w-full bg-slate-950 border border-slate-700 rounded px-2.5 py-2 text-slate-100"
                  >
                    <option value="ALL">All Active Invoices</option>
                    <option value="Verified">Verified Only</option>
                    <option value="Imported">Imported Only</option>
                    <option value="Posted">Posted Only</option>
                  </select>
                </div>
                <div>
                  <label className="block text-slate-400 mb-1">Tally Multi-Rate Mode</label>
                  <select
                    aria-label="Tally Multi-Rate Mode"
                    value={splitMode}
                    onChange={(e) => setSplitMode(e.target.value as "merge" | "suffix")}
                    className="w-full bg-slate-950 border border-slate-700 rounded px-2.5 py-2 text-slate-100"
                  >
                    <option value="merge">Single Row Merge per Invoice</option>
                    <option value="suffix">Split Suffixes (INV-101, INV-101A, ...)</option>
                  </select>
                </div>
                <div className="flex items-end pb-2">
                  <label className="flex items-center gap-2 cursor-pointer">
                    <input
                      type="checkbox"
                      checked={blockUnmapped}
                      onChange={(e) => setBlockUnmapped(e.target.checked)}
                    />
                    Block Tally export if any customer lacks a Tally Name
                  </label>
                </div>
              </div>

              <div className="flex flex-wrap gap-2">
                <Button variant="outline" onClick={handlePreviewTally}>Preview Register Rows</Button>
                <Button onClick={() => runExport(ExportApi.exportTallyExcel)} className="bg-amber-600 hover:bg-amber-500 text-slate-950 font-semibold gap-1.5">
                  <Download className="w-4 h-4" /> Export Tally Excel
                </Button>
                <Button variant="outline" onClick={() => runExport(ExportApi.exportStandardExcel)}>Export Standard Excel</Button>
                <Button variant="outline" onClick={() => runExport(ExportApi.exportCSV)}>Export CSV</Button>
                <Button variant="outline" onClick={() => runExport(ExportApi.exportPDF)}>Export PDF</Button>
              </div>
            </CardContent>
          </Card>

          {previewRows.length > 0 && (
            <Card>
              <CardHeader><CardTitle className="text-sm">Export Preview ({previewRows.length} rows)</CardTitle></CardHeader>
              <CardContent className="overflow-x-auto">
                <table className="w-full text-xs">
                  <thead>
                    <tr className="border-b border-slate-800 text-slate-400">
                      <th className="py-1.5 text-left">Inv No</th>
                      <th className="py-1.5 text-left">Date</th>
                      <th className="py-1.5 text-left">Customer</th>
                      <th className="py-1.5 text-left">Part</th>
                      <th className="py-1.5 text-right">Taxable</th>
                      <th className="py-1.5 text-right">GST %</th>
                      <th className="py-1.5 text-right">Line Total</th>
                    </tr>
                  </thead>
                  <tbody>
                    {previewRows.slice(0, 25).map((r, i) => (
                      <tr key={i} className="border-b border-slate-800/50">
                        <td className="py-1.5 font-mono">{r.inv_no}</td>
                        <td className="py-1.5">{r.inv_date}</td>
                        <td className="py-1.5">{r.cust_name}</td>
                        <td className="py-1.5 font-mono">{r.part_code}</td>
                        <td className="py-1.5 text-right">₹{INR.format(r.ass_val)}</td>
                        <td className="py-1.5 text-right">{r.percentage}%</td>
                        <td className="py-1.5 text-right font-semibold">₹{INR.format(r.amot)}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </CardContent>
            </Card>
          )}
        </div>
      )}

      {/* TAB 2: CATEGORY REPORT */}
      {tab === "category" && catReport && (
        <div className="space-y-4">
          <div className="flex items-center justify-between">
            <div className="text-xs text-slate-400">
              Largest Category: <strong className="text-amber-300">{catReport.totals.largest_category_name || "—"}</strong> (
              {catReport.totals.largest_category_share}%) • Grand Total: <strong>₹{INR.format(catReport.totals.grand_total_value)}</strong>
            </div>
            <Button
              size="sm"
              variant="outline"
              onClick={async () => {
                const res = await ReportApi.exportCategoryReport(catReport.filter);
                if (res) toast.success(res.message);
              }}
              className="gap-1.5"
            >
              <Download className="w-3.5 h-3.5" /> Export Excel
            </Button>
          </div>

          <Card>
            <CardHeader><CardTitle className="text-sm">Level 1 — Category Matrix (Click row to drill down)</CardTitle></CardHeader>
            <CardContent>
              <table className="w-full text-xs">
                <thead>
                  <tr className="border-b border-slate-800 text-slate-400">
                    <th className="py-2 text-left">Category</th>
                    <th className="py-2 text-right">Customers</th>
                    <th className="py-2 text-right">Invoices</th>
                    <th className="py-2 text-right">Taxable</th>
                    <th className="py-2 text-right">CGST</th>
                    <th className="py-2 text-right">SGST</th>
                    <th className="py-2 text-right">IGST</th>
                    <th className="py-2 text-right">Total Value</th>
                  </tr>
                </thead>
                <tbody>
                  {(catReport.rows ?? []).map((r) => (
                    <tr
                      key={r.category_name}
                      onClick={() => handleDrillCategory(r)}
                      className="border-b border-slate-800/50 cursor-pointer hover:bg-slate-800/40"
                    >
                      <td className="py-2 font-medium flex items-center gap-1 text-amber-300">
                        <ChevronRight className="w-3.5 h-3.5" /> {r.category_name}
                      </td>
                      <td className="py-2 text-right">{r.customer_count}</td>
                      <td className="py-2 text-right">{r.invoice_count}</td>
                      <td className="py-2 text-right">₹{INR.format(r.total_taxable)}</td>
                      <td className="py-2 text-right">₹{INR.format(r.total_cgst)}</td>
                      <td className="py-2 text-right">₹{INR.format(r.total_sgst)}</td>
                      <td className="py-2 text-right">₹{INR.format(r.total_igst)}</td>
                      <td className="py-2 text-right font-semibold">₹{INR.format(r.total_value)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </CardContent>
          </Card>

          {selectedCat && (
            <Card className="border-amber-500/30">
              <CardHeader><CardTitle className="text-sm">Level 2 — Customers in {selectedCat.category_name}</CardTitle></CardHeader>
              <CardContent>
                <table className="w-full text-xs">
                  <thead>
                    <tr className="border-b border-slate-800 text-slate-400">
                      <th className="py-1.5 text-left">Code</th>
                      <th className="py-1.5 text-left">Customer</th>
                      <th className="py-1.5 text-right">Invoices</th>
                      <th className="py-1.5 text-left">Last Date</th>
                      <th className="py-1.5 text-right">Taxable</th>
                      <th className="py-1.5 text-right">GST</th>
                      <th className="py-1.5 text-right">Total Value</th>
                    </tr>
                  </thead>
                  <tbody>
                    {catCustomers.map((c) => (
                      <tr key={c.customer_id} className="border-b border-slate-800/50">
                        <td className="py-1.5 font-mono">{c.customer_code}</td>
                        <td className="py-1.5">{c.report_name}</td>
                        <td className="py-1.5 text-right">{c.invoice_count}</td>
                        <td className="py-1.5">{c.last_invoice_date ?? "—"}</td>
                        <td className="py-1.5 text-right">₹{INR.format(c.total_taxable)}</td>
                        <td className="py-1.5 text-right">₹{INR.format(c.total_gst)}</td>
                        <td className="py-1.5 text-right font-semibold">₹{INR.format(c.total_value)}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </CardContent>
            </Card>
          )}
        </div>
      )}

      {/* TAB 3: HSN REPORT */}
      {tab === "hsn" && hsnReport && (
        <div className="space-y-4">
          <div className="flex items-center justify-between">
            <div className="text-xs text-slate-400">
              Top HSN: <strong className="text-amber-300 font-mono">{hsnReport.totals.top_hsn_code || "—"}</strong> ({hsnReport.totals.top_hsn_share}%) •
              Total Qty: <strong>{hsnReport.totals.total_quantity}</strong> • Total Tax: <strong>₹{INR.format(hsnReport.totals.total_tax)}</strong>
            </div>
            <Button
              size="sm"
              variant="outline"
              onClick={async () => {
                const res = await ReportApi.exportHSNReport(hsnReport.filter);
                if (res) toast.success(res.message);
              }}
              className="gap-1.5"
            >
              <Download className="w-3.5 h-3.5" /> Export GSTR-1 Table 12
            </Button>
          </div>

          <Card>
            <CardHeader><CardTitle className="text-sm">Level 1 — HSN / UQC / Rate Summary (Click HSN to inspect Parts)</CardTitle></CardHeader>
            <CardContent>
              <table className="w-full text-xs">
                <thead>
                  <tr className="border-b border-slate-800 text-slate-400">
                    <th className="py-2 text-left">HSN Code</th>
                    <th className="py-2 text-left">UQC</th>
                    <th className="py-2 text-right">Rate %</th>
                    <th className="py-2 text-right">Qty</th>
                    <th className="py-2 text-right">Taxable</th>
                    <th className="py-2 text-right">CGST</th>
                    <th className="py-2 text-right">SGST</th>
                    <th className="py-2 text-right">IGST</th>
                    <th className="py-2 text-right">Total</th>
                  </tr>
                </thead>
                <tbody>
                  {(hsnReport.rows ?? []).map((r, i) => (
                    <tr
                      key={`${r.hsn_code}-${r.uqc}-${r.gst_rate}-${i}`}
                      onClick={() => handleDrillHsn(r.hsn_code)}
                      className="border-b border-slate-800/50 cursor-pointer hover:bg-slate-800/40"
                    >
                      <td className="py-2 font-mono text-amber-300 font-medium">{r.hsn_code}</td>
                      <td className="py-2 font-mono">{r.uqc}</td>
                      <td className="py-2 text-right">{r.gst_rate}%</td>
                      <td className="py-2 text-right">{r.total_quantity}</td>
                      <td className="py-2 text-right">₹{INR.format(r.total_taxable)}</td>
                      <td className="py-2 text-right">₹{INR.format(r.total_cgst)}</td>
                      <td className="py-2 text-right">₹{INR.format(r.total_sgst)}</td>
                      <td className="py-2 text-right">₹{INR.format(r.total_igst)}</td>
                      <td className="py-2 text-right font-semibold">₹{INR.format(r.total_value)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </CardContent>
          </Card>

          {selectedHsn && (
            <Card className="border-amber-500/30">
              <CardHeader><CardTitle className="text-sm">Level 2 — Parts under HSN {selectedHsn} (Click part for Invoice lines)</CardTitle></CardHeader>
              <CardContent>
                <table className="w-full text-xs">
                  <thead>
                    <tr className="border-b border-slate-800 text-slate-400">
                      <th className="py-1.5 text-left">Part Code</th>
                      <th className="py-1.5 text-left">Description</th>
                      <th className="py-1.5 text-right">Qty</th>
                      <th className="py-1.5 text-right">Avg Rate</th>
                      <th className="py-1.5 text-right">Taxable</th>
                      <th className="py-1.5 text-right">Total</th>
                    </tr>
                  </thead>
                  <tbody>
                    {hsnItems.map((it) => (
                      <tr
                        key={it.part_code}
                        onClick={() => handleDrillHsnInvoices(selectedHsn, it.part_code)}
                        className="border-b border-slate-800/50 cursor-pointer hover:bg-slate-800/40"
                      >
                        <td className="py-1.5 font-mono text-amber-300">{it.part_code}</td>
                        <td className="py-1.5">{it.part_name}</td>
                        <td className="py-1.5 text-right">{it.total_quantity}</td>
                        <td className="py-1.5 text-right">₹{INR.format(it.avg_rate)}</td>
                        <td className="py-1.5 text-right">₹{INR.format(it.total_taxable)}</td>
                        <td className="py-1.5 text-right font-semibold">₹{INR.format(it.total_value)}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </CardContent>
            </Card>
          )}

          {selectedPart && (
            <Card className="border-sky-500/30">
              <CardHeader><CardTitle className="text-sm">Level 3 — Invoice Lines for {selectedHsn} / {selectedPart}</CardTitle></CardHeader>
              <CardContent>
                <table className="w-full text-xs">
                  <thead>
                    <tr className="border-b border-slate-800 text-slate-400">
                      <th className="py-1.5 text-left">Invoice #</th>
                      <th className="py-1.5 text-left">Date</th>
                      <th className="py-1.5 text-left">Customer</th>
                      <th className="py-1.5 text-right">Qty</th>
                      <th className="py-1.5 text-right">Rate</th>
                      <th className="py-1.5 text-right">Total</th>
                    </tr>
                  </thead>
                  <tbody>
                    {hsnInvoices.map((inv, idx) => (
                      <tr key={idx} className="border-b border-slate-800/50">
                        <td className="py-1.5 font-mono">{inv.invoice_number}</td>
                        <td className="py-1.5">{inv.invoice_date}</td>
                        <td className="py-1.5">{inv.customer_name}</td>
                        <td className="py-1.5 text-right">{inv.quantity}</td>
                        <td className="py-1.5 text-right">₹{INR.format(inv.rate_pre_unit)}</td>
                        <td className="py-1.5 text-right font-semibold">₹{INR.format(inv.total_value)}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </CardContent>
            </Card>
          )}
        </div>
      )}
    </div>
  );
}
