package reports

import (
	"context"

	"salesmonitor/backend/internal/auth"
	"salesmonitor/backend/internal/database/connection"
	"salesmonitor/backend/internal/domain/models"
	reprepo "salesmonitor/backend/internal/repositories/reports"
)

// Service orchestrates Category-wise and HSN-wise 3-level drilldown reports.
type Service struct {
	dbMgr   *connection.Manager
	authSvc *auth.Service
}

// NewService constructs the Reports service.
func NewService(dbMgr *connection.Manager, authSvc *auth.Service) *Service {
	return &Service{dbMgr: dbMgr, authSvc: authSvc}
}

func (s *Service) GetCategoryReport(ctx context.Context, filter models.CategoryReportFilter) (*models.CategoryReportResult, error) {
	if _, err := s.authSvc.RequireRole(); err != nil {
		return nil, err
	}
	h, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	return reprepo.QueryCategoryReport(ctx, h.DB, filter)
}

func (s *Service) GetCategoryCustomerBreakdown(ctx context.Context, filter models.CategoryReportFilter, categoryID *int64) ([]models.CategoryCustomerBreakdownRow, error) {
	if _, err := s.authSvc.RequireRole(); err != nil {
		return nil, err
	}
	h, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	return reprepo.QueryCategoryCustomerBreakdown(ctx, h.DB, filter, categoryID)
}

func (s *Service) GetHSNReport(ctx context.Context, filter models.HsnReportFilter) (*models.HsnReportResult, error) {
	if _, err := s.authSvc.RequireRole(); err != nil {
		return nil, err
	}
	h, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	return reprepo.QueryHSNReport(ctx, h.DB, filter)
}

func (s *Service) GetHSNItemBreakdown(ctx context.Context, filter models.HsnReportFilter, hsnCode string) ([]models.HsnItemBreakdownRow, error) {
	if _, err := s.authSvc.RequireRole(); err != nil {
		return nil, err
	}
	h, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	return reprepo.QueryHSNItemBreakdown(ctx, h.DB, filter, hsnCode)
}

func (s *Service) GetHSNInvoiceBreakdown(ctx context.Context, filter models.HsnReportFilter, hsnCode, partCode string) ([]models.HsnInvoiceBreakdownRow, error) {
	if _, err := s.authSvc.RequireRole(); err != nil {
		return nil, err
	}
	h, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	return reprepo.QueryHSNInvoiceBreakdown(ctx, h.DB, filter, hsnCode, partCode)
}
