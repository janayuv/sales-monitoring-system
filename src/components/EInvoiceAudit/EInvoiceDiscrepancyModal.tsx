import React, { useState } from "react";
import {
  X,
  ShieldAlert,
  ShieldCheck,
  AlertTriangle,
  FileCheck2,
  Edit3,
  Copy,
  Check,
} from "lucide-react";
import { EInvoiceReconItem } from "../../types/einvoiceAuditTypes";
import { formatCurrency, formatDate } from "../../utils/formatters";

interface Props {
  item: EInvoiceReconItem | null;
  onClose: () => void;
  onSaveNotes?: (key: string, notes: string) => void;
}

export const EInvoiceDiscrepancyModal: React.FC<Props> = ({ item, onClose, onSaveNotes }) => {
  if (!item) return null;

  const [notes, setNotes] = useState(item.user_notes || "");
  const [copied, setCopied] = useState(false);

  const isMatched = item.status === "MATCHED";
  const isError =
    item.status === "PENDING_IRN_GENERATION" ||
    item.status === "CANCELLED_MISMATCH" ||
    item.status === "DUPLICATE_IRN";

  const handleCopyIrn = (irn: string) => {
    navigator.clipboard.writeText(irn);
    setCopied(true);
    setTimeout(() => setCopied(false), 1500);
  };

  const diffRow = (
    label: string,
    bVal: any,
    eVal: any,
    diff: number | null,
    isCurrency: boolean = false
  ) => {
    const hasDiff = diff !== null && Math.abs(diff) > 0.001;
    const format = (v: any) => {
      if (v === null || v === undefined || v === "") return "-";
      if (isCurrency && typeof v === "number") return formatCurrency(v);
      return String(v);
    };

    return (
      <tr className={`border-b border-[var(--ember-border-subtle)] ${hasDiff ? "bg-rose-500/5" : ""}`}>
        <td className="p-2.5 font-semibold text-[var(--ember-text-secondary)]">{label}</td>
        <td className="p-2.5 font-mono text-[var(--ember-text-primary)]">{format(bVal)}</td>
        <td className="p-2.5 font-mono text-[var(--ember-text-primary)]">{format(eVal)}</td>
        <td className="p-2.5 font-mono text-right">
          {diff !== null ? (
            <span
              className={`font-bold ${
                diff === 0 ? "text-emerald-600 dark:text-emerald-400" : "text-rose-600 dark:text-rose-400"
              }`}
            >
              {diff > 0 ? "+" : ""}
              {isCurrency ? formatCurrency(diff) : diff.toFixed(2)}
            </span>
          ) : (
            "-"
          )}
        </td>
        <td className="p-2.5 text-center">
          {hasDiff ? (
            <span className="px-2 py-0.5 rounded text-[10px] font-bold bg-rose-500/15 text-rose-600 dark:text-rose-400 border border-rose-500/30">
              DISCREPANCY
            </span>
          ) : (
            <span className="px-2 py-0.5 rounded text-[10px] font-bold bg-emerald-500/15 text-emerald-600 dark:text-emerald-400 border border-emerald-500/30">
              MATCHED
            </span>
          )}
        </td>
      </tr>
    );
  };

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/60 backdrop-blur-xs animate-in fade-in duration-200">
      <div className="ember-card w-full max-w-4xl max-h-[90vh] flex flex-col shadow-2xl border border-[var(--ember-border)] overflow-hidden">
        {/* Modal Header */}
        <div className="p-5 border-b border-[var(--ember-border)] flex items-center justify-between bg-[var(--ember-surface-raised)]">
          <div className="flex items-center gap-3">
            <div
              className={`p-2.5 rounded-xl ${
                isMatched
                  ? "bg-emerald-500/15 text-emerald-600 dark:text-emerald-400"
                  : isError
                  ? "bg-rose-500/15 text-rose-600 dark:text-rose-400"
                  : "bg-amber-500/15 text-amber-600 dark:text-amber-400"
              }`}
            >
              {isMatched ? <ShieldCheck className="w-6 h-6" /> : <ShieldAlert className="w-6 h-6" />}
            </div>
            <div>
              <div className="flex items-center gap-2">
                <h3 className="text-base font-bold font-mono text-[var(--ember-text-primary)]">
                  {item.books?.invoice_number || item.einvoice?.invoice_number}
                </h3>
                <span className="text-xs px-2 py-0.5 rounded font-mono font-bold uppercase bg-[var(--ember-surface)] border border-[var(--ember-border)]">
                  {item.status_label}
                </span>
              </div>
              <p className="text-xs text-[var(--ember-text-secondary)] mt-0.5">
                {item.books?.customer_name || item.einvoice?.customer_name || "Unknown Customer"} | Date:{" "}
                {formatDate(item.books?.invoice_date || item.einvoice?.invoice_date || "")}
              </p>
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
        <div className="p-6 overflow-y-auto space-y-6 text-xs font-sans">
          {/* IRN Details Card */}
          <div className="bg-[var(--ember-surface-raised)] border border-[var(--ember-border)] rounded-xl p-4 space-y-2.5">
            <div className="flex items-center justify-between">
              <span className="text-[11px] font-bold uppercase tracking-wider text-[var(--ember-primary)] flex items-center gap-1.5">
                <FileCheck2 className="w-4 h-4" />
                Invoice Reference Number (IRN) Authentication
              </span>
              <span
                className={`text-[10px] font-bold px-2 py-0.5 rounded-full ${
                  item.is_irn_valid
                    ? "bg-emerald-500/20 text-emerald-700 dark:text-emerald-300"
                    : "bg-rose-500/20 text-rose-700 dark:text-rose-300"
                }`}
              >
                {item.is_irn_valid ? "VALID 64-HEX SHA-256 HASH" : "INVALID / MISSING IRN"}
              </span>
            </div>

            <div className="flex items-center gap-2 bg-black/10 dark:bg-black/30 p-2.5 rounded-lg border border-[var(--ember-border-subtle)]">
              <span className="font-mono text-[11px] select-all break-all text-[var(--ember-text-primary)] flex-1">
                {item.einvoice?.irn || item.books?.irn || "NO IRN GENERATED FOR THIS DOCUMENT"}
              </span>
              {(item.einvoice?.irn || item.books?.irn) && (
                <button
                  onClick={() => handleCopyIrn(item.einvoice?.irn || item.books?.irn || "")}
                  className="ember-btn-secondary px-2.5 py-1 text-xs flex items-center gap-1 cursor-pointer flex-shrink-0"
                >
                  {copied ? <Check className="w-3.5 h-3.5 text-emerald-500" /> : <Copy className="w-3.5 h-3.5" />}
                  {copied ? "Copied" : "Copy"}
                </button>
              )}
            </div>

            <div className="grid grid-cols-2 sm:grid-cols-4 gap-3 text-[11px] pt-1">
              <div>
                <span className="text-[var(--ember-text-muted)] block">Ack Number:</span>
                <span className="font-mono font-semibold text-[var(--ember-text-primary)]">
                  {item.einvoice?.ack_no || "N/A"}
                </span>
              </div>
              <div>
                <span className="text-[var(--ember-text-muted)] block">Ack Date & Time:</span>
                <span className="font-mono font-semibold text-[var(--ember-text-primary)]">
                  {item.einvoice?.ack_date || "N/A"}
                </span>
              </div>
              <div>
                <span className="text-[var(--ember-text-muted)] block">IRP Status:</span>
                <span className="font-mono font-semibold text-[var(--ember-text-primary)]">
                  {item.einvoice?.status || "NOT_FOUND"}
                </span>
              </div>
              <div>
                <span className="text-[var(--ember-text-muted)] block">Books Status:</span>
                <span className="font-mono font-semibold text-[var(--ember-text-primary)]">
                  {item.books?.status || "NOT_FOUND"}
                </span>
              </div>
            </div>
          </div>

          {/* Side-by-Side Dual Ledger Comparison Table */}
          <div className="border border-[var(--ember-border)] rounded-xl overflow-hidden">
            <table className="w-full text-xs text-left">
              <thead>
                <tr className="bg-[var(--ember-surface-raised)] border-b border-[var(--ember-border)] text-[var(--ember-text-muted)] font-mono text-[10px] uppercase">
                  <th className="p-2.5">Attribute</th>
                  <th className="p-2.5">Books (ERP)</th>
                  <th className="p-2.5">IRP Portal (NIC)</th>
                  <th className="p-2.5 text-right">Variance</th>
                  <th className="p-2.5 text-center">Audit Result</th>
                </tr>
              </thead>
              <tbody>
                {diffRow(
                  "Taxable / Assessable Turnover",
                  item.books?.taxable_value,
                  item.einvoice?.taxable_value,
                  item.diff_taxable,
                  true
                )}
                {diffRow("Central GST (CGST)", item.books?.cgst_value, item.einvoice?.cgst_value, item.diff_cgst, true)}
                {diffRow("State GST (SGST)", item.books?.sgst_value, item.einvoice?.sgst_value, item.diff_sgst, true)}
                {diffRow(
                  "Integrated GST (IGST)",
                  item.books?.igst_value,
                  item.einvoice?.igst_value,
                  item.diff_igst,
                  true
                )}
                {diffRow("GST Compensation Cess", item.books?.cess_value, item.einvoice?.cess_value, item.diff_cess, true)}
                {diffRow("Total GST Tax", item.books?.total_tax, item.einvoice?.total_tax, item.diff_tax, true)}
                {diffRow(
                  "Gross Invoice Value",
                  item.books?.total_value,
                  item.einvoice?.total_value,
                  item.diff_total,
                  true
                )}
                {diffRow(
                  "Buyer GSTIN",
                  item.books?.customer_gstin,
                  item.einvoice?.customer_gstin,
                  null
                )}
                {diffRow(
                  "Place of Supply (POS)",
                  item.books?.place_of_supply,
                  item.einvoice?.place_of_supply,
                  null
                )}
              </tbody>
            </table>
          </div>

          {/* Statutory Diagnosis & Recommended Actions */}
          <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div className="p-4 rounded-xl border border-[var(--ember-border)] bg-[var(--ember-surface-raised)] space-y-2">
              <span className="text-[11px] font-bold uppercase tracking-wider text-[var(--ember-text-muted)] flex items-center gap-1.5">
                <AlertTriangle className="w-3.5 h-3.5 text-amber-500" />
                Statutory Root Cause Diagnosis
              </span>
              <p className="text-xs text-[var(--ember-text-primary)] leading-relaxed font-mono">
                {item.audit_diagnosis}
              </p>
            </div>

            <div className="p-4 rounded-xl border border-[var(--ember-border)] bg-[var(--ember-surface-raised)] space-y-2">
              <span className="text-[11px] font-bold uppercase tracking-wider text-[var(--ember-text-muted)] flex items-center gap-1.5">
                <FileCheck2 className="w-3.5 h-3.5 text-emerald-500" />
                Actionable Legal Recommendation
              </span>
              <p className="text-xs text-[var(--ember-text-primary)] leading-relaxed font-mono">
                {item.recommended_action}
              </p>
            </div>
          </div>

          {/* Auditor Working Paper Notes */}
          <div className="space-y-2">
            <label className="text-xs font-bold text-[var(--ember-text-secondary)] uppercase tracking-wide flex items-center gap-1.5">
              <Edit3 className="w-3.5 h-3.5 text-[var(--ember-primary)]" />
              Auditor Working Paper Notes & Disposition
            </label>
            <textarea
              rows={3}
              value={notes}
              onChange={(e) => setNotes(e.target.value)}
              placeholder="Record statutory audit notes, management explanations, or credit note cross-references..."
              className="ember-input w-full p-3 text-xs font-mono"
            />
          </div>
        </div>

        {/* Modal Footer */}
        <div className="p-4 border-t border-[var(--ember-border)] bg-[var(--ember-surface-raised)] flex items-center justify-between">
          <div className="text-[11px] text-[var(--ember-text-muted)]">
            Reference: <strong>GST Rule 48(4) & CGST Section 31</strong>
          </div>

          <div className="flex items-center gap-2">
            <button
              onClick={() => {
                if (onSaveNotes) onSaveNotes(item.key, notes);
                onClose();
              }}
              className="ember-btn-primary px-4 py-2 text-xs font-semibold cursor-pointer shadow-sm"
            >
              Save Working Paper Notes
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
