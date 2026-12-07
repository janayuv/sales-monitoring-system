package tests

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"salesmonitor/backend/internal/auth"
	"salesmonitor/backend/internal/database/connection"
	apperrors "salesmonitor/backend/internal/domain/errors"
	"salesmonitor/backend/internal/domain/models"
	"salesmonitor/backend/internal/services/company"
	"salesmonitor/backend/internal/services/creditnotes"
	"salesmonitor/backend/internal/services/customers"
	"salesmonitor/backend/internal/services/debitnotes"
	"salesmonitor/backend/internal/services/imports"
	"salesmonitor/backend/internal/services/invoices"

	"github.com/xuri/excelize/v2"
)

func setupPhase3Env(t *testing.T) (
	context.Context,
	string,
	*connection.Manager,
	*auth.Service,
	*company.Service,
	*customers.Service,
	*imports.Service,
	*invoices.Service,
	*creditnotes.Service,
	*debitnotes.Service,
	int64,
) {
	t.Helper()
	ctx := context.Background()
	paths := testPaths(t)
	dbMgr := connection.NewManager()
	authSvc := auth.NewService(paths, dbMgr, newMemSecretStore())

	if _, err := authSvc.OpenWorkspace(ctx, auth.OpenWorkspaceInput{
		CompanyCode:   "PH3",
		DBPassphrase:  "Phase3Key#2026!",
		AdminUsername: "admin",
		AdminPassword: "AdminPass#2026",
	}); err != nil {
		t.Fatalf("OpenWorkspace failed: %v", err)
	}
	t.Cleanup(func() { _ = authSvc.LockWorkspace(context.Background()) })

	compSvc := company.NewService(dbMgr, authSvc)
	custSvc := customers.NewService(dbMgr, authSvc)
	impSvc := imports.NewService(dbMgr, authSvc)
	invSvc := invoices.NewService(dbMgr, authSvc)
	cnSvc := creditnotes.NewService(dbMgr, authSvc)
	dnSvc := debitnotes.NewService(dbMgr, authSvc)

	if _, err := compSvc.SaveProfile(ctx, models.CompanyProfile{
		CompanyName: strPtr("Apex Precision Pvt Ltd"),
		Address1:    strPtr("Chennai TN"),
		GSTIN:       strPtr("33AAACH2364M1ZM"),
		PAN:         strPtr("AAACH2364M"),
		StateCode:   strPtr("33"),
	}); err != nil {
		t.Fatalf("SaveProfile failed: %v", err)
	}

	cust, err := custSvc.CreateCustomer(ctx, models.CustomerMasterPayload{
		CustomerCode:  "C100",
		TallyName:     strPtr("BRAKES INDIA LTD"),
		ReportName:    "Brakes India Ltd",
		GSTIN:         strPtr("33AAACH2364M1ZM"),
		StateCode:     strPtr("33"),
		PlaceOfSupply: strPtr("33-Tamil Nadu"),
		Status:        "Approved",
	})
	if err != nil {
		t.Fatalf("CreateCustomer failed: %v", err)
	}

	// Seed 2 invoices for Brakes India Ltd via standard sales Excel import.
	file := filepath.Join(paths.BaseDir, "phase3_sales.xlsx")
	f := excelize.NewFile()
	headers := []any{"Invoice No", "Invoice Date", "Customer Code", "Part Code", "Part Description", "HSN Code", "Quantity", "Rate", "CGST Rate", "SGST Rate", "IGST Rate"}
	_ = f.SetSheetRow("Sheet1", "A1", &headers)
	row1 := []any{"INV-301", "2026-04-10", "C100", "P-100", "Brake Drum", "87083000", 10, 120.50, 9, 9, 0}
	row2 := []any{"INV-302", "2026-04-15", "C100", "P-100", "Brake Drum", "87083000", 20, 120.50, 9, 9, 0}
	row3 := []any{"INV-302", "2026-04-15", "C100", "P-200", "Caliper Pin", "87083000", 15, 50.00, 9, 9, 0}
	_ = f.SetSheetRow("Sheet1", "A2", &row1)
	_ = f.SetSheetRow("Sheet1", "A3", &row2)
	_ = f.SetSheetRow("Sheet1", "A4", &row3)
	if err := f.SaveAs(file); err != nil {
		t.Fatalf("SaveAs failed: %v", err)
	}
	_ = f.Close()

	if _, err := impSvc.CommitSalesImport(ctx, file, 1, models.ImportModeAppend); err != nil {
		t.Fatalf("CommitSalesImport failed: %v", err)
	}

	return ctx, paths.BaseDir, dbMgr, authSvc, compSvc, custSvc, impSvc, invSvc, cnSvc, dnSvc, cust.ID
}

func strPtr(s string) *string { return &s }

func TestCreditNoteLifecycleBoundsAndExports(t *testing.T) {
	ctx, tmpDir, _, _, _, _, _, invSvc, cnSvc, _, _ := setupPhase3Env(t)

	// Cannot generate Credit Note for non-Cancelled invoice.
	if _, err := cnSvc.GenerateCreditNote(ctx, "INV-301", "2026-04-20", strPtr("Should fail"), strPtr("Rejection")); !apperrors.HasCode(err, apperrors.CodeValidation) {
		t.Fatalf("expected validation error generating CN on non-Cancelled invoice, got %v", err)
	}

	// Cancel INV-301 then generate Credit Note -> frozen snapshots & invoice transition.
	if err := invSvc.UpdateStatus(ctx, "INV-301", "Cancelled"); err != nil {
		t.Fatalf("UpdateStatus Cancelled failed: %v", err)
	}
	det, err := cnSvc.GenerateCreditNote(ctx, "INV-301", "2026-04-20", strPtr("Damaged lot"), strPtr("Sales Return"))
	if err != nil {
		t.Fatalf("GenerateCreditNote failed: %v", err)
	}
	if det.Header.CreditNoteNumber != "CN-INV-301" || det.Header.Status != models.CreditNoteDraft {
		t.Fatalf("unexpected generated CN header: %+v", det.Header)
	}
	if det.Header.FrozenCompanyGSTIN == nil || *det.Header.FrozenCompanyGSTIN != "33AAACH2364M1ZM" {
		t.Fatalf("frozen seller snapshot missing: %+v", det.Header.FrozenCompanyGSTIN)
	}
	invAfter, _ := invSvc.GetDetails(ctx, "INV-301")
	if invAfter.Header.Status != "Credit Note Generated" {
		t.Fatalf("expected INV-301 status 'Credit Note Generated', got %s", invAfter.Header.Status)
	}

	// Bounds check: reject quantity > original invoice quantity (10).
	if _, err := cnSvc.UpdateRecord(ctx, models.CreditNoteUpdatePayload{
		CreditNoteNumber:   det.Header.CreditNoteNumber,
		CreditNoteDate:     "2026-04-21",
		Reason:             strPtr("Qty correction"),
		ExpectedRevisionNo: det.Header.RevisionNo,
		Items: []models.CreditNoteItemUpdatePayload{
			{InvoiceItemID: det.Items[0].InvoiceItemID, Quantity: 11, RatePreUnit: 120.50},
		},
	}); !apperrors.HasCode(err, apperrors.CodeValidation) {
		t.Fatalf("expected validation failure for qty > original, got %v", err)
	}

	// Optimistic lock conflict check.
	if _, err := cnSvc.UpdateRecord(ctx, models.CreditNoteUpdatePayload{
		CreditNoteNumber:   det.Header.CreditNoteNumber,
		CreditNoteDate:     "2026-04-21",
		Reason:             strPtr("Qty correction"),
		ExpectedRevisionNo: 99,
		Items: []models.CreditNoteItemUpdatePayload{
			{InvoiceItemID: det.Items[0].InvoiceItemID, Quantity: 5, RatePreUnit: 110.25},
		},
	}); !apperrors.HasCode(err, apperrors.CodeConflict) {
		t.Fatalf("expected optimistic lock conflict, got %v", err)
	}

	// Valid controlled edit + rename + exact integer-paise calculation:
	// 5 * 110.25 = 551.25 taxable; 9% CGST = 49.61; 9% SGST = 49.61; total = 650.47
	newNo := "CN-2026-0001"
	edited, err := cnSvc.UpdateRecord(ctx, models.CreditNoteUpdatePayload{
		CreditNoteNumber:    det.Header.CreditNoteNumber,
		NewCreditNoteNumber: &newNo,
		CreditNoteDate:      "2026-04-21",
		Remarks:             strPtr("Partial qty return"),
		Reason:              strPtr("Quality Return"),
		ExpectedRevisionNo:  det.Header.RevisionNo,
		Items: []models.CreditNoteItemUpdatePayload{
			{InvoiceItemID: det.Items[0].InvoiceItemID, Quantity: 5, RatePreUnit: 110.25},
		},
	})
	if err != nil {
		t.Fatalf("UpdateRecord valid edit failed: %v", err)
	}
	if edited.Header.CreditNoteNumber != newNo || edited.TaxSummary.TotalTaxable != 551.25 || edited.TaxSummary.TotalValue != 650.47 {
		t.Fatalf("unexpected edited totals/number: %+v %+v", edited.Header.CreditNoteNumber, edited.TaxSummary)
	}

	// Workflow: Draft -> Review -> Reject -> Review -> Approved -> Exported
	rev, err := cnSvc.SubmitForReview(ctx, newNo)
	if err != nil || rev.Header.Status != models.CreditNoteReview {
		t.Fatalf("SubmitForReview failed: %+v err=%v", rev, err)
	}
	rej, err := cnSvc.RejectToDraft(ctx, newNo)
	if err != nil || rej.Header.Status != models.CreditNoteDraft {
		t.Fatalf("RejectToDraft failed: %+v err=%v", rej, err)
	}
	if _, err := cnSvc.SubmitForReview(ctx, newNo); err != nil {
		t.Fatalf("resubmit failed: %v", err)
	}
	app, err := cnSvc.ApproveRecord(ctx, newNo)
	if err != nil || app.Header.Status != models.CreditNoteApproved {
		t.Fatalf("ApproveRecord failed: %+v err=%v", app, err)
	}

	// Cannot delete Approved CN.
	if err := cnSvc.SoftDelete(ctx, newNo, newNo); !apperrors.HasCode(err, apperrors.CodeConflict) {
		t.Fatalf("expected delete blocked on Approved CN, got %v", err)
	}

	// Print logging & E-Invoice JSON + Excel export + MarkExported.
	pc, err := cnSvc.LogPrint(ctx, newNo, "PrintDialogInvoked")
	if err != nil || pc != 1 {
		t.Fatalf("LogPrint failed: count=%d err=%v", pc, err)
	}

	jsonOut := filepath.Join(tmpDir, "einvoice.json")
	exportedCount, err := cnSvc.ExportEInvoiceJSON(ctx, jsonOut, []string{newNo})
	if err != nil || exportedCount != 1 {
		t.Fatalf("ExportEInvoiceJSON failed: count=%d err=%v", exportedCount, err)
	}
	rawJSON, err := os.ReadFile(jsonOut)
	if err != nil {
		t.Fatalf("reading einvoice.json failed: %v", err)
	}
	var parsed []map[string]any
	if err := json.Unmarshal(rawJSON, &parsed); err != nil || len(parsed) != 1 {
		t.Fatalf("invalid einvoice json payload: %v", err)
	}

	xlsxOut := filepath.Join(tmpDir, "cn.xlsx")
	if err := cnSvc.ExportCreditNoteXLSX(ctx, newNo, xlsxOut); err != nil {
		t.Fatalf("ExportCreditNoteXLSX failed: %v", err)
	}

	exp, err := cnSvc.MarkExported(ctx, newNo)
	if err != nil || exp.Header.Status != models.CreditNoteExported {
		t.Fatalf("MarkExported failed: %+v err=%v", exp, err)
	}

	// Test SoftDelete & Restore on INV-302 Draft CN.
	_ = invSvc.UpdateStatus(ctx, "INV-302", "Cancelled")
	cn2, err := cnSvc.GenerateCreditNote(ctx, "INV-302", "2026-04-22", nil, strPtr("Wrong billing"))
	if err != nil {
		t.Fatalf("GenerateCreditNote INV-302 failed: %v", err)
	}
	if err := cnSvc.SoftDelete(ctx, cn2.Header.CreditNoteNumber, "WRONG"); !apperrors.HasCode(err, apperrors.CodeValidation) {
		t.Fatalf("expected typed confirmation mismatch error, got %v", err)
	}
	if err := cnSvc.SoftDelete(ctx, cn2.Header.CreditNoteNumber, cn2.Header.CreditNoteNumber); err != nil {
		t.Fatalf("SoftDelete failed: %v", err)
	}
	inv302, _ := invSvc.GetDetails(ctx, "INV-302")
	if inv302.Header.Status != "Cancelled" {
		t.Fatalf("expected INV-302 reverted to Cancelled after CN soft-delete, got %s", inv302.Header.Status)
	}
	restored, err := cnSvc.RestoreRecord(ctx, cn2.Header.CreditNoteNumber)
	if err != nil || restored.Header.IsDeleted {
		t.Fatalf("RestoreRecord failed: %+v err=%v", restored, err)
	}
	inv302After, _ := invSvc.GetDetails(ctx, "INV-302")
	if inv302After.Header.Status != "Credit Note Generated" {
		t.Fatalf("expected INV-302 back to 'Credit Note Generated', got %s", inv302After.Header.Status)
	}
}

func TestCustomerDebitNotesRevisionsSimulationAndLineEdits(t *testing.T) {
	ctx, tmpDir, _, _, _, _, _, _, _, dnSvc, custID := setupPhase3Env(t)

	// 1. Price Master auto-closing + history trail
	parts, err := dnSvc.GetCustomerParts(ctx, custID)
	if err != nil || len(parts) != 2 {
		t.Fatalf("expected 2 sold parts for customer, got %+v err=%v", parts, err)
	}
	if _, err := dnSvc.SavePriceMaster(ctx, debitnotes.SavePriceMasterInput{
		CustomerID: custID, PartNumber: "P-100", NewPrice: 120.50, EffectiveDate: "2026-04-01",
	}); err != nil {
		t.Fatalf("SavePriceMaster initial failed: %v", err)
	}
	if _, err := dnSvc.SavePriceMaster(ctx, debitnotes.SavePriceMasterInput{
		CustomerID: custID, PartNumber: "P-100", NewPrice: 135.50, EffectiveDate: "2026-04-12",
	}); err != nil {
		t.Fatalf("SavePriceMaster revision failed: %v", err)
	}
	hist, err := dnSvc.GetPriceHistory(ctx, custID, "P-100")
	if err != nil || len(hist) != 2 || hist[0].OldPrice != 120.50 || hist[0].NewPrice != 135.50 {
		t.Fatalf("unexpected price history: %+v err=%v", hist, err)
	}

	// 2. Revision Template export & Excel parsing (valid + validation error reporting)
	tmplPath := filepath.Join(tmpDir, "rev_template.xlsx")
	if err := dnSvc.ExportRevisionTemplate(ctx, custID, tmplPath); err != nil {
		t.Fatalf("ExportRevisionTemplate failed: %v", err)
	}
	rf, err := excelize.OpenFile(tmplPath)
	if err != nil {
		t.Fatalf("OpenFile revision template failed: %v", err)
	}
	_ = rf.SetCellValue("Price Revision", "D2", 135.50) // P-100 -> +15.00
	_ = rf.SetCellValue("Price Revision", "D3", 60.00)  // P-200 -> +10.00
	// Append an invalid row to verify validation error capture
	_ = rf.SetCellValue("Price Revision", "A4", "BAD-PART")
	_ = rf.SetCellValue("Price Revision", "D4", -5)
	_ = rf.Save()
	_ = rf.Close()

	parsed, err := dnSvc.ParseRevisionExcel(ctx, custID, tmplPath)
	if err != nil || parsed.ValidCount != 2 || len(parsed.ValidationErrors) != 1 {
		t.Fatalf("unexpected ParseRevisionExcel result: %+v err=%v", parsed, err)
	}

	rev, err := dnSvc.CreatePriceRevision(ctx, debitnotes.CreatePriceRevisionInput{
		CustomerID: custID, EffectiveFrom: "2026-04-01", CustomerPO: strPtr("PO-REV-26"), Items: parsed.Items,
	})
	if err != nil || rev.RevisionNo == "" {
		t.Fatalf("CreatePriceRevision failed: %+v err=%v", rev, err)
	}

	// 3. Simulate Recovery across INV-301 (P-100 qty 10) & INV-302 (P-100 qty 20, P-200 qty 15)
	// Expected taxable: (10*15 + 20*15 + 15*10) = 150 + 300 + 150 = 600.00; 18% GST = 108.00; GrandTotal = 708.00
	sim, err := dnSvc.SimulateRecovery(ctx, debitnotes.SimulateRecoveryInput{
		CustomerID: custID, PeriodFrom: "2026-04-01", PeriodTo: "2026-04-30", Items: parsed.Items,
	})
	if err != nil {
		t.Fatalf("SimulateRecovery failed: %v", err)
	}
	if len(sim.Items) != 3 || sim.TotalTaxable != 600.00 || sim.GrandTotal != 708.00 {
		t.Fatalf("unexpected simulation summary/items: %+v", sim)
	}

	// 4. Generate Debit Note with Idempotency Key (verify duplicate click guard)
	revID := rev.ID
	inDN := models.GenerateCustomerDebitNoteInput{
		CustomerID:     custID,
		RevisionID:     &revID,
		PeriodFrom:     "2026-04-01",
		PeriodTo:       "2026-04-30",
		DebitNoteDate:  "2026-04-30",
		Currency:       "INR",
		ExchangeRate:   1,
		IdempotencyKey: "idem-cdn-001",
		Items:          sim.Items,
	}
	dnDet, err := dnSvc.GenerateDebitNote(ctx, inDN)
	if err != nil {
		t.Fatalf("GenerateDebitNote failed: %v", err)
	}
	dupDet, err := dnSvc.GenerateDebitNote(ctx, inDN)
	if err != nil || dupDet.Header.ID != dnDet.Header.ID {
		t.Fatalf("idempotency guard failed: first=%d dup=%v err=%v", dnDet.Header.ID, dupDet, err)
	}
	if len(dnDet.JournalEntries) != 4 || dnDet.Header.TotalValue != 708.00 {
		t.Fatalf("unexpected generated DN totals/journals: %+v", dnDet)
	}

	// Verify fresh simulation now returns 0 items because all 3 lines are recovered.
	simAfterFull, err := dnSvc.SimulateRecovery(ctx, debitnotes.SimulateRecoveryInput{
		CustomerID: custID, PeriodFrom: "2026-04-01", PeriodTo: "2026-04-30", Items: parsed.Items,
	})
	if err != nil || len(simAfterFull.Items) != 0 {
		t.Fatalf("expected 0 remaining items after full recovery, got %d err=%v", len(simAfterFull.Items), err)
	}

	// 5. Edit Debit Note Lines: exclude empty guard, then keep 2 lines (releasing 1 line qty back to simulation!)
	if _, err := dnSvc.UpdateDebitNoteLines(ctx, dnDet.Header.ID, []int64{}); !apperrors.HasCode(err, apperrors.CodeValidation) {
		t.Fatalf("expected zero-line guard validation error, got %v", err)
	}
	keepIDs := []int64{dnDet.Items[0].ID, dnDet.Items[1].ID} // keep both P-100 lines (450 + 18% = 531.00), release P-200
	updatedDN, err := dnSvc.UpdateDebitNoteLines(ctx, dnDet.Header.ID, keepIDs)
	if err != nil {
		t.Fatalf("UpdateDebitNoteLines failed: %v", err)
	}
	if len(updatedDN.Items) != 2 || updatedDN.Header.TotalTaxable != 450.00 || updatedDN.Header.TotalValue != 531.00 {
		t.Fatalf("unexpected updated DN after excluding P-200: %+v", updatedDN.Header)
	}

	// Released P-200 line must immediately reappear in fresh simulation!
	simReleased, err := dnSvc.SimulateRecovery(ctx, debitnotes.SimulateRecoveryInput{
		CustomerID: custID, PeriodFrom: "2026-04-01", PeriodTo: "2026-04-30", Items: parsed.Items,
	})
	if err != nil || len(simReleased.Items) != 1 || simReleased.Items[0].PartCode != "P-200" {
		t.Fatalf("expected released P-200 in simulation, got %+v err=%v", simReleased.Items, err)
	}

	// 6. Workflow -> Posted, block line edits, RecordPayment + overpayment guard, Reports
	for _, step := range []string{"Draft", "Verified", "Approved", "Posted"} {
		if _, err := dnSvc.UpdateDebitNoteStatus(ctx, dnDet.Header.ID, step, "Stage "+step); err != nil {
			t.Fatalf("UpdateDebitNoteStatus -> %s failed: %v", step, err)
		}
	}
	if _, err := dnSvc.UpdateDebitNoteLines(ctx, dnDet.Header.ID, []int64{dnDet.Items[0].ID}); !apperrors.HasCode(err, apperrors.CodeConflict) {
		t.Fatalf("expected Posted DN line edit blocked, got %v", err)
	}
	if _, err := dnSvc.RecordPayment(ctx, dnDet.Header.ID, 999.00, "NEFT-OVER"); !apperrors.HasCode(err, apperrors.CodeValidation) {
		t.Fatalf("expected overpayment error, got %v", err)
	}
	paidDN, err := dnSvc.RecordPayment(ctx, dnDet.Header.ID, 531.00, "NEFT-001")
	if err != nil || paidDN.Header.OutstandingAmount != 0 || paidDN.Header.PaidAmount != 531.00 {
		t.Fatalf("RecordPayment failed: %+v err=%v", paidDN.Header, err)
	}

	// Generate second DN for released P-200 then Cancel it -> P-200 becomes recoverable again!
	dn2, err := dnSvc.GenerateDebitNote(ctx, models.GenerateCustomerDebitNoteInput{
		CustomerID: custID, RevisionID: &revID, PeriodFrom: "2026-04-01", PeriodTo: "2026-04-30",
		DebitNoteDate: "2026-04-30", Currency: "INR", ExchangeRate: 1, Items: simReleased.Items,
	})
	if err != nil {
		t.Fatalf("GenerateDebitNote 2 failed: %v", err)
	}
	if _, err := dnSvc.CancelDebitNote(ctx, dn2.Header.ID, "Customer dispute"); err != nil {
		t.Fatalf("CancelDebitNote failed: %v", err)
	}
	simAfterCancel, _ := dnSvc.SimulateRecovery(ctx, debitnotes.SimulateRecoveryInput{
		CustomerID: custID, PeriodFrom: "2026-04-01", PeriodTo: "2026-04-30", Items: parsed.Items,
	})
	if len(simAfterCancel.Items) != 1 {
		t.Fatalf("expected cancelled DN to release line qty, got %d items", len(simAfterCancel.Items))
	}

	rep, err := dnSvc.GetReports(ctx, "CUSTOMER_WISE", 0, "2026-04-01", "2026-04-30")
	if err != nil || len(rep) != 1 || rep[0].TotalValue != 531.00 {
		t.Fatalf("unexpected CUSTOMER_WISE report: %+v err=%v", rep, err)
	}
}
