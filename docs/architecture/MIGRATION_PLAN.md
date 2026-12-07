# Migration Plan — Sales Monitoring System Next

**Source:** `janayuv/sales-monitoring-system` (v1.8.0 — Tauri v2 / Rust / React 19 / SQLCipher)  
**Target:** **Wails 3 (`v3.1.0` pinned exact) + Go (`>= 1.26`) + React 19 + TypeScript (Strict) + SQLCipher SQLite**

---

## 1. Confirmed Architectural Decisions & Scope Adjustments (2026-12-07)

- **Clean Fresh Schema (No Legacy `.db` In-Place Migration):** Start fresh with clean SQLCipher 4 databases using unified integer minor-unit (`int64` paise) precision across all tables (invoices, credit notes, customer debit notes, rollups).
- **Tally `split_multi_rate` Mode:** Explicitly support both modes (`Single Row Merge` and `Split Suffixes 372076 / 372076A`) in UI & Go exporter.
- **Deferred Modules (Added Later):** Legacy Supplier Price Revisions (`supplier_price_revisions`/`debit_notes`), SQLite persistence for GSTR-1/E-Invoice/Professional Audit findings, and duplicate-part ReSync disambiguation are deferred to a later iteration after core parity.
- **New Feature Added:** **Google Drive Encrypted Backup** — native desktop OAuth 2.0 (PKCE + loopback listener with strict one-time state), refresh tokens stored exclusively in **Windows Credential Manager**, and client-side **AES-256-GCM** encrypted `.smsbak` upload/list/restore.
- **Toolchain Upgrade:** Upgrade local Go (`1.25.0`) to **Go 1.26+**, pin Wails at **`v3.1.0`**.

---

## 2. Prerequisites & Toolchain Verification

| Component | Current Workstation | Required Spec | Phase 1 Gate Action |
|---|---|---|---|
| Wails CLI | `wails3 v3.1.0` installed | Exact stable pinned Wails 3 | Pin `github.com/wailsapp/wails/v3 v3.1.0` in `go.mod` |
| Go SDK | `go1.25.0 windows/amd64` | **Go 1.26 or newer** compatible with Wails 3 | **Upgrade local Go to `1.26.x`** before initializing `backend/go.mod` |
| C Compiler (CGO) | MinGW-W64 GCC `13.2.0` (`C:\Strawberry\c\bin\gcc.exe`) | Windows CGO toolchain for SQLCipher | Verify `CGO_ENABLED=1` build with `mutecomm/go-sqlcipher/v4` |
| Node.js / npm | `v22.14.0` / `11.15.0` | LTS Node 22+ | Ready |

---

## 2. Target Go & Frontend Architecture

### 2.1 Go Backend Directory Structure (`backend/`)

```text
backend/
  cmd/
    desktop/
      main.go                 # Entrypoint: initializes config, logger, Wails app & bindings
  internal/
    app/                      # Application container wiring lifecycle, DB, services
    config/                   # App constants (tolerances, limits, paths, build ldflags)
    platform/                 # Windows Credential Manager, ACLs, OS dialogs, WebView2 checks
    security/                 # Argon2id KDF, AES-256-GCM backup crypto, Ed25519 verify
    auth/                     # User auth, RBAC policy, in-memory Session context
    database/
      connection/             # SQLCipher connection manager (PRAGMAs, foreign_keys=ON, WAL)
      migrations/             # Embedded versioned SQL migrations + SHA-256 + pre-mig backup
      backup/                 # Encrypted backup & verified restore (.smsbak AES-256-GCM)
      integrity/              # integrity_check, foreign_key_check, VACUUM, ANALYZE
    domain/
      models/                 # Clean domain structs & DTOs (fixed-point int64 paise)
      errors/                 # Typed AppError {Code, Message, Details}
      validation/             # GSTIN/PAN/HSN/State/Date/Invoice/CN/DN domain validators
    services/
      dashboard/              # KPIs, monthly/GST/top-customer/top-item summaries
      invoices/               # Paginated register, details, controlled edit, bulk verify, delete
      customers/              # Customer master CRUD, categories, Excel import/template
      suppliers/              # Supplier master queries
      parts/                  # Part catalog search, price history, invoice history
      creditnotes/            # CN creation, controlled edit, review/approve/reject, print, soft delete
      debitnotes/             # Customer DN 8-step simulation/CDN-A/edit/cancel/payment (Legacy Supplier DN deferred)
      imports/                # Template CRUD, ERP Excel preview/append/ReSync + HsnRecoveryService
      exports/                # Unified Excel (excelize), CSV, PDF (fpdf/maroto), Tally, E-Invoice JSON
      reports/                # Category 3-level & HSN 3-level/GSTR-1 Table 12 reports
      audits/                 # Audit services (client/stateless parity first; DB persistence deferred)
      company/                # Company profile singleton + validated logo storage
      maintenance/            # Diagnostics, local AES-256-GCM & Google Drive OAuth backups, app settings
      updater/                # GitHub release channel check, signature/checksum verify, install trigger
    repositories/
      invoices/               # SQL + query builder for invoices, items, rollups
      customers/              # SQL for customers & categories
      suppliers/              # SQL for suppliers
      parts/                  # SQL for items, hsn_master, uoms, item_price_history
      reports/                # Parameterized ReportQueryBuilder & category/hsn/dashboard SQL
      audits/                 # audit_log + persisted GSTR-1/E-Invoice/CA audit tables
      creditnotes/            # SQL for credit_notes & credit_note_items
      debitnotes/             # SQL for customer_price_* & customer_debit_note_* + legacy debit_notes
      auth/                   # SQL for users, roles
    wails/
      bindings/               # Thin Wails 3 Service structs delegating to internal/services/*
      lifecycle/              # Window events, clean DB shutdown, checkpointing
  migrations/                 # Numbered SQL files embedded via //go:embed
  tests/                      # Integration, migration parity, race, fuzz & performance suites
```

### 2.2 Frontend Architecture (`frontend/src/`)
Migrate React 19 UI from monolithic `App.tsx` (2,959 lines) to modular route-based pages:
- **Routing (`react-router`):** `/login`, `/workspace`, `/dashboard`, `/invoices`, `/customers`, `/credit-notes`, `/debit-notes`, `/parts`, `/import`, `/reports/{export,category,hsn,monthly}`, `/audit/{einvoice,gstr1,professional}`, `/settings`, `/diagnostics`.
- **Forms & Validation:** `react-hook-form` + `@hookform/resolvers/zod` + `zod` schemas mirroring Go `domain/validation`.
- **Data Grids:** Replace custom grid & table engines with unified **`@tanstack/react-table`** wrappers preserving column visibility, density, saved views, sorting, pagination, and bulk multi-select.
- **UI & Charts:** `shadcn/ui` + `Radix UI` dialogs/menus/selects + `Tailwind CSS 4` + `Lucide React` + `Recharts` (Monthly trend, Category/HSN share, Benford distribution) + `Sonner` (replacing all `alert()` / `prompt()` calls).
- **Wails Bindings:** Auto-generated TypeScript bindings via `wails3 generate bindings` replacing manual `ApiService` `invoke()` strings.

---

## 3. Complete Command-to-Service Mapping

All 56 active Tauri commands (+1 missing command `get_financial_years_list` + client-side audit/export modules + new auth/HSN recovery capabilities) map cleanly to thin Wails 3 binding services:

| Original Command / Service | Original File | Target Go Service (`backend/internal/services/...`) | Target Wails Binding Struct |
|---|---|---|---|
| `switch_company_profile`, `close_active_profile` | `profile_commands.rs` | `auth.AuthService` + `app.WorkspaceService` | `WorkspaceBinding` |
| *(NEW)* Login / User / Role / Password management | *(Absent in original)* | `auth.AuthService` | `AuthBinding` |
| `get_import_templates`, `preview_import_file`, `commit_import_batch` | `import_commands.rs` | `imports.ImportService` | `ImportBinding` |
| *(NEW)* Template CRUD & `HsnRecoveryService` | `hsn_recovery_service.rs` | `imports.HsnRecoveryService`, `imports.TemplateService` | `ImportBinding` |
| `list_invoices_paginated`, `get_invoice_details`, `update_invoice_status`, `bulk_verify_invoices`, `delete_invoice_record`, `validate_invoice_edit_eligibility`, `update_invoice_record`, `get_record_audit_logs` | `invoice_commands.rs`, `bulk_action_service.rs` | `invoices.InvoiceService` | `InvoiceBinding` |
| `get_suppliers_list` | `invoice_commands.rs` | `suppliers.SupplierService` | `SupplierBinding` |
| `get_customers_list`, `get_customer_master`, `get_customer_categories`, `create_customer_category`, `delete_customer_category`, `create_customer_master`, `update_customer_master` | `invoice_commands.rs`, `customer_commands.rs` | `customers.CustomerService` | `CustomerBinding` |
| `preview_customer_master_import`, `commit_customer_master_import`, `export_customer_master_template` | `customer_import_commands.rs` | `customers.CustomerImportService` | `CustomerBinding` |
| `list_credit_notes`, `get_credit_note_details`, `generate_credit_note_record`, `auto_generate_credit_note`, `update_credit_note_record`, `submit_credit_note_for_review`, `reject_credit_note_to_draft`, `approve_credit_note_record`, `export_credit_note_record`, `delete_credit_note_record`, `restore_credit_note_record`, `log_credit_note_print` | `credit_note_commands.rs`, `revision_commands.rs`, `credit_note_service.rs` | `creditnotes.CreditNoteService` | `CreditNoteBinding` |
| `create_price_revision`, `get_price_revisions`, `preview_revision_recovery`, `generate_debit_note`, `list_debit_notes`, `approve_debit_note` | `revision_commands.rs` | `debitnotes.SupplierDebitNoteService` | `DebitNoteBinding` |
| `get_customer_parts`, `get_all_items`, `get_customer_price_master`, `save_customer_price_master`, `get_customer_price_history`, `create_customer_price_revision`, `get_customer_price_revisions`, `get_customer_price_revision_details`, `parse_customer_revision_excel`, `export_customer_revision_template`, `simulate_customer_debit_note_recovery`, `generate_customer_debit_note`, `list_customer_debit_notes`, `get_customer_debit_note_details`, `update_customer_debit_note_status`, `update_customer_debit_note_lines`, `cancel_customer_debit_note`, `record_customer_debit_note_payment`, `get_customer_debit_note_reports` | `customer_revision_commands.rs` | `debitnotes.CustomerDebitNoteService`, `debitnotes.PriceMasterService` | `CustomerDebitNoteBinding` |
| `search_parts`, `get_part_invoice_history` | `part_commands.rs` | `parts.PartService` | `PartBinding` |
| `get_dashboard_metrics`, `get_monthly_sales_summary`, `get_gst_rate_summary`, `get_top_customers`, `get_top_items`, `get_financial_years_list` | `export_commands.rs` | `dashboard.DashboardService` | `DashboardBinding` |
| `get_category_report`, `get_category_customer_breakdown` | `export_commands.rs`, `reports/category/*` | `reports.CategoryReportService` | `ReportBinding` |
| `get_hsn_report`, `get_hsn_item_breakdown`, `get_hsn_invoice_breakdown` | `export_commands.rs`, `reports/hsn/*` | `reports.HsnReportService` | `ReportBinding` |
| `query_tally_export_rows`, `export_tally_excel`, `export_standard_excel`, `export_csv`, `export_pdf`, `export_credit_notes_einvoice_json` | `export_commands.rs`, `export_service.rs` | `exports.ExportService` | `ExportBinding` |
| *(Client TS)* `EInvoiceAuditService`, `Gstr1AuditService`, `ProfessionalAuditService` | `src/services/*AuditService.ts` | `audits.EInvoiceAuditService`, `audits.Gstr1AuditService`, `audits.StatutoryAuditService` | `AuditBinding` |
| `get_company_profile`, `save_company_profile`, `read_logo_as_data_url` | `company_commands.rs` | `company.CompanyService` | `CompanyBinding` |
| `check_db_integrity`, `vacuum_database`, `create_db_backup`, `get_backup_status`, *(NEW)* `restore_db_backup`, *(NEW)* `gdrive_connect`, `gdrive_backup_now`, `gdrive_list_backups`, `gdrive_restore_backup`, `gdrive_disconnect`, `get_app_setting`, `set_app_setting`, `get_build_constants`, `get_updater_endpoints`, `get_diagnostics_info`, `check_for_updates_custom`, `install_pending_update_custom` | `maintenance_commands.rs`, `maintenance_service.rs` | `maintenance.MaintenanceService`, `database/backup.BackupService`, `maintenance.GDriveBackupService`, `updater.UpdaterService` | `MaintenanceBinding`, `UpdaterBinding` |

---

## 4. Phased Implementation Roadmap

### Phase 1: Foundation, SQLCipher Driver Proof & Security Core
- Upgrade Go to `1.26+`; initialize Wails `v3.1.0` workspace (`backend/` + `frontend/`).
- **Driver PoC:** Compile `github.com/mutecomm/go-sqlcipher/v4` with MinGW-W64 `13.2.0` (`CGO_ENABLED=1`); verify WAL mode, `PRAGMA foreign_keys = ON`, SQLCipher 4 compatibility with existing v14 DBs, and non-fallback failure behavior.
- Implement `internal/database/{connection,migrations,backup,integrity}` (v1..v14 clean parity + v15 auth/audit tables + AES-256-GCM `.smsbak` backup/restore).
- Implement `internal/security` (Argon2id, Windows Credential Manager/DPAPI) & `internal/auth` (Session + RBAC).
- Scaffold React 19 + Vite + Tailwind CSS 4 + shadcn/ui + React Router + Sonner shell with Login & Workspace Picker.

### Phase 2: Masters, Imports & Outward Registers
- Implement `company`, `suppliers`, `customers` (+ template & non-destructive Excel import), `parts` (+ price & invoice history), `imports` (+ SHA-256 dedup, FK-preserving ReSync, `HsnRecoveryService`), and `invoices` (server-side pagination, controlled edit with optimistic lock, Bulk Verify fixing `BUG-03`, deletion guards, `audit_log` repair).
- Migrate Outward Register, Customer Master, Part Search, Import Wizard, and Company Settings UI to TanStack Table + React Hook Form + Zod.

### Phase 3: Credit Notes & Debit Notes (Financial Core)
- Implement `creditnotes` in strict integer paise (fixing `BUG-08` rupee-rounding discrepancy), frozen 17-field snapshots, workflow transitions (`Draft -> Review -> Approved`), soft-delete/restore, print logging, and E-Invoice JSON export.
- Implement `debitnotes` decomposing the 2,443-line command module: Customer Price Master/History, 8-step Price Revision simulation, Annexure `CDN-A` generation, line exclusion/cancellation, double-entry journal posting, payment tracking, fixed `created_at` query (`BUG-04`), and Legacy Supplier Debit Notes.

### Phase 4: Dashboard, Reports, Exports & Statutory Audit Workstations
- Implement `dashboard` (`Recharts` KPIs, monthly/GST/customer/item analytics, FY switcher fixing `BUG-05`).
- Implement `reports` (Category 3-level & HSN 3-level drill-down with `audit_log` fix `BUG-02` + GSTR-1 Table 12 UQC mapping).
- Implement unified Go `exports` (`excelize` Tally/Standard `.xlsx`, CSV, pure Go PDF, printable React views with real `company_profile` data).
- Port `EInvoiceAudit`, `Gstr1Audit`, and `ProfessionalAudit` engines to Go `services/audits` with database persistence and real `company_profile.gstin`.

### Phase 5: Maintenance, Signed Updater, Hardening & Windows Installer
- Implement real DB integrity, optimize/vacuum, backup scheduler/status, diagnostics panel, and signed GitHub Release updater (`UpdaterService` + 11-state React state machine).
- Configure strict WebView2 CSP, release builds without DevTools, GitHub Actions Windows CI + signed MSI/EXE installer workflow.
- Run full Go (`-race`), Vitest/RTL, Playwright E2E, scale benchmarks, and Windows installer tests.

---

## 5. Module Acceptance Criteria (Definition of Done)

1. **Workspace & Auth:** Login requires Argon2id verification; wrong DB passphrase fails explicitly without SQLite fallback; DB keys never touch `localStorage` or code.
2. **Dashboard:** Matches exact historical totals for sample DB across active FY; renders `Recharts` visualizations; loads 10k invoices summary `< 200ms`.
3. **Outward Registers:** Server-side filtering/sorting/pagination handles `>= 50k` rows `< 500ms`; Bulk Verify handles `1,000+` filtered rows accurately (fixing `BUG-03`); controlled edit rejects stale `version` and logs diffs in `audit_log`.
4. **Customer Master:** `match_status` calculation matches 100%; bulk Excel import keeps existing columns intact on blank cells; category create/delete updates live.
5. **Credit Notes:** All calculations use exact paise rounding (matching frontend + backend within `0` paise); workflow blocks unauthorized transitions via backend RBAC; print count increments reliably; frozen snapshots survive master edits.
6. **Customer & Supplier Debit Notes:** 8-step wizard allocates only `remaining_qty`; line removal marks `Cancelled`, releases quantity, and recomputes tax & journal entries atomically; Reports sub-tab renders structured tables & exports (no raw JSON).
7. **Import Wizard & HSN Recovery:** Duplicate SHA-256 blocks Append and triggers ReSync; ReSync preserves all `invoice_items.id` FKs and retains absent invoices; `HsnRecoveryService` runs deterministically without `8708` fallbacks.
8. **Category & HSN Reports:** Level 1/2/3 drill-downs match SQL baseline totals; single `part_code` under multiple HSNs splits accurately; GSTR-1 Table 12 CSV validates against GST UQC codes.
9. **Audits (E-Invoice / GSTR-1 / Professional):** Processes full invoice dataset (no `10,000` ceiling); persists findings & auditor sign-offs in DB; audit certificates embed dynamic company GSTIN.
10. **Exports & Backups:** All exports embed `company_profile`; Tally `split_multi_rate` matches confirmed rule; `create_db_backup` produces valid AES-256-GCM `.smsbak` file verified by automated decrypt + `integrity_check` restore test.
