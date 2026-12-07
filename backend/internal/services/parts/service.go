package parts

import (
	"context"

	"salesmonitor/backend/internal/auth"
	"salesmonitor/backend/internal/database/connection"
	"salesmonitor/backend/internal/domain/models"
	partrepo "salesmonitor/backend/internal/repositories/parts"
)

// Service provides Part Catalog search, sales analytics, and invoice/price history queries.
type Service struct {
	dbMgr   *connection.Manager
	authSvc *auth.Service
}

// NewService constructs the parts service.
func NewService(dbMgr *connection.Manager, authSvc *auth.Service) *Service {
	return &Service{dbMgr: dbMgr, authSvc: authSvc}
}

func (s *Service) SearchParts(ctx context.Context, query string, supplierID *int64, dateFrom, dateTo string) ([]models.PartSearchResult, error) {
	if _, err := s.authSvc.RequireRole(); err != nil {
		return nil, err
	}
	handle, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	return partrepo.Search(ctx, handle.DB, query, supplierID, dateFrom, dateTo)
}

func (s *Service) GetPartInvoiceHistory(ctx context.Context, partCode, dateFrom, dateTo string) ([]models.PartInvoiceHistoryRow, error) {
	if _, err := s.authSvc.RequireRole(); err != nil {
		return nil, err
	}
	handle, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	return partrepo.GetInvoiceHistory(ctx, handle.DB, partCode, dateFrom, dateTo)
}

func (s *Service) GetPartPriceHistory(ctx context.Context, itemID int64) ([]models.PartPriceHistoryRow, error) {
	if _, err := s.authSvc.RequireRole(); err != nil {
		return nil, err
	}
	handle, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	return partrepo.GetPriceHistory(ctx, handle.DB, itemID)
}
