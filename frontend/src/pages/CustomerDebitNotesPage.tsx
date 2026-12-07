import { useCallback, useEffect, useMemo, useState } from "react";
import { toast } from "sonner";
import {
  BarChart2,
  CheckCircle2,
  CreditCard,
  Download,
  Edit3,
  FilePlus,
  History,
  Layers,
  Printer,
  Trash2,
  Upload,
  X,
} from "lucide-react";
import {
  CustomerApi,
  DebitNoteApi,
  type CustomerDebitNoteDetails,
  type CustomerDebitNoteReportRow,
  type CustomerDebitNoteRow,
  type CustomerDebitNoteSimulation,
  type CustomerMasterRow,
  type CustomerPartRow,
  type CustomerPriceHistoryRow,
  type CustomerPriceMasterRow,
  type CustomerPriceRevisionInputItem,
} from "@/lib/ipc";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";

const INR = new Intl.NumberFormat("en-IN", { minimumFractionDigits: 2, maximumFractionDigits: 2 });

type TabId = "wizard" | "history" | "master" | "reports";

const EDITABLE_STATUSES = new Set(["Created", "Draft", "Verified", "Approved"]);

export function CustomerDebitNotesPage() {
  const [tab, setTab] = useState<TabId>("wizard");
  const [customers, setCustomers] = useState<CustomerMasterRow[]>([]);

  // --- Wizard state (8 steps condensed cleanly into guided flow) ---
  const [wizStep, setWizStep] = useState<number>(1);
  const [customerId, setCustomerId] = useState<number>(0);
  const [periodFrom, setPeriodFrom] = useState("2026-04-01");
  const [periodTo, setPeriodTo] = useState("2026-04-30");
  const [dnDate, setDnDate] = useState(new Date().toISOString().slice(0, 10));
  const [customerPO, setCustomerPO] = useState("");
  const [reference, setReference] = useState("");
  const [remarks, setRemarks] = useState("");
  const [custParts, setCustParts] = useState<CustomerPartRow[]>([]);
  const [revItems, setRevItems] = useState<CustomerPriceRevisionInputItem[]>([]);
  const [parseErrors, setParseErrors] = useState<string[]>([]);
  const [savedRevisionId, setSavedRevisionId] = useState<number | null>(null);
  const [simulation, setSimulation] = useState<CustomerDebitNoteSimulation | null>(null);
  const [excludedItemIds, setExcludedItemIds] = useState<Set<number>>(new Set());
  const [idempotencyKey, setIdempotencyKey] = useState<string>(() => `cdn-${Date.now()}`);

  // --- History & Details state ---
  const [dnList, setDnList] = useState<CustomerDebitNoteRow[]>([]);
  const [statusFilter, setStatusFilter] = useState("ALL");
  const [searchQuery, setSearchQuery] = useState("");
  const [selectedDN, setSelectedDN] = useState<CustomerDebitNoteDetails | null>(null);
  const [showEditLines, setShowEditLines] = useState(false);
  const [keepLineIds, setKeepLineIds] = useState<Set<number>>(new Set());
  const [showCancelModal, setShowCancelModal] = useState(false);
  const [cancelReason, setCancelReason] = useState("");
  const [showPaymentModal, setShowPaymentModal] = useState(false);
  const [payAmount, setPayAmount] = useState("");
  const [payRef, setPayRef] = useState("");
  const [showPrintVoucher, setShowPrintVoucher] = useState(false);

  // --- Price Master state ---
  const [masterCustomerId, setMasterCustomerId] = useState<number>(0);
  const [priceMasterRows, setPriceMasterRows] = useState<CustomerPriceMasterRow[]>([]);
  const [priceHistoryRows, setPriceHistoryRows] = useState<CustomerPriceHistoryRow[]>([]);
  const [pmPart, setPmPart] = useState("");
  const [pmDesc, setPmDesc] = useState("");
  const [pmPrice, setPmPrice] = useState("");
  const [pmEffDate, setPmEffDate] = useState(new Date().toISOString().slice(0, 10));

  // --- Reports state ---
  const [reportType, setReportType] = useState<"CUSTOMER_WISE" | "PART_WISE" | "REGISTER">("CUSTOMER_WISE");
  const [reportRows, setReportRows] = useState<CustomerDebitNoteReportRow[]>([]);
  const [repFrom, setRepFrom] = useState("2026-04-01");
  const [repTo, setRepTo] = useState("2027-03-31");

  const loadBase = useCallback(async () => {
    try {
      const custs = await CustomerApi.listCustomers();
      const list = custs ?? [];
      setCustomers(list);
      const first = list[0];
      if (first && customerId === 0) {
        setCustomerId(first.id);
        setMasterCustomerId(first.id);
      }
    } catch (err) {
      toast.error(String(err));
    }
  }, [customerId]);

  const loadHistory = useCallback(async () => {
    try {
      const list = await DebitNoteApi.listDebitNotes(0, statusFilter, searchQuery);
      setDnList(list ?? []);
    } catch (err) {
      toast.error(String(err));
    }
  }, [statusFilter, searchQuery]);

  const loadPriceMaster = useCallback(async (cid: number) => {
    try {
      const rows = await DebitNoteApi.getPriceMaster(cid);
      setPriceMasterRows(rows ?? []);
      if (cid > 0) {
        const hist = await DebitNoteApi.getPriceHistory(cid, "");
        setPriceHistoryRows(hist ?? []);
      }
    } catch (err) {
      toast.error(String(err));
    }
  }, []);

  const loadReports = useCallback(async () => {
    try {
      const rows = await DebitNoteApi.getReports(reportType, 0, repFrom, repTo);
      setReportRows(rows ?? []);
    } catch (err) {
      toast.error(String(err));
    }
  }, [reportType, repFrom, repTo]);

  useEffect(() => {
    void loadBase();
  }, [loadBase]);

  useEffect(() => {
    if (tab === "history") void loadHistory();
    if (tab === "master") void loadPriceMaster(masterCustomerId);
    if (tab === "reports") void loadReports();
  }, [tab, masterCustomerId, loadHistory, loadPriceMaster, loadReports]);

  const handleLoadCustomerParts = async () => {
    if (!customerId) {
      toast.error("Select a customer first");
      return;
    }
    try {
      const parts = await DebitNoteApi.getCustomerParts(customerId);
      const list = parts ?? [];
      setCustParts(list);
      if (revItems.length === 0) {
        setRevItems(
          list.map((p) => ({
            revision_id: 0,
            part_number: p.part_number,
            old_price: p.current_price,
            new_price: p.current_price,
            difference: 0,
            price_source: "Manual",
            remarks: null,
          }))
        );
      }
      setWizStep(2);
    } catch (err) {
      toast.error(String(err));
    }
  };

  const handleExportRevTemplate = async () => {
    if (!customerId) return;
    try {
      const path = await DebitNoteApi.exportRevisionTemplate(customerId);
      if (path) toast.success(`Saved template: ${path}`);
    } catch (err) {
      toast.error(String(err));
    }
  };

  const handleImportRevExcel = async () => {
    if (!customerId) return;
    try {
      const parsed = await DebitNoteApi.parseRevisionExcel(customerId);
      if (!parsed) return;
      setRevItems(parsed.items ?? []);
      setParseErrors(parsed.validation_errors ?? []);
      toast.success(`Loaded ${parsed.valid_count} valid revision lines from Excel`);
      setWizStep(3);
    } catch (err) {
      toast.error(String(err));
    }
  };

  const activeRevisedItems = useMemo(
    () => revItems.filter((it) => it.part_number.trim() !== "" && it.new_price > it.old_price),
    [revItems]
  );

  const handleSimulate = async (saveRevisionFirst: boolean) => {
    const itemsToRun = activeRevisedItems.length > 0 ? activeRevisedItems : revItems.filter((it) => it.new_price > 0);
    if (itemsToRun.length === 0) {
      toast.error("Enter at least one revised New Price higher than Old Price");
      return;
    }
    try {
      if (saveRevisionFirst) {
        const rev = await DebitNoteApi.createPriceRevision({
          customer_id: customerId,
          effective_from: periodFrom,
          customer_po: customerPO || null,
          customer_ref: reference || null,
          remarks: remarks || null,
          items: itemsToRun,
        });
        setSavedRevisionId(rev.id);
      }
      const sim = await DebitNoteApi.simulateRecovery({
        customer_id: customerId,
        period_from: periodFrom,
        period_to: periodTo,
        items: itemsToRun,
      });
      setSimulation(sim);
      setExcludedItemIds(new Set());
      setIdempotencyKey(`cdn-${customerId}-${Date.now()}`);
      setWizStep(7);
      if ((sim.items ?? []).length === 0) {
        toast.warning("No unrecovered sales invoice lines matched this period and price change.");
      } else {
        toast.success(`Simulated ${(sim.items ?? []).length} recoverable line(s) across ${sim.total_invoices} invoice(s)`);
      }
    } catch (err) {
      toast.error(String(err));
    }
  };

  // Step 7 live KPI computation when lines are unchecked/excluded
  const retainedSimItems = useMemo(
    () => (simulation?.items ?? []).filter((it) => !excludedItemIds.has(it.invoice_item_id)),
    [simulation, excludedItemIds]
  );

  const liveSimKPIs = useMemo(() => {
    const invSet = new Set(retainedSimItems.map((i) => i.invoice_number));
    const r2 = (n: number) => Math.round(n * 100) / 100;
    return {
      invoices: invSet.size,
      lines: retainedSimItems.length,
      taxable: r2(retainedSimItems.reduce((a, b) => a + b.assessable_difference, 0)),
      gst: r2(retainedSimItems.reduce((a, b) => a + b.cgst_amount + b.sgst_amount + b.igst_amount, 0)),
      grandTotal: r2(retainedSimItems.reduce((a, b) => a + b.total_difference, 0)),
    };
  }, [retainedSimItems]);

  const handleGenerateDN = async () => {
    if (retainedSimItems.length === 0) {
      toast.error("Retain at least one simulated line before generating");
      return;
    }
    try {
      const created = await DebitNoteApi.generateDebitNote({
        customer_id: customerId,
        revision_id: savedRevisionId,
        period_from: periodFrom,
        period_to: periodTo,
        debit_note_date: dnDate,
        reference: reference || null,
        currency: "INR",
        exchange_rate: 1,
        remarks: remarks || null,
        idempotency_key: idempotencyKey,
        items: retainedSimItems,
      });
      toast.success(`Generated ${created.header.debit_note_no} (${created.header.annexure_no})`);
      setSelectedDN(created);
      setTab("history");
      await loadHistory();
    } catch (err) {
      toast.error(String(err));
    }
  };

  const openDNDetails = async (id: number) => {
    try {
      const det = await DebitNoteApi.getDebitNoteDetails(id);
      setSelectedDN(det);
    } catch (err) {
      toast.error(String(err));
    }
  };

  const openEditLinesModal = () => {
    if (!selectedDN) return;
    setKeepLineIds(new Set(selectedDN.items.map((it) => it.id)));
    setShowEditLines(true);
  };

  const handleSaveEditLines = async () => {
    if (!selectedDN) return;
    if (keepLineIds.size === 0) {
      toast.error("Cannot remove all lines — cancel the Debit Note instead");
      return;
    }
    try {
      const updated = await DebitNoteApi.updateDebitNoteLines(selectedDN.header.id, Array.from(keepLineIds));
      setSelectedDN(updated);
      setShowEditLines(false);
      toast.success(`Updated lines; excluded lines released back to recoverable pool`);
      await loadHistory();
    } catch (err) {
      toast.error(String(err));
    }
  };

  const handleAdvanceStatus = async (target: string) => {
    if (!selectedDN) return;
    try {
      const updated = await DebitNoteApi.updateDebitNoteStatus(selectedDN.header.id, target, `Transitioned to ${target}`);
      setSelectedDN(updated);
      toast.success(`Debit Note moved to ${target}`);
      await loadHistory();
    } catch (err) {
      toast.error(String(err));
    }
  };

  const handleCancelDN = async () => {
    if (!selectedDN || !cancelReason.trim()) {
      toast.error("Enter a cancellation reason");
      return;
    }
    try {
      const updated = await DebitNoteApi.cancelDebitNote(selectedDN.header.id, cancelReason.trim());
      setSelectedDN(updated);
      setShowCancelModal(false);
      setCancelReason("");
      toast.success("Debit Note cancelled and mapped invoice lines released");
      await loadHistory();
    } catch (err) {
      toast.error(String(err));
    }
  };

  const handleRecordPayment = async () => {
    if (!selectedDN) return;
    const amt = Number(payAmount);
    if (!Number.isFinite(amt) || amt <= 0) {
      toast.error("Enter a positive payment amount");
      return;
    }
    try {
      const updated = await DebitNoteApi.recordPayment(selectedDN.header.id, amt, payRef || "Manual Receipt");
      setSelectedDN(updated);
      setShowPaymentModal(false);
      setPayAmount("");
      setPayRef("");
      toast.success(`Recorded payment of ₹${INR.format(amt)}`);
      await loadHistory();
    } catch (err) {
      toast.error(String(err));
    }
  };

  const handleSavePriceMaster = async () => {
    const p = Number(pmPrice);
    if (!masterCustomerId || !pmPart.trim() || !Number.isFinite(p) || p <= 0) {
      toast.error("Customer, Part Number, and positive price are required");
      return;
    }
    try {
      await DebitNoteApi.savePriceMaster({
        customer_id: masterCustomerId,
        part_number: pmPart.trim(),
        part_description: pmDesc.trim() || null,
        new_price: p,
        effective_date: pmEffDate,
      });
      toast.success(`Updated price master for ${pmPart.trim()}`);
      setPmPart("");
      setPmDesc("");
      setPmPrice("");
      await loadPriceMaster(masterCustomerId);
    } catch (err) {
      toast.error(String(err));
    }
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4 print:hidden">
        <div>
          <h1 className="text-xl font-bold text-slate-100 flex items-center gap-2">
            <FilePlus className="w-5 h-5 text-amber-400" />
            Customer Debit Notes & Price Revisions
          </h1>
          <p className="text-xs text-slate-400 mt-1">
            Retrospective Annexure CDN-A recovery wizard, live line exclusion, double-entry postings, Price Master & analytical registers.
          </p>
        </div>
        <div className="flex flex-wrap gap-2">
          <Button variant={tab === "wizard" ? "default" : "outline"} size="sm" onClick={() => setTab("wizard")} className="gap-1.5">
            <Layers className="w-3.5 h-3.5" /> Recovery Wizard
          </Button>
          <Button variant={tab === "history" ? "default" : "outline"} size="sm" onClick={() => setTab("history")} className="gap-1.5">
            <History className="w-3.5 h-3.5" /> Debit Notes History
          </Button>
          <Button variant={tab === "master" ? "default" : "outline"} size="sm" onClick={() => setTab("master")} className="gap-1.5">
            <Edit3 className="w-3.5 h-3.5" /> Price Master
          </Button>
          <Button variant={tab === "reports" ? "default" : "outline"} size="sm" onClick={() => setTab("reports")} className="gap-1.5">
            <BarChart2 className="w-3.5 h-3.5" /> Reports
          </Button>
        </div>
      </div>

      {/* TAB 1: WIZARD */}
      {tab === "wizard" && (
        <Card className="print:hidden">
          <CardHeader>
            <CardTitle className="text-base">Step {wizStep} of 8 — Retrospective Price Recovery</CardTitle>
            <CardDescription>
              Configure customer & invoice window, upload or enter revised selling prices, exclude specific invoice lines if needed, and issue Annexure CDN-A.
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-5 text-xs">
            <div className="grid grid-cols-1 md:grid-cols-4 gap-3">
              <div>
                <label className="block text-slate-400 mb-1">Customer</label>
                <select
                  aria-label="Wizard Customer"
                  value={customerId}
                  onChange={(e) => {
                    setCustomerId(Number(e.target.value));
                    setRevItems([]);
                    setSimulation(null);
                  }}
                  className="w-full bg-slate-950 border border-slate-700 rounded px-2.5 py-2 text-slate-100"
                >
                  {customers.map((c) => (
                    <option key={c.id} value={c.id}>
                      {c.customer_code} — {c.report_name}
                    </option>
                  ))}
                </select>
              </div>
              <div>
                <label className="block text-slate-400 mb-1">Period From</label>
                <Input type="date" value={periodFrom} onChange={(e) => setPeriodFrom(e.target.value)} />
              </div>
              <div>
                <label className="block text-slate-400 mb-1">Period To</label>
                <Input type="date" value={periodTo} onChange={(e) => setPeriodTo(e.target.value)} />
              </div>
              <div>
                <label className="block text-slate-400 mb-1">Debit Note Date</label>
                <Input type="date" value={dnDate} onChange={(e) => setDnDate(e.target.value)} />
              </div>
            </div>

            <div className="grid grid-cols-1 md:grid-cols-3 gap-3">
              <Input placeholder="Customer PO #" value={customerPO} onChange={(e) => setCustomerPO(e.target.value)} />
              <Input placeholder="Amendment Reference" value={reference} onChange={(e) => setReference(e.target.value)} />
              <Input placeholder="Remarks" value={remarks} onChange={(e) => setRemarks(e.target.value)} />
            </div>

            <div className="flex flex-wrap gap-2">
              <Button variant="outline" size="sm" onClick={handleLoadCustomerParts}>
                Load Customer Billed Parts
              </Button>
              <Button variant="outline" size="sm" onClick={handleExportRevTemplate} className="gap-1.5">
                <Download className="w-3.5 h-3.5" /> Export Revision Excel Template
              </Button>
              <Button variant="outline" size="sm" onClick={handleImportRevExcel} className="gap-1.5">
                <Upload className="w-3.5 h-3.5" /> Import Price Revision Excel
              </Button>
              <Button size="sm" onClick={() => handleSimulate(true)} className="bg-amber-600 hover:bg-amber-500 text-slate-950 font-semibold">
                Save Revision & Run Simulation
              </Button>
            </div>

            {parseErrors.length > 0 && (
              <div className="p-3 rounded border border-amber-500/40 bg-amber-950/20 text-amber-300 space-y-1">
                <div className="font-semibold">Spreadsheet Validation Notes:</div>
                {parseErrors.map((e, i) => (
                  <div key={i}>• {e}</div>
                ))}
              </div>
            )}

            {revItems.length > 0 && (
              <div className="overflow-x-auto border border-slate-800 rounded">
                <table className="w-full text-xs">
                  <thead className="bg-slate-900/70 text-slate-400">
                    <tr>
                      <th className="p-2 text-left">Part Number ({custParts.length} sold)</th>
                      <th className="p-2 text-right">Old Price (₹)</th>
                      <th className="p-2 text-right">New Price (₹)</th>
                      <th className="p-2 text-right">Delta (₹)</th>
                      <th className="p-2 text-left">Source</th>
                    </tr>
                  </thead>
                  <tbody>
                    {revItems.map((it, idx) => (
                      <tr key={it.part_number} className="border-t border-slate-800/60">
                        <td className="p-2 font-mono">{it.part_number}</td>
                        <td className="p-2 text-right">₹{INR.format(it.old_price)}</td>
                        <td className="p-2 text-right w-36">
                          <Input
                            type="number"
                            step="0.01"
                            aria-label={`New Price ${it.part_number}`}
                            value={it.new_price}
                            onChange={(e) => {
                              const np = Number(e.target.value);
                              const next = [...revItems];
                              next[idx] = { ...it, new_price: np, difference: np - it.old_price };
                              setRevItems(next);
                            }}
                          />
                        </td>
                        <td className="p-2 text-right font-mono text-amber-300">
                          {it.new_price - it.old_price >= 0 ? "+" : ""}
                          ₹{INR.format(it.new_price - it.old_price)}
                        </td>
                        <td className="p-2 text-slate-400">{it.price_source}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}

            {/* Step 7: Simulation Preview + Interactive Line Exclusion */}
            {simulation && (
              <div className="space-y-4 border-t border-slate-800 pt-4">
                <div className="grid grid-cols-2 md:grid-cols-5 gap-3">
                  <div className="p-3 rounded bg-slate-900 border border-slate-800">
                    <div className="text-slate-400">Invoices</div>
                    <div className="text-lg font-bold">{liveSimKPIs.invoices}</div>
                  </div>
                  <div className="p-3 rounded bg-slate-900 border border-slate-800">
                    <div className="text-slate-400">Retained Lines</div>
                    <div className="text-lg font-bold">{liveSimKPIs.lines}</div>
                  </div>
                  <div className="p-3 rounded bg-slate-900 border border-slate-800">
                    <div className="text-slate-400">Taxable Recovery</div>
                    <div className="text-lg font-bold">₹{INR.format(liveSimKPIs.taxable)}</div>
                  </div>
                  <div className="p-3 rounded bg-slate-900 border border-slate-800">
                    <div className="text-slate-400">GST Difference</div>
                    <div className="text-lg font-bold">₹{INR.format(liveSimKPIs.gst)}</div>
                  </div>
                  <div className="p-3 rounded bg-slate-900 border border-amber-500/40">
                    <div className="text-slate-400">Grand Total (CDN-A)</div>
                    <div className="text-lg font-bold text-amber-400">₹{INR.format(liveSimKPIs.grandTotal)}</div>
                  </div>
                </div>

                {(simulation.warnings ?? []).length > 0 && (
                  <div className="p-3 rounded bg-slate-900 border border-slate-700 text-slate-300 space-y-1">
                    {simulation.warnings.map((w, i) => (
                      <div key={i}>⚠ {w}</div>
                    ))}
                  </div>
                )}

                <div className="overflow-x-auto border border-slate-800 rounded">
                  <table className="w-full text-xs">
                    <thead className="bg-slate-900/70 text-slate-400">
                      <tr>
                        <th className="p-2 text-center">Include</th>
                        <th className="p-2 text-left">Invoice #</th>
                        <th className="p-2 text-left">Date</th>
                        <th className="p-2 text-left">Part</th>
                        <th className="p-2 text-right">Rec Qty</th>
                        <th className="p-2 text-right">Billed Rate</th>
                        <th className="p-2 text-right">Revised Rate</th>
                        <th className="p-2 text-right">Taxable Diff</th>
                        <th className="p-2 text-right">Total Diff</th>
                      </tr>
                    </thead>
                    <tbody>
                      {(simulation.items ?? []).map((it) => {
                        const included = !excludedItemIds.has(it.invoice_item_id);
                        return (
                          <tr key={it.invoice_item_id} className={`border-t border-slate-800/60 ${!included ? "opacity-45" : ""}`}>
                            <td className="p-2 text-center">
                              <input
                                type="checkbox"
                                aria-label={`Include line ${it.invoice_number} ${it.part_code}`}
                                checked={included}
                                onChange={(e) => {
                                  const next = new Set(excludedItemIds);
                                  if (e.target.checked) next.delete(it.invoice_item_id);
                                  else next.add(it.invoice_item_id);
                                  setExcludedItemIds(next);
                                }}
                              />
                            </td>
                            <td className="p-2 font-mono">{it.invoice_number}</td>
                            <td className="p-2">{it.invoice_date}</td>
                            <td className="p-2 font-mono">{it.part_code}</td>
                            <td className="p-2 text-right">{it.recovered_qty}</td>
                            <td className="p-2 text-right">₹{INR.format(it.rate_pre_unit)}</td>
                            <td className="p-2 text-right">₹{INR.format(it.new_price)}</td>
                            <td className="p-2 text-right">₹{INR.format(it.assessable_difference)}</td>
                            <td className="p-2 text-right font-semibold">₹{INR.format(it.total_difference)}</td>
                          </tr>
                        );
                      })}
                    </tbody>
                  </table>
                </div>

                <div className="flex justify-end">
                  <Button
                    disabled={retainedSimItems.length === 0}
                    onClick={handleGenerateDN}
                    className="bg-emerald-600 hover:bg-emerald-500 gap-1.5"
                  >
                    <CheckCircle2 className="w-4 h-4" /> Step 8: Generate Annexure CDN-A Debit Note
                  </Button>
                </div>
              </div>
            )}
          </CardContent>
        </Card>
      )}

      {/* TAB 2: HISTORY & DETAILS */}
      {tab === "history" && (
        <div className="space-y-4 print:hidden">
          <Card>
            <CardHeader className="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
              <div className="flex flex-wrap gap-2 flex-1">
                <Input
                  placeholder="Search CDN #, Annexure #, Customer..."
                  value={searchQuery}
                  onChange={(e) => setSearchQuery(e.target.value)}
                  className="max-w-xs"
                />
                <select
                  value={statusFilter}
                  onChange={(e) => setStatusFilter(e.target.value)}
                  className="bg-slate-950 border border-slate-700 rounded px-2.5 py-1.5 text-xs text-slate-100"
                >
                  {["ALL", "Created", "Draft", "Verified", "Approved", "Posted", "Locked", "Cancelled"].map((s) => (
                    <option key={s} value={s}>{s}</option>
                  ))}
                </select>
              </div>
              <Button variant="outline" size="sm" onClick={loadHistory}>Refresh</Button>
            </CardHeader>
            <CardContent>
              <table className="w-full text-xs">
                <thead>
                  <tr className="border-b border-slate-800 text-slate-400">
                    <th className="py-2 text-left">Debit Note #</th>
                    <th className="py-2 text-left">Annexure</th>
                    <th className="py-2 text-left">Customer</th>
                    <th className="py-2 text-left">Date</th>
                    <th className="py-2 text-left">Status</th>
                    <th className="py-2 text-right">Total Value</th>
                    <th className="py-2 text-right">Outstanding</th>
                  </tr>
                </thead>
                <tbody>
                  {dnList.map((dn) => (
                    <tr
                      key={dn.id}
                      onClick={() => openDNDetails(dn.id)}
                      className={`border-b border-slate-800/60 cursor-pointer hover:bg-slate-800/40 ${
                        selectedDN?.header.id === dn.id ? "bg-amber-950/30" : ""
                      }`}
                    >
                      <td className="py-2 font-mono text-amber-300 font-medium">{dn.debit_note_no}</td>
                      <td className="py-2 font-mono">{dn.annexure_no}</td>
                      <td className="py-2">{dn.frozen_customer_name ?? `Cust #${dn.customer_id}`}</td>
                      <td className="py-2">{dn.debit_note_date}</td>
                      <td className="py-2">
                        <span className="px-2 py-0.5 rounded bg-slate-800">{dn.status}</span>
                      </td>
                      <td className="py-2 text-right font-semibold">₹{INR.format(dn.total_value)}</td>
                      <td className="py-2 text-right">₹{INR.format(dn.outstanding_amount)}</td>
                    </tr>
                  ))}
                  {dnList.length === 0 && (
                    <tr>
                      <td colSpan={7} className="py-8 text-center text-slate-500">No Customer Debit Notes found.</td>
                    </tr>
                  )}
                </tbody>
              </table>
            </CardContent>
          </Card>

          {selectedDN && (
            <Card className="border-amber-500/30">
              <CardHeader className="flex flex-col md:flex-row md:items-center justify-between gap-4">
                <div>
                  <CardTitle className="text-base">
                    {selectedDN.header.debit_note_no} ({selectedDN.header.annexure_no}) — {selectedDN.header.status}
                  </CardTitle>
                  <CardDescription>
                    Period: {selectedDN.header.period_from} to {selectedDN.header.period_to} • Paid: ₹{INR.format(selectedDN.header.paid_amount)} •
                    Outstanding: ₹{INR.format(selectedDN.header.outstanding_amount)}
                  </CardDescription>
                </div>
                <div className="flex flex-wrap gap-2">
                  {EDITABLE_STATUSES.has(selectedDN.header.status) && (
                    <Button size="sm" variant="outline" onClick={openEditLinesModal} className="gap-1">
                      <Edit3 className="w-3.5 h-3.5" /> Edit Lines
                    </Button>
                  )}
                  {selectedDN.header.status === "Created" && (
                    <Button size="sm" variant="outline" onClick={() => handleAdvanceStatus("Verified")}>Verify</Button>
                  )}
                  {(selectedDN.header.status === "Draft" || selectedDN.header.status === "Verified") && (
                    <Button size="sm" onClick={() => handleAdvanceStatus("Approved")} className="bg-emerald-600 hover:bg-emerald-500">Approve</Button>
                  )}
                  {selectedDN.header.status === "Approved" && (
                    <Button size="sm" variant="outline" onClick={() => handleAdvanceStatus("Posted")}>Post Ledger</Button>
                  )}
                  {selectedDN.header.status === "Posted" && (
                    <Button size="sm" variant="outline" onClick={() => handleAdvanceStatus("Locked")}>Lock</Button>
                  )}
                  {selectedDN.header.status !== "Cancelled" && selectedDN.header.outstanding_amount > 0 && (
                    <Button size="sm" variant="outline" onClick={() => setShowPaymentModal(true)} className="gap-1">
                      <CreditCard className="w-3.5 h-3.5" /> Record Payment
                    </Button>
                  )}
                  <Button size="sm" variant="outline" onClick={() => setShowPrintVoucher(true)} className="gap-1">
                    <Printer className="w-3.5 h-3.5" /> Print Annexure
                  </Button>
                  {selectedDN.header.status !== "Locked" && selectedDN.header.status !== "Cancelled" && selectedDN.header.paid_amount === 0 && (
                    <Button size="sm" variant="outline" onClick={() => setShowCancelModal(true)} className="gap-1 text-rose-400 border-rose-500/40">
                      <Trash2 className="w-3.5 h-3.5" /> Cancel DN
                    </Button>
                  )}
                </div>
              </CardHeader>
              <CardContent className="space-y-4 text-xs">
                <div>
                  <div className="font-semibold text-slate-300 mb-2">Recovered Invoice Line Map</div>
                  <table className="w-full text-xs">
                    <thead>
                      <tr className="border-b border-slate-800 text-slate-400">
                        <th className="py-1.5 text-left">Invoice #</th>
                        <th className="py-1.5 text-left">Part</th>
                        <th className="py-1.5 text-right">Qty</th>
                        <th className="py-1.5 text-right">Old Rate</th>
                        <th className="py-1.5 text-right">New Rate</th>
                        <th className="py-1.5 text-right">Taxable Diff</th>
                        <th className="py-1.5 text-right">Total Diff</th>
                      </tr>
                    </thead>
                    <tbody>
                      {selectedDN.items.map((it) => (
                        <tr key={it.id} className="border-b border-slate-800/50">
                          <td className="py-1.5 font-mono">{it.invoice_number}</td>
                          <td className="py-1.5 font-mono">{it.part_code}</td>
                          <td className="py-1.5 text-right">{it.recovered_qty}</td>
                          <td className="py-1.5 text-right">₹{INR.format(it.rate_pre_unit)}</td>
                          <td className="py-1.5 text-right">₹{INR.format(it.new_price)}</td>
                          <td className="py-1.5 text-right">₹{INR.format(it.assessable_difference)}</td>
                          <td className="py-1.5 text-right font-semibold">₹{INR.format(it.total_difference)}</td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>

                <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                  <div>
                    <div className="font-semibold text-slate-300 mb-2">Double-Entry Journal Ledger</div>
                    <table className="w-full text-xs border border-slate-800">
                      <thead className="bg-slate-900 text-slate-400">
                        <tr>
                          <th className="p-1.5 text-left">Account</th>
                          <th className="p-1.5 text-right">Dr</th>
                          <th className="p-1.5 text-right">Cr</th>
                        </tr>
                      </thead>
                      <tbody>
                        {selectedDN.journal_entries.map((j) => (
                          <tr key={j.id} className="border-t border-slate-800/60">
                            <td className="p-1.5">{j.account_code} — {j.account_name}</td>
                            <td className="p-1.5 text-right font-mono">{j.debit > 0 ? INR.format(j.debit) : "—"}</td>
                            <td className="p-1.5 text-right font-mono">{j.credit > 0 ? INR.format(j.credit) : "—"}</td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  </div>
                  <div>
                    <div className="font-semibold text-slate-300 mb-2">Event Audit Timeline</div>
                    <div className="space-y-1.5 max-h-40 overflow-y-auto">
                      {selectedDN.events.map((ev) => (
                        <div key={ev.id} className="p-2 rounded bg-slate-900 border border-slate-800">
                          <div className="font-mono text-amber-300">{ev.event_type} • {ev.actor}</div>
                          <div className="text-slate-300">{ev.details}</div>
                        </div>
                      ))}
                    </div>
                  </div>
                </div>
              </CardContent>
            </Card>
          )}
        </div>
      )}

      {/* TAB 3: PRICE MASTER */}
      {tab === "master" && (
        <div className="space-y-4 print:hidden">
          <Card>
            <CardHeader>
              <CardTitle className="text-base">Update Customer Selling Price Master</CardTitle>
              <CardDescription>Saving a new price automatically closes any active prior rule and appends to immutable Price History.</CardDescription>
            </CardHeader>
            <CardContent className="grid grid-cols-1 md:grid-cols-5 gap-3 text-xs">
              <select
                value={masterCustomerId}
                onChange={(e) => setMasterCustomerId(Number(e.target.value))}
                className="bg-slate-950 border border-slate-700 rounded px-2.5 py-2 text-slate-100"
              >
                {customers.map((c) => (
                  <option key={c.id} value={c.id}>{c.report_name}</option>
                ))}
              </select>
              <Input placeholder="Part Number" value={pmPart} onChange={(e) => setPmPart(e.target.value)} />
              <Input placeholder="Description (optional)" value={pmDesc} onChange={(e) => setPmDesc(e.target.value)} />
              <Input type="number" step="0.01" placeholder="New Price (₹)" value={pmPrice} onChange={(e) => setPmPrice(e.target.value)} />
              <div className="flex gap-2">
                <Input type="date" value={pmEffDate} onChange={(e) => setPmEffDate(e.target.value)} />
                <Button onClick={handleSavePriceMaster}>Save</Button>
              </div>
            </CardContent>
          </Card>

          <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
            <Card>
              <CardHeader><CardTitle className="text-sm">Active Customer Price Rules</CardTitle></CardHeader>
              <CardContent>
                <table className="w-full text-xs">
                  <thead>
                    <tr className="border-b border-slate-800 text-slate-400">
                      <th className="py-1.5 text-left">Part</th>
                      <th className="py-1.5 text-right">Price</th>
                      <th className="py-1.5 text-left">Effective From</th>
                    </tr>
                  </thead>
                  <tbody>
                    {priceMasterRows.map((r) => (
                      <tr key={r.id} className="border-b border-slate-800/50">
                        <td className="py-1.5 font-mono">{r.part_number}</td>
                        <td className="py-1.5 text-right">₹{INR.format(r.current_price)}</td>
                        <td className="py-1.5">{r.effective_date}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </CardContent>
            </Card>
            <Card>
              <CardHeader><CardTitle className="text-sm">Immutable Price History</CardTitle></CardHeader>
              <CardContent>
                <table className="w-full text-xs">
                  <thead>
                    <tr className="border-b border-slate-800 text-slate-400">
                      <th className="py-1.5 text-left">Part</th>
                      <th className="py-1.5 text-right">Old</th>
                      <th className="py-1.5 text-right">New</th>
                      <th className="py-1.5 text-left">Effective</th>
                    </tr>
                  </thead>
                  <tbody>
                    {priceHistoryRows.map((h) => (
                      <tr key={h.id} className="border-b border-slate-800/50">
                        <td className="py-1.5 font-mono">{h.part_number}</td>
                        <td className="py-1.5 text-right text-slate-400">₹{INR.format(h.old_price)}</td>
                        <td className="py-1.5 text-right text-amber-300">₹{INR.format(h.new_price)}</td>
                        <td className="py-1.5">{h.effective_date}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </CardContent>
            </Card>
          </div>
        </div>
      )}

      {/* TAB 4: STRUCTURED REPORTS */}
      {tab === "reports" && (
        <Card className="print:hidden">
          <CardHeader className="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
            <CardTitle className="text-base">Debit Note Recovery Analytics</CardTitle>
            <div className="flex flex-wrap gap-2 items-center text-xs">
              {(["CUSTOMER_WISE", "PART_WISE", "REGISTER"] as const).map((rt) => (
                <Button key={rt} size="sm" variant={reportType === rt ? "default" : "outline"} onClick={() => setReportType(rt)}>
                  {rt.replace("_", " ")}
                </Button>
              ))}
              <Input type="date" value={repFrom} onChange={(e) => setRepFrom(e.target.value)} className="w-36" />
              <Input type="date" value={repTo} onChange={(e) => setRepTo(e.target.value)} className="w-36" />
              <Button size="sm" variant="outline" onClick={loadReports}>Run</Button>
            </div>
          </CardHeader>
          <CardContent>
            <table className="w-full text-xs">
              <thead>
                <tr className="border-b border-slate-800 text-slate-400">
                  <th className="py-2 text-left">Label</th>
                  <th className="py-2 text-left">Details</th>
                  <th className="py-2 text-right">Count</th>
                  <th className="py-2 text-right">Taxable</th>
                  <th className="py-2 text-right">GST</th>
                  <th className="py-2 text-right">Total Value</th>
                  <th className="py-2 text-right">Outstanding</th>
                </tr>
              </thead>
              <tbody>
                {reportRows.map((r) => (
                  <tr key={r.key} className="border-b border-slate-800/60">
                    <td className="py-2 font-medium">{r.label}</td>
                    <td className="py-2 text-slate-400">{r.sub_label}</td>
                    <td className="py-2 text-right">{r.count}</td>
                    <td className="py-2 text-right">₹{INR.format(r.taxable)}</td>
                    <td className="py-2 text-right">₹{INR.format(r.total_gst)}</td>
                    <td className="py-2 text-right font-semibold">₹{INR.format(r.total_value)}</td>
                    <td className="py-2 text-right">₹{INR.format(r.outstanding)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </CardContent>
        </Card>
      )}

      {/* Edit Lines Modal */}
      {showEditLines && selectedDN && (
        <div className="fixed inset-0 bg-black/70 flex items-center justify-center z-50 p-4">
          <Card className="w-full max-w-2xl">
            <CardHeader className="flex flex-row items-center justify-between">
              <CardTitle className="text-base">Edit Lines — {selectedDN.header.debit_note_no}</CardTitle>
              <button onClick={() => setShowEditLines(false)} aria-label="Close"><X className="w-4 h-4" /></button>
            </CardHeader>
            <CardContent className="space-y-3 text-xs">
              <p className="text-slate-400">Uncheck any invoice lines to remove from this Debit Note and release their quantity back to future simulations.</p>
              <div className="max-h-64 overflow-y-auto border border-slate-800 rounded">
                <table className="w-full text-xs">
                  <tbody>
                    {selectedDN.items.map((it) => (
                      <tr key={it.id} className="border-b border-slate-800/50">
                        <td className="p-2 text-center">
                          <input
                            type="checkbox"
                            aria-label={`Keep line ${it.invoice_number} ${it.part_code}`}
                            checked={keepLineIds.has(it.id)}
                            onChange={(e) => {
                              const next = new Set(keepLineIds);
                              if (e.target.checked) next.add(it.id);
                              else next.delete(it.id);
                              setKeepLineIds(next);
                            }}
                          />
                        </td>
                        <td className="p-2 font-mono">{it.invoice_number}</td>
                        <td className="p-2 font-mono">{it.part_code}</td>
                        <td className="p-2 text-right">{it.recovered_qty}</td>
                        <td className="p-2 text-right">₹{INR.format(it.total_difference)}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
              <div className="flex justify-end gap-2">
                <Button variant="outline" onClick={() => setShowEditLines(false)}>Cancel</Button>
                <Button disabled={keepLineIds.size === 0} onClick={handleSaveEditLines}>Save Line Selection</Button>
              </div>
            </CardContent>
          </Card>
        </div>
      )}

      {/* Cancel Modal */}
      {showCancelModal && selectedDN && (
        <div className="fixed inset-0 bg-black/70 flex items-center justify-center z-50 p-4">
          <Card className="w-full max-w-md border-rose-500/40">
            <CardHeader>
              <CardTitle className="text-base text-rose-400">Cancel {selectedDN.header.debit_note_no}</CardTitle>
              <CardDescription>All mapped invoice lines will be released back as recoverable.</CardDescription>
            </CardHeader>
            <CardContent className="space-y-3">
              <Input placeholder="Cancellation reason (required)" value={cancelReason} onChange={(e) => setCancelReason(e.target.value)} />
              <div className="flex justify-end gap-2">
                <Button variant="outline" onClick={() => setShowCancelModal(false)}>Close</Button>
                <Button className="bg-rose-600 hover:bg-rose-500" onClick={handleCancelDN}>Confirm Cancel</Button>
              </div>
            </CardContent>
          </Card>
        </div>
      )}

      {/* Record Payment Modal */}
      {showPaymentModal && selectedDN && (
        <div className="fixed inset-0 bg-black/70 flex items-center justify-center z-50 p-4">
          <Card className="w-full max-w-md">
            <CardHeader>
              <CardTitle className="text-base">Record Collection — {selectedDN.header.debit_note_no}</CardTitle>
              <CardDescription>Outstanding Balance: ₹{INR.format(selectedDN.header.outstanding_amount)}</CardDescription>
            </CardHeader>
            <CardContent className="space-y-3">
              <Input type="number" step="0.01" placeholder="Amount (₹)" value={payAmount} onChange={(e) => setPayAmount(e.target.value)} />
              <Input placeholder="NEFT / RTGS Reference" value={payRef} onChange={(e) => setPayRef(e.target.value)} />
              <div className="flex justify-end gap-2">
                <Button variant="outline" onClick={() => setShowPaymentModal(false)}>Close</Button>
                <Button onClick={handleRecordPayment}>Record Payment</Button>
              </div>
            </CardContent>
          </Card>
        </div>
      )}

      {/* Print Voucher Modal */}
      {showPrintVoucher && selectedDN && (
        <div className="fixed inset-0 bg-black/80 flex items-center justify-center z-50 p-4 overflow-y-auto print:static print:bg-white print:p-0">
          <div className="relative bg-white text-slate-900 w-full max-w-4xl rounded-lg p-8 shadow-2xl print:shadow-none">
            <div className="pointer-events-none select-none fixed inset-0 flex items-center justify-center text-6xl font-black tracking-widest -rotate-12 text-slate-400/20">
              {selectedDN.header.status.toUpperCase()}
            </div>
            <div className="flex justify-between items-start border-b border-slate-300 pb-4 mb-4">
              <div>
                <h2 className="text-xl font-bold">{selectedDN.header.frozen_company_name ?? "Seller"}</h2>
                <p className="text-xs text-slate-600">{selectedDN.header.frozen_company_address}</p>
                <p className="text-xs font-mono">GSTIN: {selectedDN.header.frozen_company_gstin ?? "—"}</p>
              </div>
              <div className="text-right">
                <div className="text-lg font-bold">CUSTOMER DEBIT NOTE & ANNEXURE CDN-A</div>
                <div className="text-sm font-mono font-semibold">{selectedDN.header.debit_note_no} ({selectedDN.header.annexure_no})</div>
                <div className="text-xs">Date: {selectedDN.header.debit_note_date} • Period: {selectedDN.header.period_from}..{selectedDN.header.period_to}</div>
              </div>
            </div>
            <div className="mb-4 text-xs">
              <strong>Bill To:</strong> {selectedDN.header.frozen_customer_name} • GSTIN: {selectedDN.header.frozen_customer_gstin ?? "—"}
            </div>
            <table className="w-full text-xs border border-slate-300 mb-4">
              <thead className="bg-slate-100">
                <tr>
                  <th className="p-2 text-left border">Invoice</th>
                  <th className="p-2 text-left border">Part</th>
                  <th className="p-2 text-right border">Qty</th>
                  <th className="p-2 text-right border">Billed</th>
                  <th className="p-2 text-right border">Revised</th>
                  <th className="p-2 text-right border">Taxable Diff</th>
                  <th className="p-2 text-right border">Total Diff</th>
                </tr>
              </thead>
              <tbody>
                {selectedDN.items.map((it) => (
                  <tr key={it.id}>
                    <td className="p-2 border font-mono">{it.invoice_number}</td>
                    <td className="p-2 border font-mono">{it.part_code}</td>
                    <td className="p-2 border text-right">{it.recovered_qty}</td>
                    <td className="p-2 border text-right">{INR.format(it.rate_pre_unit)}</td>
                    <td className="p-2 border text-right">{INR.format(it.new_price)}</td>
                    <td className="p-2 border text-right">{INR.format(it.assessable_difference)}</td>
                    <td className="p-2 border text-right font-semibold">{INR.format(it.total_difference)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
            <div className="text-right text-sm font-bold mb-6">
              Total Recoverable Value: ₹{INR.format(selectedDN.header.total_value)}
            </div>
            <div className="flex justify-end gap-2 print:hidden">
              <Button variant="outline" onClick={() => setShowPrintVoucher(false)}>Close</Button>
              <Button onClick={() => window.print()} className="gap-1"><Printer className="w-4 h-4" /> Print</Button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
