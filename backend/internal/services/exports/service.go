package exports

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"salesmonitor/backend/internal/auth"
	"salesmonitor/backend/internal/database/connection"
	apperrors "salesmonitor/backend/internal/domain/errors"
	"salesmonitor/backend/internal/domain/models"
	reprepo "salesmonitor/backend/internal/repositories/reports"

	"github.com/go-pdf/fpdf"
	"github.com/xuri/excelize/v2"
)

// Service handles Tally, Standard Excel, CSV, PDF, and Category/HSN report exports.
type Service struct {
	dbMgr   *connection.Manager
	authSvc *auth.Service
}

// NewService constructs the Exports service.
func NewService(dbMgr *connection.Manager, authSvc *auth.Service) *Service {
	return &Service{dbMgr: dbMgr, authSvc: authSvc}
}

// QueryTallyRows fetches item-level export rows joined cleanly across invoices, customers, items, and HSNs.
func (s *Service) QueryTallyRows(ctx context.Context, opts models.TallyExportOptions) ([]models.TallyExportRow, error) {
	if _, err := s.authSvc.RequireRole(); err != nil {
		return nil, err
	}
	h, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	dFrom, dTo := reprepo.ResolveActivePeriod(ctx, h.DB, opts.DateFrom, opts.DateTo)

	var regCode string
	_ = h.DB.QueryRowContext(ctx, `SELECT value FROM app_settings WHERE key = 'tally_register_code';`).Scan(&regCode)
	if strings.TrimSpace(regCode) == "" {
		regCode = "TF"
	}

	args := []any{dFrom, dTo}
	statusClause := ""
	st := strings.TrimSpace(opts.StatusFilter)
	if st != "" && st != "ALL" {
		statusClause = " AND i.status = ?"
		args = append(args, st)
	}

	rows, err := h.DB.QueryContext(ctx, `
		SELECT c.customer_code,
		       COALESCE(NULLIF(TRIM(c.tally_customer_name), ''), c.report_name) AS cust_name,
		       i.invoice_date,
		       i.invoice_number,
		       ii.part_code,
		       COALESCE(it.part_name, ii.description, ii.part_code) AS part_name,
		       COALESCE(NULLIF(TRIM(ii.hsn_code), ''), NULLIF(TRIM(it.hsn_code), ''), '') AS tariff,
		       ii.quantity_e4,
		       ii.rate_pre_unit_e4,
		       ii.assessable_paise,
		       ii.cgst_paise,
		       ii.sgst_paise,
		       ii.igst_paise,
		       ii.total_paise,
		       i.total_value_paise,
		       ii.cgst_bps,
		       ii.igst_bps
		FROM invoice_items ii
		JOIN invoices i ON i.invoice_number = ii.invoice_number
		JOIN customers c ON c.id = i.customer_id
		LEFT JOIN items it ON it.part_code = ii.part_code
		WHERE i.invoice_date BETWEEN ? AND ?
		  AND i.status NOT IN ('Cancelled', 'Draft')`+statusClause+`
		ORDER BY i.invoice_date ASC, i.invoice_number ASC, ii.id ASC;
	`, args...)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed querying export rows", err)
	}
	defer rows.Close()

	var out []models.TallyExportRow
	for rows.Next() {
		var r models.TallyExportRow
		var qE4, rE4, assP, cgP, sgP, igP, lineTotP, invTotP, cBps, iBps int64
		if err := rows.Scan(
			&r.CustCode, &r.CustName, &r.InvDate, &r.InvNo,
			&r.PartCode, &r.PartName, &r.Tariff,
			&qE4, &rE4, &assP, &cgP, &sgP, &igP, &lineTotP, &invTotP,
			&cBps, &iBps,
		); err != nil {
			return nil, err
		}
		r.ReType = regCode
		r.Qty = float64(qE4) / 10000.0
		r.BasPrice = float64(rE4) / 10000.0
		r.AssVal = models.PaiseToRupees(assP)
		r.CGST = models.PaiseToRupees(cgP)
		r.SGST = models.PaiseToRupees(sgP)
		r.IGST = models.PaiseToRupees(igP)
		r.Amot = models.PaiseToRupees(lineTotP)
		r.InvVal = models.PaiseToRupees(invTotP)
		if igP > 0 || iBps > 0 {
			r.IGSTYesNo = "Y"
			r.Percentage = float64(iBps) / 100.0
		} else {
			r.IGSTYesNo = "N"
			r.Percentage = float64(cBps*2) / 100.0
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// TransformTallyRows applies either single-row per invoice merging ("merge")
// or multi-rate suffix splitting ("suffix": first GST rate keeps InvNo, next append 'A', 'B', ...).
func TransformTallyRows(rows []models.TallyExportRow, splitMode string) []models.TallyExportRow {
	mode := strings.ToLower(strings.TrimSpace(splitMode))
	if mode == "" {
		mode = "merge"
	}

	var invOrder []string
	byInv := make(map[string][]models.TallyExportRow)
	for _, r := range rows {
		if _, ok := byInv[r.InvNo]; !ok {
			invOrder = append(invOrder, r.InvNo)
		}
		byInv[r.InvNo] = append(byInv[r.InvNo], r)
	}

	var result []models.TallyExportRow
	for _, invNo := range invOrder {
		grp := byInv[invNo]
		if len(grp) == 0 {
			continue
		}
		if mode != "suffix" {
			result = append(result, mergeGroup(invNo, grp))
			continue
		}

		// Group within invoice by effective GST percentage tier, ordered numerically ascending.
		var rates []float64
		byRate := make(map[float64][]models.TallyExportRow)
		for _, r := range grp {
			if _, ok := byRate[r.Percentage]; !ok {
				rates = append(rates, r.Percentage)
			}
			byRate[r.Percentage] = append(byRate[r.Percentage], r)
		}
		sort.Float64s(rates)

		for idx, rt := range rates {
			vNo := invNo
			if idx > 0 {
				vNo = fmt.Sprintf("%s%c", invNo, 'A'+(idx-1))
			}
			merged := mergeGroup(vNo, byRate[rt])
			// In split suffix mode each voucher's InvVal matches its rate tier total.
			merged.InvVal = round2(merged.AssVal + merged.CGST + merged.SGST + merged.IGST)
			result = append(result, merged)
		}
	}
	return result
}

func mergeGroup(voucherNo string, grp []models.TallyExportRow) models.TallyExportRow {
	first := grp[0]
	var ass, cg, sg, ig, amot, maxInv float64
	hasIGST := false
	for _, r := range grp {
		ass += r.AssVal
		cg += r.CGST
		sg += r.SGST
		ig += r.IGST
		amot += r.Amot
		if r.InvVal > maxInv {
			maxInv = r.InvVal
		}
		if r.IGSTYesNo == "Y" || r.IGST > 0 {
			hasIGST = true
		}
	}
	first.InvNo = voucherNo
	first.AssVal = round2(ass)
	first.CGST = round2(cg)
	first.SGST = round2(sg)
	first.IGST = round2(ig)
	first.Amot = round2(amot)
	if maxInv > 0 {
		first.InvVal = round2(maxInv)
	} else {
		first.InvVal = round2(ass + cg + sg + ig)
	}
	if hasIGST {
		first.IGSTYesNo = "Y"
	} else {
		first.IGSTYesNo = "N"
	}
	return first
}

// ExportTallyExcel exports invoices in Tally import format supporting both Merge and Split-Suffix modes.
func (s *Service) ExportTallyExcel(ctx context.Context, opts models.TallyExportOptions, outputPath string) (*models.ExportResult, error) {
	if _, err := s.authSvc.RequireRole(models.RoleAdmin, models.RoleAccountant, models.RoleAuditor); err != nil {
		return nil, err
	}
	h, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	dFrom, dTo := reprepo.ResolveActivePeriod(ctx, h.DB, opts.DateFrom, opts.DateTo)
	opts.DateFrom = dFrom
	opts.DateTo = dTo

	if opts.BlockUnmappedCustomers {
		unmapped, err := findUnmappedTallyCustomers(ctx, h.DB, dFrom, dTo)
		if err != nil {
			return nil, err
		}
		if len(unmapped) > 0 {
			return nil, apperrors.New(apperrors.CodeConflict, fmt.Sprintf(
				"Tally export blocked: %d customer(s) lack a Tally name (%s). Map them in Customer Master first.",
				len(unmapped), strings.Join(unmapped, ", "),
			))
		}
	}

	raw, err := s.QueryTallyRows(ctx, opts)
	if err != nil {
		return nil, err
	}
	if len(raw) == 0 {
		return nil, apperrors.New(apperrors.CodeNotFound, "no invoice data found in selected period")
	}

	transformed := TransformTallyRows(raw, opts.SplitMode)
	if err := writeSalesXLSX(transformed, "Tally Import", filepath.Clean(outputPath)); err != nil {
		return nil, err
	}
	return &models.ExportResult{
		Format:     "Tally Excel",
		OutputPath: filepath.Clean(outputPath),
		RowCount:   len(transformed),
		Message:    fmt.Sprintf("Exported %d Tally voucher rows (mode: %s)", len(transformed), opts.SplitMode),
	}, nil
}

// ExportStandardExcel exports all item-level sales lines into a flat Excel sheet.
func (s *Service) ExportStandardExcel(ctx context.Context, opts models.TallyExportOptions, outputPath string) (*models.ExportResult, error) {
	if _, err := s.authSvc.RequireRole(models.RoleAdmin, models.RoleAccountant, models.RoleAuditor); err != nil {
		return nil, err
	}
	rows, err := s.QueryTallyRows(ctx, opts)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, apperrors.New(apperrors.CodeNotFound, "no invoice data found in selected period")
	}
	if err := writeSalesXLSX(rows, "Sales Data", filepath.Clean(outputPath)); err != nil {
		return nil, err
	}
	return &models.ExportResult{
		Format:     "Standard Excel",
		OutputPath: filepath.Clean(outputPath),
		RowCount:   len(rows),
		Message:    fmt.Sprintf("Exported %d line-item rows to Excel", len(rows)),
	}, nil
}

// ExportCSV exports item-level sales lines as RFC 4180 UTF-8 CSV.
func (s *Service) ExportCSV(ctx context.Context, opts models.TallyExportOptions, outputPath string) (*models.ExportResult, error) {
	if _, err := s.authSvc.RequireRole(models.RoleAdmin, models.RoleAccountant, models.RoleAuditor); err != nil {
		return nil, err
	}
	rows, err := s.QueryTallyRows(ctx, opts)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, apperrors.New(apperrors.CodeNotFound, "no invoice data found in selected period")
	}

	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	_ = w.Write([]string{
		"Cust Code", "Cust Name", "Inv Date", "Re Type", "Inv No", "Part Code", "Part Name",
		"Tariff", "Qty", "Bas Price", "Ass Val", "CGST", "SGST", "IGST", "Amot", "Inv Val",
		"IGST Yes/No", "Percentage",
	})
	for _, r := range rows {
		_ = w.Write([]string{
			r.CustCode, r.CustName, r.InvDate, r.ReType, r.InvNo, r.PartCode, r.PartName,
			r.Tariff, fmt.Sprintf("%.2f", r.Qty), fmt.Sprintf("%.2f", r.BasPrice),
			fmt.Sprintf("%.2f", r.AssVal), fmt.Sprintf("%.2f", r.CGST), fmt.Sprintf("%.2f", r.SGST),
			fmt.Sprintf("%.2f", r.IGST), fmt.Sprintf("%.2f", r.Amot), fmt.Sprintf("%.2f", r.InvVal),
			r.IGSTYesNo, fmt.Sprintf("%.2f", r.Percentage),
		})
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return nil, err
	}
	dest := filepath.Clean(outputPath)
	if err := writeAtomic(dest, buf.Bytes()); err != nil {
		return nil, err
	}
	return &models.ExportResult{
		Format:     "CSV",
		OutputPath: dest,
		RowCount:   len(rows),
		Message:    fmt.Sprintf("Exported %d rows to CSV", len(rows)),
	}, nil
}

// ExportPDF generates a landscape A4 PDF outward sales report with company header and totals.
func (s *Service) ExportPDF(ctx context.Context, opts models.TallyExportOptions, outputPath string) (*models.ExportResult, error) {
	if _, err := s.authSvc.RequireRole(models.RoleAdmin, models.RoleAccountant, models.RoleAuditor); err != nil {
		return nil, err
	}
	h, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	dFrom, dTo := reprepo.ResolveActivePeriod(ctx, h.DB, opts.DateFrom, opts.DateTo)
	opts.DateFrom = dFrom
	opts.DateTo = dTo

	rows, err := s.QueryTallyRows(ctx, opts)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, apperrors.New(apperrors.CodeNotFound, "no invoice data found in selected period")
	}

	var compName, compGST sql.NullString
	_ = h.DB.QueryRowContext(ctx, `SELECT company_name, gstin FROM company_profile WHERE id = 1;`).Scan(&compName, &compGST)

	pdf := fpdf.New("L", "mm", "A4", "")
	pdf.SetMargins(10, 10, 10)
	pdf.AliasNbPages("")
	pdf.AddPage()

	title := "Sales Export Report"
	if compName.Valid && strings.TrimSpace(compName.String) != "" {
		title = strings.TrimSpace(compName.String) + " — Sales Register Export"
	}
	pdf.SetFont("Helvetica", "B", 13)
	pdf.CellFormat(0, 7, title, "", 1, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 8.5)
	pdf.CellFormat(0, 5, fmt.Sprintf("GSTIN: %s  |  Period: %s to %s  |  Rows: %d",
		compGST.String, dFrom, dTo, len(rows)), "", 1, "L", false, 0, "")
	pdf.Ln(2)

	cols := []struct {
		h string
		w float64
		a string
	}{
		{"Inv No", 28, "L"}, {"Date", 22, "L"}, {"Customer", 48, "L"}, {"Part", 34, "L"},
		{"HSN", 18, "L"}, {"Qty", 16, "R"}, {"Rate", 20, "R"}, {"Taxable", 24, "R"},
		{"CGST", 18, "R"}, {"SGST", 18, "R"}, {"IGST", 18, "R"}, {"Total", 25, "R"},
	}
	drawHeader := func() {
		pdf.SetFont("Helvetica", "B", 8)
		pdf.SetFillColor(30, 41, 59)
		pdf.SetTextColor(255, 255, 255)
		for _, c := range cols {
			pdf.CellFormat(c.w, 6, c.h, "1", 0, c.a, true, 0, "")
		}
		pdf.Ln(-1)
		pdf.SetTextColor(20, 20, 20)
		pdf.SetFont("Helvetica", "", 7.5)
	}
	drawHeader()

	var sumTaxable, sumCGST, sumSGST, sumIGST, sumTotal float64
	for _, r := range rows {
		if pdf.GetY() > 188 {
			pdf.AddPage()
			drawHeader()
		}
		sumTaxable += r.AssVal
		sumCGST += r.CGST
		sumSGST += r.SGST
		sumIGST += r.IGST
		sumTotal += r.Amot

		vals := []string{
			trunc(r.InvNo, 16), r.InvDate, trunc(r.CustName, 26), trunc(r.PartCode, 18),
			trunc(r.Tariff, 10), fmt.Sprintf("%.2f", r.Qty), fmt.Sprintf("%.2f", r.BasPrice),
			fmt.Sprintf("%.2f", r.AssVal), fmt.Sprintf("%.2f", r.CGST), fmt.Sprintf("%.2f", r.SGST),
			fmt.Sprintf("%.2f", r.IGST), fmt.Sprintf("%.2f", r.Amot),
		}
		for idx, c := range cols {
			pdf.CellFormat(c.w, 5.2, vals[idx], "1", 0, c.a, false, 0, "")
		}
		pdf.Ln(-1)
	}

	pdf.SetFont("Helvetica", "B", 8)
	pdf.CellFormat(168, 6, "GRAND TOTAL", "1", 0, "R", false, 0, "")
	pdf.CellFormat(24, 6, fmt.Sprintf("%.2f", sumTaxable), "1", 0, "R", false, 0, "")
	pdf.CellFormat(18, 6, fmt.Sprintf("%.2f", sumCGST), "1", 0, "R", false, 0, "")
	pdf.CellFormat(18, 6, fmt.Sprintf("%.2f", sumSGST), "1", 0, "R", false, 0, "")
	pdf.CellFormat(18, 6, fmt.Sprintf("%.2f", sumIGST), "1", 0, "R", false, 0, "")
	pdf.CellFormat(25, 6, fmt.Sprintf("%.2f", sumTotal), "1", 0, "R", false, 0, "")
	pdf.Ln(-1)

	var out bytes.Buffer
	if err := pdf.Output(&out); err != nil {
		return nil, apperrors.Wrap(apperrors.CodeInternal, "failed rendering PDF", err)
	}
	dest := filepath.Clean(outputPath)
	if err := writeAtomic(dest, out.Bytes()); err != nil {
		return nil, err
	}
	return &models.ExportResult{
		Format:     "PDF",
		OutputPath: dest,
		RowCount:   len(rows),
		Message:    fmt.Sprintf("Exported %d rows to printable PDF", len(rows)),
	}, nil
}

// ExportHSNReportXLSX exports GSTR-1 Table 12 HSN Summary workbook.
func (s *Service) ExportHSNReportXLSX(ctx context.Context, f models.HsnReportFilter, outputPath string) (*models.ExportResult, error) {
	if _, err := s.authSvc.RequireRole(); err != nil {
		return nil, err
	}
	h, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	rep, err := reprepo.QueryHSNReport(ctx, h.DB, f)
	if err != nil {
		return nil, err
	}
	xl := excelize.NewFile()
	defer func() { _ = xl.Close() }()
	sh := "HSN Summary (Table 12)"
	_ = xl.SetSheetName("Sheet1", sh)
	hdr := []any{"HSN Code", "Description", "UQC", "GST Rate %", "Total Qty", "Invoices", "Taxable Value", "CGST", "SGST", "IGST", "Total Tax", "Total Value"}
	_ = xl.SetSheetRow(sh, "A1", &hdr)
	for i, r := range rep.Rows {
		row := []any{r.HSNCode, r.Description, r.UQC, r.GSTRate, r.TotalQuantity, r.InvoiceCount, r.TotalTaxable, r.TotalCGST, r.TotalSGST, r.TotalIGST, r.TotalTax, r.TotalValue}
		cell, _ := excelize.CoordinatesToCellName(1, i+2)
		_ = xl.SetSheetRow(sh, cell, &row)
	}
	buf, err := xl.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	dest := filepath.Clean(outputPath)
	if err := writeAtomic(dest, buf.Bytes()); err != nil {
		return nil, err
	}
	return &models.ExportResult{
		Format:     "HSN Excel",
		OutputPath: dest,
		RowCount:   len(rep.Rows),
		Message:    fmt.Sprintf("Exported %d HSN summary rows", len(rep.Rows)),
	}, nil
}

// ExportCategoryReportXLSX exports Category-wise sales summary to Excel.
func (s *Service) ExportCategoryReportXLSX(ctx context.Context, f models.CategoryReportFilter, outputPath string) (*models.ExportResult, error) {
	if _, err := s.authSvc.RequireRole(); err != nil {
		return nil, err
	}
	h, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	rep, err := reprepo.QueryCategoryReport(ctx, h.DB, f)
	if err != nil {
		return nil, err
	}
	xl := excelize.NewFile()
	defer func() { _ = xl.Close() }()
	sh := "Category Sales"
	_ = xl.SetSheetName("Sheet1", sh)
	hdr := []any{"Category", "Customers", "Invoices", "Taxable Value", "CGST", "SGST", "IGST", "Total Value"}
	_ = xl.SetSheetRow(sh, "A1", &hdr)
	for i, r := range rep.Rows {
		row := []any{r.CategoryName, r.CustomerCount, r.InvoiceCount, r.TotalTaxable, r.TotalCGST, r.TotalSGST, r.TotalIGST, r.TotalValue}
		cell, _ := excelize.CoordinatesToCellName(1, i+2)
		_ = xl.SetSheetRow(sh, cell, &row)
	}
	buf, err := xl.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	dest := filepath.Clean(outputPath)
	if err := writeAtomic(dest, buf.Bytes()); err != nil {
		return nil, err
	}
	return &models.ExportResult{
		Format:     "Category Excel",
		OutputPath: dest,
		RowCount:   len(rep.Rows),
		Message:    fmt.Sprintf("Exported %d category rows", len(rep.Rows)),
	}, nil
}

func findUnmappedTallyCustomers(ctx context.Context, db *sql.DB, dateFrom, dateTo string) ([]string, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT DISTINCT c.customer_code, c.report_name
		FROM invoices i
		JOIN customers c ON c.id = i.customer_id
		WHERE i.invoice_date BETWEEN ? AND ?
		  AND i.status NOT IN ('Cancelled', 'Draft')
		  AND (c.tally_customer_name IS NULL OR TRIM(c.tally_customer_name) = '');
	`, dateFrom, dateTo)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var code, name string
		if err := rows.Scan(&code, &name); err != nil {
			return nil, err
		}
		out = append(out, fmt.Sprintf("%s (%s)", name, code))
	}
	return out, rows.Err()
}

func writeSalesXLSX(rows []models.TallyExportRow, sheetName, destPath string) error {
	xl := excelize.NewFile()
	defer func() { _ = xl.Close() }()
	_ = xl.SetSheetName("Sheet1", sheetName)
	hdr := []any{
		"Cust Code", "Cust Name", "Inv Date", "Re Type", "Inv No", "Part Code", "Part Name",
		"Tariff", "Qty", "Bas Price", "Ass Val", "CGST", "SGST", "IGST", "Amot", "Inv Val",
		"IGST Yes/No", "Percentage",
	}
	if err := xl.SetSheetRow(sheetName, "A1", &hdr); err != nil {
		return err
	}
	for i, r := range rows {
		vals := []any{
			r.CustCode, r.CustName, r.InvDate, r.ReType, r.InvNo, r.PartCode, r.PartName,
			r.Tariff, r.Qty, r.BasPrice, r.AssVal, r.CGST, r.SGST, r.IGST, r.Amot, r.InvVal,
			r.IGSTYesNo, r.Percentage,
		}
		cell, _ := excelize.CoordinatesToCellName(1, i+2)
		if err := xl.SetSheetRow(sheetName, cell, &vals); err != nil {
			return err
		}
	}
	buf, err := xl.WriteToBuffer()
	if err != nil {
		return err
	}
	return writeAtomic(destPath, buf.Bytes())
}

func writeAtomic(destPath string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(destPath), 0o700); err != nil {
		return err
	}
	tmp := destPath + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, destPath)
}

func round2(v float64) float64 {
	return float64(models.HalfUpDiv(int64(v*100+0.5), 1)) / 100.0
}

func trunc(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max-1]) + "."
}
