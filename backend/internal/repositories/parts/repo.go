package parts

import (
	"context"
	"database/sql"
	"strings"

	apperrors "salesmonitor/backend/internal/domain/errors"
	"salesmonitor/backend/internal/domain/models"
)

// Search searches the item catalog with live invoice sales aggregates and optional supplier/date filters.
func Search(ctx context.Context, db *sql.DB, query string, supplierID *int64, dateFrom, dateTo string) ([]models.PartSearchResult, error) {
	var args []any
	invWhere := []string{"inv.status NOT IN ('Cancelled', 'Draft')"}
	if strings.TrimSpace(dateFrom) != "" {
		invWhere = append(invWhere, "inv.invoice_date >= ?")
		args = append(args, strings.TrimSpace(dateFrom))
	}
	if strings.TrimSpace(dateTo) != "" {
		invWhere = append(invWhere, "inv.invoice_date <= ?")
		args = append(args, strings.TrimSpace(dateTo))
	}

	itemWhere := []string{"1=1"}
	if supplierID != nil && *supplierID > 0 {
		itemWhere = append(itemWhere, "i.supplier_id = ?")
		args = append(args, *supplierID)
	}
	q := strings.TrimSpace(query)
	if q != "" {
		like := "%" + q + "%"
		itemWhere = append(itemWhere, "(i.part_code LIKE ? OR i.part_name LIKE ? OR COALESCE(i.hsn_code, '') LIKE ?)")
		args = append(args, like, like, like)
	}

	sqlQuery := `
		SELECT i.id, i.part_code, i.part_name, i.hsn_code, i.uom_code,
		       i.supplier_id, s.supplier_name, i.default_gst_bps, i.default_rate_e4,
		       COUNT(DISTINCT CASE WHEN ` + strings.Join(invWhere, " AND ") + ` THEN inv.invoice_number END) AS invoice_count,
		       COUNT(DISTINCT CASE WHEN ` + strings.Join(invWhere, " AND ") + ` THEN inv.customer_id END) AS customer_count,
		       COALESCE(SUM(CASE WHEN ` + strings.Join(invWhere, " AND ") + ` THEN ii.quantity_e4 ELSE 0 END), 0) AS qty_e4,
		       COALESCE(SUM(CASE WHEN ` + strings.Join(invWhere, " AND ") + ` THEN ii.total_paise ELSE 0 END), 0) AS sales_paise,
		       (
		         SELECT ii2.rate_pre_unit_e4
		         FROM invoice_items ii2
		         JOIN invoices inv2 ON inv2.invoice_number = ii2.invoice_number
		         WHERE ii2.part_code = i.part_code AND inv2.status NOT IN ('Cancelled', 'Draft')
		         ORDER BY inv2.invoice_date DESC, ii2.id DESC
		         LIMIT 1
		       ) AS last_rate_e4
		FROM items i
		LEFT JOIN suppliers s ON s.id = i.supplier_id
		LEFT JOIN invoice_items ii ON ii.part_code = i.part_code
		LEFT JOIN invoices inv ON inv.invoice_number = ii.invoice_number
		WHERE ` + strings.Join(itemWhere, " AND ") + `
		GROUP BY i.id, i.part_code, i.part_name, i.hsn_code, i.uom_code, i.supplier_id, s.supplier_name, i.default_gst_bps, i.default_rate_e4
		ORDER BY sales_paise DESC, i.part_code ASC
		LIMIT 500;
	`

	// Note: invWhere args repeat 4 times inside CASE WHEN expressions before itemWhere args.
	var invArgs []any
	if strings.TrimSpace(dateFrom) != "" {
		invArgs = append(invArgs, strings.TrimSpace(dateFrom))
	}
	if strings.TrimSpace(dateTo) != "" {
		invArgs = append(invArgs, strings.TrimSpace(dateTo))
	}
	var allArgs []any
	for range 4 {
		allArgs = append(allArgs, invArgs...)
	}
	if supplierID != nil && *supplierID > 0 {
		allArgs = append(allArgs, *supplierID)
	}
	if q != "" {
		like := "%" + q + "%"
		allArgs = append(allArgs, like, like, like)
	}
	_ = args

	rows, err := db.QueryContext(ctx, sqlQuery, allArgs...)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed searching parts catalog", err)
	}
	defer rows.Close()

	var out []models.PartSearchResult
	for rows.Next() {
		var r models.PartSearchResult
		var hsn, supName sql.NullString
		var supID, lastRateE4 sql.NullInt64
		var defaultGSTBps, defaultRateE4, qtyE4, salesPaise int64

		if err := rows.Scan(
			&r.ID, &r.PartCode, &r.PartName, &hsn, &r.UOMCode,
			&supID, &supName, &defaultGSTBps, &defaultRateE4,
			&r.InvoiceCount, &r.CustomerCount, &qtyE4, &salesPaise, &lastRateE4,
		); err != nil {
			return nil, err
		}
		if hsn.Valid {
			r.HSNCode = &hsn.String
		}
		if supID.Valid {
			v := supID.Int64
			r.SupplierID = &v
		}
		if supName.Valid {
			r.SupplierName = &supName.String
		}
		r.DefaultGSTRate = float64(defaultGSTBps) / 100.0
		r.DefaultRate = float64(defaultRateE4) / 10000.0
		r.TotalQuantitySold = float64(qtyE4) / 10000.0
		r.TotalSalesValue = models.PaiseToRupees(salesPaise)
		if lastRateE4.Valid {
			v := float64(lastRateE4.Int64) / 10000.0
			r.LastSoldRate = &v
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// GetInvoiceHistory returns up to 500 invoice line records for a part_code within optional date bounds.
func GetInvoiceHistory(ctx context.Context, db *sql.DB, partCode, dateFrom, dateTo string) ([]models.PartInvoiceHistoryRow, error) {
	where := []string{"ii.part_code = ?"}
	args := []any{strings.TrimSpace(partCode)}
	if strings.TrimSpace(dateFrom) != "" {
		where = append(where, "inv.invoice_date >= ?")
		args = append(args, strings.TrimSpace(dateFrom))
	}
	if strings.TrimSpace(dateTo) != "" {
		where = append(where, "inv.invoice_date <= ?")
		args = append(args, strings.TrimSpace(dateTo))
	}

	query := `
		SELECT inv.invoice_number, inv.invoice_date, c.customer_code, c.report_name,
		       ii.quantity_e4, ii.rate_pre_unit_e4, ii.assessable_paise,
		       ii.cgst_paise, ii.sgst_paise, ii.igst_paise, ii.total_paise, inv.status
		FROM invoice_items ii
		JOIN invoices inv ON inv.invoice_number = ii.invoice_number
		JOIN customers c ON c.id = inv.customer_id
		WHERE ` + strings.Join(where, " AND ") + `
		ORDER BY inv.invoice_date DESC, inv.id DESC
		LIMIT 500;
	`

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed querying part invoice history", err)
	}
	defer rows.Close()

	var out []models.PartInvoiceHistoryRow
	for rows.Next() {
		var r models.PartInvoiceHistoryRow
		var qtyE4, rateE4, assP, cP, sP, iP, totP int64
		if err := rows.Scan(
			&r.InvoiceNumber, &r.InvoiceDate, &r.CustomerCode, &r.CustomerName,
			&qtyE4, &rateE4, &assP, &cP, &sP, &iP, &totP, &r.Status,
		); err != nil {
			return nil, err
		}
		r.Quantity = float64(qtyE4) / 10000.0
		r.RatePreUnit = float64(rateE4) / 10000.0
		r.AssessableValue = models.PaiseToRupees(assP)
		r.CGSTAmount = models.PaiseToRupees(cP)
		r.SGSTAmount = models.PaiseToRupees(sP)
		r.IGSTAmount = models.PaiseToRupees(iP)
		r.TotalValue = models.PaiseToRupees(totP)
		out = append(out, r)
	}
	return out, rows.Err()
}

// GetPriceHistory returns recorded base price changes for an item_id.
func GetPriceHistory(ctx context.Context, db *sql.DB, itemID int64) ([]models.PartPriceHistoryRow, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id, item_id, old_rate_e4, new_rate_e4, effective_from, changed_by, created_at
		FROM item_price_history
		WHERE item_id = ?
		ORDER BY effective_from DESC, id DESC;
	`, itemID)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed loading item price history", err)
	}
	defer rows.Close()

	var out []models.PartPriceHistoryRow
	for rows.Next() {
		var r models.PartPriceHistoryRow
		var oldE4, newE4 int64
		if err := rows.Scan(&r.ID, &r.ItemID, &oldE4, &newE4, &r.EffectiveFrom, &r.ChangedBy, &r.CreatedAt); err != nil {
			return nil, err
		}
		r.OldRate = float64(oldE4) / 10000.0
		r.NewRate = float64(newE4) / 10000.0
		out = append(out, r)
	}
	return out, rows.Err()
}
