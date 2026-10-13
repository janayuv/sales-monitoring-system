import React from "react";
import {
  ShieldCheck,
  AlertTriangle,
  AlertOctagon,
  FileSpreadsheet,
  Activity,
  Award,
} from "lucide-react";
import { ProfessionalAuditMetrics } from "../../types/professionalAuditTypes";
import { formatCurrency, formatNumber, formatPercent } from "../../utils/formatters";

interface Props {
  metrics: ProfessionalAuditMetrics;
  onFilterSeverity?: (severity: any) => void;
}

export const ProfessionalAuditKpis: React.FC<Props> = ({ metrics, onFilterSeverity }) => {
  const isHealthy = metrics.compliance_score >= 95;
  const isModerate = metrics.compliance_score >= 75 && metrics.compliance_score < 95;

  return (
    <div className="space-y-4">
      {/* Top Banner if Critical Exceptions Exist */}
      {metrics.critical_exceptions_count > 0 && (
        <div className="bg-rose-500/10 border border-rose-500/30 rounded-xl p-3.5 flex items-center justify-between gap-4 text-xs">
          <div className="flex items-center gap-3">
            <AlertOctagon className="w-5 h-5 text-rose-500 flex-shrink-0" />
            <div>
              <span className="font-bold text-rose-700 dark:text-rose-300">
                Statutory Non-Compliance Alert: {metrics.critical_exceptions_count} Critical Exception(s) Detected!
              </span>
              <p className="text-[11px] text-rose-600/80 dark:text-rose-300/80 mt-0.5">
                Duplicate invoice numbers or invalid customer GSTINs detected. In accordance with Standards on Auditing, this prevents issuance of an Unqualified (Clean) Audit Report.
              </p>
            </div>
          </div>
          {onFilterSeverity && (
            <button
              onClick={() => onFilterSeverity("CRITICAL")}
              className="px-3 py-1.5 bg-rose-600 hover:bg-rose-500 text-white rounded-lg font-semibold text-[11px] transition-colors shadow-sm cursor-pointer whitespace-nowrap"
            >
              Inspect Critical Exceptions
            </button>
          )}
        </div>
      )}

      {/* Main KPI Grid */}
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
        {/* Card 1: Statutory Compliance Health Score */}
        <div className="ember-card p-5 relative overflow-hidden flex flex-col justify-between">
          <div className="flex items-center justify-between">
            <span className="text-xs font-bold uppercase tracking-wider text-[var(--ember-text-muted)]">
              Statutory Compliance Score
            </span>
            <div
              className={`p-2 rounded-lg ${
                isHealthy
                  ? "bg-emerald-500/15 text-emerald-600 dark:text-emerald-400"
                  : isModerate
                  ? "bg-amber-500/15 text-amber-600 dark:text-amber-400"
                  : "bg-rose-500/15 text-rose-600 dark:text-rose-400"
              }`}
            >
              {isHealthy ? <ShieldCheck className="w-5 h-5" /> : <AlertTriangle className="w-5 h-5" />}
            </div>
          </div>

          <div className="my-3 flex items-baseline gap-3">
            <span className="text-3xl font-black font-mono tracking-tight text-[var(--ember-text-primary)]">
              {formatPercent(metrics.compliance_score, 1)}
            </span>
            <span
              className={`text-[11px] font-bold px-2 py-0.5 rounded-full ${
                isHealthy
                  ? "bg-emerald-500/20 text-emerald-700 dark:text-emerald-300"
                  : isModerate
                  ? "bg-amber-500/20 text-amber-700 dark:text-amber-300"
                  : "bg-rose-500/20 text-rose-700 dark:text-rose-300"
              }`}
            >
              {metrics.opinion}
            </span>
          </div>

          <div className="space-y-1.5">
            <div className="w-full h-2 bg-[var(--ember-surface-raised)] rounded-full overflow-hidden border border-[var(--ember-border-subtle)]">
              <div
                className={`h-full transition-all duration-500 rounded-full ${
                  isHealthy ? "bg-emerald-500" : isModerate ? "bg-amber-500" : "bg-rose-500"
                }`}
                style={{ width: `${Math.min(100, Math.max(0, metrics.compliance_score))}%` }}
              />
            </div>
            <div className="flex justify-between text-[10px] text-[var(--ember-text-muted)] font-mono">
              <span>{metrics.total_exceptions_count} total exceptions</span>
              <span className="font-semibold text-[var(--ember-text-primary)]">{metrics.opinion_label}</span>
            </div>
          </div>
        </div>

        {/* Card 2: Audited Turnover Scope */}
        <div className="ember-card p-5 flex flex-col justify-between">
          <div className="flex items-center justify-between">
            <span className="text-xs font-bold uppercase tracking-wider text-[var(--ember-text-muted)]">
              Audited Turnover
            </span>
            <div className="p-2 bg-blue-500/15 text-blue-600 dark:text-blue-400 rounded-lg">
              <FileSpreadsheet className="w-5 h-5" />
            </div>
          </div>

          <div className="my-2">
            <span className="text-[10px] text-[var(--ember-text-muted)] uppercase tracking-wider block font-medium">
              Taxable Assessable Value
            </span>
            <span className="text-2xl font-bold font-mono text-[var(--ember-text-primary)]">
              {formatCurrency(metrics.total_audited_turnover)}
            </span>
          </div>

          <div className="pt-2 border-t border-[var(--ember-border-subtle)] flex justify-between items-center text-[11px]">
            <span className="text-[var(--ember-text-secondary)]">Vouchers Examined:</span>
            <span className="font-mono font-semibold text-blue-600 dark:text-blue-400">
              {formatNumber(metrics.total_vouchers_examined)} bills
            </span>
          </div>
        </div>

        {/* Card 3: Audited Tax Liability */}
        <div className="ember-card p-5 flex flex-col justify-between">
          <div className="flex items-center justify-between">
            <span className="text-xs font-bold uppercase tracking-wider text-[var(--ember-text-muted)]">
              Audited Tax Volume
            </span>
            <div className="p-2 bg-purple-500/15 text-purple-600 dark:text-purple-400 rounded-lg">
              <Award className="w-5 h-5" />
            </div>
          </div>

          <div className="my-2">
            <span className="text-[10px] text-[var(--ember-text-muted)] uppercase tracking-wider block font-medium">
              Total GST Outward Liability
            </span>
            <span className="text-2xl font-bold font-mono text-[var(--ember-text-primary)]">
              {formatCurrency(metrics.total_audited_tax)}
            </span>
          </div>

          <div className="pt-2 border-t border-[var(--ember-border-subtle)] flex justify-between items-center text-[11px]">
            <span className="text-[var(--ember-text-secondary)]">Tax Verification Rate:</span>
            <span className="font-mono font-semibold text-purple-600 dark:text-purple-400">
              100% Substantive Check
            </span>
          </div>
        </div>

        {/* Card 4: Benford's Law & Anomaly Index */}
        <div className="ember-card p-5 flex flex-col justify-between">
          <div className="flex items-center justify-between">
            <span className="text-xs font-bold uppercase tracking-wider text-[var(--ember-text-muted)]">
              Benford's Law Index
            </span>
            <div className="p-2 bg-amber-500/15 text-amber-600 dark:text-amber-400 rounded-lg">
              <Activity className="w-5 h-5" />
            </div>
          </div>

          <div className="my-2">
            <span className="text-[10px] text-[var(--ember-text-muted)] uppercase tracking-wider block font-medium">
              First-Digit Conformity (MAD)
            </span>
            <span className="text-2xl font-bold font-mono text-[var(--ember-text-primary)]">
              {metrics.benford_conformity_score.toFixed(4)}
            </span>
          </div>

          <div className="pt-2 border-t border-[var(--ember-border-subtle)] flex justify-between items-center text-[11px]">
            <span className="text-[var(--ember-text-secondary)]">Data Integrity:</span>
            <span
              className={`font-mono font-semibold ${
                metrics.benford_conformity_score <= 0.012
                  ? "text-emerald-600 dark:text-emerald-400"
                  : "text-rose-600 dark:text-rose-400"
              }`}
            >
              {metrics.benford_conformity_score <= 0.006
                ? "Close Conformity"
                : metrics.benford_conformity_score <= 0.012
                ? "Acceptable"
                : "Anomaly Detected"}
            </span>
          </div>
        </div>
      </div>
    </div>
  );
};
