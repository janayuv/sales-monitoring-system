package audits

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"salesmonitor/backend/internal/auth"
	"salesmonitor/backend/internal/database/connection"
	apperrors "salesmonitor/backend/internal/domain/errors"
	"salesmonitor/backend/internal/domain/models"
	"salesmonitor/backend/internal/domain/validation"
	"salesmonitor/backend/internal/platform/spreadsheet"
	reprepo "salesmonitor/backend/internal/repositories/reports"
)

var (
	reNormInv = regexp.MustCompile(`[\s\-_/.]+`)
	reHexIRN  = regexp.MustCompile(`^[a-fA-F0-9]{64}$`)
	reInvSeq  = regexp.MustCompile(`^(.*?)(\d+)([A-Za-z\-_/]*)$`)
)

// Service provides stateless high-integrity GSTR-1 reconciliation, IRP E-Invoice IRN verification,
// and Chartered Accountant (Statutory + Benford's Law) audit engines.
type Service struct {
	dbMgr   *connection.Manager
	authSvc *auth.Service
}

// NewService constructs the Audits service.
func NewService(dbMgr *connection.Manager, authSvc *auth.Service) *Service {
	return &Service{dbMgr: dbMgr, authSvc: authSvc}
}

// NormalizeInvoiceNumber strips spaces and separators for resilient portal vs books matching.
func NormalizeInvoiceNumber(raw string) string {
	return reNormInv.ReplaceAllString(strings.ToUpper(strings.TrimSpace(raw)), "")
}

// IsValidIRN validates a 64-character SHA-256 hexadecimal E-Invoice IRN.
func IsValidIRN(irn string) bool {
	return reHexIRN.MatchString(strings.TrimSpace(irn))
}

// RunGstr1Audit parses an external GST Portal GSTR-1 JSON or CSV file and reconciles against internal Books invoices.
func (s *Service) RunGstr1Audit(ctx context.Context, dateFrom, dateTo, portalFilePath string, tolerance float64) (*models.AuditReconciliationResult, error) {
	if _, err := s.authSvc.RequireRole(); err != nil {
		return nil, err
	}
	if strings.TrimSpace(portalFilePath) == "" {
		return nil, apperrors.New(apperrors.CodeValidation, "portalFilePath is required")
	}
	if tolerance <= 0 {
		tolerance = 1.0
	}
	h, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	pFrom, pTo := reprepo.ResolveActivePeriod(ctx, h.DB, dateFrom, dateTo)

	portalRecords, err := loadPortalFile(filepath.Clean(portalFilePath), "GSTR1")
	if err != nil {
		return nil, err
	}
	booksRecords, err := loadBooksInvoices(ctx, h.DB, pFrom, pTo)
	if err != nil {
		return nil, err
	}

	return reconcileBooksVsPortal("GSTR1", pFrom, pTo, tolerance, booksRecords, portalRecords), nil
}

// RunEInvoiceAudit parses an NIC IRP E-Invoice JSON or CSV file and reconciles IRNs and values against Books.
func (s *Service) RunEInvoiceAudit(ctx context.Context, dateFrom, dateTo, irpFilePath string, tolerance float64) (*models.AuditReconciliationResult, error) {
	if _, err := s.authSvc.RequireRole(); err != nil {
		return nil, err
	}
	if strings.TrimSpace(irpFilePath) == "" {
		return nil, apperrors.New(apperrors.CodeValidation, "irpFilePath is required")
	}
	if tolerance <= 0 {
		tolerance = 1.0
	}
	h, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	pFrom, pTo := reprepo.ResolveActivePeriod(ctx, h.DB, dateFrom, dateTo)

	portalRecords, err := loadPortalFile(filepath.Clean(irpFilePath), "EINVOICE")
	if err != nil {
		return nil, err
	}
	booksRecords, err := loadBooksInvoices(ctx, h.DB, pFrom, pTo)
	if err != nil {
		return nil, err
	}

	return reconcileBooksVsPortal("EINVOICE", pFrom, pTo, tolerance, booksRecords, portalRecords), nil
}

// RunProfessionalAudit executes Statutory CA checks (CGST Sec 31/77, Rule 46/138, Mod-36 GSTIN,
// tax rate slabs, 3-Sigma outliers, void scrutiny, and Benford's Law MAD analysis).
func (s *Service) RunProfessionalAudit(ctx context.Context, dateFrom, dateTo, samplingMethod string, materialityThreshold float64) (*models.ProfessionalAuditReport, error) {
	if _, err := s.authSvc.RequireRole(); err != nil {
		return nil, err
	}
	h, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	pFrom, pTo := reprepo.ResolveActivePeriod(ctx, h.DB, dateFrom, dateTo)
	allBooks, err := loadBooksInvoices(ctx, h.DB, pFrom, pTo)
	if err != nil {
		return nil, err
	}

	var sellerGST sql.NullString
	_ = h.DB.QueryRowContext(ctx, `SELECT gstin FROM company_profile WHERE id = 1;`).Scan(&sellerGST)
	sellerState := "33"
	if sellerGST.Valid && len(strings.TrimSpace(sellerGST.String)) >= 2 {
		sellerState = strings.TrimSpace(sellerGST.String)[:2]
	}

	method := strings.ToUpper(strings.TrimSpace(samplingMethod))
	if method == "" {
		method = "100_PERCENT"
	}
	var audited []models.ReconInvoiceSide
	for _, inv := range allBooks {
		switch method {
		case "MATERIALITY_THRESHOLD":
			if inv.TotalValue >= materialityThreshold {
				audited = append(audited, inv)
			}
		case "HIGH_RISK_ONLY":
			if inv.Status == "Cancelled" || inv.TotalValue >= 200000 || inv.TotalTax == 0 {
				audited = append(audited, inv)
			}
		default:
			audited = append(audited, inv)
		}
	}

	var findings []models.StatutoryFinding
	var metrics models.ProfessionalAuditMetrics
	metrics.TotalVouchers = len(audited)

	values := make([]float64, 0, len(audited))
	for _, inv := range audited {
		metrics.AuditedTurnover += inv.TaxableValue
		metrics.AuditedTax += inv.TotalTax
		values = append(values, inv.TotalValue)
	}
	meanVal := 0.0
	if len(values) > 0 {
		sum := 0.0
		for _, v := range values {
			sum += v
		}
		meanVal = sum / float64(len(values))
	}
	stdDev := 0.0
	if len(values) > 1 {
		varSq := 0.0
		for _, v := range values {
			d := v - meanVal
			varSq += d * d
		}
		stdDev = math.Sqrt(varSq / float64(len(values)-1))
	}

	// Check 1: Consecutive Serial Numbering & Chronology (CGST Sec 31 & Rule 46)
	type seqItem struct {
		num int
		inv models.ReconInvoiceSide
	}
	series := make(map[string][]seqItem)
	for _, inv := range audited {
		m := reInvSeq.FindStringSubmatch(inv.InvoiceNumber)
		if len(m) >= 3 {
			if n, convErr := strconv.Atoi(m[2]); convErr == nil {
				prefix := m[1]
				if prefix == "" {
					prefix = "SERIES"
				}
				series[prefix] = append(series[prefix], seqItem{num: n, inv: inv})
			}
		}
	}
	for prefix, list := range series {
		sort.Slice(list, func(i, j int) bool { return list[i].num < list[j].num })
		seen := make(map[int]bool)
		for _, item := range list {
			if seen[item.num] {
				metrics.NumberingExceptions++
				findings = append(findings, models.StatutoryFinding{
					ID: "NUM-DUP-" + item.inv.InvoiceNumber, RuleCode: "CGST-SEC31-DUP", Category: "NUMBERING_SEQUENCE",
					CategoryLabel: "Consecutive Serial Numbering", Severity: "CRITICAL",
					Title: fmt.Sprintf("Duplicate Invoice Number: %s", item.inv.InvoiceNumber),
					Description: "Multiple records share the same serial number under Rule 46.",
					ReferenceNo: item.inv.InvoiceNumber, VoucherDate: item.inv.InvoiceDate,
					CustomerName: item.inv.CustomerName, Amount: item.inv.TotalValue,
					StatutoryReference: "CGST Act Sec 31 & Rule 46(b)",
					Recommendation:     "Remove duplicate voucher or issue unique serial number.",
				})
			}
			seen[item.num] = true
		}
		for i := 0; i < len(list)-1; i++ {
			curr, next := list[i], list[i+1]
			gap := next.num - curr.num
			if gap > 1 && gap <= 25 {
				metrics.NumberingExceptions++
				findings = append(findings, models.StatutoryFinding{
					ID: fmt.Sprintf("NUM-GAP-%s-%d", prefix, curr.num), RuleCode: "CGST-SEC31-GAP", Category: "NUMBERING_SEQUENCE",
					CategoryLabel: "Consecutive Serial Numbering", Severity: "HIGH",
					Title: fmt.Sprintf("Missing Invoice Sequence Gap: %s..%s", curr.inv.InvoiceNumber, next.inv.InvoiceNumber),
					Description: fmt.Sprintf("Sequence gap of %d number(s) between consecutive vouchers.", gap-1),
					ReferenceNo: fmt.Sprintf("%s - %s", curr.inv.InvoiceNumber, next.inv.InvoiceNumber), VoucherDate: curr.inv.InvoiceDate,
					StatutoryReference: "CGST Act Sec 31 & Rule 46(b)",
					Recommendation:     "Verify cancelled serial register or unimported invoices.",
				})
			}
			if curr.inv.InvoiceDate != "" && next.inv.InvoiceDate != "" && curr.inv.InvoiceDate > next.inv.InvoiceDate {
				metrics.NumberingExceptions++
				findings = append(findings, models.StatutoryFinding{
					ID: "NUM-DATE-" + curr.inv.InvoiceNumber, RuleCode: "CGST-RULE46-DATE", Category: "NUMBERING_SEQUENCE",
					CategoryLabel: "Consecutive Serial Numbering", Severity: "MEDIUM",
					Title: fmt.Sprintf("Chronological Date Inversion: %s (%s) > %s (%s)", curr.inv.InvoiceNumber, curr.inv.InvoiceDate, next.inv.InvoiceNumber, next.inv.InvoiceDate),
					Description: "Higher invoice serial number bears an earlier issue date.",
					ReferenceNo: curr.inv.InvoiceNumber, VoucherDate: curr.inv.InvoiceDate,
					StatutoryReference: "CGST Rules Rule 46(c)",
					Recommendation:     "Review ERP invoice date vs numbering sequence controls.",
				})
			}
		}
	}

	// Checks 2..6: Per-invoice statutory validations
	validRates := []float64{0, 0.1, 0.25, 1.5, 3, 5, 12, 18, 28}
	for _, inv := range audited {
		if strings.TrimSpace(inv.CustomerGSTIN) != "" {
			if err := validation.ValidateGSTIN(inv.CustomerGSTIN); err != nil {
				metrics.GSTINExceptions++
				findings = append(findings, models.StatutoryFinding{
					ID: "GSTIN-" + inv.InvoiceNumber, RuleCode: "GST-GSTIN-INVALID", Category: "GSTIN_COMPLIANCE",
					CategoryLabel: "GSTIN Integrity", Severity: "CRITICAL",
					Title: fmt.Sprintf("Invalid Customer GSTIN: %s", inv.CustomerGSTIN),
					Description: err.Error(), ReferenceNo: inv.InvoiceNumber, VoucherDate: inv.InvoiceDate,
					CustomerName: inv.CustomerName, CustomerGSTIN: inv.CustomerGSTIN, Amount: inv.TotalValue, TaxAmount: inv.TotalTax,
					StatutoryReference: "CGST Rule 46(d)", Recommendation: "Verify buyer GSTIN on GST portal and amend via Table 9A.",
				})
			}
		}
		pos := extractStatePrefix(inv.PlaceOfSupply, inv.CustomerGSTIN)
		if pos != "" && inv.TaxableValue > 0 && inv.TotalTax > 0 {
			isInterstate := pos != sellerState
			if isInterstate && (inv.CGSTValue > 0 || inv.SGSTValue > 0 || inv.IGSTValue == 0) {
				metrics.POSExceptions++
				findings = append(findings, models.StatutoryFinding{
					ID: "POS-INTER-" + inv.InvoiceNumber, RuleCode: "CGST-SEC77-INTER", Category: "POS_TAX_HEAD",
					CategoryLabel: "POS vs Tax Head", Severity: "HIGH",
					Title: fmt.Sprintf("CGST/SGST Charged on Interstate Supply (POS %s != %s)", pos, sellerState),
					Description: fmt.Sprintf("Invoice %s charged CGST/SGST on interstate supply.", inv.InvoiceNumber),
					ReferenceNo: inv.InvoiceNumber, VoucherDate: inv.InvoiceDate, CustomerName: inv.CustomerName, Amount: inv.TaxableValue, TaxAmount: inv.TotalTax,
					StatutoryReference: "IGST Act Sec 19 & CGST Sec 77", Recommendation: "Pay correct IGST and claim CGST/SGST refund under Sec 77.",
				})
			} else if !isInterstate && inv.IGSTValue > 0 && inv.CGSTValue == 0 {
				metrics.POSExceptions++
				findings = append(findings, models.StatutoryFinding{
					ID: "POS-INTRA-" + inv.InvoiceNumber, RuleCode: "CGST-SEC77-INTRA", Category: "POS_TAX_HEAD",
					CategoryLabel: "POS vs Tax Head", Severity: "HIGH",
					Title: fmt.Sprintf("IGST Charged on Intrastate Supply (POS %s == %s)", pos, sellerState),
					Description: fmt.Sprintf("Invoice %s charged IGST on intrastate supply.", inv.InvoiceNumber),
					ReferenceNo: inv.InvoiceNumber, VoucherDate: inv.InvoiceDate, CustomerName: inv.CustomerName, Amount: inv.TaxableValue, TaxAmount: inv.TotalTax,
					StatutoryReference: "CGST Act Sec 9 & Sec 77", Recommendation: "Reclassify tax heads in GSTR-1 Table 9A.",
				})
			}
		}
		if inv.TaxableValue > 0 && inv.TotalTax > 0 {
			effRate := math.Round((inv.TotalTax/inv.TaxableValue)*1000) / 10
			matchedSlab := false
			for _, r := range validRates {
				if math.Abs(effRate-r) < 0.25 {
					matchedSlab = true
					break
				}
			}
			if !matchedSlab {
				metrics.RateExceptions++
				findings = append(findings, models.StatutoryFinding{
					ID: "RATE-ABN-" + inv.InvoiceNumber, RuleCode: "GST-RATE-ABNORMAL", Category: "TAX_RATE_INTEGRITY",
					CategoryLabel: "GST Rate Slab Integrity", Severity: "MEDIUM",
					Title: fmt.Sprintf("Non-Standard Effective GST Rate: %.1f%%", effRate),
					Description: fmt.Sprintf("Taxable ₹%.2f vs Tax ₹%.2f yields effective rate %.1f%%.", inv.TaxableValue, inv.TotalTax, effRate),
					ReferenceNo: inv.InvoiceNumber, VoucherDate: inv.InvoiceDate, CustomerName: inv.CustomerName, Amount: inv.TaxableValue, TaxAmount: inv.TotalTax,
					StatutoryReference: "Notification 01/2017-CT (Rate)", Recommendation: "Verify mixed HSN item rates or manual tax overrides.",
				})
			}
		}
		if inv.TotalValue >= 48000 && inv.TotalValue < 50000 {
			metrics.OutlierExceptions++
			findings = append(findings, models.StatutoryFinding{
				ID: "THOLD-EWAY-" + inv.InvoiceNumber, RuleCode: "AUD-THOLD-EWAY", Category: "OUTLIER_AND_BENFORD",
				CategoryLabel: "Statistical & Threshold Scrutiny", Severity: "LOW",
				Title: fmt.Sprintf("e-Way Bill Threshold Bunching: ₹%.2f", inv.TotalValue),
				Description: "Invoice falls just below ₹50,000 mandatory e-Way Bill threshold.",
				ReferenceNo: inv.InvoiceNumber, VoucherDate: inv.InvoiceDate, CustomerName: inv.CustomerName, Amount: inv.TotalValue,
				StatutoryReference: "CGST Rules Rule 138", Recommendation: "Verify consignments were not artificially split.",
			})
		}
		if stdDev > 0 && inv.TotalValue > meanVal+3*stdDev {
			metrics.OutlierExceptions++
			findings = append(findings, models.StatutoryFinding{
				ID: "OUTLIER-3SIGMA-" + inv.InvoiceNumber, RuleCode: "AUD-STAT-OUTLIER", Category: "OUTLIER_AND_BENFORD",
				CategoryLabel: "Statistical & Threshold Scrutiny", Severity: "HIGH",
				Title: fmt.Sprintf("High Materiality Outlier: ₹%.2f (> 3σ)", inv.TotalValue),
				Description: fmt.Sprintf("Exceeds register mean ₹%.2f + 3σ.", meanVal),
				ReferenceNo: inv.InvoiceNumber, VoucherDate: inv.InvoiceDate, CustomerName: inv.CustomerName, Amount: inv.TotalValue,
				StatutoryReference: "SA 530 Audit Sampling", Recommendation: "Vouch against customer PO, e-Way bill, and bank receipt.",
			})
		}
		if inv.Status == "Cancelled" {
			metrics.VoidExceptions++
			if inv.TotalValue >= 100000 {
				findings = append(findings, models.StatutoryFinding{
					ID: "VOID-HIGH-" + inv.InvoiceNumber, RuleCode: "AUD-VOID-MATERIAL", Category: "CANCELLED_VOIDS",
					CategoryLabel: "Cancelled & Voided Vouchers", Severity: "MEDIUM",
					Title: fmt.Sprintf("High-Value Cancelled Invoice: %s (₹%.2f)", inv.InvoiceNumber, inv.TotalValue),
					Description: "Material invoice cancelled after generation.",
					ReferenceNo: inv.InvoiceNumber, VoucherDate: inv.InvoiceDate, CustomerName: inv.CustomerName, Amount: inv.TotalValue,
					StatutoryReference: "ICAI Guidance Note on Revenue Audit", Recommendation: "Inspect cancellation approval & lorry receipt / Credit Note.",
				})
			}
		}
	}

	// Check 7: Benford's Law First-Digit MAD
	bStats, mad, conf := ComputeBenfordLaw(values)
	metrics.BenfordMAD = mad
	metrics.BenfordConformity = conf
	if conf == "NON_CONFORMING" && len(values) >= 30 {
		findings = append(findings, models.StatutoryFinding{
			ID: "BENFORD-ANOMALY", RuleCode: "AUD-BENFORD-MAD", Category: "OUTLIER_AND_BENFORD",
			CategoryLabel: "Benford's Law Conformity", Severity: "HIGH",
			Title: fmt.Sprintf("Benford's Law Divergence (MAD = %.4f)", mad),
			Description: "First-digit distribution diverges significantly from expected logarithmic frequencies.",
			ReferenceNo: "REGISTER", VoucherDate: time.Now().Format("2006-01-02"),
			StatutoryReference: "Forensic Audit Data Analytics Standards",
			Recommendation:     "Perform stratified digit sampling for potential manual invoice bunching.",
		})
	}

	sevWeight := map[string]int{"CRITICAL": 1, "HIGH": 2, "MEDIUM": 3, "LOW": 4}
	sort.Slice(findings, func(i, j int) bool {
		if sevWeight[findings[i].Severity] != sevWeight[findings[j].Severity] {
			return sevWeight[findings[i].Severity] < sevWeight[findings[j].Severity]
		}
		return findings[i].Amount > findings[j].Amount
	})
	for _, f := range findings {
		switch f.Severity {
		case "CRITICAL":
			metrics.CriticalCount++
		case "HIGH":
			metrics.HighCount++
		case "MEDIUM":
			metrics.MediumCount++
		case "LOW":
			metrics.LowCount++
		}
	}
	metrics.AuditedTurnover = round2(metrics.AuditedTurnover)
	metrics.AuditedTax = round2(metrics.AuditedTax)
	penalty := float64(metrics.CriticalCount*15 + metrics.HighCount*7 + metrics.MediumCount*3 + metrics.LowCount)
	metrics.RiskScore = math.Min(100, penalty)

	return &models.ProfessionalAuditReport{
		DateFrom: pFrom, DateTo: pTo, SamplingMethod: method,
		Metrics: metrics, BenfordStats: bStats, Findings: findings,
		GeneratedAt: time.Now().Format(time.RFC3339),
	}, nil
}

// ComputeBenfordLaw runs first-digit logarithmic distribution analysis and returns MAD + conformity grade.
func ComputeBenfordLaw(values []float64) ([]models.BenfordDigitStat, float64, string) {
	var valid []float64
	for _, v := range values {
		if math.Abs(v) >= 10 {
			valid = append(valid, math.Abs(v))
		}
	}
	counts := make([]int, 10)
	for _, v := range valid {
		s := strconv.FormatFloat(v, 'f', -1, 64)
		for i := 0; i < len(s); i++ {
			if s[i] >= '1' && s[i] <= '9' {
				counts[int(s[i]-'0')]++
				break
			}
		}
	}
	denom := float64(len(valid))
	if denom == 0 {
		denom = 1
	}
	var totalDev float64
	stats := make([]models.BenfordDigitStat, 0, 9)
	for d := 1; d <= 9; d++ {
		obs := float64(counts[d]) / denom
		exp := math.Log10(1.0 + 1.0/float64(d))
		dev := math.Abs(obs - exp)
		totalDev += dev
		stats = append(stats, models.BenfordDigitStat{
			Digit:           d,
			ObservedCount:   counts[d],
			ObservedPercent: math.Round(obs*1000) / 10.0,
			ExpectedPercent: math.Round(exp*1000) / 10.0,
			Deviation:       math.Round(dev*1000) / 10.0,
		})
	}
	mad := math.Round((totalDev/9.0)*10000) / 10000.0
	conf := "CLOSE"
	if mad > 0.015 {
		conf = "NON_CONFORMING"
	} else if mad > 0.012 {
		conf = "MARGINAL"
	} else if mad > 0.006 {
		conf = "ACCEPTABLE"
	}
	return stats, mad, conf
}

// ExportReconCSV writes GSTR-1 or E-Invoice reconciliation exceptions to CSV atomically.
func (s *Service) ExportReconCSV(ctx context.Context, res models.AuditReconciliationResult, outputPath string) error {
	if _, err := s.authSvc.RequireRole(); err != nil {
		return err
	}
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	_ = w.Write([]string{"Key", "Status", "Severity", "Books Inv", "Books Taxable", "Books Tax", "Portal Inv", "Portal Taxable", "Portal Tax", "Diff Taxable", "Diff Tax", "Diagnosis", "Action"})
	for _, it := range res.Items {
		var bNo, pNo string
		var bTaxable, bTax, pTaxable, pTax float64
		if it.Books != nil {
			bNo, bTaxable, bTax = it.Books.InvoiceNumber, it.Books.TaxableValue, it.Books.TotalTax
		}
		if it.Portal != nil {
			pNo, pTaxable, pTax = it.Portal.InvoiceNumber, it.Portal.TaxableValue, it.Portal.TotalTax
		}
		_ = w.Write([]string{
			it.Key, it.StatusLabel, it.Severity, bNo, fmt.Sprintf("%.2f", bTaxable), fmt.Sprintf("%.2f", bTax),
			pNo, fmt.Sprintf("%.2f", pTaxable), fmt.Sprintf("%.2f", pTax),
			fmt.Sprintf("%.2f", it.DiffTaxable), fmt.Sprintf("%.2f", it.DiffTotalTax),
			it.Diagnosis, it.Action,
		})
	}
	w.Flush()
	return writeAtomic(filepath.Clean(outputPath), buf.Bytes())
}

// ExportFindingsCSV writes Statutory CA Audit findings to CSV atomically.
func (s *Service) ExportFindingsCSV(ctx context.Context, findings []models.StatutoryFinding, outputPath string) error {
	if _, err := s.authSvc.RequireRole(); err != nil {
		return err
	}
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	_ = w.Write([]string{"Rule Code", "Category", "Severity", "Reference", "Date", "Customer", "Amount", "Tax", "Title", "Statutory Reference", "Recommendation"})
	for _, f := range findings {
		_ = w.Write([]string{
			f.RuleCode, f.CategoryLabel, f.Severity, f.ReferenceNo, f.VoucherDate, f.CustomerName,
			fmt.Sprintf("%.2f", f.Amount), fmt.Sprintf("%.2f", f.TaxAmount), f.Title, f.StatutoryReference, f.Recommendation,
		})
	}
	w.Flush()
	return writeAtomic(filepath.Clean(outputPath), buf.Bytes())
}

func loadBooksInvoices(ctx context.Context, db *sql.DB, dateFrom, dateTo string) ([]models.ReconInvoiceSide, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT i.invoice_number, i.invoice_date, c.report_name, COALESCE(c.gstin, ''),
		       COALESCE(i.place_of_supply, ''), i.status, COALESCE(i.irn, ''),
		       i.total_taxable_paise, i.total_cgst_paise, i.total_sgst_paise, i.total_igst_paise, i.total_value_paise
		FROM invoices i
		JOIN customers c ON c.id = i.customer_id
		WHERE i.invoice_date BETWEEN ? AND ?
		ORDER BY i.invoice_date ASC, i.invoice_number ASC;
	`, dateFrom, dateTo)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.ReconInvoiceSide
	for rows.Next() {
		var r models.ReconInvoiceSide
		var txP, cgP, sgP, igP, totP int64
		if err := rows.Scan(&r.InvoiceNumber, &r.InvoiceDate, &r.CustomerName, &r.CustomerGSTIN,
			&r.PlaceOfSupply, &r.Status, &r.IRN, &txP, &cgP, &sgP, &igP, &totP); err != nil {
			return nil, err
		}
		r.TaxableValue = models.PaiseToRupees(txP)
		r.CGSTValue = models.PaiseToRupees(cgP)
		r.SGSTValue = models.PaiseToRupees(sgP)
		r.IGSTValue = models.PaiseToRupees(igP)
		r.TotalTax = models.PaiseToRupees(cgP + sgP + igP)
		r.TotalValue = models.PaiseToRupees(totP)
		out = append(out, r)
	}
	return out, rows.Err()
}

func reconcileBooksVsPortal(
	auditType, dateFrom, dateTo string, tolerance float64,
	books []models.ReconInvoiceSide, portal []models.PortalInvoiceRecord,
) *models.AuditReconciliationResult {
	bMap := make(map[string]models.ReconInvoiceSide)
	pMap := make(map[string]models.PortalInvoiceRecord)
	dupB := make(map[string]bool)
	dupP := make(map[string]bool)
	allKeys := make(map[string]bool)

	for _, b := range books {
		k := NormalizeInvoiceNumber(b.InvoiceNumber)
		if k == "" {
			continue
		}
		allKeys[k] = true
		if _, ok := bMap[k]; ok {
			dupB[k] = true
		} else {
			bMap[k] = b
		}
	}
	for _, p := range portal {
		k := NormalizeInvoiceNumber(p.InvoiceNumber)
		if k == "" {
			continue
		}
		allKeys[k] = true
		if _, ok := pMap[k]; ok {
			dupP[k] = true
		} else {
			pMap[k] = p
		}
	}

	keys := make([]string, 0, len(allKeys))
	for k := range allKeys {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	res := &models.AuditReconciliationResult{
		AuditType:   auditType,
		DateFrom:    dateFrom,
		DateTo:      dateTo,
		Tolerance:   tolerance,
		GeneratedAt: time.Now().Format(time.RFC3339),
	}
	res.Metrics.TotalBooks = len(books)
	res.Metrics.TotalPortal = len(portal)

	for _, k := range keys {
		b, hasB := bMap[k]
		p, hasP := pMap[k]
		if hasB {
			res.Metrics.BooksTotalTaxable += b.TaxableValue
			res.Metrics.BooksTotalTax += b.TotalTax
		}
		if hasP {
			res.Metrics.PortalTotalTaxable += p.TaxableValue
			res.Metrics.PortalTotalTax += p.TotalTax
		}

		var bPtr *models.ReconInvoiceSide
		if hasB {
			bc := b
			bPtr = &bc
		}
		var pPtr *models.ReconInvoiceSide
		if hasP {
			pStatus := "Active"
			if p.IsCancelled {
				pStatus = "Cancelled"
			}
			pPtr = &models.ReconInvoiceSide{
				InvoiceNumber: p.InvoiceNumber, InvoiceDate: p.InvoiceDate,
				CustomerName: p.CustomerName, CustomerGSTIN: p.CustomerGSTIN,
				PlaceOfSupply: p.PlaceOfSupply, Status: pStatus, IRN: p.IRN,
				TaxableValue: p.TaxableValue, CGSTValue: p.CGSTValue, SGSTValue: p.SGSTValue,
				IGSTValue: p.IGSTValue, TotalTax: p.TotalTax, TotalValue: p.TotalValue,
			}
		}

		dTaxable := round2(b.TaxableValue - p.TaxableValue)
		dCGST := round2(b.CGSTValue - p.CGSTValue)
		dSGST := round2(b.SGSTValue - p.SGSTValue)
		dIGST := round2(b.IGSTValue - p.IGSTValue)
		dTax := round2(b.TotalTax - p.TotalTax)
		dVal := round2(b.TotalValue - p.TotalValue)

		item := models.ReconItem{
			Key: k, Books: bPtr, Portal: pPtr,
			DiffTaxable: dTaxable, DiffCGST: dCGST, DiffSGST: dSGST, DiffIGST: dIGST,
			DiffTotalTax: dTax, DiffTotalValue: dVal,
		}

		if dupB[k] || dupP[k] {
			res.Metrics.DuplicateCount++
			if auditType == "EINVOICE" {
				item.Status = "DUPLICATE_IRN"
			} else {
				item.Status = "DUPLICATE"
			}
			item.StatusLabel = "Duplicate Invoice Reference"
			item.Severity = "error"
			item.Diagnosis = fmt.Sprintf("Duplicate reference %q found in register/portal batch.", k)
			item.Action = "Remove duplicate entry before statutory filing."
		} else if hasB && !hasP {
			res.Metrics.BooksOnlyCount++
			if auditType == "EINVOICE" {
				item.Status = "PENDING_IRN_GENERATION"
				item.StatusLabel = "IRN Not Generated (Books Only)"
				item.Action = "Generate IRN on NIC IRP portal immediately (Rule 48(4))."
			} else {
				item.Status = "BOOKS_ONLY"
				item.StatusLabel = "Missing in GSTR-1 Portal"
				item.Action = "Upload invoice to GST portal Table 4A/4B."
			}
			item.Severity = "error"
			item.Diagnosis = fmt.Sprintf("Present in ERP Books (₹%.2f) but missing on GST/IRP portal.", b.TotalValue)
		} else if hasP && !hasB {
			res.Metrics.PortalOnlyCount++
			if auditType == "EINVOICE" {
				item.Status = "IRP_ONLY"
				item.StatusLabel = "In IRP Only (Missing in Books)"
			} else {
				item.Status = "GSTR1_ONLY"
				item.StatusLabel = "Missing in ERP Books"
			}
			item.Severity = "purple"
			item.Diagnosis = fmt.Sprintf("Reported on Portal (₹%.2f) without matching ERP sales invoice.", p.TotalValue)
			item.Action = "Import missing invoice into ERP or verify erroneous portal upload."
		} else if (b.Status == "Cancelled") != p.IsCancelled {
			res.Metrics.CancelledMismatch++
			item.Status = "CANCELLED_MISMATCH"
			item.StatusLabel = "Cancellation Mismatch"
			item.Severity = "error"
			item.Diagnosis = "Cancelled in one system while active in the other."
			item.Action = "Reconcile cancellation / issue GST Credit Note under Sec 34."
		} else {
			withinTol := math.Abs(dTaxable) <= tolerance && math.Abs(dTax) <= tolerance
			headConflict := (b.IGSTValue > 0 && p.CGSTValue > 0) || (p.IGSTValue > 0 && b.CGSTValue > 0)
			if auditType == "EINVOICE" && withinTol && !headConflict && IsValidIRN(p.IRN) && !IsValidIRN(b.IRN) {
				res.Metrics.IRNMissingInBooks++
				item.Status = "IRN_MISSING_IN_BOOKS"
				item.StatusLabel = "IRN Pending ERP Sync"
				item.Severity = "info"
				item.Diagnosis = "Valid 64-char IRN exists on IRP but is missing on ERP invoice record."
				item.Action = "Sync IRN back to ERP for QR code tax invoice compliance."
			} else if withinTol && !headConflict {
				res.Metrics.MatchedCount++
				item.Status = "MATCHED"
				item.StatusLabel = "Matched"
				item.Severity = "success"
				item.Diagnosis = fmt.Sprintf("Reconciled within tolerance (±₹%.2f).", tolerance)
				item.Action = "None required."
			} else if math.Abs(dTaxable) > tolerance {
				res.Metrics.MismatchCount++
				item.Status = "VALUE_MISMATCH"
				item.StatusLabel = "Taxable Value Mismatch"
				item.Severity = "warning"
				item.Diagnosis = fmt.Sprintf("Taxable variance of ₹%.2f (Books vs Portal).", dTaxable)
				item.Action = "Inspect line quantity/rate differences or file Table 9A amendment."
			} else {
				res.Metrics.MismatchCount++
				if auditType == "EINVOICE" {
					item.Status = "GST_MISMATCH"
				} else {
					item.Status = "TAX_MISMATCH"
				}
				item.StatusLabel = "Tax / Head Mismatch"
				item.Severity = "warning"
				item.Diagnosis = fmt.Sprintf("GST variance of ₹%.2f (CGST/SGST vs IGST conflict or rate diff).", dTax)
				item.Action = "Verify customer POS and tax rate slab."
			}
		}
		res.Items = append(res.Items, item)
	}

	res.Metrics.BooksTotalTaxable = round2(res.Metrics.BooksTotalTaxable)
	res.Metrics.BooksTotalTax = round2(res.Metrics.BooksTotalTax)
	res.Metrics.PortalTotalTaxable = round2(res.Metrics.PortalTotalTaxable)
	res.Metrics.PortalTotalTax = round2(res.Metrics.PortalTotalTax)
	res.Metrics.NetVariance = round2((res.Metrics.BooksTotalTaxable + res.Metrics.BooksTotalTax) - (res.Metrics.PortalTotalTaxable + res.Metrics.PortalTotalTax))
	if len(res.Items) > 0 {
		res.Metrics.ComplianceScore = round2((float64(res.Metrics.MatchedCount) / float64(len(res.Items))) * 100.0)
	}
	return res
}

func loadPortalFile(filePath, mode string) ([]models.PortalInvoiceRecord, error) {
	ext := strings.ToLower(filepath.Ext(filePath))
	if ext == ".json" {
		raw, err := os.ReadFile(filePath)
		if err != nil {
			return nil, apperrors.Wrap(apperrors.CodeValidation, "failed reading portal JSON file", err)
		}
		if mode == "EINVOICE" {
			return parseEInvoiceJSON(raw)
		}
		return parseGSTR1JSON(raw)
	}
	rows, err := spreadsheet.ReadRows(filePath)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeValidation, "failed reading portal spreadsheet", err)
	}
	return parsePortalTabularRows(rows)
}

func parseGSTR1JSON(raw []byte) ([]models.PortalInvoiceRecord, error) {
	var root any
	if err := json.Unmarshal(raw, &root); err != nil {
		return nil, apperrors.Wrap(apperrors.CodeValidation, "invalid GSTR-1 JSON", err)
	}
	var out []models.PortalInvoiceRecord
	obj, _ := root.(map[string]any)
	if obj != nil {
		for _, sec := range []string{"b2b", "b2cl", "b2cs", "cdnr", "exp"} {
			if grp, ok := obj[sec].([]any); ok {
				for _, partyAny := range grp {
					party, _ := partyAny.(map[string]any)
					if party == nil {
						continue
					}
					ctin := strVal(party, "ctin", "buyer_gstin")
					cpty := strVal(party, "cpty", "trade_name", "legal_name")
					invList := sliceVal(party, "inv", "nt")
					if len(invList) == 0 {
						invList = []any{party}
					}
					for _, invAny := range invList {
						inv, _ := invAny.(map[string]any)
						if inv == nil {
							continue
						}
						inNo := strVal(inv, "inum", "nt_num", "invoice_number")
						if inNo == "" {
							continue
						}
						tx, cg, sg, ig, cs := extractGSTR1Taxes(inv)
						totTax := cg + sg + ig + cs
						val := numVal(inv, "val", "invoice_val")
						if val == 0 {
							val = tx + totTax
						}
						flag := strings.ToUpper(strVal(inv, "flag", "status"))
						out = append(out, models.PortalInvoiceRecord{
							InvoiceNumber: inNo, InvoiceDate: strVal(inv, "idt", "nt_dt", "invoice_date"),
							CustomerGSTIN: ctin, CustomerName: cpty, PlaceOfSupply: strVal(inv, "pos", "place_of_supply"),
							TaxableValue: round2(tx), CGSTValue: round2(cg), SGSTValue: round2(sg), IGSTValue: round2(ig),
							CessValue: round2(cs), TotalTax: round2(totTax), TotalValue: round2(val),
							IRN: strVal(inv, "irn"), Section: sec, IsCancelled: flag == "D" || flag == "CANCELLED",
						})
					}
				}
			}
		}
	} else if arr, ok := root.([]any); ok {
		for _, item := range arr {
			if m, _ := item.(map[string]any); m != nil {
				inNo := strVal(m, "inum", "invoice_number")
				if inNo == "" {
					continue
				}
				tx, cg, sg, ig, cs := extractGSTR1Taxes(m)
				out = append(out, models.PortalInvoiceRecord{
					InvoiceNumber: inNo, InvoiceDate: strVal(m, "idt", "invoice_date"),
					CustomerGSTIN: strVal(m, "ctin", "buyer_gstin"), CustomerName: strVal(m, "cpty", "customer_name"),
					TaxableValue: round2(tx), CGSTValue: round2(cg), SGSTValue: round2(sg), IGSTValue: round2(ig),
					CessValue: round2(cs), TotalTax: round2(cg + sg + ig + cs), TotalValue: round2(numVal(m, "val", "total_value")),
				})
			}
		}
	}
	return out, nil
}

func extractGSTR1Taxes(inv map[string]any) (tx, cg, sg, ig, cs float64) {
	if items := sliceVal(inv, "itms"); len(items) > 0 {
		for _, itAny := range items {
			it, _ := itAny.(map[string]any)
			if det, ok := it["itm_det"].(map[string]any); ok {
				it = det
			}
			tx += numVal(it, "txval")
			cg += numVal(it, "camt")
			sg += numVal(it, "samt")
			ig += numVal(it, "iamt")
			cs += numVal(it, "csamt")
		}
		return
	}
	return numVal(inv, "txval", "taxable_value"), numVal(inv, "camt", "cgst"), numVal(inv, "samt", "sgst"), numVal(inv, "iamt", "igst"), numVal(inv, "csamt", "cess")
}

func parseEInvoiceJSON(raw []byte) ([]models.PortalInvoiceRecord, error) {
	var root any
	if err := json.Unmarshal(raw, &root); err != nil {
		return nil, apperrors.Wrap(apperrors.CodeValidation, "invalid E-Invoice JSON", err)
	}
	var docs []any
	switch v := root.(type) {
	case []any:
		docs = v
	case map[string]any:
		if arr := sliceVal(v, "documents", "data", "records"); len(arr) > 0 {
			docs = arr
		} else {
			docs = []any{v}
		}
	}
	var out []models.PortalInvoiceRecord
	for _, dAny := range docs {
		d, _ := dAny.(map[string]any)
		if d == nil {
			continue
		}
		docDtls := mapVal(d, "DocDtls", "doc_dtls")
		if docDtls == nil {
			docDtls = d
		}
		invNo := strVal(docDtls, "No", "no", "DocNo", "doc_no", "invoice_number")
		if invNo == "" {
			continue
		}
		buyer := mapVal(d, "BuyerDtls", "buyer_dtls", "buyer")
		vals := mapVal(d, "ValDtls", "val_dtls", "val")
		tx := numVal(vals, "AssVal", "ass_val")
		cg := numVal(vals, "CgstVal", "cgst_val")
		sg := numVal(vals, "SgstVal", "sgst_val")
		ig := numVal(vals, "IgstVal", "igst_val")
		cs := numVal(vals, "CesVal", "ces_val")
		tot := numVal(vals, "TotInvVal", "tot_inv_val")
		if tot == 0 {
			tot = tx + cg + sg + ig + cs
		}
		st := strings.ToUpper(strVal(d, "Status", "status"))
		out = append(out, models.PortalInvoiceRecord{
			InvoiceNumber: invNo, InvoiceDate: strVal(docDtls, "Dt", "dt", "invoice_date"),
			CustomerGSTIN: strVal(buyer, "Gstin", "gstin", "ctin"), CustomerName: strVal(buyer, "LglNm", "lgl_nm", "name"),
			PlaceOfSupply: strVal(buyer, "Pos", "pos"),
			TaxableValue:  round2(tx), CGSTValue: round2(cg), SGSTValue: round2(sg), IGSTValue: round2(ig),
			CessValue: round2(cs), TotalTax: round2(cg + sg + ig + cs), TotalValue: round2(tot),
			IRN: strVal(d, "Irn", "irn", "IRN"), AckNo: strVal(d, "AckNo", "ack_no"), AckDate: strVal(d, "AckDt", "ack_date"),
			IsCancelled: st == "CNL" || st == "CANCELLED",
		})
	}
	return out, nil
}

func parsePortalTabularRows(rows [][]string) ([]models.PortalInvoiceRecord, error) {
	if len(rows) < 2 {
		return nil, apperrors.New(apperrors.CodeValidation, "portal CSV/Excel contains no data rows")
	}
	hdrIdx := 0
	for i := 0; i < len(rows) && i < 10; i++ {
		joined := strings.ToLower(strings.Join(rows[i], " "))
		if strings.Contains(joined, "invoice") || strings.Contains(joined, "doc no") || strings.Contains(joined, "taxable") {
			hdrIdx = i
			break
		}
	}
	col := map[string]int{"inv": -1, "date": -1, "gstin": -1, "name": -1, "pos": -1, "tx": -1, "cg": -1, "sg": -1, "ig": -1, "tot": -1, "irn": -1, "status": -1}
	for i, h := range rows[hdrIdx] {
		n := strings.ToLower(strings.TrimSpace(h))
		switch {
		case strings.Contains(n, "invoice no") || strings.Contains(n, "invoice number") || n == "inum" || strings.Contains(n, "doc no"):
			col["inv"] = i
		case strings.Contains(n, "date"):
			col["date"] = i
		case strings.Contains(n, "gstin"):
			col["gstin"] = i
		case strings.Contains(n, "name") || strings.Contains(n, "receiver"):
			col["name"] = i
		case strings.Contains(n, "place of supply") || n == "pos":
			col["pos"] = i
		case strings.Contains(n, "taxable"):
			col["tx"] = i
		case strings.Contains(n, "cgst") || strings.Contains(n, "central"):
			col["cg"] = i
		case strings.Contains(n, "sgst") || strings.Contains(n, "state"):
			col["sg"] = i
		case strings.Contains(n, "igst") || strings.Contains(n, "integrated"):
			col["ig"] = i
		case strings.Contains(n, "invoice value") || strings.Contains(n, "total value"):
			col["tot"] = i
		case n == "irn" || strings.Contains(n, "irn"):
			col["irn"] = i
		case strings.Contains(n, "status") || strings.Contains(n, "flag"):
			col["status"] = i
		}
	}
	if col["inv"] < 0 {
		return nil, apperrors.New(apperrors.CodeValidation, "portal CSV/Excel missing Invoice Number / Doc No column")
	}
	agg := make(map[string]*models.PortalInvoiceRecord)
	var order []string
	for _, r := range rows[hdrIdx+1:] {
		rawNo := strings.TrimSpace(cellAt(r, col["inv"]))
		if rawNo == "" {
			continue
		}
		k := NormalizeInvoiceNumber(rawNo)
		tx := parseNumCell(cellAt(r, col["tx"]))
		cg := parseNumCell(cellAt(r, col["cg"]))
		sg := parseNumCell(cellAt(r, col["sg"]))
		ig := parseNumCell(cellAt(r, col["ig"]))
		tot := parseNumCell(cellAt(r, col["tot"]))
		if tot == 0 {
			tot = tx + cg + sg + ig
		}
		st := strings.ToUpper(cellAt(r, col["status"]))
		if ex, ok := agg[k]; ok {
			ex.TaxableValue = round2(ex.TaxableValue + tx)
			ex.CGSTValue = round2(ex.CGSTValue + cg)
			ex.SGSTValue = round2(ex.SGSTValue + sg)
			ex.IGSTValue = round2(ex.IGSTValue + ig)
			ex.TotalTax = round2(ex.CGSTValue + ex.SGSTValue + ex.IGSTValue)
			if tot > ex.TotalValue {
				ex.TotalValue = round2(tot)
			}
			continue
		}
		order = append(order, k)
		agg[k] = &models.PortalInvoiceRecord{
			InvoiceNumber: rawNo, InvoiceDate: cellAt(r, col["date"]),
			CustomerGSTIN: cellAt(r, col["gstin"]), CustomerName: cellAt(r, col["name"]),
			PlaceOfSupply: cellAt(r, col["pos"]),
			TaxableValue:  round2(tx), CGSTValue: round2(cg), SGSTValue: round2(sg), IGSTValue: round2(ig),
			TotalTax: round2(cg + sg + ig), TotalValue: round2(tot),
			IRN: cellAt(r, col["irn"]), IsCancelled: strings.Contains(st, "CAN") || strings.Contains(st, "DEL"),
		}
	}
	out := make([]models.PortalInvoiceRecord, 0, len(order))
	for _, k := range order {
		out = append(out, *agg[k])
	}
	return out, nil
}

func extractStatePrefix(pos, gstin string) string {
	for _, src := range []string{pos, gstin} {
		s := strings.TrimSpace(src)
		if len(s) >= 2 && s[0] >= '0' && s[0] <= '9' && s[1] >= '0' && s[1] <= '9' {
			return s[:2]
		}
	}
	return ""
}

func strVal(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k]; ok && v != nil {
			return strings.TrimSpace(fmt.Sprintf("%v", v))
		}
	}
	return ""
}

func numVal(m map[string]any, keys ...string) float64 {
	if m == nil {
		return 0
	}
	for _, k := range keys {
		if v, ok := m[k]; ok && v != nil {
			switch n := v.(type) {
			case float64:
				return n
			case int64:
				return float64(n)
			case string:
				return parseNumCell(n)
			}
		}
	}
	return 0
}

func sliceVal(m map[string]any, keys ...string) []any {
	for _, k := range keys {
		if arr, ok := m[k].([]any); ok {
			return arr
		}
	}
	return nil
}

func mapVal(m map[string]any, keys ...string) map[string]any {
	for _, k := range keys {
		if sub, ok := m[k].(map[string]any); ok {
			return sub
		}
	}
	return nil
}

func cellAt(r []string, idx int) string {
	if idx < 0 || idx >= len(r) {
		return ""
	}
	return strings.TrimSpace(r[idx])
}

func parseNumCell(s string) float64 {
	clean := strings.ReplaceAll(strings.TrimSpace(s), ",", "")
	v, _ := strconv.ParseFloat(clean, 64)
	return v
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100.0
}

func writeAtomic(destPath string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(destPath), 0o700); err != nil {
		return err
	}
	tmp := destPath + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, destPath)
}
