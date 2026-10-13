import React, { useState, useEffect, useMemo } from "react";
import {
  Download,
  Printer,
  RefreshCw,
  ClipboardCheck,
  Play,
  Sparkles,
  Database,
  Filter,
} from "lucide-react";
import { ProfessionalAuditService } from "../../services/professionalAuditService";
import {
  AuditFinding,
  ProfessionalAuditFilterConfig,
  ProfessionalAuditMetrics,
  SamplingConfig,
  WorkpaperStatus,
} from "../../types/professionalAuditTypes";
import { InvoiceSummary } from "../../types/bindings/InvoiceSummary";
import { ProfessionalAuditKpis } from "./ProfessionalAuditKpis";
import { ProfessionalAuditChecklist } from "./ProfessionalAuditChecklist";
import { ProfessionalAuditFindingsTable } from "./ProfessionalAuditFindingsTable";
import { ProfessionalAuditFindingDetailModal } from "./ProfessionalAuditFindingDetailModal";
import { ProfessionalAuditReportModal } from "./ProfessionalAuditReportModal";

interface Props {
  invoices?: InvoiceSummary[];
  companyCode?: string;
  companyName?: string;
}

export const ProfessionalAuditTab: React.FC<Props> = ({
  invoices = [],
  companyCode: _companyCode = "DEMO",
  companyName = "Sales Monitoring System",
}) => {
  const [isUsingLiveBooks, setIsUsingLiveBooks] = useState(true);
  const [sourceInvoices, setSourceInvoices] = useState<InvoiceSummary[]>([]);

  // Audit Execution & State
  const [findings, setFindings] = useState<AuditFinding[]>([]);
  const [metrics, setMetrics] = useState<ProfessionalAuditMetrics>({
    total_vouchers_examined: 0,
    total_audited_turnover: 0,
    total_audited_tax: 0,
    compliance_score: 100,
    opinion: "CLEAN",
    opinion_label: "Unqualified (Clean Opinion)",
    total_exceptions_count: 0,
    critical_exceptions_count: 0,
    high_exceptions_count: 0,
    medium_exceptions_count: 0,
    low_exceptions_count: 0,
    benford_conformity_score: 0.005,
    procedures_summary: [],
  });

  // Sampling Configuration
  const [samplingConfig, setSamplingConfig] = useState<SamplingConfig>({
    sampling_method: "100_PERCENT",
    materiality_threshold: 100000,
  });

  // Filter Configuration
  const [filterConfig, setFilterConfig] = useState<ProfessionalAuditFilterConfig>({
    selected_category: "ALL",
    selected_severity: "ALL",
    selected_workpaper_status: "ALL",
    search_query: "",
  });

  // Modals & Export
  const [selectedFindingForModal, setSelectedFindingForModal] = useState<AuditFinding | null>(null);
  const [showPrintModal, setShowPrintModal] = useState(false);
  const [isExporting, setIsExporting] = useState(false);
  const [isAuditing, setIsAuditing] = useState(false);

  // Initialize data
  useEffect(() => {
    if (isUsingLiveBooks && invoices && invoices.length > 0) {
      setSourceInvoices(invoices);
    } else if (sourceInvoices.length === 0) {
      loadSampleDataset();
    }
  }, [invoices, isUsingLiveBooks]);

  const loadSampleDataset = () => {
    const sample = ProfessionalAuditService.getSampleAuditDataset();
    setSourceInvoices(sample);
    setIsUsingLiveBooks(false);
  };

  // Run audit engine
  const executeAuditEngine = () => {
    if (sourceInvoices.length === 0) return;
    setIsAuditing(true);
    try {
      const result = ProfessionalAuditService.runAudit(
        sourceInvoices,
        "33AAAAA0000A1Z5",
        samplingConfig
      );
      setFindings(result.findings);
      setMetrics(result.metrics);
    } finally {
      setIsAuditing(false);
    }
  };

  // Auto-run when data or sampling changes
  useEffect(() => {
    if (sourceInvoices.length > 0) {
      executeAuditEngine();
    }
  }, [sourceInvoices, samplingConfig]);

  // Filter findings for view
  const filteredFindings = useMemo(() => {
    return ProfessionalAuditService.filterFindings(findings, filterConfig);
  }, [findings, filterConfig]);

  const handleExportCsv = async () => {
    setIsExporting(true);
    try {
      await ProfessionalAuditService.exportAuditWorkpapersCsv(findings, metrics, companyName);
    } finally {
      setIsExporting(false);
    }
  };

  const handleUpdateWorkpaperStatus = (id: string, status: WorkpaperStatus) => {
    setFindings((prev) =>
      prev.map((f) => (f.id === id ? { ...f, workpaper_status: status } : f))
    );
  };

  const handleSaveNotes = (id: string, notes: string, status: WorkpaperStatus) => {
    setFindings((prev) =>
      prev.map((f) => (f.id === id ? { ...f, auditor_notes: notes, workpaper_status: status } : f))
    );
  };

  return (
    <div className="space-y-6 animate-in fade-in duration-150">
      {/* Module Title & Global Action Bar */}
      <div className="flex flex-col md:flex-row md:items-center justify-between gap-4 border-b border-[var(--ember-border)] pb-4">
        <div>
          <div className="flex items-center gap-2">
            <span className="p-2 bg-[var(--ember-primary-light)] text-[var(--ember-primary)] rounded-lg">
              <ClipboardCheck className="w-5 h-5" />
            </span>
            <h2 className="text-base font-bold font-serif text-[var(--ember-primary)] uppercase tracking-wide">
              Professional Statutory & Management Audit Workstation
            </h2>
          </div>
          <p className="text-xs text-[var(--ember-text-secondary)] mt-1">
            Automated substantive CA audit tests: Consecutive numbering gap detection, GSTIN checksum validation, POS tax compliance, Benford's Law anomaly index & Form 3CD working papers.
          </p>
        </div>

        {/* Global Export & Print Buttons */}
        <div className="flex items-center gap-2.5 flex-wrap">
          <button
            onClick={executeAuditEngine}
            disabled={isAuditing}
            className="ember-btn-primary px-3.5 py-2 text-xs flex items-center gap-1.5 cursor-pointer font-semibold shadow-sm"
            title="Re-run all automated audit procedures"
          >
            {isAuditing ? <RefreshCw className="w-4 h-4 animate-spin" /> : <Play className="w-4 h-4" />}
            Run Statutory Audit
          </button>

          <button
            onClick={handleExportCsv}
            disabled={isExporting || findings.length === 0}
            className="ember-btn-secondary px-3.5 py-2 text-xs flex items-center gap-1.5 cursor-pointer font-semibold"
            title="Download formatted CSV statutory audit workpaper"
          >
            {isExporting ? <RefreshCw className="w-4 h-4 animate-spin" /> : <Download className="w-4 h-4" />}
            Export Workpapers (CSV)
          </button>

          <button
            onClick={() => setShowPrintModal(true)}
            disabled={findings.length === 0}
            className="ember-btn-secondary px-3.5 py-2 text-xs flex items-center gap-1.5 cursor-pointer font-semibold"
            title="Print formal independent CA tax audit certificate"
          >
            <Printer className="w-4 h-4" />
            Print Audit Certificate
          </button>
        </div>
      </div>

      {/* Audit Scope & Sampling Controls Bar */}
      <div className="ember-card p-4 flex flex-col sm:flex-row items-center justify-between gap-4">
        <div className="flex items-center gap-4 flex-wrap">
          <div className="flex items-center gap-2">
            <span className="text-xs font-bold text-[var(--ember-text-secondary)] uppercase tracking-wide flex items-center gap-1">
              <Database className="w-3.5 h-3.5 text-[var(--ember-primary)]" />
              Audit Source:
            </span>
            <button
              onClick={() => {
                setIsUsingLiveBooks(true);
                if (invoices && invoices.length > 0) setSourceInvoices(invoices);
              }}
              className={`px-3 py-1 rounded-md text-xs font-semibold cursor-pointer ${
                isUsingLiveBooks
                  ? "bg-[var(--ember-primary)] text-white shadow-xs"
                  : "bg-[var(--ember-surface-raised)] text-[var(--ember-text-secondary)]"
              }`}
            >
              Live ERP ({invoices.length} Vouchers)
            </button>
            <button
              onClick={loadSampleDataset}
              className={`px-3 py-1 rounded-md text-xs font-semibold cursor-pointer flex items-center gap-1 ${
                !isUsingLiveBooks
                  ? "bg-[var(--ember-primary)] text-white shadow-xs"
                  : "bg-[var(--ember-surface-raised)] text-[var(--ember-text-secondary)]"
              }`}
            >
              <Sparkles className="w-3 h-3 text-amber-400" />
              Demo Audit Dataset
            </button>
          </div>

          <div className="h-4 w-px bg-[var(--ember-border)] hidden sm:block"></div>

          {/* Sampling Methodology */}
          <div className="flex items-center gap-2">
            <span className="text-xs font-bold text-[var(--ember-text-secondary)] uppercase tracking-wide flex items-center gap-1">
              <Filter className="w-3.5 h-3.5 text-[var(--ember-primary)]" />
              Sampling:
            </span>
            <select
              value={samplingConfig.sampling_method}
              onChange={(e) =>
                setSamplingConfig({
                  ...samplingConfig,
                  sampling_method: e.target.value as any,
                })
              }
              className="ember-input px-2.5 py-1 text-xs font-semibold font-mono cursor-pointer"
            >
              <option value="100_PERCENT">100% Substantive Testing</option>
              <option value="MATERIALITY_THRESHOLD">Materiality Threshold (≥ ₹1,00,000)</option>
              <option value="HIGH_RISK_ONLY">High Risk Only (Voided, High Value, 0 Tax)</option>
            </select>
          </div>
        </div>

        <span className="text-[11px] font-mono text-[var(--ember-text-muted)]">
          Audited Vouchers: <strong>{sourceInvoices.length}</strong>
        </span>
      </div>

      {/* Executive Audit KPI Summary */}
      <ProfessionalAuditKpis
        metrics={metrics}
        onFilterSeverity={(severity) => setFilterConfig((prev) => ({ ...prev, selected_severity: severity }))}
      />

      {/* Statutory Procedures Checklist */}
      <ProfessionalAuditChecklist
        procedures={metrics.procedures_summary}
        selectedCategory={filterConfig.selected_category}
        onSelectCategory={(category) => setFilterConfig((prev) => ({ ...prev, selected_category: category }))}
      />

      {/* Interactive Findings Ledger Table */}
      <ProfessionalAuditFindingsTable
        findings={filteredFindings}
        filterConfig={filterConfig}
        onFilterChange={setFilterConfig}
        onInspectFinding={(finding) => setSelectedFindingForModal(finding)}
        onUpdateWorkpaperStatus={handleUpdateWorkpaperStatus}
      />

      {/* Finding Detail Inspector Modal */}
      {selectedFindingForModal && (
        <ProfessionalAuditFindingDetailModal
          finding={selectedFindingForModal}
          onClose={() => setSelectedFindingForModal(null)}
          onSaveNotes={handleSaveNotes}
        />
      )}

      {/* Formal Statutory Audit Certificate Print Modal */}
      {showPrintModal && (
        <ProfessionalAuditReportModal
          metrics={metrics}
          findings={findings}
          companyName={companyName}
          companyGstin="33AAAAA0000A1Z5"
          onClose={() => setShowPrintModal(false)}
        />
      )}
    </div>
  );
};
