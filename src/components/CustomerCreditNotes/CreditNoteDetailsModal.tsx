import React from "react";
import { FileText, Printer, X } from "lucide-react";
import { CreditNoteDetails } from "../../types/bindings/CreditNoteDetails";

export interface CreditNoteDetailsModalProps {
  creditNoteNo: string;
  details: CreditNoteDetails;
  onPrint: (creditNoteNo: string) => void;
  onClose: () => void;
}

export const CreditNoteDetailsModal: React.FC<CreditNoteDetailsModalProps> = ({
  creditNoteNo,
  details,
  onPrint,
  onClose,
}) => {
  return (
    <div className="fixed inset-0 z-50 bg-slate-950/80 backdrop-blur-md overflow-y-auto p-4 sm:p-6 flex justify-center items-start pt-6 sm:pt-10 print:hidden">
      <div className="ember-card bg-[var(--ember-surface)] border border-[var(--ember-border)] text-[var(--ember-text-primary)] w-full max-w-4xl rounded-2xl shadow-2xl overflow-hidden flex flex-col my-auto">
        <div className="px-6 py-4 border-b border-[var(--ember-border)] flex justify-between items-center bg-[var(--ember-surface-raised)]">
          <div className="flex items-center gap-3">
            <div className="p-2.5 bg-[var(--ember-primary-light)] text-[var(--ember-primary)] rounded-xl">
              <FileText className="w-5 h-5" />
            </div>
            <div>
              <h2 className="text-lg font-bold font-serif text-[var(--ember-text-primary)] tracking-wide flex items-center gap-2">
                Credit Note Details: <span className="font-mono text-[var(--ember-primary)]">{creditNoteNo}</span>
              </h2>
              <p className="text-xs text-[var(--ember-text-muted)] font-sans mt-0.5">
                Audit Trail, Items & Tax Breakdown
              </p>
            </div>
          </div>
          <div className="flex items-center gap-2">
            <button
              onClick={() => onPrint(creditNoteNo)}
              className="px-3.5 py-1.5 bg-[var(--ember-primary)] hover:bg-[var(--ember-primary-hover)] text-white text-xs font-bold rounded-lg shadow-sm cursor-pointer inline-flex items-center gap-1.5 transition-all"
            >
              <Printer className="w-3.5 h-3.5" /> View Voucher
            </button>
            <button
              onClick={onClose}
              className="p-1.5 text-[var(--ember-text-muted)] hover:text-[var(--ember-text-primary)] hover:bg-[var(--ember-surface-raised)] rounded-lg transition-colors cursor-pointer"
              title="Close modal"
            >
              <X className="w-5 h-5" />
            </button>
          </div>
        </div>

        <div className="p-6 space-y-6 flex-1 overflow-y-auto max-h-[75vh]">
          <div className="grid grid-cols-3 gap-4 text-xs font-sans">
            <div className="bg-[var(--ember-bg)] border border-[var(--ember-border)] rounded-xl p-4 space-y-1.5 shadow-xs">
              <span className="text-[11px] font-bold uppercase tracking-wider text-[var(--ember-primary)] block mb-1">
                Document Info
              </span>
              <div>
                <span className="font-semibold text-[var(--ember-text-secondary)]">Invoice:</span>{" "}
                <span className="font-mono font-bold text-[var(--ember-text-primary)]">
                  {details.header.invoice_number}
                </span>
              </div>
              <div>
                <span className="font-semibold text-[var(--ember-text-secondary)]">Date:</span>{" "}
                <span className="font-mono text-[var(--ember-text-primary)]">
                  {details.header.credit_note_date}
                </span>
              </div>
              <div>
                <span className="font-semibold text-[var(--ember-text-secondary)]">Revision:</span>{" "}
                <span className="font-mono text-[var(--ember-text-primary)]">
                  #{details.header.revision_no}
                </span>
              </div>
              <div>
                <span className="font-semibold text-[var(--ember-text-secondary)]">Created:</span>{" "}
                <span className="text-[var(--ember-text-muted)]">{details.header.created_at}</span>
              </div>
            </div>

            <div className="bg-[var(--ember-bg)] border border-[var(--ember-border)] rounded-xl p-4 space-y-1.5 shadow-xs">
              <span className="text-[11px] font-bold uppercase tracking-wider text-[var(--ember-primary)] block mb-1">
                Workflow / Prints
              </span>
              <div className="flex items-center gap-1.5">
                <span className="font-semibold text-[var(--ember-text-secondary)]">Status:</span>
                <span
                  className={`font-bold uppercase px-2 py-0.5 rounded text-[10px] ${
                    details.header.status === "Approved"
                      ? "bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 border border-emerald-500/30"
                      : "bg-amber-500/15 text-amber-700 dark:text-amber-300 border border-amber-500/30"
                  }`}
                >
                  {details.header.status}
                </span>
              </div>
              <div>
                <span className="font-semibold text-[var(--ember-text-secondary)]">Print Count:</span>{" "}
                <span className="font-mono font-bold text-[var(--ember-text-primary)]">
                  {details.header.print_count}
                </span>
              </div>
              {details.header.approved_by && (
                <div>
                  <span className="font-semibold text-[var(--ember-text-secondary)]">Approved By:</span>{" "}
                  <span className="text-[var(--ember-text-primary)]">{details.header.approved_by}</span>
                </div>
              )}
              {details.header.approved_at && (
                <div>
                  <span className="font-semibold text-[var(--ember-text-secondary)]">Approved At:</span>{" "}
                  <span className="text-[var(--ember-text-muted)]">{details.header.approved_at}</span>
                </div>
              )}
            </div>

            <div className="bg-[var(--ember-bg)] border border-[var(--ember-border)] rounded-xl p-4 space-y-1.5 shadow-xs">
              <span className="text-[11px] font-bold uppercase tracking-wider text-[var(--ember-primary)] block mb-1">
                Customer Snapshot
              </span>
              <div className="font-bold text-[var(--ember-text-primary)] truncate">
                {details.header.frozen_customer_name}
              </div>
              <div className="truncate text-[var(--ember-text-secondary)]">
                <span className="font-semibold">GSTIN:</span> {details.header.frozen_customer_gstin || "N/A"}
              </div>
              <div className="truncate text-[var(--ember-text-secondary)]">
                <span className="font-semibold">PAN:</span> {details.header.frozen_customer_pan || "N/A"}
              </div>
            </div>
          </div>

          <div className="grid grid-cols-2 gap-4 text-xs bg-[var(--ember-bg)] border border-[var(--ember-border)] p-4 rounded-xl shadow-xs font-sans">
            <div>
              <span className="text-[11px] font-bold uppercase tracking-wider text-[var(--ember-text-secondary)] block mb-1">
                Reason for Issuance
              </span>
              <p className="italic text-[var(--ember-text-primary)] font-serif">
                {details.header.reason || "No reason specified"}
              </p>
            </div>
            <div>
              <span className="text-[11px] font-bold uppercase tracking-wider text-[var(--ember-text-secondary)] block mb-1">
                Internal Remarks
              </span>
              <p className="text-[var(--ember-text-secondary)]">{details.header.remarks || "No remarks"}</p>
            </div>
          </div>

          <div className="space-y-2">
            <span className="text-xs font-bold uppercase tracking-wider text-[var(--ember-text-secondary)] block">
              Line Items
            </span>
            <div className="border border-[var(--ember-border)] rounded-xl overflow-hidden bg-[var(--ember-bg)] shadow-xs">
              <table className="w-full text-left text-xs">
                <thead>
                  <tr className="bg-[var(--ember-surface-raised)] text-[var(--ember-text-secondary)] font-bold border-b border-[var(--ember-border)] uppercase tracking-wider text-[11px]">
                    <th className="p-3">Part Code</th>
                    <th className="p-3 text-right">Credited Qty</th>
                    <th className="p-3 text-right">Unit Rate (₹)</th>
                    <th className="p-3 text-right">Taxable Value (₹)</th>
                    <th className="p-3 text-right">GST Rate</th>
                    <th className="p-3 text-right">CGST / SGST / IGST</th>
                    <th className="p-3 text-right">Total (₹)</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-[var(--ember-border-subtle)] text-[var(--ember-text-secondary)] font-sans">
                  {details.items.map((line, idx) => (
                    <tr key={idx} className="hover:bg-[var(--ember-surface-raised)]/40 transition-colors">
                      <td className="p-3 font-mono font-bold text-[var(--ember-primary)]">{line.part_code}</td>
                      <td className="p-3 text-right font-mono font-bold text-[var(--ember-text-primary)]">
                        {line.quantity}
                      </td>
                      <td className="p-3 text-right font-mono">₹{line.rate_pre_unit.toFixed(2)}</td>
                      <td className="p-3 text-right font-mono">₹{line.assessable_value.toFixed(2)}</td>
                      <td className="p-3 text-right font-mono">
                        {(line.cgst_rate + line.sgst_rate + line.igst_rate).toFixed(1)}%
                      </td>
                      <td className="p-3 text-right font-mono text-[10px] text-[var(--ember-text-muted)]">
                        ₹{line.cgst_amount.toFixed(2)} / ₹{line.sgst_amount.toFixed(2)} / ₹
                        {line.igst_amount.toFixed(2)}
                      </td>
                      <td className="p-3 text-right font-mono font-bold text-emerald-600 dark:text-emerald-400">
                        ₹{line.total_value.toFixed(2)}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>

          <div className="flex justify-end font-sans">
            <div className="w-80 bg-[var(--ember-bg)] border border-[var(--ember-border)] rounded-xl p-4 space-y-2 text-xs shadow-xs">
              <div className="flex justify-between text-[var(--ember-text-secondary)]">
                <span>Subtotal (Taxable):</span>
                <span className="font-mono font-semibold text-[var(--ember-text-primary)]">
                  ₹{details.tax_summary.total_taxable.toFixed(2)}
                </span>
              </div>
              <div className="flex justify-between text-[var(--ember-text-secondary)]">
                <span>CGST Amount:</span>
                <span className="font-mono text-[var(--ember-text-secondary)]">
                  ₹{details.tax_summary.total_cgst.toFixed(2)}
                </span>
              </div>
              <div className="flex justify-between text-[var(--ember-text-secondary)]">
                <span>SGST Amount:</span>
                <span className="font-mono text-[var(--ember-text-secondary)]">
                  ₹{details.tax_summary.total_sgst.toFixed(2)}
                </span>
              </div>
              <div className="flex justify-between text-[var(--ember-text-secondary)]">
                <span>IGST Amount:</span>
                <span className="font-mono text-[var(--ember-text-secondary)]">
                  ₹{details.tax_summary.total_igst.toFixed(2)}
                </span>
              </div>
              <div className="flex justify-between font-bold border-t border-[var(--ember-border)] pt-2 text-sm text-[var(--ember-primary)]">
                <span>Grand Total:</span>
                <span className="font-mono font-black text-emerald-600 dark:text-emerald-400">
                  ₹{details.tax_summary.total_value.toFixed(2)}
                </span>
              </div>
            </div>
          </div>

          <div className="space-y-3 border-t border-[var(--ember-border)] pt-5">
            <span className="text-xs font-bold uppercase tracking-wider text-[var(--ember-text-secondary)] block">
              Audit Timeline Log
            </span>
            {details.audit_timeline.length === 0 ? (
              <p className="text-xs text-[var(--ember-text-muted)] italic">No audit records found.</p>
            ) : (
              <div className="relative border-l-2 border-[var(--ember-primary)]/40 pl-4 ml-2 space-y-4">
                {details.audit_timeline.map((log) => (
                  <div key={log.id} className="relative text-xs font-sans">
                    <div className="absolute -left-[21px] top-1.5 bg-[var(--ember-primary)] rounded-full w-2.5 h-2.5" />
                    <div className="flex items-center gap-2 text-[var(--ember-text-secondary)] mb-0.5">
                      <span className="font-bold text-[var(--ember-text-primary)]">{log.user_action}</span>
                      <span>•</span>
                      <span className="font-mono text-[10px] text-[var(--ember-text-muted)]">{log.timestamp}</span>
                    </div>
                    {log.new_value && (
                      <div className="bg-[var(--ember-bg)] border border-[var(--ember-border)] p-2.5 rounded-lg mt-1 font-mono text-[10px] text-[var(--ember-text-secondary)] overflow-x-auto max-w-full">
                        {log.new_value}
                      </div>
                    )}
                  </div>
                ))}
              </div>
            )}
          </div>
        </div>

        <div className="px-6 py-4 border-t border-[var(--ember-border)] bg-[var(--ember-surface-raised)] flex justify-between items-center">
          <button
            onClick={() => onPrint(creditNoteNo)}
            className="ember-btn-primary px-4 py-2 text-xs flex items-center gap-1.5 cursor-pointer"
          >
            <Printer className="w-3.5 h-3.5" /> Print / Save Voucher
          </button>
          <button onClick={onClose} className="ember-btn-secondary px-5 py-2 text-xs cursor-pointer">
            Close View
          </button>
        </div>
      </div>
    </div>
  );
};
