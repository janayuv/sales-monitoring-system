import { useCallback, useEffect, useMemo, useState } from "react";
import { toast } from "sonner";
import {
  CheckCircle2,
  Download,
  Edit3,
  FileJson,
  FileMinus,
  Plus,
  Printer,
  RotateCcw,
  Send,
  Trash2,
  X,
  XCircle,
} from "lucide-react";
import {
  CreditNoteApi,
  InvoiceApi,
  type CreditNoteDetails,
  type CreditNoteListRow,
  type InvoiceSummary,
} from "@/lib/ipc";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";

const INR = new Intl.NumberFormat("en-IN", { minimumFractionDigits: 2, maximumFractionDigits: 2 });

function roundPaise(v: number): number {
  return Math.round(v * 100) / 100;
}

function getPrintWatermark(d: CreditNoteDetails): { text: string; colorClass: string } {
  if (d.header.is_deleted) return { text: "DELETED", colorClass: "text-rose-500/20 border-rose-500/30" };
  if (d.header.status === "Draft") return { text: "DRAFT", colorClass: "text-slate-400/20 border-slate-400/30" };
  if (d.header.status === "Review") return { text: "UNDER REVIEW", colorClass: "text-amber-500/20 border-amber-500/30" };
  if (d.header.print_count === 0) return { text: "ORIGINAL", colorClass: "text-emerald-500/15 border-emerald-500/30" };
  return { text: `REPRINT #${d.header.print_count}`, colorClass: "text-sky-500/20 border-sky-500/30" };
}

export function CreditNotesPage() {
  const [rows, setRows] = useState<CreditNoteListRow[]>([]);
  const [includeDeleted, setIncludeDeleted] = useState(false);
  const [search, setSearch] = useState("");
  const [selected, setSelected] = useState<CreditNoteDetails | null>(null);
  const [loading, setLoading] = useState(false);

  // Modals
  const [showGenerate, setShowGenerate] = useState(false);
  const [cancelledInvoices, setCancelledInvoices] = useState<InvoiceSummary[]>([]);
  const [genInvNo, setGenInvNo] = useState("");
  const [genDate, setGenDate] = useState(new Date().toISOString().slice(0, 10));
  const [genReason, setGenReason] = useState("Quality Return");
  const [genRemarks, setGenRemarks] = useState("");

  const [showEdit, setShowEdit] = useState(false);
  const [editNewNo, setEditNewNo] = useState("");
  const [editDate, setEditDate] = useState("");
  const [editReason, setEditReason] = useState("");
  const [editRemarks, setEditRemarks] = useState("");
  const [editItems, setEditItems] = useState<{ invoice_item_id: number; part_code: string; origQty: number; origRate: number; quantity: number; rate_pre_unit: number; gstPct: number }[]>([]);

  const [showDelete, setShowDelete] = useState(false);
  const [deleteTyped, setDeleteTyped] = useState("");

  const [showPrint, setShowPrint] = useState(false);

  const loadList = useCallback(async () => {
    setLoading(true);
    try {
      const data = await CreditNoteApi.list(includeDeleted);
      setRows(data ?? []);
    } catch (err) {
      toast.error(String(err));
    } finally {
      setLoading(false);
    }
  }, [includeDeleted]);

  useEffect(() => {
    void loadList();
  }, [loadList]);

  const openDetails = async (cnNo: string) => {
    try {
      const d = await CreditNoteApi.getDetails(cnNo);
      setSelected(d);
    } catch (err) {
      toast.error(String(err));
    }
  };

  const openGenerateModal = async () => {
    try {
      const page = await InvoiceApi.listPaginated({
        search_query: "",
        status_filter: "Cancelled",
        statuses: [],
        customer_id: null,
        supplier_id: null,
        date_from: "",
        date_to: "",
        min_value: null,
        max_value: null,
        sort_by: "invoice_date",
        sort_dir: "DESC",
        page: 1,
        page_size: 100,
      });
      const list = page.rows ?? [];
      setCancelledInvoices(list);
      setGenInvNo(list[0]?.invoice_number ?? "");
      setShowGenerate(true);
    } catch (err) {
      toast.error(String(err));
    }
  };

  const handleGenerate = async () => {
    if (!genInvNo) {
      toast.error("Select a Cancelled invoice first");
      return;
    }
    try {
      const created = await CreditNoteApi.generate(genInvNo, genDate, genRemarks || null, genReason || null);
      toast.success(`Generated ${created.header.credit_note_number}`);
      setShowGenerate(false);
      setSelected(created);
      await loadList();
    } catch (err) {
      toast.error(String(err));
    }
  };

  const openEditModal = () => {
    if (!selected) return;
    setEditNewNo(selected.header.credit_note_number);
    setEditDate(selected.header.credit_note_date);
    setEditReason(selected.header.reason ?? "");
    setEditRemarks(selected.header.remarks ?? "");
    setEditItems(
      selected.items.map((it) => ({
        invoice_item_id: it.invoice_item_id,
        part_code: it.part_code,
        origQty: it.original_quantity,
        origRate: it.original_rate_pre_unit,
        quantity: it.quantity,
        rate_pre_unit: it.rate_pre_unit,
        gstPct: it.cgst_rate + it.sgst_rate + it.igst_rate,
      }))
    );
    setShowEdit(true);
  };

  const handleSaveEdit = async () => {
    if (!selected) return;
    if (!editReason.trim()) {
      toast.error("Reason for Credit Note edit is required");
      return;
    }
    for (const it of editItems) {
      if (it.quantity <= 0 || it.quantity > it.origQty) {
        toast.error(`Quantity for ${it.part_code} must be > 0 and ≤ ${it.origQty}`);
        return;
      }
      if (it.rate_pre_unit < 0 || it.rate_pre_unit > it.origRate) {
        toast.error(`Rate for ${it.part_code} must be ≥ 0 and ≤ ₹${it.origRate}`);
        return;
      }
    }
    try {
      const updated = await CreditNoteApi.updateRecord({
        credit_note_number: selected.header.credit_note_number,
        new_credit_note_number:
          editNewNo.trim() && editNewNo.trim() !== selected.header.credit_note_number ? editNewNo.trim() : null,
        credit_note_date: editDate,
        reason: editReason.trim(),
        remarks: editRemarks.trim() ? editRemarks.trim() : null,
        items: editItems.map((it) => ({
          invoice_item_id: it.invoice_item_id,
          quantity: it.quantity,
          rate_pre_unit: it.rate_pre_unit,
        })),
        expected_revision_no: selected.header.revision_no,
      });
      toast.success(`Saved revision #${updated.header.revision_no}`);
      setSelected(updated);
      setShowEdit(false);
      await loadList();
    } catch (err) {
      toast.error(String(err));
    }
  };

  const runTransition = async (fn: (cnNo: string) => Promise<CreditNoteDetails>, label: string) => {
    if (!selected) return;
    try {
      const updated = await fn(selected.header.credit_note_number);
      setSelected(updated);
      toast.success(label);
      await loadList();
    } catch (err) {
      toast.error(String(err));
    }
  };

  const handleConfirmDelete = async () => {
    if (!selected) return;
    try {
      await CreditNoteApi.softDelete(selected.header.credit_note_number, deleteTyped.trim());
      toast.success(`Soft-deleted ${selected.header.credit_note_number} and reverted invoice status to Cancelled`);
      setShowDelete(false);
      setDeleteTyped("");
      setSelected(null);
      await loadList();
    } catch (err) {
      toast.error(String(err));
    }
  };

  const handleExportEInvoice = async (cnNo: string) => {
    try {
      const count = await CreditNoteApi.exportEInvoiceJSON([cnNo]);
      if (count > 0) toast.success(`Exported ${count} Credit Note E-Invoice JSON payload`);
    } catch (err) {
      toast.error(String(err));
    }
  };

  const handleExportXLSX = async (cnNo: string) => {
    try {
      const dest = await CreditNoteApi.exportXLSX(cnNo);
      if (dest) toast.success(`Saved Excel workbook: ${dest}`);
    } catch (err) {
      toast.error(String(err));
    }
  };

  const handlePrint = async () => {
    if (!selected) return;
    try {
      const cnt = await CreditNoteApi.logPrint(selected.header.credit_note_number, "PrintDialogInvoked");
      setSelected({ ...selected, header: { ...selected.header, print_count: cnt } });
      await loadList();
      window.print();
    } catch (err) {
      toast.error(String(err));
    }
  };

  const filtered = useMemo(() => {
    const q = search.trim().toLowerCase();
    return rows.filter(
      (r) =>
        !q ||
        r.credit_note_number.toLowerCase().includes(q) ||
        r.invoice_number.toLowerCase().includes(q) ||
        r.customer_name.toLowerCase().includes(q)
    );
  }, [rows, search]);

  const kpis = useMemo(() => {
    const active = filtered.filter((r) => !r.is_deleted);
    return {
      count: active.length,
      taxable: active.reduce((a, b) => a + b.total_taxable, 0),
      tax: active.reduce((a, b) => a + b.total_tax, 0),
      value: active.reduce((a, b) => a + b.total_value, 0),
    };
  }, [filtered]);

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4 print:hidden">
        <div>
          <h1 className="text-xl font-bold text-slate-100 flex items-center gap-2">
            <FileMinus className="w-5 h-5 text-amber-400" />
            Customer Credit Notes
          </h1>
          <p className="text-xs text-slate-400 mt-1">
            Frozen-snapshot Credit Notes from Cancelled invoices, controlled bounds, approval workflow, E-Invoice JSON & print watermarks.
          </p>
        </div>
        <Button onClick={openGenerateModal} className="gap-2 bg-amber-600 hover:bg-amber-500 text-slate-950 font-semibold">
          <Plus className="w-4 h-4" /> Generate from Cancelled Invoice
        </Button>
      </div>

      {/* KPI Cards */}
      <div className="grid grid-cols-2 lg:grid-cols-4 gap-4 print:hidden">
        <Card>
          <CardHeader className="pb-1">
            <CardDescription>Active Credit Notes</CardDescription>
            <CardTitle className="text-2xl">{kpis.count}</CardTitle>
          </CardHeader>
        </Card>
        <Card>
          <CardHeader className="pb-1">
            <CardDescription>Taxable Credit Value</CardDescription>
            <CardTitle className="text-2xl">₹{INR.format(kpis.taxable)}</CardTitle>
          </CardHeader>
        </Card>
        <Card>
          <CardHeader className="pb-1">
            <CardDescription>Total GST Reversed</CardDescription>
            <CardTitle className="text-2xl">₹{INR.format(kpis.tax)}</CardTitle>
          </CardHeader>
        </Card>
        <Card>
          <CardHeader className="pb-1">
            <CardDescription>Grand Total</CardDescription>
            <CardTitle className="text-2xl text-amber-400">₹{INR.format(kpis.value)}</CardTitle>
          </CardHeader>
        </Card>
      </div>

      {/* Filter Bar + Register Table */}
      <Card className="print:hidden">
        <CardHeader className="pb-3 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
          <div className="flex items-center gap-3 flex-1">
            <Input
              placeholder="Search Credit Note #, Invoice #, Customer..."
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              className="max-w-sm"
            />
            <label className="flex items-center gap-2 text-xs text-slate-300 cursor-pointer">
              <input
                type="checkbox"
                checked={includeDeleted}
                onChange={(e) => setIncludeDeleted(e.target.checked)}
                className="rounded border-slate-700"
              />
              Show Soft-Deleted
            </label>
          </div>
          <Button variant="outline" size="sm" onClick={loadList} disabled={loading}>
            Refresh
          </Button>
        </CardHeader>
        <CardContent>
          <div className="overflow-x-auto">
            <table className="w-full text-xs text-left">
              <thead>
                <tr className="border-b border-slate-800 text-slate-400">
                  <th className="py-2 px-2">CN Number</th>
                  <th className="py-2 px-2">Invoice #</th>
                  <th className="py-2 px-2">Customer</th>
                  <th className="py-2 px-2">Date</th>
                  <th className="py-2 px-2">Status</th>
                  <th className="py-2 px-2 text-right">Taxable</th>
                  <th className="py-2 px-2 text-right">GST</th>
                  <th className="py-2 px-2 text-right">Total</th>
                  <th className="py-2 px-2 text-center">Rev / Prints</th>
                </tr>
              </thead>
              <tbody>
                {filtered.length === 0 ? (
                  <tr>
                    <td colSpan={9} className="py-8 text-center text-slate-500">
                      No Credit Notes match the current filter.
                    </td>
                  </tr>
                ) : (
                  filtered.map((r) => (
                    <tr
                      key={r.id}
                      onClick={() => openDetails(r.credit_note_number)}
                      className={`border-b border-slate-800/60 cursor-pointer hover:bg-slate-800/40 ${
                        selected?.header.credit_note_number === r.credit_note_number ? "bg-amber-950/30" : ""
                      } ${r.is_deleted ? "opacity-55 line-through" : ""}`}
                    >
                      <td className="py-2 px-2 font-mono font-medium text-amber-300">{r.credit_note_number}</td>
                      <td className="py-2 px-2 font-mono">{r.invoice_number}</td>
                      <td className="py-2 px-2">{r.customer_name}</td>
                      <td className="py-2 px-2">{r.credit_note_date}</td>
                      <td className="py-2 px-2">
                        <span className="px-2 py-0.5 rounded bg-slate-800 text-slate-200">
                          {r.is_deleted ? "DELETED" : r.status}
                        </span>
                      </td>
                      <td className="py-2 px-2 text-right">₹{INR.format(r.total_taxable)}</td>
                      <td className="py-2 px-2 text-right">₹{INR.format(r.total_tax)}</td>
                      <td className="py-2 px-2 text-right font-semibold">₹{INR.format(r.total_value)}</td>
                      <td className="py-2 px-2 text-center font-mono">
                        v{r.revision_no} / {r.print_count}x
                      </td>
                    </tr>
                  ))
                )}
              </tbody>
            </table>
          </div>
        </CardContent>
      </Card>

      {/* Details & Workflow Inspector */}
      {selected && (
        <Card className="border-amber-500/30 print:hidden">
          <CardHeader className="flex flex-col md:flex-row md:items-center justify-between gap-4">
            <div>
              <CardTitle className="text-base flex items-center gap-2">
                {selected.header.credit_note_number}
                <span className="text-xs px-2 py-0.5 rounded bg-slate-800 font-normal">
                  {selected.header.is_deleted ? "DELETED" : selected.header.status} • Rev {selected.header.revision_no}
                </span>
              </CardTitle>
              <CardDescription>
                Original Invoice: {selected.header.invoice_number} • Buyer: {selected.header.frozen_customer_name ?? "—"} (
                {selected.header.frozen_customer_gstin ?? "Unregistered"}) • Reason: {selected.header.reason ?? "—"}
              </CardDescription>
            </div>
            <div className="flex flex-wrap gap-2">
              {selected.capabilities.can_edit && (
                <Button size="sm" variant="outline" onClick={openEditModal} className="gap-1">
                  <Edit3 className="w-3.5 h-3.5" /> Edit
                </Button>
              )}
              {selected.capabilities.can_submit && (
                <Button size="sm" variant="outline" onClick={() => runTransition(CreditNoteApi.submitForReview, "Submitted for Review")} className="gap-1">
                  <Send className="w-3.5 h-3.5" /> Submit Review
                </Button>
              )}
              {selected.capabilities.can_reject && (
                <Button size="sm" variant="outline" onClick={() => runTransition(CreditNoteApi.rejectToDraft, "Returned to Draft")} className="gap-1">
                  <XCircle className="w-3.5 h-3.5" /> Return Draft
                </Button>
              )}
              {selected.capabilities.can_approve && (
                <Button size="sm" onClick={() => runTransition(CreditNoteApi.approve, "Approved Credit Note")} className="gap-1 bg-emerald-600 hover:bg-emerald-500">
                  <CheckCircle2 className="w-3.5 h-3.5" /> Approve
                </Button>
              )}
              {selected.capabilities.can_export && (
                <>
                  <Button size="sm" variant="outline" onClick={() => handleExportXLSX(selected.header.credit_note_number)} className="gap-1">
                    <Download className="w-3.5 h-3.5" /> Excel
                  </Button>
                  <Button size="sm" variant="outline" onClick={() => handleExportEInvoice(selected.header.credit_note_number)} className="gap-1">
                    <FileJson className="w-3.5 h-3.5" /> E-Invoice JSON
                  </Button>
                  {selected.header.status === "Approved" && (
                    <Button size="sm" variant="outline" onClick={() => runTransition(CreditNoteApi.markExported, "Marked Exported")}>
                      Mark Exported
                    </Button>
                  )}
                </>
              )}
              <Button size="sm" variant="outline" onClick={() => setShowPrint(true)} className="gap-1">
                <Printer className="w-3.5 h-3.5" /> Print Voucher
              </Button>
              {selected.capabilities.can_delete && (
                <Button
                  size="sm"
                  variant="outline"
                  onClick={() => {
                    setDeleteTyped("");
                    setShowDelete(true);
                  }}
                  className="gap-1 text-rose-400 border-rose-500/40"
                >
                  <Trash2 className="w-3.5 h-3.5" /> Delete
                </Button>
              )}
              {selected.capabilities.can_restore && (
                <Button size="sm" variant="outline" onClick={() => runTransition(CreditNoteApi.restore, "Restored Credit Note")} className="gap-1 text-emerald-400">
                  <RotateCcw className="w-3.5 h-3.5" /> Restore
                </Button>
              )}
            </div>
          </CardHeader>
          <CardContent>
            <table className="w-full text-xs">
              <thead>
                <tr className="border-b border-slate-800 text-slate-400">
                  <th className="py-2 text-left">Part Code</th>
                  <th className="py-2 text-left">UOM</th>
                  <th className="py-2 text-right">Orig Qty</th>
                  <th className="py-2 text-right">CN Qty</th>
                  <th className="py-2 text-right">CN Rate</th>
                  <th className="py-2 text-right">Taxable</th>
                  <th className="py-2 text-right">CGST</th>
                  <th className="py-2 text-right">SGST</th>
                  <th className="py-2 text-right">IGST</th>
                  <th className="py-2 text-right">Total</th>
                </tr>
              </thead>
              <tbody>
                {selected.items.map((it) => (
                  <tr key={it.id} className="border-b border-slate-800/50">
                    <td className="py-2 font-mono">{it.part_code}</td>
                    <td className="py-2">{it.frozen_unit_of_measure}</td>
                    <td className="py-2 text-right text-slate-400">{it.original_quantity}</td>
                    <td className="py-2 text-right">{it.quantity}</td>
                    <td className="py-2 text-right">₹{INR.format(it.rate_pre_unit)}</td>
                    <td className="py-2 text-right">₹{INR.format(it.assessable_value)}</td>
                    <td className="py-2 text-right">₹{INR.format(it.cgst_amount)}</td>
                    <td className="py-2 text-right">₹{INR.format(it.sgst_amount)}</td>
                    <td className="py-2 text-right">₹{INR.format(it.igst_amount)}</td>
                    <td className="py-2 text-right font-semibold">₹{INR.format(it.total_value)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </CardContent>
        </Card>
      )}

      {/* Generate Credit Note Modal */}
      {showGenerate && (
        <div className="fixed inset-0 bg-black/70 flex items-center justify-center z-50 p-4">
          <Card className="w-full max-w-md">
            <CardHeader className="flex flex-row items-center justify-between">
              <CardTitle className="text-base">Generate Credit Note</CardTitle>
              <button onClick={() => setShowGenerate(false)} aria-label="Close"><X className="w-4 h-4" /></button>
            </CardHeader>
            <CardContent className="space-y-3 text-xs">
              <div>
                <label className="block text-slate-400 mb-1">Cancelled Invoice</label>
                <select
                  value={genInvNo}
                  onChange={(e) => setGenInvNo(e.target.value)}
                  className="w-full bg-slate-950 border border-slate-700 rounded px-2.5 py-2 text-slate-100"
                >
                  {cancelledInvoices.length === 0 ? (
                    <option value="">No Cancelled invoices available</option>
                  ) : (
                    cancelledInvoices.map((inv) => (
                      <option key={inv.id} value={inv.invoice_number}>
                        {inv.invoice_number} — {inv.customer_name} (₹{INR.format(inv.total_value)})
                      </option>
                    ))
                  )}
                </select>
              </div>
              <div>
                <label className="block text-slate-400 mb-1">Credit Note Date</label>
                <Input type="date" value={genDate} onChange={(e) => setGenDate(e.target.value)} />
              </div>
              <div>
                <label className="block text-slate-400 mb-1">Reason</label>
                <Input value={genReason} onChange={(e) => setGenReason(e.target.value)} />
              </div>
              <div>
                <label className="block text-slate-400 mb-1">Remarks</label>
                <Input value={genRemarks} onChange={(e) => setGenRemarks(e.target.value)} placeholder="Optional remarks" />
              </div>
              <div className="flex justify-end gap-2 pt-2">
                <Button variant="outline" onClick={() => setShowGenerate(false)}>Cancel</Button>
                <Button onClick={handleGenerate}>Create Draft CN</Button>
              </div>
            </CardContent>
          </Card>
        </div>
      )}

      {/* Controlled Edit Modal */}
      {showEdit && selected && (
        <div className="fixed inset-0 bg-black/70 flex items-center justify-center z-50 p-4">
          <Card className="w-full max-w-3xl max-h-[90vh] overflow-y-auto">
            <CardHeader className="flex flex-row items-center justify-between">
              <CardTitle className="text-base">Edit Credit Note {selected.header.credit_note_number}</CardTitle>
              <button onClick={() => setShowEdit(false)} aria-label="Close"><X className="w-4 h-4" /></button>
            </CardHeader>
            <CardContent className="space-y-4 text-xs">
              <div className="grid grid-cols-1 sm:grid-cols-3 gap-3">
                <div>
                  <label className="block text-slate-400 mb-1">Credit Note #</label>
                  <Input value={editNewNo} onChange={(e) => setEditNewNo(e.target.value)} />
                </div>
                <div>
                  <label className="block text-slate-400 mb-1">Date</label>
                  <Input type="date" value={editDate} onChange={(e) => setEditDate(e.target.value)} />
                </div>
                <div>
                  <label className="block text-slate-400 mb-1">Reason (Required)</label>
                  <Input value={editReason} onChange={(e) => setEditReason(e.target.value)} />
                </div>
              </div>
              <div>
                <label className="block text-slate-400 mb-1">Remarks</label>
                <Input value={editRemarks} onChange={(e) => setEditRemarks(e.target.value)} />
              </div>
              <table className="w-full text-xs">
                <thead>
                  <tr className="border-b border-slate-800 text-slate-400">
                    <th className="py-2 text-left">Part</th>
                    <th className="py-2 text-right">Max Qty</th>
                    <th className="py-2 text-right">Qty</th>
                    <th className="py-2 text-right">Max Rate</th>
                    <th className="py-2 text-right">Rate</th>
                    <th className="py-2 text-right">Est. Total</th>
                  </tr>
                </thead>
                <tbody>
                  {editItems.map((it, idx) => {
                    const tax = roundPaise(it.quantity * it.rate_pre_unit);
                    const total = roundPaise(tax * (1 + it.gstPct / 100));
                    return (
                      <tr key={it.invoice_item_id} className="border-b border-slate-800/50">
                        <td className="py-2 font-mono">{it.part_code}</td>
                        <td className="py-2 text-right text-slate-400">{it.origQty}</td>
                        <td className="py-2 text-right w-28">
                          <Input
                            type="number"
                            step="0.01"
                            aria-label={`Qty ${it.part_code}`}
                            value={it.quantity}
                            onChange={(e) => {
                              const next = [...editItems];
                              next[idx] = { ...it, quantity: Number(e.target.value) };
                              setEditItems(next);
                            }}
                          />
                        </td>
                        <td className="py-2 text-right text-slate-400">₹{it.origRate}</td>
                        <td className="py-2 text-right w-32">
                          <Input
                            type="number"
                            step="0.01"
                            aria-label={`Rate ${it.part_code}`}
                            value={it.rate_pre_unit}
                            onChange={(e) => {
                              const next = [...editItems];
                              next[idx] = { ...it, rate_pre_unit: Number(e.target.value) };
                              setEditItems(next);
                            }}
                          />
                        </td>
                        <td className="py-2 text-right font-semibold">₹{INR.format(total)}</td>
                      </tr>
                    );
                  })}
                </tbody>
              </table>
              <div className="flex justify-end gap-2">
                <Button variant="outline" onClick={() => setShowEdit(false)}>Cancel</Button>
                <Button onClick={handleSaveEdit}>Save Controlled Edit</Button>
              </div>
            </CardContent>
          </Card>
        </div>
      )}

      {/* Typed Confirmation Soft Delete Modal */}
      {showDelete && selected && (
        <div className="fixed inset-0 bg-black/70 flex items-center justify-center z-50 p-4">
          <Card className="w-full max-w-md border-rose-500/40">
            <CardHeader>
              <CardTitle className="text-base text-rose-400">Confirm Credit Note Soft Delete</CardTitle>
              <CardDescription>
                Type <span className="font-mono text-slate-100">{selected.header.credit_note_number}</span> to confirm soft deletion.
                This will revert invoice <span className="font-mono">{selected.header.invoice_number}</span> back to Cancelled.
              </CardDescription>
            </CardHeader>
            <CardContent className="space-y-3">
              <Input
                placeholder={`Type ${selected.header.credit_note_number}`}
                value={deleteTyped}
                onChange={(e) => setDeleteTyped(e.target.value)}
              />
              <div className="flex justify-end gap-2">
                <Button variant="outline" onClick={() => setShowDelete(false)}>Cancel</Button>
                <Button
                  disabled={deleteTyped.trim() !== selected.header.credit_note_number}
                  onClick={handleConfirmDelete}
                  className="bg-rose-600 hover:bg-rose-500"
                >
                  Confirm Delete
                </Button>
              </div>
            </CardContent>
          </Card>
        </div>
      )}

      {/* Printable Voucher Preview Modal */}
      {showPrint && selected && (() => {
        const wm = getPrintWatermark(selected);
        return (
          <div className="fixed inset-0 bg-black/80 flex items-center justify-center z-50 p-4 overflow-y-auto print:static print:bg-white print:p-0">
            <div className="relative bg-white text-slate-900 w-full max-w-4xl rounded-lg p-8 shadow-2xl print:shadow-none">
              <div className={`pointer-events-none select-none fixed inset-0 flex items-center justify-center text-6xl font-black tracking-widest -rotate-12 ${wm.colorClass}`}>
                {wm.text}
              </div>
              <div className="flex justify-between items-start border-b border-slate-300 pb-4 mb-4">
                <div>
                  <h2 className="text-xl font-bold">{selected.header.frozen_company_name ?? "Seller Company"}</h2>
                  <p className="text-xs text-slate-600">{selected.header.frozen_company_address}</p>
                  <p className="text-xs font-mono">GSTIN: {selected.header.frozen_company_gstin ?? "—"}</p>
                </div>
                <div className="text-right">
                  <div className="text-lg font-bold">CREDIT NOTE (GST)</div>
                  <div className="text-sm font-mono font-semibold">{selected.header.credit_note_number}</div>
                  <div className="text-xs">Date: {selected.header.credit_note_date} • Ref Inv: {selected.header.invoice_number}</div>
                </div>
              </div>
              <div className="mb-4 text-xs">
                <strong>Buyer:</strong> {selected.header.frozen_customer_name} • GSTIN: {selected.header.frozen_customer_gstin ?? "—"} • POS:{" "}
                {selected.header.frozen_place_of_supply ?? "—"}
              </div>
              <table className="w-full text-xs border border-slate-300 mb-4">
                <thead className="bg-slate-100">
                  <tr>
                    <th className="p-2 text-left border">Part Code</th>
                    <th className="p-2 text-right border">Qty</th>
                    <th className="p-2 text-right border">Rate</th>
                    <th className="p-2 text-right border">Taxable</th>
                    <th className="p-2 text-right border">CGST</th>
                    <th className="p-2 text-right border">SGST</th>
                    <th className="p-2 text-right border">IGST</th>
                    <th className="p-2 text-right border">Total</th>
                  </tr>
                </thead>
                <tbody>
                  {selected.items.map((it) => (
                    <tr key={it.id}>
                      <td className="p-2 border font-mono">{it.part_code}</td>
                      <td className="p-2 border text-right">{it.quantity}</td>
                      <td className="p-2 border text-right">{INR.format(it.rate_pre_unit)}</td>
                      <td className="p-2 border text-right">{INR.format(it.assessable_value)}</td>
                      <td className="p-2 border text-right">{INR.format(it.cgst_amount)}</td>
                      <td className="p-2 border text-right">{INR.format(it.sgst_amount)}</td>
                      <td className="p-2 border text-right">{INR.format(it.igst_amount)}</td>
                      <td className="p-2 border text-right font-semibold">{INR.format(it.total_value)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
              <div className="text-right text-sm font-bold mb-6">
                Total Credit Value: ₹{INR.format(selected.tax_summary.total_value)}
              </div>
              <div className="flex justify-end gap-2 print:hidden">
                <Button variant="outline" onClick={() => setShowPrint(false)}>Close</Button>
                <Button onClick={handlePrint} className="gap-1"><Printer className="w-4 h-4" /> Print & Increment Count</Button>
              </div>
            </div>
          </div>
        );
      })()}
    </div>
  );
}
