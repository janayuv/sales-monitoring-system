# Feature Inventory — Sales Monitoring System

This inventory catalogs every existing module and undocumented capability discovered in `janayuv/sales-monitoring-system`, across all 10 required dimensions.

---

## Module 1: Company Profile Workspace & DB Switcher

1. **Existing Functionality:** Multi-company isolation where each company (`company_code`) stores data in its own SQLCipher-encrypted file (`AppData/databases/company_<CODE>.db`). Users can switch profiles or close the active profile cleanly.
2. **User Workflow:** Launch app -> If no active session or user clicks "Switch Company" -> Enter `company_code` and database `encryption_key` -> Backend opens/creates encrypted DB and runs migrations (`v1`–`v14`) -> Main workspace loads -> Optional "Close Workspace" locks DB connection.
3. **Frontend Components:** Modal/gate in `src/App.tsx` (lines 110–140, 340–420) + `ApiService.switchCompanyProfile`, `closeActiveProfile`.
4. **Backend Commands:** `switch_company_profile`, `close_active_profile` (`src-tauri/src/commands/profile_commands.rs`).
5. **Database Tables:** All tables inside `company_<CODE>.db`; `schema_migrations`.
6. **Business Calculations:** None. Sanitizes `company_code` into uppercase alphanumeric filename (`company_<CODE>.db`).
7. **Validation Rules:** Non-empty `company_code`; rejects incorrect SQLCipher key on existing DB.
8. **Dependencies:** `DbState` (`Mutex<Option<Connection>>`), `connection.rs`, `migrate.rs`, `snapshot.rs`.
9. **Existing Tests:** Covered indirectly in `tests/command_tests.rs`, `tests/migration_tests.rs`, `tests/production_verification_tests.rs`.
10. **Expected Behavior in New App:** Login-first authentication (Argon2id) + encrypted workspace selector; SQLCipher key stored securely via Windows Credential Manager instead of `localStorage`; zero hardcoded fallback keys (`demo1234` removed).

---

## Module 2: Dashboard & Analytics

1. **Existing Functionality:** Executive KPIs (total invoices, taxable sales, total GST, grand total, verified/draft/cancelled counts), GST breakdown (CGST/SGST/IGST), monthly sales trend chart/table, GST rate slab summary, top customers ranking, top parts/items analytics, FY selector, and customizable draggable dashboard cards with col-span resizing.
2. **User Workflow:** Open Dashboard tab -> Select Date Range / Financial Year -> View KPIs, monthly bars, GST breakdown, top customers, top parts -> Drag cards or resize (`1x`/`2x`/`full` span) -> Preferences saved locally.
3. **Frontend Components:** `src/components/DashboardKpis.tsx`, `src/components/DraggableCard.tsx`, `src/App.tsx` (dashboard view & layout state).
4. **Backend Commands:** `get_dashboard_metrics`, `get_monthly_sales_summary`, `get_gst_rate_summary`, `get_top_customers`, `get_top_items`, `get_financial_years_list` (*bug: defined in `export_commands.rs` but missing from `lib.rs`*).
5. **Database Tables:** `invoices`, `invoice_items`, `customers`, `financial_years`, `summary_monthly_sales`, `summary_customer_sales`, `summary_supplier_sales`.
6. **Business Calculations:** Aggregates active invoices (excludes `Cancelled`/`Draft`); reads/recomputes rollups from `summary_*` tables; sums CGST, SGST, IGST, taxable value, and invoice value. (`DbState.dashboard_cache` exists in `state.rs`.)
7. **Validation Rules:** `YYYY-MM-DD` date filters; FY start/end date bounding.
8. **Dependencies:** `repositories/report_repo.rs`, `services/financial_period_service.rs`.
9. **Existing Tests:** Indirectly checked in `tests/production_verification_tests.rs::test_07_summary_and_reports_rollups_consistency`.
10. **Expected Behavior in New App:** Server-side Go `DashboardService` with `Recharts` interactive charts, working FY filter (`get_financial_years_list` wired), persisted user dashboard layout in DB preferences, and sub-50ms rollup queries.

---

## Module 3: Outward Registers (Invoices, Editing, Bulk Verify & Audit Trail)

1. **Existing Functionality:** High-volume invoice register with KPI cards, search (invoice no, customer, part code, part description, supplier), date/amount range filters, sorting, pagination, column visibility toggle, saved views (`tableStorage`), compact/normal/comfortable density, keyboard shortcuts, right-click context menu, bulk verify modal, invoice inspection modal, full controlled invoice editor, audit log history drawer, and CSV/Excel XML exports.
2. **User Workflow:** Open Outward Register -> Filter/search/select preset view -> Inspect invoice (`1x`/`2x`/`full` window) or click Edit -> Validate edit eligibility -> Modify header/lines with mandatory justification reason -> Save (optimistic locking on `version`) -> Or select multiple unverified rows -> Bulk Verify -> Or Delete (only Draft/Imported without CN/DN links).
3. **Frontend Components:** `OutwardRegisters/OutwardRegisterTable.tsx`, `components/{RegisterKpiCards,RegisterFilterBar,RegisterSummaryBar,InvoiceGridTable,PaginationBar,RowContextMenu,BulkActionBar,BulkVerifyConfirmModal,InvoiceEditModal,ColumnVisibilityMenu,SavedViewsMenu,TableDensityToggle}.tsx`, `hooks/*`, `services/{exportService,preferenceService}.ts`, `App.tsx` (Inspect & Audit modal).
4. **Backend Commands:** `list_invoices_paginated`, `get_invoice_details`, `update_invoice_status`, `bulk_verify_invoices`, `delete_invoice_record`, `validate_invoice_edit_eligibility`, `update_invoice_record`, `get_record_audit_logs`, `get_suppliers_list`, `get_customers_list`.
5. **Database Tables:** `invoices`, `invoice_items`, `customers`, `suppliers`, `credit_notes`, `customer_debit_note_invoice_map`, `audit_log`, `summary_*`.
6. **Business Calculations:** Line `assessable = round2(qty * rate)`; CGST/SGST/IGST per line; header totals recomputed server-side from line items on edit; rollups refreshed after mutations.
7. **Validation Rules:** Invoice No & Invoice Date strictly locked; cannot have both CGST/SGST > 0 and IGST > 0; at least 1 line item; `qty > 0`, `rate >= 0`; mandatory `edit_reason`; optimistic lock `expected_version`; cannot delete `Verified`/`Posted`/`Closed` invoices or invoices linked to non-deleted Credit Notes or non-cancelled Customer Debit Notes; cannot edit if locked/linked (`validate_invoice_edit_eligibility`).
8. **Dependencies:** `repositories/invoice_repo.rs`, `services/bulk_action_service.rs`, `commands/invoice_commands.rs`.
9. **Existing Tests:** `OutwardRegisters/hooks/__tests__/useRegisterFilters.test.ts` (5 unit specs), `tests/command_tests.rs`, `tests/audit_tests.rs`.
10. **Expected Behavior in New App:** Built with `TanStack React Table` + `React Hook Form` + `Zod`; server-side pagination/filtering in Go for >100k invoices (eliminating the `10000` fetch cap); fix `BulkActionService` customer join bug; route all Excel/CSV exports through Go backend.

---

## Module 4: Customer Master

1. **Existing Functionality:** Complete customer directory (`CustomerMasterRow`) with KPI cards (Complete, Incomplete, Needs Tally Name), filtering by category/location/match_status/approval status, inline/detail form editing (`1x`/`2x`/`full`), dynamic category creation, quick approve context action, bulk Excel/CSV customer import with downloadable `.xlsx` template, and CSV/clipboard/print exports.
2. **User Workflow:** Open Customer Master -> Search/filter by match status -> Add/Edit customer -> Optionally add inline category -> Save -> Or open Import modal -> Download template or pick Excel/CSV -> Preview inserts/updates/errors/warnings -> Confirm import.
3. **Frontend Components:** `CustomerMaster/CustomerMasterTab.tsx`, `CustomerDetailForm.tsx`, `CustomerImportPanel.tsx`, `components/{CustomerKpiCards,CustomerFilterBar}.tsx`, `hooks/*`, `metadata/*`, `Table/*`.
4. **Backend Commands:** `get_customer_master`, `get_customer_categories`, `create_customer_category`, `delete_customer_category`, `create_customer_master`, `update_customer_master`, `preview_customer_master_import`, `commit_customer_master_import`, `export_customer_master_template`.
5. **Database Tables:** `customers`, `customer_categories`, `import_batches`, `validation_exceptions`, `audit_log`.
6. **Business Calculations:** Derived `match_status` on read: `"Needs Tally name"` if `tally_name` empty; else `"Incomplete"` if any of `gstin`, `address1`, or `state_code` empty; else `"Complete"`. Non-destructive partial update on import (blank cells preserve existing DB values).
7. **Validation Rules:** `customer_code` (required, unique) and `report_name` (required); optional GSTIN format, state_code, pincode, email, `status IN ('Approved','Pending_Review')`; duplicate file SHA-256 hash detection on customer import.
8. **Dependencies:** `commands/customer_commands.rs`, `commands/customer_import_commands.rs`, `services/customer_import_service.rs`.
9. **Existing Tests:** Covered via `tests/migration_tests.rs`, `tests/command_tests.rs` (note: UI tests missing in original repo per `customer-master-design.md`).
10. **Expected Behavior in New App:** Full validation via Go domain validators + Zod schemas, state_code lookup/validation against `states` reference table, full customer revision audit history drawer, and RTL + Playwright UI test coverage.

---

## Module 5: Customer Credit Notes

1. **Existing Functionality:** Create credit notes linked to sales invoices (`auto_generate_credit_note` or `generate_credit_note_record`), controlled line-item editing (`CreditNoteEditModal`) bounded by original invoice quantities/amounts, 3-stage workflow (`Draft` -> `Review` -> `Approved`, plus Reject back to Draft), print preview with dynamic status/reprint watermarks (`CreditNotePrintView`), print event/count logging, soft deletion with typed CN-number confirmation (`CreditNoteDeleteConfirmModal`), restore from soft-delete, single CN `.xlsx`/`.pdf` export, and NIC E-Invoice JSON export (`export_credit_notes_einvoice_json`).
2. **User Workflow:** Generate CN against invoice -> Edit qty/rate within original bounds -> Submit for Review -> Approve (or Reject to Draft) -> Print (`ORIGINAL` -> `REPRINT #N`) or Export Excel/PDF/E-Invoice JSON -> Soft-delete (reverts invoice status) or Restore.
3. **Frontend Components:** `App.tsx` (CN list & action bar lines ~1400–1547), `CustomerCreditNotes/{CreditNoteEditModal,CreditNoteDeleteConfirmModal,CreditNotePrintView}.tsx`.
4. **Backend Commands:** `list_credit_notes`, `get_credit_note_details`, `generate_credit_note_record`, `update_credit_note_record`, `submit_credit_note_for_review`, `reject_credit_note_to_draft`, `approve_credit_note_record`, `export_credit_note_record`, `delete_credit_note_record`, `restore_credit_note_record`, `log_credit_note_print`, `auto_generate_credit_note`, `export_credit_notes_einvoice_json`.
5. **Database Tables:** `credit_notes`, `credit_note_items`, `invoices`, `invoice_items`, `company_profile`, `customers`, `audit_log`.
6. **Business Calculations:** Frozen header/company/customer/item snapshots stored at creation (`v9`); integer paise math `(rate * 100).round() * qty`, tax heads `round(assessable_paise * tax_rate / 100)`. Cumulative credit note tracking per invoice prevents over-crediting. Note: `CreditNoteValidator::validate_controlled_edit` has a rupee-rounding discrepancy bug (`credit_note_validator.rs:161-173`).
7. **Validation Rules:** `credit_note_number` non-empty <= 50 chars alphanumeric/`/_-`; date `YYYY-MM-DD`; mandatory `reason` <= 500 chars; remarks <= 1000 chars; optimistic lock `expected_revision_no`; editable only in `Draft`/`Review` (per service capability matrix); `qty <= original_quantity` & `total <= invoiced_line_total`; deletion requires exact CN number typed confirmation; deletion disabled/blocked after approval depending on policy (verify exact transitions in `BUSINESS_RULES.md`).
8. **Dependencies:** `services/credit_note_service.rs`, `services/credit_note_validator.rs`, `repositories/credit_note_repository.rs`, `commands/credit_note_commands.rs`.
9. **Existing Tests:** `tests/workflow_tests.rs` (7 integration tests incl. optimistic lock & property fuzz), `tests/snapshot_tests.rs`, `tests/performance_tests.rs`, `tests/audit_tests.rs`.
10. **Expected Behavior in New App:** Fix rupee-rounding validator bug so backend & frontend paise math match 100%; enforce RBAC permissions on Review/Approve/Delete/Restore; generate crisp PDF/print templates in Go/React.

---

## Module 6: Customer Debit Notes (Retrospective Price Revisions & Annexure CDN-A)

1. **Existing Functionality:** Full end-to-end retrospective price recovery system with 4 sub-tabs:
   - **8-Step Wizard:** Select customer & currency/FX -> Enter/import revised prices against customer parts catalog -> Validation check -> Select invoice period -> Review partial/excluded quantities -> Simulation board (with client-side line exclude/restore & KPI recalculation) -> Generate Debit Note & Annexure `CDN-A` with frozen snapshots + idempotency key.
   - **History:** View generated DNs, inspect Annexure mapping lines, Edit DN lines (`EditDebitNoteModal`, removing unwanted lines marks them `Cancelled` and frees quantity for future recovery), transition workflow status (`Created`/`Draft` -> `Verified` -> `Approved` -> `Posted` -> `Locked`), Cancel DN (restoring recovered qty), record payments, view print voucher (`DebitNotePrintView`).
   - **Price Master:** Manage active customer+part selling prices (`customer_price_master`) & auto-close previous effective ranges in `customer_price_history`.
   - **Reports & Analytics:** Customer-wise recovery, Part-wise differential, and Debit Note Register (currently renders raw JSON `<pre>` in `CustomerDebitNotesTab.tsx:1479`).
2. **User Workflow:** Pick Customer -> Download Excel template or enter parts (old price auto-populated from price master/invoices) -> Choose effective date range -> Run simulation -> Exclude any disputed invoice lines -> Generate DN + Annexure -> Edit lines if needed prior to Posting -> Verify/Approve/Post -> Print Voucher -> Record payment.
3. **Frontend Components:** `CustomerDebitNotes/{CustomerDebitNotesTab,EditDebitNoteModal,DebitNotePrintView}.tsx`.
4. **Backend Commands (19 commands):** `get_customer_parts`, `get_all_items`, `get_customer_price_master`, `save_customer_price_master`, `get_customer_price_history`, `create_customer_price_revision`, `get_customer_price_revisions`, `get_customer_price_revision_details`, `parse_customer_revision_excel`, `export_customer_revision_template`, `simulate_customer_debit_note_recovery`, `generate_customer_debit_note`, `list_customer_debit_notes`, `get_customer_debit_note_details`, `update_customer_debit_note_status`, `update_customer_debit_note_lines`, `cancel_customer_debit_note`, `record_customer_debit_note_payment`, `get_customer_debit_note_reports`.
5. **Database Tables (12 `v7` tables):** `customer_price_master`, `customer_price_history`, `customer_price_revisions`, `customer_price_revision_items`, `customer_revision_documents`, `customer_recovery_cases`, `customer_debit_notes`, `customer_debit_note_invoice_map`, `customer_debit_note_events`, `background_jobs`, `customer_debit_note_journal_entries`, `customer_debit_note_approvals`.
6. **Business Calculations:** Stored in `INTEGER` paise (`(val * 100.0).round() as i64`). `price_diff = new_price - old_price`; `assessable_diff = price_diff * remaining_recoverable_qty`; CGST/SGST or IGST computed from underlying invoice tax rates; double-entry journal rows created/updated (`Accounts Receivable` Dr, `Sales Price Revision` / `CGST`/`SGST`/`IGST Output` Cr); outstanding balance updated on payment.
7. **Validation Rules:** `recovered_qty` cannot exceed `original_qty - previously_recovered_qty`; cannot remove all lines on edit (must retain >= 1 line, else Cancel); cannot edit `Posted`/`Locked`/`Cancelled` DNs; idempotency key prevents duplicate DN generation; `get_customer_price_revisions` currently broken due to SQL typo (`created_date` vs `created_at`).
8. **Dependencies:** `commands/customer_revision_commands.rs` (2,443 LOC monolithic file).
9. **Existing Tests:** `tests/customer_debit_note_line_update_tests.rs` (11 integration tests), 2 unit tests in `customer_revision_commands.rs`, 3 Vitest suites (`WizardStep7Exclusion`, `EditDebitNoteModal`, `DebitNoteHistoryEditIntegration`).
10. **Expected Behavior in New App:** Decompose 2,443-line command file into clean Go `CustomerDebitNoteService` + repositories; fix `created_at` query bug; replace raw JSON `<pre>` reports tab with formatted TanStack Table + Excel/CSV/Print exports.

---

## Module 7: Legacy Supplier Price Revisions & Debit Notes

1. **Existing Functionality:** Earlier supplier-oriented price revision workflow creating `supplier_price_revisions`, simulating recovery against invoices/items, generating `debit_notes` + `debit_note_items`, listing debit notes, and approving them.
2. **User Workflow:** Open Price Revisions / Notes tabs in `App.tsx` -> Select supplier/part/old-new price/effective dates -> Preview recovery -> Generate Debit Note -> Approve.
3. **Frontend Components:** Inline sections in `src/App.tsx` (`revisions` & `notes` tabs).
4. **Backend Commands:** `create_price_revision`, `get_price_revisions`, `preview_revision_recovery`, `generate_debit_note`, `list_debit_notes`, `approve_debit_note`.
5. **Database Tables:** `supplier_price_revisions`, `debit_notes`, `debit_note_items`, `suppliers`, `items`, `invoices`, `invoice_items`.
6. **Business Calculations:** `REAL` float math for `rate_diff`, `qty_total`, `taxable_diff`, `cgst_diff`, `sgst_diff`, `igst_diff`, `total_diff`.
7. **Validation Rules:** Positive qty/date windows; duplicate prevention via status (`Draft`/`Approved`).
8. **Dependencies:** `commands/revision_commands.rs`, `repositories/note_repo.rs`.
9. **Existing Tests:** Covered minimally via `command_tests.rs`.
10. **Expected Behavior in New App:** Preserve full feature parity alongside Customer Debit Notes, refactored into Go `services/debitnotes` with decimal/paise precision (pending user confirmation whether supplier revisions are still actively used).

---

## Module 8: Part Search & Price/Sales History

1. **Existing Functionality:** Searchable part catalog (`items` joined with `hsn_master`, `suppliers`, `uoms`, `invoice_items`) showing HSN, default GST rate, invoice count, customer count, total quantity sold, total sales revenue, and last sold rate; filterable by supplier and date window; click any part to open detailed Invoice Sales History modal with KPI ribbon, inner search/date filter, and CSV export.
2. **User Workflow:** Open Part Search -> Debounced search by part code/description/HSN -> Filter by supplier & date range -> Click row or "Invoices" button -> Inspect sales history modal (up to 500 lines) -> Export CSV or jump to invoice inspect modal.
3. **Frontend Components:** `PartSearch/PartSearchTab.tsx` (1,124 lines).
4. **Backend Commands:** `search_parts`, `get_part_invoice_history`, `get_suppliers_list`.
5. **Database Tables:** `items`, `suppliers`, `hsn_master`, `uoms`, `invoice_items`, `invoices`, `customers`.
6. **Business Calculations:** Aggregates `COUNT(DISTINCT invoice_number)`, `COUNT(DISTINCT customer_id)`, `SUM(quantity)`, `SUM(total_value)`, average realized price (`total_sales_value / total_quantity_sold`), and most recent `rate_pre_unit`.
7. **Validation Rules:** Optional date bounds; history capped at 500 recent rows in modal.
8. **Dependencies:** `commands/part_commands.rs`.
9. **Existing Tests:** `tests/part_search_tests.rs` (1 integration test), `PartSearch/PartSearchTab.test.tsx` (4 unit specs).
10. **Expected Behavior in New App:** Go `PartService` with server-side pagination, price-history chart (`Recharts` from `item_price_history` + `invoice_items`), and backend CSV/Excel export.

---

## Module 9: Import Wizard & HSN Recovery Engine

1. **Existing Functionality:** Imports ERP sales report Excel/CSV files (`calamine`) using configurable column-mapping templates (`import_templates` + `import_template_mappings`). Computes SHA-256 hash to detect duplicate files and offers safe **ReSync** mode (`ReSyncConfirmModal`) vs standard **Append** mode. Also contains an unwired backend `HsnRecoveryService` that recovers null/wrong `invoice_items.hsn_code` deterministically from spreadsheets.
2. **User Workflow:** Select template (default: `ERP Standard Sales Report`, ID 1) -> Pick Excel/CSV file -> Preview valid rows, duplicate file flag, validation errors & warnings -> If duplicate file, choose "Re-Sync & Update Existing" (opens `ReSyncConfirmModal`) or cancel -> Commit transactional import.
3. **Frontend Components:** `ImportWizard/ImportWizardTab.tsx`, `ImportWizard/ReSyncConfirmModal.tsx`.
4. **Backend Commands:** `get_import_templates`, `preview_import_file`, `commit_import_batch` (plus unexposed `HsnRecoveryService` in `services/hsn_recovery_service.rs`).
5. **Database Tables:** `import_templates`, `import_template_mappings`, `import_batches`, `invoices`, `invoice_items`, `customers`, `suppliers`, `items`, `hsn_master`, `validation_exceptions`, `summary_*`, `audit_log`.
6. **Business Calculations:** SHA-256 hash of source file; row parsing supporting Excel serial dates & `DD-MM-YYYY` / `YYYY-MM-DD`; derives invoice header totals from line items; updates `summary_*` rollups; `HsnRecoveryService` uses 3-tier deterministic match: `(part_code + qty + assessable)` -> `(part_code)` -> `(qty + assessable)`.
7. **Validation Rules:** Duplicate file hash blocks Append mode; ReSync updates existing invoices/items in place **preserving `invoice_items.id`** so foreign keys (`credit_note_items`, `customer_debit_note_invoice_map`) remain intact and never deletes absent invoices; rollback on any SQL failure; max file size constant `50 MB`.
8. **Dependencies:** `services/import_service.rs`, `services/hsn_recovery_service.rs`, `commands/import_commands.rs`, `calamine`.
9. **Existing Tests:** 7 tests in `import_service.rs`, 3 in `import_commands.rs`, 3 in `hsn_recovery_service.rs`, `tests/production_verification_tests.rs` (`test_04`, `test_05`, `test_08`), `ImportWizardTab.test.tsx` (6 specs).
10. **Expected Behavior in New App:** Preserve ReSync FK preservation guarantees; expose template CRUD UI (noted in prompt) & wire `HsnRecoveryService` into UI/maintenance/import workflow; parse `.xls`/`.xlsx` securely in Go (`excelize` + legacy `.xls` reader or verified converter); add rollback by `import_batch_id` for unused Append batches.

---

## Module 10: Category Reports

1. **Existing Functionality:** 3-level hierarchical Category Sales & Revenue drill-down (`Category Summary` -> `Customer Breakdown` -> `Customer Invoices`), KPI header cards, policy banner, date/cancelled/empty-category filters, search, sorting, sticky visible totals footer, and CSV/Clipboard/Print export with standardized report metadata header.
2. **User Workflow:** Open Reports -> Category Breakdown -> Set date range & toggles -> Inspect categories -> Click category row to drill into customers -> Click customer to view invoices -> Click invoice to inspect -> Export CSV / Print.
3. **Frontend Components:** `CategoryReport/CategoryWiseReportTab.tsx`, `services/reportExportService.ts`.
4. **Backend Commands:** `get_category_report`, `get_category_customer_breakdown`.
5. **Database Tables:** `customer_categories`, `customers`, `invoices`, `audit_log` (audit insert currently broken per BUG-02).
6. **Business Calculations:** Excludes `Cancelled`/`Draft` by default (includes active statuses: `Imported`, `Verified`, `Posted`, `Credit Note Generated`, `Debit Note Generated`, `Closed`); computes `revenue_share %` and grand totals; `ReportQueryBuilder` safe parameterized clauses; execution time & `ReportMetadata` envelope.
7. **Validation Rules:** Date format validation (`YYYY-MM-DD`); Level 3 currently pulls `listInvoices(..., 1000)` and filters client-side (*gap*).
8. **Dependencies:** `reports/category/*`, `reports/query_builder.rs`, `reports/common.rs`.
9. **Existing Tests:** `reports/category/tests.rs` (2 tests).
10. **Expected Behavior in New App:** Fix `audit_log` column bug; move Level 3 invoice drill-down to server-side Go query with pagination; support Excel export alongside CSV/Clipboard/Print.

---

## Module 11: HSN Reports

1. **Existing Functionality:** 3-level HSN/SAC Compliance drill-down (`HSN Summary` -> `Item Breakdown` -> `Invoice Line Breakdown`) aligned with **GSTR-1 Table 12**, 5 KPI cards, `hsn_code` + `description` lookup, unassigned-HSN tracking, search/date/cancelled/empty filters, CSV/Clipboard/Print exports, plus dedicated **GSTR-1 Table 12 CSV** export with UQC normalization (`PCS-PIECES`, `NOS-NUMBERS`, `KGS-KILOGRAMS`, etc.).
2. **User Workflow:** Open Reports -> HSN Summary -> Review HSN turnover & CGST/SGST/IGST liability -> Click HSN row to inspect parts (preserving same `part_code` billed under multiple HSNs!) -> Click part to view invoice line details -> Export Standard CSV or GSTR-1 Table 12 CSV.
3. **Frontend Components:** `HsnReport/HsnWiseReportTab.tsx`, `services/reportExportService.ts`.
4. **Backend Commands:** `get_hsn_report`, `get_hsn_item_breakdown`, `get_hsn_invoice_breakdown`.
5. **Database Tables:** `invoice_items`, `invoices`, `items`, `hsn_master`, `uoms`, `customers`.
6. **Business Calculations:** Uses transaction-level `COALESCE(NULLIF(TRIM(ii.hsn_code), ''), NULLIF(TRIM(i.hsn_code), ''), 'UNASSIGNED')` (migration `v14`), separating a single `part_code` sold under different HSN codes cleanly; computes CGST, SGST, IGST, Total Tax, Gross Total, Avg Unit Rate, Revenue Share %.
7. **Validation Rules:** Exclude Draft/Cancelled unless toggled; GSTR-1 Table 12 maps UOMs to GST portal UQC codes.
8. **Dependencies:** `reports/hsn/*`, `reports/query_builder.rs`.
9. **Existing Tests:** `reports/hsn/tests.rs` (9 tests), `HsnWiseReportTab.test.tsx` (7 specs).
10. **Expected Behavior in New App:** Full 1:1 parity in Go `HsnReportService`, fixing the `audit_log` insert bug and adding native `.xlsx` / `.pdf` exports.

---

## Module 12: E-Invoice (IRP) Audit Workstation

1. **Existing Functionality:** Compares ERP books against NIC IRP E-Invoice JSON/CSV registers under CGST Rule 48(4). Validates 64-character hex IRN hashes, detects missing IRNs in books, ungenerated IRP e-invoices (`PENDING_IRN_GENERATION`), IRP-only invoices, cancellation conflicts, taxable/GST discrepancies, and duplicates. Includes demo dataset generator, tolerance setting (default ₹1.00), discrepancy inspection modal with auditor notes, CSV workpaper export, and printable compliance certificate.
2. **User Workflow:** Open E-Invoice Audit -> Use Live Books or import Books CSV/JSON -> Import IRP E-Invoice JSON/CSV (or load Sample Set) -> Adjust tolerance -> Filter by discrepancy status -> Inspect rows & add auditor notes -> Export CSV workpaper or Print Compliance Certificate.
3. **Frontend Components:** `EInvoiceAudit/{EInvoiceAuditTab,EInvoiceAuditKpis,EInvoiceAuditTable,EInvoiceImportPanel,EInvoiceDiscrepancyModal,EInvoicePrintReportModal}.tsx`, `services/einvoiceAuditService.ts`.
4. **Backend Commands:** **None** (100% frontend TypeScript; pulls books via `list_invoices_paginated` with limit `10000`).
5. **Database Tables:** **None** (state held in memory only; certificate modal hardcodes GSTIN `"33AAAAA0000A1Z5"` instead of reading `company_profile`!).
6. **Business Calculations:** Document number normalization; 64-char hex IRN regex; difference calculation `(books - irp)` vs tolerance; penalty exposure risk estimation.
7. **Validation Rules:** Tolerance >= 0; GST head mismatch check; cancellation conflict check.
8. **Dependencies:** `types/einvoiceAuditTypes.ts`, `ApiService.listInvoices`, `@tauri-apps/plugin-fs` / Browser `Blob`.
9. **Existing Tests:** `src/test/einvoiceAuditService.test.ts` (8 unit specs).
10. **Expected Behavior in New App:** Move reconciliation engine and IRP parser into Go `services/audits`; persist audit sessions, exceptions, and auditor notes in SQLite; read actual `company_profile.gstin` & load **all** invoices (no 10k truncation).

---

## Module 13: GSTR-1 Audit Workstation

1. **Existing Functionality:** Reconciles ERP outward register against official GSTR-1 portal JSON (`b2b`, `b2cl`, `cdnr`, etc.) or CSV exports. Flags Matched, Value Mismatch, GST Head Mismatch (IGST vs CGST+SGST), Books Only, GSTR-1 Only, Cancelled Mismatch, and Duplicates; quantifies unfiled tax liability and excess portal liability risk.
2. **User Workflow:** Open GSTR-1 Audit -> Toggle Live ERP Books or upload external books -> Upload GSTR-1 JSON/CSV -> Inspect KPIs and reconciliation table -> Drill into discrepancy modal -> Add auditor notes -> Export workpaper CSV or Print certificate.
3. **Frontend Components:** `Gstr1Audit/{Gstr1AuditTab,Gstr1AuditKpis,Gstr1AuditTable,Gstr1ImportPanel,Gstr1DiscrepancyModal,Gstr1PrintReportModal}.tsx`, `services/gstr1AuditService.ts`.
4. **Backend Commands:** **None** (100% frontend; fetches books via `list_invoices_paginated` limit `10000`).
5. **Database Tables:** **None** (hardcodes GSTIN `"33AAAAA0000A1Z5"` in `Gstr1AuditTab.tsx:228`).
6. **Business Calculations:** Invoice number normalization; tolerance variance check (default ±₹1.00); unfiled vs excess tax liability summation.
7. **Validation Rules:** Structural parsing of GST portal B2B/CDNR sections; head consistency check (`IGST > 0` vs `CGST+SGST > 0`).
8. **Dependencies:** `types/gstr1AuditTypes.ts`.
9. **Existing Tests:** `src/test/gstr1AuditService.test.ts` (7 unit specs).
10. **Expected Behavior in New App:** Implement Go GSTR-1 parser & reconciliation engine with DB persistence, dynamic company GSTIN, and Excel/CSV/PDF exports.

---

## Module 14: Professional Statutory & Management Audit Workstation

1. **Existing Functionality:** Automated substantive Chartered Accountant (CA) audit checks on ERP vouchers:
   - Sequential invoice numbering gap detection
   - Duplicate invoice numbers
   - Chronological date inversions
   - GSTIN structure & check-digit validation
   - Place of Supply vs GST head compliance
   - Abnormal GST rate detection
   - Threshold bunching just below ₹50,000 (e-way bill / PAN threshold)
   - Benford's Law first-digit MAD (Mean Absolute Deviation) conformity score
   - Supports sampling modes (`100%`, `Materiality >= ₹1,00,000`, `High Risk Only`), statutory procedures checklist, workpaper status (`Open`, `Reviewed`, `Resolved`, `Waived`), Form 3CD CSV workpapers, and Independent CA Tax Audit Certificate print modal.
2. **User Workflow:** Open Professional Audit -> Choose Live ERP or Demo Dataset & Sampling method -> Run Statutory Audit -> Review Compliance Score & Audit Opinion (`CLEAN` / qualified) -> Filter checklist & findings -> Update workpaper status & notes -> Export CSV / Print Certificate.
3. **Frontend Components:** `ProfessionalAudit/{ProfessionalAuditTab,ProfessionalAuditKpis,ProfessionalAuditChecklist,ProfessionalAuditFindingsTable,ProfessionalAuditFindingDetailModal,ProfessionalAuditReportModal}.tsx`, `services/professionalAuditService.ts`.
4. **Backend Commands:** **None** (100% frontend; `ProfessionalAuditTab.tsx:101,297` hardcodes `"33AAAAA0000A1Z5"`).
5. **Database Tables:** **None** (findings & workpaper sign-offs lost when tab unmounts).
6. **Business Calculations:** Benford's Law expected frequencies `log10(1 + 1/d)` vs observed first-digit distribution & MAD index; compliance score deduction & CA opinion threshold.
7. **Validation Rules:** Sampling threshold filters; GSTIN modulus-36 checksum validation.
8. **Dependencies:** `types/professionalAuditTypes.ts`.
9. **Existing Tests:** `src/test/professionalAuditService.test.ts` (7 unit specs).
10. **Expected Behavior in New App:** Migrate statistical & statutory rules into Go `services/audits`; persist audit runs, checklists, findings, and sign-off history in DB with user/timestamp audit trail; use real company profile GSTIN.

---

## Module 15: Company Settings & Profile Configuration

1. **Existing Functionality:** Stores single-row company profile (`company_name`, `legal_name`, `gstin`, `pan`, `address1`, `address2`, `location`, `pincode`, `state_code`, `phone`, `email`, `logo`), Tally export register settings, draggable/resizable settings cards, DB maintenance actions, and updater card.
2. **User Workflow:** Open Company Settings -> Edit profile fields -> Pick logo image (`png`/`jpg`/`svg`, `<= 512 KB`) -> Preview & Save -> Profile stored as row `id=1` with base64 data URL.
3. **Frontend Components:** `CompanySettings/CompanyProfileForm.tsx`, `App.tsx` (settings grid), `ThemeToggle.tsx`, `DraggableCard.tsx`.
4. **Backend Commands:** `get_company_profile`, `save_company_profile`, `read_logo_as_data_url`.
5. **Database Tables:** `company_profile` (`CHECK (id = 1)`), `app_settings`.
6. **Business Calculations:** None (size check 512 KB on frontend, 2 MB limit in `read_logo_as_data_url`).
7. **Validation Rules:** When non-empty: GSTIN 15 chars, PAN 10 chars, Pincode 6 digits, State Code 2 digits, Email contains `@`. All fields optional; blanks normalized to `NULL`.
8. **Dependencies:** `commands/company_commands.rs`.
9. **Existing Tests:** Covered in `company_commands.rs` / design spec tests (confirm exact unit test presence during Phase 1).
10. **Expected Behavior in New App:** Wire saved `company_profile` into **all** exports, Tally vouchers, printed CNs/DNs, and Audit Certificates; validate image MIME/magic bytes safely on backend.

---

## Module 16: Centralized Reporting & Exports (Tally, Excel, CSV, PDF)

1. **Existing Functionality:**
   - **Backend (`export_commands.rs` + `export_service.rs`):** `query_tally_export_rows`, `export_tally_excel` (Sales Register sheet + Tally JSON Import sheet), `export_standard_excel`, `export_csv`, `export_pdf` (`printpdf` A4 landscape with header/totals/pagination), `export_credit_note_record` (single CN Excel/PDF), `export_credit_notes_einvoice_json` (NIC B2B/CRN array).
   - **Frontend (`reportExportService.ts`, `TableExportService.ts`, `excelUtils.ts`):** Client-side CSV (with UTF-8 BOM), Clipboard TSV, SpreadsheetML XML (`Blob`), and `window.open` + `document.write` HTML print.
2. **User Workflow:** Open Reports -> Tally & Data Exporter -> Filter FY, dates, customer, voucher prefix (`37`), register code, split multi-rate option -> Preview grid -> Export Tally Excel / Standard Excel / CSV / PDF / E-Invoice JSON.
3. **Frontend Components:** `App.tsx` (Reports > Export tab), `services/reportExportService.ts`, `Table/services/tableExportService.ts`, `OutwardRegisters/services/exportService.ts`, `OutwardRegisters/utils/excelUtils.ts`.
4. **Backend Commands:** `query_tally_export_rows`, `export_tally_excel`, `export_standard_excel`, `export_csv`, `export_pdf`, `export_credit_notes_einvoice_json`.
5. **Database Tables:** `invoices`, `invoice_items`, `customers`, `hsn_master`, `uoms`, `credit_notes`, `credit_note_items`, `financial_years`.
6. **Business Calculations:** Tally ledger mapping (`Sales @ 18%`, `CGST Output @ 9%`, `SGST Output @ 9%`, `IGST Output @ 18%`, `Round Off` = `grand_total - sum_components`), GSTIN `"URP"` fallback if missing, HSN numeric cleaning (`4–8` digits), 2-digit state code padding. **Contradiction noted:** `TallyExcelExporter::split_multi_rate` merges rows per `inv_no` instead of splitting suffixes (`BUG-07`).
7. **Validation Rules:** Status exclusions; path validation currently missing on `output_path` parameters (`SEC-05`).
8. **Dependencies:** `rust_xlsxwriter`, `printpdf`, `@tauri-apps/plugin-dialog` / `fs`.
9. **Existing Tests:** 5 tests in `export_service.rs`, 4 tests in `export_commands.rs`.
10. **Expected Behavior in New App:** Unify all Excel (`excelize`), CSV, and PDF exports cleanly inside Go `services/exports`, resolve the `split_multi_rate` spec ambiguity, eliminate `document.write` & unescaped XML `Blob` hacks, and embed `company_profile` headers.

---

## Module 17: Application Maintenance, Diagnostics & Self-Updater

1. **Existing Functionality:**
   - **Maintenance:** DB integrity (`PRAGMA integrity_check` + `foreign_key_check`), optimization (`VACUUM` + `ANALYZE`), last-backup status (`BACKUP_INTERVAL_DAYS = 7`), app settings KV (`app_settings`), diagnostics info (OS, WebView2, log/data dirs), and `create_db_backup` (**currently stubbed!**).
   - **Updater:** 11-state finite state machine (`Idle` -> `Checking` -> `UpdateAvailable` -> `Downloading` -> `Downloaded` -> `Installing` -> `Installed` -> `RestartRequired` / `Cancelled` / `Failed`), channels (`Production`, `Preview`, `Internal`), schedules (`startup`, `daily`, `weekly`, `manual`), skip version, exponential backoff retries, release notes cache (GitHub API), progress bar (speed/ETA), structured log rotation (`update.log`, 5 MB x 5), and Ed25519 signature check via `tauri-plugin-updater`.
2. **User Workflow:** Maintenance card -> Check Integrity / Vacuum / Instant Backup; About Dialog & Diagnostics Panel -> Inspect build constants & updater metrics -> Check/Download/Install/Relaunch updates.
3. **Frontend Components:** `App.tsx` (Maintenance cards), `components/updater/{AboutDialog,DiagnosticsPanel,ProgressBar,ReleaseNotes,UpdateCard,UpdateDialog}.tsx`, `context/UpdaterContext.tsx`, `hooks/useUpdater.ts`.
4. **Backend Commands:** `check_db_integrity`, `vacuum_database`, `create_db_backup`, `get_backup_status`, `get_app_setting`, `set_app_setting`, `get_build_constants`, `get_updater_endpoints`, `get_diagnostics_info`, `check_for_updates_custom`, `install_pending_update_custom`.
5. **Database Tables:** `app_settings`, `application_logs`.
6. **Business Calculations:** Days since last backup vs 7-day threshold; SemVer comparison (`src/utils/semver.ts`); download speed & ETA.
7. **Validation Rules:** Updater state machine transitions (`isValidTransition`); Ed25519 signature verification before running installer.
8. **Dependencies:** `commands/maintenance_commands.rs`, `services/maintenance_service.rs`, `services/updater/*`, `state/updaterStateMachine.ts`, `logging/updateLogger.ts`.
9. **Existing Tests:** 3 unit tests in `maintenance_service.rs`, `command_tests.rs`, `snapshot.rs` (5 tests), `backup_restore_tests.rs` (1 test), and 5 Vitest suites covering `UpdaterService`, `updaterStateMachine`, `UpdateLogger`, `UpdateDialog`, and `DiagnosticsPanel`.
10. **Expected Behavior in New App:** Replace stubbed `create_db_backup` with real **AES-256-GCM encrypted backup + verified restore**; replace `tauri-plugin-updater` with signed Go updater verifying Authenticode/Ed25519 signatures + SHA-256 checksums before executing MSI/EXE installer; fix `release.yml` manifest mismatch.
