package suppliers

import (
	"context"

	"salesmonitor/backend/internal/auth"
	"salesmonitor/backend/internal/database/connection"
	"salesmonitor/backend/internal/domain/models"
	suprepo "salesmonitor/backend/internal/repositories/suppliers"
)

// Service provides supplier queries.
type Service struct {
	dbMgr   *connection.Manager
	authSvc *auth.Service
}

// NewService constructs the supplier service.
func NewService(dbMgr *connection.Manager, authSvc *auth.Service) *Service {
	return &Service{dbMgr: dbMgr, authSvc: authSvc}
}

// ListSuppliers returns all suppliers in the workspace.
func (s *Service) ListSuppliers(ctx context.Context) ([]models.SupplierRow, error) {
	if _, err := s.authSvc.RequireRole(); err != nil {
		return nil, err
	}
	handle, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	return suprepo.List(ctx, handle.DB)
}
