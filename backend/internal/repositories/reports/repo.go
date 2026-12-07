package reports

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	apperrors "salesmonitor/backend/internal/domain/errors"
	"salesmonitor/backend/internal/domain/models"
)

// ListFinancialYears returns configured financial years or synthesizes the current active FY if none seeded yet.
func ListFinancialYears(ctx context.Context, db *sql.DB) ([]models.FinancialYearRow, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id, fy_label, start_date, end_date, is_active
		FROM financial_years
		ORDER BY start_date DESC;
	`)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed listing financial years", err)
	}
	defer rows.Close()

	var out []models.FinancialYearRow
	for rows.Next() {
		var r models.FinancialYearRow
		var act int
		if err := rows.Scan(&r.ID, &r.FYLabel, &r.StartDate, &r.EndDate, &act); err != nil {
			return nil, err
		}
		r.IsActive = act == 1
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(out) == 0 {
		s, e, lbl := DefaultIndianFYBounds(time.Now())
		out = append(out, models.FinancialYearRow{ID: 0, FYLabel: lbl, StartDate: s, EndDate: e, IsActive: true})
	}
	return out, nil
}

// DefaultIndianFYBounds returns April 1 .. March 31 boundaries and FY label for the given reference time.
func DefaultIndianFYBounds(now time.Time) (string, string, string) {
	y := now.Year()
	if now.Month() < time.April {
		y--
	}
	return fmt.Sprintf("%04d-04-01", y), fmt.Sprintf("%04d-03-31", y+1), fmt.Sprintf("FY %04d-%02d", y, (y+1)%100)
}

// ResolveActivePeriod picks explicit bounds when supplied, else active financial_year row, else current Indian FY.
func ResolveActivePeriod(ctx context.Context, db *sql.DB, dateFrom, dateTo string) (string, string) {
	if strings.TrimSpace(dateFrom) != "" && strings.TrimSpace(dateTo) != "" {
		return strings.TrimSpace(dateFrom), strings.TrimSpace(dateTo)
	}
	var s, e string
	err := db.QueryRowContext(ctx, `SELECT start_date, end_date FROM financial_years WHERE is_active = 1 LIMIT 1;`).Scan(&s, &e)
	if err == nil && s != "" && e != "" {
		return s, e
	}
	s, e, _ = DefaultIndianFYBounds(time.Now())
	return s, e
}

// QueryMonthlySeries aggregates active sales invoices by calendar month (YYYY-MM).
func QueryMonthlySeries(ctx context.Context, db *sql.DB, dateFrom, dateTo string) ([]models.MonthlySalesRow, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT substr(invoice_date, 1, 7) AS ym,
		       COALESCE(SUM(total_taxable_paise), 0),
		       COALESCE(SUM(total_cgst_paise), 0),
		       COALESCE(SUM(total_sgst_paise), 0),
		       COALESCE(SUM(total_igst_paise), 0),
		       COALESCE(SUM(total_value_paise), 0),
		       COUNT(*)
		FROM invoices
		WHERE invoice_date BETWEEN ? AND ?
		  AND status NOT IN ('Cancelled', 'Draft')
		GROUP BY ym
		ORDER BY ym ASC;
	`, dateFrom, dateTo)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed querying monthly sales", err)
	}
	defer rows.Close()
	var out []models.MonthlySalesRow
	for rows.Next() {
		var r models.MonthlySalesRow
		var txP, cgP, sgP, igP, valP int64
		if err := rows.Scan(&r.MonthLabel, &txP, &cgP, &sgP, &igP, &valP, &r.InvoiceCount); err != nil {
			return nil, err
		}
		r.TotalTaxable = models.PaiseToRupees(txP)
		r.TotalCGST = models.PaiseToRupees(cgP)
		r.TotalSGST = models.PaiseToRupees(sgP)
		r.TotalIGST = models.PaiseToRupees(igP)
		r.TotalValue = models.PaiseToRupees(valP)
		out = append(out, r)
	}
	return out, rows.Err()
}

// QueryGSTRateSummary breaks down active sales across effective GST rate slabs.
func QueryGSTRateSummary(ctx context.Context, db *sql.DB, dateFrom, dateTo string) ([]models.GstRateSummaryRow, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT CASE
		           WHEN ii.igst_bps > 0 THEN ii.igst_bps
		           WHEN ii.cgst_bps > 0 THEN ii.cgst_bps * 2
		           ELSE 0
		       END AS rate_bps,
		       COALESCE(SUM(ii.assessable_paise), 0),
		       COALESCE(SUM(ii.cgst_paise), 0),
		       COALESCE(SUM(ii.sgst_paise), 0),
		       COALESCE(SUM(ii.igst_paise), 0),
		       COALESCE(SUM(ii.cgst_paise + ii.sgst_paise + ii.igst_paise), 0),
		       COUNT(DISTINCT ii.invoice_number)
		FROM invoice_items ii
		JOIN invoices i ON i.invoice_number = ii.invoice_number
		WHERE i.invoice_date BETWEEN ? AND ?
		  AND i.status NOT IN ('Cancelled', 'Draft')
		GROUP BY rate_bps
		ORDER BY rate_bps ASC;
	`, dateFrom, dateTo)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed querying GST rate summary", err)
	}
	defer rows.Close()
	var out []models.GstRateSummaryRow
	for rows.Next() {
		var r models.GstRateSummaryRow
		var rateBps, txP, cgP, sgP, igP, totTaxP int64
		if err := rows.Scan(&rateBps, &txP, &cgP, &sgP, &igP, &totTaxP, &r.InvoiceCount); err != nil {
			return nil, err
		}
		r.GstRate = float64(rateBps) / 100.0
		r.TaxableAmt = models.PaiseToRupees(txP)
		r.CGSTAmount = models.PaiseToRupees(cgP)
		r.SGSTAmount = models.PaiseToRupees(sgP)
		r.IGSTAmount = models.PaiseToRupees(igP)
		r.TotalTax = models.PaiseToRupees(totTaxP)
		out = append(out, r)
	}
	return out, rows.Err()
}

// QueryTopCustomers returns top N customers ordered by active gross sales value.
func QueryTopCustomers(ctx context.Context, db *sql.DB, dateFrom, dateTo string, limit int) ([]models.RankingRow, error) {
	if limit <= 0 {
		limit = 10
	}
	rows, err := db.QueryContext(ctx, `
		SELECT c.customer_code, c.report_name, COALESCE(SUM(i.total_value_paise), 0), COUNT(DISTINCT i.invoice_number)
		FROM invoices i
		JOIN customers c ON c.id = i.customer_id
		WHERE i.invoice_date BETWEEN ? AND ?
		  AND i.status NOT IN ('Cancelled', 'Draft')
		GROUP BY c.id
		ORDER BY 3 DESC
		LIMIT ?;
	`, dateFrom, dateTo, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.RankingRow
	rank := 1
	for rows.Next() {
		var r models.RankingRow
		var valP int64
		if err := rows.Scan(&r.Code, &r.Name, &valP, &r.InvoiceCount); err != nil {
			return nil, err
		}
		r.Rank = rank
		r.TotalValue = models.PaiseToRupees(valP)
		rank++
		out = append(out, r)
	}
	return out, rows.Err()
}

// QueryTopSuppliers returns top N suppliers ordered by active sales value.
func QueryTopSuppliers(ctx context.Context, db *sql.DB, dateFrom, dateTo string, limit int) ([]models.RankingRow, error) {
	if limit <= 0 {
		limit = 10
	}
	rows, err := db.QueryContext(ctx, `
		SELECT s.supplier_code, s.supplier_name, COALESCE(SUM(i.total_value_paise), 0), COUNT(DISTINCT i.invoice_number)
		FROM invoices i
		JOIN suppliers s ON s.id = i.supplier_id
		WHERE i.invoice_date BETWEEN ? AND ?
		  AND i.status NOT IN ('Cancelled', 'Draft')
		GROUP BY s.id
		ORDER BY 3 DESC
		LIMIT ?;
	`, dateFrom, dateTo, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.RankingRow
	rank := 1
	for rows.Next() {
		var r models.RankingRow
		var valP int64
		if err := rows.Scan(&r.Code, &r.Name, &valP, &r.InvoiceCount); err != nil {
			return nil, err
		}
		r.Rank = rank
		r.TotalValue = models.PaiseToRupees(valP)
		rank++
		out = append(out, r)
	}
	return out, rows.Err()
}

// QueryTopParts returns top N parts ordered by line total value.
func QueryTopParts(ctx context.Context, db *sql.DB, dateFrom, dateTo string, limit int) ([]models.RankingRow, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := db.QueryContext(ctx, `
		SELECT ii.part_code,
		       COALESCE(MAX(it.part_name), MAX(ii.description), ii.part_code),
		       COALESCE(SUM(ii.total_paise), 0),
		       COALESCE(SUM(ii.quantity_e4), 0),
		       COUNT(DISTINCT ii.invoice_number)
		FROM invoice_items ii
		JOIN invoices i ON i.invoice_number = ii.invoice_number
		LEFT JOIN items it ON it.part_code = ii.part_code
		WHERE i.invoice_date BETWEEN ? AND ?
		  AND i.status NOT IN ('Cancelled', 'Draft')
		GROUP BY ii.part_code
		ORDER BY 3 DESC
		LIMIT ?;
	`, dateFrom, dateTo, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.RankingRow
	rank := 1
	for rows.Next() {
		var r models.RankingRow
		var valP, qtyE4 int64
		if err := rows.Scan(&r.Code, &r.Name, &valP, &qtyE4, &r.InvoiceCount); err != nil {
			return nil, err
		}
		r.Rank = rank
		r.TotalValue = models.PaiseToRupees(valP)
		r.TotalQty = float64(qtyE4) / 10000.0
		rank++
		out = append(out, r)
	}
	return out, rows.Err()
}

// --- Category 3-Level Report Queries ---

func buildInvoiceStatusPredicate(includeCancelled bool) string {
	if includeCancelled {
		return "i.status NOT IN ('Draft')"
	}
	return "i.status NOT IN ('Cancelled', 'Draft')"
}

// QueryCategoryReport generates Level 1 category aggregation and grand totals.
func QueryCategoryReport(ctx context.Context, db *sql.DB, f models.CategoryReportFilter) (*models.CategoryReportResult, error) {
	dateFrom, dateTo := ResolveActivePeriod(ctx, db, f.DateFrom, f.DateTo)
	f.DateFrom = dateFrom
	f.DateTo = dateTo
	statusPred := buildInvoiceStatusPredicate(f.IncludeCancelled)

	var args []any
	args = append(args, dateFrom, dateTo)
	catFilterSQL := ""
	if len(f.CategoryIDs) > 0 {
		var ph []string
		for _, id := range f.CategoryIDs {
			ph = append(ph, "?")
			args = append(args, id)
		}
		catFilterSQL = " AND COALESCE(c.category_id, 0) IN (" + strings.Join(ph, ",") + ")"
	}

	havingSQL := "HAVING COUNT(DISTINCT i.invoice_number) > 0"
	if f.ShowEmpty {
		havingSQL = ""
	}

	rows, err := db.QueryContext(ctx, `
		SELECT c.category_id,
		       COALESCE(cc.name, 'Uncategorized') AS cat_name,
		       COUNT(DISTINCT c.id),
		       COUNT(DISTINCT i.invoice_number),
		       COALESCE(SUM(i.total_taxable_paise), 0),
		       COALESCE(SUM(i.total_cgst_paise), 0),
		       COALESCE(SUM(i.total_sgst_paise), 0),
		       COALESCE(SUM(i.total_igst_paise), 0),
		       COALESCE(SUM(i.total_value_paise), 0)
		FROM invoices i
		JOIN customers c ON c.id = i.customer_id
		LEFT JOIN customer_categories cc ON cc.id = c.category_id
		WHERE i.invoice_date BETWEEN ? AND ?
		  AND `+statusPred+catFilterSQL+`
		GROUP BY c.category_id, cat_name
		`+havingSQL+`
		ORDER BY 9 DESC, cat_name ASC;
	`, args...)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed querying category report", err)
	}
	defer rows.Close()

	res := &models.CategoryReportResult{
		Filter:      f,
		GeneratedAt: time.Now().Format(time.RFC3339),
	}
	var taxP, cgP, sgP, igP, valP, topValP int64
	var topName string

	for rows.Next() {
		var r models.CategorySalesRow
		var catID sql.NullInt64
		var rTax, rCG, rSG, rIG, rVal int64
		if err := rows.Scan(&catID, &r.CategoryName, &r.CustomerCount, &r.InvoiceCount, &rTax, &rCG, &rSG, &rIG, &rVal); err != nil {
			return nil, err
		}
		if catID.Valid {
			v := catID.Int64
			r.CategoryID = &v
		}
		r.TotalTaxable = models.PaiseToRupees(rTax)
		r.TotalCGST = models.PaiseToRupees(rCG)
		r.TotalSGST = models.PaiseToRupees(rSG)
		r.TotalIGST = models.PaiseToRupees(rIG)
		r.TotalValue = models.PaiseToRupees(rVal)
		res.Rows = append(res.Rows, r)

		res.Totals.TotalCustomers += r.CustomerCount
		res.Totals.TotalInvoices += r.InvoiceCount
		taxP += rTax
		cgP += rCG
		sgP += rSG
		igP += rIG
		valP += rVal
		if rVal > topValP {
			topValP = rVal
			topName = r.CategoryName
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	res.Totals.TotalCategories = len(res.Rows)
	res.Totals.TotalTaxable = models.PaiseToRupees(taxP)
	res.Totals.TotalCGST = models.PaiseToRupees(cgP)
	res.Totals.TotalSGST = models.PaiseToRupees(sgP)
	res.Totals.TotalIGST = models.PaiseToRupees(igP)
	res.Totals.GrandTotalValue = models.PaiseToRupees(valP)
	res.Totals.LargestCategoryName = topName
	if valP > 0 {
		res.Totals.LargestCategoryShare = float64(models.HalfUpDiv(topValP*10000, valP)) / 100.0
	}
	return res, nil
}

// QueryCategoryCustomerBreakdown returns Level 2 customers inside a category (or Uncategorized when categoryID == nil).
func QueryCategoryCustomerBreakdown(ctx context.Context, db *sql.DB, f models.CategoryReportFilter, categoryID *int64) ([]models.CategoryCustomerBreakdownRow, error) {
	dateFrom, dateTo := ResolveActivePeriod(ctx, db, f.DateFrom, f.DateTo)
	statusPred := buildInvoiceStatusPredicate(f.IncludeCancelled)

	catPred := "c.category_id IS NULL"
	args := []any{dateFrom, dateTo}
	if categoryID != nil {
		catPred = "c.category_id = ?"
		args = append(args, *categoryID)
	}

	rows, err := db.QueryContext(ctx, `
		SELECT c.id, c.customer_code, c.report_name,
		       COUNT(DISTINCT i.invoice_number),
		       MAX(i.invoice_date),
		       COALESCE(SUM(i.total_taxable_paise), 0),
		       COALESCE(SUM(i.total_cgst_paise + i.total_sgst_paise + i.total_igst_paise), 0),
		       COALESCE(SUM(i.total_value_paise), 0)
		FROM invoices i
		JOIN customers c ON c.id = i.customer_id
		WHERE i.invoice_date BETWEEN ? AND ?
		  AND `+statusPred+` AND `+catPred+`
		GROUP BY c.id
		ORDER BY 8 DESC;
	`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.CategoryCustomerBreakdownRow
	for rows.Next() {
		var r models.CategoryCustomerBreakdownRow
		var lastDt sql.NullString
		var taxP, gstP, valP int64
		if err := rows.Scan(&r.CustomerID, &r.CustomerCode, &r.ReportName, &r.InvoiceCount, &lastDt, &taxP, &gstP, &valP); err != nil {
			return nil, err
		}
		if lastDt.Valid {
			v := lastDt.String
			r.LastInvoiceDate = &v
		}
		r.TotalTaxable = models.PaiseToRupees(taxP)
		r.TotalGST = models.PaiseToRupees(gstP)
		r.TotalValue = models.PaiseToRupees(valP)
		out = append(out, r)
	}
	return out, rows.Err()
}

// --- HSN Report & GSTR-1 Table 12 (3-Level Drilldown) ---

// QueryHSNReport generates Level 1 HSN + UOM(UQC) + GST Rate summary matching GSTR-1 Table 12.
func QueryHSNReport(ctx context.Context, db *sql.DB, f models.HsnReportFilter) (*models.HsnReportResult, error) {
	dateFrom, dateTo := ResolveActivePeriod(ctx, db, f.DateFrom, f.DateTo)
	f.DateFrom = dateFrom
	f.DateTo = dateTo
	statusPred := buildInvoiceStatusPredicate(f.IncludeCancelled)

	var args []any
	args = append(args, dateFrom, dateTo)
	hsnFilterSQL := ""
	if len(f.HSNCodes) > 0 {
		var ph []string
		for _, c := range f.HSNCodes {
			ph = append(ph, "?")
			args = append(args, strings.TrimSpace(c))
		}
		hsnFilterSQL = " AND COALESCE(NULLIF(TRIM(ii.hsn_code), ''), NULLIF(TRIM(it.hsn_code), ''), 'UNASSIGNED') IN (" + strings.Join(ph, ",") + ")"
	}

	rows, err := db.QueryContext(ctx, `
		SELECT COALESCE(NULLIF(TRIM(ii.hsn_code), ''), NULLIF(TRIM(it.hsn_code), ''), 'UNASSIGNED') AS eff_hsn,
		       COALESCE(MAX(hm.description), '') AS hsn_desc,
		       COALESCE(NULLIF(TRIM(ii.uom_code), ''), 'NOS') AS uom_code,
		       COALESCE(MAX(u.uqc_code), COALESCE(NULLIF(TRIM(ii.uom_code), ''), 'NOS')) AS uqc,
		       CASE
		           WHEN ii.igst_bps > 0 THEN ii.igst_bps
		           WHEN ii.cgst_bps > 0 THEN ii.cgst_bps * 2
		           ELSE 0
		       END AS gst_bps,
		       COALESCE(SUM(ii.quantity_e4), 0),
		       COUNT(DISTINCT ii.part_code),
		       COUNT(DISTINCT i.customer_id),
		       COUNT(DISTINCT i.invoice_number),
		       COALESCE(SUM(ii.assessable_paise), 0),
		       COALESCE(SUM(ii.cgst_paise), 0),
		       COALESCE(SUM(ii.sgst_paise), 0),
		       COALESCE(SUM(ii.igst_paise), 0),
		       COALESCE(SUM(ii.cgst_paise + ii.sgst_paise + ii.igst_paise), 0),
		       COALESCE(SUM(ii.total_paise), 0)
		FROM invoice_items ii
		JOIN invoices i ON i.invoice_number = ii.invoice_number
		LEFT JOIN items it ON it.part_code = ii.part_code
		LEFT JOIN hsn_master hm ON hm.hsn_code = COALESCE(NULLIF(TRIM(ii.hsn_code), ''), NULLIF(TRIM(it.hsn_code), ''))
		LEFT JOIN uoms u ON u.uom_code = COALESCE(NULLIF(TRIM(ii.uom_code), ''), 'NOS')
		WHERE i.invoice_date BETWEEN ? AND ?
		  AND `+statusPred+hsnFilterSQL+`
		GROUP BY eff_hsn, ii.uom_code, gst_bps
		ORDER BY 15 DESC, eff_hsn ASC;
	`, args...)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed querying HSN report", err)
	}
	defer rows.Close()

	res := &models.HsnReportResult{
		Filter:      f,
		GeneratedAt: time.Now().Format(time.RFC3339),
	}
	var qtyE4, taxP, cgP, sgP, igP, totTaxP, valP, topValP int64
	var topCode, topDesc string

	for rows.Next() {
		var r models.HsnSalesRow
		var gBps, rQty, rTax, rCG, rSG, rIG, rTTax, rVal int64
		if err := rows.Scan(
			&r.HSNCode, &r.Description, &r.UOMCode, &r.UQC, &gBps, &rQty,
			&r.ItemCount, &r.CustomerCount, &r.InvoiceCount,
			&rTax, &rCG, &rSG, &rIG, &rTTax, &rVal,
		); err != nil {
			return nil, err
		}
		r.GSTRate = float64(gBps) / 100.0
		r.TotalQuantity = float64(rQty) / 10000.0
		r.TotalTaxable = models.PaiseToRupees(rTax)
		r.TotalCGST = models.PaiseToRupees(rCG)
		r.TotalSGST = models.PaiseToRupees(rSG)
		r.TotalIGST = models.PaiseToRupees(rIG)
		r.TotalTax = models.PaiseToRupees(rTTax)
		r.TotalValue = models.PaiseToRupees(rVal)
		res.Rows = append(res.Rows, r)

		qtyE4 += rQty
		taxP += rTax
		cgP += rCG
		sgP += rSG
		igP += rIG
		totTaxP += rTTax
		valP += rVal
		res.Totals.TotalItems += r.ItemCount
		res.Totals.TotalCustomers += r.CustomerCount
		res.Totals.TotalInvoices += r.InvoiceCount
		if rVal > topValP {
			topValP = rVal
			topCode = r.HSNCode
			topDesc = r.Description
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	res.Totals.TotalHSNCodes = len(res.Rows)
	res.Totals.TotalQuantity = float64(qtyE4) / 10000.0
	res.Totals.TotalTaxable = models.PaiseToRupees(taxP)
	res.Totals.TotalCGST = models.PaiseToRupees(cgP)
	res.Totals.TotalSGST = models.PaiseToRupees(sgP)
	res.Totals.TotalIGST = models.PaiseToRupees(igP)
	res.Totals.TotalTax = models.PaiseToRupees(totTaxP)
	res.Totals.GrandTotalValue = models.PaiseToRupees(valP)
	res.Totals.TopHSNCode = topCode
	res.Totals.TopHSNDescription = topDesc
	if valP > 0 {
		res.Totals.TopHSNShare = float64(models.HalfUpDiv(topValP*10000, valP)) / 100.0
	}
	return res, nil
}

// QueryHSNItemBreakdown returns Level 2 parts sold under an HSN code.
func QueryHSNItemBreakdown(ctx context.Context, db *sql.DB, f models.HsnReportFilter, hsnCode string) ([]models.HsnItemBreakdownRow, error) {
	dateFrom, dateTo := ResolveActivePeriod(ctx, db, f.DateFrom, f.DateTo)
	statusPred := buildInvoiceStatusPredicate(f.IncludeCancelled)

	rows, err := db.QueryContext(ctx, `
		SELECT COALESCE(NULLIF(TRIM(ii.hsn_code), ''), NULLIF(TRIM(it.hsn_code), ''), 'UNASSIGNED') AS eff_hsn,
		       ii.part_code,
		       COALESCE(MAX(it.part_name), MAX(ii.description), ii.part_code),
		       COALESCE(NULLIF(TRIM(ii.uom_code), ''), 'NOS'),
		       COALESCE(MAX(it.default_gst_bps), 0),
		       COALESCE(SUM(ii.quantity_e4), 0),
		       COUNT(DISTINCT i.customer_id),
		       COUNT(DISTINCT i.invoice_number),
		       COALESCE(SUM(ii.assessable_paise), 0),
		       COALESCE(SUM(ii.cgst_paise), 0),
		       COALESCE(SUM(ii.sgst_paise), 0),
		       COALESCE(SUM(ii.igst_paise), 0),
		       COALESCE(SUM(ii.cgst_paise + ii.sgst_paise + ii.igst_paise), 0),
		       COALESCE(SUM(ii.total_paise), 0)
		FROM invoice_items ii
		JOIN invoices i ON i.invoice_number = ii.invoice_number
		LEFT JOIN items it ON it.part_code = ii.part_code
		WHERE i.invoice_date BETWEEN ? AND ?
		  AND `+statusPred+`
		  AND COALESCE(NULLIF(TRIM(ii.hsn_code), ''), NULLIF(TRIM(it.hsn_code), ''), 'UNASSIGNED') = ?
		GROUP BY eff_hsn, ii.part_code, ii.uom_code
		ORDER BY 14 DESC;
	`, dateFrom, dateTo, strings.TrimSpace(hsnCode))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.HsnItemBreakdownRow
	for rows.Next() {
		var r models.HsnItemBreakdownRow
		var gBps, qE4, taxP, cgP, sgP, igP, tTaxP, valP int64
		if err := rows.Scan(&r.HSNCode, &r.PartCode, &r.PartName, &r.UOMCode, &gBps, &qE4, &r.CustomerCount, &r.InvoiceCount, &taxP, &cgP, &sgP, &igP, &tTaxP, &valP); err != nil {
			return nil, err
		}
		r.GSTRate = float64(gBps) / 100.0
		r.TotalQuantity = float64(qE4) / 10000.0
		r.TotalTaxable = models.PaiseToRupees(taxP)
		if r.TotalQuantity > 0 {
			r.AvgRate = float64(models.HalfUpDiv(taxP*10000, qE4)) / 100.0
		}
		r.TotalCGST = models.PaiseToRupees(cgP)
		r.TotalSGST = models.PaiseToRupees(sgP)
		r.TotalIGST = models.PaiseToRupees(igP)
		r.TotalTax = models.PaiseToRupees(tTaxP)
		r.TotalValue = models.PaiseToRupees(valP)
		out = append(out, r)
	}
	return out, rows.Err()
}

// QueryHSNInvoiceBreakdown returns Level 3 invoice line items under an HSN (and optional partCode).
func QueryHSNInvoiceBreakdown(ctx context.Context, db *sql.DB, f models.HsnReportFilter, hsnCode, partCode string) ([]models.HsnInvoiceBreakdownRow, error) {
	dateFrom, dateTo := ResolveActivePeriod(ctx, db, f.DateFrom, f.DateTo)
	statusPred := buildInvoiceStatusPredicate(f.IncludeCancelled)

	args := []any{dateFrom, dateTo, strings.TrimSpace(hsnCode)}
	partPred := ""
	if strings.TrimSpace(partCode) != "" {
		partPred = " AND ii.part_code = ?"
		args = append(args, strings.TrimSpace(partCode))
	}

	rows, err := db.QueryContext(ctx, `
		SELECT i.invoice_number, i.invoice_date, c.customer_code, c.report_name,
		       ii.part_code, COALESCE(it.part_name, ii.description, ii.part_code),
		       ii.quantity_e4, COALESCE(NULLIF(TRIM(ii.uom_code), ''), 'NOS'), ii.rate_pre_unit_e4,
		       ii.assessable_paise, ii.cgst_bps, ii.cgst_paise, ii.sgst_bps, ii.sgst_paise,
		       ii.igst_bps, ii.igst_paise, ii.total_paise, i.status
		FROM invoice_items ii
		JOIN invoices i ON i.invoice_number = ii.invoice_number
		JOIN customers c ON c.id = i.customer_id
		LEFT JOIN items it ON it.part_code = ii.part_code
		WHERE i.invoice_date BETWEEN ? AND ?
		  AND `+statusPred+`
		  AND COALESCE(NULLIF(TRIM(ii.hsn_code), ''), NULLIF(TRIM(it.hsn_code), ''), 'UNASSIGNED') = ?`+partPred+`
		ORDER BY i.invoice_date DESC, i.invoice_number DESC;
	`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.HsnInvoiceBreakdownRow
	for rows.Next() {
		var r models.HsnInvoiceBreakdownRow
		var qE4, rateE4, taxP, cBps, cgP, sBps, sgP, iBps, igP, valP int64
		if err := rows.Scan(
			&r.InvoiceNumber, &r.InvoiceDate, &r.CustomerCode, &r.CustomerName,
			&r.PartCode, &r.PartName, &qE4, &r.UOMCode, &rateE4,
			&taxP, &cBps, &cgP, &sBps, &sgP, &iBps, &igP, &valP, &r.Status,
		); err != nil {
			return nil, err
		}
		r.Quantity = float64(qE4) / 10000.0
		r.RatePreUnit = float64(rateE4) / 10000.0
		r.AssessableValue = models.PaiseToRupees(taxP)
		r.CGSTRate = float64(cBps) / 100.0
		r.CGSTAmount = models.PaiseToRupees(cgP)
		r.SGSTRate = float64(sBps) / 100.0
		r.SGSTAmount = models.PaiseToRupees(sgP)
		r.IGSTRate = float64(iBps) / 100.0
		r.IGSTAmount = models.PaiseToRupees(igP)
		r.TotalValue = models.PaiseToRupees(valP)
		out = append(out, r)
	}
	return out, rows.Err()
}
