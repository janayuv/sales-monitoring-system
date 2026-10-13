import React, { useState } from "react";
import {
  Search,
  Filter,
  Eye,
  ShieldCheck,
  AlertTriangle,
  AlertOctagon,
  Copy,
  Check,
  FileCheck2,
  RefreshCw,
  Info,
} from "lucide-react";
import {
  EInvoiceAuditStatus,
  EInvoiceFilterConfig,
  EInvoiceReconItem,
  EInvoiceSummaryMetrics,
} from "../../types/einvoiceAuditTypes";
import { formatCurrency, formatDate } from "../../utils/formatters";

interface Props {
  items: EInvoiceReconItem[];
  metrics: EInvoiceSummaryMetrics;
  filterConfig: EInvoiceFilterConfig;
  onFilterChange: (config: EInvoiceFilterConfig) => void;
  onInspectItem: (item: EInvoiceReconItem) => void;
}

export const EInvoiceAuditTable: React.FC<Props> = ({
  items,
  metrics,
  filterConfig,
  onFilterChange,
  onInspectItem,
}) => {
  const [copiedKey, setCopiedKey] = useState<string | null>(null);
  const [currentPage, setCurrentPage] = useState(1);
  const pageSize = 25;

  const handleCopyIrn = (e: React.MouseEvent, irn: string, key: string) => {
    e.stopPropagation();
    navigator.clipboard.writeText(irn);
    setCopiedKey(key);
    setTimeout(() => setCopiedKey(null), 1500);
  };

  const getStatusBadge = (status: EInvoiceAuditStatus, label: string) => {
    switch (status) {
      case "MATCHED":
        return (
          <span className="inline-flex items-center gap-1 px-2.5 py-1 rounded-full text-[11px] font-bold bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 border border-emerald-500/30">
            <ShieldCheck className="w-3 h-3" />
            {label}
          </span>
        );
      case "IRN_MISSING_IN_BOOKS":
        return (
          <span className="inline-flex items-center gap-1 px-2.5 py-1 rounded-full text-[11px] font-bold bg-blue-500/15 text-blue-700 dark:text-blue-300 border border-blue-500/30">
            <RefreshCw className="w-3 h-3" />
            {label}
          </span>
        );
      case "PENDING_IRN_GENERATION":
        return (
          <span className="inline-flex items-center gap-1 px-2.5 py-1 rounded-full text-[11px] font-bold bg-rose-500/15 text-rose-700 dark:text-rose-300 border border-rose-500/30">
            <AlertOctagon className="w-3 h-3" />
            {label}
          </span>
        );
      case "IRP_ONLY":
        return (
          <span className="inline-flex items-center gap-1 px-2.5 py-1 rounded-full text-[11px] font-bold bg-purple-500/15 text-purple-700 dark:text-purple-300 border border-purple-500/30">
            <FileCheck2 className="w-3 h-3" />
            {label}
          </span>
        );
      case "CANCELLED_MISMATCH":
        return (
          <span className="inline-flex items-center gap-1 px-2.5 py-1 rounded-full text-[11px] font-bold bg-rose-500/15 text-rose-700 dark:text-rose-300 border border-rose-500/30">
            <AlertTriangle className="w-3 h-3" />
            {label}
          </span>
        );
      case "VALUE_MISMATCH":
      case "GST_MISMATCH":
        return (
          <span className="inline-flex items-center gap-1 px-2.5 py-1 rounded-full text-[11px] font-bold bg-amber-500/15 text-amber-700 dark:text-amber-300 border border-amber-500/30">
            <AlertTriangle className="w-3 h-3" />
            {label}
          </span>
        );
      case "DUPLICATE_IRN":
      default:
        return (
          <span className="inline-flex items-center gap-1 px-2.5 py-1 rounded-full text-[11px] font-bold bg-slate-500/15 text-slate-700 dark:text-slate-300 border border-slate-500/30">
            <Info className="w-3 h-3" />
            {label}
          </span>
        );
    }
  };

  // Pagination calculation
  const totalPages = Math.ceil(items.length / pageSize) || 1;
  const paginatedItems = items.slice((currentPage - 1) * pageSize, currentPage * pageSize);

  return (
    <div className="ember-card overflow-hidden space-y-4">
      {/* Control Bar: Filter Tabs, Search & Tolerance */}
      <div className="p-4 border-b border-[var(--ember-border-subtle)] space-y-3">
        {/* Status Tab Pills */}
        <div className="flex items-center gap-1.5 flex-wrap">
          {[
            { id: "ALL", label: "All Records", count: metrics.total_records },
            { id: "MATCHED", label: "Matched", count: metrics.matched_count },
            { id: "IRN_MISSING_IN_BOOKS", label: "Sync Needed", count: metrics.irn_missing_in_books_count },
            { id: "PENDING_IRN_GENERATION", label: "Missing IRN", count: metrics.pending_irn_generation_count },
            { id: "CANCELLED_MISMATCH", label: "Cancelled Conflicts", count: metrics.cancelled_mismatch_count },
            { id: "VALUE_MISMATCH", label: "Turnover Mismatch", count: metrics.value_mismatch_count },
            { id: "GST_MISMATCH", label: "Tax Mismatch", count: metrics.gst_mismatch_count },
            { id: "IRP_ONLY", label: "IRP Only", count: metrics.irp_only_count },
          ].map((tab) => {
            const isActive = filterConfig.selected_status === tab.id;
            return (
              <button
                key={tab.id}
                onClick={() => {
                  onFilterChange({ ...filterConfig, selected_status: tab.id as any });
                  setCurrentPage(1);
                }}
                className={`px-3 py-1.5 rounded-lg text-xs font-semibold transition-all cursor-pointer flex items-center gap-1.5 ${
                  isActive
                    ? "bg-[var(--ember-primary)] text-white shadow-sm"
                    : "bg-[var(--ember-surface-raised)] text-[var(--ember-text-secondary)] hover:text-[var(--ember-text-primary)]"
                }`}
              >
                <span>{tab.label}</span>
                <span
                  className={`text-[10px] px-1.5 py-0.2 rounded-full font-mono font-bold ${
                    isActive ? "bg-white/25 text-white" : "bg-[var(--ember-border)] text-[var(--ember-text-primary)]"
                  }`}
                >
                  {tab.count}
                </span>
              </button>
            );
          })}
        </div>

        {/* Search, Tolerance & Options Bar */}
        <div className="flex flex-col sm:flex-row items-center justify-between gap-3 pt-1">
          <div className="relative w-full sm:w-80">
            <Search className="w-4 h-4 absolute left-3 top-1/2 -translate-y-1/2 text-[var(--ember-text-muted)]" />
            <input
              type="text"
              placeholder="Search Invoice No, IRN, Buyer, GSTIN..."
              value={filterConfig.search_query}
              onChange={(e) => {
                onFilterChange({ ...filterConfig, search_query: e.target.value });
                setCurrentPage(1);
              }}
              className="ember-input w-full pl-9 pr-3 py-1.5 text-xs font-medium"
            />
          </div>

          <div className="flex items-center gap-3 w-full sm:w-auto justify-end flex-wrap">
            {/* Tolerance Selector */}
            <div className="flex items-center gap-2 text-xs">
              <span className="text-[var(--ember-text-secondary)] font-medium flex items-center gap-1">
                <Filter className="w-3.5 h-3.5 text-[var(--ember-primary)]" />
                Tolerance:
              </span>
              <select
                value={filterConfig.tolerance_amount}
                onChange={(e) => onFilterChange({ ...filterConfig, tolerance_amount: parseFloat(e.target.value) })}
                className="ember-input px-2.5 py-1 text-xs font-mono font-semibold"
              >
                <option value={0}>± ₹0.00 (Exact)</option>
                <option value={1}>± ₹1.00 (Standard)</option>
                <option value={2}>± ₹2.00 (Relaxed)</option>
                <option value={5}>± ₹5.00 (Permissive)</option>
              </select>
            </div>

            {/* Hide Tolerated Matches Checkbox */}
            <label className="flex items-center gap-1.5 text-xs text-[var(--ember-text-secondary)] cursor-pointer select-none">
              <input
                type="checkbox"
                checked={filterConfig.hide_tolerated_matches || false}
                onChange={(e) => onFilterChange({ ...filterConfig, hide_tolerated_matches: e.target.checked })}
                className="rounded text-[var(--ember-primary)] focus:ring-[var(--ember-primary)] w-3.5 h-3.5 cursor-pointer"
              />
              Hide Rounding Variances
            </label>
          </div>
        </div>
      </div>

      {/* Reconciled Comparison Ledger Table */}
      <div className="overflow-x-auto">
        <table className="w-full text-xs text-left border-collapse">
          <thead>
            <tr className="bg-[var(--ember-surface-raised)] border-b border-[var(--ember-border)] text-[var(--ember-text-muted)] uppercase tracking-wider font-mono text-[10px]">
              <th className="p-3">Status</th>
              <th className="p-3">Doc No & Date</th>
              <th className="p-3">Buyer & GSTIN</th>
              <th className="p-3">IRN & Ack No</th>
              <th className="p-3 text-right">Books Taxable</th>
              <th className="p-3 text-right">IRP Taxable</th>
              <th className="p-3 text-right">Turnover Δ</th>
              <th className="p-3 text-right">Books Tax</th>
              <th className="p-3 text-right">IRP Tax</th>
              <th className="p-3 text-right">Tax Δ</th>
              <th className="p-3 text-center">Action</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-[var(--ember-border-subtle)]">
            {paginatedItems.length === 0 ? (
              <tr>
                <td colSpan={11} className="p-8 text-center text-xs text-[var(--ember-text-muted)]">
                  No records match the current filter criteria.
                </td>
              </tr>
            ) : (
              paginatedItems.map((item) => {
                const invNo = item.books?.invoice_number || item.einvoice?.invoice_number || "-";
                const invDate = item.books?.invoice_date || item.einvoice?.invoice_date || "-";
                const buyerName = item.books?.customer_name || item.einvoice?.customer_name || "Unknown Customer";
                const buyerGstin = item.books?.customer_gstin || item.einvoice?.customer_gstin || "";
                const irn = item.einvoice?.irn || item.books?.irn || "";
                const ackNo = item.einvoice?.ack_no || "";

                const hasTaxableDiff = Math.abs(item.diff_taxable) > filterConfig.tolerance_amount;
                const hasTaxDiff = Math.abs(item.diff_tax) > filterConfig.tolerance_amount;

                return (
                  <tr
                    key={item.key}
                    onClick={() => onInspectItem(item)}
                    className="hover:bg-[var(--ember-surface-raised)] transition-colors cursor-pointer"
                  >
                    <td className="p-3 whitespace-nowrap">{getStatusBadge(item.status, item.status_label)}</td>
                    <td className="p-3 font-mono">
                      <div className="font-bold text-[var(--ember-text-primary)]">{invNo}</div>
                      <div className="text-[10px] text-[var(--ember-text-muted)]">{formatDate(invDate)}</div>
                    </td>
                    <td className="p-3 max-w-[200px]">
                      <div className="font-medium text-[var(--ember-text-primary)] truncate" title={buyerName}>
                        {buyerName}
                      </div>
                      {buyerGstin && (
                        <div className="font-mono text-[10px] text-[var(--ember-text-muted)]">{buyerGstin}</div>
                      )}
                    </td>
                    <td className="p-3 font-mono">
                      {irn ? (
                        <div className="flex items-center gap-1.5">
                          <span
                            className="text-[10px] bg-slate-100 dark:bg-slate-800 px-1.5 py-0.5 rounded border border-slate-300 dark:border-slate-700 text-slate-700 dark:text-slate-300 truncate max-w-[140px]"
                            title={irn}
                          >
                            {irn.substring(0, 12)}...{irn.substring(irn.length - 6)}
                          </span>
                          <button
                            onClick={(e) => handleCopyIrn(e, irn, item.key)}
                            className="p-1 text-[var(--ember-text-muted)] hover:text-[var(--ember-primary)] cursor-pointer"
                            title="Copy 64-character IRN"
                          >
                            {copiedKey === item.key ? (
                              <Check className="w-3.5 h-3.5 text-emerald-500" />
                            ) : (
                              <Copy className="w-3.5 h-3.5" />
                            )}
                          </button>
                        </div>
                      ) : (
                        <span className="text-[10px] text-rose-500 font-bold">NO IRN</span>
                      )}
                      {ackNo && (
                        <div className="text-[10px] text-[var(--ember-text-muted)]">Ack: {ackNo}</div>
                      )}
                    </td>
                    <td className="p-3 font-mono text-right text-[var(--ember-text-primary)]">
                      {item.books?.taxable_value != null ? formatCurrency(item.books.taxable_value) : "-"}
                    </td>
                    <td className="p-3 font-mono text-right text-[var(--ember-text-primary)]">
                      {item.einvoice?.taxable_value != null ? formatCurrency(item.einvoice.taxable_value) : "-"}
                    </td>
                    <td className="p-3 font-mono text-right">
                      {hasTaxableDiff ? (
                        <span className="font-bold text-rose-600 dark:text-rose-400">
                          {item.diff_taxable > 0 ? "+" : ""}
                          {formatCurrency(item.diff_taxable)}
                        </span>
                      ) : (
                        <span className="text-emerald-600 dark:text-emerald-400 font-medium">0.00</span>
                      )}
                    </td>
                    <td className="p-3 font-mono text-right text-[var(--ember-text-primary)]">
                      {item.books?.total_tax != null ? formatCurrency(item.books.total_tax) : "-"}
                    </td>
                    <td className="p-3 font-mono text-right text-[var(--ember-text-primary)]">
                      {item.einvoice?.total_tax != null ? formatCurrency(item.einvoice.total_tax) : "-"}
                    </td>
                    <td className="p-3 font-mono text-right">
                      {hasTaxDiff ? (
                        <span className="font-bold text-rose-600 dark:text-rose-400">
                          {item.diff_tax > 0 ? "+" : ""}
                          {formatCurrency(item.diff_tax)}
                        </span>
                      ) : (
                        <span className="text-emerald-600 dark:text-emerald-400 font-medium">0.00</span>
                      )}
                    </td>
                    <td className="p-3 text-center">
                      <button
                        onClick={(e) => {
                          e.stopPropagation();
                          onInspectItem(item);
                        }}
                        className="p-1.5 rounded-lg text-[var(--ember-text-muted)] hover:text-[var(--ember-primary)] hover:bg-[var(--ember-surface-raised)] transition-colors cursor-pointer"
                        title="Inspect discrepancy details"
                      >
                        <Eye className="w-4 h-4" />
                      </button>
                    </td>
                  </tr>
                );
              })
            )}
          </tbody>
        </table>
      </div>

      {/* Pagination Footer */}
      {totalPages > 1 && (
        <div className="p-4 border-t border-[var(--ember-border-subtle)] flex items-center justify-between text-xs text-[var(--ember-text-secondary)]">
          <div>
            Showing {(currentPage - 1) * pageSize + 1} to {Math.min(currentPage * pageSize, items.length)} of{" "}
            {items.length} records
          </div>
          <div className="flex items-center gap-1">
            <button
              onClick={() => setCurrentPage((p) => Math.max(1, p - 1))}
              disabled={currentPage === 1}
              className="ember-btn-secondary px-2.5 py-1 text-xs disabled:opacity-40 cursor-pointer"
            >
              Previous
            </button>
            <span className="px-3 py-1 font-mono text-xs font-semibold">
              Page {currentPage} of {totalPages}
            </span>
            <button
              onClick={() => setCurrentPage((p) => Math.min(totalPages, p + 1))}
              disabled={currentPage === totalPages}
              className="ember-btn-secondary px-2.5 py-1 text-xs disabled:opacity-40 cursor-pointer"
            >
              Next
            </button>
          </div>
        </div>
      )}
    </div>
  );
};
