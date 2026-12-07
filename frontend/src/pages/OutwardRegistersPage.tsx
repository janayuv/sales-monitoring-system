import { useEffect, useMemo, useState } from "react";
import {
  createColumnHelper,
  flexRender,
  getCoreRowModel,
  type VisibilityState,
  useReactTable,
} from "@tanstack/react-table";
import { CheckCheck, ChevronLeft, ChevronRight, Edit3, Eye, FileSpreadsheet, History, Search, SlidersHorizontal, Trash2, X } from "lucide-react";
import { toast } from "sonner";
import {
  CustomerApi,
  InvoiceApi,
  type AuditLogRow,
  type CustomerMasterRow,
  type InvoiceDetails,
  type InvoiceFilter,
  type InvoiceItemUpdatePayload,
  type InvoicePageResult,
  type InvoiceSummary,
} from "@/lib/ipc";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";

const colHelper = createColumnHelper<InvoiceSummary>();

export function OutwardRegistersPage() {
  const [filter, setFilter] = useState<InvoiceFilter>({
    search_query: "",
    status_filter: "ALL",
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
    page_size: 50,
  });

  const [pageData, setPageData] = useState<InvoicePageResult | null>(null);
  const [selectedNos, setSelectedNos] = useState<Set<string>>(new Set());
  const [density, setDensity] = useState<"compact" | "normal" | "comfortable">("normal");
  const [columnVisibility, setColumnVisibility] = useState<VisibilityState>({});
  const [showColsMenu, setShowColsMenu] = useState(false);

  const [inspectDetails, setInspectDetails] = useState<InvoiceDetails | null>(null);
  const [auditLogs, setAuditLogs] = useState<AuditLogRow[]>([]);
  const [editingNumber, setEditingNumber] = useState<string | null>(null);
  const [bulkModalOpen, setBulkModalOpen] = useState(false);

  const load = async (f = filter) => {
    try {
      const res = await InvoiceApi.listPaginated(f);
      setPageData(res);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : String(err));
    }
  };

  useEffect(() => {
    const t = setTimeout(() => void load(filter), 180);
    return () => clearTimeout(t);
  }, [filter]);

  const rows = pageData?.rows ?? [];

  const toggleRow = (invNo: string) => {
    setSelectedNos((prev) => {
      const next = new Set(prev);
      if (next.has(invNo)) next.delete(invNo);
      else next.add(invNo);
      return next;
    });
  };

  const handleInspect = async (invNo: string) => {
    try {
      const [det, logs] = await Promise.all([
        InvoiceApi.getDetails(invNo),
        InvoiceApi.getAuditLogs("invoices", invNo),
      ]);
      setInspectDetails(det);
      setAuditLogs(logs || []);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : String(err));
    }
  };

  const handleStartEdit = async (invNo: string) => {
    try {
      await InvoiceApi.validateEditEligibility(invNo);
      setEditingNumber(invNo);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : String(err));
    }
  };

  const handleDelete = async (invNo: string) => {
    try {
      await InvoiceApi.deleteRecord(invNo);
      toast.success(`Deleted invoice ${invNo}`);
      await load();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : String(err));
    }
  };

  const columns = useMemo(
    () => [
      colHelper.display({
        id: "select",
        header: () => (
          <input
            type="checkbox"
            checked={rows.length > 0 && rows.every((r) => selectedNos.has(r.invoice_number))}
            onChange={(e) => {
              if (e.target.checked) setSelectedNos(new Set(rows.map((r) => r.invoice_number)));
              else setSelectedNos(new Set());
            }}
          />
        ),
        cell: ({ row }) => (
          <input
            type="checkbox"
            checked={selectedNos.has(row.original.invoice_number)}
            onChange={() => toggleRow(row.original.invoice_number)}
          />
        ),
      }),
      colHelper.accessor("invoice_number", {
        header: "Invoice No",
        cell: (i) => <span className="font-mono font-bold text-amber-400">{i.getValue()}</span>,
      }),
      colHelper.accessor("invoice_date", {
        header: "Date",
        cell: (i) => <span className="font-mono">{i.getValue()}</span>,
      }),
      colHelper.accessor("customer_name", { header: "Customer" }),
      colHelper.accessor("customer_code", {
        header: "Code",
        cell: (i) => <span className="font-mono text-slate-400">{i.getValue()}</span>,
      }),
      colHelper.accessor("item_count", {
        header: "Items",
        cell: (i) => <span className="font-mono">{i.getValue()}</span>,
      }),
      colHelper.accessor("total_taxable", {
        header: "Taxable (₹)",
        cell: (i) => <span className="font-mono">₹{i.getValue().toLocaleString("en-IN", { minimumFractionDigits: 2 })}</span>,
      }),
      colHelper.accessor("total_tax", {
        header: "Tax (₹)",
        cell: (i) => <span className="font-mono">₹{i.getValue().toLocaleString("en-IN", { minimumFractionDigits: 2 })}</span>,
      }),
      colHelper.accessor("total_value", {
        header: "Total (₹)",
        cell: (i) => (
          <span className="font-mono font-bold text-emerald-400">
            ₹{i.getValue().toLocaleString("en-IN", { minimumFractionDigits: 2 })}
          </span>
        ),
      }),
      colHelper.accessor("status", {
        header: "Status",
        cell: (i) => {
          const st = i.getValue();
          const cls =
            st === "Verified" || st === "Posted"
              ? "bg-emerald-500/15 text-emerald-300 border-emerald-500/30"
              : st === "Cancelled"
              ? "bg-rose-500/15 text-rose-300 border-rose-500/30"
              : "bg-amber-500/15 text-amber-300 border-amber-500/30";
          return <span className={`px-2 py-0.5 rounded-full text-[11px] border ${cls}`}>{st}</span>;
        },
      }),
      colHelper.display({
        id: "actions",
        header: "Actions",
        cell: ({ row }) => (
          <div className="flex gap-1">
            <Button size="sm" variant="ghost" onClick={() => void handleInspect(row.original.invoice_number)} title="Inspect">
              <Eye className="w-3.5 h-3.5" />
            </Button>
            <Button size="sm" variant="ghost" onClick={() => void handleStartEdit(row.original.invoice_number)} title="Edit">
              <Edit3 className="w-3.5 h-3.5" />
            </Button>
            {(row.original.status === "Draft" || row.original.status === "Imported") && (
              <Button size="sm" variant="ghost" onClick={() => void handleDelete(row.original.invoice_number)} title="Delete">
                <Trash2 className="w-3.5 h-3.5 text-rose-400" />
              </Button>
            )}
          </div>
        ),
      }),
    ],
    [rows, selectedNos]
  );

  const table = useReactTable({
    data: rows,
    columns,
    state: { columnVisibility },
    onColumnVisibilityChange: setColumnVisibility,
    getCoreRowModel: getCoreRowModel(),
  });

  const cellPad = density === "compact" ? "py-1.5 px-2.5" : density === "comfortable" ? "py-3.5 px-3.5" : "py-2.5 px-3";
  const summary = pageData?.summary;
  const totalPages = Math.max(1, Math.ceil((summary?.total_count ?? 0) / filter.page_size));

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-xl font-bold text-slate-100 flex items-center gap-2">
            <FileSpreadsheet className="w-5 h-5 text-amber-400" /> Outward Sales Invoice Register
          </h1>
          <p className="text-xs text-slate-400 mt-0.5">
            Server-paginated ledger with optimistic-locked controlled editing, bulk verification, and audit logging.
          </p>
        </div>

        <div className="flex items-center gap-2">
          {selectedNos.size > 0 && (
            <Button onClick={() => setBulkModalOpen(true)}>
              <CheckCheck className="w-4 h-4" /> Bulk Verify ({selectedNos.size})
            </Button>
          )}
          <select
            value={density}
            onChange={(e) => setDensity(e.target.value as "compact" | "normal" | "comfortable")}
            className="h-9 rounded-lg border border-slate-700 bg-slate-900 px-2.5 text-xs text-slate-200"
          >
            <option value="compact">Compact</option>
            <option value="normal">Standard</option>
            <option value="comfortable">Comfortable</option>
          </select>
          <div className="relative">
            <Button variant="secondary" onClick={() => setShowColsMenu(!showColsMenu)}>
              <SlidersHorizontal className="w-4 h-4" /> Columns
            </Button>
            {showColsMenu && (
              <div className="absolute right-0 mt-2 w-48 rounded-xl border border-slate-700 bg-slate-900 p-3 shadow-xl z-20 space-y-1.5 text-xs">
                {table
                  .getAllLeafColumns()
                  .filter((c) => c.getCanHide())
                  .map((col) => (
                    <label key={col.id} className="flex items-center gap-2 cursor-pointer text-slate-200">
                      <input type="checkbox" checked={col.getIsVisible()} onChange={col.getToggleVisibilityHandler()} />
                      <span>{String(col.columnDef.header ?? col.id)}</span>
                    </label>
                  ))}
              </div>
            )}
          </div>
        </div>
      </div>

      {summary && (
        <div className="grid grid-cols-2 md:grid-cols-5 gap-3 text-xs">
          <div className="p-3.5 rounded-xl bg-slate-900 border border-slate-800">
            <div className="text-slate-400">Filtered Invoices</div>
            <div className="text-lg font-bold font-mono">{summary.total_count}</div>
          </div>
          <div className="p-3.5 rounded-xl bg-slate-900 border border-slate-800">
            <div className="text-slate-400">Verified / Posted</div>
            <div className="text-lg font-bold font-mono text-emerald-400">{summary.verified_count}</div>
          </div>
          <div className="p-3.5 rounded-xl bg-slate-900 border border-slate-800">
            <div className="text-slate-400">Pending Verification</div>
            <div className="text-lg font-bold font-mono text-amber-400">{summary.pending_count}</div>
          </div>
          <div className="p-3.5 rounded-xl bg-slate-900 border border-slate-800">
            <div className="text-slate-400">Taxable Turnover</div>
            <div className="text-lg font-bold font-mono">
              ₹{summary.total_taxable.toLocaleString("en-IN", { minimumFractionDigits: 2 })}
            </div>
          </div>
          <div className="p-3.5 rounded-xl bg-slate-900 border border-slate-800">
            <div className="text-slate-400">Gross Invoice Value</div>
            <div className="text-lg font-bold font-mono text-emerald-400">
              ₹{summary.total_value.toLocaleString("en-IN", { minimumFractionDigits: 2 })}
            </div>
          </div>
        </div>
      )}

      <Card>
        <CardContent className="flex flex-wrap gap-3 items-end">
          <div className="flex-1 min-w-60 space-y-1">
            <label className="text-xs text-slate-400 font-semibold">Search (Invoice / Customer / Part / Supplier)</label>
            <div className="relative">
              <Search className="w-4 h-4 absolute left-3 top-2.5 text-slate-500" />
              <Input
                value={filter.search_query}
                onChange={(e) => setFilter((f) => ({ ...f, search_query: e.target.value, page: 1 }))}
                className="pl-9"
                placeholder="Search register..."
              />
            </div>
          </div>
          <div className="space-y-1">
            <label className="text-xs text-slate-400 font-semibold">Status</label>
            <select
              value={filter.status_filter}
              onChange={(e) => setFilter((f) => ({ ...f, status_filter: e.target.value, page: 1 }))}
              className="h-9 rounded-lg border border-slate-700 bg-slate-900 px-3 text-xs text-slate-100"
            >
              <option value="ALL">All Statuses</option>
              <option value="Imported">Imported</option>
              <option value="Draft">Draft</option>
              <option value="Verified">Verified</option>
              <option value="Posted">Posted</option>
              <option value="Cancelled">Cancelled</option>
            </select>
          </div>
          <div className="space-y-1">
            <label className="text-xs text-slate-400 font-semibold">From</label>
            <Input
              type="date"
              value={filter.date_from}
              onChange={(e) => setFilter((f) => ({ ...f, date_from: e.target.value, page: 1 }))}
            />
          </div>
          <div className="space-y-1">
            <label className="text-xs text-slate-400 font-semibold">To</label>
            <Input
              type="date"
              value={filter.date_to}
              onChange={(e) => setFilter((f) => ({ ...f, date_to: e.target.value, page: 1 }))}
            />
          </div>
        </CardContent>
      </Card>

      <Card>
        <CardContent className="p-0 overflow-x-auto">
          <table className="w-full text-left text-xs">
            <thead className="bg-slate-950 text-slate-400 uppercase border-b border-slate-800">
              {table.getHeaderGroups().map((hg) => (
                <tr key={hg.id}>
                  {hg.headers.map((h) => (
                    <th key={h.id} className={`${cellPad} font-semibold`}>
                      {flexRender(h.column.columnDef.header, h.getContext())}
                    </th>
                  ))}
                </tr>
              ))}
            </thead>
            <tbody className="divide-y divide-slate-800/80">
              {table.getRowModel().rows.length === 0 ? (
                <tr>
                  <td colSpan={columns.length} className="p-8 text-center text-slate-500">
                    No invoices match current filters.
                  </td>
                </tr>
              ) : (
                table.getRowModel().rows.map((row) => (
                  <tr key={row.id} className="hover:bg-slate-800/40">
                    {row.getVisibleCells().map((cell) => (
                      <td key={cell.id} className={cellPad}>
                        {flexRender(cell.column.columnDef.cell, cell.getContext())}
                      </td>
                    ))}
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </CardContent>
        <div className="flex items-center justify-between px-4 py-3 border-t border-slate-800 text-xs text-slate-400">
          <div>
            Page {filter.page} of {totalPages}
          </div>
          <div className="flex items-center gap-2">
            <Button
              size="sm"
              variant="secondary"
              disabled={filter.page <= 1}
              onClick={() => setFilter((f) => ({ ...f, page: Math.max(1, f.page - 1) }))}
            >
              <ChevronLeft className="w-4 h-4" /> Prev
            </Button>
            <Button
              size="sm"
              variant="secondary"
              disabled={filter.page >= totalPages}
              onClick={() => setFilter((f) => ({ ...f, page: f.page + 1 }))}
            >
              Next <ChevronRight className="w-4 h-4" />
            </Button>
          </div>
        </div>
      </Card>

      {inspectDetails && (
        <div className="fixed inset-0 z-50 bg-black/75 flex items-center justify-center p-4">
          <Card className="w-full max-w-4xl max-h-[90vh] flex flex-col">
            <CardHeader className="flex-row items-center justify-between space-y-0">
              <div>
                <CardTitle>
                  Invoice {inspectDetails.header.invoice_number} (v{inspectDetails.header.version})
                </CardTitle>
                <CardDescription>
                  {inspectDetails.header.customer_name} • Date: {inspectDetails.header.invoice_date} • Status: {inspectDetails.header.status}
                </CardDescription>
              </div>
              <button type="button" onClick={() => setInspectDetails(null)} className="text-slate-400 hover:text-white cursor-pointer">
                <X className="w-5 h-5" />
              </button>
            </CardHeader>
            <CardContent className="overflow-y-auto space-y-5 text-xs">
              <table className="w-full text-left border border-slate-800">
                <thead className="bg-slate-950 text-slate-400 uppercase border-b border-slate-800">
                  <tr>
                    <th className="p-2.5">Part Code</th>
                    <th className="p-2.5">HSN</th>
                    <th className="p-2.5 text-right">Qty</th>
                    <th className="p-2.5 text-right">Rate (₹)</th>
                    <th className="p-2.5 text-right">Taxable (₹)</th>
                    <th className="p-2.5 text-right">Total (₹)</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-slate-800">
                  {inspectDetails.items.map((it) => (
                    <tr key={it.id}>
                      <td className="p-2.5 font-mono font-bold text-amber-400">{it.part_code}</td>
                      <td className="p-2.5 font-mono">{it.hsn_code || "-"}</td>
                      <td className="p-2.5 text-right font-mono">{it.quantity}</td>
                      <td className="p-2.5 text-right font-mono">₹{it.rate_pre_unit.toFixed(2)}</td>
                      <td className="p-2.5 text-right font-mono">₹{it.assessable_value.toFixed(2)}</td>
                      <td className="p-2.5 text-right font-mono font-semibold">₹{it.total_value.toFixed(2)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>

              <div className="space-y-2">
                <div className="font-semibold flex items-center gap-1.5 text-slate-300">
                  <History className="w-4 h-4 text-amber-400" /> Audit History ({auditLogs.length})
                </div>
                <div className="bg-slate-950 rounded-lg border border-slate-800 p-3 space-y-1.5 font-mono max-h-40 overflow-y-auto">
                  {auditLogs.length === 0 ? (
                    <div className="text-slate-500">No mutation events logged yet.</div>
                  ) : (
                    auditLogs.map((l) => (
                      <div key={l.id}>
                        [{l.timestamp}] @{l.actor_username} • {l.user_action}: {l.new_value}
                      </div>
                    ))
                  )}
                </div>
              </div>
            </CardContent>
          </Card>
        </div>
      )}

      {editingNumber && (
        <InvoiceControlledEditModal
          invoiceNumber={editingNumber}
          onClose={() => setEditingNumber(null)}
          onSaved={async () => {
            setEditingNumber(null);
            await load();
          }}
        />
      )}

      {bulkModalOpen && (
        <div className="fixed inset-0 z-50 bg-black/75 flex items-center justify-center p-4">
          <Card className="w-full max-w-md">
            <CardHeader>
              <CardTitle>Confirm Bulk Verify ({selectedNos.size} selected)</CardTitle>
              <CardDescription>
                Only Imported or Draft invoices will transition to Verified. Already Verified or Cancelled invoices are skipped.
              </CardDescription>
            </CardHeader>
            <CardContent className="flex justify-end gap-2">
              <Button variant="secondary" onClick={() => setBulkModalOpen(false)}>
                Cancel
              </Button>
              <Button
                onClick={async () => {
                  try {
                    const res = await InvoiceApi.bulkVerify({
                      mode: "explicit",
                      invoice_numbers: Array.from(selectedNos),
                      excluded: [],
                      filter,
                    });
                    toast.success(`Verified ${res.updated} invoice(s) (${res.skipped} skipped)`);
                    setSelectedNos(new Set());
                    setBulkModalOpen(false);
                    await load();
                  } catch (err) {
                    toast.error(err instanceof Error ? err.message : String(err));
                  }
                }}
              >
                Verify Selected
              </Button>
            </CardContent>
          </Card>
        </div>
      )}
    </div>
  );
}

function InvoiceControlledEditModal({
  invoiceNumber,
  onClose,
  onSaved,
}: {
  invoiceNumber: string;
  onClose: () => void;
  onSaved: () => Promise<void>;
}) {
  const [customers, setCustomers] = useState<CustomerMasterRow[]>([]);
  const [version, setVersion] = useState(1);
  const [customerId, setCustomerId] = useState(0);
  const [status, setStatus] = useState("Imported");
  const [editReason, setEditReason] = useState("");
  const [items, setItems] = useState<InvoiceItemUpdatePayload[]>([]);

  useEffect(() => {
    Promise.all([CustomerApi.listCustomers(), InvoiceApi.getDetails(invoiceNumber)])
      .then(([custs, det]) => {
        setCustomers(custs || []);
        setVersion(det.header.version);
        setCustomerId(det.header.customer_id);
        setStatus(det.header.status);
        setItems(
          det.items.map((it) => ({
            id: it.id,
            part_code: it.part_code,
            description: it.description ?? "",
            hsn_code: it.hsn_code ?? "",
            uom_code: it.uom_code,
            quantity: it.quantity,
            rate_pre_unit: it.rate_pre_unit,
            cgst_rate: it.cgst_rate,
            sgst_rate: it.sgst_rate,
            igst_rate: it.igst_rate,
          }))
        );
      })
      .catch((err) => toast.error(err instanceof Error ? err.message : String(err)));
  }, [invoiceNumber]);

  const handleSave = async () => {
    if (!editReason.trim()) {
      toast.error("Please enter a mandatory Reason for Modification");
      return;
    }
    try {
      await InvoiceApi.updateRecord({
        invoice_number: invoiceNumber,
        expected_version: version,
        customer_id: customerId,
        place_of_supply: null,
        reverse_charge: "N",
        invoice_type: "Regular B2B",
        irn: null,
        irn_date: null,
        status,
        edit_reason: editReason.trim(),
        items,
      });
      toast.success(`Updated invoice ${invoiceNumber}`);
      await onSaved();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : String(err));
    }
  };

  return (
    <div className="fixed inset-0 z-50 bg-black/75 flex items-center justify-center p-4">
      <Card className="w-full max-w-4xl max-h-[90vh] flex flex-col">
        <CardHeader className="flex-row items-center justify-between space-y-0">
          <CardTitle>
            Controlled Edit: {invoiceNumber} <span className="text-xs font-mono text-amber-400">v{version}</span>
          </CardTitle>
          <button type="button" onClick={onClose} className="text-slate-400 hover:text-white cursor-pointer">
            <X className="w-5 h-5" />
          </button>
        </CardHeader>
        <CardContent className="overflow-y-auto space-y-4 text-xs">
          <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
            <div>
              <label className="font-semibold text-slate-300">Customer</label>
              <select
                value={customerId}
                onChange={(e) => setCustomerId(Number(e.target.value))}
                className="mt-1 w-full h-9 rounded-lg border border-slate-700 bg-slate-900 px-3 text-slate-100"
              >
                {customers.map((c) => (
                  <option key={c.id} value={c.id}>
                    {c.report_name} ({c.customer_code})
                  </option>
                ))}
              </select>
            </div>
            <div>
              <label className="font-semibold text-slate-300">Mandatory Audit Reason *</label>
              <Input
                value={editReason}
                onChange={(e) => setEditReason(e.target.value)}
                placeholder="Reason for modification"
                className="mt-1"
              />
            </div>
          </div>

          <div className="space-y-2">
            {items.map((it, idx) => (
              <div key={idx} className="grid grid-cols-6 gap-2 items-center bg-slate-950 p-2 rounded-lg border border-slate-800">
                <Input
                  value={it.part_code}
                  onChange={(e) =>
                    setItems((prev) => prev.map((x, i) => (i === idx ? { ...x, part_code: e.target.value } : x)))
                  }
                  placeholder="Part"
                  className="font-mono"
                />
                <Input
                  value={it.hsn_code}
                  onChange={(e) =>
                    setItems((prev) => prev.map((x, i) => (i === idx ? { ...x, hsn_code: e.target.value } : x)))
                  }
                  placeholder="HSN"
                  className="font-mono"
                />
                <Input
                  type="number"
                  step="any"
                  value={it.quantity}
                  onChange={(e) =>
                    setItems((prev) => prev.map((x, i) => (i === idx ? { ...x, quantity: Number(e.target.value) } : x)))
                  }
                  placeholder="Qty"
                />
                <Input
                  type="number"
                  step="0.01"
                  value={it.rate_pre_unit}
                  onChange={(e) =>
                    setItems((prev) =>
                      prev.map((x, i) => (i === idx ? { ...x, rate_pre_unit: Number(e.target.value) } : x))
                    )
                  }
                  placeholder="Rate"
                />
                <Input
                  type="number"
                  step="0.5"
                  value={it.igst_rate > 0 ? it.igst_rate : it.cgst_rate + it.sgst_rate}
                  onChange={(e) => {
                    const totGst = Number(e.target.value);
                    setItems((prev) =>
                      prev.map((x, i) =>
                        i === idx
                          ? x.igst_rate > 0
                            ? { ...x, igst_rate: totGst, cgst_rate: 0, sgst_rate: 0 }
                            : { ...x, cgst_rate: totGst / 2, sgst_rate: totGst / 2, igst_rate: 0 }
                          : x
                      )
                    );
                  }}
                  placeholder="GST %"
                />
                <Button
                  type="button"
                  size="sm"
                  variant="destructive"
                  disabled={items.length <= 1}
                  onClick={() => setItems((prev) => prev.filter((_, i) => i !== idx))}
                >
                  Remove
                </Button>
              </div>
            ))}
          </div>

          <div className="flex justify-end gap-2 pt-2 border-t border-slate-800">
            <Button variant="secondary" onClick={onClose}>
              Cancel
            </Button>
            <Button onClick={() => void handleSave()}>Save Invoice Revision</Button>
          </div>
        </CardContent>
      </Card>
    </div>
  );
}
