package customers

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"salesmonitor/backend/internal/auth"
	"salesmonitor/backend/internal/config"
	"salesmonitor/backend/internal/database/connection"
	apperrors "salesmonitor/backend/internal/domain/errors"
	"salesmonitor/backend/internal/domain/models"
	"salesmonitor/backend/internal/domain/validation"
	"salesmonitor/backend/internal/platform/spreadsheet"
	custrepo "salesmonitor/backend/internal/repositories/customers"

	"github.com/google/uuid"
	"github.com/xuri/excelize/v2"
)

// Service orchestrates Customer Master CRUD, categories, and non-destructive Excel/CSV imports.
type Service struct {
	dbMgr   *connection.Manager
	authSvc *auth.Service
}

// NewService constructs the Customer Master service.
func NewService(dbMgr *connection.Manager, authSvc *auth.Service) *Service {
	return &Service{dbMgr: dbMgr, authSvc: authSvc}
}

func (s *Service) ListCustomers(ctx context.Context) ([]models.CustomerMasterRow, error) {
	if _, err := s.authSvc.RequireRole(); err != nil {
		return nil, err
	}
	handle, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	return custrepo.List(ctx, handle.DB)
}

func (s *Service) ListCategories(ctx context.Context) ([]models.CustomerCategory, error) {
	if _, err := s.authSvc.RequireRole(); err != nil {
		return nil, err
	}
	handle, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	return custrepo.ListCategories(ctx, handle.DB)
}

func (s *Service) CreateCategory(ctx context.Context, name string) (*models.CustomerCategory, error) {
	if _, err := s.authSvc.RequireRole(models.RoleAdmin, models.RoleAccountant); err != nil {
		return nil, err
	}
	if strings.TrimSpace(name) == "" {
		return nil, apperrors.New(apperrors.CodeValidation, "category name is required")
	}
	handle, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	return custrepo.CreateCategory(ctx, handle.DB, name)
}

func (s *Service) DeleteCategory(ctx context.Context, id int64) error {
	if _, err := s.authSvc.RequireRole(models.RoleAdmin); err != nil {
		return err
	}
	handle, err := s.dbMgr.Active()
	if err != nil {
		return err
	}
	return custrepo.DeleteCategory(ctx, handle.DB, id)
}

func (s *Service) CreateCustomer(ctx context.Context, p models.CustomerMasterPayload) (*models.CustomerMasterRow, error) {
	actor, err := s.authSvc.RequireRole(models.RoleAdmin, models.RoleAccountant)
	if err != nil {
		return nil, err
	}
	if err := validateCustomerPayload(&p); err != nil {
		return nil, err
	}
	handle, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}

	tx, err := handle.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed starting tx", err)
	}
	defer func() { _ = tx.Rollback() }()

	catID, err := custrepo.ResolveCategoryIDTx(ctx, tx, p.CategoryName, true)
	if err != nil {
		return nil, err
	}
	id, err := custrepo.CreateTx(ctx, tx, p, catID)
	if err != nil {
		return nil, err
	}
	_, _ = tx.ExecContext(ctx, `
		INSERT INTO audit_log (actor_user_id, actor_username, user_action, table_name, record_id, new_value)
		VALUES (?, ?, 'CUSTOMER_CREATED', 'customers', ?, ?);
	`, actor.UserID, actor.Username, fmt.Sprintf("%d", id), p.CustomerCode)

	if err := tx.Commit(); err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed committing customer create", err)
	}
	return custrepo.GetByCode(ctx, handle.DB, p.CustomerCode)
}

func (s *Service) UpdateCustomer(ctx context.Context, p models.CustomerMasterPayload) (*models.CustomerMasterRow, error) {
	actor, err := s.authSvc.RequireRole(models.RoleAdmin, models.RoleAccountant)
	if err != nil {
		return nil, err
	}
	if p.ID == nil || *p.ID <= 0 {
		return nil, apperrors.New(apperrors.CodeValidation, "customer id is required for update")
	}
	if err := validateCustomerPayload(&p); err != nil {
		return nil, err
	}
	handle, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}

	tx, err := handle.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed starting tx", err)
	}
	defer func() { _ = tx.Rollback() }()

	catID, err := custrepo.ResolveCategoryIDTx(ctx, tx, p.CategoryName, true)
	if err != nil {
		return nil, err
	}
	if err := custrepo.UpdateTx(ctx, tx, *p.ID, p, catID); err != nil {
		return nil, err
	}
	_, _ = tx.ExecContext(ctx, `
		INSERT INTO audit_log (actor_user_id, actor_username, user_action, table_name, record_id, new_value)
		VALUES (?, ?, 'CUSTOMER_UPDATED', 'customers', ?, ?);
	`, actor.UserID, actor.Username, fmt.Sprintf("%d", *p.ID), p.CustomerCode+" ("+p.Status+")")

	if err := tx.Commit(); err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed committing customer update", err)
	}
	return custrepo.GetByCode(ctx, handle.DB, p.CustomerCode)
}

// ExportTemplate writes a fixed-column Customer Master .xlsx template.
func (s *Service) ExportTemplate(outputPath string) error {
	if _, err := s.authSvc.RequireRole(models.RoleAdmin, models.RoleAccountant, models.RoleAuditor); err != nil {
		return err
	}
	f := excelize.NewFile()
	defer func() { _ = f.Close() }()
	sheet := f.GetSheetName(0)
	_ = f.SetSheetName(sheet, "Customer Master")

	headers := []string{
		"Customer Code", "Report Name", "Tally Name", "Legal Name", "GSTIN",
		"Address Line 1", "Address Line 2", "Location", "Pincode", "State Code",
		"Place of Supply", "Phone", "Email", "Category", "Remarks", "Status",
	}
	for idx, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(idx+1, 1)
		_ = f.SetCellValue("Customer Master", cell, h)
	}
	sample := []string{
		"CUS000001", "ACME MOTORS PVT LTD", "ACME MOTORS PVT LTD", "ACME MOTORS PRIVATE LIMITED", "33AAACH2364M1ZM",
		"Plot 12 Industrial Estate", "Phase II", "Chennai", "600058", "33",
		"33", "+91-44-28000000", "accounts@acme.example", "OEM", "Sample row", "Approved",
	}
	for idx, v := range sample {
		cell, _ := excelize.CoordinatesToCellName(idx+1, 2)
		_ = f.SetCellValue("Customer Master", cell, v)
	}
	if err := f.SaveAs(filepath.Clean(outputPath)); err != nil {
		return apperrors.Wrap(apperrors.CodeInternal, "failed writing customer master template", err)
	}
	return nil
}

// PreviewImport parses and validates a Customer Master Excel/CSV file without modifying DB rows.
func (s *Service) PreviewImport(ctx context.Context, filePath string) (*models.CustomerImportPreview, error) {
	if _, err := s.authSvc.RequireRole(models.RoleAdmin, models.RoleAccountant); err != nil {
		return nil, err
	}
	handle, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}

	parsed, hash, err := parseCustomerSheet(filePath)
	if err != nil {
		return nil, err
	}

	var dupCount int
	_ = handle.DB.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM import_batches
		WHERE file_hash = ? AND source_type = 'customer_master' AND status = 'Committed';
	`, hash).Scan(&dupCount)

	preview := &models.CustomerImportPreview{
		FileName:    filepath.Base(filePath),
		FileHash:    hash,
		IsDuplicate: dupCount > 0,
		RowCount:    len(parsed.rows),
		Errors:      parsed.errors,
		Warnings:    parsed.warnings,
	}

	for _, r := range parsed.rows {
		existing, _ := custrepo.GetByCode(ctx, handle.DB, r.CustomerCode)
		if existing == nil {
			preview.ToInsert++
		} else {
			preview.ToUpdate++
		}
	}
	return preview, nil
}

// CommitImport atomically inserts new customers and performs non-destructive partial updates on existing codes.
func (s *Service) CommitImport(ctx context.Context, filePath string) (*models.CustomerImportResult, error) {
	actor, err := s.authSvc.RequireRole(models.RoleAdmin, models.RoleAccountant)
	if err != nil {
		return nil, err
	}
	handle, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}

	parsed, hash, err := parseCustomerSheet(filePath)
	if err != nil {
		return nil, err
	}
	if len(parsed.errors) > 0 && len(parsed.rows) == 0 {
		return nil, apperrors.New(apperrors.CodeValidation, parsed.errors[0].Message)
	}

	tx, err := handle.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed beginning customer import tx", err)
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.ExecContext(ctx, `
		INSERT INTO import_batches (
			batch_uuid, source_type, file_name, file_hash, import_mode,
			row_count, error_count, status, imported_by
		) VALUES (?, 'customer_master', ?, ?, 'Append', ?, ?, 'Committed', ?);
	`, uuid.NewString(), filepath.Base(filePath), hash, len(parsed.rows), len(parsed.errors), actor.Username)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed recording import batch", err)
	}
	batchID, _ := res.LastInsertId()

	var inserted, updated int
	skipped := len(parsed.errors)

	for _, r := range parsed.rows {
		var existingID int64
		var curReport, curStatus string
		var curTally, curLegal, curGSTIN, curA1, curA2, curLoc, curPin, curSC, curPOS, curPhone, curEmail, curRem sql.NullString
		var curCatID sql.NullInt64

		err := tx.QueryRowContext(ctx, `
			SELECT id, report_name, tally_customer_name, legal_name, gstin, address1, address2,
			       location, pincode, state_code, place_of_supply, phone, email, category_id, remarks, status
			FROM customers WHERE UPPER(customer_code) = UPPER(?);
		`, r.CustomerCode).Scan(
			&existingID, &curReport, &curTally, &curLegal, &curGSTIN, &curA1, &curA2,
			&curLoc, &curPin, &curSC, &curPOS, &curPhone, &curEmail, &curCatID, &curRem, &curStatus,
		)

		catID, catErr := custrepo.ResolveCategoryIDTx(ctx, tx, r.CategoryName, true)
		if catErr != nil {
			return nil, catErr
		}

		if err == sql.ErrNoRows {
			if _, crErr := custrepo.CreateTx(ctx, tx, r, catID); crErr != nil {
				return nil, crErr
			}
			inserted++
			continue
		}
		if err != nil {
			return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed querying customer during import", err)
		}

		// Non-destructive partial update: blank spreadsheet cells preserve existing DB values.
		pick := func(incoming *string, cur sql.NullString) *string {
			if incoming != nil && strings.TrimSpace(*incoming) != "" {
				return incoming
			}
			if cur.Valid && strings.TrimSpace(cur.String) != "" {
				v := cur.String
				return &v
			}
			return nil
		}

		merged := models.CustomerMasterPayload{
			ID:            &existingID,
			CustomerCode:  r.CustomerCode,
			ReportName:    nonEmptyOr(r.ReportName, curReport),
			TallyName:     pick(r.TallyName, curTally),
			LegalName:     pick(r.LegalName, curLegal),
			GSTIN:         pick(r.GSTIN, curGSTIN),
			Address1:      pick(r.Address1, curA1),
			Address2:      pick(r.Address2, curA2),
			Location:      pick(r.Location, curLoc),
			Pincode:       pick(r.Pincode, curPin),
			StateCode:     pick(r.StateCode, curSC),
			PlaceOfSupply: pick(r.PlaceOfSupply, curPOS),
			Phone:         pick(r.Phone, curPhone),
			Email:         pick(r.Email, curEmail),
			Remarks:       pick(r.Remarks, curRem),
			Status:        nonEmptyOr(r.Status, curStatus),
		}
		finalCat := catID
		if finalCat == nil && curCatID.Valid {
			v := curCatID.Int64
			finalCat = &v
		}

		if upErr := custrepo.UpdateTx(ctx, tx, existingID, merged, finalCat); upErr != nil {
			return nil, upErr
		}
		updated++
	}

	_, _ = tx.ExecContext(ctx, `UPDATE import_batches SET inserted_count = ?, updated_count = ? WHERE id = ?;`, inserted, updated, batchID)
	for _, iss := range parsed.errors {
		_, _ = tx.ExecContext(ctx, `
			INSERT INTO validation_exceptions (batch_id, row_number, severity, field_name, message)
			VALUES (?, ?, 'Error', ?, ?);
		`, batchID, iss.RowNumber, iss.Field, iss.Message)
	}
	for _, iss := range parsed.warnings {
		_, _ = tx.ExecContext(ctx, `
			INSERT INTO validation_exceptions (batch_id, row_number, severity, field_name, message)
			VALUES (?, ?, 'Warning', ?, ?);
		`, batchID, iss.RowNumber, iss.Field, iss.Message)
	}

	if err := tx.Commit(); err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed committing customer import", err)
	}
	return &models.CustomerImportResult{
		BatchID:  batchID,
		Inserted: inserted,
		Updated:  updated,
		Skipped:  skipped,
	}, nil
}

type parsedCustomerSheet struct {
	rows     []models.CustomerMasterPayload
	errors   []models.CustomerImportIssue
	warnings []models.CustomerImportIssue
}

func parseCustomerSheet(filePath string) (*parsedCustomerSheet, string, error) {
	clean := filepath.Clean(filePath)
	info, err := os.Stat(clean)
	if err != nil {
		return nil, "", apperrors.Wrap(apperrors.CodeNotFound, "customer import file not found", err)
	}
	if info.Size() > config.MaxUploadSizeBytes {
		return nil, "", apperrors.New(apperrors.CodeValidation, "file exceeds 50 MB size limit")
	}

	rawBytes, err := os.ReadFile(clean)
	if err != nil {
		return nil, "", apperrors.Wrap(apperrors.CodeInternal, "failed hashing file", err)
	}
	sum := sha256.Sum256(rawBytes)
	hash := hex.EncodeToString(sum[:])

	allRows, err := spreadsheet.ReadRows(clean)
	if err != nil {
		return nil, "", err
	}
	if len(allRows) < 2 {
		return nil, "", apperrors.New(apperrors.CodeValidation, "spreadsheet must contain a header row and at least one data row")
	}

	colIdx := map[string]int{}
	for idx, h := range allRows[0] {
		key := strings.ToLower(strings.TrimSpace(h))
		colIdx[key] = idx
	}

	get := func(row []string, aliases ...string) *string {
		for _, a := range aliases {
			if i, ok := colIdx[a]; ok && i < len(row) {
				v := strings.TrimSpace(row[i])
				if v != "" {
					return &v
				}
			}
		}
		return nil
	}

	out := &parsedCustomerSheet{}
	for rNum := 1; rNum < len(allRows); rNum++ {
		row := allRows[rNum]
		codePtr := get(row, "customer code", "customer_code", "code")
		namePtr := get(row, "report name", "report_name", "customer name", "customer_name", "name")
		if codePtr == nil && namePtr == nil {
			continue // blank trailing row
		}
		if codePtr == nil {
			out.errors = append(out.errors, models.CustomerImportIssue{RowNumber: rNum + 1, Field: "customer_code", Message: "missing customer_code"})
			continue
		}
		if namePtr == nil {
			out.errors = append(out.errors, models.CustomerImportIssue{RowNumber: rNum + 1, Field: "report_name", Message: "missing report_name"})
			continue
		}

		status := "Approved"
		if stPtr := get(row, "status"); stPtr != nil && strings.EqualFold(*stPtr, "Pending_Review") {
			status = "Pending_Review"
		}

		gstin := get(row, "gstin", "gstin registration")
		if gstin != nil {
			u := strings.ToUpper(*gstin)
			gstin = &u
			if err := validation.ValidateGSTIN(u); err != nil {
				out.warnings = append(out.warnings, models.CustomerImportIssue{RowNumber: rNum + 1, Field: "gstin", Message: err.Error()})
			}
		}

		out.rows = append(out.rows, models.CustomerMasterPayload{
			CustomerCode:  strings.ToUpper(*codePtr),
			ReportName:    *namePtr,
			TallyName:     get(row, "tally name", "tally_name", "tally ledger name"),
			LegalName:     get(row, "legal name", "legal_name", "legal business name"),
			GSTIN:         gstin,
			Address1:      get(row, "address line 1", "address1", "address"),
			Address2:      get(row, "address line 2", "address2"),
			Location:      get(row, "location", "city"),
			Pincode:       get(row, "pincode", "pin"),
			StateCode:     get(row, "state code", "state_code"),
			PlaceOfSupply: get(row, "place of supply", "place_of_supply", "pos"),
			Phone:         get(row, "phone", "telephone"),
			Email:         get(row, "email"),
			CategoryName:  get(row, "category", "category_name"),
			Remarks:       get(row, "remarks"),
			Status:        status,
		})
	}
	return out, hash, nil
}

func validateCustomerPayload(p *models.CustomerMasterPayload) error {
	p.CustomerCode = strings.TrimSpace(p.CustomerCode)
	p.ReportName = strings.TrimSpace(p.ReportName)
	if p.CustomerCode == "" {
		return apperrors.New(apperrors.CodeValidation, "customer code is required")
	}
	if p.ReportName == "" {
		return apperrors.New(apperrors.CodeValidation, "report name is required")
	}
	if p.Status != "Approved" && p.Status != "Pending_Review" {
		p.Status = "Approved"
	}
	if p.GSTIN != nil && strings.TrimSpace(*p.GSTIN) != "" {
		u := strings.ToUpper(strings.TrimSpace(*p.GSTIN))
		p.GSTIN = &u
		if err := validation.ValidateGSTIN(u); err != nil {
			return err
		}
	}
	if p.Pincode != nil && strings.TrimSpace(*p.Pincode) != "" {
		if err := validation.ValidatePincode(*p.Pincode); err != nil {
			return err
		}
	}
	if p.StateCode != nil && strings.TrimSpace(*p.StateCode) != "" {
		if err := validation.ValidateStateCode(*p.StateCode); err != nil {
			return err
		}
	}
	if p.Email != nil && strings.TrimSpace(*p.Email) != "" {
		if err := validation.ValidateEmail(*p.Email); err != nil {
			return err
		}
	}
	return nil
}

func nonEmptyOr(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return a
	}
	return b
}
