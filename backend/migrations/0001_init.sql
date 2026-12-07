-- Sales Monitoring System Next — Initial Clean SQLCipher 4 Schema (v1)
-- All financial totals use INTEGER minor units (paise = 1/100 INR).
-- Unit rates & quantities use INTEGER fixed-point 1e-4 (_e4).
-- Tax percentages use INTEGER basis points (bps: 1800 = 18.00%).

PRAGMA foreign_keys = ON;

-- ---------------------------------------------------------------------------
-- 1. Authentication & Authorization
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS users (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    username        TEXT NOT NULL UNIQUE,
    display_name    TEXT NOT NULL,
    password_hash   TEXT NOT NULL,
    role            TEXT NOT NULL CHECK (role IN ('Admin', 'Accountant', 'Auditor', 'Viewer')),
    is_active       INTEGER NOT NULL DEFAULT 1 CHECK (is_active IN (0, 1)),
    failed_attempts INTEGER NOT NULL DEFAULT 0,
    locked_until    TEXT,
    last_login_at   TEXT,
    created_at      TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at      TEXT NOT NULL DEFAULT (datetime('now'))
);

-- ---------------------------------------------------------------------------
-- 2. Reference & Configuration Masters
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS states (
    state_code     TEXT PRIMARY KEY,
    state_name     TEXT NOT NULL,
    gst_state_name TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS currencies (
    currency_code TEXT PRIMARY KEY,
    currency_name TEXT NOT NULL,
    symbol        TEXT NOT NULL,
    is_base       INTEGER NOT NULL DEFAULT 0 CHECK (is_base IN (0, 1))
);

CREATE TABLE IF NOT EXISTS financial_years (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    fy_label   TEXT NOT NULL UNIQUE,
    start_date TEXT NOT NULL,
    end_date   TEXT NOT NULL,
    is_active  INTEGER NOT NULL DEFAULT 0 CHECK (is_active IN (0, 1))
);

CREATE TABLE IF NOT EXISTS gst_rates (
    id        INTEGER PRIMARY KEY AUTOINCREMENT,
    rate_bps  INTEGER NOT NULL UNIQUE,
    cgst_bps  INTEGER NOT NULL,
    sgst_bps  INTEGER NOT NULL,
    igst_bps  INTEGER NOT NULL,
    is_active INTEGER NOT NULL DEFAULT 1 CHECK (is_active IN (0, 1))
);

CREATE TABLE IF NOT EXISTS hsn_master (
    hsn_code         TEXT PRIMARY KEY,
    description      TEXT,
    default_gst_bps  INTEGER NOT NULL DEFAULT 1800,
    uom              TEXT NOT NULL DEFAULT 'NOS'
);

CREATE TABLE IF NOT EXISTS uoms (
    uom_code TEXT PRIMARY KEY,
    uom_name TEXT NOT NULL,
    uqc_code TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS customer_categories (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    name       TEXT NOT NULL UNIQUE,
    created_at TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE IF NOT EXISTS company_profile (
    id           INTEGER PRIMARY KEY CHECK (id = 1),
    company_name TEXT,
    legal_name   TEXT,
    gstin        TEXT,
    pan          TEXT,
    address1     TEXT,
    address2     TEXT,
    location     TEXT,
    pincode      TEXT,
    state_code   TEXT,
    phone        TEXT,
    email        TEXT,
    logo         TEXT,
    updated_at   TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE IF NOT EXISTS app_settings (
    key        TEXT PRIMARY KEY,
    value      TEXT NOT NULL,
    updated_at TEXT NOT NULL DEFAULT (datetime('now'))
);

-- ---------------------------------------------------------------------------
-- 3. Parties & Item Catalog
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS suppliers (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    supplier_code TEXT NOT NULL UNIQUE,
    supplier_name TEXT NOT NULL,
    gstin         TEXT,
    state_code    TEXT REFERENCES states (state_code),
    address       TEXT,
    created_at    TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE IF NOT EXISTS customers (
    id                  INTEGER PRIMARY KEY AUTOINCREMENT,
    customer_code       TEXT NOT NULL UNIQUE,
    report_name         TEXT NOT NULL,
    tally_customer_name TEXT,
    legal_name          TEXT,
    gstin               TEXT,
    address1            TEXT,
    address2            TEXT,
    location            TEXT,
    pincode             TEXT,
    state_code          TEXT,
    place_of_supply     TEXT,
    phone               TEXT,
    email               TEXT,
    category_id         INTEGER REFERENCES customer_categories (id) ON DELETE SET NULL,
    remarks             TEXT,
    status              TEXT NOT NULL DEFAULT 'Approved' CHECK (status IN ('Approved', 'Pending_Review')),
    created_at          TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at          TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE INDEX IF NOT EXISTS idx_customers_code ON customers (customer_code);
CREATE INDEX IF NOT EXISTS idx_customers_category ON customers (category_id);

CREATE TABLE IF NOT EXISTS items (
    id               INTEGER PRIMARY KEY AUTOINCREMENT,
    part_code        TEXT NOT NULL UNIQUE,
    part_name        TEXT NOT NULL,
    hsn_code         TEXT REFERENCES hsn_master (hsn_code),
    uom_code         TEXT NOT NULL DEFAULT 'NOS' REFERENCES uoms (uom_code),
    supplier_id      INTEGER REFERENCES suppliers (id) ON DELETE SET NULL,
    default_gst_bps  INTEGER NOT NULL DEFAULT 1800,
    default_rate_e4  INTEGER NOT NULL DEFAULT 0,
    created_at       TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at       TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE INDEX IF NOT EXISTS idx_items_part_code ON items (part_code);
CREATE INDEX IF NOT EXISTS idx_items_hsn ON items (hsn_code);

CREATE TABLE IF NOT EXISTS item_price_history (
    id             INTEGER PRIMARY KEY AUTOINCREMENT,
    item_id        INTEGER NOT NULL REFERENCES items (id) ON DELETE CASCADE,
    old_rate_e4    INTEGER NOT NULL,
    new_rate_e4    INTEGER NOT NULL,
    effective_from TEXT NOT NULL,
    changed_by     TEXT NOT NULL,
    created_at     TEXT NOT NULL DEFAULT (datetime('now'))
);

-- ---------------------------------------------------------------------------
-- 4. Import Templates, Batches & Validation Exceptions
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS import_templates (
    id                   INTEGER PRIMARY KEY AUTOINCREMENT,
    template_name        TEXT NOT NULL UNIQUE,
    source_type          TEXT NOT NULL DEFAULT 'erp_sales_report',
    header_row_index     INTEGER NOT NULL DEFAULT 1,
    data_start_row_index INTEGER NOT NULL DEFAULT 2,
    created_at           TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE IF NOT EXISTS import_template_mappings (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    template_id   INTEGER NOT NULL REFERENCES import_templates (id) ON DELETE CASCADE,
    source_column TEXT NOT NULL,
    target_field  TEXT NOT NULL,
    is_required   INTEGER NOT NULL DEFAULT 0 CHECK (is_required IN (0, 1))
);

CREATE TABLE IF NOT EXISTS import_batches (
    id                INTEGER PRIMARY KEY AUTOINCREMENT,
    batch_uuid        TEXT NOT NULL UNIQUE,
    source_type       TEXT NOT NULL CHECK (source_type IN ('erp_sales_report', 'gstr1_report', 'customer_master')),
    file_name         TEXT NOT NULL,
    file_hash         TEXT NOT NULL,
    import_mode       TEXT NOT NULL DEFAULT 'Append' CHECK (import_mode IN ('Append', 'ReSync')),
    row_count         INTEGER NOT NULL DEFAULT 0,
    inserted_count    INTEGER NOT NULL DEFAULT 0,
    updated_count     INTEGER NOT NULL DEFAULT 0,
    error_count       INTEGER NOT NULL DEFAULT 0,
    total_value_paise INTEGER NOT NULL DEFAULT 0,
    status            TEXT NOT NULL CHECK (status IN ('Preview', 'Committed', 'Failed', 'RolledBack')),
    imported_by       TEXT NOT NULL,
    created_at        TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE INDEX IF NOT EXISTS idx_import_batches_hash ON import_batches (file_hash);

CREATE TABLE IF NOT EXISTS validation_exceptions (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    batch_id      INTEGER NOT NULL REFERENCES import_batches (id) ON DELETE CASCADE,
    row_number    INTEGER NOT NULL,
    severity      TEXT NOT NULL CHECK (severity IN ('Error', 'Warning')),
    field_name    TEXT,
    message       TEXT NOT NULL,
    raw_snippet   TEXT,
    created_at    TEXT NOT NULL DEFAULT (datetime('now'))
);

-- ---------------------------------------------------------------------------
-- 5. Sales Invoices & Line Items
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS invoices (
    id                 INTEGER PRIMARY KEY AUTOINCREMENT,
    invoice_number     TEXT NOT NULL UNIQUE,
    invoice_date       TEXT NOT NULL,
    customer_id        INTEGER NOT NULL REFERENCES customers (id) ON DELETE RESTRICT,
    supplier_id        INTEGER REFERENCES suppliers (id) ON DELETE SET NULL,
    financial_year_id  INTEGER REFERENCES financial_years (id) ON DELETE SET NULL,
    import_batch_id    INTEGER REFERENCES import_batches (id) ON DELETE SET NULL,
    place_of_supply    TEXT,
    reverse_charge     TEXT NOT NULL DEFAULT 'N' CHECK (reverse_charge IN ('Y', 'N')),
    invoice_type       TEXT NOT NULL DEFAULT 'Regular B2B',
    irn                TEXT,
    irn_date           TEXT,
    status             TEXT NOT NULL DEFAULT 'Imported' CHECK (status IN (
        'Imported', 'Draft', 'Verified', 'Posted', 'Cancelled',
        'Credit Note Generated', 'Debit Note Generated', 'Closed'
    )),
    version            INTEGER NOT NULL DEFAULT 1,
    total_taxable_paise INTEGER NOT NULL DEFAULT 0,
    total_cgst_paise    INTEGER NOT NULL DEFAULT 0,
    total_sgst_paise    INTEGER NOT NULL DEFAULT 0,
    total_igst_paise    INTEGER NOT NULL DEFAULT 0,
    total_cess_paise    INTEGER NOT NULL DEFAULT 0,
    total_value_paise   INTEGER NOT NULL DEFAULT 0,
    created_at         TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at         TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE INDEX IF NOT EXISTS idx_invoices_date_status ON invoices (invoice_date, status);
CREATE INDEX IF NOT EXISTS idx_invoices_customer ON invoices (customer_id);
CREATE INDEX IF NOT EXISTS idx_invoices_status ON invoices (status);
CREATE INDEX IF NOT EXISTS idx_invoices_fy ON invoices (financial_year_id);

CREATE TABLE IF NOT EXISTS invoice_items (
    id               INTEGER PRIMARY KEY AUTOINCREMENT,
    invoice_number   TEXT NOT NULL REFERENCES invoices (invoice_number) ON DELETE CASCADE ON UPDATE CASCADE,
    item_id          INTEGER REFERENCES items (id) ON DELETE SET NULL,
    part_code        TEXT NOT NULL,
    description      TEXT,
    hsn_code         TEXT,
    uom_code         TEXT NOT NULL DEFAULT 'NOS',
    quantity_e4      INTEGER NOT NULL,
    rate_pre_unit_e4 INTEGER NOT NULL,
    assessable_paise INTEGER NOT NULL,
    cgst_bps         INTEGER NOT NULL DEFAULT 0,
    cgst_paise       INTEGER NOT NULL DEFAULT 0,
    sgst_bps         INTEGER NOT NULL DEFAULT 0,
    sgst_paise       INTEGER NOT NULL DEFAULT 0,
    igst_bps         INTEGER NOT NULL DEFAULT 0,
    igst_paise       INTEGER NOT NULL DEFAULT 0,
    cess_paise       INTEGER NOT NULL DEFAULT 0,
    total_paise      INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_invoice_items_inv ON invoice_items (invoice_number);
CREATE INDEX IF NOT EXISTS idx_invoice_items_part_hsn ON invoice_items (part_code, hsn_code);
CREATE INDEX IF NOT EXISTS idx_invoice_items_hsn ON invoice_items (hsn_code);

-- ---------------------------------------------------------------------------
-- 6. Customer Credit Notes (Frozen Snapshots & Integer Paise)
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS credit_notes (
    id                      INTEGER PRIMARY KEY AUTOINCREMENT,
    credit_note_number      TEXT NOT NULL UNIQUE,
    invoice_number          TEXT NOT NULL REFERENCES invoices (invoice_number) ON DELETE RESTRICT,
    customer_id             INTEGER NOT NULL REFERENCES customers (id) ON DELETE RESTRICT,
    credit_note_date        TEXT NOT NULL,
    status                  TEXT NOT NULL DEFAULT 'Draft' CHECK (status IN ('Draft', 'Review', 'Approved')),
    reason                  TEXT,
    remarks                 TEXT,
    revision_no             INTEGER NOT NULL DEFAULT 1,
    snapshot_version        INTEGER NOT NULL DEFAULT 1,
    is_deleted              INTEGER NOT NULL DEFAULT 0 CHECK (is_deleted IN (0, 1)),
    deleted_at              TEXT,
    deleted_by              TEXT,
    submitted_at            TEXT,
    submitted_by            TEXT,
    approved_at             TEXT,
    approved_by             TEXT,
    print_count             INTEGER NOT NULL DEFAULT 0,
    frozen_company_name     TEXT,
    frozen_company_address  TEXT,
    frozen_company_gstin    TEXT,
    frozen_company_pan      TEXT,
    frozen_customer_name    TEXT,
    frozen_customer_address TEXT,
    frozen_customer_gstin   TEXT,
    frozen_customer_pan     TEXT,
    frozen_customer_state   TEXT,
    frozen_customer_pincode TEXT,
    frozen_place_of_supply  TEXT,
    frozen_currency         TEXT NOT NULL DEFAULT 'INR',
    created_by              TEXT NOT NULL,
    created_at              TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at              TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE INDEX IF NOT EXISTS idx_credit_notes_inv ON credit_notes (invoice_number);
CREATE INDEX IF NOT EXISTS idx_credit_notes_deleted ON credit_notes (is_deleted);

CREATE TABLE IF NOT EXISTS credit_note_items (
    id                    INTEGER PRIMARY KEY AUTOINCREMENT,
    credit_note_number    TEXT NOT NULL REFERENCES credit_notes (credit_note_number) ON DELETE CASCADE ON UPDATE CASCADE,
    invoice_item_id       INTEGER NOT NULL REFERENCES invoice_items (id) ON DELETE RESTRICT,
    part_code             TEXT NOT NULL,
    frozen_unit_of_measure TEXT NOT NULL DEFAULT 'NOS',
    quantity_e4           INTEGER NOT NULL,
    rate_pre_unit_paise   INTEGER NOT NULL,
    assessable_paise      INTEGER NOT NULL,
    cgst_bps              INTEGER NOT NULL DEFAULT 0,
    cgst_paise            INTEGER NOT NULL DEFAULT 0,
    sgst_bps              INTEGER NOT NULL DEFAULT 0,
    sgst_paise            INTEGER NOT NULL DEFAULT 0,
    igst_bps              INTEGER NOT NULL DEFAULT 0,
    igst_paise            INTEGER NOT NULL DEFAULT 0,
    total_paise           INTEGER NOT NULL,
    original_quantity_e4  INTEGER NOT NULL,
    original_rate_paise   INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_cn_items_cn ON credit_note_items (credit_note_number);
CREATE INDEX IF NOT EXISTS idx_cn_items_inv_item ON credit_note_items (invoice_item_id);

-- ---------------------------------------------------------------------------
-- 7. Customer Retrospective Price Revisions & Customer Debit Notes
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS customer_price_master (
    id               INTEGER PRIMARY KEY AUTOINCREMENT,
    customer_id      INTEGER NOT NULL REFERENCES customers (id) ON DELETE CASCADE,
    part_number      TEXT NOT NULL,
    part_description TEXT,
    current_price_e4 INTEGER NOT NULL,
    effective_date   TEXT NOT NULL,
    effective_to     TEXT,
    is_active        INTEGER NOT NULL DEFAULT 1 CHECK (is_active IN (0, 1)),
    updated_by       TEXT NOT NULL,
    created_at       TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at       TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE INDEX IF NOT EXISTS idx_cpm_cust_part ON customer_price_master (customer_id, part_number, is_active);

CREATE TABLE IF NOT EXISTS customer_price_history (
    id             INTEGER PRIMARY KEY AUTOINCREMENT,
    customer_id    INTEGER NOT NULL REFERENCES customers (id) ON DELETE CASCADE,
    part_number    TEXT NOT NULL,
    old_price_e4   INTEGER NOT NULL,
    new_price_e4   INTEGER NOT NULL,
    effective_date TEXT NOT NULL,
    changed_by     TEXT NOT NULL,
    created_at     TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE IF NOT EXISTS customer_price_revisions (
    id             INTEGER PRIMARY KEY AUTOINCREMENT,
    revision_no    TEXT NOT NULL UNIQUE,
    customer_id    INTEGER NOT NULL REFERENCES customers (id) ON DELETE RESTRICT,
    effective_from TEXT NOT NULL,
    customer_po    TEXT,
    customer_ref   TEXT,
    remarks        TEXT,
    status         TEXT NOT NULL DEFAULT 'Draft',
    created_by     TEXT NOT NULL,
    created_at     TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE IF NOT EXISTS customer_price_revision_items (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    revision_id   INTEGER NOT NULL REFERENCES customer_price_revisions (id) ON DELETE CASCADE,
    part_number   TEXT NOT NULL,
    old_price_e4  INTEGER NOT NULL,
    new_price_e4  INTEGER NOT NULL,
    difference_e4 INTEGER NOT NULL,
    price_source  TEXT NOT NULL DEFAULT 'Manual',
    remarks       TEXT
);

CREATE TABLE IF NOT EXISTS customer_revision_documents (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    revision_id INTEGER NOT NULL REFERENCES customer_price_revisions (id) ON DELETE CASCADE,
    file_name   TEXT NOT NULL,
    file_path   TEXT NOT NULL,
    created_at  TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE IF NOT EXISTS customer_recovery_cases (
    id                     INTEGER PRIMARY KEY AUTOINCREMENT,
    case_no                TEXT NOT NULL UNIQUE,
    customer_id            INTEGER NOT NULL REFERENCES customers (id) ON DELETE RESTRICT,
    revision_id            INTEGER REFERENCES customer_price_revisions (id) ON DELETE SET NULL,
    period_from            TEXT NOT NULL,
    period_to              TEXT NOT NULL,
    total_taxable_paise    INTEGER NOT NULL DEFAULT 0,
    total_gst_paise        INTEGER NOT NULL DEFAULT 0,
    total_recoverable_paise INTEGER NOT NULL DEFAULT 0,
    status                 TEXT NOT NULL DEFAULT 'Open',
    created_at             TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE IF NOT EXISTS customer_debit_notes (
    id                      INTEGER PRIMARY KEY AUTOINCREMENT,
    debit_note_no           TEXT NOT NULL UNIQUE,
    annexure_no             TEXT NOT NULL UNIQUE,
    customer_id             INTEGER NOT NULL REFERENCES customers (id) ON DELETE RESTRICT,
    revision_id             INTEGER REFERENCES customer_price_revisions (id) ON DELETE SET NULL,
    case_id                 INTEGER REFERENCES customer_recovery_cases (id) ON DELETE SET NULL,
    debit_note_date         TEXT NOT NULL,
    period_from             TEXT NOT NULL,
    period_to               TEXT NOT NULL,
    reference               TEXT,
    currency                TEXT NOT NULL DEFAULT 'INR',
    exchange_rate_e4        INTEGER NOT NULL DEFAULT 10000,
    remarks                 TEXT,
    idempotency_key         TEXT UNIQUE,
    status                  TEXT NOT NULL DEFAULT 'Created' CHECK (status IN (
        'Created', 'Draft', 'Verified', 'Approved', 'Posted', 'Locked', 'Cancelled'
    )),
    total_taxable_paise     INTEGER NOT NULL DEFAULT 0,
    total_cgst_paise        INTEGER NOT NULL DEFAULT 0,
    total_sgst_paise        INTEGER NOT NULL DEFAULT 0,
    total_igst_paise        INTEGER NOT NULL DEFAULT 0,
    total_value_paise       INTEGER NOT NULL DEFAULT 0,
    paid_amount_paise       INTEGER NOT NULL DEFAULT 0,
    outstanding_amount_paise INTEGER NOT NULL DEFAULT 0,
    frozen_company_name     TEXT,
    frozen_company_address  TEXT,
    frozen_company_gstin    TEXT,
    frozen_company_pan      TEXT,
    frozen_customer_name    TEXT,
    frozen_customer_gstin   TEXT,
    frozen_customer_address TEXT,
    frozen_customer_state   TEXT,
    created_by              TEXT NOT NULL,
    created_at              TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at              TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE IF NOT EXISTS customer_debit_note_invoice_map (
    id                        INTEGER PRIMARY KEY AUTOINCREMENT,
    debit_note_id             INTEGER NOT NULL REFERENCES customer_debit_notes (id) ON DELETE CASCADE,
    invoice_id                INTEGER NOT NULL,
    invoice_item_id           INTEGER NOT NULL,
    invoice_number            TEXT NOT NULL,
    invoice_date              TEXT NOT NULL,
    part_code                 TEXT NOT NULL,
    frozen_part_description   TEXT,
    recovered_qty_e4          INTEGER NOT NULL,
    rate_pre_unit_e4          INTEGER NOT NULL,
    new_price_e4              INTEGER NOT NULL,
    difference_e4             INTEGER NOT NULL,
    assessable_diff_paise     INTEGER NOT NULL,
    gst_type                  TEXT NOT NULL,
    cgst_bps                  INTEGER NOT NULL DEFAULT 0,
    cgst_paise                INTEGER NOT NULL DEFAULT 0,
    sgst_bps                  INTEGER NOT NULL DEFAULT 0,
    sgst_paise                INTEGER NOT NULL DEFAULT 0,
    igst_bps                  INTEGER NOT NULL DEFAULT 0,
    igst_paise                INTEGER NOT NULL DEFAULT 0,
    total_diff_paise          INTEGER NOT NULL,
    status                    TEXT NOT NULL DEFAULT 'Active' CHECK (status IN ('Active', 'Cancelled'))
);

CREATE INDEX IF NOT EXISTS idx_cdn_map_dn ON customer_debit_note_invoice_map (debit_note_id, status);
CREATE INDEX IF NOT EXISTS idx_cdn_map_inv_item ON customer_debit_note_invoice_map (invoice_item_id, status);

CREATE TABLE IF NOT EXISTS customer_debit_note_events (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    debit_note_id INTEGER NOT NULL REFERENCES customer_debit_notes (id) ON DELETE CASCADE,
    event_type    TEXT NOT NULL,
    details       TEXT,
    actor         TEXT NOT NULL,
    created_at    TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE IF NOT EXISTS customer_debit_note_approvals (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    debit_note_id INTEGER NOT NULL REFERENCES customer_debit_notes (id) ON DELETE CASCADE,
    action        TEXT NOT NULL,
    comments      TEXT,
    actor         TEXT NOT NULL,
    created_at    TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE IF NOT EXISTS customer_debit_note_journal_entries (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    debit_note_id INTEGER NOT NULL REFERENCES customer_debit_notes (id) ON DELETE CASCADE,
    account_code  TEXT NOT NULL,
    account_name  TEXT NOT NULL,
    debit_paise   INTEGER NOT NULL DEFAULT 0,
    credit_paise  INTEGER NOT NULL DEFAULT 0,
    narration     TEXT,
    created_at    TEXT NOT NULL DEFAULT (datetime('now'))
);

-- ---------------------------------------------------------------------------
-- 8. Rollup Summaries & System Telemetry
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS summary_monthly_sales (
    year_month          TEXT PRIMARY KEY,
    invoice_count       INTEGER NOT NULL DEFAULT 0,
    total_taxable_paise INTEGER NOT NULL DEFAULT 0,
    total_cgst_paise    INTEGER NOT NULL DEFAULT 0,
    total_sgst_paise    INTEGER NOT NULL DEFAULT 0,
    total_igst_paise    INTEGER NOT NULL DEFAULT 0,
    total_value_paise   INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS summary_customer_sales (
    customer_id         INTEGER PRIMARY KEY REFERENCES customers (id) ON DELETE CASCADE,
    invoice_count       INTEGER NOT NULL DEFAULT 0,
    total_taxable_paise INTEGER NOT NULL DEFAULT 0,
    total_value_paise   INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS summary_supplier_sales (
    supplier_id         INTEGER PRIMARY KEY REFERENCES suppliers (id) ON DELETE CASCADE,
    invoice_count       INTEGER NOT NULL DEFAULT 0,
    total_taxable_paise INTEGER NOT NULL DEFAULT 0,
    total_value_paise   INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS audit_log (
    id             INTEGER PRIMARY KEY AUTOINCREMENT,
    timestamp      TEXT NOT NULL DEFAULT (datetime('now')),
    actor_user_id  INTEGER REFERENCES users (id) ON DELETE SET NULL,
    actor_username TEXT NOT NULL,
    user_action    TEXT NOT NULL,
    table_name     TEXT NOT NULL,
    record_id      TEXT NOT NULL,
    old_value      TEXT,
    new_value      TEXT
);

CREATE INDEX IF NOT EXISTS idx_audit_log_table_rec ON audit_log (table_name, record_id);

CREATE TABLE IF NOT EXISTS application_logs (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    timestamp  TEXT NOT NULL DEFAULT (datetime('now')),
    level      TEXT NOT NULL,
    component  TEXT NOT NULL,
    message    TEXT NOT NULL,
    details    TEXT
);

CREATE TABLE IF NOT EXISTS background_jobs (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    job_type    TEXT NOT NULL,
    status      TEXT NOT NULL,
    progress    INTEGER NOT NULL DEFAULT 0,
    payload     TEXT,
    result      TEXT,
    created_at  TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at  TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE IF NOT EXISTS saved_filters (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    module      TEXT NOT NULL,
    filter_name TEXT NOT NULL,
    filter_json TEXT NOT NULL,
    created_at  TEXT NOT NULL DEFAULT (datetime('now'))
);

-- ---------------------------------------------------------------------------
-- 9. Initial Seed Data
-- ---------------------------------------------------------------------------
INSERT OR IGNORE INTO states (state_code, state_name, gst_state_name) VALUES
('01', 'Jammu and Kashmir', '01-Jammu and Kashmir'),
('02', 'Himachal Pradesh', '02-Himachal Pradesh'),
('03', 'Punjab', '03-Punjab'),
('04', 'Chandigarh', '04-Chandigarh'),
('05', 'Uttarakhand', '05-Uttarakhand'),
('06', 'Haryana', '06-Haryana'),
('07', 'Delhi', '07-Delhi'),
('08', 'Rajasthan', '08-Rajasthan'),
('09', 'Uttar Pradesh', '09-Uttar Pradesh'),
('10', 'Bihar', '10-Bihar'),
('11', 'Sikkim', '11-Sikkim'),
('12', 'Arunachal Pradesh', '12-Arunachal Pradesh'),
('13', 'Nagaland', '13-Nagaland'),
('14', 'Manipur', '14-Manipur'),
('15', 'Mizoram', '15-Mizoram'),
('16', 'Tripura', '16-Tripura'),
('17', 'Meghalaya', '17-Meghalaya'),
('18', 'Assam', '18-Assam'),
('19', 'West Bengal', '19-West Bengal'),
('20', 'Jharkhand', '20-Jharkhand'),
('21', 'Odisha', '21-Odisha'),
('22', 'Chhattisgarh', '22-Chhattisgarh'),
('23', 'Madhya Pradesh', '23-Madhya Pradesh'),
('24', 'Gujarat', '24-Gujarat'),
('26', 'Dadra and Nagar Haveli and Daman and Diu', '26-Dadra and Nagar Haveli and Daman and Diu'),
('27', 'Maharashtra', '27-Maharashtra'),
('29', 'Karnataka', '29-Karnataka'),
('30', 'Goa', '30-Goa'),
('31', 'Lakshadweep', '31-Lakshadweep'),
('32', 'Kerala', '32-Kerala'),
('33', 'Tamil Nadu', '33-Tamil Nadu'),
('34', 'Puducherry', '34-Puducherry'),
('35', 'Andaman and Nicobar Islands', '35-Andaman and Nicobar Islands'),
('36', 'Telangana', '36-Telangana'),
('37', 'Andhra Pradesh', '37-Andhra Pradesh'),
('38', 'Ladakh', '38-Ladakh'),
('97', 'Other Territory', '97-Other Territory');

INSERT OR IGNORE INTO currencies (currency_code, currency_name, symbol, is_base) VALUES
('INR', 'Indian Rupee', '₹', 1),
('USD', 'US Dollar', '$', 0),
('EUR', 'Euro', '€', 0);

INSERT OR IGNORE INTO financial_years (fy_label, start_date, end_date, is_active) VALUES
('FY 2025-26', '2025-04-01', '2026-03-31', 0),
('FY 2026-27', '2026-04-01', '2027-03-31', 1);

INSERT OR IGNORE INTO gst_rates (rate_bps, cgst_bps, sgst_bps, igst_bps, is_active) VALUES
(0, 0, 0, 0, 1),
(500, 250, 250, 500, 1),
(1200, 600, 600, 1200, 1),
(1800, 900, 900, 1800, 1),
(2800, 1400, 1400, 2800, 1);

INSERT OR IGNORE INTO uoms (uom_code, uom_name, uqc_code) VALUES
('NOS', 'Numbers', 'NOS-NUMBERS'),
('PCS', 'Pieces', 'PCS-PIECES'),
('KGS', 'Kilograms', 'KGS-KILOGRAMS'),
('SET', 'Sets', 'SET-SETS'),
('LTR', 'Litres', 'LTR-LITRES'),
('MTR', 'Metres', 'MTR-METRES');

INSERT OR IGNORE INTO customer_categories (name) VALUES
('OEM'),
('Tier-1 Supplier'),
('Aftermarket'),
('Export');

INSERT OR IGNORE INTO import_templates (id, template_name, source_type, header_row_index, data_start_row_index) VALUES
(1, 'ERP Standard Sales Report', 'erp_sales_report', 1, 2);

INSERT OR IGNORE INTO import_template_mappings (template_id, source_column, target_field, is_required) VALUES
(1, 'Invoice No', 'invoice_number', 1),
(1, 'Invoice Date', 'invoice_date', 1),
(1, 'Customer Code', 'customer_code', 1),
(1, 'Customer Name', 'customer_name', 1),
(1, 'Part Code', 'part_code', 1),
(1, 'Part Description', 'part_name', 0),
(1, 'HSN Code', 'hsn_code', 0),
(1, 'UOM', 'uom_code', 0),
(1, 'Quantity', 'quantity', 1),
(1, 'Rate', 'rate_pre_unit', 1),
(1, 'Taxable Value', 'assessable_value', 1),
(1, 'CGST %', 'cgst_rate', 0),
(1, 'SGST %', 'sgst_rate', 0),
(1, 'IGST %', 'igst_rate', 0);
