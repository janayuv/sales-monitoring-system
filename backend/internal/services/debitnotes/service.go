package debitnotes

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"

	"salesmonitor/backend/internal/auth"
	"salesmonitor/backend/internal/database/connection"
	apperrors "salesmonitor/backend/internal/domain/errors"
	"salesmonitor/backend/internal/domain/models"
	"salesmonitor/backend/internal/domain/validation"
	"salesmonitor/backend/internal/platform/spreadsheet"
	dnrepo "salesmonitor/backend/internal/repositories/debitnotes"

	"github.com/xuri/excelize/v2"
)

// Service orchestrates Customer Price Master rules, Retrospective Price Revisions,
// recovery simulations, Annexure CDN-A Customer Debit Notes, workflow approvals, and payments.
type Service struct {
	dbMgr   *connection.Manager
	authSvc *auth.Service
}

// NewService constructs the Customer Debit Note service.
func NewService(dbMgr *connection.Manager, authSvc *auth.Service) *Service {
	return &Service{dbMgr: dbMgr, authSvc: authSvc}
}

// GetCustomerParts returns distinct parts previously sold to or mastered for a customer.
func (s *Service) GetCustomerParts(ctx context.Context, customerID int64) ([]models.CustomerPartRow, error) {
	if _, err := s.authSvc.RequireRole(); err != nil {
		return nil, err
	}
	if customerID <= 0 {
		return nil, apperrors.New(apperrors.CodeValidation, "valid customer_id is required")
	}
	h, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	return dnrepo.ListCustomerParts(ctx, h.DB, customerID)
}

// GetAllItems returns catalog parts from the items master.
func (s *Service) GetAllItems(ctx context.Context) ([]models.CustomerPartRow, error) {
	if _, err := s.authSvc.RequireRole(); err != nil {
		return nil, err
	}
	h, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	return dnrepo.ListAllItems(ctx, h.DB)
}

// GetPriceMaster returns active customer selling prices.
func (s *Service) GetPriceMaster(ctx context.Context, customerID int64) ([]models.CustomerPriceMasterRow, error) {
	if _, err := s.authSvc.RequireRole(); err != nil {
		return nil, err
	}
	h, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	return dnrepo.ListPriceMaster(ctx, h.DB, customerID)
}

// SavePriceMasterInput defines fields to create or update an active customer part price.
type SavePriceMasterInput struct {
	CustomerID      int64   `json:"customer_id"`
	PartNumber      string  `json:"part_number"`
	PartDescription *string `json:"part_description"`
	NewPrice        float64 `json:"new_price"`
	EffectiveDate   string  `json:"effective_date"`
}

// SavePriceMaster closes any prior active rule for (customer, part), logs history, and writes the new rule atomically.
func (s *Service) SavePriceMaster(ctx context.Context, in SavePriceMasterInput) (*models.CustomerPriceMasterRow, error) {
	actor, err := s.authSvc.RequireRole(models.RoleAdmin, models.RoleAccountant)
	if err != nil {
		return nil, err
	}
	part := strings.TrimSpace(in.PartNumber)
	if in.CustomerID <= 0 || part == "" {
		return nil, apperrors.New(apperrors.CodeValidation, "customer_id and part_number are required")
	}
	if in.NewPrice <= 0 {
		return nil, apperrors.New(apperrors.CodeValidation, "new_price must be positive")
	}
	if validation.ValidateDateYYYYMMDD(in.EffectiveDate) != nil {
		return nil, apperrors.New(apperrors.CodeValidation, "effective_date must be YYYY-MM-DD")
	}
	newE4 := floatToE4(in.NewPrice)

	h, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	tx, err := h.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var prevID, oldE4 int64
	err = tx.QueryRowContext(ctx, `
		SELECT id, current_price_e4 FROM customer_price_master
		WHERE customer_id = ? AND part_number = ? AND is_active = 1
		LIMIT 1;
	`, in.CustomerID, part).Scan(&prevID, &oldE4)
	if err != nil && err != sql.ErrNoRows {
		return nil, err
	}
	if err == nil {
		if _, err := tx.ExecContext(ctx, `
			UPDATE customer_price_master
			SET is_active = 0, effective_to = ?, updated_by = ?, updated_at = datetime('now')
			WHERE id = ?;
		`, in.EffectiveDate, actor.Username, prevID); err != nil {
			return nil, err
		}
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO customer_price_history (customer_id, part_number, old_price_e4, new_price_e4, effective_date, changed_by)
		VALUES (?, ?, ?, ?, ?, ?);
	`, in.CustomerID, part, oldE4, newE4, in.EffectiveDate, actor.Username); err != nil {
		return nil, err
	}

	var desc any
	if in.PartDescription != nil && strings.TrimSpace(*in.PartDescription) != "" {
		desc = strings.TrimSpace(*in.PartDescription)
	}
	res, err := tx.ExecContext(ctx, `
		INSERT INTO customer_price_master (
			customer_id, part_number, part_description, current_price_e4,
			effective_date, is_active, updated_by
		) VALUES (?, ?, ?, ?, ?, 1, ?);
	`, in.CustomerID, part, desc, newE4, in.EffectiveDate, actor.Username)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed saving price master", err)
	}
	insertedID, _ := res.LastInsertId()

	_, _ = tx.ExecContext(ctx, `
		INSERT INTO audit_log (actor_user_id, actor_username, user_action, table_name, record_id, old_value, new_value)
		VALUES (?, ?, 'SAVE_CUSTOMER_PRICE', 'customer_price_master', ?, ?, ?);
	`, actor.UserID, actor.Username, fmt.Sprintf("%d:%s", in.CustomerID, part), fmt.Sprintf("%.4f", float64(oldE4)/10000.0), fmt.Sprintf("%.4f", in.NewPrice))

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	rows, err := dnrepo.ListPriceMaster(ctx, h.DB, in.CustomerID)
	if err != nil {
		return nil, err
	}
	for i := range rows {
		if rows[i].ID == insertedID {
			return &rows[i], nil
		}
	}
	return nil, nil
}

// GetPriceHistory returns immutable selling price history.
func (s *Service) GetPriceHistory(ctx context.Context, customerID int64, partNumber string) ([]models.CustomerPriceHistoryRow, error) {
	if _, err := s.authSvc.RequireRole(); err != nil {
		return nil, err
	}
	h, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	return dnrepo.ListPriceHistory(ctx, h.DB, customerID, partNumber)
}

// ExportRevisionTemplate writes an Excel template pre-populated with the customer's existing parts and prices.
func (s *Service) ExportRevisionTemplate(ctx context.Context, customerID int64, outputPath string) error {
	if _, err := s.authSvc.RequireRole(); err != nil {
		return err
	}
	if strings.TrimSpace(outputPath) == "" {
		return apperrors.New(apperrors.CodeValidation, "outputPath is required")
	}
	parts, err := s.GetCustomerParts(ctx, customerID)
	if err != nil {
		return err
	}

	f := excelize.NewFile()
	defer func() { _ = f.Close() }()
	sheet := "Price Revision"
	if err := f.SetSheetName("Sheet1", sheet); err != nil {
		return err
	}
	headers := []any{"Part Number", "Part Description", "Old Price", "New Price", "Remarks"}
	if err := f.SetSheetRow(sheet, "A1", &headers); err != nil {
		return err
	}
	for idx, p := range parts {
		row := []any{p.PartNumber, p.PartDescription, p.CurrentPrice, p.CurrentPrice, ""}
		cell, _ := excelize.CoordinatesToCellName(1, idx+2)
		if err := f.SetSheetRow(sheet, cell, &row); err != nil {
			return err
		}
	}
	buf, err := f.WriteToBuffer()
	if err != nil {
		return err
	}
	return writeAtomicFile(filepath.Clean(outputPath), buf.Bytes())
}

// ParseRevisionExcel parses a customer price revision spreadsheet and flags invalid rows.
func (s *Service) ParseRevisionExcel(ctx context.Context, customerID int64, filePath string) (*models.CustomerPriceRevisionParseResult, error) {
	if _, err := s.authSvc.RequireRole(); err != nil {
		return nil, err
	}
	if customerID <= 0 || strings.TrimSpace(filePath) == "" {
		return nil, apperrors.New(apperrors.CodeValidation, "customer_id and filePath are required")
	}
	rows, err := spreadsheet.ReadRows(filepath.Clean(filePath))
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeValidation, "failed reading revision Excel file", err)
	}
	if len(rows) < 2 {
		return nil, apperrors.New(apperrors.CodeValidation, "revision file contains no data rows")
	}

	colIdx := map[string]int{"part": -1, "old": -1, "new": -1, "remarks": -1}
	for i, hCell := range rows[0] {
		norm := strings.ToLower(strings.TrimSpace(hCell))
		switch {
		case strings.Contains(norm, "part") && strings.Contains(norm, "num") || norm == "part_code" || norm == "part code":
			colIdx["part"] = i
		case strings.Contains(norm, "old") && strings.Contains(norm, "price"):
			colIdx["old"] = i
		case strings.Contains(norm, "new") && strings.Contains(norm, "price"):
			colIdx["new"] = i
		case strings.Contains(norm, "remark"):
			colIdx["remarks"] = i
		}
	}
	if colIdx["part"] < 0 || colIdx["new"] < 0 {
		return nil, apperrors.New(apperrors.CodeValidation, "header row must include Part Number and New Price columns")
	}

	parts, err := s.GetCustomerParts(ctx, customerID)
	if err != nil {
		return nil, err
	}
	knownOld := make(map[string]float64, len(parts))
	for _, p := range parts {
		knownOld[strings.ToUpper(strings.TrimSpace(p.PartNumber))] = p.CurrentPrice
	}

	res := &models.CustomerPriceRevisionParseResult{}
	for rIdx, r := range rows[1:] {
		lineNo := rIdx + 2
		part := strings.TrimSpace(cellAt(r, colIdx["part"]))
		newRaw := strings.TrimSpace(cellAt(r, colIdx["new"]))
		if part == "" && newRaw == "" {
			continue
		}
		if part == "" {
			res.ValidationErrors = append(res.ValidationErrors, fmt.Sprintf("Row %d: missing Part Number", lineNo))
			continue
		}
		newE4, err := spreadsheet.ParseFixedE4(newRaw)
		if err != nil || newE4 <= 0 {
			res.ValidationErrors = append(res.ValidationErrors, fmt.Sprintf("Row %d (%s): invalid New Price %q", lineNo, part, newRaw))
			continue
		}
		var oldE4 int64
		if colIdx["old"] >= 0 && strings.TrimSpace(cellAt(r, colIdx["old"])) != "" {
			if parsedOld, err := spreadsheet.ParseFixedE4(cellAt(r, colIdx["old"])); err == nil {
				oldE4 = parsedOld
			}
		} else if kp, ok := knownOld[strings.ToUpper(part)]; ok {
			oldE4 = floatToE4(kp)
		}
		var rem *string
		if colIdx["remarks"] >= 0 {
			if txt := strings.TrimSpace(cellAt(r, colIdx["remarks"])); txt != "" {
				rem = &txt
			}
		}
		item := models.CustomerPriceRevisionInputItem{
			PartNumber:  part,
			OldPrice:    float64(oldE4) / 10000.0,
			NewPrice:    float64(newE4) / 10000.0,
			Difference:  float64(newE4-oldE4) / 10000.0,
			PriceSource: "Excel",
			Remarks:     rem,
		}
		res.Items = append(res.Items, item)
		res.ValidCount++
	}
	return res, nil
}

// CreatePriceRevisionInput captures header metadata and part price change lines.
type CreatePriceRevisionInput struct {
	CustomerID    int64                                   `json:"customer_id"`
	EffectiveFrom string                                  `json:"effective_from"`
	CustomerPO    *string                                 `json:"customer_po"`
	CustomerRef   *string                                 `json:"customer_ref"`
	Remarks       *string                                 `json:"remarks"`
	Items         []models.CustomerPriceRevisionInputItem `json:"items"`
}

// CreatePriceRevision persists a reusable customer price revision record.
func (s *Service) CreatePriceRevision(ctx context.Context, in CreatePriceRevisionInput) (*models.CustomerPriceRevisionRow, error) {
	actor, err := s.authSvc.RequireRole(models.RoleAdmin, models.RoleAccountant)
	if err != nil {
		return nil, err
	}
	if in.CustomerID <= 0 || validation.ValidateDateYYYYMMDD(in.EffectiveFrom) != nil {
		return nil, apperrors.New(apperrors.CodeValidation, "valid customer_id and effective_from (YYYY-MM-DD) are required")
	}
	if len(in.Items) == 0 {
		return nil, apperrors.New(apperrors.CodeValidation, "at least one price revision item is required")
	}

	h, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	year := in.EffectiveFrom[:4]
	revNo, err := dnrepo.NextSequenceNumber(ctx, h.DB, "customer_price_revisions", "revision_no", "CPR", year)
	if err != nil {
		return nil, err
	}

	tx, err := h.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.ExecContext(ctx, `
		INSERT INTO customer_price_revisions (revision_no, customer_id, effective_from, customer_po, customer_ref, remarks, status, created_by)
		VALUES (?, ?, ?, ?, ?, ?, 'Active', ?);
	`, revNo, in.CustomerID, in.EffectiveFrom, optStr(in.CustomerPO), optStr(in.CustomerRef), optStr(in.Remarks), actor.Username)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed creating customer price revision", err)
	}
	revID, _ := res.LastInsertId()

	for _, it := range in.Items {
		part := strings.TrimSpace(it.PartNumber)
		if part == "" || it.NewPrice <= 0 {
			return nil, apperrors.New(apperrors.CodeValidation, "each revision item requires part_number and positive new_price")
		}
		oldE4 := floatToE4(it.OldPrice)
		newE4 := floatToE4(it.NewPrice)
		src := strings.TrimSpace(it.PriceSource)
		if src == "" {
			src = "Manual"
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO customer_price_revision_items (revision_id, part_number, old_price_e4, new_price_e4, difference_e4, price_source, remarks)
			VALUES (?, ?, ?, ?, ?, ?, ?);
		`, revID, part, oldE4, newE4, newE4-oldE4, src, optStr(it.Remarks)); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	rows, err := dnrepo.ListRevisions(ctx, h.DB, in.CustomerID)
	if err != nil {
		return nil, err
	}
	for i := range rows {
		if rows[i].ID == revID {
			return &rows[i], nil
		}
	}
	return nil, nil
}

// ListPriceRevisions returns saved customer price revisions.
func (s *Service) ListPriceRevisions(ctx context.Context, customerID int64) ([]models.CustomerPriceRevisionRow, error) {
	if _, err := s.authSvc.RequireRole(); err != nil {
		return nil, err
	}
	h, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	return dnrepo.ListRevisions(ctx, h.DB, customerID)
}

// GetRevisionItems returns items for one customer price revision.
func (s *Service) GetRevisionItems(ctx context.Context, revisionID int64) ([]models.CustomerPriceRevisionInputItem, error) {
	if _, err := s.authSvc.RequireRole(); err != nil {
		return nil, err
	}
	h, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	return dnrepo.GetRevisionItems(ctx, h.DB, revisionID)
}

// SimulateRecoveryInput collects inputs for retrospective invoice delta simulation.
type SimulateRecoveryInput struct {
	CustomerID int64                                   `json:"customer_id"`
	PeriodFrom string                                  `json:"period_from"`
	PeriodTo   string                                  `json:"period_to"`
	Items      []models.CustomerPriceRevisionInputItem `json:"items"`
}

// SimulateRecovery calculates exact integer-paise recoverable differences per invoice item,
// accounting only for Active map rows so Cancelled lines are cleanly re-recoverable.
func (s *Service) SimulateRecovery(ctx context.Context, in SimulateRecoveryInput) (*models.CustomerDebitNoteSimulation, error) {
	if _, err := s.authSvc.RequireRole(); err != nil {
		return nil, err
	}
	if in.CustomerID <= 0 || validation.ValidateDateYYYYMMDD(in.PeriodFrom) != nil || validation.ValidateDateYYYYMMDD(in.PeriodTo) != nil {
		return nil, apperrors.New(apperrors.CodeValidation, "customer_id and valid period_from/period_to (YYYY-MM-DD) are required")
	}
	if in.PeriodFrom > in.PeriodTo {
		return nil, apperrors.New(apperrors.CodeValidation, "period_from cannot be after period_to")
	}
	if len(in.Items) == 0 {
		return nil, apperrors.New(apperrors.CodeValidation, "at least one revised part price is required for simulation")
	}

	h, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}

	sim := &models.CustomerDebitNoteSimulation{
		CustomerID: in.CustomerID,
		PeriodFrom: in.PeriodFrom,
		PeriodTo:   in.PeriodTo,
	}
	seenInv := make(map[string]struct{})
	seenItemIDs := make(map[int64]struct{})
	var totalQtyE4, totalTaxP, totalCGSTP, totalSGSTP, totalIGSTP, grandTotP int64

	for _, it := range in.Items {
		part := strings.TrimSpace(it.PartNumber)
		if part == "" || it.NewPrice <= 0 {
			continue
		}
		newE4 := floatToE4(it.NewPrice)
		cands, err := dnrepo.LoadCandidateInvoiceItems(ctx, h.DB, in.CustomerID, part, in.PeriodFrom, in.PeriodTo)
		if err != nil {
			return nil, err
		}
		if len(cands) == 0 {
			sim.Warnings = append(sim.Warnings, fmt.Sprintf("No eligible sales invoices found for part %s in %s..%s", part, in.PeriodFrom, in.PeriodTo))
			continue
		}
		for _, c := range cands {
			if _, dup := seenItemIDs[c.InvoiceItemID]; dup {
				continue
			}
			remQtyE4 := c.OriginalQtyE4 - c.PreviouslyRecQtyE4
			if remQtyE4 <= 0 {
				sim.Warnings = append(sim.Warnings, fmt.Sprintf("Skipped %s / %s: quantity already fully recovered", c.InvoiceNumber, c.PartCode))
				continue
			}
			diffE4 := newE4 - c.RatePreUnitE4
			if diffE4 <= 0 {
				sim.Warnings = append(sim.Warnings, fmt.Sprintf("Skipped %s / %s: new price (%.2f) is not higher than billed rate (%.2f)",
					c.InvoiceNumber, c.PartCode, float64(newE4)/10000.0, float64(c.RatePreUnitE4)/10000.0))
				continue
			}

			assP := models.ComputeAssessablePaise(remQtyE4, diffE4)
			gstType := "CGST+SGST"
			if c.IGSTBps > 0 {
				gstType = "IGST"
			}
			cgstP := models.ComputeTaxPaise(assP, c.CGSTBps)
			sgstP := models.ComputeTaxPaise(assP, c.SGSTBps)
			igstP := models.ComputeTaxPaise(assP, c.IGSTBps)
			totP := assP + cgstP + sgstP + igstP

			seenItemIDs[c.InvoiceItemID] = struct{}{}
			seenInv[c.InvoiceNumber] = struct{}{}
			totalQtyE4 += remQtyE4
			totalTaxP += assP
			totalCGSTP += cgstP
			totalSGSTP += sgstP
			totalIGSTP += igstP
			grandTotP += totP

			sim.Items = append(sim.Items, models.SimulatedDebitNoteLine{
				InvoiceID:             c.InvoiceID,
				InvoiceItemID:         c.InvoiceItemID,
				InvoiceNumber:         c.InvoiceNumber,
				InvoiceDate:           c.InvoiceDate,
				PartCode:              c.PartCode,
				FrozenPartDescription: c.Description,
				OriginalQty:           float64(c.OriginalQtyE4) / 10000.0,
				PreviouslyRecovered:   float64(c.PreviouslyRecQtyE4) / 10000.0,
				RecoveredQty:          float64(remQtyE4) / 10000.0,
				RatePreUnit:           float64(c.RatePreUnitE4) / 10000.0,
				NewPrice:              float64(newE4) / 10000.0,
				Difference:            float64(diffE4) / 10000.0,
				AssessableDifference:  models.PaiseToRupees(assP),
				GSTType:               gstType,
				CGSTRate:              float64(c.CGSTBps) / 100.0,
				CGSTAmount:            models.PaiseToRupees(cgstP),
				SGSTRate:              float64(c.SGSTBps) / 100.0,
				SGSTAmount:            models.PaiseToRupees(sgstP),
				IGSTRate:              float64(c.IGSTBps) / 100.0,
				IGSTAmount:            models.PaiseToRupees(igstP),
				TotalDifference:       models.PaiseToRupees(totP),
				Status:                "Active",
			})
		}
	}

	sim.TotalInvoices = len(seenInv)
	sim.TotalQuantity = float64(totalQtyE4) / 10000.0
	sim.TotalTaxable = models.PaiseToRupees(totalTaxP)
	sim.TotalCGST = models.PaiseToRupees(totalCGSTP)
	sim.TotalSGST = models.PaiseToRupees(totalSGSTP)
	sim.TotalIGST = models.PaiseToRupees(totalIGSTP)
	sim.GrandTotal = models.PaiseToRupees(grandTotP)
	return sim, nil
}

// GenerateDebitNote persists an Annexure CDN-A Customer Debit Note, frozen seller/buyer snapshots,
// recovery case, invoice map links, and double-entry journal entries atomically.
func (s *Service) GenerateDebitNote(ctx context.Context, in models.GenerateCustomerDebitNoteInput) (*models.CustomerDebitNoteDetails, error) {
	actor, err := s.authSvc.RequireRole(models.RoleAdmin, models.RoleAccountant)
	if err != nil {
		return nil, err
	}
	if in.CustomerID <= 0 || validation.ValidateDateYYYYMMDD(in.DebitNoteDate) != nil ||
		validation.ValidateDateYYYYMMDD(in.PeriodFrom) != nil || validation.ValidateDateYYYYMMDD(in.PeriodTo) != nil {
		return nil, apperrors.New(apperrors.CodeValidation, "customer_id and valid dates (YYYY-MM-DD) are required")
	}
	if len(in.Items) == 0 {
		return nil, apperrors.New(apperrors.CodeValidation, "at least one invoice line is required to generate a Debit Note")
	}

	h, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}

	// Idempotency guard against accidental duplicate submission clicks.
	idemKey := strings.TrimSpace(in.IdempotencyKey)
	if idemKey != "" {
		var existingID int64
		if err := h.DB.QueryRowContext(ctx, `SELECT id FROM customer_debit_notes WHERE idempotency_key = ? LIMIT 1;`, idemKey).Scan(&existingID); err == nil {
			return s.GetDebitNoteDetails(ctx, existingID)
		}
	}

	currency := strings.TrimSpace(in.Currency)
	if currency == "" {
		currency = "INR"
	}
	exchE4 := floatToE4(in.ExchangeRate)
	if exchE4 <= 0 {
		exchE4 = 10000
	}

	year := in.DebitNoteDate[:4]
	dnNo, err := dnrepo.NextSequenceNumber(ctx, h.DB, "customer_debit_notes", "debit_note_no", "CDN", year)
	if err != nil {
		return nil, err
	}
	annexNo := "ANN-" + dnNo
	caseNo, err := dnrepo.NextSequenceNumber(ctx, h.DB, "customer_recovery_cases", "case_no", "CASE", year)
	if err != nil {
		return nil, err
	}

	tx, err := h.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	// Freeze company & customer snapshots at generation time.
	var compName, compAddr, compGST, compPAN sql.NullString
	_ = tx.QueryRowContext(ctx, `
		SELECT company_name,
		       NULLIF(TRIM(COALESCE(address1, '') || ' ' || COALESCE(address2, '') || ' ' || COALESCE(location, '')), ''),
		       gstin, pan
		FROM company_profile WHERE id = 1;
	`).Scan(&compName, &compAddr, &compGST, &compPAN)

	var custName, custGST, custAddr, custState sql.NullString
	if err := tx.QueryRowContext(ctx, `
		SELECT report_name, gstin,
		       NULLIF(TRIM(COALESCE(address1, '') || ' ' || COALESCE(address2, '') || ' ' || COALESCE(location, '')), ''),
		       COALESCE(state_code, place_of_supply)
		FROM customers WHERE id = ?;
	`, in.CustomerID).
		Scan(&custName, &custGST, &custAddr, &custState); err != nil {
		if err == sql.ErrNoRows {
			return nil, apperrors.New(apperrors.CodeNotFound, "customer not found")
		}
		return nil, err
	}

	type preparedLine struct {
		invoiceID     int64
		invoiceItemID int64
		invoiceNumber string
		invoiceDate   string
		partCode      string
		desc          sql.NullString
		recQtyE4      int64
		rateE4        int64
		newPriceE4    int64
		diffE4        int64
		assP          int64
		gstType       string
		cgstBps       int64
		cgstP         int64
		sgstBps       int64
		sgstP         int64
		igstBps       int64
		igstP         int64
		totP          int64
	}
	var lines []preparedLine
	var totTaxP, totCGSTP, totSGSTP, totIGSTP, totValP int64

	for _, reqLine := range in.Items {
		var invID int64
		var invNo, invDate, partCode string
		var desc sql.NullString
		var origQtyE4, prevRecE4, rateE4, cgstBps, sgstBps, igstBps int64
		err := tx.QueryRowContext(ctx, `
			SELECT i.id, i.invoice_number, i.invoice_date, ii.part_code, ii.description,
			       ii.quantity_e4,
			       COALESCE((SELECT SUM(m.recovered_qty_e4) FROM customer_debit_note_invoice_map m WHERE m.invoice_item_id = ii.id AND m.status = 'Active'), 0),
			       ii.rate_pre_unit_e4, ii.cgst_bps, ii.sgst_bps, ii.igst_bps
			FROM invoice_items ii
			JOIN invoices i ON i.invoice_number = ii.invoice_number
			WHERE ii.id = ? AND i.customer_id = ?;
		`, reqLine.InvoiceItemID, in.CustomerID).Scan(
			&invID, &invNo, &invDate, &partCode, &desc,
			&origQtyE4, &prevRecE4, &rateE4, &cgstBps, &sgstBps, &igstBps,
		)
		if err != nil {
			return nil, apperrors.New(apperrors.CodeValidation, fmt.Sprintf("invoice item %d not found for customer", reqLine.InvoiceItemID))
		}
		remE4 := origQtyE4 - prevRecE4
		recQtyE4 := floatToE4(reqLine.RecoveredQty)
		if recQtyE4 <= 0 || recQtyE4 > remE4 {
			return nil, apperrors.New(apperrors.CodeConflict, fmt.Sprintf("invoice %s / %s exceeds remaining recoverable quantity", invNo, partCode))
		}
		newPriceE4 := floatToE4(reqLine.NewPrice)
		diffE4 := newPriceE4 - rateE4
		if diffE4 <= 0 {
			return nil, apperrors.New(apperrors.CodeValidation, fmt.Sprintf("invoice %s / %s new price must exceed billed rate", invNo, partCode))
		}

		assP := models.ComputeAssessablePaise(recQtyE4, diffE4)
		gstType := "CGST+SGST"
		if igstBps > 0 {
			gstType = "IGST"
		}
		cP := models.ComputeTaxPaise(assP, cgstBps)
		sP := models.ComputeTaxPaise(assP, sgstBps)
		iP := models.ComputeTaxPaise(assP, igstBps)
		lineTotP := assP + cP + sP + iP

		totTaxP += assP
		totCGSTP += cP
		totSGSTP += sP
		totIGSTP += iP
		totValP += lineTotP

		lines = append(lines, preparedLine{
			invoiceID: invID, invoiceItemID: reqLine.InvoiceItemID,
			invoiceNumber: invNo, invoiceDate: invDate, partCode: partCode, desc: desc,
			recQtyE4: recQtyE4, rateE4: rateE4, newPriceE4: newPriceE4, diffE4: diffE4,
			assP: assP, gstType: gstType,
			cgstBps: cgstBps, cgstP: cP, sgstBps: sgstBps, sgstP: sP, igstBps: igstBps, igstP: iP, totP: lineTotP,
		})
	}

	var revIDVal any
	if in.RevisionID != nil && *in.RevisionID > 0 {
		revIDVal = *in.RevisionID
	}
	caseRes, err := tx.ExecContext(ctx, `
		INSERT INTO customer_recovery_cases (
			case_no, customer_id, revision_id, period_from, period_to,
			total_taxable_paise, total_gst_paise, total_recoverable_paise, status
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, 'Open');
	`, caseNo, in.CustomerID, revIDVal, in.PeriodFrom, in.PeriodTo, totTaxP, totCGSTP+totSGSTP+totIGSTP, totValP)
	if err != nil {
		return nil, err
	}
	caseID, _ := caseRes.LastInsertId()

	var idemVal any
	if idemKey != "" {
		idemVal = idemKey
	}
	dnRes, err := tx.ExecContext(ctx, `
		INSERT INTO customer_debit_notes (
			debit_note_no, annexure_no, customer_id, revision_id, case_id,
			debit_note_date, period_from, period_to, reference, currency, exchange_rate_e4,
			remarks, idempotency_key, status,
			total_taxable_paise, total_cgst_paise, total_sgst_paise, total_igst_paise,
			total_value_paise, paid_amount_paise, outstanding_amount_paise,
			frozen_company_name, frozen_company_address, frozen_company_gstin, frozen_company_pan,
			frozen_customer_name, frozen_customer_gstin, frozen_customer_address, frozen_customer_state,
			created_by
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'Created', ?, ?, ?, ?, ?, 0, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);
	`, dnNo, annexNo, in.CustomerID, revIDVal, caseID,
		in.DebitNoteDate, in.PeriodFrom, in.PeriodTo, optStr(in.Reference), currency, exchE4,
		optStr(in.Remarks), idemVal,
		totTaxP, totCGSTP, totSGSTP, totIGSTP, totValP, totValP,
		compName, compAddr, compGST, compPAN,
		custName, custGST, custAddr, custState,
		actor.Username)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed creating customer debit note", err)
	}
	dnID, _ := dnRes.LastInsertId()

	for _, l := range lines {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO customer_debit_note_invoice_map (
				debit_note_id, invoice_id, invoice_item_id, invoice_number, invoice_date, part_code,
				frozen_part_description, recovered_qty_e4, rate_pre_unit_e4, new_price_e4, difference_e4,
				assessable_diff_paise, gst_type, cgst_bps, cgst_paise, sgst_bps, sgst_paise,
				igst_bps, igst_paise, total_diff_paise, status
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'Active');
		`, dnID, l.invoiceID, l.invoiceItemID, l.invoiceNumber, l.invoiceDate, l.partCode,
			l.desc, l.recQtyE4, l.rateE4, l.newPriceE4, l.diffE4,
			l.assP, l.gstType, l.cgstBps, l.cgstP, l.sgstBps, l.sgstP, l.igstBps, l.igstP, l.totP); err != nil {
			return nil, err
		}
	}

	if err := replaceJournalEntriesTx(ctx, tx, dnID, dnNo, totTaxP, totCGSTP, totSGSTP, totIGSTP, totValP); err != nil {
		return nil, err
	}
	_, _ = tx.ExecContext(ctx, `
		INSERT INTO customer_debit_note_events (debit_note_id, event_type, details, actor)
		VALUES (?, 'CREATED', ?, ?);
	`, dnID, fmt.Sprintf("Generated %s (%s) with %d line(s) totalling INR %.2f", dnNo, annexNo, len(lines), models.PaiseToRupees(totValP)), actor.Username)
	_, _ = tx.ExecContext(ctx, `
		INSERT INTO audit_log (actor_user_id, actor_username, user_action, table_name, record_id, new_value)
		VALUES (?, ?, 'GENERATE_CDN', 'customer_debit_notes', ?, ?);
	`, actor.UserID, actor.Username, dnNo, fmt.Sprintf("lines=%d total_paise=%d", len(lines), totValP))

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.GetDebitNoteDetails(ctx, dnID)
}

// ListDebitNotes lists persisted Customer Debit Notes.
func (s *Service) ListDebitNotes(ctx context.Context, customerID int64, status, search string) ([]models.CustomerDebitNoteRow, error) {
	if _, err := s.authSvc.RequireRole(); err != nil {
		return nil, err
	}
	h, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	return dnrepo.ListDebitNotes(ctx, h.DB, customerID, status, search)
}

// GetDebitNoteDetails returns header, active lines, timeline events, approvals, and journal entries.
func (s *Service) GetDebitNoteDetails(ctx context.Context, debitNoteID int64) (*models.CustomerDebitNoteDetails, error) {
	if _, err := s.authSvc.RequireRole(); err != nil {
		return nil, err
	}
	h, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	hdr, err := dnrepo.GetDebitNoteHeader(ctx, h.DB, debitNoteID)
	if err != nil {
		return nil, err
	}
	if hdr == nil {
		return nil, apperrors.New(apperrors.CodeNotFound, "customer debit note not found")
	}
	items, err := dnrepo.GetDebitNoteLines(ctx, h.DB, debitNoteID, false)
	if err != nil {
		return nil, err
	}
	events, err := dnrepo.GetDebitNoteEvents(ctx, h.DB, debitNoteID)
	if err != nil {
		return nil, err
	}
	approvals, err := dnrepo.GetDebitNoteApprovals(ctx, h.DB, debitNoteID)
	if err != nil {
		return nil, err
	}
	journals, err := dnrepo.GetDebitNoteJournalEntries(ctx, h.DB, debitNoteID)
	if err != nil {
		return nil, err
	}
	return &models.CustomerDebitNoteDetails{
		Header:         *hdr,
		Items:          items,
		Events:         events,
		Approvals:      approvals,
		JournalEntries: journals,
	}, nil
}

// UpdateDebitNoteLines removes excluded lines (marking their map rows Cancelled so qty is released),
// enforces non-empty line sets and editable status bounds, and recalculates totals/case/journals atomically.
func (s *Service) UpdateDebitNoteLines(ctx context.Context, debitNoteID int64, keepMapIDs []int64) (*models.CustomerDebitNoteDetails, error) {
	actor, err := s.authSvc.RequireRole(models.RoleAdmin, models.RoleAccountant)
	if err != nil {
		return nil, err
	}
	if len(keepMapIDs) == 0 {
		return nil, apperrors.New(apperrors.CodeValidation, "cannot remove all lines from a Customer Debit Note; cancel the Debit Note instead")
	}

	h, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	hdr, err := dnrepo.GetDebitNoteHeader(ctx, h.DB, debitNoteID)
	if err != nil {
		return nil, err
	}
	if hdr == nil {
		return nil, apperrors.New(apperrors.CodeNotFound, "customer debit note not found")
	}
	switch hdr.Status {
	case "Created", "Draft", "Verified", "Approved":
	default:
		return nil, apperrors.New(apperrors.CodeConflict, fmt.Sprintf("Debit Note in %s status cannot have lines modified", hdr.Status))
	}

	tx, err := h.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	// Verify all keepMapIDs belong to active rows on this Debit Note.
	keepSet := make(map[int64]bool, len(keepMapIDs))
	for _, id := range keepMapIDs {
		keepSet[id] = true
	}
	rows, err := tx.QueryContext(ctx, `
		SELECT id, assessable_diff_paise, cgst_paise, sgst_paise, igst_paise, total_diff_paise
		FROM customer_debit_note_invoice_map
		WHERE debit_note_id = ? AND status = 'Active';
	`, debitNoteID)
	if err != nil {
		return nil, err
	}
	type mapAmt struct {
		id, ass, cgst, sgst, igst, tot int64
	}
	activeRows := make(map[int64]mapAmt)
	for rows.Next() {
		var m mapAmt
		if err := rows.Scan(&m.id, &m.ass, &m.cgst, &m.sgst, &m.igst, &m.tot); err != nil {
			_ = rows.Close()
			return nil, err
		}
		activeRows[m.id] = m
	}
	_ = rows.Close()

	for id := range keepSet {
		if _, ok := activeRows[id]; !ok {
			return nil, apperrors.New(apperrors.CodeValidation, fmt.Sprintf("map line %d does not belong to active lines of Debit Note %d", id, debitNoteID))
		}
	}

	var totTaxP, totCGSTP, totSGSTP, totIGSTP, totValP int64
	removedCount := 0
	for id, m := range activeRows {
		if keepSet[id] {
			totTaxP += m.ass
			totCGSTP += m.cgst
			totSGSTP += m.sgst
			totIGSTP += m.igst
			totValP += m.tot
		} else {
			removedCount++
			if _, err := tx.ExecContext(ctx, `UPDATE customer_debit_note_invoice_map SET status = 'Cancelled' WHERE id = ?;`, id); err != nil {
				return nil, err
			}
		}
	}

	paidP := int64(math.Round(hdr.PaidAmount * 100.0))
	if totValP < paidP {
		return nil, apperrors.New(apperrors.CodeConflict, "revised Debit Note total cannot be less than already paid amount")
	}
	outstandingP := totValP - paidP

	if _, err := tx.ExecContext(ctx, `
		UPDATE customer_debit_notes
		SET total_taxable_paise = ?, total_cgst_paise = ?, total_sgst_paise = ?, total_igst_paise = ?,
		    total_value_paise = ?, outstanding_amount_paise = ?, updated_at = datetime('now')
		WHERE id = ?;
	`, totTaxP, totCGSTP, totSGSTP, totIGSTP, totValP, outstandingP, debitNoteID); err != nil {
		return nil, err
	}

	if hdr.CaseID != nil {
		_, _ = tx.ExecContext(ctx, `
			UPDATE customer_recovery_cases
			SET total_taxable_paise = ?, total_gst_paise = ?, total_recoverable_paise = ?
			WHERE id = ?;
		`, totTaxP, totCGSTP+totSGSTP+totIGSTP, totValP, *hdr.CaseID)
	}

	if err := replaceJournalEntriesTx(ctx, tx, debitNoteID, hdr.DebitNoteNo, totTaxP, totCGSTP, totSGSTP, totIGSTP, totValP); err != nil {
		return nil, err
	}
	_, _ = tx.ExecContext(ctx, `
		INSERT INTO customer_debit_note_events (debit_note_id, event_type, details, actor)
		VALUES (?, 'LINES_UPDATED', ?, ?);
	`, debitNoteID, fmt.Sprintf("Kept %d line(s), excluded %d line(s); new total INR %.2f", len(keepSet), removedCount, models.PaiseToRupees(totValP)), actor.Username)
	_, _ = tx.ExecContext(ctx, `
		INSERT INTO audit_log (actor_user_id, actor_username, user_action, table_name, record_id, old_value, new_value)
		VALUES (?, ?, 'UPDATE_CDN_LINES', 'customer_debit_notes', ?, ?, ?);
	`, actor.UserID, actor.Username, hdr.DebitNoteNo, fmt.Sprintf("%.2f", hdr.TotalValue), fmt.Sprintf("%.2f", models.PaiseToRupees(totValP)))

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.GetDebitNoteDetails(ctx, debitNoteID)
}

// UpdateDebitNoteStatus advances or returns a Customer Debit Note along the approval state machine.
func (s *Service) UpdateDebitNoteStatus(ctx context.Context, debitNoteID int64, targetStatus, comments string) (*models.CustomerDebitNoteDetails, error) {
	actor, err := s.authSvc.RequireRole(models.RoleAdmin, models.RoleAccountant)
	if err != nil {
		return nil, err
	}
	target := strings.TrimSpace(targetStatus)
	if target == "Approved" || target == "Posted" || target == "Locked" {
		if actor.Role != models.RoleAdmin {
			return nil, apperrors.New(apperrors.CodeForbidden, "only Admin can Approve, Post, or Lock a Customer Debit Note")
		}
	}

	h, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	hdr, err := dnrepo.GetDebitNoteHeader(ctx, h.DB, debitNoteID)
	if err != nil {
		return nil, err
	}
	if hdr == nil {
		return nil, apperrors.New(apperrors.CodeNotFound, "customer debit note not found")
	}

	allowed := map[string][]string{
		"Created":  {"Draft", "Verified"},
		"Draft":    {"Verified"},
		"Verified": {"Approved", "Draft"},
		"Approved": {"Posted", "Draft"},
		"Posted":   {"Locked"},
	}
	validNext := false
	for _, cand := range allowed[hdr.Status] {
		if cand == target {
			validNext = true
			break
		}
	}
	if !validNext {
		return nil, apperrors.New(apperrors.CodeConflict, fmt.Sprintf("cannot transition Debit Note from %s to %s", hdr.Status, target))
	}

	tx, err := h.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `
		UPDATE customer_debit_notes SET status = ?, updated_at = datetime('now') WHERE id = ?;
	`, target, debitNoteID); err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO customer_debit_note_approvals (debit_note_id, action, comments, actor)
		VALUES (?, ?, ?, ?);
	`, debitNoteID, target, emptyNull(comments), actor.Username); err != nil {
		return nil, err
	}
	_, _ = tx.ExecContext(ctx, `
		INSERT INTO customer_debit_note_events (debit_note_id, event_type, details, actor)
		VALUES (?, 'STATUS_CHANGED', ?, ?);
	`, debitNoteID, fmt.Sprintf("%s -> %s %s", hdr.Status, target, strings.TrimSpace(comments)), actor.Username)
	_, _ = tx.ExecContext(ctx, `
		INSERT INTO audit_log (actor_user_id, actor_username, user_action, table_name, record_id, old_value, new_value)
		VALUES (?, ?, 'CDN_STATUS', 'customer_debit_notes', ?, ?, ?);
	`, actor.UserID, actor.Username, hdr.DebitNoteNo, hdr.Status, target)

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.GetDebitNoteDetails(ctx, debitNoteID)
}

// CancelDebitNote cancels an unpaid, non-locked Debit Note and releases all mapped invoice quantities.
func (s *Service) CancelDebitNote(ctx context.Context, debitNoteID int64, reason string) (*models.CustomerDebitNoteDetails, error) {
	actor, err := s.authSvc.RequireRole(models.RoleAdmin, models.RoleAccountant)
	if err != nil {
		return nil, err
	}
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return nil, apperrors.New(apperrors.CodeValidation, "cancellation reason is required")
	}

	h, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	hdr, err := dnrepo.GetDebitNoteHeader(ctx, h.DB, debitNoteID)
	if err != nil {
		return nil, err
	}
	if hdr == nil {
		return nil, apperrors.New(apperrors.CodeNotFound, "customer debit note not found")
	}
	if hdr.Status == "Locked" || hdr.Status == "Cancelled" {
		return nil, apperrors.New(apperrors.CodeConflict, fmt.Sprintf("Debit Note in %s status cannot be cancelled", hdr.Status))
	}
	if hdr.PaidAmount > 0 {
		return nil, apperrors.New(apperrors.CodeConflict, "cannot cancel a Debit Note with recorded payments")
	}

	tx, err := h.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `
		UPDATE customer_debit_notes
		SET status = 'Cancelled', outstanding_amount_paise = 0, updated_at = datetime('now')
		WHERE id = ?;
	`, debitNoteID); err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE customer_debit_note_invoice_map SET status = 'Cancelled' WHERE debit_note_id = ?;
	`, debitNoteID); err != nil {
		return nil, err
	}
	if hdr.CaseID != nil {
		_, _ = tx.ExecContext(ctx, `UPDATE customer_recovery_cases SET status = 'Cancelled' WHERE id = ?;`, *hdr.CaseID)
	}
	_, _ = tx.ExecContext(ctx, `
		INSERT INTO customer_debit_note_events (debit_note_id, event_type, details, actor)
		VALUES (?, 'CANCELLED', ?, ?);
	`, debitNoteID, reason, actor.Username)
	_, _ = tx.ExecContext(ctx, `
		INSERT INTO audit_log (actor_user_id, actor_username, user_action, table_name, record_id, old_value, new_value)
		VALUES (?, ?, 'CANCEL_CDN', 'customer_debit_notes', ?, ?, 'Cancelled');
	`, actor.UserID, actor.Username, hdr.DebitNoteNo, hdr.Status)

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.GetDebitNoteDetails(ctx, debitNoteID)
}

// RecordPayment records a collection against a Customer Debit Note and guards against overpayments.
func (s *Service) RecordPayment(ctx context.Context, debitNoteID int64, amount float64, reference string) (*models.CustomerDebitNoteDetails, error) {
	actor, err := s.authSvc.RequireRole(models.RoleAdmin, models.RoleAccountant)
	if err != nil {
		return nil, err
	}
	amtP := int64(math.Round(amount * 100.0))
	if amtP <= 0 {
		return nil, apperrors.New(apperrors.CodeValidation, "payment amount must be positive")
	}

	h, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	hdr, err := dnrepo.GetDebitNoteHeader(ctx, h.DB, debitNoteID)
	if err != nil {
		return nil, err
	}
	if hdr == nil {
		return nil, apperrors.New(apperrors.CodeNotFound, "customer debit note not found")
	}
	if hdr.Status == "Cancelled" {
		return nil, apperrors.New(apperrors.CodeConflict, "cannot record payment on a Cancelled Debit Note")
	}
	outP := int64(math.Round(hdr.OutstandingAmount * 100.0))
	if amtP > outP {
		return nil, apperrors.New(apperrors.CodeValidation, fmt.Sprintf("payment (%.2f) exceeds outstanding balance (%.2f)", amount, hdr.OutstandingAmount))
	}

	tx, err := h.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `
		UPDATE customer_debit_notes
		SET paid_amount_paise = paid_amount_paise + ?,
		    outstanding_amount_paise = outstanding_amount_paise - ?,
		    updated_at = datetime('now')
		WHERE id = ?;
	`, amtP, amtP, debitNoteID); err != nil {
		return nil, err
	}

	narr := fmt.Sprintf("Receipt against %s (%s)", hdr.DebitNoteNo, strings.TrimSpace(reference))
	_, _ = tx.ExecContext(ctx, `
		INSERT INTO customer_debit_note_journal_entries (debit_note_id, account_code, account_name, debit_paise, credit_paise, narration)
		VALUES (?, '1010', 'Bank / Cash Collection', ?, 0, ?),
		       (?, '1200', 'Accounts Receivable — Customer', 0, ?, ?);
	`, debitNoteID, amtP, narr, debitNoteID, amtP, narr)
	_, _ = tx.ExecContext(ctx, `
		INSERT INTO customer_debit_note_events (debit_note_id, event_type, details, actor)
		VALUES (?, 'PAYMENT_RECORDED', ?, ?);
	`, debitNoteID, fmt.Sprintf("Collected INR %.2f (Ref: %s)", amount, strings.TrimSpace(reference)), actor.Username)

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.GetDebitNoteDetails(ctx, debitNoteID)
}

// GetReports returns structured CUSTOMER_WISE, PART_WISE, or REGISTER analytical rows.
func (s *Service) GetReports(ctx context.Context, reportType string, customerID int64, fromDate, toDate string) ([]models.CustomerDebitNoteReportRow, error) {
	if _, err := s.authSvc.RequireRole(); err != nil {
		return nil, err
	}
	h, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	return dnrepo.QueryReports(ctx, h.DB, reportType, customerID, fromDate, toDate)
}

func replaceJournalEntriesTx(ctx context.Context, tx *sql.Tx, dnID int64, dnNo string, taxP, cgstP, sgstP, igstP, totP int64) error {
	if _, err := tx.ExecContext(ctx, `
		DELETE FROM customer_debit_note_journal_entries
		WHERE debit_note_id = ? AND account_code != '1010' AND narration NOT LIKE 'Receipt against %';
	`, dnID); err != nil {
		return err
	}
	narr := "Retrospective price recovery " + dnNo
	type entry struct {
		code, name string
		dr, cr     int64
	}
	entries := []entry{
		{code: "1200", name: "Accounts Receivable — Customer", dr: totP},
		{code: "4100", name: "Sales Price Revision Recovery", cr: taxP},
	}
	if cgstP > 0 {
		entries = append(entries, entry{code: "2201", name: "Output CGST Payable", cr: cgstP})
	}
	if sgstP > 0 {
		entries = append(entries, entry{code: "2202", name: "Output SGST Payable", cr: sgstP})
	}
	if igstP > 0 {
		entries = append(entries, entry{code: "2203", name: "Output IGST Payable", cr: igstP})
	}
	for _, e := range entries {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO customer_debit_note_journal_entries (debit_note_id, account_code, account_name, debit_paise, credit_paise, narration)
			VALUES (?, ?, ?, ?, ?, ?);
		`, dnID, e.code, e.name, e.dr, e.cr, narr); err != nil {
			return err
		}
	}
	return nil
}

func floatToE4(v float64) int64 {
	return int64(math.Round(v * 10000.0))
}

func cellAt(row []string, idx int) string {
	if idx < 0 || idx >= len(row) {
		return ""
	}
	return row[idx]
}

func optStr(p *string) any {
	if p == nil || strings.TrimSpace(*p) == "" {
		return nil
	}
	return strings.TrimSpace(*p)
}

func emptyNull(s string) any {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return strings.TrimSpace(s)
}

func writeAtomicFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
