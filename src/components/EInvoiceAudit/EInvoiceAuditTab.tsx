import React, { useState, useEffect, useMemo } from "react";
import { Download, Printer, RefreshCw, FileCheck2 } from "lucide-react";
import { EInvoiceAuditService } from "../../services/einvoiceAuditService";
import {
  EInvoiceBooksRecord,
  EInvoiceFilterConfig,
  EInvoicePortalRecord,
  EInvoiceReconItem,
  EInvoiceSummaryMetrics,
} from "../../types/einvoiceAuditTypes";
import { InvoiceSummary } from "../../types/bindings/InvoiceSummary";
import { EInvoiceAuditKpis } from "./EInvoiceAuditKpis";
import { EInvoiceAuditTable } from "./EInvoiceAuditTable";
import { EInvoiceImportPanel } from "./EInvoiceImportPanel";
import { EInvoiceDiscrepancyModal } from "./EInvoiceDiscrepancyModal";
import { EInvoicePrintReportModal } from "./EInvoicePrintReportModal";

interface Props {
  invoices?: InvoiceSummary[];
  companyCode?: string;
  companyName?: string;
}

export const EInvoiceAuditTab: React.FC<Props> = ({
  invoices = [],
  companyCode: _companyCode = "DEMO",
  companyName = "Sales Monitoring System",
}) => {
  const [isUsingLiveBooks, setIsUsingLiveBooks] = useState(true);
  const [booksRecords, setBooksRecords] = useState<EInvoiceBooksRecord[]>([]);
  const [einvoiceRecords, setEinvoiceRecords] = useState<EInvoicePortalRecord[]>([]);
  const [einvoiceSourceName, setEinvoiceSourceName] = useState<string>("Sample_EInvoice_IRP_Return.json");

  const [reconciledItems, setReconciledItems] = useState<EInvoiceReconItem[]>([]);
  const [metrics, setMetrics] = useState<EInvoiceSummaryMetrics>({
    total_records: 0,
    matched_count: 0,
    matched_percent: 0,
    irn_missing_in_books_count: 0,
    pending_irn_generation_count: 0,
    irp_only_count: 0,
    cancelled_mismatch_count: 0,
    value_mismatch_count: 0,
    gst_mismatch_count: 0,
    duplicate_count: 0,
    books_total_taxable: 0,
    books_total_tax: 0,
    books_total_value: 0,
    irp_total_taxable: 0,
    irp_total_tax: 0,
    irp_total_value: 0,
    net_diff_taxable: 0,
    net_diff_tax: 0,
    net_diff_total: 0,
    unregistered_irn_turnover: 0,
    unregistered_irn_tax: 0,
    cancelled_irn_risk_tax: 0,
  });

  const [filterConfig, setFilterConfig] = useState<EInvoiceFilterConfig>({
    selected_status: "ALL",
    search_query: "",
    tolerance_amount: 1.0,
  });

  const [selectedItemForModal, setSelectedItemForModal] = useState<EInvoiceReconItem | null>(null);
  const [showPrintModal, setShowPrintModal] = useState(false);
  const [isExporting, setIsExporting] = useState(false);

  useEffect(() => {
    if (isUsingLiveBooks && invoices && invoices.length > 0) {
      const converted = EInvoiceAuditService.convertInvoiceSummariesToBooksRecords(invoices);
      setBooksRecords(converted);
    } else if (booksRecords.length === 0 && einvoiceRecords.length === 0) {
      loadSampleDataset();
    }
  }, [invoices, isUsingLiveBooks]);

  const loadSampleDataset = () => {
    const sample = EInvoiceAuditService.getSampleEInvoiceDataset();
    setBooksRecords(sample.books);
    setEinvoiceRecords(sample.einvoices);
    setEinvoiceSourceName("Sample_EInvoice_IRP_Set.json");
  };

  useEffect(() => {
    if (booksRecords.length > 0 || einvoiceRecords.length > 0) {
      const result = EInvoiceAuditService.reconcile(
        booksRecords,
        einvoiceRecords,
        filterConfig.tolerance_amount
      );
      setReconciledItems(result.items);
      setMetrics(result.metrics);
    } else {
      setReconciledItems([]);
    }
  }, [booksRecords, einvoiceRecords, filterConfig.tolerance_amount]);

  const filteredItems = useMemo(() => {
    return EInvoiceAuditService.filterItems(reconciledItems, filterConfig);
  }, [reconciledItems, filterConfig]);

  const handleLoadEInvoiceData = (data: EInvoicePortalRecord[], sourceName: string) => {
    setEinvoiceRecords(data);
    setEinvoiceSourceName(sourceName);
  };

  const handleLoadBooksData = (data: EInvoiceBooksRecord[], _sourceName: string) => {
    setBooksRecords(data);
    setIsUsingLiveBooks(false);
  };

  const handleExportCsv = async () => {
    setIsExporting(true);
    try {
      await EInvoiceAuditService.exportReconciliationCsv(reconciledItems, metrics, companyName);
    } finally {
      setIsExporting(false);
    }
  };

  const handleSaveAuditorNotes = (key: string, notes: string) => {
    setReconciledItems((prev) =>
      prev.map((itm) => (itm.key === key ? { ...itm, user_notes: notes } : itm))
    );
  };

  return (
    <div className="space-y-6 animate-in fade-in duration-150">
      {/* Module Title & Global Action Bar */}
      <div className="flex flex-col md:flex-row md:items-center justify-between gap-4 border-b border-[var(--ember-border)] pb-4">
        <div>
          <div className="flex items-center gap-2">
            <span className="p-2 bg-[var(--ember-primary-light)] text-[var(--ember-primary)] rounded-lg">
              <FileCheck2 className="w-5 h-5" />
            </span>
            <h2 className="text-base font-bold font-serif text-[var(--ember-primary)] uppercase tracking-wide">
              E-Invoice (IRP) Matching & Statutory Audit Workstation
            </h2>
          </div>
          <p className="text-xs text-[var(--ember-text-secondary)] mt-1">
            Automated reconciliation of 64-character IRN hashes, assessable turnover, and GST taxes against official NIC IRP registers under Rule 48(4).
          </p>
        </div>

        {/* Global Export & Print Buttons */}
        <div className="flex items-center gap-2.5 flex-wrap">
          <button
            onClick={handleExportCsv}
            disabled={isExporting || reconciledItems.length === 0}
            className="ember-btn-secondary px-3.5 py-2 text-xs flex items-center gap-1.5 cursor-pointer font-semibold"
            title="Download formatted CSV reconciliation schedule"
          >
            {isExporting ? <RefreshCw className="w-4 h-4 animate-spin" /> : <Download className="w-4 h-4" />}
            Export Workpaper (CSV)
          </button>

          <button
            onClick={() => setShowPrintModal(true)}
            disabled={reconciledItems.length === 0}
            className="ember-btn-primary px-4 py-2 text-xs flex items-center gap-1.5 cursor-pointer font-semibold shadow-sm"
            title="Print formal statutory E-Invoice compliance audit certificate"
          >
            <Printer className="w-4 h-4" />
            Print Compliance Certificate
          </button>
        </div>
      </div>

      {/* Ingestion & Source Configuration */}
      <EInvoiceImportPanel
        onLoadEInvoiceData={handleLoadEInvoiceData}
        onLoadBooksData={handleLoadBooksData}
        onLoadSampleDataset={loadSampleDataset}
        isUsingLiveBooks={isUsingLiveBooks}
        onToggleLiveBooks={setIsUsingLiveBooks}
        liveBooksCount={invoices.length}
        einvoiceLoadedCount={einvoiceRecords.length}
        einvoiceSourceName={einvoiceSourceName}
      />

      {/* Executive Audit KPI Summary */}
      <EInvoiceAuditKpis
        metrics={metrics}
        companyName={companyName}
        onFilterStatus={(status) => setFilterConfig((prev) => ({ ...prev, selected_status: status }))}
      />

      {/* Reconciled Comparison Ledger Table */}
      <EInvoiceAuditTable
        items={filteredItems}
        metrics={metrics}
        filterConfig={filterConfig}
        onFilterChange={setFilterConfig}
        onInspectItem={(item) => setSelectedItemForModal(item)}
      />

      {/* Discrepancy Detail Modal Sheet */}
      {selectedItemForModal && (
        <EInvoiceDiscrepancyModal
          item={selectedItemForModal}
          onClose={() => setSelectedItemForModal(null)}
          onSaveNotes={handleSaveAuditorNotes}
        />
      )}

      {/* Print Audit Certificate Modal */}
      {showPrintModal && (
        <EInvoicePrintReportModal
          metrics={metrics}
          items={reconciledItems}
          companyName={companyName}
          companyGstin="33AAAAA0000A1Z5"
          onClose={() => setShowPrintModal(false)}
        />
      )}
    </div>
  );
};
