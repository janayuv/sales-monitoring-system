import React, { useState, useRef } from "react";
import { open } from "@tauri-apps/plugin-dialog";
import { readTextFile } from "@tauri-apps/plugin-fs";
import {
  FileSpreadsheet,
  FileJson,
  UploadCloud,
  AlertTriangle,
  Sparkles,
  Database,
  RefreshCw,
  FolderOpen,
} from "lucide-react";
import { EInvoiceAuditService } from "../../services/einvoiceAuditService";
import { EInvoiceBooksRecord, EInvoicePortalRecord } from "../../types/einvoiceAuditTypes";

interface Props {
  onLoadEInvoiceData: (data: EInvoicePortalRecord[], sourceName: string) => void;
  onLoadBooksData?: (data: EInvoiceBooksRecord[], sourceName: string) => void;
  onLoadSampleDataset: () => void;
  isUsingLiveBooks: boolean;
  onToggleLiveBooks: (useLive: boolean) => void;
  liveBooksCount: number;
  einvoiceLoadedCount: number;
  einvoiceSourceName: string;
}

export const EInvoiceImportPanel: React.FC<Props> = ({
  onLoadEInvoiceData,
  onLoadBooksData,
  onLoadSampleDataset,
  isUsingLiveBooks,
  onToggleLiveBooks,
  liveBooksCount,
  einvoiceLoadedCount,
  einvoiceSourceName,
}) => {
  const [isProcessing, setIsProcessing] = useState(false);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);
  const einvoiceInputRef = useRef<HTMLInputElement>(null);
  const booksInputRef = useRef<HTMLInputElement>(null);

  const processEInvoiceContent = (content: string, filename: string) => {
    try {
      let records: EInvoicePortalRecord[] = [];
      const lower = filename.toLowerCase();

      if (lower.endsWith(".json") || content.trim().startsWith("{") || content.trim().startsWith("[")) {
        records = EInvoiceAuditService.parseEInvoiceJson(content);
      } else {
        records = EInvoiceAuditService.parseEInvoiceCsv(content);
      }

      if (records.length === 0) {
        throw new Error("No valid e-Invoice documents were found in the uploaded file.");
      }

      onLoadEInvoiceData(records, filename);
      setErrorMessage(null);
    } catch (err: any) {
      console.error(err);
      setErrorMessage(`Failed to parse E-Invoice file: ${err.message || err}`);
    }
  };

  const handleSelectEInvoiceFile = async () => {
    setIsProcessing(true);
    setErrorMessage(null);
    try {
      try {
        const selected = await open({
          filters: [
            { name: "E-Invoice Portal Files", extensions: ["json", "csv", "txt"] },
            { name: "All Files", extensions: ["*"] },
          ],
          multiple: false,
        });

        if (selected) {
          const filePath = Array.isArray(selected) ? selected[0] : selected;
          if (filePath) {
            const content = await readTextFile(filePath);
            const filename = filePath.split(/[\\/]/).pop() || "EInvoice_File";
            processEInvoiceContent(content, filename);
            return;
          }
        }
      } catch {
        if (einvoiceInputRef.current) {
          einvoiceInputRef.current.click();
        }
      }
    } catch (err: any) {
      setErrorMessage(`File selection failed: ${err.message || err}`);
    } finally {
      setIsProcessing(false);
    }
  };

  const handleWebFileChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (!file) return;

    setIsProcessing(true);
    setErrorMessage(null);
    const reader = new FileReader();
    reader.onload = (event) => {
      try {
        const text = event.target?.result as string;
        processEInvoiceContent(text, file.name);
      } catch (err: any) {
        setErrorMessage(err.message);
      } finally {
        setIsProcessing(false);
      }
    };
    reader.readAsText(file);
  };

  return (
    <div className="ember-card p-5 space-y-4">
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3 border-b border-[var(--ember-border-subtle)] pb-3">
        <div>
          <h3 className="text-sm font-bold font-serif text-[var(--ember-text-primary)] uppercase tracking-wide flex items-center gap-2">
            <UploadCloud className="w-4 h-4 text-[var(--ember-primary)]" />
            Data Ingestion & Inward Source Matcher
          </h3>
          <p className="text-xs text-[var(--ember-text-secondary)] mt-0.5">
            Compare live ERP outward sales against official NIC / IRP e-Invoice portal downloads (JSON or CSV).
          </p>
        </div>

        <button
          onClick={onLoadSampleDataset}
          className="ember-btn-secondary px-3 py-1.5 text-xs flex items-center gap-1.5 cursor-pointer self-start sm:self-auto"
          title="Load demonstration e-invoice dataset with verified IRNs and statutory discrepancies"
        >
          <Sparkles className="w-3.5 h-3.5 text-amber-500" />
          Load Demo Dataset
        </button>
      </div>

      {errorMessage && (
        <div className="bg-rose-500/10 border border-rose-500/30 rounded-lg p-3 text-xs text-rose-700 dark:text-rose-300 flex items-center gap-2">
          <AlertTriangle className="w-4 h-4 flex-shrink-0 text-rose-500" />
          <span>{errorMessage}</span>
        </div>
      )}

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
        {/* Source 1: Books Sales Register */}
        <div className="bg-[var(--ember-surface-raised)] border border-[var(--ember-border)] rounded-xl p-4 flex flex-col justify-between">
          <div>
            <div className="flex items-center justify-between">
              <span className="text-xs font-bold font-mono uppercase text-[var(--ember-primary)] flex items-center gap-1.5">
                <Database className="w-3.5 h-3.5" />
                Source 1: Books Sales Register (ERP)
              </span>
              <span className="text-[11px] font-mono px-2 py-0.5 rounded-full bg-blue-500/15 text-blue-700 dark:text-blue-300 font-bold">
                {liveBooksCount} Invoices
              </span>
            </div>
            <p className="text-xs text-[var(--ember-text-secondary)] mt-2">
              {isUsingLiveBooks
                ? "Directly bound to active ERP company database invoices."
                : "Using custom uploaded outward sales register."}
            </p>
          </div>

          <div className="mt-4 pt-3 border-t border-[var(--ember-border-subtle)] flex items-center justify-between">
            <label className="flex items-center gap-2 cursor-pointer text-xs font-semibold text-[var(--ember-text-primary)]">
              <input
                type="checkbox"
                checked={isUsingLiveBooks}
                onChange={(e) => onToggleLiveBooks(e.target.checked)}
                className="rounded text-[var(--ember-primary)] focus:ring-[var(--ember-primary)] w-4 h-4 cursor-pointer"
              />
              Use Live ERP Outward Register
            </label>

            {!isUsingLiveBooks && onLoadBooksData && (
              <button
                onClick={() => booksInputRef.current?.click()}
                className="ember-btn-secondary px-2.5 py-1 text-xs flex items-center gap-1 cursor-pointer"
              >
                <FolderOpen className="w-3.5 h-3.5" /> Upload ERP Register
              </button>
            )}
          </div>
        </div>

        {/* Source 2: E-Invoice Portal Data (IRP) */}
        <div className="bg-[var(--ember-surface-raised)] border border-[var(--ember-border)] rounded-xl p-4 flex flex-col justify-between">
          <div>
            <div className="flex items-center justify-between">
              <span className="text-xs font-bold font-mono uppercase text-purple-600 dark:text-purple-400 flex items-center gap-1.5">
                <FileJson className="w-3.5 h-3.5" />
                Source 2: E-Invoice IRP Portal (NIC / GSP)
              </span>
              <span className="text-[11px] font-mono px-2 py-0.5 rounded-full bg-purple-500/15 text-purple-700 dark:text-purple-300 font-bold">
                {einvoiceLoadedCount} Records
              </span>
            </div>
            <p className="text-xs text-[var(--ember-text-secondary)] mt-2 truncate">
              File: <strong className="font-mono text-[var(--ember-text-primary)]">{einvoiceSourceName}</strong>
            </p>
          </div>

          <div className="mt-4 pt-3 border-t border-[var(--ember-border-subtle)] flex items-center justify-between gap-3">
            <span className="text-[11px] text-[var(--ember-text-muted)] flex items-center gap-1">
              <FileSpreadsheet className="w-3.5 h-3.5" />
              Supports .json and .csv formats
            </span>

            <button
              onClick={handleSelectEInvoiceFile}
              disabled={isProcessing}
              className="ember-btn-primary px-3.5 py-1.5 text-xs flex items-center gap-1.5 cursor-pointer shadow-sm"
            >
              {isProcessing ? <RefreshCw className="w-3.5 h-3.5 animate-spin" /> : <FolderOpen className="w-3.5 h-3.5" />}
              Upload IRP Download
            </button>

            {/* Hidden web input fallback */}
            <input
              ref={einvoiceInputRef}
              type="file"
              accept=".json,.csv,.txt"
              className="hidden"
              onChange={handleWebFileChange}
            />
          </div>
        </div>
      </div>
    </div>
  );
};
