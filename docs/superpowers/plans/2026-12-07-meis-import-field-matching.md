# MEIS Sales Report Import & Interactive Field Matching Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Enable direct importing of MEIS `.xls`/`.xlsx`/`.csv` sales reports and provide an interactive Field Match & template management workflow in the Import Wizard so future column additions, removals, and renames work without code changes.

**Architecture:** Seed a built-in `MEIS Sales Report` import template via SQL migration, harden `imports.Service` with prioritized MEIS alias resolution, cell newline sanitization, explicit skip tracking, spreadsheet header inspection, and in-memory template preview/commit APIs, expose them over Wails `ImportBinding`, and add a backward-compatible interactive Field Match panel to `ImportWizardPage.tsx`.

**Tech Stack:** Go 1.26 (`go-sqlcipher/v4`, `excelize/v2`, `shakinm/xlsReader`), Wails v3, React 19, TypeScript, Tailwind CSS, Go `testing`, Vitest + Testing Library.

**Spec:** [docs/superpowers/specs/2026-12-07-meis-import-field-matching-design.md](file:///d:/Sales_Monitoring_System/docs/superpowers/specs/2026-12-07-meis-import-field-matching-design.md)

## Global Constraints
- `Invno` maps to `invoice_number` (must take precedence over `invoice_no`).
- `prod_cust_no` maps to `part_code` (must take precedence over `prod_cde`).
- `tariff_code` (`hsn_code`) is stored verbatim (e.g., `8708.99.00`) and never defaulted to `8708` when empty.
- All 17 existing parser target fields are exposed in `TargetFields`; exactly 6 are globally required (`invoice_number`, `invoice_date`, `customer_code`, `part_code`, `quantity`, `rate_pre_unit`), while `assessable_value` and `customer_name` remain optional (preserving `Qty * Rate` calculation and `RecoverHSNFromSpreadsheet`).
- Seeded built-in templates (`id = 1` ERP Standard, `id = 2` MEIS Sales Report) must remain non-deletable via `DeleteTemplate`.
- Preserve existing `PreviewSalesImport`, `CommitSalesImport`, `SaveTemplate`, `ListTemplates`, and ReSync FK-preservation behavior (`invoice_items.id` untouched).

## Review Focus
- File containing both `invoice_no` & `Invno` and both `prod_cde` & `prod_cust_no` in reversed column order — must deterministically map `Invno` → `invoice_number` and `prod_cust_no` → `part_code`.
- Template containing two non-empty mappings for the same `TargetField` — must be rejected cleanly with `CodeValidation` in `SaveTemplate`, `PreviewSalesImportWithTemplate`, and `CommitSalesImportWithTemplate`.
- Spreadsheet with title banner rows above headers (`header_row_index = 3`, `data_start_row_index = 4`) — `InspectSpreadsheetHeaders` must return row-3 headers, row-4+ samples, and reject `dataStartRowIndex <= headerRowIndex` when custom indices are invalid.
- Spreadsheet rows containing trailing empty header columns or shorter ragged data rows — `InspectSpreadsheetHeaders` and `parseSalesSpreadsheet` must skip blank header names without index panics.
- Calling `DeleteTemplate` on seeded template `1` or `2` (or unknown ID) — must return `CodeValidation` (or `CodeNotFound`) without modifying `import_templates`.

---

### Task 1: Seeded MEIS Template Migration & Domain Models

**Files:**
- Create: `backend/migrations/0003_meis_import_template.sql`
- Modify: `backend/internal/domain/models/phase2_models.go:160-190`
- Test: `backend/tests/phase2_modules_test.go`

**Interfaces:**
- Consumes: `import_templates` and `import_template_mappings` schema in `backend/migrations/0001_init.sql:167-182`; embedded migration loader `backend/migrations/embed.go`.
- Produces:
  - Seeded template `id = 2` (`"MEIS Sales Report"`) with 13 mappings.
  - `models.SpreadsheetHeaderColumn`, `models.TargetFieldSpec`, `models.SpreadsheetInspection` in `backend/internal/domain/models/phase2_models.go`.

- [ ] **Step 1: Write the failing test in `backend/tests/phase2_modules_test.go`**

Add `TestMEISTemplateMigrationSeeded` asserting `impSvc.ListTemplates(ctx)` returns at least 2 templates, with template ID `2` named `"MEIS Sales Report"` having `HeaderRowIndex == 1`, `DataStartRowIndex == 2`, and mappings for `Invno -> invoice_number`, `IO_DATE -> invoice_date`, `cust_cde -> customer_code`, `prod_cust_no -> part_code`, `tariff_code -> hsn_code`, `io_qty -> quantity`, `rate_pre_unit -> rate_pre_unit`, `ASSESSABLE_VALUE -> assessable_value`, `CGST_RATE -> cgst_rate`, `SGST_RATE -> sgst_rate`, `IGST_RATE -> igst_rate`.

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./backend/tests -run TestMEISTemplateMigrationSeeded -v`
Expected: FAIL because template `2` does not exist yet.

- [ ] **Step 3: Create `backend/migrations/0003_meis_import_template.sql` and add inspection models**

In `backend/migrations/0003_meis_import_template.sql`, use `INSERT OR IGNORE INTO import_templates` (`id = 2`, `'MEIS Sales Report'`, `'erp_sales_report'`, `1`, `2`) and idempotent `INSERT OR IGNORE` / `WHERE NOT EXISTS` inserts for the 13 mappings into `import_template_mappings` (marking `is_required = 1` for the 6 required fields, `0` for the 7 optional fields).
In `backend/internal/domain/models/phase2_models.go`, add `SpreadsheetHeaderColumn`, `TargetFieldSpec`, and `SpreadsheetInspection` with the exact JSON tags from Spec §3.1.

- [ ] **Step 4: Run tests to verify pass**

Run: `go test ./backend/tests -run "TestMEISTemplateMigrationSeeded|TestERPSalesImport" -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add backend/migrations/0003_meis_import_template.sql backend/internal/domain/models/phase2_models.go backend/tests/phase2_modules_test.go
git commit -m "feat: seed MEIS sales import template and inspection models"
```

---

### Task 2: Parser Hardening, Target Field Catalog & MEIS Disambiguation

**Files:**
- Modify: `backend/internal/services/imports/service.go:85-160, 607-793`
- Test: `backend/tests/phase2_modules_test.go`

**Interfaces:**
- Consumes: `models.ImportTemplate`, `models.TargetFieldSpec` from Task 1.
- Produces:
  - `CanonicalTargetFields() []models.TargetFieldSpec`
  - `validateTemplateConfig(tpl models.ImportTemplate) error`
  - `sanitizeCell(raw string) string`
  - Hardened `parseSalesSpreadsheet(filePath string, tpl *models.ImportTemplate) (*parsedSalesFile, error)` enforcing explicit skips, prioritized MEIS aliases, 6-field header pre-check, and duplicate target rejection.

- [ ] **Step 1: Write failing tests in `backend/tests/phase2_modules_test.go`**

Add `TestMEISParserDisambiguationSanitizationAndFlexibleColumns` covering:
1. File with `invoice_no` (col 0) AND `Invno` (col 4), `prod_cde` (col 5) AND `prod_cust_no` (col 6), embedded `\r\n` (`"I2000180\r\nI2000180"`), `tariff_code = "8708.99.00"`, omitted optional columns (`supplier_code`, `uom_code`), and extra added columns (`Amortisation_cost`, `Future_Extra_Col`) imported via Template 2 (`MEIS Sales Report`) -> verifies `invoice_number` came from `Invno`, `part_code` came from `prod_cust_no` and collapsed `"I2000180\r\nI2000180"` to `"I2000180"`, `hsn_code == "8708.99.00"`, and `uom_code == "NOS"`.
2. Reversed column order under Template 1 alias fallback when `Invno` and `prod_cust_no` appear after `invoice_no` and `prod_cde` -> `Invno` and `prod_cust_no` still win.
3. Explicit skip (`SourceColumn: ""`) prevents `aliasFallback` from matching `CGST %`, while missing required column yields a header-level `ImportValidationIssue` (`RowNumber == HeaderRowIndex`) and `ValidCount == 0`.
4. `SaveTemplate` rejects two non-empty mappings for the same `TargetField` with `CodeValidation`.

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./backend/tests -run TestMEISParserDisambiguationSanitizationAndFlexibleColumns -v`
Expected: FAIL on newline collapse, explicit skip, header pre-check, or duplicate mapping validation.

- [ ] **Step 3: Implement `CanonicalTargetFields`, `validateTemplateConfig`, `sanitizeCell`, and hardened `parseSalesSpreadsheet` in `backend/internal/services/imports/service.go`**

- Define `CanonicalTargetFields()` returning all 17 `TargetFieldSpec` entries (6 required + 11 optional) and derive `aliasFallback` in order from those `DefaultAliases` (putting `invno` first for `invoice_number`, `prod_cust_no` first for `part_code`).
- Implement `sanitizeCell(raw string) string`: split normalized `\n` lines, trim each, keep non-empty lines, collapse to first if all segments match case-insensitively, else join with `" "` and collapse extra spaces.
- Update `SaveTemplate` to validate no duplicate non-empty `TargetField` mappings via `validateTemplateConfig`.
- In `parseSalesSpreadsheet`:
  - Track `skippedTargets` for mappings with `strings.TrimSpace(m.SourceColumn) == ""`.
  - Bind matched non-empty `m.SourceColumn` first; run `aliasFallback` only for targets not bound and not in `skippedTargets`.
  - Check the 6 required fields (`invoice_number`, `invoice_date`, `customer_code`, `part_code`, `quantity`, `rate_pre_unit`); if any are missing from `fieldCol`, append one `ImportValidationIssue` per missing field at `RowNumber: tpl.HeaderRowIndex` and return `out, nil`.
  - Apply `sanitizeCell` in `getCell`.

- [ ] **Step 4: Run all tests in `backend/tests`**

Run: `go test ./backend/tests -run "TestMEIS|TestERPSalesImport" -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add backend/internal/services/imports/service.go backend/tests/phase2_modules_test.go
git commit -m "feat: harden import parser for MEIS columns, skips, and cell sanitization"
```

---

### Task 3: Header Inspection, Live Template Preview/Commit, DeleteTemplate & Wails Bindings

**Files:**
- Modify: `backend/internal/services/imports/service.go:188-479`
- Modify: `backend/internal/wails/bindings/phase2_bindings.go:150-188`
- Test: `backend/tests/phase2_modules_test.go`

**Interfaces:**
- Consumes: `CanonicalTargetFields`, `validateTemplateConfig`, `parseSalesSpreadsheet` from Task 2; `spreadsheet.ReadRows`.
- Produces on `imports.Service` and `bindings.ImportBinding`:
  - `InspectSpreadsheetHeaders(ctx context.Context, filePath string, headerRowIndex int, dataStartRowIndex int, templateID int64) (*models.SpreadsheetInspection, error)`
  - `PreviewSalesImportWithTemplate(ctx context.Context, filePath string, tpl models.ImportTemplate) (*models.ImportPreview, error)`
  - `CommitSalesImportWithTemplate(ctx context.Context, filePath string, tpl models.ImportTemplate, mode models.ImportMode) (*models.ImportResult, error)`
  - `DeleteTemplate(ctx context.Context, templateID int64) error`

- [ ] **Step 1: Write failing tests in `backend/tests/phase2_modules_test.go`**

Add `TestInspectHeadersLiveTemplatePreviewCommitAndDeleteTemplate` covering:
1. `InspectSpreadsheetHeaders` on a spreadsheet with a 2-row banner (`headerRowIndex=3, dataStartRowIndex=4`), renamed header (`"Cust Ref"` for `customer_code`), trailing blank header cell, shorter ragged data row, and extra column `"Bonus_Col"` -> returns clean headers with up to 3 samples starting at row 4, suggests MEIS/standard matches for recognizable columns, and lists `"Cust Ref"` / `"Bonus_Col"` in `UnmappedColumns`.
2. Calling `InspectSpreadsheetHeaders` with invalid `dataStartRowIndex <= headerRowIndex` returns `CodeValidation`.
3. User remaps `"Cust Ref" -> "customer_code"` in-memory (`tpl.ID = 2`, without calling `SaveTemplate`) and calls `PreviewSalesImportWithTemplate` + `CommitSalesImportWithTemplate(..., Append)` -> succeeds, imports the invoice, and leaves saved Template 2 in DB untouched.
4. `SaveTemplate` creates custom template (`id > 2`), `DeleteTemplate` removes it and logs `IMPORT_TEMPLATE_DELETED`, while `DeleteTemplate(1)` and `DeleteTemplate(2)` fail with `CodeValidation` and `DeleteTemplate(999)` fails with `CodeNotFound`.

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./backend/tests -run TestInspectHeadersLiveTemplatePreviewCommitAndDeleteTemplate -v`
Expected: FAIL because the new service methods do not exist yet.

- [ ] **Step 3: Implement the 4 service methods and refactor shared preview/commit helpers in `backend/internal/services/imports/service.go`, and wire them in `backend/internal/wails/bindings/phase2_bindings.go`**

- Extract `previewWithTemplate(ctx, handle.DB, filePath, &tpl)` and `commitWithTemplate(ctx, actor, handle.DB, filePath, &tpl, mode)` so `PreviewSalesImport` / `PreviewSalesImportWithTemplate` and `CommitSalesImport` / `CommitSalesImportWithTemplate` share one code path each (no duplicated logic).
- Implement `InspectSpreadsheetHeaders`: check role (`Admin`/`Accountant`), file size (`<= config.MaxUploadSizeBytes`), read rows, resolve `hdrRow` / `startRow`, collect non-empty headers + max 3 non-empty sample values, suggest mappings cleanly (avoiding assigning one header twice unless explicitly saved), and populate `UnmappedColumns`.
- Implement `DeleteTemplate`: reject `templateID <= 2` (`CodeValidation`), return `CodeNotFound` if absent, delete + audit log.
- Expose all 4 methods on `ImportBinding` in `phase2_bindings.go`.

- [ ] **Step 4: Run full Go backend test suite**

Run: `go test ./backend/tests/... -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add backend/internal/services/imports/service.go backend/internal/wails/bindings/phase2_bindings.go backend/tests/phase2_modules_test.go
git commit -m "feat: add header inspection, live template preview/commit, and delete template APIs"
```

---

### Task 4: Frontend IPC Types & Interactive Field Match UI

**Files:**
- Modify: `frontend/src/lib/ipc.ts:538-553` (and types near `ImportTemplate`)
- Modify: `frontend/src/pages/ImportWizardPage.tsx`
- Test: `frontend/src/pages/__tests__/Phase2Pages.test.tsx`

**Interfaces:**
- Consumes: Wails `ImportBinding` methods from Task 3.
- Produces:
  - TypeScript interfaces `SpreadsheetHeaderColumn`, `TargetFieldSpec`, `SpreadsheetInspection` and `ImportApi` methods (`inspectSpreadsheetHeaders`, `previewSalesImportWithTemplate`, `commitSalesImportWithTemplate`, `deleteTemplate`).
  - Interactive Field Match panel, sample rows preview table, commit required-field guard, and template Save / Save As / Delete actions in `ImportWizardPage.tsx`.

- [ ] **Step 1: Write failing tests in `frontend/src/pages/__tests__/Phase2Pages.test.tsx`**

Keep the existing mock & ReSync test passing, update the `ImportApi` mock shape to include `vi.fn()` stubs for the new methods (while ensuring the existing ReSync test works even if `inspectSpreadsheetHeaders` returns `undefined`), and add two new tests:
1. `"renders interactive Field Match table, handles renamed/added columns, and blocks commit when required field is skipped"`: picks a file -> `inspectSpreadsheetHeaders` returns headers + missing required `customer_code` + extra `"Amortisation_cost"` -> shows `"Extra / Added Columns"` pill `"Amortisation_cost"`, Commit buttons disabled -> user selects `"Cust Ref"` for `customer_code`, clicks `"Apply & Preview"` -> calls `previewSalesImportWithTemplate`, renders sample rows, enables `"Commit Append Import"`.
2. `"allows saving a modified Field Match configuration as a new template"`: enters new template name `"Custom MEIS"`, clicks `"Save As New Template"` -> calls `ImportApi.saveTemplate` with `id: 0`, `template_name: "Custom MEIS"`, and updated mappings.

- [ ] **Step 2: Run Vitest to verify new tests fail**

Run: `npx vitest run src/pages/__tests__/Phase2Pages.test.tsx` (in `frontend/`)
Expected: FAIL on missing Field Match UI & IPC methods.

- [ ] **Step 3: Add IPC types/methods in `frontend/src/lib/ipc.ts` and implement Field Match UI in `frontend/src/pages/ImportWizardPage.tsx`**

- Add `SpreadsheetHeaderColumn`, `TargetFieldSpec`, `SpreadsheetInspection`, and the 4 `ImportApi` calls in `frontend/src/lib/ipc.ts`.
- In `frontend/src/pages/ImportWizardPage.tsx`:
  - Build a clean local Field Match state (`inspection`, `headerRowIndex`, `dataStartRowIndex`, `draftMappings` map, `newTemplateName`, `fieldMatchDirty` / active template config).
  - On file selection: inspect headers if `ImportApi.inspectSpreadsheetHeaders` resolves an inspection object, initialize `draftMappings` from `suggested_mappings`, and run `previewSalesImportWithTemplate`; if inspection resolves `undefined` (legacy mock compatibility), fall back cleanly to `previewSalesImport(picked, templateId)`.
  - Re-run inspection/preview when switching templates while a file is loaded, or when clicking `"Re-read Headers"`.
  - Render the Field Match panel with Target Field metadata, `<select>` of file columns + sample preview + `"-- Skip / Not in File --"`, match status badges, Unmapped/Extra Ignored column pills, `"Apply & Preview"`, `"Save Template"`, `"Save As New Template"`, and `"Delete"` (for `id > 2`).
  - Disable commit buttons when any required target field has an empty mapping or is not in `inspection.headers` (or `preview.valid_count === 0`).
  - Render `preview.sample_rows` in a compact verification table when non-empty.

- [ ] **Step 4: Run Vitest & TypeScript typecheck**

Run: `Set-Location d:\Sales_Monitoring_System\frontend; npm run typecheck; npm test`
Expected: `tsc --noEmit` exits 0, all Vitest suites pass.

- [ ] **Step 5: Final End-to-End Verification (including real `Sales_report.xls` check)**

1. Run full Go test suite: `go test ./backend/... -v`
2. Run a temporary verification check in Go (without leaving untracked files in repo) calling `imports.Service` (`MEIS Sales Report` template ID 2) against the user's attached `Sales_report.xls` (3,416 rows) to verify zero row parse errors, `Invno` & `prod_cust_no` mapping, row 2141 `"I2000180"` sanitization, and totals matching Tally export.
3. Run `npm run build` in `frontend/` to confirm production bundle compiles cleanly.
4. Commit frontend changes:
```bash
git add frontend/src/lib/ipc.ts frontend/src/pages/ImportWizardPage.tsx frontend/src/pages/__tests__/Phase2Pages.test.tsx
git commit -m "feat: add interactive field matching and sample preview to Import Wizard"
```
