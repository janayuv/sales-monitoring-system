package debitnotes

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	apperrors "salesmonitor/backend/internal/domain/errors"
	"salesmonitor/backend/internal/domain/models"
)

// ListCustomerParts returns distinct parts sold to or mastered for a customer.
func ListCustomerParts(ctx context.Context, db *sql.DB, customerID int64) ([]models.CustomerPartRow, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT part_code,
		       COALESCE(MAX(description), part_code) AS part_desc,
		       COALESCE((
		           SELECT cpm.current_price_e4
		           FROM customer_price_master cpm
		           WHERE cpm.customer_id = i.customer_id AND cpm.part_number = ii.part_code AND cpm.is_active = 1
		           LIMIT 1
		       ), (
		           SELECT ii2.rate_pre_unit_e4
		           FROM invoice_items ii2
		           JOIN invoices i2 ON i2.invoice_number = ii2.invoice_number
		           WHERE i2.customer_id = i.customer_id AND ii2.part_code = ii.part_code
		             AND i2.status NOT IN ('Cancelled', 'Credit Note Generated')
		           ORDER BY i2.invoice_date DESC, i2.id DESC, ii2.id DESC
		           LIMIT 1
		       ), 0) AS current_price_e4,
		       CASE
		           WHEN EXISTS (
		               SELECT 1 FROM customer_price_master cpm
		               WHERE cpm.customer_id = i.customer_id AND cpm.part_number = ii.part_code AND cpm.is_active = 1
		           ) THEN 'Price Master'
		           ELSE 'Latest Invoice'
		       END AS source
		FROM invoice_items ii
		JOIN invoices i ON i.invoice_number = ii.invoice_number
		WHERE i.customer_id = ? AND i.status NOT IN ('Cancelled', 'Credit Note Generated')
		GROUP BY ii.part_code
		UNION
		SELECT cpm.part_number,
		       COALESCE(cpm.part_description, cpm.part_number) AS part_desc,
		       cpm.current_price_e4,
		       'Price Master' AS source
		FROM customer_price_master cpm
		WHERE cpm.customer_id = ? AND cpm.is_active = 1
		  AND NOT EXISTS (
		      SELECT 1 FROM invoice_items ii3
		      JOIN invoices i3 ON i3.invoice_number = ii3.invoice_number
		      WHERE i3.customer_id = cpm.customer_id AND ii3.part_code = cpm.part_number
		        AND i3.status NOT IN ('Cancelled', 'Credit Note Generated')
		  )
		ORDER BY 1 ASC;
	`, customerID, customerID)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed listing customer parts", err)
	}
	defer rows.Close()

	var out []models.CustomerPartRow
	for rows.Next() {
		var r models.CustomerPartRow
		var priceE4 int64
		if err := rows.Scan(&r.PartNumber, &r.PartDescription, &priceE4, &r.Source); err != nil {
			return nil, err
		}
		r.CurrentPrice = float64(priceE4) / 10000.0
		out = append(out, r)
	}
	return out, rows.Err()
}

// ListAllItems returns catalog parts from the items master.
func ListAllItems(ctx context.Context, db *sql.DB) ([]models.CustomerPartRow, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT part_code, part_name, default_rate_e4
		FROM items
		ORDER BY part_code ASC;
	`)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed listing catalog items", err)
	}
	defer rows.Close()
	var out []models.CustomerPartRow
	for rows.Next() {
		var r models.CustomerPartRow
		var rateE4 int64
		if err := rows.Scan(&r.PartNumber, &r.PartDescription, &rateE4); err != nil {
			return nil, err
		}
		r.CurrentPrice = float64(rateE4) / 10000.0
		r.Source = "Item Master"
		out = append(out, r)
	}
	return out, rows.Err()
}

// ListPriceMaster returns active selling price master rows, optionally filtered by customerID > 0.
func ListPriceMaster(ctx context.Context, db *sql.DB, customerID int64) ([]models.CustomerPriceMasterRow, error) {
	where := "cpm.is_active = 1"
	var args []any
	if customerID > 0 {
		where += " AND cpm.customer_id = ?"
		args = append(args, customerID)
	}
	rows, err := db.QueryContext(ctx, `
		SELECT cpm.id, cpm.customer_id, c.report_name, cpm.part_number, cpm.part_description,
		       cpm.current_price_e4, cpm.effective_date, cpm.effective_to, cpm.is_active
		FROM customer_price_master cpm
		JOIN customers c ON c.id = cpm.customer_id
		WHERE `+where+`
		ORDER BY c.report_name ASC, cpm.part_number ASC;
	`, args...)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed listing customer price master", err)
	}
	defer rows.Close()
	var out []models.CustomerPriceMasterRow
	for rows.Next() {
		var r models.CustomerPriceMasterRow
		var desc, effTo sql.NullString
		var priceE4 int64
		var act int
		if err := rows.Scan(&r.ID, &r.CustomerID, &r.CustomerName, &r.PartNumber, &desc, &priceE4, &r.EffectiveDate, &effTo, &act); err != nil {
			return nil, err
		}
		r.PartDescription = nullPtr(desc)
		r.EffectiveTo = nullPtr(effTo)
		r.CurrentPrice = float64(priceE4) / 10000.0
		r.IsActive = act == 1
		out = append(out, r)
	}
	return out, rows.Err()
}

// ListPriceHistory returns historical selling price changes for a customer and optional part.
func ListPriceHistory(ctx context.Context, db *sql.DB, customerID int64, partNumber string) ([]models.CustomerPriceHistoryRow, error) {
	where := "customer_id = ?"
	args := []any{customerID}
	if strings.TrimSpace(partNumber) != "" {
		where += " AND part_number = ?"
		args = append(args, strings.TrimSpace(partNumber))
	}
	rows, err := db.QueryContext(ctx, `
		SELECT id, customer_id, part_number, old_price_e4, new_price_e4, effective_date, changed_by, created_at
		FROM customer_price_history
		WHERE `+where+`
		ORDER BY created_at DESC, id DESC;
	`, args...)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed listing price history", err)
	}
	defer rows.Close()
	var out []models.CustomerPriceHistoryRow
	for rows.Next() {
		var r models.CustomerPriceHistoryRow
		var oldE4, newE4 int64
		if err := rows.Scan(&r.ID, &r.CustomerID, &r.PartNumber, &oldE4, &newE4, &r.EffectiveDate, &r.ChangedBy, &r.CreatedAt); err != nil {
			return nil, err
		}
		r.OldPrice = float64(oldE4) / 10000.0
		r.NewPrice = float64(newE4) / 10000.0
		out = append(out, r)
	}
	return out, rows.Err()
}

// ListRevisions returns saved customer price revisions.
func ListRevisions(ctx context.Context, db *sql.DB, customerID int64) ([]models.CustomerPriceRevisionRow, error) {
	where := "1=1"
	var args []any
	if customerID > 0 {
		where = "r.customer_id = ?"
		args = append(args, customerID)
	}
	rows, err := db.QueryContext(ctx, `
		SELECT r.id, r.revision_no, r.customer_id, c.report_name, r.effective_from,
		       r.customer_po, r.customer_ref, r.remarks, r.status, r.created_by, r.created_at
		FROM customer_price_revisions r
		JOIN customers c ON c.id = r.customer_id
		WHERE `+where+`
		ORDER BY r.created_at DESC, r.id DESC;
	`, args...)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed listing customer revisions", err)
	}
	defer rows.Close()
	var out []models.CustomerPriceRevisionRow
	for rows.Next() {
		var r models.CustomerPriceRevisionRow
		var po, ref, rem sql.NullString
		if err := rows.Scan(&r.ID, &r.RevisionNo, &r.CustomerID, &r.CustomerName, &r.EffectiveFrom, &po, &ref, &rem, &r.Status, &r.CreatedBy, &r.CreatedAt); err != nil {
			return nil, err
		}
		r.CustomerPO = nullPtr(po)
		r.CustomerRef = nullPtr(ref)
		r.Remarks = nullPtr(rem)
		out = append(out, r)
	}
	return out, rows.Err()
}

// GetRevisionItems loads line items belonging to a customer price revision.
func GetRevisionItems(ctx context.Context, db *sql.DB, revisionID int64) ([]models.CustomerPriceRevisionInputItem, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT revision_id, part_number, old_price_e4, new_price_e4, difference_e4, price_source, remarks
		FROM customer_price_revision_items
		WHERE revision_id = ?
		ORDER BY id ASC;
	`, revisionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.CustomerPriceRevisionInputItem
	for rows.Next() {
		var r models.CustomerPriceRevisionInputItem
		var oldE4, newE4, diffE4 int64
		var rem sql.NullString
		if err := rows.Scan(&r.RevisionID, &r.PartNumber, &oldE4, &newE4, &diffE4, &r.PriceSource, &rem); err != nil {
			return nil, err
		}
		r.OldPrice = float64(oldE4) / 10000.0
		r.NewPrice = float64(newE4) / 10000.0
		r.Difference = float64(diffE4) / 10000.0
		r.Remarks = nullPtr(rem)
		out = append(out, r)
	}
	return out, rows.Err()
}

// CandidateInvoiceItem represents an invoice line matched during retrospective price recovery simulation.
type CandidateInvoiceItem struct {
	InvoiceID          int64
	InvoiceItemID      int64
	InvoiceNumber      string
	InvoiceDate        string
	PartCode           string
	Description        *string
	OriginalQtyE4      int64
	PreviouslyRecQtyE4 int64
	RatePreUnitE4      int64
	CGSTBps            int64
	SGSTBps            int64
	IGSTBps            int64
}

// LoadCandidateInvoiceItems returns invoice items for a customer/part within a date range alongside active prior recovered qty.
func LoadCandidateInvoiceItems(ctx context.Context, db *sql.DB, customerID int64, partCode, periodFrom, periodTo string) ([]CandidateInvoiceItem, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT i.id, ii.id, i.invoice_number, i.invoice_date, ii.part_code, ii.description,
		       ii.quantity_e4,
		       COALESCE((
		           SELECT SUM(m.recovered_qty_e4)
		           FROM customer_debit_note_invoice_map m
		           WHERE m.invoice_item_id = ii.id AND m.status = 'Active'
		       ), 0) AS prev_rec_qty_e4,
		       ii.rate_pre_unit_e4, ii.cgst_bps, ii.sgst_bps, ii.igst_bps
		FROM invoice_items ii
		JOIN invoices i ON i.invoice_number = ii.invoice_number
		WHERE i.customer_id = ?
		  AND UPPER(TRIM(ii.part_code)) = UPPER(TRIM(?))
		  AND i.invoice_date BETWEEN ? AND ?
		  AND i.status NOT IN ('Cancelled', 'Credit Note Generated')
		ORDER BY i.invoice_date ASC, i.invoice_number ASC, ii.id ASC;
	`, customerID, partCode, periodFrom, periodTo)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed querying candidate invoice items", err)
	}
	defer rows.Close()
	var out []CandidateInvoiceItem
	for rows.Next() {
		var c CandidateInvoiceItem
		var desc sql.NullString
		if err := rows.Scan(
			&c.InvoiceID, &c.InvoiceItemID, &c.InvoiceNumber, &c.InvoiceDate,
			&c.PartCode, &desc, &c.OriginalQtyE4, &c.PreviouslyRecQtyE4,
			&c.RatePreUnitE4, &c.CGSTBps, &c.SGSTBps, &c.IGSTBps,
		); err != nil {
			return nil, err
		}
		c.Description = nullPtr(desc)
		out = append(out, c)
	}
	return out, rows.Err()
}

// ListDebitNotes returns Customer Debit Note headers optionally filtered by customerID, status, or search.
func ListDebitNotes(ctx context.Context, db *sql.DB, customerID int64, status, search string) ([]models.CustomerDebitNoteRow, error) {
	var conds []string
	var args []any
	conds = append(conds, "1=1")
	if customerID > 0 {
		conds = append(conds, "customer_id = ?")
		args = append(args, customerID)
	}
	if strings.TrimSpace(status) != "" && strings.TrimSpace(status) != "ALL" {
		conds = append(conds, "status = ?")
		args = append(args, strings.TrimSpace(status))
	}
	if strings.TrimSpace(search) != "" {
		like := "%" + strings.TrimSpace(search) + "%"
		conds = append(conds, "(debit_note_no LIKE ? OR annexure_no LIKE ? OR COALESCE(frozen_customer_name,'') LIKE ?)")
		args = append(args, like, like, like)
	}

	rows, err := db.QueryContext(ctx, `
		SELECT id, debit_note_no, annexure_no, customer_id, revision_id, case_id,
		       debit_note_date, period_from, period_to, reference, currency, exchange_rate_e4,
		       remarks, status, total_taxable_paise, total_cgst_paise, total_sgst_paise, total_igst_paise,
		       total_value_paise, paid_amount_paise, outstanding_amount_paise,
		       frozen_company_name, frozen_company_address, frozen_company_gstin, frozen_company_pan,
		       frozen_customer_name, frozen_customer_gstin, frozen_customer_address, frozen_customer_state,
		       created_by, created_at
		FROM customer_debit_notes
		WHERE `+strings.Join(conds, " AND ")+`
		ORDER BY debit_note_date DESC, id DESC;
	`, args...)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed listing customer debit notes", err)
	}
	defer rows.Close()

	var out []models.CustomerDebitNoteRow
	for rows.Next() {
		r, err := scanHeader(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// GetDebitNoteHeader fetches one Customer Debit Note header by ID.
func GetDebitNoteHeader(ctx context.Context, db *sql.DB, id int64) (*models.CustomerDebitNoteRow, error) {
	row := db.QueryRowContext(ctx, `
		SELECT id, debit_note_no, annexure_no, customer_id, revision_id, case_id,
		       debit_note_date, period_from, period_to, reference, currency, exchange_rate_e4,
		       remarks, status, total_taxable_paise, total_cgst_paise, total_sgst_paise, total_igst_paise,
		       total_value_paise, paid_amount_paise, outstanding_amount_paise,
		       frozen_company_name, frozen_company_address, frozen_company_gstin, frozen_company_pan,
		       frozen_customer_name, frozen_customer_gstin, frozen_customer_address, frozen_customer_state,
		       created_by, created_at
		FROM customer_debit_notes
		WHERE id = ?;
	`, id)
	r, err := scanHeader(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &r, nil
}

// GetDebitNoteLines loads active (or optionally all) invoice map lines for a debit note.
func GetDebitNoteLines(ctx context.Context, db *sql.DB, debitNoteID int64, includeCancelled bool) ([]models.SimulatedDebitNoteLine, error) {
	where := "debit_note_id = ?"
	if !includeCancelled {
		where += " AND status = 'Active'"
	}
	rows, err := db.QueryContext(ctx, `
		SELECT id, invoice_id, invoice_item_id, invoice_number, invoice_date, part_code,
		       frozen_part_description, recovered_qty_e4, rate_pre_unit_e4, new_price_e4, difference_e4,
		       assessable_diff_paise, gst_type, cgst_bps, cgst_paise, sgst_bps, sgst_paise,
		       igst_bps, igst_paise, total_diff_paise, status
		FROM customer_debit_note_invoice_map
		WHERE `+where+`
		ORDER BY invoice_date ASC, invoice_number ASC, id ASC;
	`, debitNoteID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.SimulatedDebitNoteLine
	for rows.Next() {
		var r models.SimulatedDebitNoteLine
		var desc sql.NullString
		var recE4, rateE4, newE4, diffE4, assP, cBps, cP, sBps, sP, iBps, iP, totP int64
		if err := rows.Scan(
			&r.ID, &r.InvoiceID, &r.InvoiceItemID, &r.InvoiceNumber, &r.InvoiceDate, &r.PartCode,
			&desc, &recE4, &rateE4, &newE4, &diffE4,
			&assP, &r.GSTType, &cBps, &cP, &sBps, &sP, &iBps, &iP, &totP, &r.Status,
		); err != nil {
			return nil, err
		}
		r.FrozenPartDescription = nullPtr(desc)
		r.RecoveredQty = float64(recE4) / 10000.0
		r.OriginalQty = r.RecoveredQty
		r.RatePreUnit = float64(rateE4) / 10000.0
		r.NewPrice = float64(newE4) / 10000.0
		r.Difference = float64(diffE4) / 10000.0
		r.AssessableDifference = models.PaiseToRupees(assP)
		r.CGSTRate = float64(cBps) / 100.0
		r.CGSTAmount = models.PaiseToRupees(cP)
		r.SGSTRate = float64(sBps) / 100.0
		r.SGSTAmount = models.PaiseToRupees(sP)
		r.IGSTRate = float64(iBps) / 100.0
		r.IGSTAmount = models.PaiseToRupees(iP)
		r.TotalDifference = models.PaiseToRupees(totP)
		out = append(out, r)
	}
	return out, rows.Err()
}

// GetDebitNoteEvents loads timeline events for a debit note.
func GetDebitNoteEvents(ctx context.Context, db *sql.DB, debitNoteID int64) ([]models.CustomerDebitNoteEventRow, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id, debit_note_id, event_type, details, actor, created_at
		FROM customer_debit_note_events
		WHERE debit_note_id = ?
		ORDER BY id DESC;
	`, debitNoteID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.CustomerDebitNoteEventRow
	for rows.Next() {
		var r models.CustomerDebitNoteEventRow
		var det sql.NullString
		if err := rows.Scan(&r.ID, &r.DebitNoteID, &r.EventType, &det, &r.Actor, &r.CreatedAt); err != nil {
			return nil, err
		}
		r.Details = nullPtr(det)
		out = append(out, r)
	}
	return out, rows.Err()
}

// GetDebitNoteApprovals loads approval/workflow history for a debit note.
func GetDebitNoteApprovals(ctx context.Context, db *sql.DB, debitNoteID int64) ([]models.CustomerDebitNoteApprovalRow, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id, debit_note_id, action, comments, actor, created_at
		FROM customer_debit_note_approvals
		WHERE debit_note_id = ?
		ORDER BY id DESC;
	`, debitNoteID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.CustomerDebitNoteApprovalRow
	for rows.Next() {
		var r models.CustomerDebitNoteApprovalRow
		var cmt sql.NullString
		if err := rows.Scan(&r.ID, &r.DebitNoteID, &r.Action, &cmt, &r.Actor, &r.CreatedAt); err != nil {
			return nil, err
		}
		r.Comments = nullPtr(cmt)
		out = append(out, r)
	}
	return out, rows.Err()
}

// GetDebitNoteJournalEntries loads double-entry journal rows for a debit note.
func GetDebitNoteJournalEntries(ctx context.Context, db *sql.DB, debitNoteID int64) ([]models.CustomerDebitNoteJournalEntryRow, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id, debit_note_id, account_code, account_name, debit_paise, credit_paise, narration, created_at
		FROM customer_debit_note_journal_entries
		WHERE debit_note_id = ?
		ORDER BY id ASC;
	`, debitNoteID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.CustomerDebitNoteJournalEntryRow
	for rows.Next() {
		var r models.CustomerDebitNoteJournalEntryRow
		var drP, crP int64
		var nar sql.NullString
		if err := rows.Scan(&r.ID, &r.DebitNoteID, &r.AccountCode, &r.AccountName, &drP, &crP, &nar, &r.CreatedAt); err != nil {
			return nil, err
		}
		r.Debit = models.PaiseToRupees(drP)
		r.Credit = models.PaiseToRupees(crP)
		r.Narration = nullPtr(nar)
		out = append(out, r)
	}
	return out, rows.Err()
}

// QueryReports returns structured analytics for CUSTOMER_WISE, PART_WISE, or REGISTER views.
func QueryReports(ctx context.Context, db *sql.DB, reportType string, customerID int64, fromDate, toDate string) ([]models.CustomerDebitNoteReportRow, error) {
	var conds []string
	var args []any
	conds = append(conds, "dn.status != 'Cancelled'")
	if customerID > 0 {
		conds = append(conds, "dn.customer_id = ?")
		args = append(args, customerID)
	}
	if strings.TrimSpace(fromDate) != "" {
		conds = append(conds, "dn.debit_note_date >= ?")
		args = append(args, strings.TrimSpace(fromDate))
	}
	if strings.TrimSpace(toDate) != "" {
		conds = append(conds, "dn.debit_note_date <= ?")
		args = append(args, strings.TrimSpace(toDate))
	}
	where := strings.Join(conds, " AND ")

	var q string
	switch strings.ToUpper(strings.TrimSpace(reportType)) {
	case "PART_WISE":
		q = `
			SELECT m.part_code, m.part_code, COALESCE(MAX(m.frozen_part_description), ''),
			       COUNT(DISTINCT dn.id), COALESCE(SUM(m.recovered_qty_e4), 0),
			       COALESCE(SUM(m.assessable_diff_paise), 0),
			       COALESCE(SUM(m.cgst_paise + m.sgst_paise + m.igst_paise), 0),
			       COALESCE(SUM(m.total_diff_paise), 0),
			       0
			FROM customer_debit_note_invoice_map m
			JOIN customer_debit_notes dn ON dn.id = m.debit_note_id
			WHERE m.status = 'Active' AND ` + where + `
			GROUP BY m.part_code
			ORDER BY 8 DESC;
		`
	case "REGISTER":
		q = `
			SELECT dn.debit_note_no, dn.debit_note_no, COALESCE(dn.frozen_customer_name, c.report_name) || ' (' || dn.debit_note_date || ')',
			       1, 0, dn.total_taxable_paise,
			       (dn.total_cgst_paise + dn.total_sgst_paise + dn.total_igst_paise),
			       dn.total_value_paise, dn.outstanding_amount_paise
			FROM customer_debit_notes dn
			JOIN customers c ON c.id = dn.customer_id
			WHERE ` + where + `
			ORDER BY dn.debit_note_date DESC, dn.id DESC;
		`
	default: // CUSTOMER_WISE
		q = `
			SELECT CAST(dn.customer_id AS TEXT), COALESCE(MAX(dn.frozen_customer_name), MAX(c.report_name)), COALESCE(MAX(dn.frozen_customer_gstin), ''),
			       COUNT(dn.id), 0,
			       COALESCE(SUM(dn.total_taxable_paise), 0),
			       COALESCE(SUM(dn.total_cgst_paise + dn.total_sgst_paise + dn.total_igst_paise), 0),
			       COALESCE(SUM(dn.total_value_paise), 0),
			       COALESCE(SUM(dn.outstanding_amount_paise), 0)
			FROM customer_debit_notes dn
			JOIN customers c ON c.id = dn.customer_id
			WHERE ` + where + `
			GROUP BY dn.customer_id
			ORDER BY 8 DESC;
		`
	}

	rows, err := db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed running debit note report query", err)
	}
	defer rows.Close()

	var out []models.CustomerDebitNoteReportRow
	for rows.Next() {
		var r models.CustomerDebitNoteReportRow
		var qtyE4, taxP, gstP, valP, outP int64
		if err := rows.Scan(&r.Key, &r.Label, &r.SubLabel, &r.Count, &qtyE4, &taxP, &gstP, &valP, &outP); err != nil {
			return nil, err
		}
		r.Quantity = float64(qtyE4) / 10000.0
		r.Taxable = models.PaiseToRupees(taxP)
		r.TotalGST = models.PaiseToRupees(gstP)
		r.TotalValue = models.PaiseToRupees(valP)
		r.Outstanding = models.PaiseToRupees(outP)
		out = append(out, r)
	}
	return out, rows.Err()
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanHeader(s rowScanner) (models.CustomerDebitNoteRow, error) {
	var r models.CustomerDebitNoteRow
	var revID, caseID sql.NullInt64
	var ref, rem, cName, cAddr, cGST, cPAN, cuName, cuGST, cuAddr, cuState sql.NullString
	var exchE4, taxP, cgstP, sgstP, igstP, totP, paidP, outP int64
	if err := s.Scan(
		&r.ID, &r.DebitNoteNo, &r.AnnexureNo, &r.CustomerID, &revID, &caseID,
		&r.DebitNoteDate, &r.PeriodFrom, &r.PeriodTo, &ref, &r.Currency, &exchE4,
		&rem, &r.Status, &taxP, &cgstP, &sgstP, &igstP,
		&totP, &paidP, &outP,
		&cName, &cAddr, &cGST, &cPAN,
		&cuName, &cuGST, &cuAddr, &cuState,
		&r.CreatedBy, &r.CreatedAt,
	); err != nil {
		return r, err
	}
	if revID.Valid {
		v := revID.Int64
		r.RevisionID = &v
	}
	if caseID.Valid {
		v := caseID.Int64
		r.CaseID = &v
	}
	r.Reference = nullPtr(ref)
	r.ExchangeRate = float64(exchE4) / 10000.0
	r.Remarks = nullPtr(rem)
	r.TotalTaxable = models.PaiseToRupees(taxP)
	r.TotalCGST = models.PaiseToRupees(cgstP)
	r.TotalSGST = models.PaiseToRupees(sgstP)
	r.TotalIGST = models.PaiseToRupees(igstP)
	r.TotalValue = models.PaiseToRupees(totP)
	r.PaidAmount = models.PaiseToRupees(paidP)
	r.OutstandingAmount = models.PaiseToRupees(outP)
	r.FrozenCompanyName = nullPtr(cName)
	r.FrozenCompanyAddress = nullPtr(cAddr)
	r.FrozenCompanyGSTIN = nullPtr(cGST)
	r.FrozenCompanyPAN = nullPtr(cPAN)
	r.FrozenCustomerName = nullPtr(cuName)
	r.FrozenCustomerGSTIN = nullPtr(cuGST)
	r.FrozenCustomerAddress = nullPtr(cuAddr)
	r.FrozenCustomerState = nullPtr(cuState)
	return r, nil
}

// NextSequenceNumber produces a zero-padded yearly sequence like CDN-2026-0001.
func NextSequenceNumber(ctx context.Context, db *sql.DB, table, column, prefix, year string) (string, error) {
	like := fmt.Sprintf("%s-%s-%%", prefix, year)
	var count int64
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM `+table+` WHERE `+column+` LIKE ?;`, like).Scan(&count); err != nil {
		return "", err
	}
	return fmt.Sprintf("%s-%s-%04d", prefix, year, count+1), nil
}

func nullPtr(ns sql.NullString) *string {
	if !ns.Valid || strings.TrimSpace(ns.String) == "" {
		return nil
	}
	v := ns.String
	return &v
}
