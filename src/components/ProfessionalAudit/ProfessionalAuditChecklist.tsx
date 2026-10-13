import React from "react";
import { CheckCircle2, AlertTriangle, XCircle, ArrowRight, ShieldCheck } from "lucide-react";
import { AuditCheckCategory, AuditProcedureResult } from "../../types/professionalAuditTypes";

interface Props {
  procedures: AuditProcedureResult[];
  selectedCategory: AuditCheckCategory | "ALL";
  onSelectCategory: (category: AuditCheckCategory | "ALL") => void;
}

export const ProfessionalAuditChecklist: React.FC<Props> = ({
  procedures,
  selectedCategory,
  onSelectCategory,
}) => {
  return (
    <div className="ember-card overflow-hidden">
      <div className="p-4 border-b border-[var(--ember-border-subtle)] flex items-center justify-between">
        <div>
          <h3 className="text-sm font-bold font-serif text-[var(--ember-text-primary)] uppercase tracking-wide flex items-center gap-2">
            <ShieldCheck className="w-4 h-4 text-[var(--ember-primary)]" />
            Statutory Audit Checklist & Automated Substantive Tests
          </h3>
          <p className="text-xs text-[var(--ember-text-secondary)] mt-0.5">
            Verification status of statutory GST rules, consecutive sequence constraints, and mathematical tax models.
          </p>
        </div>

        {selectedCategory !== "ALL" && (
          <button
            onClick={() => onSelectCategory("ALL")}
            className="ember-btn-secondary px-2.5 py-1 text-xs cursor-pointer"
          >
            Show All Categories
          </button>
        )}
      </div>

      <div className="overflow-x-auto">
        <table className="w-full text-xs text-left border-collapse">
          <thead>
            <tr className="bg-[var(--ember-surface-raised)] border-b border-[var(--ember-border)] text-[var(--ember-text-muted)] font-mono text-[10px] uppercase">
              <th className="p-3">Status</th>
              <th className="p-3">Procedure & Substantive Test</th>
              <th className="p-3">Statutory Authority</th>
              <th className="p-3 text-center">Examined</th>
              <th className="p-3 text-center">Exceptions</th>
              <th className="p-3 text-center">Action</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-[var(--ember-border-subtle)]">
            {procedures.map((proc) => {
              const isSelected = selectedCategory === proc.category;

              let icon = <CheckCircle2 className="w-4 h-4 text-emerald-500" />;
              let statusBadge = (
                <span className="px-2 py-0.5 rounded text-[10px] font-bold bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 border border-emerald-500/30">
                  PASSED
                </span>
              );

              if (proc.status === "FAILED") {
                icon = <XCircle className="w-4 h-4 text-rose-500" />;
                statusBadge = (
                  <span className="px-2 py-0.5 rounded text-[10px] font-bold bg-rose-500/15 text-rose-700 dark:text-rose-300 border border-rose-500/30">
                    FAILED ({proc.critical_count} CRITICAL)
                  </span>
                );
              } else if (proc.status === "WARNING") {
                icon = <AlertTriangle className="w-4 h-4 text-amber-500" />;
                statusBadge = (
                  <span className="px-2 py-0.5 rounded text-[10px] font-bold bg-amber-500/15 text-amber-700 dark:text-amber-300 border border-amber-500/30">
                    EXCEPTIONS FOUND
                  </span>
                );
              }

              return (
                <tr
                  key={proc.code}
                  className={`hover:bg-[var(--ember-surface-raised)] transition-colors cursor-pointer ${
                    isSelected ? "bg-[var(--ember-surface-raised)] border-l-4 border-l-[var(--ember-primary)]" : ""
                  }`}
                  onClick={() => onSelectCategory(proc.category)}
                >
                  <td className="p-3 whitespace-nowrap">
                    <div className="flex items-center gap-2">
                      {icon}
                      {statusBadge}
                    </div>
                  </td>
                  <td className="p-3">
                    <div className="font-bold text-[var(--ember-text-primary)]">{proc.title}</div>
                    <div className="text-[11px] text-[var(--ember-text-secondary)] mt-0.5">{proc.description}</div>
                  </td>
                  <td className="p-3 font-mono text-[11px] text-[var(--ember-text-muted)]">
                    {proc.statutory_section}
                  </td>
                  <td className="p-3 text-center font-mono">{proc.total_examined}</td>
                  <td className="p-3 text-center font-mono font-bold">
                    <span
                      className={
                        proc.exceptions_count > 0 ? "text-rose-600 dark:text-rose-400" : "text-emerald-600 dark:text-emerald-400"
                      }
                    >
                      {proc.exceptions_count}
                    </span>
                  </td>
                  <td className="p-3 text-center">
                    <button
                      onClick={(e) => {
                        e.stopPropagation();
                        onSelectCategory(proc.category);
                      }}
                      className="p-1 rounded text-[var(--ember-text-muted)] hover:text-[var(--ember-primary)] cursor-pointer"
                      title="Inspect findings for this category"
                    >
                      <ArrowRight className="w-4 h-4" />
                    </button>
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>
    </div>
  );
};
