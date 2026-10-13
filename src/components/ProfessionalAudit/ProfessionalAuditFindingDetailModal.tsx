import React, { useState } from "react";
import {
  X,
  AlertOctagon,
  AlertTriangle,
  Scale,
  FileCheck2,
  Edit3,
} from "lucide-react";
import {
  AuditFinding,
  AuditSeverity,
  WorkpaperStatus,
} from "../../types/professionalAuditTypes";
import { formatCurrency, formatDate } from "../../utils/formatters";

interface Props {
  finding: AuditFinding | null;
  onClose: () => void;
  onSaveNotes?: (id: string, notes: string, status: WorkpaperStatus) => void;
}

export const ProfessionalAuditFindingDetailModal: React.FC<Props> = ({
  finding,
  onClose,
  onSaveNotes,
}) => {
  if (!finding) return null;

  const [notes, setNotes] = useState(finding.auditor_notes || "");
  const [status, setStatus] = useState<WorkpaperStatus>(finding.workpaper_status);

  const getSeverityBadge = (severity: AuditSeverity) => {
    switch (severity) {
      case "CRITICAL":
        return "bg-rose-500/15 text-rose-700 dark:text-rose-300 border-rose-500/30";
      case "HIGH":
        return "bg-orange-500/15 text-orange-700 dark:text-orange-300 border-orange-500/30";
      case "MEDIUM":
        return "bg-amber-500/15 text-amber-700 dark:text-amber-300 border-amber-500/30";
      case "LOW":
      default:
        return "bg-blue-500/15 text-blue-700 dark:text-blue-300 border-blue-500/30";
    }
  };

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/60 backdrop-blur-xs animate-in fade-in duration-200">
      <div className="ember-card w-full max-w-3xl max-h-[90vh] flex flex-col shadow-2xl border border-[var(--ember-border)] overflow-hidden">
        {/* Modal Header */}
        <div className="p-5 border-b border-[var(--ember-border)] flex items-center justify-between bg-[var(--ember-surface-raised)]">
          <div className="flex items-center gap-3">
            <div className={`p-2.5 rounded-xl border ${getSeverityBadge(finding.severity)}`}>
              {finding.severity === "CRITICAL" ? (
                <AlertOctagon className="w-6 h-6" />
              ) : (
                <AlertTriangle className="w-6 h-6" />
              )}
            </div>
            <div>
              <div className="flex items-center gap-2">
                <span className={`text-[10px] font-bold px-2 py-0.5 rounded border uppercase ${getSeverityBadge(finding.severity)}`}>
                  {finding.severity} SEVERITY
                </span>
                <span className="text-xs font-mono text-[var(--ember-text-muted)]">
                  {finding.rule_code}
                </span>
              </div>
              <h3 className="text-base font-bold text-[var(--ember-text-primary)] mt-0.5">
                {finding.title}
              </h3>
            </div>
          </div>

          <button
            onClick={onClose}
            className="p-1.5 rounded-lg text-[var(--ember-text-muted)] hover:text-[var(--ember-text-primary)] hover:bg-[var(--ember-surface)] transition-colors cursor-pointer"
          >
            <X className="w-5 h-5" />
          </button>
        </div>

        {/* Modal Body */}
        <div className="p-6 overflow-y-auto space-y-5 text-xs font-sans">
          {/* Metadata Card */}
          <div className="bg-[var(--ember-surface-raised)] border border-[var(--ember-border)] rounded-xl p-4 grid grid-cols-2 sm:grid-cols-4 gap-3 text-[11px]">
            <div>
              <span className="text-[var(--ember-text-muted)] block">Voucher Reference:</span>
              <span className="font-mono font-bold text-[var(--ember-text-primary)]">{finding.reference_no}</span>
            </div>
            <div>
              <span className="text-[var(--ember-text-muted)] block">Voucher Date:</span>
              <span className="font-mono font-semibold text-[var(--ember-text-primary)]">
                {formatDate(finding.voucher_date)}
              </span>
            </div>
            <div>
              <span className="text-[var(--ember-text-muted)] block">Financial Materiality:</span>
              <span className="font-mono font-bold text-[var(--ember-text-primary)]">
                {finding.amount != null ? formatCurrency(finding.amount) : "N/A"}
              </span>
            </div>
            <div>
              <span className="text-[var(--ember-text-muted)] block">Tax Exposure:</span>
              <span className="font-mono font-bold text-rose-600 dark:text-rose-400">
                {finding.tax_amount != null ? formatCurrency(finding.tax_amount) : "N/A"}
              </span>
            </div>
          </div>

          {finding.customer_name && (
            <div className="p-3 bg-[var(--ember-surface-raised)] border border-[var(--ember-border-subtle)] rounded-lg flex items-center justify-between text-[11px]">
              <div>
                <span className="text-[var(--ember-text-muted)]">Customer / Counterparty: </span>
                <strong className="text-[var(--ember-text-primary)]">{finding.customer_name}</strong>
              </div>
              {finding.customer_gstin && (
                <div className="font-mono text-slate-600 dark:text-slate-300">
                  GSTIN: <strong>{finding.customer_gstin}</strong>
                </div>
              )}
            </div>
          )}

          {/* Statutory Violation Details */}
          <div className="p-4 rounded-xl border border-[var(--ember-border)] bg-[var(--ember-surface-raised)] space-y-2">
            <div className="flex items-center justify-between">
              <span className="text-[11px] font-bold uppercase tracking-wider text-[var(--ember-primary)] flex items-center gap-1.5">
                <Scale className="w-3.5 h-3.5" />
                Statutory Authority & Ground of Exception
              </span>
              <span className="font-mono font-semibold text-[10px] text-[var(--ember-text-muted)]">
                {finding.statutory_reference}
              </span>
            </div>
            <p className="text-xs text-[var(--ember-text-primary)] leading-relaxed font-mono">
              {finding.description}
            </p>
          </div>

          {/* Auditor Recommendation */}
          <div className="p-4 rounded-xl border border-[var(--ember-border)] bg-[var(--ember-surface-raised)] space-y-2">
            <span className="text-[11px] font-bold uppercase tracking-wider text-emerald-600 dark:text-emerald-400 flex items-center gap-1.5">
              <FileCheck2 className="w-3.5 h-3.5" />
              Statutory Remediation & Auditor Recommendation
            </span>
            <p className="text-xs text-[var(--ember-text-primary)] leading-relaxed font-mono">
              {finding.auditor_recommendation}
            </p>
          </div>

          {/* Working Paper Tick & Vouch Status + Notes */}
          <div className="space-y-3 pt-2 border-t border-[var(--ember-border-subtle)]">
            <div className="flex items-center justify-between">
              <label className="text-xs font-bold text-[var(--ember-text-secondary)] uppercase tracking-wide flex items-center gap-1.5">
                <Edit3 className="w-3.5 h-3.5 text-[var(--ember-primary)]" />
                Working Paper Audit Status (Tick & Vouch)
              </label>

              <select
                value={status}
                onChange={(e) => setStatus(e.target.value as any)}
                className="ember-input px-3 py-1 text-xs font-semibold font-mono cursor-pointer"
              >
                <option value="UNREVIEWED">Unreviewed</option>
                <option value="VERIFIED">Verified (Clean / Accepted)</option>
                <option value="QUERY_RAISED">Query Raised to Client</option>
                <option value="ACCEPTED_EXPLANATION">Management Explanation Accepted</option>
                <option value="EXCEPTION_CONFIRMED">Exception Confirmed for Audit Report</option>
              </select>
            </div>

            <div>
              <textarea
                rows={3}
                value={notes}
                onChange={(e) => setNotes(e.target.value)}
                placeholder="Document client explanations, physical document inspection references, or CA audit qualification text..."
                className="ember-input w-full p-3 text-xs font-mono"
              />
            </div>
          </div>
        </div>

        {/* Modal Footer */}
        <div className="p-4 border-t border-[var(--ember-border)] bg-[var(--ember-surface-raised)] flex items-center justify-between">
          <span className="text-[11px] text-[var(--ember-text-muted)] font-mono">
            Audit Checklist Category: <strong>{finding.category_label}</strong>
          </span>

          <div className="flex items-center gap-2">
            <button
              onClick={() => {
                if (onSaveNotes) onSaveNotes(finding.id, notes, status);
                onClose();
              }}
              className="ember-btn-primary px-4 py-2 text-xs font-semibold cursor-pointer shadow-sm"
            >
              Save Working Paper Status
            </button>
            <button onClick={onClose} className="ember-btn-secondary px-3 py-2 text-xs cursor-pointer">
              Close
            </button>
          </div>
        </div>
      </div>
    </div>
  );
};
