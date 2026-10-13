import React from "react";
import { X, Printer } from "lucide-react";
import { EInvoiceReconItem, EInvoiceSummaryMetrics } from "../../types/einvoiceAuditTypes";
import { formatCurrency, formatDate } from "../../utils/formatters";

interface Props {
  metrics: EInvoiceSummaryMetrics;
  items: EInvoiceReconItem[];
  companyName: string;
  companyGstin?: string;
  onClose: () => void;
}

export const EInvoicePrintReportModal: React.FC<Props> = ({
  metrics,
  items,
  companyName,
  companyGstin = "33AAAAA0000A1Z5",
  onClose,
}) => {
  const handlePrint = () => {
    window.print();
  };

  const discrepancyItems = items.filter((i) => i.status !== "MATCHED");

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/70 backdrop-blur-xs">
      <div className="ember-card w-full max-w-5xl max-h-[92vh] flex flex-col shadow-2xl border border-[var(--ember-border)] overflow-hidden bg-white text-slate-900 dark:bg-slate-900 dark:text-slate-100 print:max-w-none print:m-0 print:border-0 print:shadow-none print:h-auto print:max-h-none print:overflow-visible">
        {/* Top Action Bar (Hidden during print) */}
        <div className="p-4 border-b border-slate-200 dark:border-slate-800 flex items-center justify-between bg-slate-50 dark:bg-slate-800/80 print:hidden">
          <div className="flex items-center gap-2">
            <Printer className="w-5 h-5 text-[var(--ember-primary)]" />
            <h3 className="text-sm font-bold font-serif text-[var(--ember-text-primary)]">
              Formal E-Invoice Statutory Compliance Certificate (Print Preview)
            </h3>
          </div>
          <div className="flex items-center gap-2">
            <button
              onClick={handlePrint}
              className="px-4 py-1.5 bg-emerald-600 hover:bg-emerald-500 text-white rounded-lg text-xs font-semibold flex items-center gap-1.5 cursor-pointer shadow-sm transition-colors"
            >
              <Printer className="w-4 h-4" />
              Print / Save as PDF
            </button>
            <button
              onClick={onClose}
              className="p-1.5 rounded-lg text-slate-500 hover:text-slate-900 dark:hover:text-slate-100 hover:bg-slate-200 dark:hover:bg-slate-700 transition-colors cursor-pointer"
            >
              <X className="w-5 h-5" />
            </button>
          </div>
        </div>

        {/* Printable Document Content */}
        <div className="p-8 overflow-y-auto space-y-6 text-xs print:p-0 print:overflow-visible font-sans">
          {/* Header Block */}
          <div className="border-b-2 border-slate-800 pb-4 flex justify-between items-start">
            <div>
              <span className="text-[10px] font-mono tracking-wider font-bold text-slate-500 uppercase">
                Statutory GST E-Invoice Reconciliation Certificate
              </span>
              <h1 className="text-xl font-bold font-serif uppercase tracking-wide text-slate-900 dark:text-slate-100 mt-0.5">
                {companyName || "Sales Monitoring System"}
              </h1>
              <div className="mt-1 space-y-0.5 text-slate-600 dark:text-slate-300 font-mono text-[11px]">
                <p>
                  <strong>GSTIN:</strong> {companyGstin}
                </p>
                <p>
                  <strong>Statutory Scope:</strong> E-Invoice Rule 48(4) Verification vs Outward Books Register
                </p>
              </div>
            </div>

            <div className="text-right text-[11px] font-mono text-slate-600 dark:text-slate-300">
              <p>
                <strong>Audit Date:</strong> {new Date().toLocaleDateString("en-IN")}
              </p>
              <p>
                <strong>Audit Time:</strong> {new Date().toLocaleTimeString("en-IN")}
              </p>
              <div className="mt-2 inline-block px-3 py-1 bg-slate-100 dark:bg-slate-800 border border-slate-300 dark:border-slate-700 rounded font-bold">
                Compliance Rate: {metrics.matched_percent}%
              </div>
            </div>
          </div>

          {/* Executive Metrics Grid */}
          <div className="grid grid-cols-4 gap-4 p-4 bg-slate-50 dark:bg-slate-800/40 rounded-lg border border-slate-200 dark:border-slate-700 text-[11px]">
            <div>
              <span className="text-slate-500 block">Total Documents Examined</span>
              <strong className="text-base font-mono">{metrics.total_records}</strong>
            </div>
            <div>
              <span className="text-slate-500 block">Matched with Valid IRN</span>
              <strong className="text-base font-mono text-emerald-600 dark:text-emerald-400">
                {metrics.matched_count}
              </strong>
            </div>
            <div>
              <span className="text-slate-500 block">Pending IRN (Rule 48(4) Risk)</span>
              <strong className="text-base font-mono text-rose-600 dark:text-rose-400">
                {metrics.pending_irn_generation_count}
              </strong>
            </div>
            <div>
              <span className="text-slate-500 block">Net Turnover Variance</span>
              <strong className="text-base font-mono text-slate-900 dark:text-slate-100">
                {formatCurrency(metrics.net_diff_taxable)}
              </strong>
            </div>
          </div>

          {/* Summary Turnover & Tax Table */}
          <div className="border border-slate-200 dark:border-slate-700 rounded-lg overflow-hidden">
            <table className="w-full text-xs text-left">
              <thead className="bg-slate-100 dark:bg-slate-800 border-b border-slate-200 dark:border-slate-700 font-mono text-[10px] uppercase text-slate-600 dark:text-slate-400">
                <tr>
                  <th className="p-2.5">Schedule</th>
                  <th className="p-2.5 text-right">Books Sales (ERP)</th>
                  <th className="p-2.5 text-right">IRP Portal (NIC)</th>
                  <th className="p-2.5 text-right">Variance (Books - IRP)</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-200 dark:divide-slate-800 font-mono">
                <tr>
                  <td className="p-2.5 font-sans font-semibold">Total Assessable / Taxable Turnover</td>
                  <td className="p-2.5 text-right">{formatCurrency(metrics.books_total_taxable)}</td>
                  <td className="p-2.5 text-right">{formatCurrency(metrics.irp_total_taxable)}</td>
                  <td className="p-2.5 text-right font-bold">{formatCurrency(metrics.net_diff_taxable)}</td>
                </tr>
                <tr>
                  <td className="p-2.5 font-sans font-semibold">Total GST Taxes (IGST + CGST + SGST + Cess)</td>
                  <td className="p-2.5 text-right">{formatCurrency(metrics.books_total_tax)}</td>
                  <td className="p-2.5 text-right">{formatCurrency(metrics.irp_total_tax)}</td>
                  <td className="p-2.5 text-right font-bold">{formatCurrency(metrics.net_diff_tax)}</td>
                </tr>
                <tr>
                  <td className="p-2.5 font-sans font-semibold">Gross Document Value</td>
                  <td className="p-2.5 text-right">{formatCurrency(metrics.books_total_value)}</td>
                  <td className="p-2.5 text-right">{formatCurrency(metrics.irp_total_value)}</td>
                  <td className="p-2.5 text-right font-bold">{formatCurrency(metrics.net_diff_total)}</td>
                </tr>
              </tbody>
            </table>
          </div>

          {/* Exceptions & Discrepancies Schedule */}
          <div className="space-y-2">
            <h3 className="font-bold font-serif text-sm text-slate-800 dark:text-slate-200 uppercase tracking-wide">
              Annexure A: Schedule of Non-Compliant Documents & Variances ({discrepancyItems.length})
            </h3>
            {discrepancyItems.length === 0 ? (
              <p className="text-xs text-slate-500 italic p-3 bg-slate-50 dark:bg-slate-800/50 rounded border border-slate-200 dark:border-slate-700">
                All outward sales records are fully reconciled with valid 64-character IRN hashes on the IRP portal. Zero non-compliance found.
              </p>
            ) : (
              <div className="border border-slate-200 dark:border-slate-700 rounded-lg overflow-hidden">
                <table className="w-full text-[11px] text-left border-collapse">
                  <thead className="bg-slate-100 dark:bg-slate-800 border-b border-slate-200 dark:border-slate-700 font-mono text-[10px] uppercase text-slate-600 dark:text-slate-400">
                    <tr>
                      <th className="p-2">Doc No</th>
                      <th className="p-2">Date</th>
                      <th className="p-2">Buyer</th>
                      <th className="p-2">Status</th>
                      <th className="p-2 text-right">Books Taxable</th>
                      <th className="p-2 text-right">IRP Taxable</th>
                      <th className="p-2 text-right">Turnover Δ</th>
                      <th className="p-2">Audit Diagnosis</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-slate-200 dark:divide-slate-800 font-mono">
                    {discrepancyItems.slice(0, 50).map((itm) => (
                      <tr key={itm.key}>
                        <td className="p-2 font-bold">{itm.books?.invoice_number || itm.einvoice?.invoice_number}</td>
                        <td className="p-2">{formatDate(itm.books?.invoice_date || itm.einvoice?.invoice_date || "")}</td>
                        <td className="p-2 truncate max-w-[120px] font-sans">
                          {itm.books?.customer_name || itm.einvoice?.customer_name}
                        </td>
                        <td className="p-2 font-sans font-semibold text-[10px]">{itm.status_label}</td>
                        <td className="p-2 text-right">
                          {itm.books?.taxable_value != null ? formatCurrency(itm.books.taxable_value) : "-"}
                        </td>
                        <td className="p-2 text-right">
                          {itm.einvoice?.taxable_value != null ? formatCurrency(itm.einvoice.taxable_value) : "-"}
                        </td>
                        <td className="p-2 text-right font-bold text-rose-600">
                          {itm.diff_taxable !== 0 ? formatCurrency(itm.diff_taxable) : "0.00"}
                        </td>
                        <td className="p-2 font-sans text-[10px] text-slate-600 dark:text-slate-400 max-w-[200px]">
                          {itm.audit_diagnosis}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </div>

          {/* Statutory Auditor Declaration & Sign-off Block */}
          <div className="border-t-2 border-slate-300 dark:border-slate-700 pt-6 mt-8 space-y-6">
            <p className="text-[11px] leading-relaxed text-slate-700 dark:text-slate-300 font-sans italic">
              "We have audited the electronic invoice registers of <strong>{companyName}</strong> against the official Invoice Registration Portal (IRP) data in accordance with the provisions of Rule 48(4) of the Central Goods and Services Tax Rules, 2017. In our professional opinion, subject to the variances outlined in Annexure A, the taxable turnover and tax heads have been verified against statutory records."
            </p>

            <div className="grid grid-cols-2 gap-8 pt-4">
              <div className="space-y-1">
                <div className="h-12 border-b border-slate-400"></div>
                <span className="font-bold block text-[11px]">Prepared by: Tax / Accounts Executive</span>
                <span className="text-[10px] text-slate-500 block">Date & Seal</span>
              </div>
              <div className="space-y-1 text-right">
                <div className="h-12 border-b border-slate-400"></div>
                <span className="font-bold block text-[11px]">Authorized Statutory Signatory / CA</span>
                <span className="text-[10px] text-slate-500 block">Membership No / UDIN Placeholder</span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
};
