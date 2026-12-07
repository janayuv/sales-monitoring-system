package invoices

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"salesmonitor/backend/internal/auth"
	"salesmonitor/backend/internal/database/connection"
	apperrors "salesmonitor/backend/internal/domain/errors"
	"salesmonitor/backend/internal/domain/models"
	invrepo "salesmonitor/backend/internal/repositories/invoices"

	"github.com/google/uuid"
)

// Service orchestrates Outward Registers, invoice edits, bulk verification, and audit logging.
type Service struct {
	dbMgr   *connection.Manager
	authSvc *auth.Service
}

// NewService constructs the Invoice service.
func NewService(dbMgr *connection.Manager, authSvc *auth.Service) *Service {
	return &Service{dbMgr: dbMgr, authSvc: authSvc}
}

func (s *Service) ListPaginated(ctx context.Context, filter models.InvoiceFilter) (*models.InvoicePageResult, error) {
	if _, err := s.authSvc.RequireRole(); err != nil {
		return nil, err
	}
	handle, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	return invrepo.QueryPaginated(ctx, handle.DB, filter)
}

func (s *Service) GetDetails(ctx context.Context, invoiceNumber string) (*models.InvoiceDetails, error) {
	if _, err := s.authSvc.RequireRole(); err != nil {
		return nil, err
	}
	handle, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	return invrepo.GetDetails(ctx, handle.DB, invoiceNumber)
}

func (s *Service) ValidateEditEligibility(ctx context.Context, invoiceNumber string) error {
	if _, err := s.authSvc.RequireRole(models.RoleAdmin, models.RoleAccountant); err != nil {
		return err
	}
	handle, err := s.dbMgr.Active()
	if err != nil {
		return err
	}
	return invrepo.CheckEditEligibility(ctx, handle.DB, invoiceNumber)
}

func (s *Service) UpdateStatus(ctx context.Context, invoiceNumber, newStatus string) error {
	actor, err := s.authSvc.RequireRole(models.RoleAdmin, models.RoleAccountant)
	if err != nil {
		return err
	}
	switch newStatus {
	case "Imported", "Draft", "Verified", "Posted", "Cancelled", "Closed":
	default:
		return apperrors.New(apperrors.CodeValidation, "invalid invoice status: "+newStatus)
	}
	handle, err := s.dbMgr.Active()
	if err != nil {
		return err
	}

	tx, err := handle.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	var oldStatus string
	err = tx.QueryRowContext(ctx, "SELECT status FROM invoices WHERE invoice_number = ?;", invoiceNumber).Scan(&oldStatus)
	if err == sql.ErrNoRows {
		return apperrors.New(apperrors.CodeNotFound, "invoice not found")
	}
	if err != nil {
		return err
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE invoices SET status = ?, version = version + 1, updated_at = datetime('now') WHERE invoice_number = ?;
	`, newStatus, invoiceNumber); err != nil {
		return err
	}
	if err := invrepo.RebuildSummaryRollupsTx(ctx, tx); err != nil {
		return err
	}
	_, _ = tx.ExecContext(ctx, `
		INSERT INTO audit_log (actor_user_id, actor_username, user_action, table_name, record_id, old_value, new_value)
		VALUES (?, ?, 'INVOICE_STATUS_CHANGED', 'invoices', ?, ?, ?);
	`, actor.UserID, actor.Username, invoiceNumber, oldStatus, newStatus)

	return tx.Commit()
}

func (s *Service) UpdateRecord(ctx context.Context, p models.InvoiceUpdatePayload) error {
	actor, err := s.authSvc.RequireRole(models.RoleAdmin, models.RoleAccountant)
	if err != nil {
		return err
	}
	if strings.TrimSpace(p.EditReason) == "" {
		return apperrors.New(apperrors.CodeValidation, "edit_reason is mandatory for modifying an invoice")
	}
	if len(p.Items) == 0 {
		return apperrors.New(apperrors.CodeValidation, "invoice must retain at least one line item")
	}
	for i, it := range p.Items {
		if strings.TrimSpace(it.PartCode) == "" {
			return apperrors.New(apperrors.CodeValidation, fmt.Sprintf("line %d: part_code is required", i+1))
		}
		if it.Quantity <= 0 {
			return apperrors.New(apperrors.CodeValidation, fmt.Sprintf("line %d: quantity must be > 0", i+1))
		}
		if it.RatePreUnit < 0 {
			return apperrors.New(apperrors.CodeValidation, fmt.Sprintf("line %d: rate cannot be negative", i+1))
		}
		if (it.CGSTRate > 0 || it.SGSTRate > 0) && it.IGSTRate > 0 {
			return apperrors.New(apperrors.CodeValidation, fmt.Sprintf("line %d: cannot apply both CGST/SGST and IGST", i+1))
		}
	}

	handle, err := s.dbMgr.Active()
	if err != nil {
		return err
	}
	if err := invrepo.CheckEditEligibility(ctx, handle.DB, p.InvoiceNumber); err != nil {
		return err
	}

	tx, err := handle.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if err := invrepo.UpdateRecordTx(ctx, tx, actor, p); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Service) BulkVerify(ctx context.Context, sel models.BulkSelectionPayload) (*models.BulkActionResult, error) {
	actor, err := s.authSvc.RequireRole(models.RoleAdmin, models.RoleAccountant)
	if err != nil {
		return nil, err
	}
	handle, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}

	started := time.Now()
	tx, err := handle.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	updated, skipped, err := invrepo.BulkVerifyTx(ctx, tx, actor, sel)
	if err != nil {
		return nil, err
	}
	if err := invrepo.RebuildSummaryRollupsTx(ctx, tx); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return &models.BulkActionResult{
		BatchID:         uuid.NewString(),
		Updated:         updated,
		Skipped:         skipped,
		Failed:          0,
		ExecutionTimeMs: time.Since(started).Milliseconds(),
	}, nil
}

func (s *Service) DeleteRecord(ctx context.Context, invoiceNumber string) error {
	actor, err := s.authSvc.RequireRole(models.RoleAdmin)
	if err != nil {
		return err
	}
	handle, err := s.dbMgr.Active()
	if err != nil {
		return err
	}

	var status string
	err = handle.DB.QueryRowContext(ctx, "SELECT status FROM invoices WHERE invoice_number = ?;", invoiceNumber).Scan(&status)
	if err == sql.ErrNoRows {
		return apperrors.New(apperrors.CodeNotFound, "invoice not found")
	}
	if err != nil {
		return err
	}
	if status != "Draft" && status != "Imported" {
		return apperrors.New(apperrors.CodeConflict, fmt.Sprintf("cannot delete invoice in status %s (only Draft/Imported allowed)", status))
	}
	if err := invrepo.CheckEditEligibility(ctx, handle.DB, invoiceNumber); err != nil {
		return err
	}

	tx, err := handle.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, "DELETE FROM invoices WHERE invoice_number = ?;", invoiceNumber); err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "failed deleting invoice", err)
	}
	if err := invrepo.RebuildSummaryRollupsTx(ctx, tx); err != nil {
		return err
	}
	_, _ = tx.ExecContext(ctx, `
		INSERT INTO audit_log (actor_user_id, actor_username, user_action, table_name, record_id, old_value)
		VALUES (?, ?, 'INVOICE_DELETED', 'invoices', ?, ?);
	`, actor.UserID, actor.Username, invoiceNumber, status)

	return tx.Commit()
}

func (s *Service) GetAuditLogs(ctx context.Context, tableName, recordID string) ([]models.AuditLogRow, error) {
	if _, err := s.authSvc.RequireRole(); err != nil {
		return nil, err
	}
	handle, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	return invrepo.GetAuditLogs(ctx, handle.DB, tableName, recordID)
}
