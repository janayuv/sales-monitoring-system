import React from "react";
import { X, Printer } from "lucide-react";
import { AuditFinding, ProfessionalAuditMetrics } from "../../types/professionalAuditTypes";
import { formatCurrency, formatDate } from "../../utils/formatters";

interface Props {
  metrics: ProfessionalAuditMetrics;
  findings: AuditFinding[];
  companyName: string;
  companyGstin?: string;
  onClose: () => void;
}

export const ProfessionalAuditReportModal: React.FC<Props> = ({
  metrics,
  findings,
  companyName,
  companyGstin = "33AAAAA0000A1Z5",
  onClose,
}) => {
  const handlePrint = () => {
    window.print();
  };

  const significantFindings = findings.filter(
    (f) => f.severity === "CRITICAL" || f.severity === "HIGH" || f.workpaper_status === "EXCEPTION_CONFIRMED"
  );

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/70 backdrop-blur-xs">
      <div className="ember-card w-full max-w-5xl max-h-[92vh] flex flex-col shadow-2xl border border-[var(--ember-border)] overflow-hidden bg-white text-slate-900 dark:bg-slate-900 dark:text-slate-100 print:max-w-none print:m-0 print:border-0 print:shadow-none print:h-auto print:max-h-none print:overflow-visible">
        {/* Top Action Bar (Hidden during print) */}
        <div className="p-4 border-b border-slate-200 dark:border-slate-800 flex items-center justify-between bg-slate-50 dark:bg-slate-800/80 print:hidden">
          <div className="flex items-center gap-2">
            <Printer className="w-5 h-5 text-[var(--ember-primary)]" />
            <h3 className="text-sm font-bold font-serif text-[var(--ember-text-primary)]">
              Independent Auditor's Statutory Tax & GST Audit Certificate (Print Preview)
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

        {/* Printable Audit Report Document */}
        <div className="p-8 overflow-y-auto space-y-6 text-xs print:p-0 print:overflow-visible font-sans leading-relaxed">
          {/* Header Block */}
          <div className="border-b-2 border-slate-800 pb-4 flex justify-between items-start">
            <div>
              <span className="text-[10px] font-mono tracking-wider font-bold text-slate-500 uppercase">
                Statutory Revenue & Sales Audit Workpaper (Form 3CD Annexure)
              </span>
              <h1 className="text-xl font-bold font-serif uppercase tracking-wide text-slate-900 dark:text-slate-100 mt-0.5">
                {companyName || "Sales Monitoring System"}
              </h1>
              <div className="mt-1 space-y-0.5 text-slate-600 dark:text-slate-300 font-mono text-[11px]">
                <p>
                  <strong>GSTIN:</strong> {companyGstin}
                </p>
                <p>
                  <strong>Statutory Scope:</strong> Review of Outward Sales Registers, Consecutive Voucher Sequences & GST Compliance
                </p>
              </div>
            </div>

            <div className="text-right text-[11px] font-mono text-slate-600 dark:text-slate-300">
              <p>
                <strong>Audit Report Date:</strong> {new Date().toLocaleDateString("en-IN")}
              </p>
              <p>
                <strong>UDIN:</strong> 25XXXXXXAAAAAA0000 (Placeholder)
              </p>
              <div className="mt-2 inline-block px-3 py-1 bg-slate-100 dark:bg-slate-800 border border-slate-300 dark:border-slate-700 rounded font-bold">
                Compliance Rating: {metrics.compliance_score}%
              </div>
            </div>
          </div>

          {/* Audit Opinion Statement */}
          <div className="p-4 rounded-lg border border-slate-300 dark:border-slate-700 bg-slate-50 dark:bg-slate-800/40 space-y-2">
            <span className="text-[10px] font-mono uppercase font-bold tracking-wider text-slate-500 block">
              Independent Auditor's Opinion
            </span>
            <h2 className="text-base font-bold font-serif text-slate-900 dark:text-slate-100">
              {metrics.opinion_label}
            </h2>
            <p className="text-[11px] text-slate-700 dark:text-slate-300 leading-relaxed font-sans">
              {metrics.opinion === "CLEAN" ? (
                <span>
                  "In our professional opinion and to the best of our information and according to the explanations given to us, the outward sales registers and tax invoices of <strong>{companyName}</strong> present a true and fair view in all material respects in conformity with the Central Goods and Services Tax Act, 2017 and applicable accounting standards."
                </span>
              ) : (
                <span>
                  "In our professional opinion and to the best of our information, except for the effects of the matters described in <strong>Annexure A (Basis for Qualified/Adverse Opinion)</strong>, the sales registers and tax invoices of <strong>{companyName}</strong> have been maintained in accordance with statutory requirements."
                </span>
              )}
            </p>
          </div>

          {/* Substantive Testing Summary Grid */}
          <div className="grid grid-cols-4 gap-4 p-4 bg-slate-50 dark:bg-slate-800/40 rounded-lg border border-slate-200 dark:border-slate-700 text-[11px]">
            <div>
              <span className="text-slate-500 block">Total Invoices Audited</span>
              <strong className="text-base font-mono">{metrics.total_vouchers_examined} vouchers</strong>
            </div>
            <div>
              <span className="text-slate-500 block">Audited Turnover</span>
              <strong className="text-base font-mono">{formatCurrency(metrics.total_audited_turnover)}</strong>
            </div>
            <div>
              <span className="text-slate-500 block">Audited GST Tax</span>
              <strong className="text-base font-mono">{formatCurrency(metrics.total_audited_tax)}</strong>
            </div>
            <div>
              <span className="text-slate-500 block">Total Exceptions</span>
              <strong
                className={`text-base font-mono ${
                  metrics.total_exceptions_count > 0 ? "text-rose-600" : "text-emerald-600"
                }`}
              >
                {metrics.total_exceptions_count} ({metrics.critical_exceptions_count} Critical)
              </strong>
            </div>
          </div>

          {/* Procedures Checklist Table */}
          <div className="space-y-2">
            <h3 className="font-bold font-serif text-sm text-slate-800 dark:text-slate-200 uppercase tracking-wide">
              Summary of Statutory Procedures Performed
            </h3>
            <div className="border border-slate-200 dark:border-slate-700 rounded-lg overflow-hidden">
              <table className="w-full text-[11px] text-left border-collapse">
                <thead className="bg-slate-100 dark:bg-slate-800 border-b border-slate-200 dark:border-slate-700 font-mono text-[10px] uppercase text-slate-600 dark:text-slate-400">
                  <tr>
                    <th className="p-2">Procedure</th>
                    <th className="p-2">Statutory Basis</th>
                    <th className="p-2 text-center">Status</th>
                    <th className="p-2 text-center">Exceptions</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-slate-200 dark:divide-slate-800 font-mono">
                  {metrics.procedures_summary.map((p) => (
                    <tr key={p.code}>
                      <td className="p-2 font-sans font-semibold">{p.title}</td>
                      <td className="p-2 text-slate-600 dark:text-slate-400">{p.statutory_section}</td>
                      <td className="p-2 text-center font-bold">
                        <span
                          className={
                            p.status === "FAILED"
                              ? "text-rose-600"
                              : p.status === "WARNING"
                              ? "text-amber-600"
                              : "text-emerald-600"
                          }
                        >
                          {p.status}
                        </span>
                      </td>
                      <td className="p-2 text-center">{p.exceptions_count}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>

          {/* Annexure of Exceptions */}
          <div className="space-y-2">
            <h3 className="font-bold font-serif text-sm text-slate-800 dark:text-slate-200 uppercase tracking-wide">
              Annexure A: Schedule of Significant Audit Exceptions & Qualifications ({significantFindings.length})
            </h3>
            {significantFindings.length === 0 ? (
              <p className="text-xs text-slate-500 italic p-3 bg-slate-50 dark:bg-slate-800/50 rounded border border-slate-200 dark:border-slate-700">
                Zero material exceptions or critical non-compliance detected during substantive testing.
              </p>
            ) : (
              <div className="border border-slate-200 dark:border-slate-700 rounded-lg overflow-hidden">
                <table className="w-full text-[11px] text-left border-collapse">
                  <thead className="bg-slate-100 dark:bg-slate-800 border-b border-slate-200 dark:border-slate-700 font-mono text-[10px] uppercase text-slate-600 dark:text-slate-400">
                    <tr>
                      <th className="p-2">Ref No</th>
                      <th className="p-2">Date</th>
                      <th className="p-2">Severity</th>
                      <th className="p-2">Statutory Finding & Observation</th>
                      <th className="p-2 text-right">Amount (INR)</th>
                      <th className="p-2">Auditor Recommendation</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-slate-200 dark:divide-slate-800 font-mono">
                    {significantFindings.slice(0, 40).map((f) => (
                      <tr key={f.id}>
                        <td className="p-2 font-bold">{f.reference_no}</td>
                        <td className="p-2">{formatDate(f.voucher_date)}</td>
                        <td className="p-2 font-sans font-bold text-[10px]">
                          <span
                            className={
                              f.severity === "CRITICAL"
                                ? "text-rose-600"
                                : f.severity === "HIGH"
                                ? "text-orange-600"
                                : "text-amber-600"
                            }
                          >
                            {f.severity}
                          </span>
                        </td>
                        <td className="p-2 font-sans max-w-[220px]">
                          <div className="font-bold text-[11px]">{f.title}</div>
                          <div className="text-[10px] text-slate-600 dark:text-slate-400 line-clamp-2">
                            {f.description}
                          </div>
                        </td>
                        <td className="p-2 text-right">{f.amount != null ? formatCurrency(f.amount) : "-"}</td>
                        <td className="p-2 font-sans text-[10px] text-slate-600 dark:text-slate-400 max-w-[200px]">
                          {f.auditor_recommendation}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </div>

          {/* CA Sign-off Block */}
          <div className="border-t-2 border-slate-300 dark:border-slate-700 pt-6 mt-8 space-y-6">
            <p className="text-[11px] leading-relaxed text-slate-700 dark:text-slate-300 font-sans italic">
              "This report is issued for internal control evaluation and statutory audit documentation in accordance with the Standards on Auditing (SAs) issued by the Institute of Chartered Accountants of India (ICAI)."
            </p>

            <div className="grid grid-cols-2 gap-8 pt-4">
              <div className="space-y-1">
                <div className="h-12 border-b border-slate-400"></div>
                <span className="font-bold block text-[11px]">For {companyName}</span>
                <span className="text-[10px] text-slate-500 block">Managing Director / CFO</span>
              </div>
              <div className="space-y-1 text-right">
                <div className="h-12 border-b border-slate-400"></div>
                <span className="font-bold block text-[11px]">Chartered Accountants / Statutory Auditor</span>
                <span className="text-[10px] text-slate-500 block">Firm Registration No. / Membership No.</span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
};
