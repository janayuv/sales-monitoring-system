import React, { useState } from "react";
import {
  Search,
  Eye,
  AlertOctagon,
  AlertTriangle,
  Info,
} from "lucide-react";
import {
  AuditFinding,
  AuditSeverity,
  ProfessionalAuditFilterConfig,
  WorkpaperStatus,
} from "../../types/professionalAuditTypes";
import { formatCurrency, formatDate } from "../../utils/formatters";

interface Props {
  findings: AuditFinding[];
  filterConfig: ProfessionalAuditFilterConfig;
  onFilterChange: (config: ProfessionalAuditFilterConfig) => void;
  onInspectFinding: (finding: AuditFinding) => void;
  onUpdateWorkpaperStatus: (id: string, status: WorkpaperStatus) => void;
}

export const ProfessionalAuditFindingsTable: React.FC<Props> = ({
  findings,
  filterConfig,
  onFilterChange,
  onInspectFinding,
  onUpdateWorkpaperStatus,
}) => {
  const [currentPage, setCurrentPage] = useState(1);
  const pageSize = 25;

  const getSeverityBadge = (severity: AuditSeverity) => {
    switch (severity) {
      case "CRITICAL":
        return (
          <span className="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full text-[10px] font-bold bg-rose-500/15 text-rose-700 dark:text-rose-300 border border-rose-500/30">
            <AlertOctagon className="w-3 h-3" />
            CRITICAL
          </span>
        );
      case "HIGH":
        return (
          <span className="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full text-[10px] font-bold bg-orange-500/15 text-orange-700 dark:text-orange-300 border border-orange-500/30">
            <AlertTriangle className="w-3 h-3" />
            HIGH RISK
          </span>
        );
      case "MEDIUM":
        return (
          <span className="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full text-[10px] font-bold bg-amber-500/15 text-amber-700 dark:text-amber-300 border border-amber-500/30">
            <AlertTriangle className="w-3 h-3" />
            MEDIUM
          </span>
        );
      case "LOW":
      default:
        return (
          <span className="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full text-[10px] font-bold bg-blue-500/15 text-blue-700 dark:text-blue-300 border border-blue-500/30">
            <Info className="w-3 h-3" />
            LOW RISK
          </span>
        );
    }
  };

  const getWorkpaperBadge = (status: WorkpaperStatus) => {
    switch (status) {
      case "VERIFIED":
        return "bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 border-emerald-500/30";
      case "QUERY_RAISED":
        return "bg-blue-500/15 text-blue-700 dark:text-blue-300 border-blue-500/30";
      case "ACCEPTED_EXPLANATION":
        return "bg-purple-500/15 text-purple-700 dark:text-purple-300 border-purple-500/30";
      case "EXCEPTION_CONFIRMED":
        return "bg-rose-500/15 text-rose-700 dark:text-rose-300 border-rose-500/30";
      case "UNREVIEWED":
      default:
        return "bg-slate-500/15 text-slate-700 dark:text-slate-300 border-slate-500/30";
    }
  };

  const totalPages = Math.ceil(findings.length / pageSize) || 1;
  const paginatedFindings = findings.slice((currentPage - 1) * pageSize, currentPage * pageSize);

  return (
    <div className="ember-card overflow-hidden space-y-4">
      {/* Control Bar: Severity Pills, Search & Workpaper Filter */}
      <div className="p-4 border-b border-[var(--ember-border-subtle)] space-y-3">
        {/* Severity Filter Pills */}
        <div className="flex items-center gap-1.5 flex-wrap">
          {[
            { id: "ALL", label: "All Exceptions" },
            { id: "CRITICAL", label: "Critical" },
            { id: "HIGH", label: "High Risk" },
            { id: "MEDIUM", label: "Medium" },
            { id: "LOW", label: "Low" },
          ].map((sev) => {
            const isActive = filterConfig.selected_severity === sev.id;
            return (
              <button
                key={sev.id}
                onClick={() => {
                  onFilterChange({ ...filterConfig, selected_severity: sev.id as any });
                  setCurrentPage(1);
                }}
                className={`px-3 py-1.5 rounded-lg text-xs font-semibold transition-all cursor-pointer ${
                  isActive
                    ? "bg-[var(--ember-primary)] text-white shadow-sm"
                    : "bg-[var(--ember-surface-raised)] text-[var(--ember-text-secondary)] hover:text-[var(--ember-text-primary)]"
                }`}
              >
                {sev.label}
              </button>
            );
          })}
        </div>

        {/* Search & Workpaper Status Filter */}
        <div className="flex flex-col sm:flex-row items-center justify-between gap-3 pt-1">
          <div className="relative w-full sm:w-80">
            <Search className="w-4 h-4 absolute left-3 top-1/2 -translate-y-1/2 text-[var(--ember-text-muted)]" />
            <input
              type="text"
              placeholder="Search finding, ref no, statutory rule, buyer..."
              value={filterConfig.search_query}
              onChange={(e) => {
                onFilterChange({ ...filterConfig, search_query: e.target.value });
                setCurrentPage(1);
              }}
              className="ember-input w-full pl-9 pr-3 py-1.5 text-xs font-medium"
            />
          </div>

          <div className="flex items-center gap-3 w-full sm:w-auto justify-end">
            <span className="text-xs text-[var(--ember-text-secondary)] font-medium whitespace-nowrap">
              Audit Status:
            </span>
            <select
              value={filterConfig.selected_workpaper_status}
              onChange={(e) => {
                onFilterChange({ ...filterConfig, selected_workpaper_status: e.target.value as any });
                setCurrentPage(1);
              }}
              className="ember-input px-2.5 py-1 text-xs font-semibold"
            >
              <option value="ALL">All Statuses</option>
              <option value="UNREVIEWED">Unreviewed</option>
              <option value="VERIFIED">Verified / Clean</option>
              <option value="QUERY_RAISED">Query Raised to Client</option>
              <option value="ACCEPTED_EXPLANATION">Explanation Accepted</option>
              <option value="EXCEPTION_CONFIRMED">Exception Confirmed</option>
            </select>
          </div>
        </div>
      </div>

      {/* Findings Ledger Table */}
      <div className="overflow-x-auto">
        <table className="w-full text-xs text-left border-collapse">
          <thead>
            <tr className="bg-[var(--ember-surface-raised)] border-b border-[var(--ember-border)] text-[var(--ember-text-muted)] font-mono text-[10px] uppercase">
              <th className="p-3">Severity</th>
              <th className="p-3">Voucher Ref & Date</th>
              <th className="p-3">Customer & GSTIN</th>
              <th className="p-3">Statutory Rule & Finding</th>
              <th className="p-3 text-right">Voucher Value</th>
              <th className="p-3 text-center">Tick & Vouch Status</th>
              <th className="p-3 text-center">Action</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-[var(--ember-border-subtle)]">
            {paginatedFindings.length === 0 ? (
              <tr>
                <td colSpan={7} className="p-8 text-center text-xs text-[var(--ember-text-muted)]">
                  No statutory exceptions match the selected criteria.
                </td>
              </tr>
            ) : (
              paginatedFindings.map((finding) => (
                <tr
                  key={finding.id}
                  onClick={() => onInspectFinding(finding)}
                  className="hover:bg-[var(--ember-surface-raised)] transition-colors cursor-pointer"
                >
                  <td className="p-3 whitespace-nowrap">{getSeverityBadge(finding.severity)}</td>
                  <td className="p-3 font-mono">
                    <div className="font-bold text-[var(--ember-text-primary)]">{finding.reference_no}</div>
                    <div className="text-[10px] text-[var(--ember-text-muted)]">{formatDate(finding.voucher_date)}</div>
                  </td>
                  <td className="p-3 max-w-[180px]">
                    <div className="font-medium text-[var(--ember-text-primary)] truncate" title={finding.customer_name}>
                      {finding.customer_name || "-"}
                    </div>
                    {finding.customer_gstin && (
                      <div className="font-mono text-[10px] text-[var(--ember-text-muted)]">{finding.customer_gstin}</div>
                    )}
                  </td>
                  <td className="p-3 max-w-[320px]">
                    <div className="font-bold text-[var(--ember-text-primary)]">{finding.title}</div>
                    <div className="text-[10px] text-[var(--ember-text-muted)] font-mono">
                      {finding.statutory_reference} | {finding.rule_code}
                    </div>
                    <div className="text-[11px] text-[var(--ember-text-secondary)] mt-0.5 line-clamp-1">
                      {finding.description}
                    </div>
                  </td>
                  <td className="p-3 font-mono text-right font-semibold text-[var(--ember-text-primary)]">
                    {finding.amount != null ? formatCurrency(finding.amount) : "-"}
                  </td>
                  <td className="p-3 text-center" onClick={(e) => e.stopPropagation()}>
                    <select
                      value={finding.workpaper_status}
                      onChange={(e) => onUpdateWorkpaperStatus(finding.id, e.target.value as any)}
                      className={`text-[10px] font-bold px-2 py-1 rounded border cursor-pointer ${getWorkpaperBadge(
                        finding.workpaper_status
                      )}`}
                    >
                      <option value="UNREVIEWED">Unreviewed</option>
                      <option value="VERIFIED">Verified (OK)</option>
                      <option value="QUERY_RAISED">Query Raised</option>
                      <option value="ACCEPTED_EXPLANATION">Explanation Accepted</option>
                      <option value="EXCEPTION_CONFIRMED">Exception Confirmed</option>
                    </select>
                  </td>
                  <td className="p-3 text-center">
                    <button
                      onClick={(e) => {
                        e.stopPropagation();
                        onInspectFinding(finding);
                      }}
                      className="p-1.5 rounded-lg text-[var(--ember-text-muted)] hover:text-[var(--ember-primary)] hover:bg-[var(--ember-surface-raised)] transition-colors cursor-pointer"
                      title="Inspect finding details & statutory rule"
                    >
                      <Eye className="w-4 h-4" />
                    </button>
                  </td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>

      {/* Pagination Footer */}
      {totalPages > 1 && (
        <div className="p-4 border-t border-[var(--ember-border-subtle)] flex items-center justify-between text-xs text-[var(--ember-text-secondary)]">
          <div>
            Showing {(currentPage - 1) * pageSize + 1} to {Math.min(currentPage * pageSize, findings.length)} of{" "}
            {findings.length} findings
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
