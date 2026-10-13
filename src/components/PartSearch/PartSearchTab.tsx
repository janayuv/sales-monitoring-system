import React, { useState, useEffect, useMemo, useRef } from "react";
import {
  Search,
  X,
  Package,
  Layers,
  DollarSign,
  Download,
  RefreshCw,
  FileText,
  ArrowUpDown,
  ArrowUp,
  ArrowDown,
  Filter,
  Calendar,
  Building2,
  RotateCcw,
} from "lucide-react";
import { ApiService } from "../../services/api";
import { PartSearchResult } from "../../types/bindings/PartSearchResult";
import { PartInvoiceHistoryRow } from "../../types/bindings/PartInvoiceHistoryRow";
import { SupplierRow } from "../../types/bindings/SupplierRow";
import { formatINR, formatCompactINR } from "../OutwardRegisters/utils/formatCurrency";

interface PartSearchTabProps {
  onOpenInvoice?: (invoiceNumber: string) => void;
}

type FilterScope = "all" | "billed" | "unbilled";
type SortField = "sales" | "qty" | "invoices" | "code" | "name" | "supplier";

export const PartSearchTab: React.FC<PartSearchTabProps> = ({ onOpenInvoice }) => {
  const [parts, setParts] = useState<PartSearchResult[]>([]);
  const [suppliers, setSuppliers] = useState<SupplierRow[]>([]);
  const [loading, setLoading] = useState(false);

  // Filters state
  const [searchTerm, setSearchTerm] = useState("");
  const [selectedSupplierId, setSelectedSupplierId] = useState<number | "ALL">("ALL");
  const [startDate, setStartDate] = useState("");
  const [endDate, setEndDate] = useState("");
  const [filterScope, setFilterScope] = useState<FilterScope>("all");

  // Sorting state
  const [sortField, setSortField] = useState<SortField>("sales");
  const [sortAsc, setSortAsc] = useState(false);

  // Detail Modal / Drawer state
  const [selectedPart, setSelectedPart] = useState<PartSearchResult | null>(null);
  const [historyRows, setHistoryRows] = useState<PartInvoiceHistoryRow[]>([]);
  const [loadingHistory, setLoadingHistory] = useState(false);
  const [historySearchTerm, setHistorySearchTerm] = useState("");
  const [historyStartDate, setHistoryStartDate] = useState("");
  const [historyEndDate, setHistoryEndDate] = useState("");

  const searchInputRef = useRef<HTMLInputElement>(null);

  // Load suppliers list on mount
  useEffect(() => {
    ApiService.getSuppliers()
      .then((data) => setSuppliers(data || []))
      .catch((err) => console.error("Failed to load suppliers:", err));
  }, []);

  // Load parts catalog with search query, supplier, and date range
  const loadParts = async (
    query?: string,
    supplierId?: number | "ALL",
    from?: string,
    to?: string
  ) => {
    setLoading(true);
    try {
      const supId = supplierId === "ALL" || supplierId === undefined ? null : supplierId;
      const data = await ApiService.searchParts(
        query || undefined,
        supId,
        from || null,
        to || null,
        1000
      );
      setParts(data);
    } catch (err) {
      console.error("Failed to load parts catalog:", err);
    } finally {
      setLoading(false);
    }
  };

  // Debounced search trigger when filter criteria change
  useEffect(() => {
    const timer = setTimeout(() => {
      loadParts(
        searchTerm.trim() || undefined,
        selectedSupplierId,
        startDate || undefined,
        endDate || undefined
      );
    }, 250);
    return () => clearTimeout(timer);
  }, [searchTerm, selectedSupplierId, startDate, endDate]);

  // Load history when a part is selected
  const handleSelectPart = async (part: PartSearchResult) => {
    setSelectedPart(part);
    setLoadingHistory(true);
    setHistorySearchTerm("");
    setHistoryStartDate(startDate);
    setHistoryEndDate(endDate);
    try {
      const history = await ApiService.getPartInvoiceHistory(
        part.part_code,
        startDate || null,
        endDate || null,
        500
      );
      setHistoryRows(history);
    } catch (err) {
      console.error("Failed to load part invoice history:", err);
      setHistoryRows([]);
    } finally {
      setLoadingHistory(false);
    }
  };

  // Reload history when date filters inside modal change
  const reloadHistoryWithDates = async (from: string, to: string) => {
    if (!selectedPart) return;
    setLoadingHistory(true);
    try {
      const history = await ApiService.getPartInvoiceHistory(
        selectedPart.part_code,
        from || null,
        to || null,
        500
      );
      setHistoryRows(history);
    } catch (err) {
      console.error("Failed to reload part invoice history:", err);
    } finally {
      setLoadingHistory(false);
    }
  };

  const handleCloseHistory = () => {
    setSelectedPart(null);
    setHistoryRows([]);
    setHistoryStartDate("");
    setHistoryEndDate("");
  };

  // Reset all filters to default
  const handleResetFilters = () => {
    setSearchTerm("");
    setSelectedSupplierId("ALL");
    setStartDate("");
    setEndDate("");
    setFilterScope("all");
    if (searchInputRef.current) {
      searchInputRef.current.focus();
    }
  };

  // Quick Date Presets
  const applyDatePreset = (preset: "all" | "today" | "this_month" | "last_30" | "this_fy") => {
    const now = new Date();
    const pad = (n: number) => String(n).padStart(2, "0");
    const format = (d: Date) => `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;

    if (preset === "all") {
      setStartDate("");
      setEndDate("");
    } else if (preset === "today") {
      const todayStr = format(now);
      setStartDate(todayStr);
      setEndDate(todayStr);
    } else if (preset === "this_month") {
      const firstDay = new Date(now.getFullYear(), now.getMonth(), 1);
      const lastDay = new Date(now.getFullYear(), now.getMonth() + 1, 0);
      setStartDate(format(firstDay));
      setEndDate(format(lastDay));
    } else if (preset === "last_30") {
      const past = new Date();
      past.setDate(past.getDate() - 30);
      setStartDate(format(past));
      setEndDate(format(now));
    } else if (preset === "this_fy") {
      // Indian Financial Year: April 1 to March 31
      const currentYear = now.getFullYear();
      const currentMonth = now.getMonth(); // 0-indexed: April is 3
      const fyStartYear = currentMonth >= 3 ? currentYear : currentYear - 1;
      const start = `${fyStartYear}-04-01`;
      const end = `${fyStartYear + 1}-03-31`;
      setStartDate(start);
      setEndDate(end);
    }
  };

  const hasActiveFilters =
    searchTerm !== "" ||
    selectedSupplierId !== "ALL" ||
    startDate !== "" ||
    endDate !== "" ||
    filterScope !== "all";

  // Filter and sort parts in memory for fast responsive table UI
  const filteredParts = useMemo(() => {
    let result = [...parts];

    // Filter scope
    if (filterScope === "billed") {
      result = result.filter((p) => p.invoice_count > 0);
    } else if (filterScope === "unbilled") {
      result = result.filter((p) => p.invoice_count === 0);
    }

    // Sort
    result.sort((a, b) => {
      let comp = 0;
      switch (sortField) {
        case "sales":
          comp = a.total_sales_value - b.total_sales_value;
          break;
        case "qty":
          comp = a.total_quantity_sold - b.total_quantity_sold;
          break;
        case "invoices":
          comp = a.invoice_count - b.invoice_count;
          break;
        case "code":
          comp = a.part_code.localeCompare(b.part_code);
          break;
        case "name":
          comp = a.part_name.localeCompare(b.part_name);
          break;
        case "supplier":
          comp = (a.supplier_name || "").localeCompare(b.supplier_name || "");
          break;
      }
      return sortAsc ? comp : -comp;
    });

    return result;
  }, [parts, filterScope, sortField, sortAsc]);

  // KPI aggregates
  const kpis = useMemo(() => {
    const totalPartsCount = parts.length;
    const matchingCount = filteredParts.length;
    const totalQtySold = filteredParts.reduce((acc, p) => acc + p.total_quantity_sold, 0);
    const totalSalesValue = filteredParts.reduce((acc, p) => acc + p.total_sales_value, 0);
    return {
      totalPartsCount,
      matchingCount,
      totalQtySold,
      totalSalesValue,
    };
  }, [parts, filteredParts]);

  const toggleSort = (field: SortField) => {
    if (sortField === field) {
      setSortAsc(!sortAsc);
    } else {
      setSortField(field);
      setSortAsc(false);
    }
  };

  // Filtered invoice history rows in modal
  const filteredHistory = useMemo(() => {
    if (!historySearchTerm.trim()) return historyRows;
    const q = historySearchTerm.toLowerCase();
    return historyRows.filter(
      (r) =>
        r.invoice_number.toLowerCase().includes(q) ||
        r.customer_name.toLowerCase().includes(q) ||
        r.customer_code.toLowerCase().includes(q) ||
        (r.hsn_code && r.hsn_code.toLowerCase().includes(q)) ||
        (r.supplier_name && r.supplier_name.toLowerCase().includes(q))
    );
  }, [historyRows, historySearchTerm]);

  // Export parts list to CSV
  const handleExportPartsCsv = () => {
    if (filteredParts.length === 0) return;
    const headers = [
      "Part Code",
      "Part Description",
      "HSN Code",
      "Supplier Name",
      "Supplier Code",
      "UOM",
      "GST Rate (%)",
      "Quantity Sold",
      "Invoices Billed",
      "Customers",
      "Total Sales Value (INR)",
      "Last Sold Rate (INR)",
      "Last Sold Date",
    ];

    const rows = filteredParts.map((p) => [
      `"${p.part_code.replace(/"/g, '""')}"`,
      `"${p.part_name.replace(/"/g, '""')}"`,
      `"${p.hsn_code}"`,
      `"${(p.supplier_name || "").replace(/"/g, '""')}"`,
      `"${p.supplier_code || ""}"`,
      `"${p.uom_code}"`,
      p.default_gst_rate,
      p.total_quantity_sold,
      p.invoice_count,
      p.customer_count,
      p.total_sales_value.toFixed(2),
      p.last_sold_rate != null ? p.last_sold_rate.toFixed(2) : "",
      p.last_sold_date || "",
    ]);

    const csvContent = [headers.join(","), ...rows.map((r) => r.join(","))].join("\n");
    const blob = new Blob([csvContent], { type: "text/csv;charset=utf-8;" });
    const url = URL.createObjectURL(blob);
    const link = document.createElement("a");
    link.setAttribute("href", url);
    link.setAttribute("download", `parts_catalog_export_${new Date().toISOString().slice(0, 10)}.csv`);
    document.body.appendChild(link);
    link.click();
    document.body.removeChild(link);
  };

  // Export invoice history for selected part to CSV
  const handleExportHistoryCsv = () => {
    if (!selectedPart || historyRows.length === 0) return;
    const headers = [
      "Invoice No",
      "Invoice Date",
      "Customer Code",
      "Customer Name",
      "Part Code",
      "Supplier Name",
      "Quantity",
      "Rate Per Unit (INR)",
      "Assessable Value (INR)",
      "CGST (INR)",
      "SGST (INR)",
      "IGST (INR)",
      "Total Value (INR)",
      "HSN Code",
      "Status",
    ];

    const rows = historyRows.map((h) => [
      `"${h.invoice_number}"`,
      `"${h.invoice_date}"`,
      `"${h.customer_code}"`,
      `"${h.customer_name.replace(/"/g, '""')}"`,
      `"${selectedPart.part_code}"`,
      `"${(h.supplier_name || selectedPart.supplier_name || "").replace(/"/g, '""')}"`,
      h.quantity,
      h.rate_pre_unit.toFixed(2),
      h.assessable_value.toFixed(2),
      h.cgst_amount.toFixed(2),
      h.sgst_amount.toFixed(2),
      h.igst_amount.toFixed(2),
      h.total_value.toFixed(2),
      `"${h.hsn_code || ""}"`,
      `"${h.status}"`,
    ]);

    const csvContent = [headers.join(","), ...rows.map((r) => r.join(","))].join("\n");
    const blob = new Blob([csvContent], { type: "text/csv;charset=utf-8;" });
    const url = URL.createObjectURL(blob);
    const link = document.createElement("a");
    link.setAttribute("href", url);
    link.setAttribute(
      "download",
      `part_${selectedPart.part_code}_invoices_${new Date().toISOString().slice(0, 10)}.csv`
    );
    document.body.appendChild(link);
    link.click();
    document.body.removeChild(link);
  };

  return (
    <div className="space-y-6">
      {/* Search Header Bar */}
      <div className="ember-card p-4 space-y-4">
        <div className="flex flex-col md:flex-row md:items-center justify-between gap-4">
          <div>
            <div className="flex items-center gap-2">
              <Package className="w-5 h-5 text-[var(--ember-primary)]" />
              <h2 className="text-base font-bold font-serif text-[var(--ember-text-primary)]">
                Part & Item Search Catalog
              </h2>
            </div>
            <p className="text-xs text-[var(--ember-text-muted)] mt-1">
              Search all catalog parts by Part Number, Description, HSN Code, Supplier, or Date Range, with real-time sales metrics and customer invoice history.
            </p>
          </div>

          <div className="flex items-center gap-2">
            {hasActiveFilters && (
              <button
                onClick={handleResetFilters}
                className="px-3 py-1.5 text-xs text-[var(--ember-text-muted)] hover:text-[var(--ember-text-primary)] hover:bg-[var(--ember-surface-raised)] border border-[var(--ember-border)] rounded-lg transition-colors flex items-center gap-1.5 cursor-pointer"
                title="Reset all active filters"
              >
                <RotateCcw className="w-3.5 h-3.5" />
                Reset Filters
              </button>
            )}
            <button
              onClick={() =>
                loadParts(
                  searchTerm.trim() || undefined,
                  selectedSupplierId,
                  startDate || undefined,
                  endDate || undefined
                )
              }
              disabled={loading}
              className="ember-btn-secondary px-3 py-1.5 text-xs flex items-center gap-1.5 cursor-pointer"
              title="Refresh parts data"
            >
              <RefreshCw className={`w-3.5 h-3.5 ${loading ? "animate-spin text-[var(--ember-primary)]" : ""}`} />
              Refresh
            </button>
            <button
              onClick={handleExportPartsCsv}
              disabled={filteredParts.length === 0}
              className="ember-btn-primary px-3.5 py-1.5 text-xs flex items-center gap-1.5 cursor-pointer"
              title="Export filtered parts list to CSV"
            >
              <Download className="w-3.5 h-3.5" />
              Export CSV
            </button>
          </div>
        </div>

        {/* Primary Filter Row: Search Input + Supplier Dropdown */}
        <div className="flex flex-col lg:flex-row items-center gap-3 pt-2 border-t border-[var(--ember-border-subtle)]">
          {/* Search Input */}
          <div className="relative flex-1 w-full min-w-[260px]">
            <Search className="w-4 h-4 absolute left-3 top-2.5 text-[var(--ember-text-muted)]" />
            <input
              ref={searchInputRef}
              type="text"
              data-testid="part-search-input"
              placeholder="Search by Part No (e.g. 1002, PART-A), Description, or HSN Code... (/)"
              value={searchTerm}
              onChange={(e) => setSearchTerm(e.target.value)}
              className="w-full ember-input pl-9 pr-8 py-2 text-xs font-mono"
            />
            {searchTerm && (
              <button
                onClick={() => setSearchTerm("")}
                className="absolute right-2.5 top-2.5 text-[var(--ember-text-muted)] hover:text-[var(--ember-text-primary)] cursor-pointer"
              >
                <X className="w-3.5 h-3.5" />
              </button>
            )}
          </div>

          {/* Supplier Dropdown Filter */}
          <div className="flex items-center gap-1.5 w-full lg:w-auto">
            <Building2 className="w-4 h-4 text-[var(--ember-text-muted)] shrink-0 hidden sm:block" />
            <select
              value={selectedSupplierId}
              onChange={(e) =>
                setSelectedSupplierId(e.target.value === "ALL" ? "ALL" : Number(e.target.value))
              }
              className="ember-input text-xs py-2 px-3 rounded-lg w-full lg:w-56 truncate cursor-pointer"
            >
              <option value="ALL">All Suppliers ({suppliers.length})</option>
              {suppliers.map((s) => (
                <option key={String(s.id)} value={s.id != null ? Number(s.id) : 0}>
                  {s.supplier_name} ({s.supplier_code})
                </option>
              ))}
            </select>
          </div>

          {/* Scope Filters */}
          <div className="flex items-center gap-1 bg-[var(--ember-surface)] p-1 rounded-lg border border-[var(--ember-border)] select-none shrink-0 w-full sm:w-auto justify-center">
            <button
              onClick={() => setFilterScope("all")}
              className={`px-3 py-1 rounded-md text-xs font-semibold transition-all cursor-pointer ${
                filterScope === "all"
                  ? "bg-[var(--ember-primary)] text-white shadow-xs"
                  : "text-[var(--ember-text-muted)] hover:text-[var(--ember-text-primary)]"
              }`}
            >
              All Parts
            </button>
            <button
              onClick={() => setFilterScope("billed")}
              className={`px-3 py-1 rounded-md text-xs font-semibold transition-all cursor-pointer ${
                filterScope === "billed"
                  ? "bg-[var(--ember-primary)] text-white shadow-xs"
                  : "text-[var(--ember-text-muted)] hover:text-[var(--ember-text-primary)]"
              }`}
            >
              With Sales
            </button>
            <button
              onClick={() => setFilterScope("unbilled")}
              className={`px-3 py-1 rounded-md text-xs font-semibold transition-all cursor-pointer ${
                filterScope === "unbilled"
                  ? "bg-[var(--ember-primary)] text-white shadow-xs"
                  : "text-[var(--ember-text-muted)] hover:text-[var(--ember-text-primary)]"
              }`}
            >
              Unbilled Only
            </button>
          </div>
        </div>

        {/* Secondary Filter Row: Date Range Filters & Quick Presets */}
        <div className="flex flex-wrap items-center justify-between gap-3 pt-3 border-t border-[var(--ember-border-subtle)] text-xs">
          <div className="flex flex-wrap items-center gap-2">
            <span className="text-[11px] font-semibold text-[var(--ember-text-muted)] uppercase flex items-center gap-1.5 mr-1">
              <Calendar className="w-3.5 h-3.5 text-[var(--ember-primary)]" />
              Sales Date Range:
            </span>

            <div className="flex items-center gap-1.5">
              <input
                type="date"
                value={startDate}
                onChange={(e) => setStartDate(e.target.value)}
                className="ember-input text-xs py-1.5 px-2.5 rounded-lg w-36"
                title="Filter sales from date"
              />
              <span className="text-[var(--ember-text-muted)] text-xs">to</span>
              <input
                type="date"
                value={endDate}
                onChange={(e) => setEndDate(e.target.value)}
                className="ember-input text-xs py-1.5 px-2.5 rounded-lg w-36"
                title="Filter sales to date"
              />
              {(startDate || endDate) && (
                <button
                  onClick={() => {
                    setStartDate("");
                    setEndDate("");
                  }}
                  className="p-1.5 text-[var(--ember-text-muted)] hover:text-[var(--ember-text-primary)] hover:bg-[var(--ember-surface-raised)] rounded-md transition-colors"
                  title="Clear date range"
                >
                  <X className="w-3.5 h-3.5" />
                </button>
              )}
            </div>
          </div>

          {/* Quick Date Presets */}
          <div className="flex items-center gap-1.5">
            <span className="text-[11px] text-[var(--ember-text-muted)] font-medium mr-1 hidden sm:inline">Presets:</span>
            <button
              onClick={() => applyDatePreset("all")}
              className={`px-2.5 py-1 rounded-md text-xs font-medium transition-colors cursor-pointer border ${
                !startDate && !endDate
                  ? "border-[var(--ember-primary)] text-[var(--ember-primary)] bg-[var(--ember-primary)]/10"
                  : "border-[var(--ember-border)] text-[var(--ember-text-secondary)] hover:text-[var(--ember-text-primary)]"
              }`}
            >
              All Time
            </button>
            <button
              onClick={() => applyDatePreset("this_fy")}
              className="px-2.5 py-1 rounded-md text-xs font-medium transition-colors cursor-pointer border border-[var(--ember-border)] text-[var(--ember-text-secondary)] hover:text-[var(--ember-text-primary)] hover:bg-[var(--ember-surface-raised)]"
            >
              This FY
            </button>
            <button
              onClick={() => applyDatePreset("this_month")}
              className="px-2.5 py-1 rounded-md text-xs font-medium transition-colors cursor-pointer border border-[var(--ember-border)] text-[var(--ember-text-secondary)] hover:text-[var(--ember-text-primary)] hover:bg-[var(--ember-surface-raised)]"
            >
              This Month
            </button>
            <button
              onClick={() => applyDatePreset("last_30")}
              className="px-2.5 py-1 rounded-md text-xs font-medium transition-colors cursor-pointer border border-[var(--ember-border)] text-[var(--ember-text-secondary)] hover:text-[var(--ember-text-primary)] hover:bg-[var(--ember-surface-raised)]"
            >
              Last 30 Days
            </button>
          </div>
        </div>
      </div>

      {/* KPI Cards Strip */}
      <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
        <div className="ember-card p-4 flex items-center gap-3">
          <div className="p-2.5 bg-blue-500/10 text-blue-600 dark:text-blue-400 rounded-xl">
            <Package className="w-5 h-5" />
          </div>
          <div>
            <div className="text-[10px] uppercase font-bold tracking-wider text-[var(--ember-text-muted)]">
              Catalog Parts
            </div>
            <div className="text-lg font-bold font-mono text-[var(--ember-text-primary)]">
              {kpis.totalPartsCount.toLocaleString()}
            </div>
          </div>
        </div>

        <div className="ember-card p-4 flex items-center gap-3">
          <div className="p-2.5 bg-purple-500/10 text-purple-600 dark:text-purple-400 rounded-xl">
            <Filter className="w-5 h-5" />
          </div>
          <div>
            <div className="text-[10px] uppercase font-bold tracking-wider text-[var(--ember-text-muted)]">
              Matching Search
            </div>
            <div className="text-lg font-bold font-mono text-[var(--ember-text-primary)]">
              {kpis.matchingCount.toLocaleString()}
            </div>
          </div>
        </div>

        <div className="ember-card p-4 flex items-center gap-3">
          <div className="p-2.5 bg-amber-500/10 text-amber-600 dark:text-amber-400 rounded-xl">
            <Layers className="w-5 h-5" />
          </div>
          <div>
            <div className="text-[10px] uppercase font-bold tracking-wider text-[var(--ember-text-muted)]">
              Units Sold {startDate || endDate ? "(Window)" : ""}
            </div>
            <div className="text-lg font-bold font-mono text-[var(--ember-text-primary)]">
              {kpis.totalQtySold.toLocaleString("en-IN", { maximumFractionDigits: 0 })}
            </div>
          </div>
        </div>

        <div className="ember-card p-4 flex items-center gap-3">
          <div className="p-2.5 bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 rounded-xl">
            <DollarSign className="w-5 h-5" />
          </div>
          <div>
            <div className="text-[10px] uppercase font-bold tracking-wider text-[var(--ember-text-muted)]">
              Sales Revenue {startDate || endDate ? "(Window)" : ""}
            </div>
            <div className="text-lg font-bold font-mono text-emerald-600 dark:text-emerald-400">
              {formatCompactINR(kpis.totalSalesValue)}
            </div>
          </div>
        </div>
      </div>

      {/* Main Parts Table */}
      <div className="ember-card overflow-hidden">
        <div className="overflow-x-auto max-h-[600px] overflow-y-auto">
          <table className="w-full text-left border-collapse text-xs">
            <thead className="sticky top-0 z-10 bg-[var(--ember-surface-raised)] border-b border-[var(--ember-border)] select-none">
              <tr className="text-[var(--ember-text-secondary)] font-bold uppercase tracking-wider text-[11px]">
                <th
                  onClick={() => toggleSort("code")}
                  className="p-3 cursor-pointer hover:text-[var(--ember-primary)] transition-colors"
                >
                  <div className="flex items-center gap-1.5">
                    <span>Part Number</span>
                    {sortField === "code" ? (
                      sortAsc ? <ArrowUp className="w-3.5 h-3.5 text-[var(--ember-primary)]" /> : <ArrowDown className="w-3.5 h-3.5 text-[var(--ember-primary)]" />
                    ) : (
                      <ArrowUpDown className="w-3 h-3 opacity-40" />
                    )}
                  </div>
                </th>
                <th
                  onClick={() => toggleSort("name")}
                  className="p-3 cursor-pointer hover:text-[var(--ember-primary)] transition-colors"
                >
                  <div className="flex items-center gap-1.5">
                    <span>Part Description</span>
                    {sortField === "name" ? (
                      sortAsc ? <ArrowUp className="w-3.5 h-3.5 text-[var(--ember-primary)]" /> : <ArrowDown className="w-3.5 h-3.5 text-[var(--ember-primary)]" />
                    ) : (
                      <ArrowUpDown className="w-3 h-3 opacity-40" />
                    )}
                  </div>
                </th>
                <th className="p-3">HSN Code</th>
                <th
                  onClick={() => toggleSort("supplier")}
                  className="p-3 cursor-pointer hover:text-[var(--ember-primary)] transition-colors"
                >
                  <div className="flex items-center gap-1.5">
                    <span>Supplier</span>
                    {sortField === "supplier" ? (
                      sortAsc ? <ArrowUp className="w-3.5 h-3.5 text-[var(--ember-primary)]" /> : <ArrowDown className="w-3.5 h-3.5 text-[var(--ember-primary)]" />
                    ) : (
                      <ArrowUpDown className="w-3 h-3 opacity-40" />
                    )}
                  </div>
                </th>
                <th className="p-3 text-center">UOM</th>
                <th className="p-3 text-center">GST %</th>
                <th
                  onClick={() => toggleSort("invoices")}
                  className="p-3 text-right cursor-pointer hover:text-[var(--ember-primary)] transition-colors"
                >
                  <div className="flex items-center justify-end gap-1.5">
                    <span>Invoices</span>
                    {sortField === "invoices" ? (
                      sortAsc ? <ArrowUp className="w-3.5 h-3.5 text-[var(--ember-primary)]" /> : <ArrowDown className="w-3.5 h-3.5 text-[var(--ember-primary)]" />
                    ) : (
                      <ArrowUpDown className="w-3 h-3 opacity-40" />
                    )}
                  </div>
                </th>
                <th className="p-3 text-right">Customers</th>
                <th
                  onClick={() => toggleSort("qty")}
                  className="p-3 text-right cursor-pointer hover:text-[var(--ember-primary)] transition-colors"
                >
                  <div className="flex items-center justify-end gap-1.5">
                    <span>Quantity Sold</span>
                    {sortField === "qty" ? (
                      sortAsc ? <ArrowUp className="w-3.5 h-3.5 text-[var(--ember-primary)]" /> : <ArrowDown className="w-3.5 h-3.5 text-[var(--ember-primary)]" />
                    ) : (
                      <ArrowUpDown className="w-3 h-3 opacity-40" />
                    )}
                  </div>
                </th>
                <th
                  onClick={() => toggleSort("sales")}
                  className="p-3 text-right cursor-pointer hover:text-[var(--ember-primary)] transition-colors"
                >
                  <div className="flex items-center justify-end gap-1.5">
                    <span>Total Sales (₹)</span>
                    {sortField === "sales" ? (
                      sortAsc ? <ArrowUp className="w-3.5 h-3.5 text-[var(--ember-primary)]" /> : <ArrowDown className="w-3.5 h-3.5 text-[var(--ember-primary)]" />
                    ) : (
                      <ArrowUpDown className="w-3 h-3 opacity-40" />
                    )}
                  </div>
                </th>
                <th className="p-3 text-right">Last Sold Rate</th>
                <th className="p-3 text-center">Action</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-[var(--ember-border-subtle)]">
              {loading ? (
                <tr>
                  <td colSpan={12} className="p-12 text-center text-[var(--ember-text-muted)]">
                    <div className="flex flex-col items-center justify-center gap-2">
                      <RefreshCw className="w-6 h-6 animate-spin text-[var(--ember-primary)]" />
                      <span>Loading parts catalog...</span>
                    </div>
                  </td>
                </tr>
              ) : filteredParts.length === 0 ? (
                <tr>
                  <td colSpan={12} className="p-12 text-center text-[var(--ember-text-muted)]">
                    <div className="max-w-sm mx-auto space-y-2">
                      <Package className="w-8 h-8 text-[var(--ember-text-muted)] mx-auto opacity-40" />
                      <div className="font-semibold text-[var(--ember-text-primary)]">No matching parts found</div>
                      <p className="text-[11px]">
                        No catalog items match current search, supplier, or date criteria. Try adjusting your filters.
                      </p>
                    </div>
                  </td>
                </tr>
              ) : (
                filteredParts.map((part) => (
                  <tr
                    key={part.part_code}
                    onClick={() => handleSelectPart(part)}
                    className={`hover:bg-[var(--ember-surface-raised)] transition-colors cursor-pointer group ${
                      selectedPart?.part_code === part.part_code ? "bg-[var(--ember-primary-light)]/40" : ""
                    }`}
                  >
                    <td className="p-3 font-mono font-bold text-[var(--ember-primary)] group-hover:underline">
                      {part.part_code}
                    </td>
                    <td className="p-3 font-medium text-[var(--ember-text-primary)] max-w-xs truncate" title={part.part_name}>
                      {part.part_name}
                    </td>
                    <td className="p-3 font-mono text-[var(--ember-text-secondary)]">
                      {part.hsn_code}
                    </td>
                    <td className="p-3">
                      {part.supplier_name ? (
                        <div className="flex flex-col">
                          <span className="text-xs font-medium text-[var(--ember-text-primary)] truncate max-w-[160px]" title={part.supplier_name}>
                            {part.supplier_name}
                          </span>
                          {part.supplier_code && (
                            <span className="text-[10px] text-[var(--ember-text-muted)] font-mono">
                              {part.supplier_code}
                            </span>
                          )}
                        </div>
                      ) : (
                        <span className="text-[var(--ember-text-muted)] italic text-[11px]">—</span>
                      )}
                    </td>
                    <td className="p-3 text-center font-mono text-[var(--ember-text-muted)]">
                      {part.uom_code}
                    </td>
                    <td className="p-3 text-center font-mono text-[var(--ember-text-secondary)]">
                      {part.default_gst_rate}%
                    </td>
                    <td className="p-3 text-right font-mono text-[var(--ember-text-secondary)]">
                      {part.invoice_count.toLocaleString()}
                    </td>
                    <td className="p-3 text-right font-mono text-[var(--ember-text-muted)]">
                      {part.customer_count.toLocaleString()}
                    </td>
                    <td className="p-3 text-right font-mono text-[var(--ember-text-primary)]">
                      {part.total_quantity_sold.toLocaleString()}
                    </td>
                    <td className="p-3 text-right font-mono font-bold text-emerald-600 dark:text-emerald-400">
                      ₹{formatINR(part.total_sales_value)}
                    </td>
                    <td className="p-3 text-right font-mono text-[var(--ember-text-muted)]">
                      {part.last_sold_rate !== null && part.last_sold_rate !== undefined ? `₹${part.last_sold_rate.toFixed(2)}` : "-"}
                    </td>
                    <td className="p-3 text-center" onClick={(e) => e.stopPropagation()}>
                      <button
                        onClick={() => handleSelectPart(part)}
                        className="px-2.5 py-1 text-[11px] font-semibold rounded-lg bg-[var(--ember-primary-light)] text-[var(--ember-primary)] hover:bg-[var(--ember-primary)] hover:text-white transition-colors cursor-pointer flex items-center gap-1 mx-auto"
                        title="View invoice sales history"
                      >
                        <FileText className="w-3 h-3" />
                        Invoices
                      </button>
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
        <div className="p-3 border-t border-[var(--ember-border)] bg-[var(--ember-surface-raised)] flex items-center justify-between text-xs text-[var(--ember-text-muted)]">
          <div>
            Showing <span className="font-semibold text-[var(--ember-text-primary)]">{filteredParts.length}</span> of{" "}
            <span className="font-semibold text-[var(--ember-text-primary)]">{parts.length}</span> total parts
          </div>
          <div className="flex items-center gap-3">
            {selectedSupplierId !== "ALL" && (
              <span>
                Supplier: <span className="font-medium text-[var(--ember-text-primary)]">
                  {suppliers.find((s) => s.id != null && Number(s.id) === selectedSupplierId)?.supplier_name || selectedSupplierId}
                </span>
              </span>
            )}
            {(startDate || endDate) && (
              <span>
                Date window: <span className="font-mono text-[var(--ember-primary)]">{startDate || "Start"} to {endDate || "Today"}</span>
              </span>
            )}
            {searchTerm && (
              <span>
                Search active: <span className="font-mono text-[var(--ember-primary)]">"{searchTerm}"</span>
              </span>
            )}
          </div>
        </div>
      </div>

      {/* Part Invoice Sales History Drawer / Modal */}
      {selectedPart && (
        <div className="fixed inset-0 z-50 bg-black/75 backdrop-blur-sm flex justify-center items-center p-3 sm:p-6 overflow-y-auto">
          <div className="bg-[var(--ember-surface)] border border-[var(--ember-border)] w-full max-w-5xl max-h-[92vh] rounded-2xl shadow-2xl flex flex-col overflow-hidden text-xs">
            {/* Modal Header */}
            <div className="px-6 py-4 border-b border-[var(--ember-border)] bg-[var(--ember-surface-raised)] flex items-center justify-between">
              <div className="flex items-center gap-3">
                <div className="p-2.5 bg-[var(--ember-primary-light)] text-[var(--ember-primary)] rounded-xl">
                  <Package className="w-6 h-6" />
                </div>
                <div>
                  <div className="flex items-center gap-2 flex-wrap">
                    <h3 className="text-base font-bold font-mono text-[var(--ember-primary)]">
                      {selectedPart.part_code}
                    </h3>
                    <span className="text-xs px-2 py-0.5 rounded bg-[var(--ember-surface)] border border-[var(--ember-border)] text-[var(--ember-text-muted)] font-mono">
                      HSN: {selectedPart.hsn_code} • {selectedPart.default_gst_rate}% GST
                    </span>
                    {selectedPart.supplier_name && (
                      <span className="text-xs px-2 py-0.5 rounded bg-purple-500/10 text-purple-600 dark:text-purple-400 border border-purple-500/20 font-medium flex items-center gap-1">
                        <Building2 className="w-3 h-3" />
                        {selectedPart.supplier_name}
                      </span>
                    )}
                  </div>
                  <p className="text-xs text-[var(--ember-text-primary)] font-medium mt-0.5">
                    {selectedPart.part_name}
                  </p>
                </div>
              </div>

              <div className="flex items-center gap-2">
                <button
                  onClick={handleExportHistoryCsv}
                  disabled={historyRows.length === 0}
                  className="ember-btn-secondary px-3 py-1.5 text-xs flex items-center gap-1.5 cursor-pointer"
                  title="Export this part's invoice history to CSV"
                >
                  <Download className="w-3.5 h-3.5" />
                  Export History
                </button>
                <button
                  onClick={handleCloseHistory}
                  className="p-1.5 rounded-lg hover:bg-[var(--ember-surface)] text-[var(--ember-text-muted)] hover:text-[var(--ember-text-primary)] transition-colors cursor-pointer"
                >
                  <X className="w-5 h-5" />
                </button>
              </div>
            </div>

            {/* Part Summary Metrics Ribbon */}
            <div className="grid grid-cols-4 gap-4 p-4 bg-[var(--ember-surface)] border-b border-[var(--ember-border-subtle)] text-xs">
              <div className="p-3 bg-[var(--ember-surface-raised)] rounded-xl border border-[var(--ember-border)]">
                <span className="text-[10px] text-[var(--ember-text-muted)] uppercase tracking-wider font-bold block">
                  Total Invoices
                </span>
                <span className="text-base font-bold font-mono text-[var(--ember-text-primary)] mt-0.5 block">
                  {selectedPart.invoice_count}
                </span>
              </div>
              <div className="p-3 bg-[var(--ember-surface-raised)] rounded-xl border border-[var(--ember-border)]">
                <span className="text-[10px] text-[var(--ember-text-muted)] uppercase tracking-wider font-bold block">
                  Total Quantity Billed
                </span>
                <span className="text-base font-bold font-mono text-[var(--ember-text-primary)] mt-0.5 block">
                  {selectedPart.total_quantity_sold.toLocaleString()} {selectedPart.uom_code}
                </span>
              </div>
              <div className="p-3 bg-[var(--ember-surface-raised)] rounded-xl border border-[var(--ember-border)]">
                <span className="text-[10px] text-[var(--ember-text-muted)] uppercase tracking-wider font-bold block">
                  Total Sales Revenue
                </span>
                <span className="text-base font-bold font-mono text-emerald-600 dark:text-emerald-400 mt-0.5 block">
                  ₹{formatINR(selectedPart.total_sales_value)}
                </span>
              </div>
              <div className="p-3 bg-[var(--ember-surface-raised)] rounded-xl border border-[var(--ember-border)]">
                <span className="text-[10px] text-[var(--ember-text-muted)] uppercase tracking-wider font-bold block">
                  Average Price Realized
                </span>
                <span className="text-base font-bold font-mono text-[var(--ember-primary)] mt-0.5 block">
                  ₹
                  {selectedPart.total_quantity_sold > 0
                    ? (selectedPart.total_sales_value / selectedPart.total_quantity_sold).toFixed(2)
                    : "0.00"}
                </span>
              </div>
            </div>

            {/* Filter toolbar inside modal (Search + Date Window for this part's history) */}
            <div className="p-4 border-b border-[var(--ember-border-subtle)] bg-[var(--ember-surface-raised)] flex flex-wrap items-center justify-between gap-4">
              <div className="relative flex-1 min-w-[200px] max-w-sm">
                <Search className="w-3.5 h-3.5 absolute left-3 top-2.5 text-[var(--ember-text-muted)]" />
                <input
                  type="text"
                  placeholder="Filter by invoice no, customer name..."
                  value={historySearchTerm}
                  onChange={(e) => setHistorySearchTerm(e.target.value)}
                  className="w-full ember-input pl-8 pr-8 py-1.5 text-xs"
                />
                {historySearchTerm && (
                  <button
                    onClick={() => setHistorySearchTerm("")}
                    className="absolute right-2.5 top-2 text-[var(--ember-text-muted)] hover:text-[var(--ember-text-primary)]"
                  >
                    <X className="w-3 h-3" />
                  </button>
                )}
              </div>

              {/* History Date Range Filter */}
              <div className="flex items-center gap-2">
                <span className="text-[11px] text-[var(--ember-text-muted)] flex items-center gap-1 font-medium">
                  <Calendar className="w-3.5 h-3.5" /> Date:
                </span>
                <input
                  type="date"
                  value={historyStartDate}
                  onChange={(e) => {
                    const newFrom = e.target.value;
                    setHistoryStartDate(newFrom);
                    reloadHistoryWithDates(newFrom, historyEndDate);
                  }}
                  className="ember-input text-xs py-1 px-2 rounded-lg w-32"
                />
                <span className="text-[var(--ember-text-muted)] text-xs">to</span>
                <input
                  type="date"
                  value={historyEndDate}
                  onChange={(e) => {
                    const newTo = e.target.value;
                    setHistoryEndDate(newTo);
                    reloadHistoryWithDates(historyStartDate, newTo);
                  }}
                  className="ember-input text-xs py-1 px-2 rounded-lg w-32"
                />
                {(historyStartDate || historyEndDate) && (
                  <button
                    onClick={() => {
                      setHistoryStartDate("");
                      setHistoryEndDate("");
                      reloadHistoryWithDates("", "");
                    }}
                    className="p-1 text-[var(--ember-text-muted)] hover:text-[var(--ember-text-primary)] rounded"
                    title="Clear history date filter"
                  >
                    <X className="w-3.5 h-3.5" />
                  </button>
                )}
              </div>

              <div className="text-xs text-[var(--ember-text-muted)] font-mono">
                {filteredHistory.length} invoice line{filteredHistory.length === 1 ? "" : "s"}
              </div>
            </div>

            {/* Modal Body: Invoices Table */}
            <div className="flex-1 overflow-y-auto p-4">
              {loadingHistory ? (
                <div className="p-12 text-center text-[var(--ember-text-muted)] flex flex-col items-center justify-center gap-2">
                  <RefreshCw className="w-6 h-6 animate-spin text-[var(--ember-primary)]" />
                  <span>Loading invoice history...</span>
                </div>
              ) : filteredHistory.length === 0 ? (
                <div className="p-12 text-center text-[var(--ember-text-muted)]">
                  No sales invoices recorded for this part in the selected date range.
                </div>
              ) : (
                <div className="border border-[var(--ember-border)] rounded-xl overflow-hidden bg-[var(--ember-surface-raised)]">
                  <table className="w-full text-left border-collapse text-xs">
                    <thead className="bg-[var(--ember-surface)] border-b border-[var(--ember-border)] font-bold text-[var(--ember-text-secondary)] select-none">
                      <tr>
                        <th className="p-3">Invoice No</th>
                        <th className="p-3">Date</th>
                        <th className="p-3">Customer</th>
                        <th className="p-3 text-right">Quantity</th>
                        <th className="p-3 text-right">Rate (₹)</th>
                        <th className="p-3 text-right">Assessable (₹)</th>
                        <th className="p-3 text-right">Tax (₹)</th>
                        <th className="p-3 text-right">Gross Total (₹)</th>
                        <th className="p-3 text-center">Status</th>
                        {onOpenInvoice && <th className="p-3 text-center">View</th>}
                      </tr>
                    </thead>
                    <tbody className="divide-y divide-[var(--ember-border-subtle)]">
                      {filteredHistory.map((row, idx) => (
                        <tr
                          key={`${row.invoice_number}-${idx}`}
                          className="hover:bg-[var(--ember-surface)] transition-colors"
                        >
                          <td className="p-3 font-mono font-bold text-[var(--ember-primary)]">
                            {row.invoice_number}
                          </td>
                          <td className="p-3 font-mono text-[var(--ember-text-secondary)]">
                            {row.invoice_date}
                          </td>
                          <td className="p-3">
                            <div className="font-semibold text-[var(--ember-text-primary)]">
                              {row.customer_name}
                            </div>
                            <div className="text-[10px] text-[var(--ember-text-muted)] font-mono">
                              {row.customer_code}
                            </div>
                          </td>
                          <td className="p-3 text-right font-mono text-[var(--ember-text-primary)]">
                            {row.quantity.toLocaleString()}
                          </td>
                          <td className="p-3 text-right font-mono text-[var(--ember-text-muted)]">
                            ₹{row.rate_pre_unit.toFixed(2)}
                          </td>
                          <td className="p-3 text-right font-mono text-[var(--ember-text-secondary)]">
                            ₹{formatINR(row.assessable_value)}
                          </td>
                          <td className="p-3 text-right font-mono text-[var(--ember-text-muted)]">
                            ₹{formatINR(row.cgst_amount + row.sgst_amount + row.igst_amount)}
                          </td>
                          <td className="p-3 text-right font-mono font-bold text-[var(--ember-text-primary)]">
                            ₹{formatINR(row.total_value)}
                          </td>
                          <td className="p-3 text-center">
                            <span className="px-2 py-0.5 rounded-full text-[10px] font-semibold bg-emerald-500/10 text-emerald-600 dark:text-emerald-400">
                              {row.status}
                            </span>
                          </td>
                          {onOpenInvoice && (
                            <td className="p-3 text-center">
                              <button
                                onClick={() => {
                                  handleCloseHistory();
                                  onOpenInvoice(row.invoice_number);
                                }}
                                className="px-2 py-1 text-[11px] font-medium rounded bg-[var(--ember-primary-light)] text-[var(--ember-primary)] hover:bg-[var(--ember-primary)] hover:text-white transition-colors cursor-pointer"
                                title="Open full invoice details"
                              >
                                View
                              </button>
                            </td>
                          )}
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              )}
            </div>

            {/* Modal Footer */}
            <div className="px-6 py-3 border-t border-[var(--ember-border)] bg-[var(--ember-surface)] flex items-center justify-between text-xs text-[var(--ember-text-muted)]">
              <div>
                Displaying up to 500 recent sales records for this part
              </div>
              <button
                onClick={handleCloseHistory}
                className="ember-btn-secondary px-4 py-1.5 text-xs cursor-pointer"
              >
                Close
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};
