# Project Audit — Sales Monitoring System (`janayuv/sales-monitoring-system`)

**Audit Date:** 2026-12-07  
**Audited Repository:** `https://github.com/janayuv/sales-monitoring-system` (v1.8.0)  
**Target Rebuild:** Sales Monitoring System Next — **Wails 3 + Go 1.26+ + React 19 + TypeScript (Strict) + SQLCipher SQLite**

---

## 1. Executive Summary

The original **Sales Monitoring System** (`com.salesmonitor.app`, version `1.8.0`) is a Windows desktop GST sales accounting, compliance, and retrospective price-recovery application built on **Tauri v2 (Rust)** + **React 19 + TypeScript + Vite 7 + Tailwind CSS 4** + **SQLCipher (via `rusqlite`)**.

Inspection of all **360 repository files** reveals a feature-rich financial desktop tool that has grown organically across multiple phases (legacy ERP import & invoice register -> supplier price revisions -> customer master -> company profile -> full Customer Retrospective Price Revision & Debit Notes -> Credit Notes with frozen snapshots -> Category & HSN drill-down reports -> client-side GSTR-1 / E-Invoice / Professional CA Audit workstations -> custom GitHub Release updater). Because `README.md` is still the stock Tauri template, **the codebase itself is the sole source of truth**.

### Key Architectural Takeaways
1. **Substantial Undocumented Business Logic:** Major workflows (frozen tax snapshots on credit/debit notes, 3-tier HSN backfill matching, Customer Price Revision recovery allocation across invoices, Benford's Law & Form 3CD statutory checks, and GSTR-1 / IRP reconciliation) live exclusively in Rust command/service files or TypeScript service classes without consolidated documentation.
2. **Sharp Quality Split Between New and Legacy Modules:** Newer modules (`reports/category`, `reports/hsn`, `credit_note_service.rs`, `snapshot.rs`, `OutwardRegisters/`, `updater/`) follow clean layered design, minor-unit (`i64` paise) math, and test coverage, whereas older or rushed areas (`export_commands.rs`, `customer_revision_commands.rs`, `maintenance_commands.rs`, `App.tsx`) mix raw SQL into IPC handlers, split amounts across `REAL` floats and `INTEGER` paise, or rely on stubs and `localStorage`.
3. **Critical Security & Data-Integrity Gaps Block Enterprise Readiness:** Plaintext SQLCipher passphrases in browser `localStorage`, hardcoded keys in Rust source/tests, absent user authentication/authorization, `csp: null`, a stubbed `create_db_backup` command writing 0-byte comment files, and unvalidated client-side audit/export workarounds must all be replaced during the Wails 3 + Go rebuild.

---

## 2. Repository & Stack Inventory

### 2.1 File Count & Layout (`360` files total)
- **Root Config:** `package.json` (`tauri-app` v1.8.0), `vite.config.ts`, `vitest.config.ts`, `tsconfig.json`, `tsconfig.node.json`, `index.html`, `README.md`.
- **CI/CD (`.github/workflows/`):** `ci.yml` (`windows-latest`: `npm run build`, `cargo clippy -- -D warnings`, `cargo check`, `rustsec/audit-check`, `cargo test`), `release.yml` (tag `v*`, builds NSIS `.exe` + `.msi`, signs updater payload, generates `latest.json` / `preview-latest.json` / `internal-latest.json`).
- **Rust Backend (`src-tauri/`):**
  - `Cargo.toml`, `build.rs` (bakes compile-time constants into `build_constants.rs`), `tauri.conf.json`, `capabilities/default.json`
  - `src/main.rs`, `src/lib.rs` (registers 7 Tauri plugins + 57 IPC commands), `src/state.rs`, `src/config.rs`, `src/error.rs`
  - `src/database/`: `connection.rs`, `migrate.rs` (14 embedded migrations), `snapshot.rs`
  - `src/migrations/`: `0001_init.sql` (base DDL + seed data)
  - `src/models/`: `database_models.rs`, `domain_models.rs`, `einvoice_models.rs`, `bulk_action.rs`, `bulk_action_dto.rs`
  - `src/commands/` (12 files): `profile_commands.rs`, `company_commands.rs`, `customer_commands.rs`, `customer_import_commands.rs`, `import_commands.rs`, `invoice_commands.rs`, `credit_note_commands.rs`, `revision_commands.rs`, `part_commands.rs`, `export_commands.rs`, `maintenance_commands.rs`, `customer_revision_commands.rs`
  - `src/services/` (9 files): `bulk_action_service.rs`, `credit_note_service.rs`, `credit_note_validator.rs`, `customer_import_service.rs`, `export_service.rs`, `financial_period_service.rs`, `hsn_recovery_service.rs`, `import_service.rs`, `maintenance_service.rs`
  - `src/repositories/` (5 files + `mod.rs`): `invoice_repo.rs`, `credit_note_repository.rs`, `master_repo.rs`, `note_repo.rs`, `report_repo.rs`
  - `src/reports/`: `common.rs`, `constants.rs`, `query_builder.rs`, `category/{mod,models,repository,service,tests}.rs`, `hsn/{mod,models,repository,service,tests}.rs`
  - `src/utils/`: `dates.rs`, `hash.rs`
  - `tests/` (8 integration suites + `test_utils/mod.rs`)
- **Frontend (`src/`):**
  - Shell & Core: `App.tsx` (2,959 lines), `main.tsx`, `context/ThemeContext.tsx`, `context/UpdaterContext.tsx`
  - Services: `services/api.ts` (1,041 lines), `reportExportService.ts`, `einvoiceAuditService.ts` (1,088 lines), `gstr1AuditService.ts` (1,096 lines), `professionalAuditService.ts` (857 lines), `services/updater/*`
  - Components: `DashboardKpis.tsx`, `DraggableCard.tsx`, `OutwardRegisters/` (modular data grid + edit modal + hooks + exports), `CustomerMaster/`, `CustomerCreditNotes/`, `CustomerDebitNotes/`, `PartSearch/`, `ImportWizard/`, `CategoryReport/`, `HsnReport/`, `EInvoiceAudit/`, `Gstr1Audit/`, `ProfessionalAudit/`, `CompanySettings/`, `Table/` (shared grid primitives), `updater/`
  - Generated Bindings: `src/types/bindings/*.ts` (80+ files generated via `ts-rs` 8.1)

### 2.2 Original Dependencies (`package.json` & `Cargo.toml`)
| Layer | Dependency | Version | Purpose |
|---|---|---|---|
| Desktop | `tauri` | `2` | Desktop host, IPC, plugins (`dialog`, `fs`, `log`, `opener`, `process`, `store`, `updater`) |
| DB | `rusqlite` | `0.31` | `bundled-sqlcipher-vendored-openssl`, `backup` |
| Excel/PDF | `calamine`, `rust_xlsxwriter`, `printpdf` | `0.24`, `0.64`, `0.11.3` | `.xls`/`.xlsx` parsing, `.xlsx` export, PDF export |
| Rust Misc | `chrono`, `thiserror`, `ts-rs`, `sha2`, `base64`, `url`, `uuid` | `0.4`, `1.0`, `8.1`, `0.10`, `0.22`, `2`, `1.7` | Dates, typed errors, TS bindings, SHA-256, IDs |
| Frontend | `react`, `react-dom`, `lucide-react`, `vite`, `tailwindcss`, `vitest` | `19.1.0`, `1.25.0`, `7.0.4`, `4.3.3`, `4.1.10` | UI rendering, icons, build, testing |

> **Notable Frontend Gaps vs New Spec:** The original frontend does **not** use `react-router`, `react-hook-form`, `zod`, `@tanstack/react-table`, `recharts`, `shadcn/ui`, `@radix-ui/*`, or `sonner`. All routing is single-file React `useState` tabs in `App.tsx` (2,959 lines), all tables are bespoke components (`OutwardRegisters` + `Table/DataGrid`), and notifications mix `alert()`/`prompt()` with custom banner toasts.

---

## 3. Original Runtime Architecture & Data Flow

```
React UI (App.tsx monolithic shell + 14 feature workspaces)
  ├── Local State / localStorage (DB password cache [!], UI grid prefs, updater cache)
  ├── Client-Side Audit Engines (einvoiceAuditService, gstr1AuditService, professionalAuditService)
  ├── Client-Side Exports (Blob CSV/Excel XML, window.open/document.write Print, @tauri-apps/plugin-fs)
  └── ApiService (src/services/api.ts) ──► Tauri IPC (57 registered commands)
        ├── Thin Command -> Service -> Repo (Credit Notes, Category/HSN Reports, Import, Customer Import, Bulk Actions)
        ├── Direct SQL in Command Layer (customer_revision_commands [2,443 LOC], export_commands [1,643 LOC], invoice/customer commands)
        └── Single Mutex<Option<Connection>> (AppData/databases/company_<CODE>.db, SQLCipher + WAL)
```

---

## 4. Major Bugs, Gaps & Technical Debt Discovered

Every item below was directly observed in the source repository:

| ID | Category | Location | Observation / Defect |
|---|---|---|---|
| **BUG-01** | Stubbed Backup | `src-tauri/src/commands/maintenance_commands.rs:79-95` | `create_db_backup` only writes a small text comment (`/* BACKUP_METADATA_START ... */`) with `db_size_bytes: 0` instead of copying or dumping the encrypted database. (Real copying exists only in `snapshot.rs` for pre-migration snapshots.) |
| **BUG-02** | Broken Audit Insert | `src-tauri/src/reports/category/service.rs:90`, `reports/hsn/service.rs:150` | Inserts into `audit_log (event_type, table_name, record_id, changed_by, old_values, new_values)`, but actual columns are `(user_action, table_name, record_id, old_value, new_value)`. `let _ = ...` silently swallows the SQL error. |
| **BUG-03** | Broken SQL Query | `src-tauri/src/services/bulk_action_service.rs:278,299` | Filtered bulk selection queries `customer_name` and `customer_code` on `invoices` without joining `customers` (invoices only store `customer_id`). |
| **BUG-04** | Broken SQL Column | `src-tauri/src/commands/customer_revision_commands.rs:521,595` | Queries `r.created_date` on `customer_price_revisions`, whereas migration `v7` created `created_at`. |
| **BUG-05** | Unregistered Command | `src-tauri/src/commands/export_commands.rs:1022` & `src-tauri/src/lib.rs` | `get_financial_years_list` is implemented and called by `ApiService.getFinancialYears()`, but omitted from `tauri::generate_handler![]`. |
| **BUG-06** | Unwired Service | `src-tauri/src/services/hsn_recovery_service.rs` | Full 3-tier HSN recovery engine (`HsnRecoveryService`) is compiled and tested in Rust, but has **no** `#[tauri::command]` registered in `lib.rs` and no UI trigger. |
| **BUG-07** | Tally Export Behavior | `src-tauri/src/services/export_service.rs:31-109` vs `App.tsx:1688,1786` | UI describes `split_multi_rate` as splitting multi-rate invoices (`372076` -> `372076, 372076A`), while `TallyExcelExporter::split_multi_rate` actually **merges** all line items for an invoice into a single combined row. |
| **BUG-08** | Mixed Financial Math | `invoices`/`debit_notes` (`REAL`) vs `v7`/`v9` (`INTEGER` paise) vs `credit_note_validator.rs:161-173` | Legacy tables store floats (`REAL`), `v7` & `v9` store integer paise, and `CreditNoteValidator::validate_controlled_edit` rounds CGST/SGST/IGST to whole rupees (`.round()`) rather than 2 decimal places (`paise`). |
| **BUG-09** | Undocumented Frontend-Only Persistence | `EInvoiceAuditTab`, `Gstr1AuditTab`, `ProfessionalAuditTab` | Audit findings, workpaper statuses, and auditor notes live purely in React component state (lost on tab reload/restart) and call `listInvoices(..., 10000)`, failing silently beyond 10,000 invoices. |
| **BUG-10** | Release Docs vs Workflow Drift | `.github/workflows/release.yml` vs `docs/RELEASE_PROCESS.md` & `docs/UPDATER.md` | `release.yml` sets `draft: false`, packages NSIS `.exe` in `latest.json`, and points to one repo; docs describe `draft: true`, `.msi.zip.sig`, and a private+public two-repo setup. |
| **BUG-11** | Failing Test Committed | `test_output.txt`, `src-tauri/tests/production_verification_tests.rs:8-11` | `test_inspect_cn_57911` failed locally; `production_verification_tests.rs` hardcodes developer local paths (`C:\Users\Yogeswari\...`, `D:\Draft\...`) and database password `inzi@123`. |

---

## 5. Local Toolchain Readiness (Target Environment Check)

Verified directly on the target Windows workstation (`d:\Sales_Monitoring_System`):
- **Wails 3 CLI:** `v3.1.0` (`C:\Users\Yogeswari\go\bin\wails3.exe`) — ready.
- **C Compiler (CGO):** `gcc.exe` `13.2.0` (`MinGW-W64 x86_64-ucrt-posix-seh`, `C:\Strawberry\c\bin\gcc.exe`) — ready for SQLCipher CGO compilation.
- **Node.js / npm:** `v22.14.0` / `11.15.0` — ready.
- **Go SDK:** **`go1.25.0 windows/amd64`** — **Action Required before Phase 1:** Master specification requires **Go 1.26 or newer** compatible with the pinned Wails 3 stable release.

---

## 6. Open Questions & Ambiguities Requiring Clarification

1. **Tally Export `split_multi_rate`:** Should the Go rebuild preserve the *implemented* single-row merge per invoice (`export_service.rs`), the *UI-described* suffix splitting (`372076` -> `372076`, `372076A`), or offer both explicitly?
2. **Legacy vs New Debit Notes:** Should both the legacy supplier `supplier_price_revisions`/`debit_notes` tabs AND the newer `CustomerDebitNotesTab` be preserved, or are supplier price revisions deprecated? (Preserving both by default unless confirmed otherwise.)
3. **Authentication & Multi-User Model:** Since the original app has no `users` table (only company profile + SQLCipher password), how should the new Argon2id auth map to company profiles? (Recommended: Local user accounts with roles [`Admin`, `Accountant`, `Auditor`, `Viewer`] stored inside each encrypted workspace or a global encrypted auth vault, with SQLCipher master key sealed in Windows Credential Manager via DPAPI/CredWrite.)
4. **Migration of Existing `.db` Files:** Must the new Go application directly open existing Tauri-generated SQLCipher v14 `company_*.db` files in-place? (If yes, exact SQLCipher 4 cipher compatibility parameters from `rusqlite 0.31` + `vendored-openssl` must be regression-tested against `company_ICAN.db` or a synthetic test fixture in Phase 1.)
5. **Audit Finding Persistence:** In GSTR-1, E-Invoice, and Professional Audit modules, should the new Go rebuild add database persistence for audit runs, exceptions, and workpaper sign-offs (recommended for enterprise auditability) while preserving CSV/print workpaper outputs?
6. **Go Version & Wails Pinning:** Confirm upgrading local Go from `1.25.0` to `1.26.x` and pinning Wails to the verified stable release (`v3.1.0` installed vs `v3.0.0`).
