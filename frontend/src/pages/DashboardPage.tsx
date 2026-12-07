import { useCallback, useEffect, useState } from "react";
import { toast } from "sonner";
import { Bar, BarChart, CartesianGrid, Legend, ResponsiveContainer, Tooltip, XAxis, YAxis } from "recharts";
import { Activity, LayoutDashboard, RefreshCw, SlidersHorizontal, TrendingUp } from "lucide-react";
import { DashboardApi, type DashboardMetrics, type FinancialYearRow } from "@/lib/ipc";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";

const INR = new Intl.NumberFormat("en-IN", { minimumFractionDigits: 2, maximumFractionDigits: 2 });

export function DashboardPage() {
  const [fys, setFys] = useState<FinancialYearRow[]>([]);
  const [dateFrom, setDateFrom] = useState("");
  const [dateTo, setDateTo] = useState("");
  const [metrics, setMetrics] = useState<DashboardMetrics | null>(null);
  const [loading, setLoading] = useState(false);

  // Dashboard card customization toggles
  const [showCustomize, setShowCustomize] = useState(false);
  const [visibleCards, setVisibleCards] = useState({
    kpis: true,
    monthlyChart: true,
    gstSummary: true,
    rankings: true,
    activity: true,
  });

  const loadMetrics = useCallback(async (from: string, to: string) => {
    setLoading(true);
    try {
      const m = await DashboardApi.getMetrics(from, to);
      setMetrics(m);
      if (!from && m.period_from) setDateFrom(m.period_from);
      if (!to && m.period_to) setDateTo(m.period_to);
    } catch (err) {
      toast.error(String(err));
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    DashboardApi.getFinancialYears()
      .then((list) => {
        setFys(list ?? []);
        const active = (list ?? []).find((f) => f.is_active) ?? list?.[0];
        if (active) {
          setDateFrom(active.start_date);
          setDateTo(active.end_date);
          return loadMetrics(active.start_date, active.end_date);
        }
        return loadMetrics("", "");
      })
      .catch((err) => toast.error(String(err)));
  }, [loadMetrics]);

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-xl font-bold text-slate-100 flex items-center gap-2">
            <LayoutDashboard className="w-5 h-5 text-amber-400" />
            Executive Sales & GST Dashboard
          </h1>
          <p className="text-xs text-slate-400 mt-1">
            Real-time outward turnover, YoY growth, GST liability slabs, customer/supplier/part rankings, and audit telemetry.
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-2 text-xs">
          {fys.length > 0 && (
            <select
              aria-label="Financial Year"
              onChange={(e) => {
                const picked = fys.find((f) => f.fy_label === e.target.value);
                if (picked) {
                  setDateFrom(picked.start_date);
                  setDateTo(picked.end_date);
                  void loadMetrics(picked.start_date, picked.end_date);
                }
              }}
              className="bg-slate-950 border border-slate-700 rounded px-2.5 py-1.5 text-slate-100"
            >
              {fys.map((fy) => (
                <option key={fy.fy_label} value={fy.fy_label}>
                  {fy.fy_label}
                </option>
              ))}
            </select>
          )}
          <Input type="date" aria-label="Dashboard From" value={dateFrom} onChange={(e) => setDateFrom(e.target.value)} className="w-36" />
          <Input type="date" aria-label="Dashboard To" value={dateTo} onChange={(e) => setDateTo(e.target.value)} className="w-36" />
          <Button size="sm" variant="outline" onClick={() => loadMetrics(dateFrom, dateTo)} disabled={loading} className="gap-1">
            <RefreshCw className="w-3.5 h-3.5" /> Apply
          </Button>
          <Button size="sm" variant="outline" onClick={() => setShowCustomize(!showCustomize)} className="gap-1">
            <SlidersHorizontal className="w-3.5 h-3.5" /> Customize
          </Button>
        </div>
      </div>

      {showCustomize && (
        <Card>
          <CardContent className="pt-4 flex flex-wrap gap-4 text-xs">
            {(
              [
                ["kpis", "Financial KPI Cards"],
                ["monthlyChart", "Monthly Sales Chart"],
                ["gstSummary", "GST Rate & Tax Summary"],
                ["rankings", "Top Customer / Supplier / Part Rankings"],
                ["activity", "Audit Activity Feed"],
              ] as const
            ).map(([key, lbl]) => (
              <label key={key} className="flex items-center gap-2 cursor-pointer text-slate-200">
                <input
                  type="checkbox"
                  checked={visibleCards[key]}
                  onChange={(e) => setVisibleCards({ ...visibleCards, [key]: e.target.checked })}
                />
                {lbl}
              </label>
            ))}
          </CardContent>
        </Card>
      )}

      {visibleCards.kpis && metrics && (
        <div className="grid grid-cols-2 lg:grid-cols-4 gap-4">
          <Card>
            <CardHeader className="pb-1">
              <CardDescription>Period Gross Sales ({metrics.active_invoices_count} Invoices)</CardDescription>
              <CardTitle className="text-2xl text-amber-400">₹{INR.format(metrics.ytd_sales)}</CardTitle>
            </CardHeader>
            <CardContent className="text-xs text-slate-400 flex items-center gap-1">
              <TrendingUp className="w-3.5 h-3.5 text-emerald-400" />
              YoY Growth: {metrics.comparative_growth_percent >= 0 ? "+" : ""}
              {metrics.comparative_growth_percent}%
            </CardContent>
          </Card>

          <Card>
            <CardHeader className="pb-1">
              <CardDescription>MTD / Today Sales</CardDescription>
              <CardTitle className="text-2xl">₹{INR.format(metrics.mtd_sales)}</CardTitle>
            </CardHeader>
            <CardContent className="text-xs text-slate-400">Today: ₹{INR.format(metrics.today_sales)}</CardContent>
          </Card>

          <Card>
            <CardHeader className="pb-1">
              <CardDescription>Taxable / Output GST Payable</CardDescription>
              <CardTitle className="text-2xl">₹{INR.format(metrics.gst_payable_summary.total_taxable)}</CardTitle>
            </CardHeader>
            <CardContent className="text-xs text-slate-400">
              CGST ₹{INR.format(metrics.gst_payable_summary.total_cgst)} • SGST ₹{INR.format(metrics.gst_payable_summary.total_sgst)} • IGST ₹
              {INR.format(metrics.gst_payable_summary.total_igst)}
            </CardContent>
          </Card>

          <Card>
            <CardHeader className="pb-1">
              <CardDescription>Workflow Exceptions</CardDescription>
              <CardTitle className="text-2xl">
                {metrics.pending_credit_notes_count + metrics.pending_debit_notes_count} Pending Notes
              </CardTitle>
            </CardHeader>
            <CardContent className="text-xs text-slate-400">
              CN: {metrics.pending_credit_notes_count} • CDN: {metrics.pending_debit_notes_count} • Cancelled Inv: {metrics.cancelled_invoices_count}
            </CardContent>
          </Card>
        </div>
      )}

      {visibleCards.monthlyChart && metrics && (
        <div className="grid grid-cols-1 lg:grid-cols-3 gap-4">
          <Card className="lg:col-span-2">
            <CardHeader>
              <CardTitle className="text-base">Monthly Outward Sales Trend</CardTitle>
              <CardDescription>Taxable Value vs Gross Invoice Value</CardDescription>
            </CardHeader>
            <CardContent className="h-72">
              {(metrics.monthly_series ?? []).length === 0 ? (
                <div className="h-full flex items-center justify-center text-xs text-slate-500">No monthly invoice data in selected period.</div>
              ) : (
                <ResponsiveContainer width="100%" height="100%">
                  <BarChart data={metrics.monthly_series ?? []}>
                    <CartesianGrid strokeDasharray="3 3" stroke="#334155" />
                    <XAxis dataKey="month_label" stroke="#94a3b8" fontSize={11} />
                    <YAxis stroke="#94a3b8" fontSize={11} />
                    <Tooltip contentStyle={{ backgroundColor: "#0f172a", borderColor: "#334155", fontSize: "12px" }} />
                    <Legend wrapperStyle={{ fontSize: "12px" }} />
                    <Bar dataKey="total_taxable" name="Taxable (₹)" fill="#f59e0b" radius={[4, 4, 0, 0]} />
                    <Bar dataKey="total_value" name="Gross Total (₹)" fill="#38bdf8" radius={[4, 4, 0, 0]} />
                  </BarChart>
                </ResponsiveContainer>
              )}
            </CardContent>
          </Card>

          {visibleCards.gstSummary && (
            <Card>
              <CardHeader>
                <CardTitle className="text-base">GST Rate Slab Summary</CardTitle>
                <CardDescription>Effective rate distribution</CardDescription>
              </CardHeader>
              <CardContent>
                <table className="w-full text-xs">
                  <thead>
                    <tr className="border-b border-slate-800 text-slate-400">
                      <th className="py-1.5 text-left">Rate</th>
                      <th className="py-1.5 text-right">Taxable</th>
                      <th className="py-1.5 text-right">Tax</th>
                    </tr>
                  </thead>
                  <tbody>
                    {(metrics.gst_rate_summary ?? []).map((g) => (
                      <tr key={g.gst_rate} className="border-b border-slate-800/50">
                        <td className="py-1.5 font-mono">{g.gst_rate}% ({g.invoice_count} inv)</td>
                        <td className="py-1.5 text-right">₹{INR.format(g.taxable_amount)}</td>
                        <td className="py-1.5 text-right font-semibold">₹{INR.format(g.total_tax)}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </CardContent>
            </Card>
          )}
        </div>
      )}

      {visibleCards.rankings && metrics && (
        <div className="grid grid-cols-1 lg:grid-cols-3 gap-4">
          <Card>
            <CardHeader><CardTitle className="text-sm">Top Customers</CardTitle></CardHeader>
            <CardContent className="space-y-2 text-xs">
              {(metrics.top_customers ?? []).map((c) => (
                <div key={c.code} className="flex justify-between border-b border-slate-800/50 pb-1">
                  <span>#{c.rank} {c.name}</span>
                  <span className="font-semibold">₹{INR.format(c.total_value)}</span>
                </div>
              ))}
              {(metrics.top_customers ?? []).length === 0 && <div className="text-slate-500">No data.</div>}
            </CardContent>
          </Card>

          <Card>
            <CardHeader><CardTitle className="text-sm">Top Suppliers</CardTitle></CardHeader>
            <CardContent className="space-y-2 text-xs">
              {(metrics.top_suppliers ?? []).map((s) => (
                <div key={s.code} className="flex justify-between border-b border-slate-800/50 pb-1">
                  <span>#{s.rank} {s.name}</span>
                  <span className="font-semibold">₹{INR.format(s.total_value)}</span>
                </div>
              ))}
              {(metrics.top_suppliers ?? []).length === 0 && <div className="text-slate-500">No supplier-linked invoices yet.</div>}
            </CardContent>
          </Card>

          <Card>
            <CardHeader><CardTitle className="text-sm">Top Parts</CardTitle></CardHeader>
            <CardContent className="space-y-2 text-xs">
              {(metrics.top_parts ?? []).slice(0, 10).map((p) => (
                <div key={p.code} className="flex justify-between border-b border-slate-800/50 pb-1">
                  <span className="font-mono">#{p.rank} {p.code} ({p.total_qty} qty)</span>
                  <span className="font-semibold">₹{INR.format(p.total_value)}</span>
                </div>
              ))}
              {(metrics.top_parts ?? []).length === 0 && <div className="text-slate-500">No data.</div>}
            </CardContent>
          </Card>
        </div>
      )}

      {visibleCards.activity && metrics && (
        <Card>
          <CardHeader>
            <CardTitle className="text-sm flex items-center gap-2"><Activity className="w-4 h-4 text-amber-400" /> Recent Audit Activity</CardTitle>
          </CardHeader>
          <CardContent className="space-y-1 text-xs font-mono text-slate-300">
            {(metrics.recent_activity ?? []).map((line, i) => (
              <div key={i} className="py-1 border-b border-slate-800/40">{line}</div>
            ))}
            {(metrics.recent_activity ?? []).length === 0 && <div className="text-slate-500">No activity recorded yet.</div>}
          </CardContent>
        </Card>
      )}
    </div>
  );
}
