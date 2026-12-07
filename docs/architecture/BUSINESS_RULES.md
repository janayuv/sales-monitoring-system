# Business Rules — Sales Monitoring System

All rules below are derived directly from inspecting the original Rust backend and TypeScript frontend. Discrepancies and undocumented edge cases are flagged explicitly.

---

## 1. Constants & Tolerances (`src-tauri/src/config.rs` & Audit Services)

| Rule / Constant | Original Value | Source |
|---|---|---|
| Standard GST tolerance (Backend invoice/CN validation) | `0.05` INR (`GST_TOLERANCE`) | `src-tauri/src/config.rs` |
| Reconciliation tolerance (GSTR-1 & E-Invoice UI default) | `± 1.00` INR (user adjustable) | `Gstr1AuditTab.tsx:70`, `EInvoiceAuditTab.tsx:63` |
| Decimal precision (Currency display/export) | `2` decimal places (`DECIMAL_PRECISION`) | `config.rs`, `export_commands.rs` |
| Rate precision (Customer Price Master & Revisions) | `4` decimal places (`step="0.0001"`) | `CustomerDebitNotesTab.tsx` |
| Default Pagination Size | `50` rows | `config.rs` |
| Backup Reminder Threshold | `7` days (`BACKUP_INTERVAL_DAYS`) | `config.rs` |
| Max Upload File Size | `50 MB` (`MAX_UPLOAD_SIZE_BYTES`) | `config.rs` |
| Max Company Logo Size | `512 KB` (UI) / `2 MB` (`read_logo_as_data_url`) | `CompanyProfileForm.tsx`, `company_commands.rs` |
| Storage Date Format | `YYYY-MM-DD` (`%Y-%m-%d`) | `config.rs`, `utils/dates.rs` |

---

## 2. Financial Calculations & Rounding Rules

### 2.1 Invoice Line Items & Header Aggregation
1. Line **Assessable (Taxable) Value**: `round2(quantity * rate_pre_unit)`.
2. Line **Taxes**:
   - `cgst_amount = round2(assessable_value * cgst_rate / 100.0)`
   - `sgst_amount = round2(assessable_value * sgst_rate / 100.0)`
   - `igst_amount = round2(assessable_value * igst_rate / 100.0)`
3. Line **Total Value**: `assessable_value + cgst_amount + sgst_amount + igst_amount`.
4. **Mutual Exclusivity Guard**: An invoice line cannot have both Intra-state (`CGST > 0 || SGST > 0`) AND Inter-state (`IGST > 0`) tax simultaneously (`InvoiceEditModal.tsx:140`, `invoice_commands.rs`).
5. **Header Recompute**: Invoice `total_taxable`, `total_cgst`, `total_sgst`, `total_igst`, `total_value` are always recomputed as the sum of their `invoice_items` after import or edit (`v11` migration, `update_invoice_record`).

### 2.2 Credit Note Minor-Unit (Paise) Math & Original Bug
- **Frontend (`CreditNoteEditModal.tsx:43-58`) & DB (`v9`/`v13`):**
  - `rate_paise = Math.round(rate_pre_unit * 100)`
  - `assessable_paise = Math.round(quantity * rate_paise)`
  - `cgst_paise = Math.round(assessable_paise * cgst_rate / 100)` (half-up rounding per `float_to_paise`)
  - `sgst_paise = Math.round(assessable_paise * sgst_rate / 100)`
  - `igst_paise = Math.round(assessable_paise * igst_rate / 100)`
  - `total_paise = assessable_paise + cgst_paise + sgst_paise + igst_paise`
- **Original Backend Bug (`credit_note_validator.rs:161-173`):** `validate_controlled_edit` rounds `assessable * cgst_rate / 100.0` with `.round()` in **rupees** instead of paise! In Go vNext, all tax computations MUST use deterministic integer paise math consistently across service, validator, and UI.

### 2.3 Customer Retrospective Price Revision & Debit Note Math
- Unit rate difference: `diff = new_price - old_price` (supports up to 4 decimals in master/revision inputs).
- Recoverable quantity per invoice line: `max_recoverable = invoice_item.quantity - SUM(active_or_posted_debit_note_map.recovered_qty)`. Lines marked `'Cancelled'` in `customer_debit_note_invoice_map` release their quantity back into the recoverable pool.
- `assessable_difference_paise = round_half_up(recovered_qty * diff * 100)`.
- Taxes (`cgst_paise`, `sgst_paise`, `igst_paise`) follow the original invoice's tax rates (`cgst_rate`, `sgst_rate`, `igst_rate`).
- **Automated Double-Entry Journal (`customer_debit_note_journal_entries`):**
  - Debit: `Accounts Receivable (Customer)` = `total_value` (in paise)
  - Credit: `Sales Price Revision Recovery` = `total_taxable`
  - Credit: `CGST Output`, `SGST Output`, `IGST Output` (if `> 0`)
- When lines are removed via `update_customer_debit_note_lines`, totals, recovery case, and journal entries are atomically recalculated inside one transaction.

---

## 3. Invoice Status Lifecycle & Mutation Rules

- **Allowed Statuses:** `'Imported'`, `'Draft'`, `'Verified'`, `'Posted'`, `'Cancelled'`, `'Credit Note Generated'`, `'Debit Note Generated'`, `'Closed'`.
- **Report Inclusion Policy (`reports/constants.rs`, `CategoryWiseReportTab`, `HsnWiseReportTab`):**
  - **Included by default (Active Sales):** `Imported`, `Verified`, `Posted`, `Credit Note Generated`, `Debit Note Generated`, `Closed`.
  - **Excluded by default:** `Draft`, `Cancelled` (unless `"Include Cancelled"` toggle is enabled).
- **Bulk Verify (`bulk_verify_invoices`):** Only eligible unverified rows (`Imported`, `Draft`) transition to `Verified`, returning `{ batch_id, updated, skipped, failed, execution_time_ms }`.
- **Edit Eligibility (`validate_invoice_edit_eligibility` / `update_invoice_record`):**
  - `invoice_number` and `invoice_date` are strictly immutable.
  - Optimistic concurrency checks `expected_version == invoices.version` and increments `version` on update.
  - Mandatory `edit_reason` required and written to `audit_log`.
- **Delete Guard (`delete_invoice_record`):** Cannot delete invoices in `Verified`/`Posted`/`Closed`, nor invoices referenced by non-deleted Credit Notes or non-cancelled Debit Notes.

---

## 4. Credit Note State Machine & Controls

1. **Creation:** Generated against an invoice; snapshots 17 frozen company, customer, POS, and item attributes (`v9`) so later master edits do not retroactively alter printed statutory vouchers.
2. **Workflow Transitions:**
   - `Draft` -> `Review` (`submit_credit_note_for_review`)
   - `Review` -> `Approved` (`approve_credit_note_record`) OR `Review` -> `Draft` (`reject_credit_note_to_draft`)
3. **Edit Bounds (`CreditNoteEditModal` / `CreditNoteValidator`):**
   - `credit_note_number` <= 50 chars matching `[A-Za-z0-9/_-]+`; `reason` required <= 500 chars; `remarks` <= 1000 chars.
   - Line `quantity <= original_quantity` (+`1e-6` tolerance) and `total_value <= original_line_total` (+`₹0.01` tolerance).
   - Combined credit across multiple CNs for the same invoice line cannot exceed invoiced quantity/value.
   - Optimistic lock on `revision_no`.
4. **Soft Delete & Restore:**
   - Requires exact typed `credit_note_number` confirmation in UI.
   - Sets `is_deleted = 1` and reverts associated invoice status back to `Cancelled` (or pre-CN state). Can be restored (`restore_credit_note_record`).
5. **Print Watermarks & Audit:**
   - `is_deleted` -> `DELETED`; `Draft` -> `DRAFT`; `Review` -> `UNDER REVIEW`; `Approved & print_count == 0` -> `ORIGINAL`; `Approved & print_count > 0` -> `REPRINT #<N>`.
   - Printing logs `PreviewOpened` or increments `print_count` on `PrintDialogInvoked`.

---

## 5. Customer Debit Note State Machine

- **Statuses:** `Created` / `Draft` -> `Verified` -> `Approved` -> `Posted` -> `Locked` | `Cancelled`.
- **Editable Statuses (`update_customer_debit_note_lines`):** `Created`, `Draft`, `Verified`, `Approved`. **Blocked** once `Posted`, `Locked`, or `Cancelled`.
- **Zero-Line Guard:** Editing cannot remove all lines (must retain `>= 1` active line; user must use `cancel_customer_debit_note` instead).
- **Cancellation:** Marks DN + all mapping rows `Cancelled`, releases `recovered_qty` for future simulations, logs `customer_debit_note_events`.
- **Idempotency:** `generate_customer_debit_note` accepts an `idempotency_key` preventing duplicate submissions.

---

## 6. ERP Sales & Customer Master Import Rules

### 6.1 ERP Invoice Import (`import_service.rs`)
1. **Hash Deduplication:** Computes SHA-256 of the source file (`import_batches.file_hash`).
2. **Append Mode:** Rejects files whose SHA-256 already succeeded (`Duplicate` status in preview, blocks accidental double-import).
3. **ReSync Mode (`ImportMode::ReSync`):**
   - Triggered explicitly by user via `ReSyncConfirmModal`.
   - Matches existing invoices by `invoice_number` and existing items by `(invoice_number, part_code)` — **preserving `invoice_items.id`** so foreign keys in Credit Notes and Debit Notes remain intact.
   - **Never deletes** invoices in the database that are absent from a partial spreadsheet upload.
   - Recomputes header totals and `summary_*` rollups atomically.
4. **Auto-Master Creation:** Unknown Customers (code + name), Suppliers, HSN codes, and Items discovered in a valid ERP sheet are auto-inserted as minimal records (marking new Customers `"Needs Tally name"` until enriched).

### 6.2 HSN Recovery Rules (`hsn_recovery_service.rs`)
- Never assigns a hardcoded fallback HSN (like `8708.99.00`).
- Matches source Excel rows to `invoice_items` using strict 3-tier determinism:
  1. Exact `(part_code + quantity + assessable_value)`
  2. Exact `(part_code)` when unambiguous
  3. Exact `(quantity + assessable_value)` when unambiguous
- Preserves distinct HSN codes when the **same `part_code`** is sold under multiple HSNs across different transactions (`invoice_items.hsn_code` in `v14`).

### 6.3 Customer Master Import (`customer_import_service.rs`)
- Fixed-column `.xlsx`/`.xls`/`.csv` format (downloadable template).
- Dedup key: `customer_code`.
- **Non-Destructive Partial Update:** Blank cells in uploaded spreadsheet do **not** erase existing non-null columns in `customers`.
- Derived `match_status`: `"Needs Tally name"` -> `"Incomplete"` (missing `gstin`, `address1`, or `state_code`) -> `"Complete"`.

---

## 7. Reporting, Tally & Export Rules

- **Category Report:** Aggregates by `customer_categories` (incl. `"Uncategorized"`). Supports 3-level drill-down (`Category -> Customer -> Invoices`).
- **HSN Report & GSTR-1 Table 12:** Groups by transaction-level `(hsn_code, uom_code, gst_rate)` (`COALESCE(ii.hsn_code, i.hsn_code, 'UNASSIGNED')`). Maps UOMs to GST portal UQC formats (`NOS` -> `NOS-NUMBERS`, `PCS` -> `PCS-PIECES`, `KGS` -> `KGS-KILOGRAMS`, etc.).
- **Tally Export Rules (`export_commands.rs`, `export_service.rs`):**
  - Ledger naming derived from tax rate (e.g., `Sales @ 18%`, `CGST Output @ 9%`).
  - Missing customer GSTIN outputs `"URP"`; 2-digit state codes zero-padded; HSN cleaned to `4–8` digits.
  - Voucher number formats using `prefix` + invoice number (`37` register prefix configurable).
  - *Discrepancy (`BUG-07`):* Confirm whether `split_multi_rate` should merge into one Tally voucher per invoice (current backend code) or split multi-rate lines into letter suffixes (`372076`, `372076A` per UI description).

---

## 8. Audit Modules Rules (Currently Client-Side TS)

- **E-Invoice Audit (`einvoiceAuditService.ts`):** Matches books vs IRP by normalized document number; validates `64-char` hex IRN; classifies `MATCHED`, `IRN_MISSING_IN_BOOKS`, `PENDING_IRN_GENERATION` (Rule 48(4) exposure), `IRP_ONLY`, `CANCELLED_MISMATCH`, `VALUE_MISMATCH`, `GST_MISMATCH`, `DUPLICATE`.
- **GSTR-1 Audit (`gstr1AuditService.ts`):** Matches books vs GSTR-1 portal JSON/CSV; flags `VALUE_MISMATCH`, `GST_HEAD_MISMATCH` (IGST vs CGST+SGST), `BOOKS_ONLY`, `GSTR1_ONLY`, `CANCELLED_MISMATCH`, `DUPLICATE`; computes unfiled tax risk vs excess portal liability.
- **Professional CA Audit (`professionalAuditService.ts`):** Validates GSTIN regex + Mod-36 checksum; checks consecutive invoice sequence gaps, duplicate numbers, chronological date inversions, abnormal GST rates (`∉ {0, 0.1, 0.25, 1, 1.5, 3, 5, 6, 7.5, 12, 18, 28}`), bunching (`45,000 <= value < 50,000`), POS vs tax head conflicts, and Benford's Law first-digit MAD score -> derives Audit Opinion (`CLEAN`, `QUALIFIED`, etc.).

---

## 9. Uncertainties / Clarifications Needed Before Phase 1

1. **Duplicate `part_code` within same invoice during ReSync (`production_verification_tests.rs::test_04`):** Current ReSync matches on `(invoice_number, part_code)`. If an invoice legitimately has two line items with the same `part_code` (e.g., different batches/rates), how should ReSync disambiguate them? *(Recommend composite key `(invoice_number, part_code, line_index_or_rate)` after validating real customer spreadsheets.)*
2. **Tally `split_multi_rate` Specification:** Confirm intended behavior: merge vs suffix split (`A`, `B`) when an invoice contains mixed GST slabs (e.g., 12% + 18%).
3. **Credit Note Delete Permission Post-Approval:** Confirm whether `Approved` credit notes may be soft-deleted by Admin only or never deleted once approved/exported for E-Invoice/GSTR-1.
4. **Hardcoded GSTIN in Audit Certificates:** Confirm `Gstr1AuditTab`, `EInvoiceAuditTab`, and `ProfessionalAuditTab` should dynamically pull `company_profile.gstin` (removing `"33AAAAA0000A1Z5"`).
5. **Customer Revision Payment Status Updates:** Confirm exact status transition upon full payment of a Customer Debit Note (e.g., stays `Posted` / updates `payment_status` vs transitioning to `Closed`/`Paid`).
