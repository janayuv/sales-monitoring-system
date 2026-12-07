-- rebuild:true
-- Widen credit_notes status workflow to include 'Exported' and export audit columns.

CREATE TABLE credit_notes_new (
    id                      INTEGER PRIMARY KEY AUTOINCREMENT,
    credit_note_number      TEXT NOT NULL UNIQUE,
    invoice_number          TEXT NOT NULL REFERENCES invoices (invoice_number) ON DELETE RESTRICT,
    customer_id             INTEGER NOT NULL REFERENCES customers (id) ON DELETE RESTRICT,
    credit_note_date        TEXT NOT NULL,
    status                  TEXT NOT NULL DEFAULT 'Draft' CHECK (status IN ('Draft', 'Review', 'Approved', 'Exported')),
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
    exported_at             TEXT,
    exported_by             TEXT,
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

INSERT INTO credit_notes_new (
    id, credit_note_number, invoice_number, customer_id, credit_note_date, status,
    reason, remarks, revision_no, snapshot_version, is_deleted, deleted_at, deleted_by,
    submitted_at, submitted_by, approved_at, approved_by, print_count,
    frozen_company_name, frozen_company_address, frozen_company_gstin, frozen_company_pan,
    frozen_customer_name, frozen_customer_address, frozen_customer_gstin, frozen_customer_pan,
    frozen_customer_state, frozen_customer_pincode, frozen_place_of_supply, frozen_currency,
    created_by, created_at, updated_at
)
SELECT
    id, credit_note_number, invoice_number, customer_id, credit_note_date, status,
    reason, remarks, revision_no, snapshot_version, is_deleted, deleted_at, deleted_by,
    submitted_at, submitted_by, approved_at, approved_by, print_count,
    frozen_company_name, frozen_company_address, frozen_company_gstin, frozen_company_pan,
    frozen_customer_name, frozen_customer_address, frozen_customer_gstin, frozen_customer_pan,
    frozen_customer_state, frozen_customer_pincode, frozen_place_of_supply, frozen_currency,
    created_by, created_at, updated_at
FROM credit_notes;

DROP TABLE credit_notes;
ALTER TABLE credit_notes_new RENAME TO credit_notes;

CREATE INDEX IF NOT EXISTS idx_credit_notes_inv ON credit_notes (invoice_number);
CREATE INDEX IF NOT EXISTS idx_credit_notes_deleted ON credit_notes (is_deleted);
