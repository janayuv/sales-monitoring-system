package tests

import (
	"context"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"salesmonitor/backend/internal/auth"
	"salesmonitor/backend/internal/database/connection"
	apperrors "salesmonitor/backend/internal/domain/errors"
	"salesmonitor/backend/internal/domain/models"
	"salesmonitor/backend/internal/services/company"
	"salesmonitor/backend/internal/services/customers"
	"salesmonitor/backend/internal/services/imports"
	"salesmonitor/backend/internal/services/invoices"
	"salesmonitor/backend/internal/services/parts"
	"salesmonitor/backend/internal/services/suppliers"

	"github.com/xuri/excelize/v2"
)

func setupPhase2Env(t *testing.T) (
	context.Context,
	string,
	*connection.Manager,
	*auth.Service,
	*company.Service,
	*customers.Service,
	*suppliers.Service,
	*parts.Service,
	*imports.Service,
	*invoices.Service,
) {
	t.Helper()
	ctx := context.Background()
	paths := testPaths(t)
	dbMgr := connection.NewManager()
	secrets := newMemSecretStore()
	authSvc := auth.NewService(paths, dbMgr, secrets)

	if _, err := authSvc.OpenWorkspace(ctx, auth.OpenWorkspaceInput{
		CompanyCode:   "PH2",
		DBPassphrase:  "Phase2Key#2026!",
		AdminUsername: "admin",
		AdminPassword: "AdminPass#2026",
	}); err != nil {
		t.Fatalf("OpenWorkspace failed: %v", err)
	}
	t.Cleanup(func() { _ = authSvc.LockWorkspace(context.Background()) })

	return ctx, paths.BaseDir, dbMgr, authSvc,
		company.NewService(dbMgr, authSvc),
		customers.NewService(dbMgr, authSvc),
		suppliers.NewService(dbMgr, authSvc),
		parts.NewService(dbMgr, authSvc),
		imports.NewService(dbMgr, authSvc),
		invoices.NewService(dbMgr, authSvc)
}

func TestCompanyProfileSingletonAndLogoValidation(t *testing.T) {
	ctx, tmpDir, _, _, compSvc, _, _, _, _, _ := setupPhase2Env(t)

	prof, err := compSvc.GetProfile(ctx)
	if err != nil || prof.ID != 1 {
		t.Fatalf("expected empty profile id=1, got %+v err=%v", prof, err)
	}

	badGST := "INVALIDGST"
	if _, err := compSvc.SaveProfile(ctx, models.CompanyProfile{GSTIN: &badGST}); !apperrors.HasCode(err, apperrors.CodeValidation) {
		t.Fatalf("expected validation error for bad GSTIN, got %v", err)
	}

	// Write minimal PNG magic bytes
	pngPath := filepath.Join(tmpDir, "logo.png")
	pngData, _ := base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=")
	if err := os.WriteFile(pngPath, pngData, 0o600); err != nil {
		t.Fatalf("write png: %v", err)
	}
	dataURL, err := compSvc.ReadLogoAsDataURL(pngPath)
	if err != nil || !strings.HasPrefix(dataURL, "data:image/png;base64,") {
		t.Fatalf("expected png data URL, got %q err=%v", dataURL, err)
	}

	name := "Precision Auto Components Pvt Ltd"
	gst := "33AAACH2364M1ZM"
	sc := "33"
	saved, err := compSvc.SaveProfile(ctx, models.CompanyProfile{
		CompanyName: &name,
		GSTIN:       &gst,
		StateCode:   &sc,
		Logo:        &dataURL,
	})
	if err != nil || saved.GSTIN == nil || *saved.GSTIN != gst {
		t.Fatalf("SaveProfile failed: %+v err=%v", saved, err)
	}
}

func TestCustomerMasterCategoriesAndNonDestructiveImport(t *testing.T) {
	ctx, tmpDir, _, _, _, custSvc, _, _, _, _ := setupPhase2Env(t)

	cat, err := custSvc.CreateCategory(ctx, "Export OEM")
	if err != nil || cat.Name != "Export OEM" {
		t.Fatalf("CreateCategory failed: %v", err)
	}

	tally := "BETA MOTORS LTD"
	gst := "33AAACH2364M1ZM"
	addr := "Plot 9, Ambattur"
	sc := "33"
	catName := "Export OEM"
	created, err := custSvc.CreateCustomer(ctx, models.CustomerMasterPayload{
		CustomerCode: "C100",
		ReportName:   "BETA MOTORS",
		TallyName:    &tally,
		GSTIN:        &gst,
		Address1:     &addr,
		StateCode:    &sc,
		CategoryName: &catName,
		Status:       "Approved",
	})
	if err != nil || created.MatchStatus != "Complete" {
		t.Fatalf("expected Complete customer, got %+v err=%v", created, err)
	}

	// Build Customer Master Excel updating C100 with blank TallyName/GSTIN (must keep existing!), plus new C200
	xlsxPath := filepath.Join(tmpDir, "cust_import.xlsx")
	if err := custSvc.ExportTemplate(filepath.Join(tmpDir, "template.xlsx")); err != nil {
		t.Fatalf("ExportTemplate failed: %v", err)
	}
	f := excelize.NewFile()
	rows := [][]any{
		{"Customer Code", "Report Name", "Tally Name", "GSTIN", "Address Line 1", "State Code", "Remarks"},
		{"C100", "BETA MOTORS", "", "", "", "", "Updated remark only"},
		{"C200", "GAMMA CORP", "", "", "", "", ""},
	}
	for rIdx, row := range rows {
		for cIdx, val := range row {
			cell, _ := excelize.CoordinatesToCellName(cIdx+1, rIdx+1)
			_ = f.SetCellValue("Sheet1", cell, val)
		}
	}
	if err := f.SaveAs(xlsxPath); err != nil {
		t.Fatalf("save cust xlsx: %v", err)
	}
	_ = f.Close()

	prev, err := custSvc.PreviewImport(ctx, xlsxPath)
	if err != nil || prev.ToInsert != 1 || prev.ToUpdate != 1 {
		t.Fatalf("unexpected customer preview: %+v err=%v", prev, err)
	}
	res, err := custSvc.CommitImport(ctx, xlsxPath)
	if err != nil || res.Inserted != 1 || res.Updated != 1 {
		t.Fatalf("unexpected customer commit: %+v err=%v", res, err)
	}

	all, err := custSvc.ListCustomers(ctx)
	if err != nil || len(all) != 2 {
		t.Fatalf("expected 2 customers, got %d err=%v", len(all), err)
	}
	for _, c := range all {
		if c.CustomerCode == "C100" {
			if c.TallyName == nil || *c.TallyName != "BETA MOTORS LTD" || c.MatchStatus != "Complete" {
				t.Fatalf("blank spreadsheet cell overwrote existing C100 fields: %+v", c)
			}
			if c.Remarks == nil || *c.Remarks != "Updated remark only" {
				t.Fatalf("expected remark updated, got %+v", c)
			}
		}
		if c.CustomerCode == "C200" && c.MatchStatus != "Needs Tally name" {
			t.Fatalf("expected C200 'Needs Tally name', got %s", c.MatchStatus)
		}
	}
}

func TestERPSalesImportAppendReSyncFKPreservationRollbackAndOutwardRegister(t *testing.T) {
	ctx, tmpDir, dbMgr, _, _, _, supSvc, partSvc, impSvc, invSvc := setupPhase2Env(t)

	writeSalesXlsx := func(path string, qty1, rate1 float64, includeSecond bool) {
		f := excelize.NewFile()
		defer func() { _ = f.Close() }()
		sheet := f.GetSheetName(0)
		data := [][]any{
			{"Invoice No", "Invoice Date", "Customer Code", "Customer Name", "Supplier Code", "Supplier Name", "Part Code", "Part Description", "HSN Code", "UOM", "Quantity", "Rate", "Taxable Value", "CGST %", "SGST %", "IGST %"},
			{"INV-001", "2026-05-10", "C001", "ALPHA OEM", "SUP1", "MAIN PLANT", "PART-AX1", "Braking Cylinder", "87083000", "NOS", qty1, rate1, qty1 * rate1, 9, 9, 0},
		}
		if includeSecond {
			data = append(data, []any{"INV-002", "2026-05-12", "C002", "DELTA AUTO", "SUP1", "MAIN PLANT", "PART-AX2", "Clutch Housing", "", "NOS", 5, 200, 1000, 0, 0, 18})
		}
		for r, row := range data {
			for c, v := range row {
				cell, _ := excelize.CoordinatesToCellName(c+1, r+1)
				_ = f.SetCellValue(sheet, cell, v)
			}
		}
		if err := f.SaveAs(path); err != nil {
			t.Fatalf("save sales xlsx: %v", err)
		}
	}

	file1 := filepath.Join(tmpDir, "sales_may_1.xlsx")
	writeSalesXlsx(file1, 10, 100, true)

	prev, err := impSvc.PreviewSalesImport(ctx, file1, 1)
	if err != nil || prev.ValidCount != 2 || prev.IsDuplicate {
		t.Fatalf("unexpected import preview: %+v err=%v", prev, err)
	}

	commitRes, err := impSvc.CommitSalesImport(ctx, file1, 1, models.ImportModeAppend)
	if err != nil || commitRes.InsertedInvoices != 2 {
		t.Fatalf("Append commit failed: %+v err=%v", commitRes, err)
	}

	// Duplicate file rejected in Append mode
	if _, err := impSvc.CommitSalesImport(ctx, file1, 1, models.ImportModeAppend); !apperrors.HasCode(err, apperrors.CodeConflict) {
		t.Fatalf("expected duplicate file rejection in Append mode, got %v", err)
	}

	// Inspect original line item ID and bind a Credit Note FK to it to verify ReSync preserves invoice_items.id!
	det, err := invSvc.GetDetails(ctx, "INV-001")
	if err != nil || len(det.Items) != 1 {
		t.Fatalf("GetDetails INV-001 failed: %v", err)
	}
	origLineID := det.Items[0].ID

	handle, _ := dbMgr.Active()
	if _, err := handle.DB.ExecContext(ctx, `
		INSERT INTO credit_notes (credit_note_number, invoice_number, customer_id, credit_note_date, status, created_by)
		VALUES ('CN-001', 'INV-001', ?, '2026-05-15', 'Draft', 'admin');
		INSERT INTO credit_note_items (
			credit_note_number, invoice_item_id, part_code, quantity_e4, rate_pre_unit_paise,
			assessable_paise, cgst_bps, cgst_paise, sgst_bps, sgst_paise, igst_bps, igst_paise,
			total_paise, original_quantity_e4, original_rate_paise
		) VALUES ('CN-001', ?, 'PART-AX1', 10000, 10000, 10000, 900, 900, 900, 900, 0, 0, 11800, 10000, 10000);
	`, det.Header.CustomerID, origLineID); err != nil {
		t.Fatalf("insert linked credit note failed: %v", err)
	}

	// Edit INV-001 in partial ReSync spreadsheet (INV-002 omitted -> must NOT be deleted!)
	fileReSync := filepath.Join(tmpDir, "sales_resync.xlsx")
	writeSalesXlsx(fileReSync, 12, 100, false)
	resyncRes, err := impSvc.CommitSalesImport(ctx, fileReSync, 1, models.ImportModeReSync)
	if err != nil || resyncRes.UpdatedInvoices != 1 || resyncRes.UpdatedItems != 1 {
		t.Fatalf("ReSync failed: %+v err=%v", resyncRes, err)
	}

	detAfter, err := invSvc.GetDetails(ctx, "INV-001")
	if err != nil || detAfter.Items[0].ID != origLineID {
		t.Fatalf("ReSync did not preserve invoice_items.id! before=%d after=%d", origLineID, detAfter.Items[0].ID)
	}
	if detAfter.Header.TotalValue != 1416.0 { // 12*100 + 18% GST = 1416.00
		t.Fatalf("expected updated INV-001 total 1416.00, got %.2f", detAfter.Header.TotalValue)
	}
	if det2, err := invSvc.GetDetails(ctx, "INV-002"); err != nil || det2.Header.InvoiceNumber != "INV-002" {
		t.Fatalf("partial ReSync unexpectedly removed absent invoice INV-002: %v", err)
	}

	// Edit eligibility blocks INV-001 (linked CN), allows INV-002
	if err := invSvc.ValidateEditEligibility(ctx, "INV-001"); !apperrors.HasCode(err, apperrors.CodeConflict) {
		t.Fatalf("expected edit blocked on CN-linked INV-001, got %v", err)
	}
	if err := invSvc.ValidateEditEligibility(ctx, "INV-002"); err != nil {
		t.Fatalf("expected INV-002 editable, got %v", err)
	}

	// Controlled invoice edit with optimistic locking + audit log
	det2, _ := invSvc.GetDetails(ctx, "INV-002")
	if err := invSvc.UpdateRecord(ctx, models.InvoiceUpdatePayload{
		InvoiceNumber:   "INV-002",
		ExpectedVersion: det2.Header.Version,
		CustomerID:      det2.Header.CustomerID,
		PlaceOfSupply:   det2.Header.PlaceOfSupply,
		ReverseCharge:   "N",
		InvoiceType:     "Regular B2B",
		Status:          "Imported",
		EditReason:      "Corrected unit price per PO",
		Items: []models.InvoiceItemUpdatePayload{
			{
				PartCode:    "PART-AX2",
				Description: "Clutch Housing",
				HSNCode:     "",
				UOMCode:     "NOS",
				Quantity:    5,
				RatePreUnit: 250,
				IGSTRate:    18,
			},
		},
	}); err != nil {
		t.Fatalf("UpdateRecord INV-002 failed: %v", err)
	}

	logs, err := invSvc.GetAuditLogs(ctx, "invoices", "INV-002")
	if err != nil || len(logs) == 0 || logs[0].UserAction != "INVOICE_EDITED" {
		t.Fatalf("expected INVOICE_EDITED audit log, got %+v err=%v", logs, err)
	}

	// Bulk verify using filtered search (verifying original BUG-03 customer join works cleanly)
	bulkRes, err := invSvc.BulkVerify(ctx, models.BulkSelectionPayload{
		Mode:   "filtered",
		Filter: models.InvoiceFilter{SearchQuery: "DELTA AUTO"},
	})
	if err != nil || bulkRes.Updated != 1 {
		t.Fatalf("filtered BulkVerify failed: %+v err=%v", bulkRes, err)
	}

	// HSN 3-tier recovery for PART-AX2 (missing HSN left NULL during import/edit)
	hsnFile := filepath.Join(tmpDir, "hsn_source.xlsx")
	hf := excelize.NewFile()
	_ = hf.SetCellValue("Sheet1", "A1", "Invoice No")
	_ = hf.SetCellValue("Sheet1", "B1", "Invoice Date")
	_ = hf.SetCellValue("Sheet1", "C1", "Customer Code")
	_ = hf.SetCellValue("Sheet1", "D1", "Part Code")
	_ = hf.SetCellValue("Sheet1", "E1", "HSN Code")
	_ = hf.SetCellValue("Sheet1", "F1", "Quantity")
	_ = hf.SetCellValue("Sheet1", "G1", "Rate")
	_ = hf.SetCellValue("Sheet1", "A2", "INV-999")
	_ = hf.SetCellValue("Sheet1", "B2", "2026-05-12")
	_ = hf.SetCellValue("Sheet1", "C2", "C002")
	_ = hf.SetCellValue("Sheet1", "D2", "PART-AX2")
	_ = hf.SetCellValue("Sheet1", "E2", "87089300")
	_ = hf.SetCellValue("Sheet1", "F2", "5")
	_ = hf.SetCellValue("Sheet1", "G2", "250")
	_ = hf.SaveAs(hsnFile)
	_ = hf.Close()

	recReport, err := impSvc.RecoverHSNFromSpreadsheet(ctx, hsnFile, 1)
	if err != nil || recReport.UpdatedRows != 1 {
		t.Fatalf("RecoverHSNFromSpreadsheet failed: %+v err=%v", recReport, err)
	}

	// Verify Suppliers & Part Search + Part Invoice History
	sups, err := supSvc.ListSuppliers(ctx)
	if err != nil || len(sups) != 1 {
		t.Fatalf("expected 1 auto-created supplier, got %d err=%v", len(sups), err)
	}
	foundParts, err := partSvc.SearchParts(ctx, "PART-AX", nil, "", "")
	if err != nil || len(foundParts) != 2 {
		t.Fatalf("expected 2 parts in search, got %d err=%v", len(foundParts), err)
	}
	hist, err := partSvc.GetPartInvoiceHistory(ctx, "PART-AX1", "", "")
	if err != nil || len(hist) != 1 || hist[0].Quantity != 12 {
		t.Fatalf("unexpected part history: %+v err=%v", hist, err)
	}

	// Verify Paginated Outward Register
	pageRes, err := invSvc.ListPaginated(ctx, models.InvoiceFilter{SearchQuery: "ALPHA", Page: 1, PageSize: 25})
	if err != nil || len(pageRes.Rows) != 1 || pageRes.Summary.TotalCount != 1 {
		t.Fatalf("unexpected paginated query: %+v err=%v", pageRes, err)
	}

	// Verify Batch Rollback refuses batch #1 (has verified & CN-linked invoices)
	if err := impSvc.RollbackBatch(ctx, commitRes.BatchID); !apperrors.HasCode(err, apperrors.CodeConflict) {
		t.Fatalf("expected RollbackBatch conflict guard, got %v", err)
	}
}

func TestMEISTemplateMigrationSeeded(t *testing.T) {
	ctx, _, _, _, _, _, _, _, impSvc, _ := setupPhase2Env(t)

	tpls, err := impSvc.ListTemplates(ctx)
	if err != nil {
		t.Fatalf("ListTemplates failed: %v", err)
	}
	if len(tpls) < 2 {
		t.Fatalf("expected at least 2 seeded templates, got %d", len(tpls))
	}

	var meis *models.ImportTemplate
	for i := range tpls {
		if tpls[i].ID == 2 {
			meis = &tpls[i]
			break
		}
	}
	if meis == nil {
		t.Fatalf("expected seeded MEIS template with ID 2, got %+v", tpls)
	}
	if meis.TemplateName != "MEIS Sales Report" || meis.HeaderRowIndex != 1 || meis.DataStartRowIndex != 2 {
		t.Fatalf("unexpected MEIS template header metadata: %+v", meis)
	}

	got := make(map[string]string, len(meis.Mappings))
	for _, m := range meis.Mappings {
		got[m.TargetField] = m.SourceColumn
	}
	want := map[string]string{
		"invoice_number":   "Invno",
		"invoice_date":     "IO_DATE",
		"customer_code":    "cust_cde",
		"customer_name":    "cust_name",
		"part_code":        "prod_cust_no",
		"part_name":        "prod_name_ko",
		"hsn_code":         "tariff_code",
		"quantity":         "io_qty",
		"rate_pre_unit":    "rate_pre_unit",
		"assessable_value": "ASSESSABLE_VALUE",
		"cgst_rate":        "CGST_RATE",
		"sgst_rate":        "SGST_RATE",
		"igst_rate":        "IGST_RATE",
	}
	for target, expectedCol := range want {
		if got[target] != expectedCol {
			t.Fatalf("MEIS mapping for %s: expected %q, got %q", target, expectedCol, got[target])
		}
	}
}

func TestMEISParserDisambiguationSanitizationAndFlexibleColumns(t *testing.T) {
	ctx, tmpDir, _, _, _, _, _, _, impSvc, invSvc := setupPhase2Env(t)

	// 1. MEIS spreadsheet with invoice_no vs Invno, prod_cde vs prod_cust_no, embedded CRLF in part code,
	//    missing optional columns (uom_code, supplier_code), and extra added columns.
	meisFile := filepath.Join(tmpDir, "meis_sample.xlsx")
	f := excelize.NewFile()
	sheet := f.GetSheetName(0)
	rows := [][]any{
		{"invoice_no", "cust_cde", "cust_name", "IO_DATE", "Invno", "prod_cde", "prod_cust_no", "prod_name_ko", "tariff_code", "io_qty", "rate_pre_unit", "ASSESSABLE_VALUE", "CGST_RATE", "SGST_RATE", "IGST_RATE", "Amortisation_cost", "Future_Extra_Col"},
		{"20260707180426063322", "C184", "Sowbarni Polymers", "2026-07-07", "372477", "I2000180", "I2000180\r\nI2000180", "XPP 2004 BLACK", "8708.99.00", 200, 127.01, 25402, 9, 9, 0, 0, "EXTRA-1"},
	}
	for r, row := range rows {
		for c, v := range row {
			cell, _ := excelize.CoordinatesToCellName(c+1, r+1)
			_ = f.SetCellValue(sheet, cell, v)
		}
	}
	if err := f.SaveAs(meisFile); err != nil {
		t.Fatalf("save meis xlsx: %v", err)
	}
	_ = f.Close()

	prev, err := impSvc.PreviewSalesImport(ctx, meisFile, 2)
	if err != nil || prev.ValidCount != 1 || len(prev.Errors) != 0 {
		t.Fatalf("expected clean MEIS preview, got %+v err=%v", prev, err)
	}
	if prev.SampleRows[0].InvoiceNumber != "372477" || prev.SampleRows[0].PartCode != "I2000180" || prev.SampleRows[0].HSNCode != "8708.99.00" {
		t.Fatalf("unexpected MEIS disambiguation/sanitization: %+v", prev.SampleRows[0])
	}
	if _, err := impSvc.CommitSalesImport(ctx, meisFile, 2, models.ImportModeAppend); err != nil {
		t.Fatalf("commit MEIS file failed: %v", err)
	}
	det, err := invSvc.GetDetails(ctx, "372477")
	if err != nil || len(det.Items) != 1 || det.Items[0].PartCode != "I2000180" || det.Items[0].UOMCode != "NOS" {
		t.Fatalf("unexpected committed MEIS invoice details: %+v err=%v", det, err)
	}

	// 2. Reversed column order under Template 1 alias fallback: Invno & prod_cust_no appear AFTER invoice_no & prod_cde.
	revFile := filepath.Join(tmpDir, "meis_reversed.xlsx")
	rf := excelize.NewFile()
	rSheet := rf.GetSheetName(0)
	revRows := [][]any{
		{"invoice_no", "prod_cde", "cust_cde", "IO_DATE", "Invno", "prod_cust_no", "io_qty", "rate_pre_unit"},
		{"WRONG-INV", "WRONG-PART", "C184", "2026-07-08", "372478", "RIGHT-PART", 10, 50},
	}
	for r, row := range revRows {
		for c, v := range row {
			cell, _ := excelize.CoordinatesToCellName(c+1, r+1)
			_ = rf.SetCellValue(rSheet, cell, v)
		}
	}
	_ = rf.SaveAs(revFile)
	_ = rf.Close()

	revPrev, err := impSvc.PreviewSalesImport(ctx, revFile, 1)
	if err != nil || revPrev.ValidCount != 1 {
		t.Fatalf("reversed alias preview failed: %+v err=%v", revPrev, err)
	}
	if revPrev.SampleRows[0].InvoiceNumber != "372478" || revPrev.SampleRows[0].PartCode != "RIGHT-PART" {
		t.Fatalf("expected Invno/prod_cust_no to win alias precedence, got %+v", revPrev.SampleRows[0])
	}

	// 3. Duplicate non-empty target_field in SaveTemplate must fail validation.
	_, dupErr := impSvc.SaveTemplate(ctx, models.ImportTemplate{
		TemplateName:      "DupTarget",
		HeaderRowIndex:    1,
		DataStartRowIndex: 2,
		Mappings: []models.ImportTemplateMapping{
			{SourceColumn: "Invno", TargetField: "invoice_number", IsRequired: true},
			{SourceColumn: "invoice_no", TargetField: "invoice_number", IsRequired: true},
		},
	})
	if !apperrors.HasCode(dupErr, apperrors.CodeValidation) {
		t.Fatalf("expected duplicate target_field validation error, got %v", dupErr)
	}

	// 4. Explicit skip (SourceColumn: "") blocks alias fallback, and missing required column yields header-level error.
	skipTpl, err := impSvc.SaveTemplate(ctx, models.ImportTemplate{
		TemplateName:      "SkipCGSTTemplate",
		HeaderRowIndex:    1,
		DataStartRowIndex: 2,
		Mappings: []models.ImportTemplateMapping{
			{SourceColumn: "Invno", TargetField: "invoice_number", IsRequired: true},
			{SourceColumn: "IO_DATE", TargetField: "invoice_date", IsRequired: true},
			{SourceColumn: "cust_cde", TargetField: "customer_code", IsRequired: true},
			{SourceColumn: "prod_cust_no", TargetField: "part_code", IsRequired: true},
			{SourceColumn: "io_qty", TargetField: "quantity", IsRequired: true},
			{SourceColumn: "rate_pre_unit", TargetField: "rate_pre_unit", IsRequired: true},
			{SourceColumn: "", TargetField: "cgst_rate", IsRequired: false},
			{SourceColumn: "", TargetField: "sgst_rate", IsRequired: false},
		},
	})
	if err != nil {
		t.Fatalf("SaveTemplate skipTpl failed: %v", err)
	}
	skipPrev, err := impSvc.PreviewSalesImport(ctx, meisFile, skipTpl.ID)
	if err != nil || skipPrev.ValidCount != 1 {
		t.Fatalf("skipTpl preview failed: %+v err=%v", skipPrev, err)
	}
	// Since CGST_RATE & SGST_RATE were explicitly skipped, total_value should equal total_taxable (25402) with 0 tax.
	if skipPrev.TotalValue != skipPrev.TotalTaxable {
		t.Fatalf("expected explicitly skipped CGST/SGST rates to apply 0 tax, got taxable=%.2f total=%.2f", skipPrev.TotalTaxable, skipPrev.TotalValue)
	}

	// Missing required column produces header-level preview error (valid_count=0) without failing IPC.
	missingFile := filepath.Join(tmpDir, "missing_req.xlsx")
	mf := excelize.NewFile()
	_ = mf.SetCellValue("Sheet1", "A1", "Invno")
	_ = mf.SetCellValue("Sheet1", "B1", "IO_DATE")
	_ = mf.SetCellValue("Sheet1", "A2", "372499")
	_ = mf.SetCellValue("Sheet1", "B2", "2026-07-08")
	_ = mf.SaveAs(missingFile)
	_ = mf.Close()

	missingPrev, err := impSvc.PreviewSalesImport(ctx, missingFile, 2)
	if err != nil || missingPrev.ValidCount != 0 || len(missingPrev.Errors) == 0 || missingPrev.Errors[0].RowNumber != 1 {
		t.Fatalf("expected header-level missing-column preview errors, got %+v err=%v", missingPrev, err)
	}
}

func TestInspectHeadersLiveTemplatePreviewCommitAndDeleteTemplate(t *testing.T) {
	ctx, tmpDir, _, _, _, _, _, _, impSvc, invSvc := setupPhase2Env(t)

	// Spreadsheet with 2 banner rows, headers on row 3, data on row 4+, renamed customer_code ("Cust Ref"),
	// trailing empty header cell, ragged shorter row, and an added extra column ("Bonus_Col").
	bannerFile := filepath.Join(tmpDir, "banner_shifted.xlsx")
	bf := excelize.NewFile()
	bSheet := bf.GetSheetName(0)
	bRows := [][]any{
		{"MEIS EXPORT REPORT"},
		{"Generated 2026-07"},
		{"Invno", "IO_DATE", "Cust Ref", "prod_cust_no", "io_qty", "rate_pre_unit", "Bonus_Col", ""},
		{"379001", "2026-07-11", "C002", "2830003730", 10, 100, "EXTRA"},
		{"379002", "2026-07-12", "C003", "2240003070", 5, 200},
	}
	for r, row := range bRows {
		for c, v := range row {
			cell, _ := excelize.CoordinatesToCellName(c+1, r+1)
			_ = bf.SetCellValue(bSheet, cell, v)
		}
	}
	_ = bf.SaveAs(bannerFile)
	_ = bf.Close()

	// Invalid dataStartRowIndex <= headerRowIndex rejected cleanly.
	if _, err := impSvc.InspectSpreadsheetHeaders(ctx, bannerFile, 3, 3, 2); !apperrors.HasCode(err, apperrors.CodeValidation) {
		t.Fatalf("expected validation error for dataStartRowIndex <= headerRowIndex, got %v", err)
	}

	insp, err := impSvc.InspectSpreadsheetHeaders(ctx, bannerFile, 3, 4, 2)
	if err != nil {
		t.Fatalf("InspectSpreadsheetHeaders failed: %v", err)
	}
	if insp.HeaderRowIndex != 3 || insp.DataStartRowIndex != 4 {
		t.Fatalf("unexpected inspection indices: %+v", insp)
	}
	if len(insp.Headers) != 7 { // blank trailing header must be skipped
		t.Fatalf("expected 7 non-empty headers, got %d: %+v", len(insp.Headers), insp.Headers)
	}
	if insp.Headers[2].Name != "Cust Ref" || len(insp.Headers[2].SampleValues) != 2 || insp.Headers[2].SampleValues[0] != "C002" {
		t.Fatalf("unexpected sample values for Cust Ref: %+v", insp.Headers[2])
	}
	suggested := make(map[string]string)
	for _, m := range insp.SuggestedMappings {
		suggested[m.TargetField] = m.SourceColumn
	}
	if suggested["invoice_number"] != "Invno" || suggested["part_code"] != "prod_cust_no" || suggested["customer_code"] != "" {
		t.Fatalf("unexpected suggested mappings: %+v", suggested)
	}

	// Remap Cust Ref -> customer_code in memory (without saving template) and preview/commit with custom template config.
	customTpl := models.ImportTemplate{
		ID:                2,
		TemplateName:      "MEIS Sales Report",
		SourceType:        "erp_sales_report",
		HeaderRowIndex:    3,
		DataStartRowIndex: 4,
		Mappings: append(insp.SuggestedMappings, models.ImportTemplateMapping{
			SourceColumn: "Cust Ref",
			TargetField:  "customer_code",
			IsRequired:   true,
		}),
	}
	// Remove empty suggested entry for customer_code before appending override
	var filtered []models.ImportTemplateMapping
	for _, m := range insp.SuggestedMappings {
		if m.TargetField != "customer_code" {
			filtered = append(filtered, m)
		}
	}
	filtered = append(filtered, models.ImportTemplateMapping{
		SourceColumn: "Cust Ref",
		TargetField:  "customer_code",
		IsRequired:   true,
	})
	customTpl.Mappings = filtered

	prev, err := impSvc.PreviewSalesImportWithTemplate(ctx, bannerFile, customTpl)
	if err != nil || prev.ValidCount != 2 || prev.UniqueInvoices != 2 {
		t.Fatalf("PreviewSalesImportWithTemplate failed: %+v err=%v", prev, err)
	}
	res, err := impSvc.CommitSalesImportWithTemplate(ctx, bannerFile, customTpl, models.ImportModeAppend)
	if err != nil || res.InsertedInvoices != 2 {
		t.Fatalf("CommitSalesImportWithTemplate failed: %+v err=%v", res, err)
	}
	if det, err := invSvc.GetDetails(ctx, "379001"); err != nil || det.Header.TotalValue != 1000 {
		t.Fatalf("unexpected committed invoice 379001: %+v err=%v", det, err)
	}

	// Saved template 2 must remain unchanged at HeaderRowIndex=1.
	tpls, _ := impSvc.ListTemplates(ctx)
	for _, tpl := range tpls {
		if tpl.ID == 2 && tpl.HeaderRowIndex != 1 {
			t.Fatalf("expected saved template 2 untouched, got HeaderRowIndex=%d", tpl.HeaderRowIndex)
		}
	}

	// DeleteTemplate protects built-in templates (1, 2), returns NotFound for 999, and deletes custom templates (> 2).
	if err := impSvc.DeleteTemplate(ctx, 1); !apperrors.HasCode(err, apperrors.CodeValidation) {
		t.Fatalf("expected validation error deleting template 1, got %v", err)
	}
	if err := impSvc.DeleteTemplate(ctx, 2); !apperrors.HasCode(err, apperrors.CodeValidation) {
		t.Fatalf("expected validation error deleting template 2, got %v", err)
	}
	if err := impSvc.DeleteTemplate(ctx, 999); !apperrors.HasCode(err, apperrors.CodeNotFound) {
		t.Fatalf("expected not found deleting template 999, got %v", err)
	}
	saved, err := impSvc.SaveTemplate(ctx, models.ImportTemplate{
		TemplateName:      "Temp Custom Shifted",
		HeaderRowIndex:    3,
		DataStartRowIndex: 4,
		Mappings:          filtered,
	})
	if err != nil || saved.ID <= 2 {
		t.Fatalf("SaveTemplate custom failed: %+v err=%v", saved, err)
	}
	if err := impSvc.DeleteTemplate(ctx, saved.ID); err != nil {
		t.Fatalf("DeleteTemplate custom failed: %v", err)
	}
}

func TestReviewFixesParityBoundsNilSlicesRBACAndAssessableFallback(t *testing.T) {
	ctx, tmpDir, _, authSvc, _, _, _, _, impSvc, _ := setupPhase2Env(t)

	// 1. Header with embedded CRLF ("Invno\r\nInvno", "Cust\r\nRef"), no ASSESSABLE_VALUE column (qty*rate fallback),
	//    and shifting dataStartRowIndex changes SampleValues.
	crlfFile := filepath.Join(tmpDir, "crlf_header.xlsx")
	cf := excelize.NewFile()
	cSheet := cf.GetSheetName(0)
	cRows := [][]any{
		{"Invno\r\nInvno", "IO_DATE", "Cust\r\nRef", "prod_cust_no", "io_qty", "rate_pre_unit"},
		{"380001", "2026-07-15", "CUST-SKIP-ROW", "P-100", 10, 50},
		{"380002", "2026-07-16", "CUST-KEEP-ROW", "P-200", 4, 25},
	}
	for r, row := range cRows {
		for c, v := range row {
			cell, _ := excelize.CoordinatesToCellName(c+1, r+1)
			_ = cf.SetCellValue(cSheet, cell, v)
		}
	}
	_ = cf.SaveAs(crlfFile)
	_ = cf.Close()

	insp, err := impSvc.InspectSpreadsheetHeaders(ctx, crlfFile, 1, 2, 2)
	if err != nil {
		t.Fatalf("InspectSpreadsheetHeaders failed: %v", err)
	}
	if insp.Headers[0].Name != "Invno" || insp.Headers[2].Name != "Cust Ref" {
		t.Fatalf("expected sanitized header names, got %+v", insp.Headers)
	}
	if insp.Headers[2].SampleValues[0] != "CUST-SKIP-ROW" {
		t.Fatalf("expected first sample CUST-SKIP-ROW at dataStartRowIndex=2, got %+v", insp.Headers[2].SampleValues)
	}

	// Shift dataStartRowIndex=3 -> samples should skip row 2.
	inspShifted, err := impSvc.InspectSpreadsheetHeaders(ctx, crlfFile, 1, 3, 2)
	if err != nil {
		t.Fatalf("InspectSpreadsheetHeaders shifted failed: %v", err)
	}
	if len(inspShifted.Headers[2].SampleValues) != 1 || inspShifted.Headers[2].SampleValues[0] != "CUST-KEEP-ROW" {
		t.Fatalf("expected sample CUST-KEEP-ROW when dataStartRowIndex=3, got %+v", inspShifted.Headers[2].SampleValues)
	}

	// Preview using sanitized header names and no assessable_value column -> qty * rate fallback applies cleanly.
	mappedTpl := models.ImportTemplate{
		ID:                2,
		TemplateName:      "MEIS Sales Report",
		HeaderRowIndex:    1,
		DataStartRowIndex: 2,
		Mappings: []models.ImportTemplateMapping{
			{SourceColumn: "Invno", TargetField: "invoice_number", IsRequired: true},
			{SourceColumn: "IO_DATE", TargetField: "invoice_date", IsRequired: true},
			{SourceColumn: "Cust Ref", TargetField: "customer_code", IsRequired: true},
			{SourceColumn: "prod_cust_no", TargetField: "part_code", IsRequired: true},
			{SourceColumn: "io_qty", TargetField: "quantity", IsRequired: true},
			{SourceColumn: "rate_pre_unit", TargetField: "rate_pre_unit", IsRequired: true},
		},
	}
	prev, err := impSvc.PreviewSalesImportWithTemplate(ctx, crlfFile, mappedTpl)
	if err != nil || prev.ValidCount != 2 || prev.TotalTaxable != 600 {
		t.Fatalf("expected qty*rate fallback total 600 and CRLF header match, got %+v err=%v", prev, err)
	}

	// Empty UnmappedColumns must be initialized as non-nil slice when all headers are mapped.
	allMappedInsp, err := impSvc.InspectSpreadsheetHeaders(ctx, crlfFile, 1, 2, 0)
	if err != nil {
		t.Fatalf("InspectSpreadsheetHeaders template 0 failed: %v", err)
	}
	if allMappedInsp.UnmappedColumns == nil {
		t.Fatalf("expected non-nil UnmappedColumns slice")
	}

	// 2. Post-default validation: saved template with HeaderRowIndex=3 + call passing headerRowIndex=0, dataStartRowIndex=2 must fail.
	shiftedTpl, err := impSvc.SaveTemplate(ctx, models.ImportTemplate{
		TemplateName:      "HdrRow3Tpl",
		HeaderRowIndex:    3,
		DataStartRowIndex: 4,
		Mappings:          mappedTpl.Mappings,
	})
	if err != nil {
		t.Fatalf("SaveTemplate shiftedTpl failed: %v", err)
	}
	if _, err := impSvc.InspectSpreadsheetHeaders(ctx, crlfFile, 0, 2, shiftedTpl.ID); !apperrors.HasCode(err, apperrors.CodeValidation) {
		t.Fatalf("expected post-default validation error when dataStartRowIndex (2) <= resolved headerRowIndex (3), got %v", err)
	}

	// 3. Updating non-existent template ID returns CodeNotFound.
	if _, err := impSvc.SaveTemplate(ctx, models.ImportTemplate{
		ID:                9999,
		TemplateName:      "GhostTpl",
		HeaderRowIndex:    1,
		DataStartRowIndex: 2,
		Mappings:          mappedTpl.Mappings,
	}); !apperrors.HasCode(err, apperrors.CodeNotFound) {
		t.Fatalf("expected CodeNotFound updating missing template ID, got %v", err)
	}

	// 4. Viewer role must be rejected with CodeForbidden on InspectSpreadsheetHeaders and DeleteTemplate.
	if _, err := authSvc.CreateUser(ctx, auth.CreateUserInput{
		Username:    "viewer1",
		DisplayName: "Viewer User",
		Password:    "ViewerPass#2026",
		Role:        models.RoleViewer,
	}); err != nil {
		t.Fatalf("CreateUser viewer1 failed: %v", err)
	}
	if _, err := authSvc.Login(ctx, "viewer1", "ViewerPass#2026"); err != nil {
		t.Fatalf("Login viewer1 failed: %v", err)
	}
	if _, err := impSvc.InspectSpreadsheetHeaders(ctx, crlfFile, 1, 2, 2); !apperrors.HasCode(err, apperrors.CodeForbidden) {
		t.Fatalf("expected CodeForbidden for Viewer on InspectSpreadsheetHeaders, got %v", err)
	}
	if err := impSvc.DeleteTemplate(ctx, shiftedTpl.ID); !apperrors.HasCode(err, apperrors.CodeForbidden) {
		t.Fatalf("expected CodeForbidden for Viewer on DeleteTemplate, got %v", err)
	}
}
