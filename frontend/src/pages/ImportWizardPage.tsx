import { useEffect, useMemo, useState } from "react";
import {
  AlertTriangle,
  CheckCircle2,
  Columns3,
  FileSpreadsheet,
  History,
  Plus,
  RefreshCw,
  RotateCcw,
  Save,
  SlidersHorizontal,
  Sparkles,
  Trash2,
  UploadCloud,
} from "lucide-react";
import { toast } from "sonner";
import {
  ImportApi,
  type HSNRecoveryReport,
  type ImportBatchSummary,
  type ImportPreview,
  type ImportTemplate,
  type ImportTemplateMapping,
  type SpreadsheetInspection,
} from "@/lib/ipc";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";

export function ImportWizardPage() {
  const [templates, setTemplates] = useState<ImportTemplate[]>([]);
  const [templateId, setTemplateId] = useState<number>(1);
  const [filePath, setFilePath] = useState<string>("");
  const [preview, setPreview] = useState<ImportPreview | null>(null);
  const [batches, setBatches] = useState<ImportBatchSummary[]>([]);
  const [busy, setBusy] = useState(false);
  const [showReSyncModal, setShowReSyncModal] = useState(false);
  const [hsnReport, setHsnReport] = useState<HSNRecoveryReport | null>(null);

  const [inspection, setInspection] = useState<SpreadsheetInspection | null>(null);
  const [showFieldMatch, setShowFieldMatch] = useState(true);
  const [headerRowIndex, setHeaderRowIndex] = useState<number>(1);
  const [dataStartRowIndex, setDataStartRowIndex] = useState<number>(2);
  const [draftMappings, setDraftMappings] = useState<Record<string, string>>({});
  const [mappingsDirty, setMappingsDirty] = useState(false);
  const [newTemplateName, setNewTemplateName] = useState<string>("");

  const activeTemplate = useMemo(
    () => templates.find((t) => t.id === templateId) || null,
    [templates, templateId]
  );

  const loadMeta = async (preferredTemplateId?: number): Promise<ImportTemplate[]> => {
    try {
      const [tpls, hist] = await Promise.all([ImportApi.listTemplates(), ImportApi.listBatches()]);
      const list = tpls || [];
      setTemplates(list);
      const targetId = preferredTemplateId ?? templateId;
      if (list.length && !list.some((t) => t.id === targetId)) {
        const first = list[0];
        if (first) setTemplateId(first.id);
      } else if (preferredTemplateId) {
        setTemplateId(preferredTemplateId);
      }
      setBatches(hist || []);
      return list;
    } catch (err) {
      toast.error(err instanceof Error ? err.message : String(err));
      return [];
    }
  };

  useEffect(() => {
    void loadMeta();
  }, []);

  const buildMappingDict = (mappings: ImportTemplateMapping[]): Record<string, string> => {
    const next: Record<string, string> = {};
    for (const m of mappings) {
      next[m.target_field] = m.source_column;
    }
    return next;
  };

  const buildDraftTemplate = (overrideName?: string, overrideId?: number): ImportTemplate => {
    const specs = inspection?.target_fields || [];
    const mappings: ImportTemplateMapping[] = specs.map((tf) => ({
      id: 0,
      template_id: overrideId ?? templateId,
      source_column: draftMappings[tf.key] ?? "",
      target_field: tf.key,
      is_required: tf.required,
    }));
    return {
      id: overrideId ?? templateId,
      template_name: overrideName ?? (activeTemplate?.template_name || "Custom Template"),
      source_type: activeTemplate?.source_type || "erp_sales_report",
      header_row_index: headerRowIndex,
      data_start_row_index: dataStartRowIndex,
      mappings,
    };
  };

  const inspectAndPreview = async (
    targetFile: string,
    tplId: number,
    hdrRow: number,
    startRow: number,
    tplListOverride?: ImportTemplate[]
  ) => {
    const sourceTemplates = tplListOverride || templates;
    const insp =
      typeof ImportApi.inspectSpreadsheetHeaders === "function"
        ? await ImportApi.inspectSpreadsheetHeaders(targetFile, hdrRow, startRow, tplId)
        : undefined;

    if (insp) {
      setInspection(insp);
      setHeaderRowIndex(insp.header_row_index);
      setDataStartRowIndex(insp.data_start_row_index);
      const nextMap = buildMappingDict(insp.suggested_mappings || []);
      setDraftMappings(nextMap);
      setMappingsDirty(false);
      setShowFieldMatch(true);

      const matchedTpl: ImportTemplate = {
        id: tplId,
        template_name: sourceTemplates.find((t) => t.id === tplId)?.template_name || "Active Match",
        source_type: sourceTemplates.find((t) => t.id === tplId)?.source_type || "erp_sales_report",
        header_row_index: insp.header_row_index,
        data_start_row_index: insp.data_start_row_index,
        mappings: (insp.target_fields || []).map((tf) => ({
          id: 0,
          template_id: tplId,
          source_column: nextMap[tf.key] ?? "",
          target_field: tf.key,
          is_required: tf.required,
        })),
      };

      const prev =
        typeof ImportApi.previewSalesImportWithTemplate === "function"
          ? await ImportApi.previewSalesImportWithTemplate(targetFile, matchedTpl)
          : await ImportApi.previewSalesImport(targetFile, tplId);
      setPreview(prev);
      return prev;
    }

    setInspection(null);
    setMappingsDirty(false);
    const prev = await ImportApi.previewSalesImport(targetFile, tplId);
    setPreview(prev);
    return prev;
  };

  const handlePickAndPreview = async () => {
    setBusy(true);
    try {
      const picked = await ImportApi.pickSalesSpreadsheet();
      if (!picked) return;
      setPreview(null);
      setInspection(null);
      setHsnReport(null);
      setMappingsDirty(false);
      const hdr = activeTemplate?.header_row_index || 1;
      const start = activeTemplate?.data_start_row_index || 2;
      const prev = await inspectAndPreview(picked, templateId, hdr, start);
      setFilePath(picked);
      if (prev.valid_count > 0) {
        toast.success(`Parsed ${prev.valid_count} valid line(s) across ${prev.unique_invoices} invoice(s)`);
      } else if (prev.errors?.length) {
        toast.warning(`Found ${prev.errors.length} validation issue(s) — check Field Match`);
      }
    } catch (err) {
      setFilePath("");
      setPreview(null);
      setInspection(null);
      toast.error(err instanceof Error ? err.message : String(err));
    } finally {
      setBusy(false);
    }
  };

  const handleTemplateChange = async (nextId: number) => {
    setTemplateId(nextId);
    const nextTpl = templates.find((t) => t.id === nextId);
    const hdr = nextTpl?.header_row_index || 1;
    const start = nextTpl?.data_start_row_index || 2;
    setHeaderRowIndex(hdr);
    setDataStartRowIndex(start);
    if (filePath) {
      setBusy(true);
      try {
        await inspectAndPreview(filePath, nextId, hdr, start);
      } catch (err) {
        setPreview(null);
        setInspection(null);
        toast.error(err instanceof Error ? err.message : String(err));
      } finally {
        setBusy(false);
      }
    }
  };

  const handleRereadHeaders = async () => {
    if (!filePath) return;
    setBusy(true);
    try {
      await inspectAndPreview(filePath, templateId, headerRowIndex, dataStartRowIndex);
      toast.success("Spreadsheet headers refreshed");
    } catch (err) {
      setPreview(null);
      setInspection(null);
      toast.error(err instanceof Error ? err.message : String(err));
    } finally {
      setBusy(false);
    }
  };

  const handleApplyAndPreview = async () => {
    if (!filePath || !inspection) return;
    setBusy(true);
    try {
      const prev = await ImportApi.previewSalesImportWithTemplate(filePath, buildDraftTemplate());
      setPreview(prev);
      setMappingsDirty(false);
      if (prev.valid_count > 0) {
        toast.success(`Preview refreshed: ${prev.valid_count} valid line(s)`);
      } else if (prev.errors?.length) {
        toast.warning(`Preview has ${prev.errors.length} error(s)`);
      }
    } catch (err) {
      setPreview(null);
      toast.error(err instanceof Error ? err.message : String(err));
    } finally {
      setBusy(false);
    }
  };

  const handleSaveTemplate = async (asNew: boolean) => {
    if (!inspection) return;
    const trimmedNew = newTemplateName.trim();
    if (asNew && !trimmedNew) {
      toast.error("Enter a name for the new template");
      return;
    }
    setBusy(true);
    try {
      const payload = asNew
        ? buildDraftTemplate(trimmedNew, 0)
        : buildDraftTemplate(activeTemplate?.template_name || "Custom Template", templateId);
      const saved = await ImportApi.saveTemplate(payload);
      if (asNew) setNewTemplateName("");
      await loadMeta(saved.id);
      toast.success(`Saved template "${saved.template_name}"`);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : String(err));
    } finally {
      setBusy(false);
    }
  };

  const handleDeleteTemplate = async () => {
    if (templateId <= 2) return;
    setBusy(true);
    try {
      await ImportApi.deleteTemplate(templateId);
      const refreshed = await loadMeta(1);
      const fallback = refreshed.find((t) => t.id === 1) || refreshed[0];
      const fallbackId = fallback?.id || 1;
      const hdr = fallback?.header_row_index || 1;
      const start = fallback?.data_start_row_index || 2;
      setTemplateId(fallbackId);
      setHeaderRowIndex(hdr);
      setDataStartRowIndex(start);
      if (filePath) {
        try {
          await inspectAndPreview(filePath, fallbackId, hdr, start, refreshed);
        } catch (inspErr) {
          setPreview(null);
          setInspection(null);
          toast.error(inspErr instanceof Error ? inspErr.message : String(inspErr));
        }
      }
      toast.success("Custom template deleted");
    } catch (err) {
      toast.error(err instanceof Error ? err.message : String(err));
    } finally {
      setBusy(false);
    }
  };

  const availableHeaderNames = useMemo(
    () => new Set((inspection?.headers || []).map((h) => h.name)),
    [inspection]
  );

  const missingRequiredFields = useMemo(() => {
    if (!inspection) return [];
    return (inspection.target_fields || []).filter((tf) => {
      if (!tf.required) return false;
      const mapped = (draftMappings[tf.key] || "").trim();
      return !mapped || !availableHeaderNames.has(mapped);
    });
  }, [inspection, draftMappings, availableHeaderNames]);

  const unmappedExtraColumns = useMemo(() => {
    if (!inspection) return [];
    const used = new Set(
      Object.values(draftMappings)
        .map((v) => v.trim())
        .filter(Boolean)
    );
    return (inspection.headers || []).map((h) => h.name).filter((name) => !used.has(name));
  }, [inspection, draftMappings]);

  const executeCommit = async (mode: "Append" | "ReSync") => {
    if (!filePath) return;
    setBusy(true);
    try {
      const res =
        inspection && typeof ImportApi.commitSalesImportWithTemplate === "function"
          ? await ImportApi.commitSalesImportWithTemplate(filePath, buildDraftTemplate(), mode)
          : await ImportApi.commitSalesImport(filePath, templateId, mode);
      setShowReSyncModal(false);
      setPreview(null);
      toast.success(
        `${res.mode} complete: ${res.inserted_invoices} inserted, ${res.updated_invoices} updated`
      );
      await loadMeta();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : String(err));
    } finally {
      setBusy(false);
    }
  };

  const handleHsnRecovery = async () => {
    if (!filePath) return;
    setBusy(true);
    try {
      const rep = await ImportApi.recoverHSNFromSpreadsheet(filePath, templateId);
      setHsnReport(rep);
      toast.success(`HSN recovery updated ${rep.updated_rows} item(s)`);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : String(err));
    } finally {
      setBusy(false);
    }
  };

  const commitBlocked = busy || !preview || preview.valid_count === 0 || missingRequiredFields.length > 0 || mappingsDirty;

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-xl font-bold text-slate-100 flex items-center gap-2">
          <UploadCloud className="w-5 h-5 text-amber-400" /> ERP Sales Import Wizard & HSN Recovery
        </h1>
        <p className="text-xs text-slate-400 mt-0.5">
          Configurable Excel/CSV mapping, SHA-256 duplicate detection, FK-safe ReSync, batch rollback, and deterministic 3-tier HSN recovery.
        </p>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>1. Select Mapping Template & Spreadsheet</CardTitle>
          <CardDescription>Supports .xlsx, legacy .xls (MEIS reports), and .csv up to 50 MB.</CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="flex flex-wrap gap-3 items-end">
            <div className="w-72 space-y-1">
              <label className="text-xs font-semibold text-slate-300">Import Template</label>
              <select
                value={templateId}
                onChange={(e) => void handleTemplateChange(Number(e.target.value))}
                className="w-full h-9 rounded-lg border border-slate-700 bg-slate-900 px-3 text-xs text-slate-100"
              >
                {templates.map((t) => (
                  <option key={t.id} value={t.id}>
                    {t.template_name} (Hdr Row {t.header_row_index})
                  </option>
                ))}
              </select>
            </div>
            <Button onClick={() => void handlePickAndPreview()} disabled={busy}>
              <FileSpreadsheet className="w-4 h-4" /> {busy ? "Processing..." : "Select Excel / CSV & Preview"}
            </Button>
            {inspection && (
              <Button variant="outline" onClick={() => setShowFieldMatch((v) => !v)} disabled={busy}>
                <SlidersHorizontal className="w-4 h-4" /> {showFieldMatch ? "Hide Field Match" : "Configure Field Match"}
              </Button>
            )}
            {templateId > 2 && (
              <Button variant="outline" onClick={() => void handleDeleteTemplate()} disabled={busy} title="Delete custom template">
                <Trash2 className="w-4 h-4 text-rose-400" />
              </Button>
            )}
            {filePath && (
              <Button variant="secondary" onClick={() => void handleHsnRecovery()} disabled={busy}>
                <Sparkles className="w-4 h-4 text-amber-400" /> Run 3-Tier HSN Recovery
              </Button>
            )}
          </div>

          {filePath && <div className="text-xs font-mono text-slate-400 truncate">Selected: {filePath}</div>}

          {hsnReport && (
            <div className="p-3 rounded-lg bg-emerald-500/10 border border-emerald-500/30 text-xs text-emerald-200 font-mono">
              HSN Recovery: scanned={hsnReport.scanned_missing} | updated={hsnReport.updated_rows} (T1:{hsnReport.tier1_exact}, T2:{hsnReport.tier2_part}, T3:{hsnReport.tier3_amount}) | unmatched={hsnReport.unmatched_rows}
            </div>
          )}

          {inspection && showFieldMatch && (
            <div className="p-4 rounded-xl bg-slate-950/70 border border-slate-800 space-y-4">
              <div className="flex flex-wrap items-center justify-between gap-3">
                <div>
                  <h3 className="text-sm font-semibold text-slate-100 flex items-center gap-2">
                    <Columns3 className="w-4 h-4 text-amber-400" /> Field Match & Column Mapping
                  </h3>
                  <p className="text-xs text-slate-400">
                    Match uploaded file headers ({(inspection.headers || []).length} columns detected) to system fields. Unmapped columns in future exports are safely ignored.
                  </p>
                </div>
                <div className="flex flex-wrap items-center gap-2 text-xs">
                  <label className="flex items-center gap-1.5 text-slate-300">
                    Header Row
                    <input
                      type="number"
                      min={1}
                      value={headerRowIndex}
                      onChange={(e) => {
                        const nextHdr = Math.max(1, Number(e.target.value) || 1);
                        setHeaderRowIndex(nextHdr);
                        setDataStartRowIndex((prev) => Math.max(prev, nextHdr + 1));
                        setMappingsDirty(true);
                      }}
                      className="w-16 h-8 rounded border border-slate-700 bg-slate-900 px-2 text-xs text-slate-100 font-mono"
                    />
                  </label>
                  <label className="flex items-center gap-1.5 text-slate-300">
                    Data Start
                    <input
                      type="number"
                      min={headerRowIndex + 1}
                      value={dataStartRowIndex}
                      onChange={(e) => {
                        setDataStartRowIndex(Math.max(headerRowIndex + 1, Number(e.target.value) || headerRowIndex + 1));
                        setMappingsDirty(true);
                      }}
                      className="w-16 h-8 rounded border border-slate-700 bg-slate-900 px-2 text-xs text-slate-100 font-mono"
                    />
                  </label>
                  <Button size="sm" variant="outline" onClick={() => void handleRereadHeaders()} disabled={busy}>
                    <RefreshCw className="w-3.5 h-3.5" /> Re-read Headers
                  </Button>
                </div>
              </div>

              <div className="max-h-72 overflow-y-auto rounded-lg border border-slate-800">
                <table className="w-full text-left text-xs">
                  <thead className="bg-slate-900 text-slate-400 uppercase sticky top-0 border-b border-slate-800">
                    <tr>
                      <th className="p-2.5">System Target Field</th>
                      <th className="p-2.5">Rule</th>
                      <th className="p-2.5">Source Spreadsheet Column</th>
                      <th className="p-2.5">Status</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-slate-800/70">
                    {(inspection.target_fields || []).map((tf) => {
                      const selectedCol = draftMappings[tf.key] ?? "";
                      const isPresent = Boolean(selectedCol && availableHeaderNames.has(selectedCol));
                      return (
                        <tr key={tf.key} className="hover:bg-slate-900/50">
                          <td className="p-2.5">
                            <div className="font-semibold text-slate-200">{tf.label}</div>
                            <div className="text-[11px] text-slate-400">{tf.description}</div>
                          </td>
                          <td className="p-2.5">
                            {tf.required ? (
                              <span className="px-2 py-0.5 rounded bg-amber-500/15 text-amber-300 font-medium">Required</span>
                            ) : (
                              <span className="px-2 py-0.5 rounded bg-slate-800 text-slate-400">Optional</span>
                            )}
                          </td>
                          <td className="p-2.5">
                            <select
                              aria-label={`Map column for ${tf.label}`}
                              value={isPresent ? selectedCol : ""}
                              onChange={(e) => {
                                setDraftMappings((prev) => ({
                                  ...prev,
                                  [tf.key]: e.target.value,
                                }));
                                setMappingsDirty(true);
                              }}
                              className="w-full h-8 rounded border border-slate-700 bg-slate-900 px-2 text-xs text-slate-100"
                            >
                              <option value="">-- Skip / Not in File --</option>
                              {(inspection.headers || []).map((h) => (
                                <option key={`${h.index}-${h.name}`} value={h.name}>
                                  {h.name}
                                  {h.sample_values?.length ? ` (e.g. ${h.sample_values[0]})` : ""}
                                </option>
                              ))}
                            </select>
                          </td>
                          <td className="p-2.5 font-mono">
                            {isPresent ? (
                              <span className="text-emerald-400">Matched</span>
                            ) : tf.required ? (
                              <span className="text-rose-400">Missing Required</span>
                            ) : (
                              <span className="text-slate-500">Skipped</span>
                            )}
                          </td>
                        </tr>
                      );
                    })}
                  </tbody>
                </table>
              </div>

              {unmappedExtraColumns.length > 0 && (
                <div className="space-y-1.5">
                  <div className="text-[11px] font-semibold uppercase tracking-wide text-slate-400">
                    Extra / Added Columns in File (Safely Ignored)
                  </div>
                  <div className="flex flex-wrap gap-1.5">
                    {unmappedExtraColumns.map((col) => (
                      <span
                        key={col}
                        className="px-2 py-0.5 rounded-md bg-slate-900 border border-slate-800 text-[11px] font-mono text-slate-400"
                      >
                        {col}
                      </span>
                    ))}
                  </div>
                </div>
              )}

              {mappingsDirty && (
                <div className="p-2.5 rounded-lg bg-amber-500/10 border border-amber-500/30 text-xs text-amber-200">
                  Field Match or row indices changed — click <strong>Apply &amp; Preview</strong> to refresh validation before committing.
                </div>
              )}

              <div className="flex flex-wrap items-center justify-between gap-3 pt-2 border-t border-slate-800">
                <div className="flex flex-wrap items-center gap-2">
                  <input
                    type="text"
                    placeholder="New template name..."
                    value={newTemplateName}
                    onChange={(e) => setNewTemplateName(e.target.value)}
                    className="h-8 w-48 rounded border border-slate-700 bg-slate-900 px-2.5 text-xs text-slate-100 placeholder:text-slate-500"
                  />
                  <Button size="sm" variant="outline" onClick={() => void handleSaveTemplate(true)} disabled={busy}>
                    <Plus className="w-3.5 h-3.5" /> Save As New Template
                  </Button>
                </div>
                <div className="flex flex-wrap items-center gap-2">
                  <Button size="sm" variant="secondary" onClick={() => void handleSaveTemplate(false)} disabled={busy}>
                    <Save className="w-3.5 h-3.5" /> Save Template
                  </Button>
                  <Button size="sm" onClick={() => void handleApplyAndPreview()} disabled={busy}>
                    <RefreshCw className="w-3.5 h-3.5" /> Apply & Preview
                  </Button>
                </div>
              </div>
            </div>
          )}

          {preview && (
            <div className="space-y-4 pt-2 border-t border-slate-800">
              {preview.is_duplicate && (
                <div className="p-3.5 rounded-xl bg-amber-500/10 border border-amber-500/30 flex items-center justify-between gap-4 text-xs text-amber-200">
                  <div className="flex items-start gap-2">
                    <AlertTriangle className="w-4 h-4 shrink-0 text-amber-400 mt-0.5" />
                    <div>
                      <strong>Duplicate File Detected:</strong> Identical SHA-256 already committed on{" "}
                      <span className="font-mono">{preview.existing_batch_at || "earlier batch"}</span>. Append mode is blocked; use ReSync to update rows safely in place.
                    </div>
                  </div>
                  <Button size="sm" onClick={() => setShowReSyncModal(true)} disabled={commitBlocked}>
                    <RefreshCw className="w-3.5 h-3.5" /> ReSync Existing
                  </Button>
                </div>
              )}

              <div className="grid grid-cols-2 md:grid-cols-5 gap-3 text-xs">
                <div className="p-3 rounded-lg bg-slate-950 border border-slate-800">
                  <div className="text-slate-400">Valid Lines</div>
                  <div className="text-base font-bold font-mono">{preview.valid_count}</div>
                </div>
                <div className="p-3 rounded-lg bg-slate-950 border border-slate-800">
                  <div className="text-slate-400">Invoices</div>
                  <div className="text-base font-bold font-mono">{preview.unique_invoices}</div>
                </div>
                <div className="p-3 rounded-lg bg-slate-950 border border-slate-800">
                  <div className="text-slate-400">Taxable Total</div>
                  <div className="text-base font-bold font-mono text-emerald-400">
                    ₹{preview.total_taxable.toLocaleString("en-IN", { minimumFractionDigits: 2 })}
                  </div>
                </div>
                <div className="p-3 rounded-lg bg-slate-950 border border-slate-800">
                  <div className="text-slate-400">Errors</div>
                  <div className="text-base font-bold font-mono text-rose-400">{preview.errors?.length || 0}</div>
                </div>
                <div className="p-3 rounded-lg bg-slate-950 border border-slate-800">
                  <div className="text-slate-400">Warnings</div>
                  <div className="text-base font-bold font-mono text-amber-400">{preview.warnings?.length || 0}</div>
                </div>
              </div>

              {preview.errors?.length > 0 && (
                <div className="bg-rose-500/10 border border-rose-500/30 rounded-lg p-3 text-xs text-rose-300 space-y-1 max-h-36 overflow-y-auto font-mono">
                  {preview.errors.map((e, idx) => (
                    <div key={idx}>
                      Row {e.row_number} [{e.field}]: {e.message}
                    </div>
                  ))}
                </div>
              )}

              {preview.sample_rows?.length > 0 && (
                <div className="overflow-x-auto rounded-lg border border-slate-800 max-h-60">
                  <table className="w-full text-left text-xs">
                    <thead className="bg-slate-950 text-slate-400 uppercase border-b border-slate-800 sticky top-0">
                      <tr>
                        <th className="p-2">Row</th>
                        <th className="p-2">Inv No</th>
                        <th className="p-2">Date</th>
                        <th className="p-2">Cust Code</th>
                        <th className="p-2">Part Code</th>
                        <th className="p-2">HSN</th>
                        <th className="p-2 text-right">Qty</th>
                        <th className="p-2 text-right">Rate</th>
                        <th className="p-2 text-right">Taxable</th>
                        <th className="p-2 text-right">Total</th>
                      </tr>
                    </thead>
                    <tbody className="divide-y divide-slate-800/70 font-mono">
                      {preview.sample_rows.map((r) => (
                        <tr key={`${r.row_number}-${r.invoice_number}-${r.part_code}`} className="hover:bg-slate-900/40">
                          <td className="p-2 text-slate-400">{r.row_number}</td>
                          <td className="p-2 text-slate-100">{r.invoice_number}</td>
                          <td className="p-2">{r.invoice_date}</td>
                          <td className="p-2">{r.customer_code}</td>
                          <td className="p-2">{r.part_code}</td>
                          <td className="p-2 text-slate-400">{r.hsn_code || "—"}</td>
                          <td className="p-2 text-right">{r.quantity}</td>
                          <td className="p-2 text-right">{r.rate_pre_unit.toFixed(2)}</td>
                          <td className="p-2 text-right">{r.assessable_value.toLocaleString("en-IN", { minimumFractionDigits: 2 })}</td>
                          <td className="p-2 text-right text-emerald-400">{r.total_value.toLocaleString("en-IN", { minimumFractionDigits: 2 })}</td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              )}

              <div className="flex justify-end gap-2">
                {!preview.is_duplicate && (
                  <Button onClick={() => void executeCommit("Append")} disabled={commitBlocked}>
                    <CheckCircle2 className="w-4 h-4" /> Commit Append Import
                  </Button>
                )}
                <Button variant="secondary" onClick={() => setShowReSyncModal(true)} disabled={commitBlocked}>
                  <RefreshCw className="w-4 h-4" /> Commit via ReSync
                </Button>
              </div>
            </div>
          )}
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            <History className="w-4 h-4 text-amber-400" /> Import Batch History
          </CardTitle>
        </CardHeader>
        <CardContent className="p-0 overflow-x-auto">
          <table className="w-full text-left text-xs">
            <thead className="bg-slate-950 text-slate-400 uppercase border-b border-slate-800">
              <tr>
                <th className="p-3">ID</th>
                <th className="p-3">Type</th>
                <th className="p-3">File</th>
                <th className="p-3">Mode</th>
                <th className="p-3 text-right">Inserted</th>
                <th className="p-3 text-right">Updated</th>
                <th className="p-3 text-right">Total (₹)</th>
                <th className="p-3">Status</th>
                <th className="p-3">Actor</th>
                <th className="p-3 text-center">Rollback</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-800/80">
              {batches.map((b) => (
                <tr key={b.id} className="hover:bg-slate-800/40">
                  <td className="p-3 font-mono">#{b.id}</td>
                  <td className="p-3 font-mono">{b.source_type}</td>
                  <td className="p-3">{b.file_name}</td>
                  <td className="p-3">{b.import_mode}</td>
                  <td className="p-3 text-right font-mono">{b.inserted_count}</td>
                  <td className="p-3 text-right font-mono">{b.updated_count}</td>
                  <td className="p-3 text-right font-mono">₹{b.total_value.toLocaleString("en-IN", { minimumFractionDigits: 2 })}</td>
                  <td className="p-3">{b.status}</td>
                  <td className="p-3 font-mono text-slate-400">{b.imported_by}</td>
                  <td className="p-3 text-center">
                    {b.source_type === "erp_sales_report" && b.import_mode === "Append" && b.status === "Committed" && (
                      <Button
                        size="sm"
                        variant="outline"
                        onClick={async () => {
                          try {
                            await ImportApi.rollbackBatch(b.id);
                            toast.success(`Rolled back batch #${b.id}`);
                            await loadMeta();
                          } catch (err) {
                            toast.error(err instanceof Error ? err.message : String(err));
                          }
                        }}
                      >
                        <RotateCcw className="w-3.5 h-3.5" />
                      </Button>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </CardContent>
      </Card>

      {showReSyncModal && (
        <div className="fixed inset-0 z-50 bg-black/75 flex items-center justify-center p-4">
          <Card className="w-full max-w-md">
            <CardHeader>
              <CardTitle>Confirm Safe ReSync Mode</CardTitle>
              <CardDescription>
                ReSync updates matching invoices and line items in place while preserving internal item IDs, Credit/Debit Note links, and absent invoices.
              </CardDescription>
            </CardHeader>
            <CardContent className="flex justify-end gap-2">
              <Button variant="secondary" onClick={() => setShowReSyncModal(false)}>
                Cancel
              </Button>
              <Button onClick={() => void executeCommit("ReSync")} disabled={busy}>
                Execute ReSync
              </Button>
            </CardContent>
          </Card>
        </div>
      )}
    </div>
  );
}
