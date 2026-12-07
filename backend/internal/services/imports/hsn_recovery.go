package imports

import (
	"context"
	"fmt"
	"strings"

	"salesmonitor/backend/internal/domain/models"
)

// RecoverHSNFromSpreadsheet implements the deterministic 3-tier HSN recovery algorithm:
// Tier 1: (part_code + quantity_e4 + assessable_paise)
// Tier 2: (part_code) unambiguous single HSN
// Tier 3: (quantity_e4 + assessable_paise) unambiguous single HSN
// Strictly leaves unmatched rows NULL — never assigns a hardcoded fallback HSN.
func (s *Service) RecoverHSNFromSpreadsheet(ctx context.Context, filePath string, templateID int64) (*models.HSNRecoveryReport, error) {
	actor, err := s.authSvc.RequireRole(models.RoleAdmin, models.RoleAccountant)
	if err != nil {
		return nil, err
	}
	handle, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	tpl, err := s.loadTemplate(ctx, handle.DB, templateID)
	if err != nil {
		return nil, err
	}
	parsed, err := parseSalesSpreadsheet(filePath, tpl)
	if err != nil {
		return nil, err
	}

	type k1 struct {
		part string
		qty  int64
		ass  int64
	}
	type k3 struct {
		qty int64
		ass int64
	}

	tier1Map := make(map[k1]map[string]struct{})
	tier2Map := make(map[string]map[string]struct{})
	tier3Map := make(map[k3]map[string]struct{})

	for _, ln := range parsed.Lines {
		hsn := strings.TrimSpace(ln.HSNCode)
		if hsn == "" {
			continue
		}
		key1 := k1{part: ln.PartCode, qty: ln.QuantityE4, ass: ln.AssessablePaise}
		if tier1Map[key1] == nil {
			tier1Map[key1] = make(map[string]struct{})
		}
		tier1Map[key1][hsn] = struct{}{}

		if tier2Map[ln.PartCode] == nil {
			tier2Map[ln.PartCode] = make(map[string]struct{})
		}
		tier2Map[ln.PartCode][hsn] = struct{}{}

		key3 := k3{qty: ln.QuantityE4, ass: ln.AssessablePaise}
		if tier3Map[key3] == nil {
			tier3Map[key3] = make(map[string]struct{})
		}
		tier3Map[key3][hsn] = struct{}{}
	}

	pickUnique := func(m map[string]struct{}) (string, bool) {
		if len(m) != 1 {
			return "", false
		}
		for k := range m {
			return k, true
		}
		return "", false
	}

	tx, err := handle.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	rows, err := tx.QueryContext(ctx, `
		SELECT id, part_code, quantity_e4, assessable_paise
		FROM invoice_items
		WHERE hsn_code IS NULL OR TRIM(hsn_code) = '';
	`)
	if err != nil {
		return nil, err
	}

	type missingRow struct {
		id   int64
		part string
		qty  int64
		ass  int64
	}
	var missing []missingRow
	for rows.Next() {
		var r missingRow
		if err := rows.Scan(&r.id, &r.part, &r.qty, &r.ass); err != nil {
			_ = rows.Close()
			return nil, err
		}
		missing = append(missing, r)
	}
	_ = rows.Close()

	report := &models.HSNRecoveryReport{ScannedMissing: len(missing)}
	for _, m := range missing {
		var matched string
		if h, ok := pickUnique(tier1Map[k1{part: m.part, qty: m.qty, ass: m.ass}]); ok {
			matched = h
			report.Tier1Exact++
		} else if h, ok := pickUnique(tier2Map[m.part]); ok {
			matched = h
			report.Tier2Part++
		} else if h, ok := pickUnique(tier3Map[k3{qty: m.qty, ass: m.ass}]); ok {
			matched = h
			report.Tier3Amount++
		} else {
			report.UnmatchedRows++
			continue
		}

		if err := ensureHSNTx(ctx, tx, matched, "NOS", 1800); err != nil {
			return nil, err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE invoice_items SET hsn_code = ? WHERE id = ?;", matched, m.id); err != nil {
			return nil, err
		}
		report.UpdatedRows++
	}

	_, _ = tx.ExecContext(ctx, `
		INSERT INTO audit_log (actor_user_id, actor_username, user_action, table_name, record_id, new_value)
		VALUES (?, ?, 'HSN_RECOVERY_EXECUTED', 'invoice_items', 'batch', ?);
	`, actor.UserID, actor.Username, fmt.Sprintf("scanned=%d updated=%d unmatched=%d", report.ScannedMissing, report.UpdatedRows, report.UnmatchedRows))

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return report, nil
}
