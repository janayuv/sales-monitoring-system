# Test Strategy — Sales Monitoring System Next

---

## 1. Existing Test Inventory (Audited Original Repository)

Inspection of `src-tauri/` and `src/` uncovered **95+ Rust tests** (module unit + integration) and **10 Vitest suites**. Notable observations: `test_output.txt` recorded a failure in `commands::export_commands::tests::test_inspect_cn_57911`, and `production_verification_tests.rs` depends on local paths/secrets.

### 1.1 Rust Backend Tests (`src-tauri/`)
- **Inline Unit / Module Tests (~48 tests across 11 files):**
  - `commands/customer_revision_commands.rs` (2): `test_float_to_paise_half_up_rounding`, `test_price_difference_calculation`
  - `commands/export_commands.rs` (4+1): `test_round_to_two`, `test_hsn_cleaning`, `test_gstin_urp_default`, `test_format_state_code` *(plus `test_inspect_cn_57911` failing in `test_output.txt`)*
  - `commands/import_commands.rs` (3): unknown HSN auto-population, distinct multi-HSN preservation, transaction-level HSN persistence
  - `database/migrate.rs` (5): downgrade detection `ERR_DB_DOWNGRADE`, legacy upgrade & backfill, SHA-256 drift detection, multi-version atomicity, rollback v10->v14 on failure
  - `database/snapshot.rs` (5): pre-migration snapshot creation, SQLCipher encryption preservation, max-5 retention policy, nonexistent source failure, recovery restore
  - `reports/category/tests.rs` (2): basic category aggregation, include_cancelled behavior
  - `reports/hsn/tests.rs` (9): basic totals, cancelled inclusion, show_empty_hsn, Level 2 items, Level 3 invoices, search filtering, unassigned HSN drilldown, specific HSN filter, multi-HSN per part_code separation
  - `services/export_service.rs` (5): single/multi-item/multi-invoice Tally merging, `printpdf` file write & multi-page pagination
  - `services/hsn_recovery_service.rs` (3): deterministic 3-tier matching, never falling back to `8708`, local DB probe (with hardcoded `demo1234` fallback!)
  - `services/import_service.rs` (7): append & duplicate rejection, preview metadata on duplicate, ReSync in-place updates, ReSync FK & debit note preservation, partial spreadsheet never deletes absent invoices, rollback on failure, E2E spreadsheet parsing
  - `services/maintenance_service.rs` (3): integrity check, vacuum & analyze, schema version lookup
- **Integration Tests (`src-tauri/tests/`, 34 tests across 8 files):**
  - `audit_tests.rs` (1): audit integrity & idempotency
  - `backup_restore_tests.rs` (1): backup/restore cycle
  - `command_tests.rs` (2): command integration, app settings & maintenance
  - `customer_debit_note_line_update_tests.rs` (11): line removal totals, `Cancelled` status (not hard-deleted), released qty allocation, journal entry & recovery case updates, audit event logging, reject empty remaining lines, reject foreign map IDs, lifecycle eligibility (`Created`/`Verified`/`Approved`), reject `Posted`/`Locked`/`Cancelled`, rollback on failure
  - `migration_tests.rs` (3): schema parity fresh vs sequential upgrade, v14 HSN migration preservation, v9 CN sequence
  - `part_search_tests.rs` (1): part search & invoice history
  - `performance_tests.rs` (1): seeds **10,000 invoices, 50,000 items, 2,000 CNs**, benchmarks single CN load & listing all 2,000 CNs
  - `production_verification_tests.rs` (8): relies on local `company_ICAN.db` & `D:\Draft\Sales Apr-Aug 26.xls` + hardcoded password `"inzi@123"`
  - `snapshot_tests.rs` (1): CN snapshot immutability
  - `workflow_tests.rs` (7): CN workflow transitions, optimistic locking conflicts, CN rename & no-op, soft-delete filtering, financial math, property fuzz calculations, reimport FK preservation

### 1.2 Frontend Vitest Suites (`src/`, 10 files)
- `CustomerDebitNotes/__tests__/`: `WizardStep7Exclusion.test.tsx` (6 specs), `EditDebitNoteModal.test.tsx` (6 specs), `DebitNoteHistoryEditIntegration.test.tsx` (5 specs)
- `HsnReport/__tests__/HsnWiseReportTab.test.tsx` (7 specs)
- `ImportWizard/__tests__/ImportWizardTab.test.tsx` (6 specs)
- `OutwardRegisters/hooks/__tests__/useRegisterFilters.test.ts` (5 specs)
- `PartSearch/__tests__/PartSearchTab.test.tsx` (4 specs)
- `updater/__tests__/`: `DiagnosticsPanel.test.tsx` (4 specs), `UpdateDialog.test.tsx` (5 specs), `UpdaterService.test.ts` (11 specs), `updaterStateMachine.test.ts` (5 specs), `updateLogger.test.ts` (6 specs)

### 1.3 Coverage Gaps Identified in Original App
1. **No Customer Master / Company Profile frontend tests.**
2. **No Playwright E2E desktop workflow tests.**
3. **No backup encryption/decryption roundtrip tests** (because `create_db_backup` was stubbed!).
4. **No security tests** (authentication, RBAC denial, path traversal rejection, SQLCipher wrong-key rejection in Go).
5. **No Windows MSI/EXE installer & upgrade preservation tests.**

---

## 2. Target Test Pyramid (`Sales Monitoring System Next`)

### Layer 1: Go Unit & Domain Verification Tests (`go test ./...`)
- **Fixed-Point Financial Math & Rounding Tests:**
  - Verify `int64` paise arithmetic (`Assessable`, `CGST`, `SGST`, `IGST`, `Total`, `RoundOff`) matches historical Indian GST expectations to `0` paise and resolves the original `credit_note_validator.rs` rupee-rounding bug.
  - Table-driven + Fuzz/Property tests (`testing.F` in Go) for thousands of random `(qty, rate, gst_rate)` combinations asserting `Total == Taxable + CGST + SGST + IGST` and intra/inter-state mutual exclusivity.
- **Validation & Audit Rule Tests:**
  - GSTIN regex & Mod-36 checksum, PAN, 6-digit pincode, 2-digit state codes, HSN cleaning, UQC GSTR-1 Table 12 mapping, Benford's Law MAD calculation, chronological/sequence gap detection.
- **Security Crypto Tests:**
  - Argon2id hash/verify + wrong password rejection + constant-time behavior.
  - AES-256-GCM encrypt/decrypt roundtrip + tamper detection (flip 1 bit in ciphertext/AAD/header -> immediate auth failure).

### Layer 2: Go Race Detector (`go test -race ./...`)
- Run across all services, session store, background job workers, and database repository tests under concurrent goroutine access (`-race` enabled in Windows CGO CI!).

### Layer 3: Database & SQLCipher Integration Tests (`backend/tests/`)
- **True SQLCipher Encryption Tests:** Open file without key or with wrong key -> confirm error (`not a database`), verify raw file bytes contain no plaintext SQLite header (`"SQLite format 3"`). Confirm zero fallback to unencrypted SQLite.
- **Migration Parity & Atomic Rollback Tests:**
  - Compare `sqlite_master` tables, columns, indexes, and constraints between fresh schema initialization and incremental `v1 -> vN` upgrades.
  - Inject failing SQL mid-migration -> verify full rollback, intact pre-migration encrypted snapshot, and `PRAGMA foreign_key_check` == 0 violations.
  - Verify `ERR_DB_DOWNGRADE` blocks older app versions from corrupting newer schemas.
- **Backup & Restore Tests:** Create encrypted `.smsbak` backup on populated DB -> corrupt/wipe active DB -> restore -> verify `integrity_check == ok`, `foreign_key_check == 0`, row counts, and company logo preservation.
- **Golden Parity Tests (Clean Fixtures — Zero Hardcoded Secrets):** Build anonymized synthetic Excel & SQLCipher fixtures verifying identical outputs for ERP Append/ReSync (FK preservation), HSN 3-tier recovery, Customer Debit Note line edits/cancellations, Category/HSN 3-level reports, Tally Excel, and Credit Note E-Invoice JSON.

### Layer 4: Frontend Component & Integration Tests (`Vitest` + `React Testing Library`)
- Keep all 10 existing Vitest functional domains (`OutwardRegisters`, `ImportWizard`, `CustomerDebitNotes`, `HsnReport`, `PartSearch`, `AuditServices`, `Updater`) and **expand** coverage to:
  - Auth/Login & Workspace Switcher forms (`React Hook Form` + `Zod` error states).
  - `CustomerMaster` CRUD, category creation, and Excel import preview modal.
  - `CompanyProfileForm` validation & logo size/type rejection.
  - `CreditNoteEditModal`, `CreditNoteDeleteConfirmModal`, `CategoryWiseReportTab`, `Gstr1AuditTab`, `EInvoiceAuditTab`, `ProfessionalAuditTab`.

### Layer 5: End-to-End Desktop UI Tests (`Playwright`)
- Test full rendered UI flows against compiled Wails WebView2 / Playwright test harness:
  1. First-run setup -> Login -> Open encrypted company profile.
  2. Upload ERP Excel -> Duplicate prompt -> ReSync confirmation -> Verify invoices appear in Outward Register.
  3. Edit invoice -> Bulk verify -> Generate & Approve Credit Note -> Print preview watermark verification.
  4. Customer Debit Note 8-step wizard -> Step 7 exclusion -> Generate Annexure CDN-A -> Edit line -> Cancel -> Verify freed qty.
  5. Category & HSN 3-level drill-down -> Exports -> Backup & Integrity Check.

### Layer 6: Performance & Scale Benchmarks (`testing.B` + SLA Gates)
Preserve and verify the original **Report Framework v1.0 SLAs** (`docs/report-framework.md`) using Go benchmarks (`go test -bench=. -benchmem`):
- **10,000 Invoices / 50,000 Line Items:** Category Report, HSN Report, Dashboard Metrics, Paginated Register query `< 200 ms`.
- **50,000 Invoices:** Report & filtered queries `< 500 ms`.
- **100,000 Invoices:** Bounded pagination + indexed rollups `< 1,000 ms`.
- Run `EXPLAIN QUERY PLAN` assertions in DB integration tests to ensure zero accidental full-table scans on primary register/report queries.

### Layer 7: Windows Installer & Updater Smoke Tests
- Automated Windows CI validation + manual/scripted pre-release checks on clean Windows 10/11 VMs:
  - Fresh MSI/EXE install -> launch -> initialize encrypted DB -> close.
  - Upgrade v(N) -> v(N+1) -> verify existing SQLCipher DBs, Credential Manager keys, and user settings remain intact.
  - Updater channel manifest parsing, SHA-256 + Ed25519/Authenticode signature rejection on tampered binaries, clean relaunch.

---

## 3. Continuous Integration Quality Gates (`.github/workflows/ci.yml`)

Every Pull Request to `main` runs on `windows-latest`:
1. `frontend`: `npm ci`, `tsc --noEmit` (strict mode), ESLint, `npm run test` (Vitest + RTL), `npm run build`.
2. `backend`: `go vet ./...`, `golangci-lint`, `govulncheck ./...` (hard fail on critical vulns), `go test -race ./...` (CGO + SQLCipher enabled).
3. `e2e`: Playwright critical smoke suite on built frontend + bindings.
4. `package` (tags `v*`): Wails 3 production Windows build (`CGO_ENABLED=1`), MSI/EXE packaging, Authenticode/Ed25519 signing, manifest schema validation, draft GitHub release for QA sign-off.
