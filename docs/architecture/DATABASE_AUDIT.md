# Database Audit — Sales Monitoring System

**Audited Source:** `src-tauri/src/migrations/0001_init.sql`, `src-tauri/src/database/{connection,migrate,snapshot}.rs`, `src-tauri/src/models/*`, `src-tauri/src/repositories/*`  
**Engine:** SQLite + SQLCipher (`rusqlite 0.31`, `bundled-sqlcipher-vendored-openssl`)  
**Current Schema Version:** `v14` (`schema_migrations`)

---

## 1. Connection & Encryption Configuration (`connection.rs` & `snapshot.rs`)

- **Database Path:** `%APPDATA%/com.salesmonitor.app/databases/company_<COMPANY_CODE>.db` (per-company isolation).
- **Connection PRAGMAs (applied on open in `connection.rs`):**
  1. `PRAGMA key = '<encryption_key>'` (SQLCipher 4 defaults via `rusqlite` 0.31 + OpenSSL).
  2. Probe `SELECT count(*) FROM sqlite_master` (detects invalid key early).
  3. `PRAGMA journal_mode = WAL;`
  4. `PRAGMA synchronous = NORMAL;`
  5. `PRAGMA temp_store = MEMORY;`
  6. `PRAGMA cache_size = -64000;` (~64 MB cache)
  7. `PRAGMA foreign_keys = ON;` (**Must be executed on EVERY connection; SQLite defaults it OFF per connection.**)
- **Pre-Migration Snapshot (`snapshot.rs`):**
  - If `current_version < LATEST_VERSION` (14), runs `PRAGMA wal_checkpoint(TRUNCATE)` and copies the raw `.db` file to `company_<CODE>_pre_v<VER>_<TS>.db` (retaining max 5 files, preserving SQLCipher encryption).
  - **Gap:** Manual backup (`maintenance_commands.rs::create_db_backup`) does NOT use this or SQLCipher `sqlcipher_export` / `VACUUM INTO`; it writes a 0-byte stub (`BUG-01`).

---

## 2. Migration History (`v1` to `v14` in `migrate.rs`)

`migrate.rs` tracks versions in `schema_migrations (version INTEGER PK, description TEXT, applied_at TEXT, checksum_sha256 TEXT, app_version TEXT)` with downgrade protection (`ERR_DB_DOWNGRADE`), SHA-256 drift detection, atomic transactions, and a special `requires_rebuild` path that toggles `PRAGMA foreign_keys = OFF` outside the transaction and runs `PRAGMA foreign_key_check` before commit.

| Ver | Summary | Type / Special Behavior |
|---|---|---|
| `v1` | Initial schema (`0001_init.sql`, 30 tables + seed rows) | Base DDL + Seed (`FY 2025-26`, template id=1, 10 states, 2 currencies, 5 GST rates, 6 HSNs, 4 UOMs) |
| `v2` | Add `customers.tally_customer_name` | Additive `ALTER TABLE` (already in `0001_init.sql`; guarded) |
| `v3` | Add `customer_categories` table & seed defaults; add `customers.category_name` | Additive |
| `v4` | Rebuild `customers`: rename `customer_name` -> `report_name`, `address` -> `address1`, add `legal_name`, `address2`, `location`, `pincode`, `place_of_supply`, `phone`, `email`, `remarks`, `status`; **drop FK to `states(state_code)`** | `requires_rebuild = true` |
| `v5` | Rebuild `import_batches` widening `source_type` CHECK to include `'customer_master'` | `requires_rebuild = true` |
| `v6` | Create `company_profile` singleton table (`CHECK (id = 1)`) | Additive |
| `v7` | Create 12 **Customer Price Revision & Customer Debit Note** tables (`customer_price_master` .. `customer_debit_note_approvals`) + indexes | Additive (`INTEGER` minor-unit paise for monetary totals) |
| `v8` | Rebuild `customer_debit_note_invoice_map` removing FK on `invoice_id -> invoices(id)` so ReSync/edits aren't blocked by strict FK errors during rebuilds | `requires_rebuild = true` |
| `v9` | Rename legacy `credit_notes` -> `credit_notes_backup`; create normalized `credit_notes` (frozen snapshots, `revision_no`, `snapshot_version`, `is_deleted`, `print_count`) + `credit_note_items` (paise integers); migrate existing CNs | Rebuild/Data migration (`credit_notes_backup` left behind!) |
| `v10` | Add `invoices.version INTEGER NOT NULL DEFAULT 1` for optimistic concurrency | Additive |
| `v11` | Recalculate `invoices` header totals from `invoice_items` & rebuild `summary_monthly_sales`, `summary_customer_sales`, `summary_supplier_sales` | Data repair |
| `v12` | Add `customers.category_id` FK -> `customer_categories(id)` + indexes for Category Reports | Rebuild / Alter + Backfill |
| `v13` | Recompute `credit_note_items.total_value` from integer paise components | Data repair |
| `v14` | Add `invoice_items.hsn_code TEXT`, index, backfill from `items.hsn_code` (never hardcoded default) | Additive + Backfill |

---

## 3. Complete Schema Inventory (44 Active Objects)

### 3.1 Reference & Configuration Masters (`0001_init.sql` & `v3`, `v6`)
| Table | PK | Key Columns & Constraints | Issues / Notes |
|---|---|---|---|
| `states` | `state_code TEXT` | `state_name`, `gst_state_name` | Orphaned as a FK after `v4` dropped `customers.state_code` FK; use for dropdowns/validation |
| `currencies` | `currency_code TEXT` | `currency_name`, `symbol`, `is_base` | Seeded: `INR`, `USD` |
| `financial_years` | `id INTEGER` | `fy_label UNIQUE`, `start_date`, `end_date`, `is_active` | Seeded: `FY 2025-26` |
| `gst_rates` | `id INTEGER` | `rate UNIQUE`, `cgst_rate`, `sgst_rate`, `igst_rate`, `is_active` | Seeded: `0, 5, 12, 18, 28`% |
| `hsn_master` | `hsn_code TEXT` | `description`, `default_gst_rate`, `uom` | Auto-populated on import if unknown HSN encountered |
| `uoms` | `uom_code TEXT` | `uom_name` | Seeded: `NOS`, `PCS`, `KGS`, `SET` |
| `banks` | `id INTEGER` | `bank_name`, `branch`, `account_no`, `ifsc_code`, `is_default` | Unused by UI/commands in v1.8.0 (`dead schema`) |
| `voucher_series` | `id INTEGER` | `series_name UNIQUE`, `prefix`, `next_number`, `financial_year_id -> financial_years` | Unused for auto-numbering in CN/DN (`dead/partial schema`) |
| `company_profile` (`v6`) | `id INTEGER CHECK(id=1)` | `company_name`, `legal_name`, `gstin`, `pan`, `address1..2`, `location`, `pincode`, `state_code`, `phone`, `email`, `logo`, `updated_at` | Stores logo as base64 string; enforce image size/type on backend |
| `app_settings` | `key TEXT` | `value`, `updated_at` | Key-value settings (updater preferences) |
| `customer_categories` (`v3`) | `id INTEGER` | `name UNIQUE`, `created_at` | Referenced by `customers.category_id` (`v12`) |

### 3.2 Core Parties, Catalog & Import Tracking
| Table | PK | Foreign Keys | Monetary Types | Notes |
|---|---|---|---|---|
| `suppliers` | `id` | — | — | `supplier_code UNIQUE`, `supplier_name`, `gstin`, `state_code -> states`, `address` |
| `customers` (`v4`,`v12`) | `id` | `category_id -> customer_categories` | — | `customer_code UNIQUE`, `report_name`, `tally_customer_name`, `legal_name`, `gstin`, `address1..2`, `location`, `pincode`, `state_code` (no FK!), `place_of_supply`, `phone`, `email`, `category_name` (**denormalized string alongside `category_id`!**), `remarks`, `status CHECK('Approved','Pending_Review')` |
| `items` | `id` | `hsn_code -> hsn_master`, `uom_code -> uoms`, `supplier_id -> suppliers` | `default_rate REAL` | `part_code UNIQUE`, `part_name`, `default_gst_rate REAL` |
| `item_price_history` | `id` | `item_id -> items` | `old_rate REAL`, `new_rate REAL` | Tracks base item price changes |
| `import_templates` | `id` | — | — | `template_name UNIQUE`, `header_row_index`, `data_start_row_index` |
| `import_template_mappings` | `id` | `template_id -> import_templates(CASCADE)` | — | Maps Excel column headers/indices to target fields |
| `import_batches` (`v5`) | `id` | — | `total_value REAL` | `file_hash`, `source_type CHECK('erp_sales_report','gstr1_report','customer_master')`, `status` |
| `validation_exceptions` | `id` | `batch_id -> import_batches(CASCADE)` | — | Stores row-level import errors & warnings |

### 3.3 Sales Invoices & Rollup Cache
| Table | PK | Foreign Keys | Monetary Types | Critical Findings |
|---|---|---|---|---|
| `invoices` (`v10`) | `id` | `customer_id -> customers`, `supplier_id -> suppliers`, `financial_year_id -> financial_years`, `import_batch_id -> import_batches(SET NULL)` | All **`REAL`** (`total_taxable`, `total_cgst`, `total_sgst`, `total_igst`, `total_cess`, `total_value`) | `invoice_number UNIQUE`; `version INTEGER`; `status IN ('Imported','Draft','Verified','Posted','Cancelled','Credit Note Generated','Debit Note Generated','Closed')`; `irn` / `irn_date` columns exist |
| `invoice_items` (`v14`) | `id` | `invoice_number -> invoices(CASCADE)`, `item_id -> items` | All **`REAL`** (`quantity`, `rate_pre_unit`, `assessable_value`, `cgst_*`, `sgst_*`, `igst_*`, `total_value`) | Note spelling: **`rate_pre_unit`** (typo preserved across DB/API). ReSync updates rows in-place to preserve `invoice_items.id`! `hsn_code` added in `v14`. |
| `summary_monthly_sales` | `month_no TEXT` | — | `REAL` | **Schema Drift:** DDL comment says `'01'`..`'12'`, but `v11` & `report_repo.rs` store `'YYYY-MM'` (`strftime('%Y-%m', invoice_date)`). No FY key in PK! |
| `summary_customer_sales` | `customer_id` | — | `REAL` | Rebuildable rollup (`v11` / `import_service.rs`) |
| `summary_supplier_sales` | `supplier_id` | — | `REAL` | Rebuildable rollup |

### 3.4 Credit Notes (`v9`, `v13`)
| Table | PK | Foreign Keys | Monetary Types | Notes |
|---|---|---|---|---|
| `credit_notes` | `id` | `invoice_number -> invoices`, `customer_id -> customers` | Computed from items | `credit_note_number UNIQUE`, `revision_no`, `snapshot_version`, `is_deleted`, `deleted_at`, `deleted_by`, `submitted_at`, `approved_at`, `print_count`, 17 `frozen_*` snapshot columns! |
| `credit_note_items` | `id` | `credit_note_number -> credit_notes(CASCADE/UPDATE)`, `invoice_item_id -> invoice_items` | **INTEGER Paise** (`rate_pre_unit`, `assessable_value`, `cgst_amount`, `sgst_amount`, `igst_amount`, `total_value`, `original_rate_pre_unit`), **REAL** (`quantity`, `original_quantity`, `*_rate`) | `v13` fixed `total_value` drift |
| `credit_notes_backup` | — | — | `REAL` | Leftover from `v9` rename; should not be carried forward into fresh vNext schema |

### 3.5 Legacy Supplier Debit Notes (`0001_init.sql`)
- `supplier_price_revisions` (`id`, `supplier_id`, `part_code`, `old_rate REAL`, `new_rate REAL`, `effective_from`, `effective_to`, `status`).
- `debit_notes` (`id`, `debit_note_no UNIQUE`, `debit_note_date`, `supplier_id`, `revision_id`, `total_* REAL`, `status`).
- `debit_note_items` (`id`, `debit_note_id -> debit_notes(CASCADE)`, `invoice_number -> invoices`, `part_code`, `quantity`, `old_rate`, `new_rate`, `rate_diff`, `taxable_diff`, tax amounts).

### 3.6 Customer Price Revisions & Customer Debit Notes (`v7`, `v8` — 12 Tables)
| Table | Monetary Representation | Key Relationships & Rules |
|---|---|---|
| `customer_price_master` | **`REAL`** (`current_price`, 4 decimals) | `(customer_id, part_number)` unique active price (`effective_date`, `effective_to`, `is_active`) |
| `customer_price_history` | **`REAL`** | Immutable audit log of master selling price changes |
| `customer_price_revisions` | `0001/v7` header | `revision_no UNIQUE`, `customer_id`, `effective_from`, **`created_at`** (BUG-04 queries `created_date`!) |
| `customer_price_revision_items` | **`REAL`** (`old_price`, `new_price`, `difference`) | `revision_id -> customer_price_revisions(CASCADE)` |
| `customer_revision_documents` | — | Stores attachment references / metadata for revisions |
| `customer_recovery_cases` | **`INTEGER` Paise** | `case_no UNIQUE`, `customer_id`, `revision_id`, `total_taxable_diff`, `total_gst_diff`, `total_recoverable` |
| `customer_debit_notes` | **`INTEGER` Paise** | `debit_note_no UNIQUE`, `annexure_no`, `customer_id`, `revision_id`, `case_id`, `frozen_company_*` / `frozen_customer_*`, `total_taxable`, `total_cgst`, `total_sgst`, `total_igst`, `total_value`, `paid_amount`, `outstanding_amount`, `status` |
| `customer_debit_note_invoice_map` (`v8`) | **`INTEGER` Paise** | Maps DN to `invoice_id` (**no DB FK after `v8`!**), `invoice_item_id`, `invoice_number`, `recovered_qty REAL`, `rate_pre_unit`, `new_price`, `difference`, `assessable_difference`, tax amounts, `total_difference`, `status` (`'Active'` / `'Cancelled'`) |
| `customer_debit_note_events` | — | Event stream (`Created`, `LinesEdited`, `StatusChanged`, `Cancelled`, `PaymentRecorded`) |
| `customer_debit_note_approvals` | — | Approval actions log |
| `customer_debit_note_journal_entries` | **`INTEGER` Paise** | Double-entry accounting ledger (`account_code`, `account_name`, `debit_paise`, `credit_paise`, `narration`) |
| `background_jobs` | — | Async job status tracking table (`job_type`, `status`, `progress`, `payload`, `result`) |

### 3.7 System Audit, Attachments & Logs
- `attachments` (`entity_type`, `entity_id`, `file_path`), `saved_filters`, `application_logs`.
- **`audit_log`**: Schema has `(id, timestamp, user_action, table_name, record_id, old_value, new_value)`. **BUG-02** in `reports/category/service.rs` & `reports/hsn/service.rs` tries to insert into non-existent `(event_type, ..., changed_by, old_values, new_values)` columns!

---

## 4. Target Go + SQLCipher Recommendations

1. **Driver Selection & Verification Gate (Phase 1 First Step):**
   - Evaluate **`github.com/mutecomm/go-sqlcipher/v4`** using local **MinGW-W64 GCC 13.2.0** + `CGO_ENABLED=1` with **Go 1.26+**.
   - **Mandatory Verification Test:** Build a minimal Go test binary under Wails 3 (`wails3 build`) that:
     1. Creates a new SQLCipher 4 DB (`_pragma_cipher_page_size=4096`), enforces `PRAGMA foreign_keys = ON`, and verifies opening without key fails (`not a database`).
     2. Opens an existing Tauri-created v14 SQLCipher `.db` file (e.g., fixture matching `rusqlite 0.31` / OpenSSL defaults) to verify cipher parity (`PRAGMA cipher_compatibility` / `cipher_page_size` if needed).
     3. Never silently falls back to standard unencrypted SQLite.
2. **Unify Financial Precision:** Standardize **all monetary amounts** across `invoices`, `invoice_items`, `debit_notes`, `debit_note_items`, `credit_note_items`, `customer_debit_notes`, and `summary_*` on **`INTEGER` minor units (paise = 1/100 INR)** — while preserving high-precision unit rates (e.g., `DECIMAL` / `int64` tenths-of-paise or 4-decimal fixed point `1e-4` INR for auto-component rates like `₹12.3450` used in `CustomerDebitNotesTab.tsx`). Document explicit conversion migration for existing `REAL` databases.
3. **New Schema Additions Needed in vNext:**
   - `users`, `roles`, `user_sessions` (Argon2id auth + RBAC).
   - `audit_sessions`, `audit_findings`, `audit_workpaper_events` (persist GSTR-1, E-Invoice, and Professional Audit results instead of React memory).
   - Add missing indexes on `(invoices.status, invoices.invoice_date)`, `(invoice_items.part_code, invoice_items.hsn_code)`, `(customers.category_id)`, and fix `audit_log` schema vs callers.
   - Replace `summary_monthly_sales` PK `(month_no)` with explicit `(year_month)` or `(financial_year_id, year_month)` and populate consistently via single Go rollup service.
4. **Restore Missing Integrity Constraints:** Re-evaluate `customer_debit_note_invoice_map` and `customers.state_code` validation in Go + DB CHECKs, and ensure all ReSync operations keep `invoice_items.id` stable inside single SQL transactions.
