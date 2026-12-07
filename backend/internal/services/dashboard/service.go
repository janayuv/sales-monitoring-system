package dashboard

import (
	"context"
	"fmt"
	"strings"
	"time"

	"salesmonitor/backend/internal/auth"
	"salesmonitor/backend/internal/database/connection"
	"salesmonitor/backend/internal/domain/models"
	reprepo "salesmonitor/backend/internal/repositories/reports"
)

// Service computes executive Dashboard KPIs, financial rollups, GST rate breakdowns, rankings, and recent activity.
type Service struct {
	dbMgr   *connection.Manager
	authSvc *auth.Service
}

// NewService constructs the Dashboard service.
func NewService(dbMgr *connection.Manager, authSvc *auth.Service) *Service {
	return &Service{dbMgr: dbMgr, authSvc: authSvc}
}

// GetFinancialYears lists configured financial years (or synthesized active Indian FY).
func (s *Service) GetFinancialYears(ctx context.Context) ([]models.FinancialYearRow, error) {
	if _, err := s.authSvc.RequireRole(); err != nil {
		return nil, err
	}
	h, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	return reprepo.ListFinancialYears(ctx, h.DB)
}

// GetMetrics computes live Dashboard KPIs, YoY comparative growth, monthly/GST charts, and rankings.
func (s *Service) GetMetrics(ctx context.Context, dateFrom, dateTo string) (*models.DashboardMetrics, error) {
	if _, err := s.authSvc.RequireRole(); err != nil {
		return nil, err
	}
	h, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}

	pFrom, pTo := reprepo.ResolveActivePeriod(ctx, h.DB, dateFrom, dateTo)
	now := time.Now()
	today := now.Format("2006-01-02")
	monthStart := now.Format("2006-01-01")

	var todayP, mtdP, periodTaxP, periodCGP, periodSGP, periodIGP, periodGrossP int64
	var activeInvCount int64

	_ = h.DB.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(total_value_paise), 0)
		FROM invoices WHERE invoice_date = ? AND status NOT IN ('Cancelled', 'Draft');
	`, today).Scan(&todayP)

	_ = h.DB.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(total_value_paise), 0)
		FROM invoices WHERE invoice_date BETWEEN ? AND ? AND status NOT IN ('Cancelled', 'Draft');
	`, monthStart, today).Scan(&mtdP)

	_ = h.DB.QueryRowContext(ctx, `
		SELECT COUNT(*),
		       COALESCE(SUM(total_taxable_paise), 0),
		       COALESCE(SUM(total_cgst_paise), 0),
		       COALESCE(SUM(total_sgst_paise), 0),
		       COALESCE(SUM(total_igst_paise), 0),
		       COALESCE(SUM(total_value_paise), 0)
		FROM invoices
		WHERE invoice_date BETWEEN ? AND ?
		  AND status NOT IN ('Cancelled', 'Draft');
	`, pFrom, pTo).Scan(&activeInvCount, &periodTaxP, &periodCGP, &periodSGP, &periodIGP, &periodGrossP)

	// Comparative prior year period growth
	priorFrom := shiftYearStr(pFrom, -1)
	priorTo := shiftYearStr(pTo, -1)
	var priorGrossP int64
	_ = h.DB.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(total_value_paise), 0)
		FROM invoices WHERE invoice_date BETWEEN ? AND ? AND status NOT IN ('Cancelled', 'Draft');
	`, priorFrom, priorTo).Scan(&priorGrossP)

	var growthPct float64
	if priorGrossP > 0 {
		growthPct = float64(models.HalfUpDiv((periodGrossP-priorGrossP)*10000, priorGrossP)) / 100.0
	}

	var pendingCN, pendingDN, cancelledInv, importErrors int64
	_ = h.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM credit_notes WHERE status IN ('Draft', 'Review') AND is_deleted = 0;`).Scan(&pendingCN)
	_ = h.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM customer_debit_notes WHERE status IN ('Created', 'Draft', 'Verified');`).Scan(&pendingDN)
	_ = h.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM invoices WHERE status = 'Cancelled' AND invoice_date BETWEEN ? AND ?;`, pFrom, pTo).Scan(&cancelledInv)
	_ = h.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM validation_exceptions WHERE severity = 'Error';`).Scan(&importErrors)

	monthly, err := reprepo.QueryMonthlySeries(ctx, h.DB, pFrom, pTo)
	if err != nil {
		return nil, err
	}
	gstSummary, err := reprepo.QueryGSTRateSummary(ctx, h.DB, pFrom, pTo)
	if err != nil {
		return nil, err
	}
	topCust, err := reprepo.QueryTopCustomers(ctx, h.DB, pFrom, pTo, 10)
	if err != nil {
		return nil, err
	}
	topSupp, err := reprepo.QueryTopSuppliers(ctx, h.DB, pFrom, pTo, 10)
	if err != nil {
		return nil, err
	}
	topParts, err := reprepo.QueryTopParts(ctx, h.DB, pFrom, pTo, 20)
	if err != nil {
		return nil, err
	}

	var recent []string
	actRows, err := h.DB.QueryContext(ctx, `
		SELECT timestamp, actor_username, user_action, record_id
		FROM audit_log ORDER BY id DESC LIMIT 12;
	`)
	if err == nil {
		defer actRows.Close()
		for actRows.Next() {
			var ts, actor, act, rec string
			if scanErr := actRows.Scan(&ts, &actor, &act, &rec); scanErr == nil {
				recent = append(recent, fmt.Sprintf("%s — %s (%s: %s)", ts, act, actor, rec))
			}
		}
	}

	return &models.DashboardMetrics{
		PeriodFrom:               pFrom,
		PeriodTo:                 pTo,
		TodaySales:               models.PaiseToRupees(todayP),
		MTDSales:                 models.PaiseToRupees(mtdP),
		YTDSales:                 models.PaiseToRupees(periodGrossP),
		ComparativeGrowthPercent: growthPct,
		PendingCreditNotesCount:  pendingCN,
		PendingDebitNotesCount:   pendingDN,
		CancelledInvoicesCount:   cancelledInv,
		ActiveInvoicesCount:      activeInvCount,
		ImportErrorsCount:        importErrors,
		GSTPayableSummary: models.GstSummaryBreakdown{
			TotalTaxable: models.PaiseToRupees(periodTaxP),
			TotalCGST:    models.PaiseToRupees(periodCGP),
			TotalSGST:    models.PaiseToRupees(periodSGP),
			TotalIGST:    models.PaiseToRupees(periodIGP),
			TotalGross:   models.PaiseToRupees(periodGrossP),
		},
		MonthlySeries:  monthly,
		GSTRateSummary: gstSummary,
		TopCustomers:   topCust,
		TopSuppliers:   topSupp,
		TopParts:       topParts,
		RecentActivity: recent,
	}, nil
}

func shiftYearStr(iso string, delta int) string {
	t, err := time.Parse("2006-01-02", strings.TrimSpace(iso))
	if err != nil {
		return iso
	}
	return t.AddDate(delta, 0, 0).Format("2006-01-02")
}
