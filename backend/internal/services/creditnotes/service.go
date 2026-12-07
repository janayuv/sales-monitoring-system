package creditnotes

import (
	"context"
	"database/sql"
	"encoding/json"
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
	cnrepo "salesmonitor/backend/internal/repositories/creditnotes"

	"github.com/xuri/excelize/v2"
)

// Service orchestrates Credit Note generation, frozen snapshots, controlled edits,
// workflow transitions, soft-delete/restore, print tracking, and E-Invoice JSON export.
type Service struct {
	dbMgr   *connection.Manager
	authSvc *auth.Service
}

// NewService constructs the Credit Note service.
func NewService(dbMgr *connection.Manager, authSvc *auth.Service) *Service {
	return &Service{dbMgr: dbMgr, authSvc: authSvc}
}

func (s *Service) ListCreditNotes(ctx context.Context, includeDeleted bool) ([]models.CreditNoteListRow, error) {
	if _, err := s.authSvc.RequireRole(); err != nil {
		return nil, err
	}
	handle, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	return cnrepo.List(ctx, handle.DB, includeDeleted)
}

func (s *Service) GetDetails(ctx context.Context, cnNo string) (*models.CreditNoteDetails, error) {
	sess, err := s.authSvc.RequireRole()
	if err != nil {
		return nil, err
	}
	handle, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	hdr, err := cnrepo.LoadHeader(ctx, handle.DB, cnNo)
	if err != nil {
		return nil, err
	}
	if hdr == nil {
		return nil, apperrors.New(apperrors.CodeNotFound, "credit note not found: "+cnNo)
	}
	items, summary, err := cnrepo.LoadItemsAndSummary(ctx, handle.DB, hdr.CreditNoteNumber)
	if err != nil {
		return nil, err
	}
	caps := computeCapabilities(hdr, sess.Role)
	return &models.CreditNoteDetails{
		Header:       *hdr,
		Items:        items,
		TaxSummary:   summary,
		Capabilities: caps,
	}, nil
}

// GenerateCreditNote creates a frozen Credit Note from a Cancelled invoice inside a single transaction.
func (s *Service) GenerateCreditNote(ctx context.Context, invoiceNumber, cnDate string, remarks, reason *string) (*models.CreditNoteDetails, error) {
	actor, err := s.authSvc.RequireRole(models.RoleAdmin, models.RoleAccountant)
	if err != nil {
		return nil, err
	}
	if err := validation.ValidateDateYYYYMMDD(cnDate); err != nil {
		return nil, err
	}
	handle, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}

	invNo := strings.TrimSpace(invoiceNumber)
	tx, err := handle.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var custID int64
	var pos sql.NullString
	var invStatus string
	err = tx.QueryRowContext(ctx, `
		SELECT customer_id, place_of_supply, status FROM invoices WHERE invoice_number = ?;
	`, invNo).Scan(&custID, &pos, &invStatus)
	if err == sql.ErrNoRows {
		return nil, apperrors.New(apperrors.CodeNotFound, "invoice not found: "+invNo)
	}
	if err != nil {
		return nil, err
	}
	if invStatus != "Cancelled" {
		return nil, apperrors.New(apperrors.CodeValidation, fmt.Sprintf("Credit Note can only be generated for Cancelled invoices (current status: %s)", invStatus))
	}

	var activeCN int
	_ = tx.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM credit_notes WHERE invoice_number = ? AND is_deleted = 0;
	`, invNo).Scan(&activeCN)
	if activeCN > 0 {
		return nil, apperrors.New(apperrors.CodeConflict, "an active Credit Note already exists for invoice "+invNo)
	}

	cnNo := "CN-" + invNo
	if err := validation.ValidateCreditNoteNumber(cnNo); err != nil {
		return nil, err
	}

	// Snapshot customer fields
	var cName, cAddr, cGST, cState, cPin sql.NullString
	_ = tx.QueryRowContext(ctx, `
		SELECT report_name,
		       TRIM(COALESCE(address1, '') || ' ' || COALESCE(address2, '') || ' ' || COALESCE(location, '')),
		       gstin, state_code, pincode
		FROM customers WHERE id = ?;
	`, custID).Scan(&cName, &cAddr, &cGST, &cState, &cPin)
	var cPAN *string
	if cGST.Valid && len(strings.TrimSpace(cGST.String)) >= 12 {
		p := strings.TrimSpace(cGST.String)[2:12]
		cPAN = &p
	}

	// Snapshot company profile fields
	var compName, compGST, compAddr, compPAN sql.NullString
	_ = tx.QueryRowContext(ctx, `
		SELECT company_name, gstin,
		       TRIM(COALESCE(address1, '') || ' ' || COALESCE(address2, '') || ' ' || COALESCE(location, '')),
		       pan
		FROM company_profile WHERE id = 1;
	`).Scan(&compName, &compGST, &compAddr, &compPAN)

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO credit_notes (
			credit_note_number, invoice_number, customer_id, credit_note_date, status,
			reason, remarks, revision_no, snapshot_version, is_deleted, print_count,
			frozen_company_name, frozen_company_address, frozen_company_gstin, frozen_company_pan,
			frozen_customer_name, frozen_customer_address, frozen_customer_gstin, frozen_customer_pan,
			frozen_customer_state, frozen_customer_pincode, frozen_place_of_supply, frozen_currency,
			created_by
		) VALUES (?, ?, ?, ?, 'Draft', ?, ?, 1, 1, 0, 0, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'INR', ?);
	`, cnNo, invNo, custID, cnDate, reason, remarks,
		nullStrVal(compName), nullStrVal(compAddr), nullStrVal(compGST), nullStrVal(compPAN),
		nullStrVal(cName), nullStrVal(cAddr), nullStrVal(cGST), cPAN,
		nullStrVal(cState), nullStrVal(cPin), nullStrVal(pos), actor.Username,
	); err != nil {
		return nil, apperrors.Wrap(apperrors.CodeConflict, "failed inserting credit note header", err)
	}

	// Copy invoice_items into credit_note_items using integer paise precision
	rows, err := tx.QueryContext(ctx, `
		SELECT id, part_code, uom_code, quantity_e4, rate_pre_unit_e4,
		       cgst_bps, sgst_bps, igst_bps
		FROM invoice_items
		WHERE invoice_number = ?
		ORDER BY id ASC;
	`, invNo)
	if err != nil {
		return nil, err
	}

	type lineSrc struct {
		id     int64
		part   string
		uom    string
		qtyE4  int64
		rateE4 int64
		cBps   int64
		sBps   int64
		iBps   int64
	}
	var srcLines []lineSrc
	for rows.Next() {
		var l lineSrc
		if err := rows.Scan(&l.id, &l.part, &l.uom, &l.qtyE4, &l.rateE4, &l.cBps, &l.sBps, &l.iBps); err != nil {
			_ = rows.Close()
			return nil, err
		}
		srcLines = append(srcLines, l)
	}
	_ = rows.Close()
	if len(srcLines) == 0 {
		return nil, apperrors.New(apperrors.CodeValidation, "cannot generate credit note: invoice has no items")
	}

	for _, l := range srcLines {
		// Convert 1e-4 unit rate to integer paise (1e-2 INR) cleanly via half-up rounding
		ratePaise := models.HalfUpDiv(l.rateE4, 100)
		assPaise := models.HalfUpDiv(l.qtyE4*ratePaise, 10000)
		cPaise := models.ComputeTaxPaise(assPaise, l.cBps)
		sPaise := models.ComputeTaxPaise(assPaise, l.sBps)
		iPaise := models.ComputeTaxPaise(assPaise, l.iBps)
		totPaise := assPaise + cPaise + sPaise + iPaise

		if _, err := tx.ExecContext(ctx, `
			INSERT INTO credit_note_items (
				credit_note_number, invoice_item_id, part_code, frozen_unit_of_measure,
				quantity_e4, rate_pre_unit_paise, assessable_paise,
				cgst_bps, cgst_paise, sgst_bps, sgst_paise, igst_bps, igst_paise, total_paise,
				original_quantity_e4, original_rate_paise
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);
		`, cnNo, l.id, l.part, l.uom, l.qtyE4, ratePaise, assPaise,
			l.cBps, cPaise, l.sBps, sPaise, l.iBps, iPaise, totPaise,
			l.qtyE4, ratePaise); err != nil {
			return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed inserting credit note line item", err)
		}
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE invoices SET status = 'Credit Note Generated', version = version + 1, updated_at = datetime('now')
		WHERE invoice_number = ?;
	`, invNo); err != nil {
		return nil, err
	}

	_, _ = tx.ExecContext(ctx, `
		INSERT INTO audit_log (actor_user_id, actor_username, user_action, table_name, record_id, new_value)
		VALUES (?, ?, 'CREDIT_NOTE_GENERATED', 'credit_notes', ?, ?);
	`, actor.UserID, actor.Username, cnNo, "From invoice "+invNo)

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.GetDetails(ctx, cnNo)
}

// UpdateRecord performs controlled editing of a Draft/Review Credit Note with optimistic lock,
// optional rename, and strict paise-level invoice bounds validation (fixing legacy BUG-08).
func (s *Service) UpdateRecord(ctx context.Context, p models.CreditNoteUpdatePayload) (*models.CreditNoteDetails, error) {
	actor, err := s.authSvc.RequireRole(models.RoleAdmin, models.RoleAccountant)
	if err != nil {
		return nil, err
	}
	if err := validation.ValidateCreditNoteNumber(p.CreditNoteNumber); err != nil {
		return nil, err
	}
	targetNo := p.CreditNoteNumber
	if p.NewCreditNoteNumber != nil && strings.TrimSpace(*p.NewCreditNoteNumber) != "" {
		targetNo = strings.TrimSpace(*p.NewCreditNoteNumber)
		if err := validation.ValidateCreditNoteNumber(targetNo); err != nil {
			return nil, err
		}
	}
	if err := validation.ValidateDateYYYYMMDD(p.CreditNoteDate); err != nil {
		return nil, err
	}
	if p.Reason == nil || strings.TrimSpace(*p.Reason) == "" {
		return nil, apperrors.New(apperrors.CodeValidation, "reason for credit note is required")
	}
	if len(*p.Reason) > 500 {
		return nil, apperrors.New(apperrors.CodeValidation, "reason must be 500 characters or less")
	}
	if p.Remarks != nil && len(*p.Remarks) > 1000 {
		return nil, apperrors.New(apperrors.CodeValidation, "remarks must be 1000 characters or less")
	}
	if len(p.Items) == 0 {
		return nil, apperrors.New(apperrors.CodeValidation, "credit note must contain at least one item")
	}

	handle, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	hdr, err := cnrepo.LoadHeader(ctx, handle.DB, p.CreditNoteNumber)
	if err != nil {
		return nil, err
	}
	if hdr == nil || hdr.IsDeleted {
		return nil, apperrors.New(apperrors.CodeNotFound, "credit note not found or deleted")
	}
	if hdr.Status != models.CreditNoteDraft && hdr.Status != models.CreditNoteReview {
		return nil, apperrors.New(apperrors.CodeConflict, fmt.Sprintf("cannot edit credit note in status %s", hdr.Status))
	}
	if hdr.RevisionNo != p.ExpectedRevisionNo {
		return nil, apperrors.New(apperrors.CodeConflict, fmt.Sprintf("optimistic lock conflict: expected revision %d, actual %d", p.ExpectedRevisionNo, hdr.RevisionNo))
	}

	tx, err := handle.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	if targetNo != p.CreditNoteNumber {
		var clash int
		_ = tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM credit_notes WHERE credit_note_number = ?;", targetNo).Scan(&clash)
		if clash > 0 {
			return nil, apperrors.New(apperrors.CodeConflict, "credit note number already exists: "+targetNo)
		}
		if _, err := tx.ExecContext(ctx, "UPDATE credit_notes SET credit_note_number = ? WHERE credit_note_number = ?;", targetNo, p.CreditNoteNumber); err != nil {
			return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed renaming credit note", err)
		}
	}

	for _, up := range p.Items {
		var origQtyE4, origRateP, cBps, sBps, iBps int64
		err := tx.QueryRowContext(ctx, `
			SELECT original_quantity_e4, original_rate_paise, cgst_bps, sgst_bps, igst_bps
			FROM credit_note_items
			WHERE credit_note_number = ? AND invoice_item_id = ?;
		`, targetNo, up.InvoiceItemID).Scan(&origQtyE4, &origRateP, &cBps, &sBps, &iBps)
		if err == sql.ErrNoRows {
			return nil, apperrors.New(apperrors.CodeNotFound, fmt.Sprintf("invoice item %d not part of credit note %s", up.InvoiceItemID, targetNo))
		}
		if err != nil {
			return nil, err
		}

		newQtyE4 := int64(math.Round(up.Quantity * 10000.0))
		newRateP := int64(math.Round(up.RatePreUnit * 100.0))
		if newQtyE4 < 0 || newRateP < 0 {
			return nil, apperrors.New(apperrors.CodeValidation, "quantity and rate cannot be negative")
		}
		if newQtyE4 > origQtyE4 {
			return nil, apperrors.New(apperrors.CodeValidation, "credited quantity cannot exceed original invoiced quantity")
		}

		// Exact paise math matching original invoice item ceiling
		origAssP := models.HalfUpDiv(origQtyE4*origRateP, 10000)
		origTotalP := origAssP + models.ComputeTaxPaise(origAssP, cBps) + models.ComputeTaxPaise(origAssP, sBps) + models.ComputeTaxPaise(origAssP, iBps)

		newAssP := models.HalfUpDiv(newQtyE4*newRateP, 10000)
		cP := models.ComputeTaxPaise(newAssP, cBps)
		sP := models.ComputeTaxPaise(newAssP, sBps)
		iP := models.ComputeTaxPaise(newAssP, iBps)
		newTotP := newAssP + cP + sP + iP

		if newTotP > origTotalP+1 { // allow 1 paise rounding tolerance max
			return nil, apperrors.New(apperrors.CodeValidation, "credited line total cannot exceed original invoiced line total")
		}

		if _, err := tx.ExecContext(ctx, `
			UPDATE credit_note_items SET
				quantity_e4 = ?, rate_pre_unit_paise = ?, assessable_paise = ?,
				cgst_paise = ?, sgst_paise = ?, igst_paise = ?, total_paise = ?
			WHERE credit_note_number = ? AND invoice_item_id = ?;
		`, newQtyE4, newRateP, newAssP, cP, sP, iP, newTotP, targetNo, up.InvoiceItemID); err != nil {
			return nil, err
		}
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE credit_notes SET
			credit_note_date = ?, reason = ?, remarks = ?,
			revision_no = revision_no + 1, updated_at = datetime('now')
		WHERE credit_note_number = ?;
	`, p.CreditNoteDate, p.Reason, p.Remarks, targetNo); err != nil {
		return nil, err
	}

	_, _ = tx.ExecContext(ctx, `
		INSERT INTO audit_log (actor_user_id, actor_username, user_action, table_name, record_id, old_value, new_value)
		VALUES (?, ?, 'CREDIT_NOTE_UPDATED', 'credit_notes', ?, ?, ?);
	`, actor.UserID, actor.Username, targetNo, p.CreditNoteNumber, *p.Reason)

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.GetDetails(ctx, targetNo)
}

func (s *Service) SubmitForReview(ctx context.Context, cnNo string) (*models.CreditNoteDetails, error) {
	return s.transitionStatus(ctx, cnNo, models.CreditNoteDraft, models.CreditNoteReview, []models.Role{models.RoleAdmin, models.RoleAccountant}, "SUBMIT_REVIEW")
}

func (s *Service) RejectToDraft(ctx context.Context, cnNo string) (*models.CreditNoteDetails, error) {
	return s.transitionStatus(ctx, cnNo, models.CreditNoteReview, models.CreditNoteDraft, []models.Role{models.RoleAdmin, models.RoleAuditor}, "REJECT_TO_DRAFT")
}

func (s *Service) ApproveRecord(ctx context.Context, cnNo string) (*models.CreditNoteDetails, error) {
	return s.transitionStatus(ctx, cnNo, models.CreditNoteReview, models.CreditNoteApproved, []models.Role{models.RoleAdmin}, "APPROVED")
}

func (s *Service) MarkExported(ctx context.Context, cnNo string) (*models.CreditNoteDetails, error) {
	return s.transitionStatus(ctx, cnNo, models.CreditNoteApproved, models.CreditNoteExported, []models.Role{models.RoleAdmin, models.RoleAccountant}, "EXPORTED")
}

func (s *Service) transitionStatus(ctx context.Context, cnNo string, from, to models.CreditNoteStatus, roles []models.Role, action string) (*models.CreditNoteDetails, error) {
	actor, err := s.authSvc.RequireRole(roles...)
	if err != nil {
		return nil, err
	}
	handle, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	hdr, err := cnrepo.LoadHeader(ctx, handle.DB, cnNo)
	if err != nil {
		return nil, err
	}
	if hdr == nil || hdr.IsDeleted {
		return nil, apperrors.New(apperrors.CodeNotFound, "credit note not found or deleted")
	}
	if hdr.Status == to {
		return s.GetDetails(ctx, cnNo)
	}
	if hdr.Status != from {
		return nil, apperrors.New(apperrors.CodeConflict, fmt.Sprintf("invalid transition %s -> %s", hdr.Status, to))
	}

	var extraSet string
	switch to {
	case models.CreditNoteReview:
		extraSet = ", submitted_at = datetime('now'), submitted_by = ?"
	case models.CreditNoteApproved:
		extraSet = ", approved_at = datetime('now'), approved_by = ?"
	case models.CreditNoteExported:
		extraSet = ", exported_at = datetime('now'), exported_by = ?"
	case models.CreditNoteDraft:
		extraSet = ", submitted_at = NULL, submitted_by = NULL"
	}

	args := []any{string(to)}
	if strings.Contains(extraSet, "?") {
		args = append(args, actor.Username)
	}
	args = append(args, cnNo)

	if _, err := handle.DB.ExecContext(ctx, `
		UPDATE credit_notes SET status = ?, revision_no = revision_no + 1, updated_at = datetime('now')`+extraSet+`
		WHERE credit_note_number = ?;
	`, args...); err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed updating credit note status", err)
	}

	_, _ = handle.DB.ExecContext(ctx, `
		INSERT INTO audit_log (actor_user_id, actor_username, user_action, table_name, record_id, old_value, new_value)
		VALUES (?, ?, ?, 'credit_notes', ?, ?, ?);
	`, actor.UserID, actor.Username, "CN_"+action, cnNo, string(from), string(to))

	return s.GetDetails(ctx, cnNo)
}

// SoftDelete marks a non-approved Credit Note deleted (with exact typed confirmation) and reverts invoice status to Cancelled.
func (s *Service) SoftDelete(ctx context.Context, cnNo, typedConfirmation string) error {
	actor, err := s.authSvc.RequireRole(models.RoleAdmin, models.RoleAccountant)
	if err != nil {
		return err
	}
	if strings.TrimSpace(cnNo) != strings.TrimSpace(typedConfirmation) {
		return apperrors.New(apperrors.CodeValidation, "typed confirmation does not match Credit Note number")
	}
	handle, err := s.dbMgr.Active()
	if err != nil {
		return err
	}
	hdr, err := cnrepo.LoadHeader(ctx, handle.DB, cnNo)
	if err != nil {
		return err
	}
	if hdr == nil {
		return apperrors.New(apperrors.CodeNotFound, "credit note not found")
	}
	if hdr.IsDeleted {
		return nil
	}
	if hdr.Status == models.CreditNoteApproved || hdr.Status == models.CreditNoteExported {
		return apperrors.New(apperrors.CodeConflict, "cannot delete an Approved or Exported Credit Note")
	}

	tx, err := handle.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `
		UPDATE credit_notes SET is_deleted = 1, deleted_at = datetime('now'), deleted_by = ?, updated_at = datetime('now')
		WHERE credit_note_number = ?;
	`, actor.Username, cnNo); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE invoices SET status = 'Cancelled', updated_at = datetime('now') WHERE invoice_number = ?;
	`, hdr.InvoiceNumber); err != nil {
		return err
	}
	_, _ = tx.ExecContext(ctx, `
		INSERT INTO audit_log (actor_user_id, actor_username, user_action, table_name, record_id, new_value)
		VALUES (?, ?, 'CREDIT_NOTE_SOFT_DELETED', 'credit_notes', ?, ?);
	`, actor.UserID, actor.Username, cnNo, "Reverted invoice "+hdr.InvoiceNumber+" to Cancelled")

	return tx.Commit()
}

// RestoreRecord undeletes a soft-deleted Credit Note if its original invoice is still Cancelled and owned by the same customer.
func (s *Service) RestoreRecord(ctx context.Context, cnNo string) (*models.CreditNoteDetails, error) {
	actor, err := s.authSvc.RequireRole(models.RoleAdmin)
	if err != nil {
		return nil, err
	}
	handle, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	hdr, err := cnrepo.LoadHeader(ctx, handle.DB, cnNo)
	if err != nil {
		return nil, err
	}
	if hdr == nil {
		return nil, apperrors.New(apperrors.CodeNotFound, "credit note not found")
	}
	if !hdr.IsDeleted {
		return s.GetDetails(ctx, cnNo)
	}

	var invStatus string
	var invCustID int64
	err = handle.DB.QueryRowContext(ctx, "SELECT status, customer_id FROM invoices WHERE invoice_number = ?;", hdr.InvoiceNumber).Scan(&invStatus, &invCustID)
	if err == sql.ErrNoRows {
		return nil, apperrors.New(apperrors.CodeNotFound, "original invoice no longer exists")
	}
	if err != nil {
		return nil, err
	}
	if invStatus != "Cancelled" || invCustID != hdr.CustomerID {
		return nil, apperrors.New(apperrors.CodeConflict, fmt.Sprintf("invoice must be Cancelled and match customer (current status: %s)", invStatus))
	}

	tx, err := handle.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `
		UPDATE credit_notes SET is_deleted = 0, deleted_at = NULL, deleted_by = NULL, updated_at = datetime('now')
		WHERE credit_note_number = ?;
	`, cnNo); err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE invoices SET status = 'Credit Note Generated', updated_at = datetime('now') WHERE invoice_number = ?;
	`, hdr.InvoiceNumber); err != nil {
		return nil, err
	}
	_, _ = tx.ExecContext(ctx, `
		INSERT INTO audit_log (actor_user_id, actor_username, user_action, table_name, record_id, new_value)
		VALUES (?, ?, 'CREDIT_NOTE_RESTORED', 'credit_notes', ?, ?);
	`, actor.UserID, actor.Username, cnNo, "Restored from soft delete")

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.GetDetails(ctx, cnNo)
}

// LogPrint logs print preview opening or increments print_count when printing is invoked.
func (s *Service) LogPrint(ctx context.Context, cnNo, eventType string) (int, error) {
	actor, err := s.authSvc.RequireRole()
	if err != nil {
		return 0, err
	}
	handle, err := s.dbMgr.Active()
	if err != nil {
		return 0, err
	}
	if eventType == "PrintDialogInvoked" {
		if _, err := handle.DB.ExecContext(ctx, `
			UPDATE credit_notes SET print_count = print_count + 1 WHERE credit_note_number = ?;
		`, cnNo); err != nil {
			return 0, err
		}
	}
	_, _ = handle.DB.ExecContext(ctx, `
		INSERT INTO audit_log (actor_user_id, actor_username, user_action, table_name, record_id, new_value)
		VALUES (?, ?, 'CREDIT_NOTE_PRINT', 'credit_notes', ?, ?);
	`, actor.UserID, actor.Username, cnNo, eventType)

	var count int
	_ = handle.DB.QueryRowContext(ctx, "SELECT print_count FROM credit_notes WHERE credit_note_number = ?;", cnNo).Scan(&count)
	return count, nil
}

// ExportEInvoiceJSON builds NIC E-Invoice CRN JSON payload for selected/approved Credit Notes.
func (s *Service) ExportEInvoiceJSON(ctx context.Context, outputPath string, cnNumbers []string) (int, error) {
	if _, err := s.authSvc.RequireRole(models.RoleAdmin, models.RoleAccountant, models.RoleAuditor); err != nil {
		return 0, err
	}
	handle, err := s.dbMgr.Active()
	if err != nil {
		return 0, err
	}

	var payloads []map[string]any
	for _, cnNo := range cnNumbers {
		hdr, err := cnrepo.LoadHeader(ctx, handle.DB, cnNo)
		if err != nil || hdr == nil || hdr.IsDeleted {
			continue
		}
		items, sum, err := cnrepo.LoadItemsAndSummary(ctx, handle.DB, hdr.CreditNoteNumber)
		if err != nil {
			continue
		}
		itemList := make([]map[string]any, 0, len(items))
		for idx, it := range items {
			itemList = append(itemList, map[string]any{
				"SlNo":      fmt.Sprintf("%d", idx+1),
				"PrdDesc":   it.PartCode,
				"Qty":       it.Quantity,
				"Unit":      it.FrozenUnitOfMeasure,
				"UnitPrice": it.RatePreUnit,
				"TotAmt":    it.AssessableValue,
				"AssAmt":    it.AssessableValue,
				"GstRt":     it.CGSTRate + it.SGSTRate + it.IGSTRate,
				"CgstAmt":   it.CGSTAmount,
				"SgstAmt":   it.SGSTAmount,
				"IgstAmt":   it.IGSTAmount,
				"TotItemVal": it.TotalValue,
			})
		}
		payloads = append(payloads, map[string]any{
			"Version": "1.1",
			"TranDtls": map[string]any{"TaxSch": "GST", "SupTyp": "B2B"},
			"DocDtls": map[string]any{
				"Typ": "CRN",
				"No":  hdr.CreditNoteNumber,
				"Dt":  hdr.CreditNoteDate,
			},
			"SellerDtls": map[string]any{
				"Gstin": derefStr(hdr.FrozenCompanyGSTIN),
				"LglNm": derefStr(hdr.FrozenCompanyName),
			},
			"BuyerDtls": map[string]any{
				"Gstin": derefStr(hdr.FrozenCustomerGSTIN),
				"LglNm": derefStr(hdr.FrozenCustomerName),
				"Pos":   derefStr(hdr.FrozenPlaceOfSupply),
			},
			"ItemList": itemList,
			"ValDtls": map[string]any{
				"AssVal":    sum.TotalTaxable,
				"CgstVal":   sum.TotalCGST,
				"SgstVal":   sum.TotalSGST,
				"IgstVal":   sum.TotalIGST,
				"TotInvVal": sum.TotalValue,
			},
		})
	}

	raw, err := json.MarshalIndent(payloads, "", "  ")
	if err != nil {
		return 0, err
	}
	if err := writeAtomicFile(filepath.Clean(outputPath), raw); err != nil {
		return 0, err
	}
	return len(payloads), nil
}

// ExportCreditNoteXLSX writes a formatted single Credit Note workbook with frozen metadata and line items.
func (s *Service) ExportCreditNoteXLSX(ctx context.Context, cnNo, outputPath string) error {
	if _, err := s.authSvc.RequireRole(); err != nil {
		return err
	}
	details, err := s.GetDetails(ctx, cnNo)
	if err != nil {
		return err
	}
	f := excelize.NewFile()
	defer func() { _ = f.Close() }()
	sheet := "Credit Note"
	if err := f.SetSheetName("Sheet1", sheet); err != nil {
		return err
	}
	meta := [][]any{
		{"CREDIT NOTE", details.Header.CreditNoteNumber, "Status", string(details.Header.Status)},
		{"Date", details.Header.CreditNoteDate, "Original Invoice", details.Header.InvoiceNumber},
		{"Seller", derefStr(details.Header.FrozenCompanyName), "Seller GSTIN", derefStr(details.Header.FrozenCompanyGSTIN)},
		{"Buyer", derefStr(details.Header.FrozenCustomerName), "Buyer GSTIN", derefStr(details.Header.FrozenCustomerGSTIN)},
		{"Place of Supply", derefStr(details.Header.FrozenPlaceOfSupply), "Reason", derefStr(details.Header.Reason)},
		{},
		{"Part Code", "UOM", "Qty", "Rate", "Taxable", "CGST %", "CGST", "SGST %", "SGST", "IGST %", "IGST", "Total"},
	}
	for rIdx, row := range meta {
		cell, _ := excelize.CoordinatesToCellName(1, rIdx+1)
		if err := f.SetSheetRow(sheet, cell, &row); err != nil {
			return err
		}
	}
	rowNum := len(meta) + 1
	var totalQty float64
	for _, it := range details.Items {
		totalQty += it.Quantity
		row := []any{
			it.PartCode,
			it.FrozenUnitOfMeasure,
			it.Quantity,
			it.RatePreUnit,
			it.AssessableValue,
			it.CGSTRate,
			it.CGSTAmount,
			it.SGSTRate,
			it.SGSTAmount,
			it.IGSTRate,
			it.IGSTAmount,
			it.TotalValue,
		}
		cell, _ := excelize.CoordinatesToCellName(1, rowNum)
		if err := f.SetSheetRow(sheet, cell, &row); err != nil {
			return err
		}
		rowNum++
	}
	totals := []any{
		"TOTAL", "", totalQty, "",
		details.TaxSummary.TotalTaxable, "", details.TaxSummary.TotalCGST, "", details.TaxSummary.TotalSGST, "", details.TaxSummary.TotalIGST, details.TaxSummary.TotalValue,
	}
	cell, _ := excelize.CoordinatesToCellName(1, rowNum)
	if err := f.SetSheetRow(sheet, cell, &totals); err != nil {
		return err
	}
	buf, err := f.WriteToBuffer()
	if err != nil {
		return err
	}
	return writeAtomicFile(filepath.Clean(outputPath), buf.Bytes())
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

func computeCapabilities(h *models.CreditNoteHeader, role models.Role) models.CreditNoteCapabilities {
	isEditor := role == models.RoleAdmin || role == models.RoleAccountant
	isAdmin := role == models.RoleAdmin
	return models.CreditNoteCapabilities{
		CanEdit:    !h.IsDeleted && isEditor && (h.Status == models.CreditNoteDraft || h.Status == models.CreditNoteReview),
		CanSubmit:  !h.IsDeleted && isEditor && h.Status == models.CreditNoteDraft,
		CanApprove: !h.IsDeleted && isAdmin && h.Status == models.CreditNoteReview,
		CanReject:  !h.IsDeleted && (isAdmin || role == models.RoleAuditor) && h.Status == models.CreditNoteReview,
		CanExport:  !h.IsDeleted && isEditor && (h.Status == models.CreditNoteApproved || h.Status == models.CreditNoteExported),
		CanDelete:  !h.IsDeleted && isEditor && h.Status != models.CreditNoteApproved && h.Status != models.CreditNoteExported,
		CanRestore: h.IsDeleted && isAdmin,
		CanPrint:   true,
	}
}

func nullStrVal(ns sql.NullString) *string {
	if !ns.Valid || strings.TrimSpace(ns.String) == "" {
		return nil
	}
	v := ns.String
	return &v
}

func derefStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
