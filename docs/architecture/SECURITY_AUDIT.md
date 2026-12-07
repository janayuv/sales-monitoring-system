# Security Audit — Sales Monitoring System

**Audited Baseline:** `janayuv/sales-monitoring-system` v1.8.0 (Tauri v2 + Rust + React)  
**Target Standard:** Wails 3 + Go + Windows Credential Manager + Argon2id + AES-256-GCM + SQLCipher + WebView2 Hardening

---

## 1. Vulnerability & Risk Register (Original Application)

| ID | Severity | Finding | Observed Evidence | Security / Compliance Impact |
|---|---|---|---|---|
| **SEC-01** | **CRITICAL** | **SQLCipher passphrases stored in `localStorage` & hardcoded in code/tests** | `src/App.tsx:122-127,349-350` caches DB password in `localStorage` & falls back to `"demo1234"`; `src-tauri/src/services/hsn_recovery_service.rs:617` hardcodes `"demo1234"`; `src-tauri/tests/production_verification_tests.rs:10` hardcodes `ICAN_KEY = "inzi@123"`. | Any script/XSS/local user reading WebView2 storage or git history gains full cleartext decryption key for financial databases. |
| **SEC-02** | **CRITICAL** | **No user authentication, password hashing, or backend authorization** | No `users` table or login session exists. Commands accept `user_name: String` directly from UI (`"System User"`, `"Admin User"` across `OutwardRegisterTable.tsx:69`, `CustomerDebitNotesTab.tsx:380`, `CustomerImportPanel.tsx:52`). | Complete absence of accountability, audit non-repudiation, and RBAC (any UI caller can approve/delete Credit/Debit Notes or spoof audit identity). |
| **SEC-03** | **CRITICAL** | **Disabled Content Security Policy (`csp: null`) & HTML/XML injection** | `src-tauri/tauri.conf.json:22` (`"csp": null`); `TableExportService.ts:91-143` uses `window.open` + unescaped `document.write(html)`; `reportExportService.ts` uses HTML print injection; `excelUtils.ts:12-22` only escapes `customer_name`, leaving `invoice_number`, `customer_code`, `status` unescaped in XML. | Allows XSS / DOM injection / SpreadsheetML XML corruption via crafted customer or invoice strings. |
| **SEC-04** | **HIGH** | **Stubbed database backup command (`0`-byte metadata stub)** | `src-tauri/src/commands/maintenance_commands.rs:79-95` only writes `/* BACKUP_METADATA_START ... */` and returns `db_size_bytes: 0` without copying/encrypting the SQLite database. | False sense of backup safety; catastrophic data loss risk during disaster recovery or upgrades. |
| **SEC-05** | **HIGH** | **Unrestricted file paths in backend commands & broad recursive FS permissions** | `src-tauri/capabilities/default.json:10-25` grants `fs:allow-read-file` & `fs:allow-write-text-file-recursive` across `$APPDATA/**`, `$APP/**`, `$APPLOCALDATA/**`. Commands (`read_logo_as_data_url`, `parse_customer_revision_excel`, `export_*`) accept raw `file_path` / `output_path` strings without canonical path/extension confinement. | Arbitrary file read/overwrite risk if IPC surface is reached via XSS or malicious arguments. |
| **SEC-06** | **MEDIUM** | **SQL string interpolation in dynamic queries** | `src-tauri/src/commands/export_commands.rs:103-143` builds dynamic `WHERE` clauses (`query_tally_export_rows`); `credit_note_repository.rs:303` formats SQL strings dynamically. | Fragile SQL construction; violates strict parameterized query hygiene (though values may currently be parameterized/sanitized, raw string assembly increases regression risk). |
| **SEC-07** | **MEDIUM** | **Frontend `localStorage` fallback & updater metadata cache** | `UpdateLogger.ts` writes operational metrics/history logs to `localStorage`; `GitHubReleaseService.ts` caches release notes in `localStorage`. | Leakage of operational state to browser storage; forbidden by target spec (`strictly prohibited: Browser localStorage for secrets`). |
| **SEC-08** | **MEDIUM** | **CI & Updater supply-chain inconsistencies** | `ci.yml:54` marks `rustsec/audit-check` `continue-on-error: true`; `release.yml` vs `RELEASE_PROCESS.md` disagree on `.exe` vs `.msi.zip`, `draft: false` vs `true`. | Known vulnerable dependencies do not block CI merges; release artifact verification mismatches documented operator workflow. |
| **SEC-09** | **LOW** | **Audit log silent failure & missing tamper protection** | `reports/{category,hsn}/service.rs` silently ignore broken `audit_log` INSERT (`BUG-02`); `audit_log` has no cryptographic chaining or append-only protection. | Report accesses are never actually logged in `audit_log`. |

---

## 2. Target Security Architecture (Sales Monitoring System Next)

### 2.1 Authentication, Password Hashing & Session Authorization
- **Credential Storage (`users`, `roles`, `sessions`):**
  - Store local user accounts per encrypted workspace or sealed local auth store.
  - Hash passwords exclusively with **Argon2id** (`golang.org/x/crypto/argon2`, OWASP recommended parameters: e.g. `time=2`, `memory=64*1024 KiB`, `threads=4`, `keyLen=32`, 16-byte CSPRNG salt per password).
  - Constant-time hash comparison (`subtle.ConstantTimeCompare`).
  - Failed-attempt throttling / lockout policy (documented & testable).
- **Backend Session & Authorization (`internal/auth`, `internal/services`):**
  - On successful login inside Go, create an **in-memory server-side `Session` object** holding `{ UserID, Username, Role, CompanyCode, IssuedAt }` — **never expose passwords/keys to the WebView**.
  - **Every Wails-bound service method** resolves the active actor exclusively from Go's authenticated session context — completely ignoring any frontend-supplied username string.
  - Role Matrix (minimum):
    - `Admin`: User/profile management, DB backups/restore, company settings, approvals, deletions, updater install.
    - `Accountant`: Import ERP/Customer data, edit Draft/Imported invoices, create/edit/submit CNs & DNs, run reports/exports.
    - `Auditor`: Read-only operational views + GSTR-1 / E-Invoice / Professional CA Audits + audit log inspection + export workpapers.
    - `Viewer`: Read-only dashboard, registers, and reports.

### 2.2 SQLCipher Key Management & Windows Credential Manager
- **Zero Plaintext Storage:** Eliminate all `localStorage` password storage and zero hardcoded fallback keys (`demo1234`, `inzi@123`).
- **Windows Credential Manager (`internal/security/credman`):**
  - Use Windows native `CredWriteW` / `CredReadW` / `CredDeleteW` (`golang.org/x/sys/windows` or audited `danieljoos/wincred`) under target prefix `SalesMonitoringSystemNext/<company_code>` **ONLY** if the user opts into "Unlock with Windows Session / Remember Workspace Key" or to store a wrapped random 256-bit Data Encryption Key (DEK) sealed via **Windows DPAPI (`CryptProtectData`)** + user passphrase KDF.
  - Wipe key byte slices from Go memory when closing/switching workspaces where practical.
- **No Silent Fallback:** Database opener verifies SQLCipher header/pragma failure (`file is not a database`) and refuses plain unencrypted SQLite files unconditionally.

### 2.3 AES-256-GCM Encrypted Backups & Restore
Replace the stubbed `create_db_backup` with a true streaming/atomic cryptographic backup pipeline (`internal/database/backup`):
1. Run `PRAGMA wal_checkpoint(TRUNCATE)` and create an atomic consistent snapshot via `VACUUM INTO` (encrypted SQLCipher target) or SQLCipher online backup API to a temp file in restricted AppData staging.
2. Encrypt the consistent database file (plus manifest metadata JSON `{ app_version, schema_version, company_code, sha256_plaintext, created_at }`) using **AES-256-GCM** (`crypto/cipher` + `crypto/aes`):
   - Backup file passphrase derived with **Argon2id** (fresh 16-byte salt) OR sealed under an explicit user backup passphrase / recovery key.
   - Fresh 12-byte CSPRNG nonce per backup; authenticate header fields as GCM Associated Data (AAD).
3. Restore flow verifies GCM tag + restores into staging DB -> verifies `PRAGMA key` + `PRAGMA integrity_check` + `PRAGMA foreign_key_check` -> swaps active DB safely only after passing all checks (creating a rollback snapshot first).

### 2.4 Google Drive OAuth 2.0 Encrypted Backup Security
- **OAuth 2.0 PKCE + Loopback Redirect:** Desktop OAuth authorization code flow uses high-entropy CSPRNG `state` + `code_verifier` (S256 PKCE) over ephemeral `http://127.0.0.1:<port>/oauth/callback` bound to loopback only, closing immediately after receiving the single callback.
- **Minimal Scope:** Request `https://www.googleapis.com/auth/drive.appdata` or `https://www.googleapis.com/auth/drive.file` (strictly app-created files only, never full Drive read/write).
- **Client Secrets & Tokens:** OAuth client credentials configured via build/config (not hardcoded production secrets in source), and user OAuth access/refresh tokens stored exclusively inside **Windows Credential Manager** (never in SQLite unencrypted settings or `localStorage`).
- **End-to-End Encrypted Payloads:** Only **AES-256-GCM `.smsbak`** ciphertexts (whose inner SQLite payload is already SQLCipher-encrypted) are uploaded to Google Drive; plaintext `.db` files never touch cloud storage.

### 2.5 Application File System, IPC & WebView2 Hardening
- **No Localhost HTTP Server:** All frontend-to-backend communication uses Wails 3 native WebView2 IPC bindings; zero open localhost ports.
- **Strict Content Security Policy (CSP):** Configure Wails 3 custom asset/window options with restrictive CSP (`default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; object-src 'none'; base-uri 'none'; frame-ancestors 'none'`). Disable WebView2 DevTools & context-menu inspect in production builds.
- **Native File Dialogs & Path Confinement:**
  - Frontend never passes arbitrary filesystem paths to Go directly for reading/writing outside native Wails OS file picker dialogs (`application.OpenFileDialog` / `application.SaveFileDialog`), OR Go validates selected paths against dialog receipts + canonical path cleaning (`filepath.Clean`) + extension allowlists (`.xlsx`, `.xls`, `.csv`, `.json`, `.png`, `.jpg`, `.pdf`, `.smsbak`) + size caps (50 MB uploads, 512 KB–2 MB logos with magic-byte validation).
- **Restricted File Permissions (Windows ACLs):** Set restrictive directory permissions (`AppData\Local\SalesMonitoringSystemNext\`) readable/writable only by current Windows user SID (`icacls` / Windows security descriptor via `golang.org/x/sys/windows`) on databases, logs, and backups.
- **Eliminate `document.write` & Unescaped XML:** Replace `TableExportService` / `reportExportService` print hacks with sanitized React print routes (`window.print()`) or Go-generated PDF files (`gofpdf` / `maroto` / `chromedp` forbidden? Use pure Go PDF library like `github.com/go-pdf/fpdf` or `johnfercher/maroto`). Replace `excelUtils.ts` string XML with backend Go `excelize` `.xlsx` generation.

### 2.5 Signed Updates & Supply-Chain Integrity
- Enforce SHA-256 hash verification + Authenticode / Ed25519 signature verification in Go `services/updater` before launching any Windows installer (`.msi`/`.exe`).
- Fail GitHub Actions CI on critical vulnerabilities in `govulncheck` and `npm audit --audit-level=high` (do not use `continue-on-error: true` on security gates).
- Ensure release pipeline produces signed Windows installer + signed manifest matching a single canonical workflow (`draft` -> QA verification -> publish).
