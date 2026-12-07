import { useState } from "react";
import { toast } from "sonner";
import { Bar, BarChart, CartesianGrid, Legend, ResponsiveContainer, Tooltip, XAxis, YAxis } from "recharts";
import { CheckSquare, Download, FileCheck2, ShieldAlert, Upload } from "lucide-react";
import {
  AuditApi,
  type AuditReconciliationResult,
  type ProfessionalAuditReport,
  type ReconItem,
  type StatutoryFinding,
} from "@/lib/ipc";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";

const INR = new Intl.NumberFormat("en-IN", { minimumFractionDigits: 2, maximumFractionDigits: 2 });

type AuditTab = "gstr1" | "einvoice" | "ca";

export function ComplianceAuditsPage() {
  const [tab, setTab] = useState<AuditTab>("gstr1");
  const [dateFrom, setDateFrom] = useState("2026-04-01");
  const [dateTo, setDateTo] = useState("2027-03-31");
  const [tolerance, setTolerance] = useState("1.00");

  // GSTR-1 / E-Invoice reconciliation state
  const [gstr1Res, setGstr1Res] = useState<AuditReconciliationResult | null>(null);
  const [einvRes, setEinvRes] = useState<AuditReconciliationResult | null>(null);
  const [reconStatusFilter, setReconStatusFilter] = useState("ALL");

  // Professional CA audit state
  const [samplingMethod, setSamplingMethod] = useState("100_PERCENT");
  const [materiality, setMateriality] = useState("100000");
  const [caReport, setCaReport] = useState<ProfessionalAuditReport | null>(null);
  const [sevFilter, setSevFilter] = useState("ALL");
  const [selectedFinding, setSelectedFinding] = useState<StatutoryFinding | null>(null);

  const runRecon = async (kind: "gstr1" | "einvoice") => {
    const tol = Number(tolerance);
    if (!Number.isFinite(tol) || tol <= 0) {
      toast.error("Tolerance must be a positive amount");
      return;
    }
    try {
      const res =
        kind === "gstr1"
          ? await AuditApi.runGstr1Audit(dateFrom, dateTo, tol)
          : await AuditApi.runEInvoiceAudit(dateFrom, dateTo, tol);
      if (!res) return;
      if (kind === "gstr1") setGstr1Res(res);
      else setEinvRes(res);
      toast.success(`${res.audit_type} Audit finished — Compliance Score: ${res.metrics.compliance_score}%`);
    } catch (err) {
      toast.error(String(err));
    }
  };

  const runCAAudit = async () => {
    try {
      const rep = await AuditApi.runProfessionalAudit(dateFrom, dateTo, samplingMethod, Number(materiality) || 0);
      setCaReport(rep);
      setSelectedFinding(null);
      toast.success(`Statutory Audit completed — ${(rep.findings ?? []).length} finding(s)`);
    } catch (err) {
      toast.error(String(err));
    }
  };

  const activeRecon = tab === "gstr1" ? gstr1Res : tab === "einvoice" ? einvRes : null;
  const filteredReconItems: ReconItem[] = (activeRecon?.items ?? []).filter(
    (it) => reconStatusFilter === "ALL" || it.status === reconStatusFilter
  );

  const filteredFindings: StatutoryFinding[] = (caReport?.findings ?? []).filter(
    (f) => sevFilter === "ALL" || f.severity === sevFilter
  );

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-xl font-bold text-slate-100 flex items-center gap-2">
            <ShieldAlert className="w-5 h-5 text-amber-400" />
            GST & Statutory CA Compliance Audits
          </h1>
          <p className="text-xs text-slate-400 mt-1">
            Books vs GSTR-1 reconciliation, IRP 64-char IRN verification, CGST Sec 31/77/Rule 46/138 checks & Benford's Law analytics.
          </p>
        </div>

        <div className="flex flex-wrap gap-2">
          <Button variant={tab === "gstr1" ? "default" : "outline"} size="sm" onClick={() => { setTab("gstr1"); setReconStatusFilter("ALL"); }} className="gap-1.5">
            <FileCheck2 className="w-3.5 h-3.5" /> GSTR-1 Audit
          </Button>
          <Button variant={tab === "einvoice" ? "default" : "outline"} size="sm" onClick={() => { setTab("einvoice"); setReconStatusFilter("ALL"); }} className="gap-1.5">
            <FileCheck2 className="w-3.5 h-3.5" /> E-Invoice Audit
          </Button>
          <Button variant={tab === "ca" ? "default" : "outline"} size="sm" onClick={() => setTab("ca")} className="gap-1.5">
            <CheckSquare className="w-3.5 h-3.5" /> Professional CA Audit
          </Button>
        </div>
      </div>

      {/* Period & Controls Bar */}
      <Card>
        <CardContent className="pt-4 flex flex-wrap items-center gap-3 text-xs">
          <span>Period:</span>
          <Input type="date" aria-label="Audit From" value={dateFrom} onChange={(e) => setDateFrom(e.target.value)} className="w-36" />
          <span>to</span>
          <Input type="date" aria-label="Audit To" value={dateTo} onChange={(e) => setDateTo(e.target.value)} className="w-36" />

          {tab !== "ca" ? (
            <>
              <span>Tolerance (±₹):</span>
              <Input type="number" step="0.50" aria-label="Tolerance INR" value={tolerance} onChange={(e) => setTolerance(e.target.value)} className="w-24" />
              <Button size="sm" onClick={() => runRecon(tab)} className="gap-1.5 bg-amber-600 hover:bg-amber-500 text-slate-950 font-semibold">
                <Upload className="w-3.5 h-3.5" />
                {tab === "gstr1" ? "Upload GSTR-1 JSON/CSV & Reconcile" : "Upload IRP E-Invoice JSON/CSV & Reconcile"}
              </Button>
            </>
          ) : (
            <>
              <select
                aria-label="Audit Sampling Method"
                value={samplingMethod}
                onChange={(e) => setSamplingMethod(e.target.value)}
                className="bg-slate-950 border border-slate-700 rounded px-2.5 py-1.5 text-slate-100"
              >
                <option value="100_PERCENT">100% Population Audit</option>
                <option value="MATERIALITY_THRESHOLD">Materiality Threshold</option>
                <option value="HIGH_RISK_ONLY">High-Risk & Voided Only</option>
              </select>
              {samplingMethod === "MATERIALITY_THRESHOLD" && (
                <Input type="number" value={materiality} onChange={(e) => setMateriality(e.target.value)} className="w-28" placeholder="Min INR" />
              )}
              <Button size="sm" onClick={runCAAudit} className="gap-1.5 bg-amber-600 hover:bg-amber-500 text-slate-950 font-semibold">
                Run Statutory Audit
              </Button>
            </>
          )}
        </CardContent>
      </Card>

      {/* GSTR-1 / E-INVOICE RECONCILIATION RESULTS */}
      {activeRecon && (
        <div className="space-y-4">
          <div className="grid grid-cols-2 md:grid-cols-6 gap-3">
            <Card><CardHeader className="pb-1"><CardDescription>Compliance</CardDescription><CardTitle className="text-xl text-emerald-400">{activeRecon.metrics.compliance_score}%</CardTitle></CardHeader></Card>
            <Card><CardHeader className="pb-1"><CardDescription>Matched</CardDescription><CardTitle className="text-xl">{activeRecon.metrics.matched_count}</CardTitle></CardHeader></Card>
            <Card><CardHeader className="pb-1"><CardDescription>Mismatches</CardDescription><CardTitle className="text-xl text-amber-400">{activeRecon.metrics.mismatch_count}</CardTitle></CardHeader></Card>
            <Card><CardHeader className="pb-1"><CardDescription>Books Only</CardDescription><CardTitle className="text-xl text-rose-400">{activeRecon.metrics.books_only_count}</CardTitle></CardHeader></Card>
            <Card><CardHeader className="pb-1"><CardDescription>Portal Only</CardDescription><CardTitle className="text-xl text-purple-400">{activeRecon.metrics.portal_only_count}</CardTitle></CardHeader></Card>
            <Card><CardHeader className="pb-1"><CardDescription>Net Variance</CardDescription><CardTitle className="text-xl">₹{INR.format(activeRecon.metrics.net_variance)}</CardTitle></CardHeader></Card>
          </div>

          <Card>
            <CardHeader className="flex flex-col sm:flex-row sm:items-center justify-between gap-2">
              <div className="flex items-center gap-2 text-xs">
                <span>Filter Status:</span>
                <select
                  value={reconStatusFilter}
                  onChange={(e) => setReconStatusFilter(e.target.value)}
                  className="bg-slate-950 border border-slate-700 rounded px-2 py-1"
                >
                  <option value="ALL">All ({(activeRecon.items ?? []).length})</option>
                  {Array.from(new Set((activeRecon.items ?? []).map((i) => i.status))).map((st) => (
                    <option key={st} value={st}>{st}</option>
                  ))}
                </select>
              </div>
              <Button
                size="sm"
                variant="outline"
                onClick={async () => {
                  const p = await AuditApi.exportReconCSV(activeRecon);
                  if (p) toast.success(`Saved reconciliation report: ${p}`);
                }}
                className="gap-1.5"
              >
                <Download className="w-3.5 h-3.5" /> Export Exception CSV
              </Button>
            </CardHeader>
            <CardContent className="overflow-x-auto">
              <table className="w-full text-xs">
                <thead>
                  <tr className="border-b border-slate-800 text-slate-400">
                    <th className="py-2 text-left">Invoice Key</th>
                    <th className="py-2 text-left">Status</th>
                    <th className="py-2 text-right">Books Taxable</th>
                    <th className="py-2 text-right">Portal Taxable</th>
                    <th className="py-2 text-right">Diff Tax</th>
                    <th className="py-2 text-left">Diagnosis</th>
                  </tr>
                </thead>
                <tbody>
                  {filteredReconItems.map((it) => (
                    <tr key={it.key} className="border-b border-slate-800/50">
                      <td className="py-2 font-mono">{it.books?.invoice_number ?? it.portal?.invoice_number ?? it.key}</td>
                      <td className="py-2">
                        <span className="px-2 py-0.5 rounded bg-slate-800">{it.status_label}</span>
                      </td>
                      <td className="py-2 text-right">{it.books ? `₹${INR.format(it.books.taxable_value)}` : "—"}</td>
                      <td className="py-2 text-right">{it.portal ? `₹${INR.format(it.portal.taxable_value)}` : "—"}</td>
                      <td className="py-2 text-right font-mono">₹{INR.format(it.diff_total_tax)}</td>
                      <td className="py-2 text-slate-300">{it.diagnosis}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </CardContent>
          </Card>
        </div>
      )}

      {/* PROFESSIONAL CA STATUTORY AUDIT RESULTS */}
      {tab === "ca" && caReport && (
        <div className="space-y-4">
          <div className="grid grid-cols-2 md:grid-cols-6 gap-3">
            <Card><CardHeader className="pb-1"><CardDescription>Risk Score</CardDescription><CardTitle className="text-xl text-amber-400">{caReport.metrics.risk_score}/100</CardTitle></CardHeader></Card>
            <Card><CardHeader className="pb-1"><CardDescription>Critical</CardDescription><CardTitle className="text-xl text-rose-400">{caReport.metrics.critical_count}</CardTitle></CardHeader></Card>
            <Card><CardHeader className="pb-1"><CardDescription>High</CardDescription><CardTitle className="text-xl text-orange-400">{caReport.metrics.high_count}</CardTitle></CardHeader></Card>
            <Card><CardHeader className="pb-1"><CardDescription>Medium</CardDescription><CardTitle className="text-xl text-yellow-400">{caReport.metrics.medium_count}</CardTitle></CardHeader></Card>
            <Card><CardHeader className="pb-1"><CardDescription>Benford MAD</CardDescription><CardTitle className="text-xl">{caReport.metrics.benford_mad}</CardTitle></CardHeader></Card>
            <Card><CardHeader className="pb-1"><CardDescription>Conformity</CardDescription><CardTitle className="text-sm pt-1 font-mono">{caReport.metrics.benford_conformity}</CardTitle></CardHeader></Card>
          </div>

          <div className="grid grid-cols-1 lg:grid-cols-3 gap-4">
            <Card>
              <CardHeader>
                <CardTitle className="text-sm">Benford's Law First-Digit Analysis</CardTitle>
                <CardDescription>Observed % vs Theoretical Log10(1 + 1/d)</CardDescription>
              </CardHeader>
              <CardContent className="h-64">
                <ResponsiveContainer width="100%" height="100%">
                  <BarChart data={caReport.benford_stats}>
                    <CartesianGrid strokeDasharray="3 3" stroke="#334155" />
                    <XAxis dataKey="digit" stroke="#94a3b8" fontSize={11} />
                    <YAxis stroke="#94a3b8" fontSize={11} />
                    <Tooltip contentStyle={{ backgroundColor: "#0f172a", borderColor: "#334155", fontSize: "12px" }} />
                    <Legend wrapperStyle={{ fontSize: "11px" }} />
                    <Bar dataKey="observed_percent" name="Observed %" fill="#f59e0b" />
                    <Bar dataKey="expected_percent" name="Expected %" fill="#64748b" />
                  </BarChart>
                </ResponsiveContainer>
              </CardContent>
            </Card>

            <Card className="lg:col-span-2">
              <CardHeader className="flex flex-col sm:flex-row sm:items-center justify-between gap-2">
                <div>
                  <CardTitle className="text-sm">Statutory Exception Working Papers ({filteredFindings.length})</CardTitle>
                  <CardDescription>Click a finding to inspect CGST/SA statutory citation & recommendation.</CardDescription>
                </div>
                <div className="flex gap-2">
                  <select
                    value={sevFilter}
                    onChange={(e) => setSevFilter(e.target.value)}
                    className="bg-slate-950 border border-slate-700 rounded px-2 py-1 text-xs"
                  >
                    {["ALL", "CRITICAL", "HIGH", "MEDIUM", "LOW"].map((s) => (
                      <option key={s} value={s}>{s}</option>
                    ))}
                  </select>
                  <Button
                    size="sm"
                    variant="outline"
                    onClick={async () => {
                      const p = await AuditApi.exportFindingsCSV(filteredFindings);
                      if (p) toast.success(`Saved findings CSV: ${p}`);
                    }}
                    className="gap-1"
                  >
                    <Download className="w-3.5 h-3.5" /> CSV
                  </Button>
                </div>
              </CardHeader>
              <CardContent className="max-h-72 overflow-y-auto">
                <table className="w-full text-xs">
                  <thead>
                    <tr className="border-b border-slate-800 text-slate-400">
                      <th className="py-1.5 text-left">Severity</th>
                      <th className="py-1.5 text-left">Rule</th>
                      <th className="py-1.5 text-left">Ref #</th>
                      <th className="py-1.5 text-left">Finding</th>
                      <th className="py-1.5 text-right">Amount</th>
                    </tr>
                  </thead>
                  <tbody>
                    {filteredFindings.map((f) => (
                      <tr
                        key={f.id}
                        onClick={() => setSelectedFinding(f)}
                        className="border-b border-slate-800/50 cursor-pointer hover:bg-slate-800/40"
                      >
                        <td className="py-1.5 font-semibold">{f.severity}</td>
                        <td className="py-1.5 font-mono text-amber-300">{f.rule_code}</td>
                        <td className="py-1.5 font-mono">{f.reference_no}</td>
                        <td className="py-1.5">{f.title}</td>
                        <td className="py-1.5 text-right">₹{INR.format(f.amount)}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </CardContent>
            </Card>
          </div>

          {selectedFinding && (
            <Card className="border-amber-500/30 text-xs">
              <CardHeader>
                <CardTitle className="text-sm">{selectedFinding.title}</CardTitle>
                <CardDescription>{selectedFinding.statutory_reference} • Rule {selectedFinding.rule_code}</CardDescription>
              </CardHeader>
              <CardContent className="space-y-2">
                <p>{selectedFinding.description}</p>
                <p className="text-emerald-400"><strong>Auditor Recommendation:</strong> {selectedFinding.recommendation}</p>
              </CardContent>
            </Card>
          )}
        </div>
      )}
    </div>
  );
}
