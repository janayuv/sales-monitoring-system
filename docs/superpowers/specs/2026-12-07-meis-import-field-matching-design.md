# MEIS Sales Report Import & Interactive Field Matching Design

**Date:** 2026-12-07
**Status:** Ready for Approval

## 1. Overview & Goals
Enable direct importing of MEIS `.xls` / `.xlsx` / `.csv` sales reports into the Sales Monitoring System and add an interactive **Field Match** workflow inside the Import Wizard so users can handle future report schema changes (added, removed, or renamed columns) without code edits.

### Confirmed Domain Mappings (MEIS → System)
- `Invno` → `invoice_number` (takes precedence over ERP internal `invoice_no`)
- `IO_DATE` → `invoice_date`
- `cust_cde` → `customer_code`
- `cust_name` → `customer_name`
- `prod_cust_no` → `part_code` (takes precedence over `prod_cde`)
- `prod_name_ko` → `part_name`
- `tariff_code` → `hsn_code` (stored verbatim, e.g. `8708.99.00`, matching Tally export format)
- `io_qty` → `quantity`
- `rate_pre_unit` → `rate_pre_unit`
- `ASSESSABLE_VALUE` → `assessable_value`
- `CGST_RATE` → `cgst_rate`
- `SGST_RATE` → `sgst_rate`
- `IGST_RATE` → `igst_rate`

---

## 2. Database & Seed Changes
Add `backend/migrations/0003_meis_import_template.sql` (non-destructive, idempotent `INSERT OR IGNORE`):
- Seed template ID `2`: `('MEIS Sales Report', 'erp_sales_report', 1, 2)`.
- Seed `import_template_mappings` for `template_id = 2`:
  - Required (`is_required = 1`): `Invno → invoice_number`, `IO_DATE → invoice_date`, `cust_cde → customer_code`, `prod_cust_no → part_code`, `io_qty → quantity`, `rate_pre_unit → rate_pre_unit`.
  - Optional (`is_required = 0`): `cust_name → customer_name`, `prod_name_ko → part_name`, `tariff_code → hsn_code`, `ASSESSABLE_VALUE → assessable_value`, `CGST_RATE → cgst_rate`, `SGST_RATE → sgst_rate`, `IGST_RATE → igst_rate`.

---

## 3. Backend Design (`backend/`)

### 3.1 Domain Models (`backend/internal/domain/models/phase2_models.go`)
Add structs for header inspection and field-match metadata:
- `SpreadsheetHeaderColumn`:
  - `Index int` (`json:"index"`)
  - `Name string` (`json:"name"`)
  - `SampleValues []string` (`json:"sample_values"`)
- `TargetFieldSpec`:
  - `Key string` (`json:"key"`)
  - `Label string` (`json:"label"`)
  - `Required bool` (`json:"required"`)
  - `Description string` (`json:"description"`)
  - `DefaultAliases []string` (`json:"default_aliases"`)
- `SpreadsheetInspection`:
  - `FileName string` (`json:"file_name"`)
  - `TotalRows int` (`json:"total_rows"`)
  - `HeaderRowIndex int` (`json:"header_row_index"`)
  - `DataStartRowIndex int` (`json:"data_start_row_index"`)
  - `Headers []SpreadsheetHeaderColumn` (`json:"headers"`)
  - `TargetFields []TargetFieldSpec` (`json:"target_fields"`)
  - `SuggestedMappings []ImportTemplateMapping` (`json:"suggested_mappings"`)
  - `UnmappedColumns []string` (`json:"unmapped_columns"`)

### 3.2 Canonical Target Fields (All 17 Supported System Fields)
Global target catalog & requiredness (matching actual parser invariants):
- **Required (6):**
  1. `invoice_number` ("Invoice Number")
  2. `invoice_date` ("Invoice Date")
  3. `customer_code` ("Customer Code")
  4. `part_code` ("Part Code")
  5. `quantity` ("Quantity")
  6. `rate_pre_unit` ("Rate Per Unit")
- **Optional (11):**
  7. `customer_name` ("Customer Name" — defaults to Customer Code if skipped)
  8. `supplier_code` ("Supplier Code")
  9. `supplier_name` ("Supplier Name")
  10. `place_of_supply` ("Place of Supply")
  11. `part_name` ("Part Name / Description")
  12. `hsn_code` ("HSN / Tariff Code" — left NULL if skipped)
  13. `uom_code` ("UOM" — defaults to `NOS` if skipped)
  14. `assessable_value` ("Assessable / Taxable Value" — computed as `Qty × Rate` if skipped/zero)
  15. `cgst_rate` ("CGST %")
  16. `sgst_rate` ("SGST %")
  17. `igst_rate` ("IGST %")

### 3.3 Parser & Sanitization Improvements (`backend/internal/services/imports/service.go`)
1. **Explicit Skip Respect (`source_column = ""`):**
   - Track `skippedTargets := map[string]bool` ONLY for mappings in `tpl.Mappings` where `strings.TrimSpace(m.SourceColumn) == ""`.
   - When resolving `fieldCol`:
     1. Bind any `m` with non-empty `SourceColumn` matching a file header (case-insensitive trimmed).
     2. Run `aliasFallback` for any target NOT yet in `fieldCol` and NOT in `skippedTargets`. Thus explicit user skips stay skipped, while renamed non-empty template columns can still be rescued by aliases.
2. **Expanded Aliases:**
   - Order aliases deterministically so `invoice_number` prefers `"invno"` before `"invoice no"`, `"inv no"`, `"invoice_number"`, `"bill no"` (and does NOT match `"invoice_no"` unless explicitly mapped); `part_code` prefers `"prod_cust_no"` before `"part code"`, `"part no"`, `"item code"`, `"prod_cde"`.
   - Add MEIS & Tally-aligned aliases across all 17 fields (`io_date`, `cust_cde`, `cust_name`, `prod_name_ko`, `tariff_code`, `tariff`, `io_qty`, `rate_pre_unit`, `bas price`, `assessable_value`, `ass val`, `cgst_rate`, `sgst_rate`, `igst_rate`).
3. **Header-Level Required Column Check & Error Contract:**
   - Before iterating data rows in `parseSalesSpreadsheet`, check the 6 required target fields (`invoice_number`, `invoice_date`, `customer_code`, `part_code`, `quantity`, `rate_pre_unit`).
   - If any of those 6 target fields is missing from `fieldCol`:
     - Populate `out.Errors` with one `ImportValidationIssue{RowNumber: tpl.HeaderRowIndex, Severity: "Error", Field: target, Message: ...}` per missing required field and return `out, nil` (skipping noisy per-row missing-field errors across thousands of rows).
     - `PreviewSalesImport*` returns `*models.ImportPreview` (`ValidCount: 0`, `Errors` populated) cleanly without rejecting the IPC call so the UI shows inline errors while keeping the Field Match panel usable.
     - `CommitSalesImport*` already rejects `len(parsed.Lines) == 0` with `CodeValidation` using `parsed.Errors[0].Message`.
   - `assessable_value` remains optional at header level so `qty * rate_pre_unit` fallback and `RecoverHSNFromSpreadsheet` (e.g., files without an Assessable Value column) continue working seamlessly.
   - Any optional target field absent in the file is cleanly left empty/defaulted; any extra columns in the file not bound to a target field are ignored.
4. **Embedded Newline / Whitespace Sanitization (`sanitizeCell`):**
   - Observed in `Sales_report.xls` row 2141 (`prod_cust_no = "I2000180\r\nI2000180"`).
   - `sanitizeCell(raw string) string`: replace `\r\n` and `\r` with `\n`, split on `\n`, trim each line, drop empty lines. If all remaining segments are case-insensitively equal, collapse to the first segment (e.g., `"I2000180"`). Otherwise join segments with `" "` and collapse extra spaces. Apply uniformly inside `getCell`.
5. **Duplicate Target Mapping Guard:**
   - In `SaveTemplate` and `*WithTemplate`, reject templates that map two non-empty `SourceColumn` entries to the same `TargetField` with `CodeValidation`.

### 3.4 Service & Wails Binding Methods
Add to `imports.Service` and expose via `ImportBinding` (`backend/internal/wails/bindings/phase2_bindings.go`):
1. `InspectSpreadsheetHeaders(ctx context.Context, filePath string, headerRowIndex int, dataStartRowIndex int, templateID int64) (*models.SpreadsheetInspection, error)`:
   - Loads template (if `templateID > 0`) and reads rows via `spreadsheet.ReadRows(filePath)` (with 50 MB size check & Admin/Accountant auth).
   - Resolves `hdrRow` (defaults to template's `HeaderRowIndex` or `1` when `<= 0`) and `startRow` (defaults to `max(template.DataStartRowIndex, hdrRow+1)` when `dataStartRowIndex <= hdrRow`).
   - Extracts all non-empty header columns at `hdrRow` plus up to 3 non-empty sample values starting at `startRow`.
   - Auto-matches each of the 17 `TargetFields`:
     1. If saved mapping in `tpl.Mappings` has `SourceColumn == ""` (explicit skip), suggest `""`.
     2. If saved non-empty `SourceColumn` matches a file header (case-insensitive trimmed), suggest that exact file header.
     3. Otherwise try `TargetFieldSpec.DefaultAliases` in priority order (excluding columns already matched or lower-priority ambiguous matches).
     4. Otherwise suggest `""`.
   - Computes `UnmappedColumns` as all file header names not mapped to any target field.
2. `PreviewSalesImportWithTemplate(ctx context.Context, filePath string, tpl models.ImportTemplate) (*models.ImportPreview, error)`:
   - Validates `tpl.HeaderRowIndex >= 1`, `tpl.DataStartRowIndex > tpl.HeaderRowIndex`, and no duplicate non-empty target mappings, then runs the shared preview pipeline without modifying saved DB templates.
   - `PreviewSalesImport(ctx, filePath, templateID)` continues loading from DB and calling the same shared pipeline.
3. `CommitSalesImportWithTemplate(ctx context.Context, filePath string, tpl models.ImportTemplate, mode models.ImportMode) (*models.ImportResult, error)`:
   - Same validation + shared commit pipeline (`Append` / `ReSync`) using the provided in-memory `tpl`.
   - `CommitSalesImport(ctx, filePath, templateID, mode)` loads from DB and calls the same shared pipeline.
4. `DeleteTemplate(ctx context.Context, templateID int64) error`:
   - Requires Admin or Accountant role; rejects built-in templates (`id <= 2`) with `CodeValidation`; deletes custom template (`id > 2`) and logs `IMPORT_TEMPLATE_DELETED` to `audit_log`.

---

## 4. Frontend Design (`frontend/`)

### 4.1 API Bindings (`frontend/src/lib/ipc.ts`)
- Add TypeScript types: `SpreadsheetHeaderColumn`, `TargetFieldSpec`, `SpreadsheetInspection`.
- Add to `ImportApi`:
  - `inspectSpreadsheetHeaders(filePath: string, headerRowIndex: number, dataStartRowIndex: number, templateId: number)`
  - `previewSalesImportWithTemplate(filePath: string, tpl: ImportTemplate)`
  - `commitSalesImportWithTemplate(filePath: string, tpl: ImportTemplate, mode: "Append" | "ReSync")`
  - `deleteTemplate(templateId: number)`

### 4.2 Import Wizard UI (`frontend/src/pages/ImportWizardPage.tsx`)
1. **Backward-Compatible File Selection & Preview:**
   - Keep existing template `<select>` (now includes `ERP Standard Sales Report`, `MEIS Sales Report`, and custom templates) and `"Select Excel / CSV & Preview"` button.
   - On file selection:
     - Call `pickSalesSpreadsheet()`.
     - Call `inspectSpreadsheetHeaders?.(picked, activeTemplate.header_row_index, activeTemplate.data_start_row_index, templateId)` if available.
     - If inspection returns headers & suggested mappings, initialize the Field Match state and run `previewSalesImportWithTemplate` (falling back cleanly to `previewSalesImport` when inspection is absent in legacy mocks).
   - Changing the selected template while a file is loaded re-runs header inspection and updates the suggested field match + preview.
2. **Interactive Field Match & Template Panel:**
   - Displayed whenever a file has been inspected (or toggled via **"Configure Field Match"**):
     - Numeric inputs for **Header Row** and **Data Start Row** + **"Re-read Headers"** button (calls `inspectSpreadsheetHeaders` with edited row indices).
     - Mapping table listing all 17 **System Target Fields** (`Required` / `Optional` badge, label, description), a `<select>` of **File Columns** (`"<Header> (e.g. <sample>)"`) plus `-- Skip / Not in File --` (`""`), and live status badge (`Matched`, `Missing Required`, `Skipped`).
     - Neutral pill strip listing **Extra / Added Columns in File (Safely Ignored)** (`UnmappedColumns`).
     - Action controls:
       - **"Apply & Preview"** — runs `previewSalesImportWithTemplate` using the current edited header/start rows & mappings.
       - **"Save Template"** — updates the currently selected template via `ImportApi.saveTemplate`.
       - **"Save As New Template"** — inline template name input + button (`id: 0`) creating a new reusable template and selecting it.
       - **"Delete Template"** — visible for custom templates (`id > 2`).
3. **Commit Guard & Sample Preview:**
   - Disable `"Commit Append Import"` and `"Commit via ReSync"` if any of the 6 required target fields is unmapped/missing or `preview.valid_count === 0`.
   - When `Commit` executes while Field Match is active, use `commitSalesImportWithTemplate` if available (falling back to `commitSalesImport` when not present or unedited so existing tests pass unchanged).
   - Display `preview.sample_rows` in a compact table (`Row`, `Inv No`, `Date`, `Cust Code`, `Part Code`, `HSN`, `Qty`, `Rate`, `Taxable`, `Total`) so users can verify MEIS values before committing.

---

## 5. Verification Strategy
1. **Backend Go Tests (`backend/tests/phase2_modules_test.go`):**
   - Migration `0003` seeds `MEIS Sales Report` (ID 2).
   - `InspectSpreadsheetHeaders` detects columns & samples, suggests MEIS mappings, lists added columns in `UnmappedColumns`, and updates samples when `dataStartRowIndex` changes.
   - MEIS `.xls` / `.xlsx` import resolves `Invno` over `invoice_no`, `prod_cust_no` over `prod_cde`, preserves `tariff_code` (`8708.99.00`), collapses `"I2000180\r\nI2000180"` → `"I2000180"`, skips missing optional columns, handles extra added columns, preserves ReSync FK IDs, and verifies `DeleteTemplate` rules.
   - Run a Go verification check parsing the full uploaded `Sales_report.xls` (3,416 rows).
2. **Frontend Tests (`frontend/src/pages/__tests__/Phase2Pages.test.tsx`):**
   - Existing ReSync test passes untouched.
   - New tests cover interactive Field Match rendering, remapping a renamed column, ignoring extra columns, disabling commit when a required field is skipped, applying preview with `previewSalesImportWithTemplate`, and saving a new template.
