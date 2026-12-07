import { useEffect, useState } from "react";
import { Package, Search, X } from "lucide-react";
import { toast } from "sonner";
import {
  CatalogApi,
  type PartInvoiceHistoryRow,
  type PartSearchResult,
  type SupplierRow,
} from "@/lib/ipc";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";

export function PartSearchPage() {
  const [query, setQuery] = useState("");
  const [supplierId, setSupplierId] = useState<string>("ALL");
  const [dateFrom, setDateFrom] = useState("");
  const [dateTo, setDateTo] = useState("");
  const [parts, setParts] = useState<PartSearchResult[]>([]);
  const [suppliers, setSuppliers] = useState<SupplierRow[]>([]);
  const [selectedPart, setSelectedPart] = useState<PartSearchResult | null>(null);
  const [history, setHistory] = useState<PartInvoiceHistoryRow[]>([]);

  const load = async (q = query, sup = supplierId, df = dateFrom, dt = dateTo) => {
    try {
      const sid = sup === "ALL" ? null : Number(sup);
      const res = await CatalogApi.searchParts(q, sid, df, dt);
      setParts(res || []);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : String(err));
    }
  };

  useEffect(() => {
    CatalogApi.listSuppliers().then((s) => setSuppliers(s || [])).catch(() => {});
  }, []);

  useEffect(() => {
    const t = setTimeout(() => void load(), 200);
    return () => clearTimeout(t);
  }, [query, supplierId, dateFrom, dateTo]);

  const openHistory = async (part: PartSearchResult) => {
    setSelectedPart(part);
    try {
      const rows = await CatalogApi.getPartInvoiceHistory(part.part_code, dateFrom, dateTo);
      setHistory(rows || []);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : String(err));
    }
  };

  return (
    <div className="space-y-5">
      <div>
        <h1 className="text-xl font-bold text-slate-100 flex items-center gap-2">
          <Package className="w-5 h-5 text-amber-400" /> Part Catalog & Price History Search
        </h1>
        <p className="text-xs text-slate-400 mt-0.5">
          Search part codes, descriptions, HSN classifications, GST rates, UOMs, and realized invoice pricing.
        </p>
      </div>

      <Card>
        <CardContent className="flex flex-wrap gap-3 items-end">
          <div className="flex-1 min-w-56 space-y-1">
            <label className="text-xs text-slate-400 font-semibold">Part Code / Description / HSN</label>
            <div className="relative">
              <Search className="w-4 h-4 absolute left-3 top-2.5 text-slate-500" />
              <Input value={query} onChange={(e) => setQuery(e.target.value)} className="pl-9" placeholder="Search parts..." />
            </div>
          </div>
          <div className="w-48 space-y-1">
            <label className="text-xs text-slate-400 font-semibold">Supplier</label>
            <select
              value={supplierId}
              onChange={(e) => setSupplierId(e.target.value)}
              className="w-full h-9 rounded-lg border border-slate-700 bg-slate-900 px-3 text-xs text-slate-100"
            >
              <option value="ALL">All Suppliers</option>
              {suppliers.map((s) => (
                <option key={s.id} value={s.id}>
                  {s.supplier_name}
                </option>
              ))}
            </select>
          </div>
          <div className="space-y-1">
            <label className="text-xs text-slate-400 font-semibold">From</label>
            <Input type="date" value={dateFrom} onChange={(e) => setDateFrom(e.target.value)} />
          </div>
          <div className="space-y-1">
            <label className="text-xs text-slate-400 font-semibold">To</label>
            <Input type="date" value={dateTo} onChange={(e) => setDateTo(e.target.value)} />
          </div>
        </CardContent>
      </Card>

      <Card>
        <CardContent className="p-0 overflow-x-auto">
          <table className="w-full text-left text-xs">
            <thead className="bg-slate-950 text-slate-400 uppercase border-b border-slate-800">
              <tr>
                <th className="p-3">Part Code</th>
                <th className="p-3">Description</th>
                <th className="p-3">HSN</th>
                <th className="p-3">UOM</th>
                <th className="p-3 text-right">GST %</th>
                <th className="p-3 text-right">Invoices</th>
                <th className="p-3 text-right">Total Qty</th>
                <th className="p-3 text-right">Total Sales (₹)</th>
                <th className="p-3 text-right">Last Rate (₹)</th>
                <th className="p-3 text-center">History</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-800/80">
              {parts.length === 0 ? (
                <tr>
                  <td colSpan={10} className="p-8 text-center text-slate-500">
                    No catalog parts found.
                  </td>
                </tr>
              ) : (
                parts.map((p) => (
                  <tr key={p.id} className="hover:bg-slate-800/40">
                    <td className="p-3 font-mono font-bold text-amber-400">{p.part_code}</td>
                    <td className="p-3">{p.part_name}</td>
                    <td className="p-3 font-mono">{p.hsn_code || "-"}</td>
                    <td className="p-3">{p.uom_code}</td>
                    <td className="p-3 text-right font-mono">{p.default_gst_rate}%</td>
                    <td className="p-3 text-right font-mono">{p.invoice_count}</td>
                    <td className="p-3 text-right font-mono">{p.total_quantity_sold.toLocaleString()}</td>
                    <td className="p-3 text-right font-mono text-emerald-400 font-semibold">
                      ₹{p.total_sales_value.toLocaleString("en-IN", { minimumFractionDigits: 2 })}
                    </td>
                    <td className="p-3 text-right font-mono">
                      {p.last_sold_rate != null ? `₹${p.last_sold_rate.toFixed(2)}` : "-"}
                    </td>
                    <td className="p-3 text-center">
                      <Button size="sm" variant="secondary" onClick={() => void openHistory(p)}>
                        Invoices
                      </Button>
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </CardContent>
      </Card>

      {selectedPart && (
        <div className="fixed inset-0 z-50 bg-black/75 flex items-center justify-center p-4">
          <Card className="w-full max-w-4xl max-h-[85vh] flex flex-col">
            <CardHeader className="flex-row items-center justify-between space-y-0">
              <CardTitle>
                Sales History: <span className="font-mono text-amber-400">{selectedPart.part_code}</span> ({selectedPart.part_name})
              </CardTitle>
              <button type="button" onClick={() => setSelectedPart(null)} className="text-slate-400 hover:text-white cursor-pointer">
                <X className="w-5 h-5" />
              </button>
            </CardHeader>
            <CardContent className="p-0 overflow-y-auto">
              <table className="w-full text-left text-xs">
                <thead className="bg-slate-950 text-slate-400 uppercase border-b border-slate-800 sticky top-0">
                  <tr>
                    <th className="p-3">Invoice</th>
                    <th className="p-3">Date</th>
                    <th className="p-3">Customer</th>
                    <th className="p-3 text-right">Qty</th>
                    <th className="p-3 text-right">Rate (₹)</th>
                    <th className="p-3 text-right">Taxable (₹)</th>
                    <th className="p-3 text-right">Total (₹)</th>
                    <th className="p-3">Status</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-slate-800">
                  {history.map((h, i) => (
                    <tr key={`${h.invoice_number}-${i}`} className="hover:bg-slate-800/40">
                      <td className="p-3 font-mono font-bold text-amber-400">{h.invoice_number}</td>
                      <td className="p-3 font-mono">{h.invoice_date}</td>
                      <td className="p-3">{h.customer_name}</td>
                      <td className="p-3 text-right font-mono">{h.quantity}</td>
                      <td className="p-3 text-right font-mono">₹{h.rate_pre_unit.toFixed(2)}</td>
                      <td className="p-3 text-right font-mono">₹{h.assessable_value.toFixed(2)}</td>
                      <td className="p-3 text-right font-mono font-semibold">₹{h.total_value.toFixed(2)}</td>
                      <td className="p-3">{h.status}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </CardContent>
          </Card>
        </div>
      )}
    </div>
  );
}
