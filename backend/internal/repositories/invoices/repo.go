package invoices

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"strings"

	"salesmonitor/backend/internal/config"
	apperrors "salesmonitor/backend/internal/domain/errors"
	"salesmonitor/backend/internal/domain/models"
)

var allowedSortColumns = map[string]string{
	"invoice_number": "inv.invoice_number",
	"invoice_date":   "inv.invoice_date",
	"customer_name":  "c.report_name",
	"status":         "inv.status",
	"total_taxable":  "inv.total_taxable_paise",
	"total_value":    "inv.total_value_paise",
}

func buildFilterClauses(f models.InvoiceFilter) (string, []any) {
	var clauses []string
	var args []any

	if strings.TrimSpace(f.StatusFilter) != "" && f.StatusFilter != "ALL" {
		clauses = append(clauses, "inv.status = ?")
		args = append(args, strings.TrimSpace(f.StatusFilter))
	}
	if len(f.Statuses) > 0 {
		phs := strings.Repeat("?,", len(f.Statuses))
		phs = phs[:len(phs)-1]
		clauses = append(clauses, "inv.status IN ("+phs+")")
		for _, st := range f.Statuses {
			args = append(args, st)
		}
	}
	if f.CustomerID != nil && *f.CustomerID > 0 {
		clauses = append(clauses, "inv.customer_id = ?")
		args = append(args, *f.CustomerID)
	}
	if f.SupplierID != nil && *f.SupplierID > 0 {
		clauses = append(clauses, "inv.supplier_id = ?")
		args = append(args, *f.SupplierID)
	}
	if strings.TrimSpace(f.DateFrom) != "" {
		clauses = append(clauses, "inv.invoice_date >= ?")
		args = append(args, strings.TrimSpace(f.DateFrom))
	}
	if strings.TrimSpace(f.DateTo) != "" {
		clauses = append(clauses, "inv.invoice_date <= ?")
		args = append(args, strings.TrimSpace(f.DateTo))
	}
	if f.MinValue != nil {
		minP := int64(math.Round(*f.MinValue * 100.0))
		clauses = append(clauses, "inv.total_value_paise >= ?")
		args = append(args, minP)
	}
	if f.MaxValue != nil {
		maxP := int64(math.Round(*f.MaxValue * 100.0))
		clauses = append(clauses, "inv.total_value_paise <= ?")
		args = append(args, maxP)
	}
	if q := strings.TrimSpace(f.SearchQuery); q != "" {
		like := "%" + q + "%"
		clauses = append(clauses, `(
			inv.invoice_number LIKE ? OR
			c.customer_code LIKE ? OR
			c.report_name LIKE ? OR
			COALESCE(s.supplier_name, '') LIKE ? OR
			EXISTS (
				SELECT 1 FROM invoice_items ii_s
				WHERE ii_s.invoice_number = inv.invoice_number
				  AND (ii_s.part_code LIKE ? OR COALESCE(ii_s.description, '') LIKE ?)
			)
		)`)
		args = append(args, like, like, like, like, like, like)
	}

	if len(clauses) == 0 {
		return "1=1", nil
	}
	return strings.Join(clauses, " AND "), args
}

// QueryPaginated returns bounded Outward Register rows plus server-computed filtered KPIs.
func QueryPaginated(ctx context.Context, db *sql.DB, f models.InvoiceFilter) (*models.InvoicePageResult, error) {
	page := f.Page
	if page < 1 {
		page = 1
	}
	pageSize := f.PageSize
	if pageSize <= 0 {
		pageSize = config.DefaultPageSize
	}
	if pageSize > config.MaxPageSize {
		pageSize = config.MaxPageSize
	}

	whereSQL, args := buildFilterClauses(f)

	var summary models.InvoiceRegisterSummary
	var sumTaxableP, sumTaxP, sumValP int64
	sumQuery := `
		SELECT COUNT(*),
		       COALESCE(SUM(CASE WHEN inv.status IN ('Verified', 'Posted', 'Closed') THEN 1 ELSE 0 END), 0),
		       COALESCE(SUM(CASE WHEN inv.status IN ('Imported', 'Draft') THEN 1 ELSE 0 END), 0),
		       COALESCE(SUM(CASE WHEN inv.status = 'Cancelled' THEN 1 ELSE 0 END), 0),
		       COALESCE(SUM(inv.total_taxable_paise), 0),
		       COALESCE(SUM(inv.total_cgst_paise + inv.total_sgst_paise + inv.total_igst_paise), 0),
		       COALESCE(SUM(inv.total_value_paise), 0)
		FROM invoices inv
		JOIN customers c ON c.id = inv.customer_id
		LEFT JOIN suppliers s ON s.id = inv.supplier_id
		WHERE ` + whereSQL + `;`

	if err := db.QueryRowContext(ctx, sumQuery, args...).Scan(
		&summary.TotalCount,
		&summary.VerifiedCount,
		&summary.PendingCount,
		&summary.CancelledCount,
		&sumTaxableP,
		&sumTaxP,
		&sumValP,
	); err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed computing register summary", err)
	}
	summary.TotalTaxable = models.PaiseToRupees(sumTaxableP)
	summary.TotalTax = models.PaiseToRupees(sumTaxP)
	summary.TotalValue = models.PaiseToRupees(sumValP)

	sortCol, ok := allowedSortColumns[f.SortBy]
	if !ok {
		sortCol = "inv.invoice_date"
	}
	sortDir := "DESC"
	if strings.EqualFold(f.SortDir, "ASC") {
		sortDir = "ASC"
	}

	offset := (page - 1) * pageSize
	rowArgs := append(append([]any{}, args...), pageSize, offset)

	dataQuery := fmt.Sprintf(`
		SELECT inv.id, inv.invoice_number, inv.invoice_date,
		       c.id, c.customer_code, c.report_name,
		       inv.supplier_id, s.supplier_name, inv.place_of_supply,
		       inv.status, inv.version,
		       (SELECT COUNT(*) FROM invoice_items ii WHERE ii.invoice_number = inv.invoice_number) AS item_count,
		       inv.total_taxable_paise, inv.total_cgst_paise, inv.total_sgst_paise, inv.total_igst_paise, inv.total_value_paise
		FROM invoices inv
		JOIN customers c ON c.id = inv.customer_id
		LEFT JOIN suppliers s ON s.id = inv.supplier_id
		WHERE %s
		ORDER BY %s %s, inv.id DESC
		LIMIT ? OFFSET ?;`, whereSQL, sortCol, sortDir)

	rows, err := db.QueryContext(ctx, dataQuery, rowArgs...)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed querying paginated invoices", err)
	}
	defer rows.Close()

	var list []models.InvoiceSummary
	for rows.Next() {
		var r models.InvoiceSummary
		var supID sql.NullInt64
		var supName, pos sql.NullString
		var tTaxP, cP, sP, iP, valP int64
		if err := rows.Scan(
			&r.ID, &r.InvoiceNumber, &r.InvoiceDate,
			&r.CustomerID, &r.CustomerCode, &r.CustomerName,
			&supID, &supName, &pos,
			&r.Status, &r.Version, &r.ItemCount,
			&tTaxP, &cP, &sP, &iP, &valP,
		); err != nil {
			return nil, err
		}
		if supID.Valid {
			v := supID.Int64
			r.SupplierID = &v
		}
		if supName.Valid {
			r.SupplierName = &supName.String
		}
		if pos.Valid {
			r.PlaceOfSupply = &pos.String
		}
		r.TotalTaxable = models.PaiseToRupees(tTaxP)
		r.TotalCGST = models.PaiseToRupees(cP)
		r.TotalSGST = models.PaiseToRupees(sP)
		r.TotalIGST = models.PaiseToRupees(iP)
		r.TotalTax = models.PaiseToRupees(cP + sP + iP)
		r.TotalValue = models.PaiseToRupees(valP)
		list = append(list, r)
	}

	return &models.InvoicePageResult{
		Rows:     list,
		Summary:  summary,
		Page:     page,
		PageSize: pageSize,
	}, rows.Err()
}

// GetDetails returns full header and item lines for an invoice_number.
func GetDetails(ctx context.Context, db *sql.DB, invoiceNumber string) (*models.InvoiceDetails, error) {
	invNo := strings.TrimSpace(invoiceNumber)
	var h models.InvoiceHeader
	var supID sql.NullInt64
	var pos, irn, irnDate sql.NullString
	var tTaxP, cP, sP, iP, valP int64

	err := db.QueryRowContext(ctx, `
		SELECT inv.id, inv.invoice_number, inv.invoice_date,
		       c.id, c.customer_code, c.report_name,
		       inv.supplier_id, inv.place_of_supply, inv.reverse_charge, inv.invoice_type,
		       inv.irn, inv.irn_date, inv.status, inv.version,
		       inv.total_taxable_paise, inv.total_cgst_paise, inv.total_sgst_paise, inv.total_igst_paise, inv.total_value_paise
		FROM invoices inv
		JOIN customers c ON c.id = inv.customer_id
		WHERE inv.invoice_number = ?;
	`, invNo).Scan(
		&h.ID, &h.InvoiceNumber, &h.InvoiceDate,
		&h.CustomerID, &h.CustomerCode, &h.CustomerName,
		&supID, &pos, &h.ReverseCharge, &h.InvoiceType,
		&irn, &irnDate, &h.Status, &h.Version,
		&tTaxP, &cP, &sP, &iP, &valP,
	)
	if err == sql.ErrNoRows {
		return nil, apperrors.New(apperrors.CodeNotFound, "invoice not found: "+invNo)
	}
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed loading invoice header", err)
	}
	if supID.Valid {
		v := supID.Int64
		h.SupplierID = &v
	}
	if pos.Valid {
		h.PlaceOfSupply = &pos.String
	}
	if irn.Valid {
		h.IRN = &irn.String
	}
	if irnDate.Valid {
		h.IRNDate = &irnDate.String
	}
	h.TotalTaxable = models.PaiseToRupees(tTaxP)
	h.TotalCGST = models.PaiseToRupees(cP)
	h.TotalSGST = models.PaiseToRupees(sP)
	h.TotalIGST = models.PaiseToRupees(iP)
	h.TotalValue = models.PaiseToRupees(valP)

	rows, err := db.QueryContext(ctx, `
		SELECT id, invoice_number, item_id, part_code, description, hsn_code, uom_code,
		       quantity_e4, rate_pre_unit_e4, assessable_paise,
		       cgst_bps, cgst_paise, sgst_bps, sgst_paise, igst_bps, igst_paise, total_paise
		FROM invoice_items
		WHERE invoice_number = ?
		ORDER BY id ASC;
	`, invNo)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed loading invoice line items", err)
	}
	defer rows.Close()

	var items []models.InvoiceItemRow
	for rows.Next() {
		var it models.InvoiceItemRow
		var itemID sql.NullInt64
		var desc, hsn sql.NullString
		var qtyE4, rateE4, assP, cBps, cAmtP, sBps, sAmtP, iBps, iAmtP, totP int64
		if err := rows.Scan(
			&it.ID, &it.InvoiceNumber, &itemID, &it.PartCode, &desc, &hsn, &it.UOMCode,
			&qtyE4, &rateE4, &assP, &cBps, &cAmtP, &sBps, &sAmtP, &iBps, &iAmtP, &totP,
		); err != nil {
			return nil, err
		}
		if itemID.Valid {
			v := itemID.Int64
			it.ItemID = &v
		}
		if desc.Valid {
			it.Description = &desc.String
		}
		if hsn.Valid {
			it.HSNCode = &hsn.String
		}
		it.Quantity = float64(qtyE4) / 10000.0
		it.RatePreUnit = float64(rateE4) / 10000.0
		it.AssessableValue = models.PaiseToRupees(assP)
		it.CGSTRate = float64(cBps) / 100.0
		it.CGSTAmount = models.PaiseToRupees(cAmtP)
		it.SGSTRate = float64(sBps) / 100.0
		it.SGSTAmount = models.PaiseToRupees(sAmtP)
		it.IGSTRate = float64(iBps) / 100.0
		it.IGSTAmount = models.PaiseToRupees(iAmtP)
		it.TotalValue = models.PaiseToRupees(totP)
		items = append(items, it)
	}

	return &models.InvoiceDetails{Header: h, Items: items}, rows.Err()
}

// CheckEditEligibility verifies an invoice is not locked/posted/closed or bound to active CN/DN notes.
func CheckEditEligibility(ctx context.Context, db *sql.DB, invoiceNumber string) error {
	invNo := strings.TrimSpace(invoiceNumber)
	var status string
	err := db.QueryRowContext(ctx, "SELECT status FROM invoices WHERE invoice_number = ?;", invNo).Scan(&status)
	if err == sql.ErrNoRows {
		return apperrors.New(apperrors.CodeNotFound, "invoice not found")
	}
	if err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "failed checking invoice status", err)
	}
	if status == "Posted" || status == "Closed" {
		return apperrors.New(apperrors.CodeConflict, fmt.Sprintf("invoice %s is %s and locked against modification", invNo, status))
	}

	var cnCount int
	_ = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM credit_notes WHERE invoice_number = ? AND is_deleted = 0;", invNo).Scan(&cnCount)
	if cnCount > 0 {
		return apperrors.New(apperrors.CodeConflict, "invoice has active Credit Notes attached and cannot be edited directly")
	}

	var dnCount int
	_ = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM customer_debit_note_invoice_map WHERE invoice_number = ? AND status = 'Active';", invNo).Scan(&dnCount)
	if dnCount > 0 {
		return apperrors.New(apperrors.CodeConflict, "invoice is allocated to an active Customer Debit Note and cannot be edited")
	}
	return nil
}

// UpdateRecordTx performs a concurrency-checked invoice edit, recomputes integer paise totals & rollups, and logs audit diff.
func UpdateRecordTx(ctx context.Context, tx *sql.Tx, actor *models.SessionInfo, p models.InvoiceUpdatePayload) error {
	var invID, curVersion int64
	var oldJSON map[string]any
	var curStatus string
	var oldValP int64
	err := tx.QueryRowContext(ctx, `
		SELECT id, version, status, total_value_paise FROM invoices WHERE invoice_number = ?;
	`, p.InvoiceNumber).Scan(&invID, &curVersion, &curStatus, &oldValP)
	if err == sql.ErrNoRows {
		return apperrors.New(apperrors.CodeNotFound, "invoice not found")
	}
	if err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "failed loading invoice for edit", err)
	}
	if int(curVersion) != p.ExpectedVersion {
		return apperrors.New(apperrors.CodeConflict, fmt.Sprintf("optimistic lock conflict: expected version %d, found %d", p.ExpectedVersion, curVersion))
	}

	oldJSON = map[string]any{
		"status":      curStatus,
		"version":     curVersion,
		"total_paise": oldValP,
	}

	if _, err := tx.ExecContext(ctx, "DELETE FROM invoice_items WHERE invoice_number = ?;", p.InvoiceNumber); err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "failed clearing old invoice items", err)
	}

	var sumAssP, sumCGSTP, sumSGSTP, sumIGSTP, sumTotP int64
	for _, it := range p.Items {
		qtyE4 := int64(math.Round(it.Quantity * 10000.0))
		rateE4 := int64(math.Round(it.RatePreUnit * 10000.0))
		assP := models.ComputeAssessablePaise(qtyE4, rateE4)
		cBps := int64(math.Round(it.CGSTRate * 100.0))
		sBps := int64(math.Round(it.SGSTRate * 100.0))
		iBps := int64(math.Round(it.IGSTRate * 100.0))

		cP := models.ComputeTaxPaise(assP, cBps)
		sP := models.ComputeTaxPaise(assP, sBps)
		iP := models.ComputeTaxPaise(assP, iBps)
		totP := assP + cP + sP + iP

		uom := strings.TrimSpace(it.UOMCode)
		if uom == "" {
			uom = "NOS"
		}
		var itemID sql.NullInt64
		_ = tx.QueryRowContext(ctx, "SELECT id FROM items WHERE part_code = ?;", strings.TrimSpace(it.PartCode)).Scan(&itemID)

		if _, err := tx.ExecContext(ctx, `
			INSERT INTO invoice_items (
				invoice_number, item_id, part_code, description, hsn_code, uom_code,
				quantity_e4, rate_pre_unit_e4, assessable_paise,
				cgst_bps, cgst_paise, sgst_bps, sgst_paise, igst_bps, igst_paise, total_paise
			) VALUES (?, ?, ?, ?, NULLIF(?, ''), ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);
		`, p.InvoiceNumber, itemID, strings.TrimSpace(it.PartCode), it.Description, strings.TrimSpace(it.HSNCode), uom,
			qtyE4, rateE4, assP, cBps, cP, sBps, sP, iBps, iP, totP); err != nil {
			return apperrors.Wrap(apperrors.CodeDatabase, "failed inserting updated invoice item", err)
		}
		sumAssP += assP
		sumCGSTP += cP
		sumSGSTP += sP
		sumIGSTP += iP
		sumTotP += totP
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE invoices SET
			customer_id = ?, place_of_supply = ?, reverse_charge = ?, invoice_type = ?,
			irn = ?, irn_date = ?, status = ?, version = version + 1,
			total_taxable_paise = ?, total_cgst_paise = ?, total_sgst_paise = ?, total_igst_paise = ?, total_value_paise = ?,
			updated_at = datetime('now')
		WHERE invoice_number = ?;
	`, p.CustomerID, p.PlaceOfSupply, p.ReverseCharge, p.InvoiceType, p.IRN, p.IRNDate, p.Status,
		sumAssP, sumCGSTP, sumSGSTP, sumIGSTP, sumTotP, p.InvoiceNumber); err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "failed updating invoice header", err)
	}

	if err := RebuildSummaryRollupsTx(ctx, tx); err != nil {
		return err
	}

	newJSON := map[string]any{
		"status":      p.Status,
		"version":     curVersion + 1,
		"total_paise": sumTotP,
		"reason":      p.EditReason,
	}
	oldB, _ := json.Marshal(oldJSON)
	newB, _ := json.Marshal(newJSON)

	_, err = tx.ExecContext(ctx, `
		INSERT INTO audit_log (actor_user_id, actor_username, user_action, table_name, record_id, old_value, new_value)
		VALUES (?, ?, 'INVOICE_EDITED', 'invoices', ?, ?, ?);
	`, actor.UserID, actor.Username, p.InvoiceNumber, string(oldB), string(newB))
	return err
}

// BulkVerifyTx verifies eligible Imported/Draft invoices matching the explicit or filtered selection.
// Fixes the original BulkActionService bug by properly joining customers and suppliers.
func BulkVerifyTx(ctx context.Context, tx *sql.Tx, actor *models.SessionInfo, sel models.BulkSelectionPayload) (int64, int64, error) {
	var targetNumbers []string

	switch sel.Mode {
	case "explicit":
		targetNumbers = sel.InvoiceNumbers
	case "filtered", "filtered_except":
		whereSQL, args := buildFilterClauses(sel.Filter)
		rows, err := tx.QueryContext(ctx, `
			SELECT inv.invoice_number
			FROM invoices inv
			JOIN customers c ON c.id = inv.customer_id
			LEFT JOIN suppliers s ON s.id = inv.supplier_id
			WHERE `+whereSQL+`;`, args...)
		if err != nil {
			return 0, 0, apperrors.Wrap(apperrors.CodeDatabase, "failed querying filtered invoices for bulk verify", err)
		}
		excl := make(map[string]struct{}, len(sel.Excluded))
		for _, e := range sel.Excluded {
			excl[e] = struct{}{}
		}
		for rows.Next() {
			var invNo string
			if err := rows.Scan(&invNo); err != nil {
				_ = rows.Close()
				return 0, 0, err
			}
			if sel.Mode == "filtered_except" {
				if _, skip := excl[invNo]; skip {
					continue
				}
			}
			targetNumbers = append(targetNumbers, invNo)
		}
		_ = rows.Close()
	default:
		return 0, 0, apperrors.New(apperrors.CodeValidation, "invalid bulk selection mode")
	}

	var updated, skipped int64
	for _, invNo := range targetNumbers {
		res, err := tx.ExecContext(ctx, `
			UPDATE invoices
			SET status = 'Verified', version = version + 1, updated_at = datetime('now')
			WHERE invoice_number = ? AND status IN ('Imported', 'Draft');
		`, invNo)
		if err != nil {
			return updated, skipped, apperrors.Wrap(apperrors.CodeDatabase, "bulk verify update failed", err)
		}
		n, _ := res.RowsAffected()
		if n > 0 {
			updated += n
			_, _ = tx.ExecContext(ctx, `
				INSERT INTO audit_log (actor_user_id, actor_username, user_action, table_name, record_id, old_value, new_value)
				VALUES (?, ?, 'INVOICE_BULK_VERIFIED', 'invoices', ?, 'Imported/Draft', 'Verified');
			`, actor.UserID, actor.Username, invNo)
		} else {
			skipped++
		}
	}
	return updated, skipped, nil
}

// RebuildSummaryRollupsTx atomically recomputes summary_monthly_sales, summary_customer_sales, and summary_supplier_sales.
func RebuildSummaryRollupsTx(ctx context.Context, tx *sql.Tx) error {
	queries := []string{
		`DELETE FROM summary_monthly_sales;`,
		`INSERT INTO summary_monthly_sales (year_month, invoice_count, total_taxable_paise, total_cgst_paise, total_sgst_paise, total_igst_paise, total_value_paise)
		 SELECT strftime('%Y-%m', invoice_date),
		        COUNT(*),
		        COALESCE(SUM(total_taxable_paise), 0),
		        COALESCE(SUM(total_cgst_paise), 0),
		        COALESCE(SUM(total_sgst_paise), 0),
		        COALESCE(SUM(total_igst_paise), 0),
		        COALESCE(SUM(total_value_paise), 0)
		 FROM invoices
		 WHERE status NOT IN ('Cancelled', 'Draft')
		 GROUP BY strftime('%Y-%m', invoice_date);`,
		`DELETE FROM summary_customer_sales;`,
		`INSERT INTO summary_customer_sales (customer_id, invoice_count, total_taxable_paise, total_value_paise)
		 SELECT customer_id, COUNT(*), COALESCE(SUM(total_taxable_paise), 0), COALESCE(SUM(total_value_paise), 0)
		 FROM invoices
		 WHERE status NOT IN ('Cancelled', 'Draft')
		 GROUP BY customer_id;`,
		`DELETE FROM summary_supplier_sales;`,
		`INSERT INTO summary_supplier_sales (supplier_id, invoice_count, total_taxable_paise, total_value_paise)
		 SELECT supplier_id, COUNT(*), COALESCE(SUM(total_taxable_paise), 0), COALESCE(SUM(total_value_paise), 0)
		 FROM invoices
		 WHERE supplier_id IS NOT NULL AND status NOT IN ('Cancelled', 'Draft')
		 GROUP BY supplier_id;`,
	}
	for _, q := range queries {
		if _, err := tx.ExecContext(ctx, q); err != nil {
			return apperrors.Wrap(apperrors.CodeDatabase, "failed rebuilding summary rollups", err)
		}
	}
	return nil
}

// GetAuditLogs returns immutable audit_log rows for a record.
func GetAuditLogs(ctx context.Context, db *sql.DB, tableName, recordID string) ([]models.AuditLogRow, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id, timestamp, actor_username, user_action, table_name, record_id, old_value, new_value
		FROM audit_log
		WHERE table_name = ? AND record_id = ?
		ORDER BY id DESC
		LIMIT 200;
	`, tableName, recordID)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed reading audit logs", err)
	}
	defer rows.Close()

	var out []models.AuditLogRow
	for rows.Next() {
		var r models.AuditLogRow
		var oldV, newV sql.NullString
		if err := rows.Scan(&r.ID, &r.Timestamp, &r.ActorUsername, &r.UserAction, &r.TableName, &r.RecordID, &oldV, &newV); err != nil {
			return nil, err
		}
		if oldV.Valid {
			r.OldValue = &oldV.String
		}
		if newV.Valid {
			r.NewValue = &newV.String
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
