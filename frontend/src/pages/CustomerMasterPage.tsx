import { useEffect, useMemo, useState } from "react";
import {
  createColumnHelper,
  flexRender,
  getCoreRowModel,
  getPaginationRowModel,
  getSortedRowModel,
  type SortingState,
  useReactTable,
} from "@tanstack/react-table";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { Download, Plus, Search, Upload, Users, X, CheckCircle2 } from "lucide-react";
import { toast } from "sonner";
import {
  CustomerApi,
  type CustomerCategory,
  type CustomerImportPreview,
  type CustomerMasterRow,
} from "@/lib/ipc";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";

const customerSchema = z.object({
  customer_code: z.string().trim().min(1, "Customer code is required"),
  report_name: z.string().trim().min(1, "Report name is required"),
  tally_name: z.string(),
  legal_name: z.string(),
  gstin: z.string(),
  address1: z.string(),
  address2: z.string(),
  location: z.string(),
  pincode: z.string(),
  state_code: z.string(),
  place_of_supply: z.string(),
  phone: z.string(),
  email: z.string(),
  category_name: z.string(),
  remarks: z.string(),
  status: z.enum(["Approved", "Pending_Review"]),
});

type CustomerFormValues = z.infer<typeof customerSchema>;
const colHelper = createColumnHelper<CustomerMasterRow>();

export function CustomerMasterPage() {
  const [rows, setRows] = useState<CustomerMasterRow[]>([]);
  const [categories, setCategories] = useState<CustomerCategory[]>([]);
  const [search, setSearch] = useState("");
  const [matchFilter, setMatchFilter] = useState<string>("ALL");
  const [sorting, setSorting] = useState<SortingState>([]);
  const [editing, setEditing] = useState<CustomerMasterRow | null | undefined>(undefined);
  const [newCategoryName, setNewCategoryName] = useState("");
  const [showImport, setShowImport] = useState(false);
  const [importPath, setImportPath] = useState("");
  const [importPreview, setImportPreview] = useState<CustomerImportPreview | null>(null);

  const load = async () => {
    try {
      const [custs, cats] = await Promise.all([CustomerApi.listCustomers(), CustomerApi.listCategories()]);
      setRows(custs || []);
      setCategories(cats || []);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : String(err));
    }
  };

  useEffect(() => {
    void load();
  }, []);

  const kpis = useMemo(() => {
    let complete = 0;
    let incomplete = 0;
    let needsTally = 0;
    for (const r of rows) {
      if (r.match_status === "Complete") complete++;
      else if (r.match_status === "Incomplete") incomplete++;
      else needsTally++;
    }
    return { total: rows.length, complete, incomplete, needsTally };
  }, [rows]);

  const filtered = useMemo(() => {
    const q = search.trim().toLowerCase();
    return rows.filter((r) => {
      if (matchFilter !== "ALL" && r.match_status !== matchFilter) return false;
      if (!q) return true;
      return (
        r.customer_code.toLowerCase().includes(q) ||
        r.report_name.toLowerCase().includes(q) ||
        (r.gstin ?? "").toLowerCase().includes(q) ||
        (r.tally_name ?? "").toLowerCase().includes(q)
      );
    });
  }, [rows, search, matchFilter]);

  const columns = useMemo(
    () => [
      colHelper.accessor("customer_code", {
        header: "Code",
        cell: (info) => <span className="font-mono font-bold text-amber-400">{info.getValue()}</span>,
      }),
      colHelper.accessor("report_name", { header: "Report Name" }),
      colHelper.accessor("tally_name", {
        header: "Tally Name",
        cell: (info) => info.getValue() || <span className="text-slate-500 italic">Unmapped</span>,
      }),
      colHelper.accessor("gstin", {
        header: "GSTIN",
        cell: (info) => <span className="font-mono">{info.getValue() || "-"}</span>,
      }),
      colHelper.accessor("category_name", {
        header: "Category",
        cell: (info) => info.getValue() || "Uncategorized",
      }),
      colHelper.accessor("match_status", {
        header: "Completeness",
        cell: (info) => {
          const val = info.getValue();
          const cls =
            val === "Complete"
              ? "bg-emerald-500/15 text-emerald-300 border-emerald-500/30"
              : val === "Incomplete"
              ? "bg-amber-500/15 text-amber-300 border-amber-500/30"
              : "bg-rose-500/15 text-rose-300 border-rose-500/30";
          return <span className={`px-2 py-0.5 rounded-full text-[11px] border ${cls}`}>{val}</span>;
        },
      }),
      colHelper.accessor("status", { header: "Status" }),
      colHelper.display({
        id: "actions",
        header: "Actions",
        cell: ({ row }) => (
          <div className="flex gap-1.5">
            <Button size="sm" variant="secondary" onClick={() => setEditing(row.original)}>
              Edit
            </Button>
            {row.original.status !== "Approved" && (
              <Button
                size="sm"
                variant="outline"
                onClick={() => void quickApprove(row.original)}
                title="Quick Approve"
              >
                <CheckCircle2 className="w-3.5 h-3.5 text-emerald-400" />
              </Button>
            )}
          </div>
        ),
      }),
    ],
    []
  );

  const table = useReactTable({
    data: filtered,
    columns,
    state: { sorting },
    onSortingChange: setSorting,
    getCoreRowModel: getCoreRowModel(),
    getSortedRowModel: getSortedRowModel(),
    getPaginationRowModel: getPaginationRowModel(),
  });

  const quickApprove = async (r: CustomerMasterRow) => {
    try {
      await CustomerApi.updateCustomer({
        id: r.id,
        customer_code: r.customer_code,
        report_name: r.report_name,
        tally_name: r.tally_name,
        legal_name: r.legal_name,
        gstin: r.gstin,
        address1: r.address1,
        address2: r.address2,
        location: r.location,
        pincode: r.pincode,
        state_code: r.state_code,
        place_of_supply: r.place_of_supply,
        phone: r.phone,
        email: r.email,
        category_name: r.category_name,
        remarks: r.remarks,
        status: "Approved",
      });
      toast.success(`Approved ${r.customer_code}`);
      await load();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : String(err));
    }
  };

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-xl font-bold text-slate-100 flex items-center gap-2">
            <Users className="w-5 h-5 text-amber-400" /> Customer Master Directory
          </h1>
          <p className="text-xs text-slate-400 mt-0.5">
            GSTIN registration, Tally ledger mapping, categories, and bulk master import.
          </p>
        </div>
        <div className="flex gap-2">
          <Button variant="secondary" onClick={() => setShowImport(true)}>
            <Upload className="w-4 h-4" /> Import Excel / CSV
          </Button>
          <Button onClick={() => setEditing(null)}>
            <Plus className="w-4 h-4" /> Add Customer
          </Button>
        </div>
      </div>

      <div className="grid grid-cols-2 md:grid-cols-4 gap-3">
        {[
          { label: "All Customers", value: kpis.total, key: "ALL" },
          { label: "Complete", value: kpis.complete, key: "Complete" },
          { label: "Incomplete", value: kpis.incomplete, key: "Incomplete" },
          { label: "Needs Tally Name", value: kpis.needsTally, key: "Needs Tally name" },
        ].map((k) => (
          <button
            key={k.key}
            type="button"
            onClick={() => setMatchFilter(k.key)}
            className={`text-left p-4 rounded-xl border transition-colors cursor-pointer ${
              matchFilter === k.key
                ? "border-amber-500 bg-amber-500/10"
                : "border-slate-800 bg-slate-900/70 hover:bg-slate-800/70"
            }`}
          >
            <div className="text-[11px] uppercase tracking-wider text-slate-400 font-semibold">{k.label}</div>
            <div className="text-xl font-bold font-mono text-slate-100 mt-1">{k.value}</div>
          </button>
        ))}
      </div>

      <Card>
        <CardHeader className="flex-row items-center justify-between space-y-0">
          <div className="relative w-80">
            <Search className="w-4 h-4 absolute left-3 top-2.5 text-slate-500" />
            <Input
              placeholder="Search code, report name, Tally, GSTIN..."
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              className="pl-9"
            />
          </div>
          <div className="text-xs text-slate-400 font-mono">
            Showing {filtered.length} of {rows.length}
          </div>
        </CardHeader>
        <CardContent className="p-0 overflow-x-auto">
          <table className="w-full text-left text-xs">
            <thead className="bg-slate-950 text-slate-400 uppercase border-b border-slate-800">
              {table.getHeaderGroups().map((hg) => (
                <tr key={hg.id}>
                  {hg.headers.map((header) => (
                    <th
                      key={header.id}
                      onClick={header.column.getToggleSortingHandler()}
                      className="p-3 font-semibold cursor-pointer select-none"
                    >
                      {flexRender(header.column.columnDef.header, header.getContext())}
                    </th>
                  ))}
                </tr>
              ))}
            </thead>
            <tbody className="divide-y divide-slate-800/80">
              {table.getRowModel().rows.length === 0 ? (
                <tr>
                  <td colSpan={columns.length} className="p-8 text-center text-slate-500">
                    No customer records match the current filter.
                  </td>
                </tr>
              ) : (
                table.getRowModel().rows.map((row) => (
                  <tr key={row.id} className="hover:bg-slate-800/40">
                    {row.getVisibleCells().map((cell) => (
                      <td key={cell.id} className="p-3">
                        {flexRender(cell.column.columnDef.cell, cell.getContext())}
                      </td>
                    ))}
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </CardContent>
      </Card>

      {editing !== undefined && (
        <CustomerEditModal
          initial={editing}
          categories={categories}
          newCategoryName={newCategoryName}
          onNewCategoryName={setNewCategoryName}
          onCreateCategory={async () => {
            if (!newCategoryName.trim()) return;
            try {
              await CustomerApi.createCategory(newCategoryName.trim());
              setNewCategoryName("");
              await load();
              toast.success("Category added");
            } catch (err) {
              toast.error(err instanceof Error ? err.message : String(err));
            }
          }}
          onClose={() => setEditing(undefined)}
          onSaved={load}
        />
      )}

      {showImport && (
        <div className="fixed inset-0 z-50 bg-black/75 flex items-center justify-center p-4">
          <Card className="w-full max-w-lg">
            <CardHeader className="flex-row items-center justify-between space-y-0">
              <CardTitle>Import Customer Master (.xlsx / .xls / .csv)</CardTitle>
              <button type="button" onClick={() => setShowImport(false)} className="text-slate-400 hover:text-white cursor-pointer">
                <X className="w-5 h-5" />
              </button>
            </CardHeader>
            <CardContent className="space-y-4 text-xs">
              <div className="flex gap-2">
                <Button
                  type="button"
                  variant="secondary"
                  onClick={async () => {
                    const out = await CustomerApi.exportTemplate().catch(() => "");
                    if (out) toast.success(`Template saved to ${out}`);
                  }}
                >
                  <Download className="w-4 h-4" /> Download Template
                </Button>
                <Button
                  type="button"
                  onClick={async () => {
                    try {
                      const [path, prev] = await CustomerApi.pickAndPreviewImport();
                      if (path && prev) {
                        setImportPath(path);
                        setImportPreview(prev);
                      }
                    } catch (err) {
                      toast.error(err instanceof Error ? err.message : String(err));
                    }
                  }}
                >
                  <Upload className="w-4 h-4" /> Select File & Preview
                </Button>
              </div>

              {importPreview && (
                <div className="bg-slate-950 p-3 rounded-lg border border-slate-800 space-y-1 font-mono">
                  <div>File: {importPreview.file_name}</div>
                  <div>Rows: {importPreview.row_count} | New: {importPreview.to_insert} | Update: {importPreview.to_update}</div>
                  <div>Errors: {importPreview.errors?.length || 0} | Warnings: {importPreview.warnings?.length || 0}</div>
                </div>
              )}

              <div className="flex justify-end gap-2">
                <Button variant="secondary" onClick={() => setShowImport(false)}>
                  Cancel
                </Button>
                <Button
                  disabled={!importPreview || importPreview.to_insert + importPreview.to_update === 0}
                  onClick={async () => {
                    try {
                      const res = await CustomerApi.commitImportFile(importPath);
                      toast.success(`Imported ${res.inserted} inserted, ${res.updated} updated`);
                      setShowImport(false);
                      await load();
                    } catch (err) {
                      toast.error(err instanceof Error ? err.message : String(err));
                    }
                  }}
                >
                  Confirm Import
                </Button>
              </div>
            </CardContent>
          </Card>
        </div>
      )}
    </div>
  );
}

function CustomerEditModal({
  initial,
  categories,
  newCategoryName,
  onNewCategoryName,
  onCreateCategory,
  onClose,
  onSaved,
}: {
  initial: CustomerMasterRow | null;
  categories: CustomerCategory[];
  newCategoryName: string;
  onNewCategoryName: (v: string) => void;
  onCreateCategory: () => Promise<void>;
  onClose: () => void;
  onSaved: () => Promise<void>;
}) {
  const form = useForm<CustomerFormValues>({
    resolver: zodResolver(customerSchema),
    defaultValues: initial
      ? {
          customer_code: initial.customer_code,
          report_name: initial.report_name,
          tally_name: initial.tally_name ?? "",
          legal_name: initial.legal_name ?? "",
          gstin: initial.gstin ?? "",
          address1: initial.address1 ?? "",
          address2: initial.address2 ?? "",
          location: initial.location ?? "",
          pincode: initial.pincode ?? "",
          state_code: initial.state_code ?? "",
          place_of_supply: initial.place_of_supply ?? "",
          phone: initial.phone ?? "",
          email: initial.email ?? "",
          category_name: initial.category_name ?? "",
          remarks: initial.remarks ?? "",
          status: initial.status === "Pending_Review" ? "Pending_Review" : "Approved",
        }
      : {
          customer_code: "",
          report_name: "",
          tally_name: "",
          legal_name: "",
          gstin: "",
          address1: "",
          address2: "",
          location: "",
          pincode: "",
          state_code: "",
          place_of_supply: "",
          phone: "",
          email: "",
          category_name: "",
          remarks: "",
          status: "Approved",
        },
  });

  const onSubmit = async (vals: CustomerFormValues) => {
    const opt = (s: string) => (s.trim() === "" ? null : s.trim());
    const payload = {
      id: initial ? initial.id : null,
      customer_code: vals.customer_code.trim(),
      report_name: vals.report_name.trim(),
      tally_name: opt(vals.tally_name),
      legal_name: opt(vals.legal_name),
      gstin: opt(vals.gstin.toUpperCase()),
      address1: opt(vals.address1),
      address2: opt(vals.address2),
      location: opt(vals.location),
      pincode: opt(vals.pincode),
      state_code: opt(vals.state_code),
      place_of_supply: opt(vals.place_of_supply),
      phone: opt(vals.phone),
      email: opt(vals.email),
      category_name: opt(vals.category_name),
      remarks: opt(vals.remarks),
      status: vals.status,
    };
    try {
      if (initial) await CustomerApi.updateCustomer(payload);
      else await CustomerApi.createCustomer(payload);
      toast.success("Customer saved");
      await onSaved();
      onClose();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : String(err));
    }
  };

  return (
    <div className="fixed inset-0 z-50 bg-black/75 flex items-center justify-center p-4 overflow-y-auto">
      <Card className="w-full max-w-3xl max-h-[90vh] flex flex-col">
        <CardHeader className="flex-row items-center justify-between space-y-0">
          <CardTitle>{initial ? `Edit Customer ${initial.customer_code}` : "New Customer Master Record"}</CardTitle>
          <button type="button" onClick={onClose} className="text-slate-400 hover:text-white cursor-pointer">
            <X className="w-5 h-5" />
          </button>
        </CardHeader>
        <CardContent className="overflow-y-auto space-y-4">
          <form onSubmit={form.handleSubmit(onSubmit)} className="space-y-4 text-xs">
            <div className="grid grid-cols-1 md:grid-cols-3 gap-3">
              <div>
                <label className="font-semibold text-slate-300">Customer Code *</label>
                <Input {...form.register("customer_code")} className="font-mono uppercase mt-1" />
                {form.formState.errors.customer_code && (
                  <p className="text-rose-400 mt-0.5">{form.formState.errors.customer_code.message}</p>
                )}
              </div>
              <div>
                <label className="font-semibold text-slate-300">Report Name *</label>
                <Input {...form.register("report_name")} className="mt-1" />
                {form.formState.errors.report_name && (
                  <p className="text-rose-400 mt-0.5">{form.formState.errors.report_name.message}</p>
                )}
              </div>
              <div>
                <label className="font-semibold text-slate-300">Tally Ledger Name</label>
                <Input {...form.register("tally_name")} className="mt-1" />
              </div>
              <div>
                <label className="font-semibold text-slate-300">GSTIN</label>
                <Input {...form.register("gstin")} className="font-mono uppercase mt-1" />
              </div>
              <div>
                <label className="font-semibold text-slate-300">State Code</label>
                <Input {...form.register("state_code")} className="font-mono mt-1" />
              </div>
              <div>
                <label className="font-semibold text-slate-300">Place of Supply</label>
                <Input {...form.register("place_of_supply")} className="mt-1" />
              </div>
              <div className="md:col-span-2">
                <label className="font-semibold text-slate-300">Address Line 1</label>
                <Input {...form.register("address1")} className="mt-1" />
              </div>
              <div>
                <label className="font-semibold text-slate-300">Pincode</label>
                <Input {...form.register("pincode")} className="font-mono mt-1" />
              </div>
              <div>
                <label className="font-semibold text-slate-300">Category</label>
                <select
                  {...form.register("category_name")}
                  className="mt-1 w-full h-9 rounded-lg border border-slate-700 bg-slate-900 px-3 text-slate-100"
                >
                  <option value="">Uncategorized</option>
                  {categories.map((c) => (
                    <option key={c.id} value={c.name}>
                      {c.name}
                    </option>
                  ))}
                </select>
              </div>
              <div>
                <label className="font-semibold text-slate-300">Quick Add Category</label>
                <div className="flex gap-1.5 mt-1">
                  <Input
                    value={newCategoryName}
                    onChange={(e) => onNewCategoryName(e.target.value)}
                    placeholder="New category"
                  />
                  <Button type="button" size="sm" variant="secondary" onClick={() => void onCreateCategory()}>
                    Add
                  </Button>
                </div>
              </div>
              <div>
                <label className="font-semibold text-slate-300">Status</label>
                <select
                  {...form.register("status")}
                  className="mt-1 w-full h-9 rounded-lg border border-slate-700 bg-slate-900 px-3 text-slate-100"
                >
                  <option value="Approved">Approved</option>
                  <option value="Pending_Review">Pending Review</option>
                </select>
              </div>
              <div className="md:col-span-3">
                <label className="font-semibold text-slate-300">Remarks</label>
                <Input {...form.register("remarks")} className="mt-1" />
              </div>
            </div>

            <div className="flex justify-end gap-2 pt-2 border-t border-slate-800">
              <Button type="button" variant="secondary" onClick={onClose}>
                Cancel
              </Button>
              <Button type="submit">Save Customer</Button>
            </div>
          </form>
        </CardContent>
      </Card>
    </div>
  );
}
