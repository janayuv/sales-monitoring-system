package tests

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	"salesmonitor/backend/internal/auth"
	"salesmonitor/backend/internal/database/connection"
	apperrors "salesmonitor/backend/internal/domain/errors"
	"salesmonitor/backend/internal/domain/models"
	"salesmonitor/backend/internal/services/audits"
	"salesmonitor/backend/internal/services/company"
	"salesmonitor/backend/internal/services/customers"
	"salesmonitor/backend/internal/services/dashboard"
	"salesmonitor/backend/internal/services/exports"
	"salesmonitor/backend/internal/services/imports"
	"salesmonitor/backend/internal/services/reports"

	"github.com/xuri/excelize/v2"
)

func setupPhase4Env(t *testing.T) (
	context.Context,
	string,
	*dashboard.Service,
	*reports.Service,
	*exports.Service,
	*audits.Service,
) {
	t.Helper()
	ctx := context.Background()
	paths := testPaths(t)
	dbMgr := connection.NewManager()
	authSvc := auth.NewService(paths, dbMgr, newMemSecretStore())

	if _, err := authSvc.OpenWorkspace(ctx, auth.OpenWorkspaceInput{
		CompanyCode:   "PH4",
		DBPassphrase:  "Phase4Key#2026!",
		AdminUsername: "admin",
		AdminPassword: "AdminPass#2026",
	}); err != nil {
		t.Fatalf("OpenWorkspace failed: %v", err)
	}
	t.Cleanup(func() { _ = authSvc.LockWorkspace(context.Background()) })

	compSvc := company.NewService(dbMgr, authSvc)
	custSvc := customers.NewService(dbMgr, authSvc)
	impSvc := imports.NewService(dbMgr, authSvc)
	dashSvc := dashboard.NewService(dbMgr, authSvc)
	repSvc := reports.NewService(dbMgr, authSvc)
	expSvc := exports.NewService(dbMgr, authSvc)
	audSvc := audits.NewService(dbMgr, authSvc)

	if _, err := compSvc.SaveProfile(ctx, models.CompanyProfile{
		CompanyName: strPtr("Apex Precision Pvt Ltd"),
		GSTIN:       strPtr("33AAACH2364M1ZM"),
		PAN:         strPtr("AAACH2364M"),
		StateCode:   strPtr("33"),
	}); err != nil {
		t.Fatalf("SaveProfile failed: %v", err)
	}

	// Mapped OEM Customer (Tamil Nadu - Intrastate 33)
	if _, err := custSvc.CreateCustomer(ctx, models.CustomerMasterPayload{
		CustomerCode:  "C401",
		ReportName:    "Brakes India Ltd",
		TallyName:     strPtr("BRAKES INDIA LTD"),
		GSTIN:         strPtr("33AAACH2364M1ZM"),
		StateCode:     strPtr("33"),
		PlaceOfSupply: strPtr("33-Tamil Nadu"),
		CategoryName:  strPtr("OEM"),
		Status:        "Approved",
	}); err != nil {
		t.Fatalf("CreateCustomer C401 failed: %v", err)
	}

	// Unmapped Tally Customer (Karnataka - Interstate 29)
	if _, err := custSvc.CreateCustomer(ctx, models.CustomerMasterPayload{
		CustomerCode:  "C402",
		ReportName:    "Bangalore Spares Co",
		TallyName:     nil,
		GSTIN:         strPtr("29AAACH2364M1ZB"), // POS 29 vs seller 33
		StateCode:     strPtr("29"),
		PlaceOfSupply: strPtr("29-Karnataka"),
		CategoryName:  strPtr("Aftermarket"),
		Status:        "Approved",
	}); err != nil {
		t.Fatalf("CreateCustomer C402 failed: %v", err)
	}

	// Seed sales invoices:
	// - INV-401: C401, multi-rate (5% and 18%) -> tests Tally merge vs suffix split AND HSN aggregation!
	// - INV-403: C402, gap from 401->403 (triggers CGST-SEC31-GAP), interstate 29 paying CGST+SGST (triggers CGST-SEC77-INTER), value 49500 (e-Way bunching)
	xlPath := filepath.Join(paths.BaseDir, "phase4_sales.xlsx")
	f := excelize.NewFile()
	hdr := []any{"Invoice No", "Invoice Date", "Customer Code", "Part Code", "Part Description", "HSN Code", "Quantity", "Rate", "CGST Rate", "SGST Rate", "IGST Rate"}
	_ = f.SetSheetRow("Sheet1", "A1", &hdr)
	r1 := []any{"INV-401", "2026-05-10", "C401", "P-RUBBER", "Rubber Seal", "40169390", 10, 100.0, 2.5, 2.5, 0}  // 1000 + 50 = 1050
	r2 := []any{"INV-401", "2026-05-10", "C401", "P-BRAKE", "Brake Drum", "87083000", 10, 200.0, 9.0, 9.0, 0}   // 2000 + 360 = 2360
	r3 := []any{"INV-403", "2026-05-12", "C402", "P-AXLE", "Axle Shaft", "87085000", 100, 419.49, 9.0, 9.0, 0} // 41949 + 7550.82 = 49499.82 (under 50k!)
	_ = f.SetSheetRow("Sheet1", "A2", &r1)
	_ = f.SetSheetRow("Sheet1", "A3", &r2)
	_ = f.SetSheetRow("Sheet1", "A4", &r3)
	if err := f.SaveAs(xlPath); err != nil {
		t.Fatalf("SaveAs failed: %v", err)
	}
	_ = f.Close()

	if _, err := impSvc.CommitSalesImport(ctx, xlPath, 1, models.ImportModeAppend); err != nil {
		t.Fatalf("CommitSalesImport failed: %v", err)
	}

	return ctx, paths.BaseDir, dashSvc, repSvc, expSvc, audSvc
}

func TestDashboardCategoryHSNReportsAndTallyDualModes(t *testing.T) {
	ctx, tmpDir, dashSvc, repSvc, expSvc, _ := setupPhase4Env(t)

	// 1. Dashboard KPIs & charts
	fys, err := dashSvc.GetFinancialYears(ctx)
	if err != nil || len(fys) == 0 {
		t.Fatalf("GetFinancialYears failed: %+v err=%v", fys, err)
	}
	metrics, err := dashSvc.GetMetrics(ctx, "2026-04-01", "2027-03-31")
	if err != nil {
		t.Fatalf("GetMetrics failed: %v", err)
	}
	if metrics.ActiveInvoicesCount != 2 || len(metrics.MonthlySeries) != 1 || len(metrics.GSTRateSummary) != 2 {
		t.Fatalf("unexpected dashboard metrics: active=%d monthly=%d rates=%d", metrics.ActiveInvoicesCount, len(metrics.MonthlySeries), len(metrics.GSTRateSummary))
	}
	if len(metrics.TopCustomers) != 2 || len(metrics.TopParts) != 3 {
		t.Fatalf("unexpected top rankings: cust=%d parts=%d", len(metrics.TopCustomers), len(metrics.TopParts))
	}

	// 2. Category 3-Level Report
	catRep, err := repSvc.GetCategoryReport(ctx, models.CategoryReportFilter{DateFrom: "2026-04-01", DateTo: "2027-03-31"})
	if err != nil || len(catRep.Rows) != 2 || catRep.Totals.LargestCategoryName != "Aftermarket" {
		t.Fatalf("unexpected category report: %+v err=%v", catRep, err)
	}
	custBreak, err := repSvc.GetCategoryCustomerBreakdown(ctx, models.CategoryReportFilter{DateFrom: "2026-04-01", DateTo: "2027-03-31"}, catRep.Rows[0].CategoryID)
	if err != nil || len(custBreak) != 1 {
		t.Fatalf("unexpected category customer breakdown: %+v err=%v", custBreak, err)
	}

	// 3. HSN Report (GSTR-1 Table 12) + Level 2 & Level 3 Drilldown
	hsnRep, err := repSvc.GetHSNReport(ctx, models.HsnReportFilter{DateFrom: "2026-04-01", DateTo: "2027-03-31"})
	if err != nil || len(hsnRep.Rows) != 3 {
		t.Fatalf("expected 3 HSN rows, got %+v err=%v", hsnRep, err)
	}
	if hsnRep.Rows[0].UQC != "NOS-NUMBERS" {
		t.Fatalf("expected UQC NOS-NUMBERS, got %q", hsnRep.Rows[0].UQC)
	}
	itemsL2, err := repSvc.GetHSNItemBreakdown(ctx, models.HsnReportFilter{DateFrom: "2026-04-01", DateTo: "2027-03-31"}, "87083000")
	if err != nil || len(itemsL2) != 1 || itemsL2[0].PartCode != "P-BRAKE" {
		t.Fatalf("unexpected HSN L2 item breakdown: %+v err=%v", itemsL2, err)
	}
	invL3, err := repSvc.GetHSNInvoiceBreakdown(ctx, models.HsnReportFilter{DateFrom: "2026-04-01", DateTo: "2027-03-31"}, "87083000", "P-BRAKE")
	if err != nil || len(invL3) != 1 || invL3[0].InvoiceNumber != "INV-401" {
		t.Fatalf("unexpected HSN L3 invoice breakdown: %+v err=%v", invL3, err)
	}

	// 4. Tally Exports: Block unmapped customer guard + Merge vs Split-Suffix modes
	optsBlock := models.TallyExportOptions{
		DateFrom: "2026-04-01", DateTo: "2027-03-31", SplitMode: "merge", BlockUnmappedCustomers: true,
	}
	if _, err := expSvc.ExportTallyExcel(ctx, optsBlock, filepath.Join(tmpDir, "blocked.xlsx")); !apperrors.HasCode(err, apperrors.CodeConflict) {
		t.Fatalf("expected unmapped customer block error, got %v", err)
	}

	mergeOut := filepath.Join(tmpDir, "tally_merge.xlsx")
	mergeRes, err := expSvc.ExportTallyExcel(ctx, models.TallyExportOptions{
		DateFrom: "2026-04-01", DateTo: "2027-03-31", SplitMode: "merge", BlockUnmappedCustomers: false,
	}, mergeOut)
	if err != nil || mergeRes.RowCount != 2 {
		t.Fatalf("Tally merge expected 2 rows (1 per invoice), got %+v err=%v", mergeRes, err)
	}

	suffixOut := filepath.Join(tmpDir, "tally_suffix.xlsx")
	suffixRes, err := expSvc.ExportTallyExcel(ctx, models.TallyExportOptions{
		DateFrom: "2026-04-01", DateTo: "2027-03-31", SplitMode: "suffix", BlockUnmappedCustomers: false,
	}, suffixOut)
	if err != nil || suffixRes.RowCount != 3 {
		t.Fatalf("Tally split-suffix expected 3 rows (INV-401, INV-401A, INV-403), got %+v err=%v", suffixRes, err)
	}
	sf, _ := excelize.OpenFile(suffixOut)
	rowsSuffix, _ := sf.GetRows("Tally Import")
	_ = sf.Close()
	if rowsSuffix[1][4] != "INV-401" || rowsSuffix[2][4] != "INV-401A" {
		t.Fatalf("expected suffix voucher numbers INV-401 & INV-401A, got %v %v", rowsSuffix[1][4], rowsSuffix[2][4])
	}

	// 5. Standard Excel, CSV, PDF, Category & HSN Excel exports
	stdRes, err := expSvc.ExportStandardExcel(ctx, models.TallyExportOptions{DateFrom: "2026-04-01", DateTo: "2027-03-31"}, filepath.Join(tmpDir, "std.xlsx"))
	if err != nil || stdRes.RowCount != 3 {
		t.Fatalf("Standard Excel export failed: %+v err=%v", stdRes, err)
	}
	csvRes, err := expSvc.ExportCSV(ctx, models.TallyExportOptions{DateFrom: "2026-04-01", DateTo: "2027-03-31"}, filepath.Join(tmpDir, "sales.csv"))
	if err != nil || csvRes.RowCount != 3 {
		t.Fatalf("CSV export failed: %+v err=%v", csvRes, err)
	}
	pdfPath := filepath.Join(tmpDir, "sales.pdf")
	pdfRes, err := expSvc.ExportPDF(ctx, models.TallyExportOptions{DateFrom: "2026-04-01", DateTo: "2027-03-31"}, pdfPath)
	if err != nil || pdfRes.RowCount != 3 {
		t.Fatalf("PDF export failed: %+v err=%v", pdfRes, err)
	}
	pdfRaw, _ := os.ReadFile(pdfPath)
	if !bytes.HasPrefix(pdfRaw, []byte("%PDF-")) {
		t.Fatalf("invalid PDF magic bytes")
	}
	if _, err := expSvc.ExportHSNReportXLSX(ctx, models.HsnReportFilter{DateFrom: "2026-04-01", DateTo: "2027-03-31"}, filepath.Join(tmpDir, "hsn.xlsx")); err != nil {
		t.Fatalf("ExportHSNReportXLSX failed: %v", err)
	}
	if _, err := expSvc.ExportCategoryReportXLSX(ctx, models.CategoryReportFilter{DateFrom: "2026-04-01", DateTo: "2027-03-31"}, filepath.Join(tmpDir, "cat.xlsx")); err != nil {
		t.Fatalf("ExportCategoryReportXLSX failed: %v", err)
	}
}

func TestGstr1EInvoiceAndStatutoryCAudits(t *testing.T) {
	ctx, tmpDir, _, _, _, audSvc := setupPhase4Env(t)

	// 1. GSTR-1 Audit: INV-401 matched (taxable 3000, cgst 205, sgst 205), INV-403 missing in portal, GSTR1-999 only on portal
	gstr1File := filepath.Join(tmpDir, "gstr1_portal.json")
	gstr1JSON := `{
	  "b2b": [
	    {
	      "ctin": "33AAACH2364M1ZM",
	      "cpty": "Brakes India Ltd",
	      "inv": [
	        {"inum": "INV-401", "idt": "10-05-2026", "val": 3410.00, "pos": "33", "itms": [{"itm_det": {"txval": 3000.00, "camt": 205.00, "samt": 205.00, "iamt": 0}}]},
	        {"inum": "GSTR1-999", "idt": "15-05-2026", "val": 1180.00, "pos": "33", "itms": [{"itm_det": {"txval": 1000.00, "camt": 90.00, "samt": 90.00, "iamt": 0}}]}
	      ]
	    }
	  ]
	}`
	if err := os.WriteFile(gstr1File, []byte(gstr1JSON), 0o600); err != nil {
		t.Fatalf("write gstr1 json: %v", err)
	}
	gRes, err := audSvc.RunGstr1Audit(ctx, "2026-04-01", "2027-03-31", gstr1File, 1.0)
	if err != nil {
		t.Fatalf("RunGstr1Audit failed: %v", err)
	}
	if gRes.Metrics.MatchedCount != 1 || gRes.Metrics.BooksOnlyCount != 1 || gRes.Metrics.PortalOnlyCount != 1 {
		t.Fatalf("unexpected GSTR-1 recon metrics: %+v", gRes.Metrics)
	}

	// 2. E-Invoice Audit: 64-char valid IRN for INV-401 missing in ERP Books -> IRN_MISSING_IN_BOOKS
	irpFile := filepath.Join(tmpDir, "irp.json")
	validIRN := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	irpJSON := `[{"DocDtls":{"No":"INV-401","Dt":"2026-05-10"},"Irn":"` + validIRN + `","BuyerDtls":{"Gstin":"33AAACH2364M1ZM","Pos":"33"},"ValDtls":{"AssVal":3000,"CgstVal":205,"SgstVal":205,"IgstVal":0,"TotInvVal":3410}}]`
	_ = os.WriteFile(irpFile, []byte(irpJSON), 0o600)

	eRes, err := audSvc.RunEInvoiceAudit(ctx, "2026-04-01", "2027-03-31", irpFile, 1.0)
	if err != nil {
		t.Fatalf("RunEInvoiceAudit failed: %v", err)
	}
	if eRes.Metrics.IRNMissingInBooks != 1 || eRes.Metrics.BooksOnlyCount != 1 {
		t.Fatalf("unexpected E-Invoice recon metrics: %+v", eRes.Metrics)
	}
	if err := audSvc.ExportReconCSV(ctx, *eRes, filepath.Join(tmpDir, "einvoice_recon.csv")); err != nil {
		t.Fatalf("ExportReconCSV failed: %v", err)
	}

	// 3. Professional Statutory CA Audit + Benford's Law:
	// INV-401..INV-403 triggers sequence gap (INV-402 missing), INV-403 POS 29 != seller 33 paying CGST/SGST, and ₹49499.82 e-Way bunching!
	caRep, err := audSvc.RunProfessionalAudit(ctx, "2026-04-01", "2027-03-31", "100_PERCENT", 100000)
	if err != nil {
		t.Fatalf("RunProfessionalAudit failed: %v", err)
	}
	if caRep.Metrics.NumberingExceptions < 1 || caRep.Metrics.POSExceptions != 1 || caRep.Metrics.OutlierExceptions < 1 || len(caRep.BenfordStats) != 9 {
		t.Fatalf("unexpected CA audit metrics: %+v", caRep.Metrics)
	}
	if err := audSvc.ExportFindingsCSV(ctx, caRep.Findings, filepath.Join(tmpDir, "ca_findings.csv")); err != nil {
		t.Fatalf("ExportFindingsCSV failed: %v", err)
	}
}
