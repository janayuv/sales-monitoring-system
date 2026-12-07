package imports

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
	"salesmonitor/backend/internal/platform/spreadsheet"
	invrepo "salesmonitor/backend/internal/repositories/invoices"

	"github.com/google/uuid"
)

// Service orchestrates configurable Excel/CSV templates, ERP sales preview/Append/ReSync imports, and batch rollback.
type Service struct {
	dbMgr   *connection.Manager
	authSvc *auth.Service
}

// NewService constructs the Import service.
func NewService(dbMgr *connection.Manager, authSvc *auth.Service) *Service {
	return &Service{dbMgr: dbMgr, authSvc: authSvc}
}

func (s *Service) ListTemplates(ctx context.Context) ([]models.ImportTemplate, error) {
	if _, err := s.authSvc.RequireRole(); err != nil {
		return nil, err
	}
	handle, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	rows, err := handle.DB.QueryContext(ctx, `
		SELECT id, template_name, source_type, header_row_index, data_start_row_index
		FROM import_templates ORDER BY id ASC;
	`)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed listing import templates", err)
	}
	defer rows.Close()

	var list []models.ImportTemplate
	for rows.Next() {
		var t models.ImportTemplate
		if err := rows.Scan(&t.ID, &t.TemplateName, &t.SourceType, &t.HeaderRowIndex, &t.DataStartRowIndex); err != nil {
			return nil, err
		}
		list = append(list, t)
	}
	_ = rows.Close()

	for i := range list {
		mRows, err := handle.DB.QueryContext(ctx, `
			SELECT id, template_id, source_column, target_field, is_required
			FROM import_template_mappings WHERE template_id = ? ORDER BY id ASC;
		`, list[i].ID)
		if err != nil {
			return nil, err
		}
		for mRows.Next() {
			var m models.ImportTemplateMapping
			var req int
			if err := mRows.Scan(&m.ID, &m.TemplateID, &m.SourceColumn, &m.TargetField, &req); err != nil {
				_ = mRows.Close()
				return nil, err
			}
			m.IsRequired = req == 1
			list[i].Mappings = append(list[i].Mappings, m)
		}
		_ = mRows.Close()
	}
	return list, nil
}

// CanonicalTargetFields returns all supported target fields in display/priority order.
func CanonicalTargetFields() []models.TargetFieldSpec {
	return []models.TargetFieldSpec{
		{
			Key: "invoice_number", Label: "Invoice Number", Required: true,
			Description:    "Unique GST invoice identifier (MEIS: Invno)",
			DefaultAliases: []string{"invno", "inv no", "invoice no", "invoice_number", "bill no"},
		},
		{
			Key: "invoice_date", Label: "Invoice Date", Required: true,
			Description:    "Invoice date in YYYY-MM-DD, DD-MM-YYYY, or Excel serial format (MEIS: IO_DATE)",
			DefaultAliases: []string{"io_date", "invoice date", "inv date", "invoice_date", "date"},
		},
		{
			Key: "customer_code", Label: "Customer Code", Required: true,
			Description:    "ERP customer code (MEIS: cust_cde)",
			DefaultAliases: []string{"cust_cde", "cust code", "customer code", "customer_code", "party code"},
		},
		{
			Key: "customer_name", Label: "Customer Name", Required: false,
			Description:    "Defaults to Customer Code when omitted (MEIS: cust_name)",
			DefaultAliases: []string{"cust_name", "cust name", "customer name", "customer_name", "party name", "customer"},
		},
		{
			Key: "part_code", Label: "Part Code", Required: true,
			Description:    "Customer/part SKU identifier (MEIS: prod_cust_no)",
			DefaultAliases: []string{"prod_cust_no", "part code", "part no", "part_code", "item code", "prod_cde"},
		},
		{
			Key: "part_name", Label: "Part Name / Description", Required: false,
			Description:    "Line item description (MEIS: prod_name_ko)",
			DefaultAliases: []string{"prod_name_ko", "part name", "part description", "part_name", "item description", "description"},
		},
		{
			Key: "hsn_code", Label: "HSN / Tariff Code", Required: false,
			Description:    "Tariff or HSN code; left NULL when omitted (MEIS: tariff_code)",
			DefaultAliases: []string{"tariff_code", "tariff", "hsn code", "hsn_code", "hsn", "hsn/sac"},
		},
		{
			Key: "uom_code", Label: "UOM", Required: false,
			Description:    "Unit of measurement; defaults to NOS when omitted",
			DefaultAliases: []string{"uom", "uom_code", "unit"},
		},
		{
			Key: "quantity", Label: "Quantity", Required: true,
			Description:    "Invoiced quantity (> 0) (MEIS: io_qty)",
			DefaultAliases: []string{"io_qty", "quantity", "qty"},
		},
		{
			Key: "rate_pre_unit", Label: "Rate Per Unit", Required: true,
			Description:    "Unit price before tax (MEIS: rate_pre_unit / Bas Price)",
			DefaultAliases: []string{"rate_pre_unit", "bas price", "rate", "unit rate", "price"},
		},
		{
			Key: "assessable_value", Label: "Assessable / Taxable Value", Required: false,
			Description:    "Auto-calculated as Qty × Rate when omitted or 0 (MEIS: ASSESSABLE_VALUE)",
			DefaultAliases: []string{"assessable_value", "ass val", "taxable value", "assessable value", "taxable"},
		},
		{
			Key: "cgst_rate", Label: "CGST %", Required: false,
			Description:    "CGST rate percentage (MEIS: CGST_RATE)",
			DefaultAliases: []string{"cgst_rate", "cgst %", "cgst rate"},
		},
		{
			Key: "sgst_rate", Label: "SGST %", Required: false,
			Description:    "SGST rate percentage (MEIS: SGST_RATE)",
			DefaultAliases: []string{"sgst_rate", "sgst %", "sgst rate"},
		},
		{
			Key: "igst_rate", Label: "IGST %", Required: false,
			Description:    "IGST rate percentage (MEIS: IGST_RATE)",
			DefaultAliases: []string{"igst_rate", "igst %", "igst rate"},
		},
		{
			Key: "supplier_code", Label: "Supplier Code", Required: false,
			Description:    "Optional supplier code",
			DefaultAliases: []string{"supplier code", "supplier_code", "vendor code"},
		},
		{
			Key: "supplier_name", Label: "Supplier Name", Required: false,
			Description:    "Optional supplier name",
			DefaultAliases: []string{"supplier name", "supplier_name", "vendor name"},
		},
		{
			Key: "place_of_supply", Label: "Place of Supply", Required: false,
			Description:    "Optional GST state / place of supply",
			DefaultAliases: []string{"place of supply", "place_of_supply", "pos", "state code"},
		},
	}
}

func validateTemplateConfig(tpl models.ImportTemplate) error {
	if tpl.HeaderRowIndex < 1 || tpl.DataStartRowIndex <= tpl.HeaderRowIndex {
		return apperrors.New(apperrors.CodeValidation, "data_start_row_index must be greater than header_row_index (>= 1)")
	}
	seenTargets := make(map[string]string)
	for _, m := range tpl.Mappings {
		src := strings.TrimSpace(m.SourceColumn)
		tgt := strings.TrimSpace(m.TargetField)
		if src == "" || tgt == "" {
			continue
		}
		if prevSrc, dup := seenTargets[tgt]; dup {
			return apperrors.New(apperrors.CodeValidation, fmt.Sprintf("duplicate mapping for target field %q (%q and %q)", tgt, prevSrc, src))
		}
		seenTargets[tgt] = src
	}
	return nil
}

func sanitizeCell(raw string) string {
	norm := strings.ReplaceAll(strings.ReplaceAll(raw, "\r\n", "\n"), "\r", "\n")
	parts := strings.Split(norm, "\n")
	var clean []string
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			clean = append(clean, t)
		}
	}
	if len(clean) == 0 {
		return ""
	}
	allSame := true
	for i := 1; i < len(clean); i++ {
		if !strings.EqualFold(clean[i], clean[0]) {
			allSame = false
			break
		}
	}
	if allSame {
		return clean[0]
	}
	return strings.Join(strings.Fields(strings.Join(clean, " ")), " ")
}

// SaveTemplate creates or updates an import template and its column mappings.
func (s *Service) SaveTemplate(ctx context.Context, tpl models.ImportTemplate) (*models.ImportTemplate, error) {
	actor, err := s.authSvc.RequireRole(models.RoleAdmin, models.RoleAccountant)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(tpl.TemplateName) == "" {
		return nil, apperrors.New(apperrors.CodeValidation, "template name is required")
	}
	if err := validateTemplateConfig(tpl); err != nil {
		return nil, err
	}
	handle, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}

	tx, err := handle.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	if tpl.SourceType == "" {
		tpl.SourceType = "erp_sales_report"
	}

	if tpl.ID <= 0 {
		res, err := tx.ExecContext(ctx, `
			INSERT INTO import_templates (template_name, source_type, header_row_index, data_start_row_index)
			VALUES (?, ?, ?, ?);
		`, strings.TrimSpace(tpl.TemplateName), tpl.SourceType, tpl.HeaderRowIndex, tpl.DataStartRowIndex)
		if err != nil {
			return nil, apperrors.Wrap(apperrors.CodeConflict, "failed creating import template", err)
		}
		tpl.ID, _ = res.LastInsertId()
	} else {
		res, err := tx.ExecContext(ctx, `
			UPDATE import_templates SET template_name = ?, header_row_index = ?, data_start_row_index = ? WHERE id = ?;
		`, strings.TrimSpace(tpl.TemplateName), tpl.HeaderRowIndex, tpl.DataStartRowIndex, tpl.ID)
		if err != nil {
			return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed updating import template", err)
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return nil, apperrors.New(apperrors.CodeNotFound, "import template not found")
		}
		if _, err := tx.ExecContext(ctx, "DELETE FROM import_template_mappings WHERE template_id = ?;", tpl.ID); err != nil {
			return nil, err
		}
	}

	for _, m := range tpl.Mappings {
		req := 0
		if m.IsRequired {
			req = 1
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO import_template_mappings (template_id, source_column, target_field, is_required)
			VALUES (?, ?, ?, ?);
		`, tpl.ID, strings.TrimSpace(m.SourceColumn), strings.TrimSpace(m.TargetField), req); err != nil {
			return nil, err
		}
	}

	_, _ = tx.ExecContext(ctx, `
		INSERT INTO audit_log (actor_user_id, actor_username, user_action, table_name, record_id, new_value)
		VALUES (?, ?, 'IMPORT_TEMPLATE_SAVED', 'import_templates', ?, ?);
	`, actor.UserID, actor.Username, fmt.Sprintf("%d", tpl.ID), tpl.TemplateName)

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &tpl, nil
}

// DeleteTemplate deletes a user-created custom import template (ID > 2).
func (s *Service) DeleteTemplate(ctx context.Context, templateID int64) error {
	actor, err := s.authSvc.RequireRole(models.RoleAdmin, models.RoleAccountant)
	if err != nil {
		return err
	}
	if templateID <= 2 {
		return apperrors.New(apperrors.CodeValidation, "built-in import templates cannot be deleted")
	}
	handle, err := s.dbMgr.Active()
	if err != nil {
		return err
	}

	var name string
	err = handle.DB.QueryRowContext(ctx, "SELECT template_name FROM import_templates WHERE id = ?;", templateID).Scan(&name)
	if err == sql.ErrNoRows {
		return apperrors.New(apperrors.CodeNotFound, "import template not found")
	}
	if err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "failed looking up import template", err)
	}

	tx, err := handle.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, "DELETE FROM import_templates WHERE id = ?;", templateID); err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "failed deleting import template", err)
	}
	_, _ = tx.ExecContext(ctx, `
		INSERT INTO audit_log (actor_user_id, actor_username, user_action, table_name, record_id, old_value)
		VALUES (?, ?, 'IMPORT_TEMPLATE_DELETED', 'import_templates', ?, ?);
	`, actor.UserID, actor.Username, fmt.Sprintf("%d", templateID), name)

	return tx.Commit()
}

// InspectSpreadsheetHeaders reads detected headers and sample data values from a file and suggests column mappings.
func (s *Service) InspectSpreadsheetHeaders(ctx context.Context, filePath string, headerRowIndex int, dataStartRowIndex int, templateID int64) (*models.SpreadsheetInspection, error) {
	if _, err := s.authSvc.RequireRole(models.RoleAdmin, models.RoleAccountant); err != nil {
		return nil, err
	}
	handle, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}

	var tpl *models.ImportTemplate
	if templateID > 0 {
		loaded, loadErr := s.loadTemplate(ctx, handle.DB, templateID)
		if loadErr != nil {
			return nil, loadErr
		}
		tpl = loaded
	} else {
		tpl = &models.ImportTemplate{HeaderRowIndex: 1, DataStartRowIndex: 2}
	}

	if headerRowIndex <= 0 {
		headerRowIndex = tpl.HeaderRowIndex
		if headerRowIndex <= 0 {
			headerRowIndex = 1
		}
	}
	if dataStartRowIndex <= 0 {
		if tpl.DataStartRowIndex > headerRowIndex {
			dataStartRowIndex = tpl.DataStartRowIndex
		} else {
			dataStartRowIndex = headerRowIndex + 1
		}
	}
	if headerRowIndex < 1 || dataStartRowIndex <= headerRowIndex {
		return nil, apperrors.New(apperrors.CodeValidation, "data_start_row_index must be greater than header_row_index (>= 1)")
	}

	clean, _, rows, err := readValidatedSpreadsheetRows(filePath, false)
	if err != nil {
		return nil, err
	}
	hdrIdx := headerRowIndex - 1
	if hdrIdx < 0 || hdrIdx >= len(rows) {
		return nil, apperrors.New(apperrors.CodeValidation, "header row index exceeds spreadsheet rows")
	}
	startIdx := dataStartRowIndex - 1

	headers := make([]models.SpreadsheetHeaderColumn, 0)
	actualByLower := make(map[string]string)
	sampleLimitRow := startIdx + 50
	if sampleLimitRow > len(rows) {
		sampleLimitRow = len(rows)
	}

	for colIdx, rawHdr := range rows[hdrIdx] {
		name := sanitizeCell(rawHdr)
		if name == "" {
			continue
		}
		lower := strings.ToLower(name)
		if _, dup := actualByLower[lower]; !dup {
			actualByLower[lower] = name
		}

		samples := make([]string, 0)
		seenSample := make(map[string]bool)
		for r := startIdx; r < sampleLimitRow && len(samples) < 3; r++ {
			if colIdx >= len(rows[r]) {
				continue
			}
			val := sanitizeCell(rows[r][colIdx])
			if val == "" || seenSample[val] {
				continue
			}
			seenSample[val] = true
			samples = append(samples, val)
		}

		headers = append(headers, models.SpreadsheetHeaderColumn{
			Index:        colIdx,
			Name:         name,
			SampleValues: samples,
		})
	}

	tplSourceByTarget := make(map[string]string)
	hasTplEntry := make(map[string]bool)
	for _, m := range tpl.Mappings {
		tgt := strings.TrimSpace(m.TargetField)
		if tgt == "" {
			continue
		}
		hasTplEntry[tgt] = true
		tplSourceByTarget[tgt] = sanitizeCell(m.SourceColumn)
	}

	targetSpecs := CanonicalTargetFields()
	suggestedMap := make(map[string]string)
	claimedHeader := make(map[string]bool)
	explicitlySkipped := make(map[string]bool)

	for _, spec := range targetSpecs {
		if !hasTplEntry[spec.Key] {
			continue
		}
		src := tplSourceByTarget[spec.Key]
		if src == "" {
			explicitlySkipped[spec.Key] = true
			suggestedMap[spec.Key] = ""
			continue
		}
		if actual, ok := actualByLower[strings.ToLower(src)]; ok {
			suggestedMap[spec.Key] = actual
			claimedHeader[actual] = true
		}
	}

	for _, spec := range targetSpecs {
		if _, done := suggestedMap[spec.Key]; done || explicitlySkipped[spec.Key] {
			continue
		}
		for _, alias := range spec.DefaultAliases {
			if actual, ok := actualByLower[alias]; ok && !claimedHeader[actual] {
				suggestedMap[spec.Key] = actual
				claimedHeader[actual] = true
				break
			}
		}
	}

	suggested := make([]models.ImportTemplateMapping, 0, len(targetSpecs))
	for _, spec := range targetSpecs {
		suggested = append(suggested, models.ImportTemplateMapping{
			TemplateID:   tpl.ID,
			SourceColumn: suggestedMap[spec.Key],
			TargetField:  spec.Key,
			IsRequired:   spec.Required,
		})
	}

	unmapped := make([]string, 0)
	for _, h := range headers {
		if !claimedHeader[h.Name] {
			unmapped = append(unmapped, h.Name)
		}
	}

	return &models.SpreadsheetInspection{
		FileName:          filepath.Base(clean),
		TotalRows:         len(rows),
		HeaderRowIndex:    headerRowIndex,
		DataStartRowIndex: dataStartRowIndex,
		Headers:           headers,
		TargetFields:      targetSpecs,
		SuggestedMappings: suggested,
		UnmappedColumns:   unmapped,
	}, nil
}

type parsedSalesLine struct {
	RowNumber       int
	InvoiceNumber   string
	InvoiceDate     string
	CustomerCode    string
	CustomerName    string
	SupplierCode    string
	SupplierName    string
	PlaceOfSupply   string
	PartCode        string
	PartName        string
	HSNCode         string
	UOMCode         string
	QuantityE4      int64
	RateE4          int64
	AssessablePaise int64
	CGSTBps         int64
	CGSTPaise       int64
	SGSTBps         int64
	SGSTPaise       int64
	IGSTBps         int64
	IGSTPaise       int64
	TotalPaise      int64
}

type parsedSalesFile struct {
	FileHash string
	Lines    []parsedSalesLine
	Errors   []models.ImportValidationIssue
	Warnings []models.ImportValidationIssue
}

// PreviewSalesImport parses an ERP Excel/CSV file, checks duplicate SHA-256 history, and returns row validation results.
func (s *Service) PreviewSalesImport(ctx context.Context, filePath string, templateID int64) (*models.ImportPreview, error) {
	if _, err := s.authSvc.RequireRole(models.RoleAdmin, models.RoleAccountant); err != nil {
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
	return s.previewWithTemplate(ctx, handle.DB, filePath, tpl)
}

// PreviewSalesImportWithTemplate parses and validates a spreadsheet using an in-memory field-match configuration.
func (s *Service) PreviewSalesImportWithTemplate(ctx context.Context, filePath string, tpl models.ImportTemplate) (*models.ImportPreview, error) {
	if _, err := s.authSvc.RequireRole(models.RoleAdmin, models.RoleAccountant); err != nil {
		return nil, err
	}
	if err := validateTemplateConfig(tpl); err != nil {
		return nil, err
	}
	handle, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	return s.previewWithTemplate(ctx, handle.DB, filePath, &tpl)
}

func (s *Service) previewWithTemplate(ctx context.Context, db *sql.DB, filePath string, tpl *models.ImportTemplate) (*models.ImportPreview, error) {
	parsed, err := parseSalesSpreadsheet(filePath, tpl)
	if err != nil {
		return nil, err
	}

	var existingAt sql.NullString
	err = db.QueryRowContext(ctx, `
		SELECT created_at FROM import_batches
		WHERE file_hash = ? AND source_type = 'erp_sales_report' AND status = 'Committed'
		ORDER BY id DESC LIMIT 1;
	`, parsed.FileHash).Scan(&existingAt)

	uniqInv := make(map[string]struct{})
	var sumTaxableP, sumTotalP int64
	var sample []models.ImportPreviewRow
	for _, ln := range parsed.Lines {
		uniqInv[ln.InvoiceNumber] = struct{}{}
		sumTaxableP += ln.AssessablePaise
		sumTotalP += ln.TotalPaise
		if len(sample) < 25 {
			sample = append(sample, models.ImportPreviewRow{
				RowNumber:       ln.RowNumber,
				InvoiceNumber:   ln.InvoiceNumber,
				InvoiceDate:     ln.InvoiceDate,
				CustomerCode:    ln.CustomerCode,
				CustomerName:    ln.CustomerName,
				PartCode:        ln.PartCode,
				HSNCode:         ln.HSNCode,
				Quantity:        float64(ln.QuantityE4) / 10000.0,
				RatePreUnit:     float64(ln.RateE4) / 10000.0,
				AssessableValue: models.PaiseToRupees(ln.AssessablePaise),
				TotalValue:      models.PaiseToRupees(ln.TotalPaise),
			})
		}
	}

	preview := &models.ImportPreview{
		FileName:       filepath.Base(filePath),
		FileHash:       parsed.FileHash,
		IsDuplicate:    err == nil && existingAt.Valid,
		RowCount:       len(parsed.Lines) + len(parsed.Errors),
		ValidCount:     len(parsed.Lines),
		UniqueInvoices: len(uniqInv),
		TotalTaxable:   models.PaiseToRupees(sumTaxableP),
		TotalValue:     models.PaiseToRupees(sumTotalP),
		Errors:         parsed.Errors,
		Warnings:       parsed.Warnings,
		SampleRows:     sample,
	}
	if existingAt.Valid {
		v := existingAt.String
		preview.ExistingBatchAt = &v
	}
	return preview, nil
}

// CommitSalesImport commits parsed sales invoices in Append mode (duplicate-checked) or ReSync mode
// (updates existing invoice_items in-place preserving invoice_items.id FKs and never deleting absent invoices).
func (s *Service) CommitSalesImport(ctx context.Context, filePath string, templateID int64, mode models.ImportMode) (*models.ImportResult, error) {
	actor, err := s.authSvc.RequireRole(models.RoleAdmin, models.RoleAccountant)
	if err != nil {
		return nil, err
	}
	if mode != models.ImportModeAppend && mode != models.ImportModeReSync {
		return nil, apperrors.New(apperrors.CodeValidation, "import mode must be Append or ReSync")
	}
	handle, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	tpl, err := s.loadTemplate(ctx, handle.DB, templateID)
	if err != nil {
		return nil, err
	}
	return s.commitWithTemplate(ctx, actor, handle.DB, filePath, tpl, mode)
}

// CommitSalesImportWithTemplate commits parsed sales invoices using an explicit in-memory field-match configuration.
func (s *Service) CommitSalesImportWithTemplate(ctx context.Context, filePath string, tpl models.ImportTemplate, mode models.ImportMode) (*models.ImportResult, error) {
	actor, err := s.authSvc.RequireRole(models.RoleAdmin, models.RoleAccountant)
	if err != nil {
		return nil, err
	}
	if mode != models.ImportModeAppend && mode != models.ImportModeReSync {
		return nil, apperrors.New(apperrors.CodeValidation, "import mode must be Append or ReSync")
	}
	if err := validateTemplateConfig(tpl); err != nil {
		return nil, err
	}
	handle, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	return s.commitWithTemplate(ctx, actor, handle.DB, filePath, &tpl, mode)
}

func (s *Service) commitWithTemplate(ctx context.Context, actor *models.SessionInfo, db *sql.DB, filePath string, tpl *models.ImportTemplate, mode models.ImportMode) (*models.ImportResult, error) {
	parsed, err := parseSalesSpreadsheet(filePath, tpl)
	if err != nil {
		return nil, err
	}
	if len(parsed.Lines) == 0 {
		msg := "no valid sales lines found in spreadsheet"
		if len(parsed.Errors) > 0 {
			msg = parsed.Errors[0].Message
		}
		return nil, apperrors.New(apperrors.CodeValidation, msg)
	}

	if mode == models.ImportModeAppend {
		var dupCount int
		_ = db.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM import_batches
			WHERE file_hash = ? AND source_type = 'erp_sales_report' AND status = 'Committed';
		`, parsed.FileHash).Scan(&dupCount)
		if dupCount > 0 {
			return nil, apperrors.New(apperrors.CodeConflict, "duplicate file already imported; use ReSync mode to update existing records")
		}
	}

	// Group valid lines by invoice_number in stable encounter order.
	type invGroup struct {
		InvoiceNumber string
		FirstLine     parsedSalesLine
		Lines         []parsedSalesLine
	}
	var order []string
	groups := make(map[string]*invGroup)
	var grandTotalP int64
	for _, ln := range parsed.Lines {
		g, ok := groups[ln.InvoiceNumber]
		if !ok {
			g = &invGroup{InvoiceNumber: ln.InvoiceNumber, FirstLine: ln}
			groups[ln.InvoiceNumber] = g
			order = append(order, ln.InvoiceNumber)
		}
		g.Lines = append(g.Lines, ln)
		grandTotalP += ln.TotalPaise
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed beginning import tx", err)
	}
	defer func() { _ = tx.Rollback() }()

	batchUUID := uuid.NewString()
	res, err := tx.ExecContext(ctx, `
		INSERT INTO import_batches (
			batch_uuid, source_type, file_name, file_hash, import_mode,
			row_count, error_count, total_value_paise, status, imported_by
		) VALUES (?, 'erp_sales_report', ?, ?, ?, ?, ?, ?, 'Committed', ?);
	`, batchUUID, filepath.Base(filePath), parsed.FileHash, string(mode),
		len(parsed.Lines)+len(parsed.Errors), len(parsed.Errors), grandTotalP, actor.Username)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed creating import batch", err)
	}
	batchID, _ := res.LastInsertId()

	var insInv, updInv, insItems, updItems int
	for _, invNo := range order {
		g := groups[invNo]
		custID, err := ensureCustomerTx(ctx, tx, g.FirstLine.CustomerCode, g.FirstLine.CustomerName, g.FirstLine.PlaceOfSupply)
		if err != nil {
			return nil, err
		}
		supID, err := ensureSupplierTx(ctx, tx, g.FirstLine.SupplierCode, g.FirstLine.SupplierName)
		if err != nil {
			return nil, err
		}
		fyID := resolveFYIDTx(ctx, tx, g.FirstLine.InvoiceDate)

		var invTaxableP, invCGSTP, invSGSTP, invIGSTP, invTotalP int64
		for _, ln := range g.Lines {
			invTaxableP += ln.AssessablePaise
			invCGSTP += ln.CGSTPaise
			invSGSTP += ln.SGSTPaise
			invIGSTP += ln.IGSTPaise
			invTotalP += ln.TotalPaise
		}

		var existingInvID int64
		invErr := tx.QueryRowContext(ctx, "SELECT id FROM invoices WHERE invoice_number = ?;", invNo).Scan(&existingInvID)
		if invErr == sql.ErrNoRows {
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO invoices (
					invoice_number, invoice_date, customer_id, supplier_id, financial_year_id,
					import_batch_id, place_of_supply, status, version,
					total_taxable_paise, total_cgst_paise, total_sgst_paise, total_igst_paise, total_value_paise
				) VALUES (?, ?, ?, ?, ?, ?, ?, 'Imported', 1, ?, ?, ?, ?, ?);
			`, invNo, g.FirstLine.InvoiceDate, custID, supID, fyID, batchID, g.FirstLine.PlaceOfSupply,
				invTaxableP, invCGSTP, invSGSTP, invIGSTP, invTotalP); err != nil {
				return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed inserting invoice "+invNo, err)
			}
			insInv++
		} else if invErr == nil {
			if mode == models.ImportModeAppend {
				return nil, apperrors.New(apperrors.CodeConflict, fmt.Sprintf("invoice %s already exists; use ReSync mode", invNo))
			}
			// ReSync updates invoice details & recalculated totals while preserving existing status (never wiping Verified/CN/DN statuses).
			if _, err := tx.ExecContext(ctx, `
				UPDATE invoices SET
					invoice_date = ?, customer_id = ?, supplier_id = COALESCE(?, supplier_id),
					financial_year_id = COALESCE(?, financial_year_id),
					place_of_supply = COALESCE(NULLIF(?, ''), place_of_supply),
					total_taxable_paise = ?, total_cgst_paise = ?, total_sgst_paise = ?,
					total_igst_paise = ?, total_value_paise = ?, version = version + 1, updated_at = datetime('now')
				WHERE id = ?;
			`, g.FirstLine.InvoiceDate, custID, supID, fyID, g.FirstLine.PlaceOfSupply,
				invTaxableP, invCGSTP, invSGSTP, invIGSTP, invTotalP, existingInvID); err != nil {
				return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed updating invoice "+invNo, err)
			}
			updInv++
		} else {
			return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed looking up invoice "+invNo, invErr)
		}

		for _, ln := range g.Lines {
			if err := ensureHSNTx(ctx, tx, ln.HSNCode, ln.UOMCode, ln.CGSTBps+ln.SGSTBps+ln.IGSTBps); err != nil {
				return nil, err
			}
			itemID, err := ensureItemTx(ctx, tx, ln, supID)
			if err != nil {
				return nil, err
			}

			var existingLineID int64
			lineErr := tx.QueryRowContext(ctx, `
				SELECT id FROM invoice_items WHERE invoice_number = ? AND part_code = ? ORDER BY id ASC LIMIT 1;
			`, invNo, ln.PartCode).Scan(&existingLineID)

			if mode == models.ImportModeReSync && lineErr == nil {
				// Preserve invoice_items.id in-place so credit_note_items & customer_debit_note_invoice_map FKs remain intact!
				if _, err := tx.ExecContext(ctx, `
					UPDATE invoice_items SET
						item_id = ?, description = NULLIF(?, ''), hsn_code = NULLIF(?, ''), uom_code = ?,
						quantity_e4 = ?, rate_pre_unit_e4 = ?, assessable_paise = ?,
						cgst_bps = ?, cgst_paise = ?, sgst_bps = ?, sgst_paise = ?, igst_bps = ?, igst_paise = ?, total_paise = ?
					WHERE id = ?;
				`, itemID, ln.PartName, ln.HSNCode, ln.UOMCode,
					ln.QuantityE4, ln.RateE4, ln.AssessablePaise,
					ln.CGSTBps, ln.CGSTPaise, ln.SGSTBps, ln.SGSTPaise, ln.IGSTBps, ln.IGSTPaise, ln.TotalPaise, existingLineID); err != nil {
					return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed updating line item in-place during ReSync", err)
				}
				updItems++
			} else {
				if _, err := tx.ExecContext(ctx, `
					INSERT INTO invoice_items (
						invoice_number, item_id, part_code, description, hsn_code, uom_code,
						quantity_e4, rate_pre_unit_e4, assessable_paise,
						cgst_bps, cgst_paise, sgst_bps, sgst_paise, igst_bps, igst_paise, total_paise
					) VALUES (?, ?, ?, NULLIF(?, ''), NULLIF(?, ''), ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);
				`, invNo, itemID, ln.PartCode, ln.PartName, ln.HSNCode, ln.UOMCode,
					ln.QuantityE4, ln.RateE4, ln.AssessablePaise,
					ln.CGSTBps, ln.CGSTPaise, ln.SGSTBps, ln.SGSTPaise, ln.IGSTBps, ln.IGSTPaise, ln.TotalPaise); err != nil {
					return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed inserting invoice line item", err)
				}
				insItems++
			}
		}
	}

	_, _ = tx.ExecContext(ctx, `UPDATE import_batches SET inserted_count = ?, updated_count = ? WHERE id = ?;`, insInv, updInv, batchID)
	for _, iss := range parsed.Errors {
		_, _ = tx.ExecContext(ctx, `
			INSERT INTO validation_exceptions (batch_id, row_number, severity, field_name, message)
			VALUES (?, ?, 'Error', ?, ?);
		`, batchID, iss.RowNumber, iss.Field, iss.Message)
	}
	for _, iss := range parsed.Warnings {
		_, _ = tx.ExecContext(ctx, `
			INSERT INTO validation_exceptions (batch_id, row_number, severity, field_name, message)
			VALUES (?, ?, 'Warning', ?, ?);
		`, batchID, iss.RowNumber, iss.Field, iss.Message)
	}

	if err := invrepo.RebuildSummaryRollupsTx(ctx, tx); err != nil {
		return nil, err
	}

	_, _ = tx.ExecContext(ctx, `
		INSERT INTO audit_log (actor_user_id, actor_username, user_action, table_name, record_id, new_value)
		VALUES (?, ?, 'SALES_IMPORT_COMMITTED', 'import_batches', ?, ?);
	`, actor.UserID, actor.Username, fmt.Sprintf("%d", batchID),
		fmt.Sprintf("mode=%s file=%s inserted=%d updated=%d", mode, filepath.Base(filePath), insInv, updInv))

	if err := tx.Commit(); err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed committing sales import", err)
	}

	return &models.ImportResult{
		BatchID:          batchID,
		BatchUUID:        batchUUID,
		Mode:             string(mode),
		InsertedInvoices: insInv,
		UpdatedInvoices:  updInv,
		InsertedItems:    insItems,
		UpdatedItems:     updItems,
		TotalValue:       models.PaiseToRupees(grandTotalP),
	}, nil
}

// ListBatches returns recent import batches.
func (s *Service) ListBatches(ctx context.Context) ([]models.ImportBatchSummary, error) {
	if _, err := s.authSvc.RequireRole(); err != nil {
		return nil, err
	}
	handle, err := s.dbMgr.Active()
	if err != nil {
		return nil, err
	}
	rows, err := handle.DB.QueryContext(ctx, `
		SELECT id, batch_uuid, source_type, file_name, import_mode, row_count,
		       inserted_count, updated_count, error_count, total_value_paise, status, imported_by, created_at
		FROM import_batches ORDER BY id DESC LIMIT 100;
	`)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed listing import batches", err)
	}
	defer rows.Close()

	var out []models.ImportBatchSummary
	for rows.Next() {
		var b models.ImportBatchSummary
		var totP int64
		if err := rows.Scan(&b.ID, &b.BatchUUID, &b.SourceType, &b.FileName, &b.ImportMode, &b.RowCount,
			&b.InsertedCount, &b.UpdatedCount, &b.ErrorCount, &totP, &b.Status, &b.ImportedBy, &b.CreatedAt); err != nil {
			return nil, err
		}
		b.TotalValue = models.PaiseToRupees(totP)
		out = append(out, b)
	}
	return out, rows.Err()
}

// RollbackBatch rolls back an Append-mode ERP import batch if none of its invoices are referenced by CN/DN records.
func (s *Service) RollbackBatch(ctx context.Context, batchID int64) error {
	actor, err := s.authSvc.RequireRole(models.RoleAdmin)
	if err != nil {
		return err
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

	var mode, status string
	err = tx.QueryRowContext(ctx, "SELECT import_mode, status FROM import_batches WHERE id = ?;", batchID).Scan(&mode, &status)
	if err == sql.ErrNoRows {
		return apperrors.New(apperrors.CodeNotFound, "import batch not found")
	}
	if err != nil {
		return err
	}
	if status != "Committed" || mode != string(models.ImportModeAppend) {
		return apperrors.New(apperrors.CodeConflict, "only Committed Append batches can be rolled back")
	}

	var refCount int
	_ = tx.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM invoices i
		WHERE i.import_batch_id = ? AND (
			i.status IN ('Verified', 'Posted', 'Closed') OR
			EXISTS (SELECT 1 FROM credit_notes cn WHERE cn.invoice_number = i.invoice_number AND cn.is_deleted = 0) OR
			EXISTS (SELECT 1 FROM customer_debit_note_invoice_map dn WHERE dn.invoice_number = i.invoice_number AND dn.status = 'Active')
		);
	`, batchID).Scan(&refCount)
	if refCount > 0 {
		return apperrors.New(apperrors.CodeConflict, "cannot rollback batch: one or more invoices are verified or linked to Credit/Debit notes")
	}

	if _, err := tx.ExecContext(ctx, "DELETE FROM invoices WHERE import_batch_id = ?;", batchID); err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "failed deleting batch invoices", err)
	}
	if _, err := tx.ExecContext(ctx, "UPDATE import_batches SET status = 'RolledBack' WHERE id = ?;", batchID); err != nil {
		return err
	}
	if err := invrepo.RebuildSummaryRollupsTx(ctx, tx); err != nil {
		return err
	}
	_, _ = tx.ExecContext(ctx, `
		INSERT INTO audit_log (actor_user_id, actor_username, user_action, table_name, record_id, new_value)
		VALUES (?, ?, 'IMPORT_BATCH_ROLLED_BACK', 'import_batches', ?, 'RolledBack');
	`, actor.UserID, actor.Username, fmt.Sprintf("%d", batchID))

	return tx.Commit()
}

func (s *Service) loadTemplate(ctx context.Context, db *sql.DB, templateID int64) (*models.ImportTemplate, error) {
	if templateID <= 0 {
		templateID = 1
	}
	var t models.ImportTemplate
	err := db.QueryRowContext(ctx, `
		SELECT id, template_name, source_type, header_row_index, data_start_row_index
		FROM import_templates WHERE id = ?;
	`, templateID).Scan(&t.ID, &t.TemplateName, &t.SourceType, &t.HeaderRowIndex, &t.DataStartRowIndex)
	if err == sql.ErrNoRows {
		return nil, apperrors.New(apperrors.CodeNotFound, "import template not found")
	}
	if err != nil {
		return nil, err
	}
	rows, err := db.QueryContext(ctx, `
		SELECT id, template_id, source_column, target_field, is_required
		FROM import_template_mappings WHERE template_id = ?;
	`, templateID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var m models.ImportTemplateMapping
		var req int
		if err := rows.Scan(&m.ID, &m.TemplateID, &m.SourceColumn, &m.TargetField, &req); err != nil {
			return nil, err
		}
		m.IsRequired = req == 1
		t.Mappings = append(t.Mappings, m)
	}
	return &t, nil
}

func readValidatedSpreadsheetRows(filePath string, withHash bool) (string, string, [][]string, error) {
	clean := filepath.Clean(filePath)
	info, err := os.Stat(clean)
	if err != nil {
		return "", "", nil, apperrors.Wrap(apperrors.CodeNotFound, "import file not found", err)
	}
	if info.Size() > config.MaxUploadSizeBytes {
		return "", "", nil, apperrors.New(apperrors.CodeValidation, "import file exceeds 50 MB size limit")
	}
	var fileHash string
	if withHash {
		raw, err := os.ReadFile(clean)
		if err != nil {
			return "", "", nil, apperrors.Wrap(apperrors.CodeInternal, "failed hashing import file", err)
		}
		sum := sha256.Sum256(raw)
		fileHash = hex.EncodeToString(sum[:])
	}
	rows, err := spreadsheet.ReadRows(clean)
	if err != nil {
		return "", "", nil, err
	}
	return clean, fileHash, rows, nil
}

func parseSalesSpreadsheet(filePath string, tpl *models.ImportTemplate) (*parsedSalesFile, error) {
	_, fileHash, rows, err := readValidatedSpreadsheetRows(filePath, true)
	if err != nil {
		return nil, err
	}
	hdrIdx := tpl.HeaderRowIndex - 1
	startIdx := tpl.DataStartRowIndex - 1
	if hdrIdx < 0 || hdrIdx >= len(rows) {
		return nil, apperrors.New(apperrors.CodeValidation, "header row index exceeds spreadsheet rows")
	}

	colIndexByHeader := make(map[string]int)
	for idx, cell := range rows[hdrIdx] {
		if name := strings.ToLower(sanitizeCell(cell)); name != "" {
			if _, exists := colIndexByHeader[name]; !exists {
				colIndexByHeader[name] = idx
			}
		}
	}

	fieldCol := make(map[string]int)
	skippedTargets := make(map[string]bool)
	for _, m := range tpl.Mappings {
		tgt := strings.TrimSpace(m.TargetField)
		src := strings.ToLower(sanitizeCell(m.SourceColumn))
		if tgt == "" {
			continue
		}
		if src == "" {
			skippedTargets[tgt] = true
			continue
		}
		if idx, ok := colIndexByHeader[src]; ok {
			fieldCol[tgt] = idx
		}
	}

	targetSpecs := CanonicalTargetFields()
	for _, spec := range targetSpecs {
		if _, ok := fieldCol[spec.Key]; ok || skippedTargets[spec.Key] {
			continue
		}
		for _, alias := range spec.DefaultAliases {
			if idx, ok := colIndexByHeader[alias]; ok {
				fieldCol[spec.Key] = idx
				break
			}
		}
	}

	out := &parsedSalesFile{FileHash: fileHash}
	for _, spec := range targetSpecs {
		if !spec.Required {
			continue
		}
		if _, ok := fieldCol[spec.Key]; !ok {
			out.Errors = append(out.Errors, models.ImportValidationIssue{
				RowNumber: tpl.HeaderRowIndex,
				Severity:  "Error",
				Field:     spec.Key,
				Message:   fmt.Sprintf("missing required column mapping for %s (%s)", spec.Label, spec.Key),
			})
		}
	}
	if len(out.Errors) > 0 {
		return out, nil
	}

	getCell := func(row []string, field string) string {
		idx, ok := fieldCol[field]
		if !ok || idx < 0 || idx >= len(row) {
			return ""
		}
		return sanitizeCell(row[idx])
	}

	for r := startIdx; r < len(rows); r++ {
		row := rows[r]
		rowNum := r + 1
		invNo := getCell(row, "invoice_number")
		partCode := getCell(row, "part_code")
		if invNo == "" && partCode == "" {
			continue // skip blank lines
		}
		if invNo == "" || partCode == "" || getCell(row, "customer_code") == "" {
			out.Errors = append(out.Errors, models.ImportValidationIssue{
				RowNumber: rowNum, Severity: "Error", Field: "required",
				Message: "missing required invoice_number, customer_code, or part_code",
			})
			continue
		}
		invDate, err := spreadsheet.ParseDate(getCell(row, "invoice_date"))
		if err != nil {
			out.Errors = append(out.Errors, models.ImportValidationIssue{
				RowNumber: rowNum, Severity: "Error", Field: "invoice_date", Message: err.Error(),
			})
			continue
		}
		qtyE4, err := spreadsheet.ParseFixedE4(getCell(row, "quantity"))
		if err != nil || qtyE4 <= 0 {
			out.Errors = append(out.Errors, models.ImportValidationIssue{
				RowNumber: rowNum, Severity: "Error", Field: "quantity", Message: "quantity must be > 0",
			})
			continue
		}
		rateE4, err := spreadsheet.ParseFixedE4(getCell(row, "rate_pre_unit"))
		if err != nil || rateE4 < 0 {
			out.Errors = append(out.Errors, models.ImportValidationIssue{
				RowNumber: rowNum, Severity: "Error", Field: "rate_pre_unit", Message: "invalid rate",
			})
			continue
		}

		assP, err := spreadsheet.ParsePaise(getCell(row, "assessable_value"))
		if err != nil {
			out.Errors = append(out.Errors, models.ImportValidationIssue{
				RowNumber: rowNum, Severity: "Error", Field: "assessable_value", Message: err.Error(),
			})
			continue
		}
		if assP == 0 && rateE4 > 0 {
			assP = models.ComputeAssessablePaise(qtyE4, rateE4)
		}

		cBps, _ := spreadsheet.ParseBps(getCell(row, "cgst_rate"))
		sBps, _ := spreadsheet.ParseBps(getCell(row, "sgst_rate"))
		iBps, _ := spreadsheet.ParseBps(getCell(row, "igst_rate"))
		if (cBps > 0 || sBps > 0) && iBps > 0 {
			out.Errors = append(out.Errors, models.ImportValidationIssue{
				RowNumber: rowNum, Severity: "Error", Field: "tax",
				Message: "line cannot have both CGST/SGST and IGST applied",
			})
			continue
		}

		cP := models.ComputeTaxPaise(assP, cBps)
		sP := models.ComputeTaxPaise(assP, sBps)
		iP := models.ComputeTaxPaise(assP, iBps)
		totP := assP + cP + sP + iP

		uom := strings.ToUpper(getCell(row, "uom_code"))
		if uom == "" {
			uom = "NOS"
		}
		hsn := strings.TrimSpace(getCell(row, "hsn_code"))
		if hsn == "" {
			out.Warnings = append(out.Warnings, models.ImportValidationIssue{
				RowNumber: rowNum, Severity: "Warning", Field: "hsn_code",
				Message: fmt.Sprintf("part %s has no HSN code (left NULL, never defaulted to 8708)", partCode),
			})
		}

		custName := getCell(row, "customer_name")
		if custName == "" {
			custName = getCell(row, "customer_code")
		}

		out.Lines = append(out.Lines, parsedSalesLine{
			RowNumber:       rowNum,
			InvoiceNumber:   invNo,
			InvoiceDate:     invDate,
			CustomerCode:    strings.ToUpper(getCell(row, "customer_code")),
			CustomerName:    custName,
			SupplierCode:    strings.ToUpper(getCell(row, "supplier_code")),
			SupplierName:    getCell(row, "supplier_name"),
			PlaceOfSupply:   getCell(row, "place_of_supply"),
			PartCode:        strings.ToUpper(partCode),
			PartName:        getCell(row, "part_name"),
			HSNCode:         hsn,
			UOMCode:         uom,
			QuantityE4:      qtyE4,
			RateE4:          rateE4,
			AssessablePaise: assP,
			CGSTBps:         cBps,
			CGSTPaise:       cP,
			SGSTBps:         sBps,
			SGSTPaise:       sP,
			IGSTBps:         iBps,
			IGSTPaise:       iP,
			TotalPaise:      totP,
		})
	}
	return out, nil
}

func ensureCustomerTx(ctx context.Context, tx *sql.Tx, code, name, pos string) (int64, error) {
	var id int64
	err := tx.QueryRowContext(ctx, "SELECT id FROM customers WHERE UPPER(customer_code) = UPPER(?);", code).Scan(&id)
	if err == nil {
		return id, nil
	}
	if err != sql.ErrNoRows {
		return 0, err
	}
	res, err := tx.ExecContext(ctx, `
		INSERT INTO customers (customer_code, report_name, place_of_supply, status)
		VALUES (?, ?, NULLIF(?, ''), 'Pending_Review');
	`, code, name, pos)
	if err != nil {
		return 0, apperrors.Wrap(apperrors.CodeDatabase, "failed auto-creating customer "+code, err)
	}
	return res.LastInsertId()
}

func ensureSupplierTx(ctx context.Context, tx *sql.Tx, code, name string) (*int64, error) {
	if code == "" && name == "" {
		return nil, nil
	}
	if code == "" {
		code = strings.ToUpper(strings.ReplaceAll(name, " ", "_"))
	}
	if name == "" {
		name = code
	}
	var id int64
	err := tx.QueryRowContext(ctx, "SELECT id FROM suppliers WHERE UPPER(supplier_code) = UPPER(?);", code).Scan(&id)
	if err == nil {
		return &id, nil
	}
	if err != sql.ErrNoRows {
		return nil, err
	}
	res, err := tx.ExecContext(ctx, "INSERT INTO suppliers (supplier_code, supplier_name) VALUES (?, ?);", code, name)
	if err != nil {
		return nil, err
	}
	nid, _ := res.LastInsertId()
	return &nid, nil
}

func ensureHSNTx(ctx context.Context, tx *sql.Tx, hsn, uom string, gstBps int64) error {
	if hsn == "" {
		return nil
	}
	_, _ = tx.ExecContext(ctx, "INSERT OR IGNORE INTO uoms (uom_code, uom_name, uqc_code) VALUES (?, ?, ?);", uom, uom, uom+"-"+uom)
	_, err := tx.ExecContext(ctx, `
		INSERT OR IGNORE INTO hsn_master (hsn_code, default_gst_bps, uom) VALUES (?, ?, ?);
	`, hsn, gstBps, uom)
	return err
}

func ensureItemTx(ctx context.Context, tx *sql.Tx, ln parsedSalesLine, supID *int64) (int64, error) {
	var id int64
	err := tx.QueryRowContext(ctx, "SELECT id FROM items WHERE part_code = ?;", ln.PartCode).Scan(&id)
	if err == nil {
		return id, nil
	}
	if err != sql.ErrNoRows {
		return 0, err
	}
	pName := ln.PartName
	if pName == "" {
		pName = ln.PartCode
	}
	_, _ = tx.ExecContext(ctx, "INSERT OR IGNORE INTO uoms (uom_code, uom_name, uqc_code) VALUES (?, ?, ?);", ln.UOMCode, ln.UOMCode, ln.UOMCode+"-"+ln.UOMCode)
	gstBps := ln.CGSTBps + ln.SGSTBps + ln.IGSTBps
	res, err := tx.ExecContext(ctx, `
		INSERT INTO items (part_code, part_name, hsn_code, uom_code, supplier_id, default_gst_bps, default_rate_e4)
		VALUES (?, ?, NULLIF(?, ''), ?, ?, ?, ?);
	`, ln.PartCode, pName, ln.HSNCode, ln.UOMCode, supID, gstBps, ln.RateE4)
	if err != nil {
		return 0, apperrors.Wrap(apperrors.CodeDatabase, "failed auto-creating item "+ln.PartCode, err)
	}
	return res.LastInsertId()
}

func resolveFYIDTx(ctx context.Context, tx *sql.Tx, invDate string) *int64 {
	var id int64
	err := tx.QueryRowContext(ctx, `
		SELECT id FROM financial_years WHERE start_date <= ? AND end_date >= ? LIMIT 1;
	`, invDate, invDate).Scan(&id)
	if err == nil {
		return &id
	}
	return nil
}
