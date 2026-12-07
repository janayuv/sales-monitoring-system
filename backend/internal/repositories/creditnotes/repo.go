package creditnotes

import (
	"context"
	"database/sql"
	"strings"

	apperrors "salesmonitor/backend/internal/domain/errors"
	"salesmonitor/backend/internal/domain/models"
)

// List returns non-deleted (or optionally deleted) Credit Notes joined with customer names and totals.
func List(ctx context.Context, db *sql.DB, includeDeleted bool) ([]models.CreditNoteListRow, error) {
	where := "cn.is_deleted = 0"
	if includeDeleted {
		where = "1=1"
	}

	rows, err := db.QueryContext(ctx, `
		SELECT cn.id, cn.credit_note_number, cn.invoice_number,
		       COALESCE(cn.frozen_customer_name, c.report_name) AS cust_name,
		       cn.credit_note_date, cn.status, cn.revision_no, cn.print_count, cn.is_deleted,
		       COALESCE(SUM(cni.assessable_paise), 0),
		       COALESCE(SUM(cni.cgst_paise + cni.sgst_paise + cni.igst_paise), 0),
		       COALESCE(SUM(cni.total_paise), 0)
		FROM credit_notes cn
		JOIN customers c ON c.id = cn.customer_id
		LEFT JOIN credit_note_items cni ON cni.credit_note_number = cn.credit_note_number
		WHERE `+where+`
		GROUP BY cn.id
		ORDER BY cn.credit_note_date DESC, cn.id DESC;
	`)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed listing credit notes", err)
	}
	defer rows.Close()

	var out []models.CreditNoteListRow
	for rows.Next() {
		var r models.CreditNoteListRow
		var st string
		var delInt int
		var taxP, gstP, totP int64
		if err := rows.Scan(
			&r.ID, &r.CreditNoteNumber, &r.InvoiceNumber, &r.CustomerName,
			&r.CreditNoteDate, &st, &r.RevisionNo, &r.PrintCount, &delInt,
			&taxP, &gstP, &totP,
		); err != nil {
			return nil, err
		}
		r.Status = models.CreditNoteStatus(st)
		r.IsDeleted = delInt == 1
		r.TotalTaxable = models.PaiseToRupees(taxP)
		r.TotalTax = models.PaiseToRupees(gstP)
		r.TotalValue = models.PaiseToRupees(totP)
		out = append(out, r)
	}
	return out, rows.Err()
}

// LoadHeader loads the Credit Note header row by credit_note_number.
func LoadHeader(ctx context.Context, db *sql.DB, cnNo string) (*models.CreditNoteHeader, error) {
	var h models.CreditNoteHeader
	var st string
	var isDel int
	var reason, remarks, delAt, delBy, subAt, subBy, appAt, appBy, expAt, expBy sql.NullString
	var fCompN, fCompA, fCompG, fCompP, fCustN, fCustA, fCustG, fCustP, fCustS, fCustPin, fPOS sql.NullString

	err := db.QueryRowContext(ctx, `
		SELECT id, credit_note_number, invoice_number, customer_id, credit_note_date, status,
		       reason, remarks, revision_no, snapshot_version, is_deleted, deleted_at, deleted_by,
		       submitted_at, submitted_by, approved_at, approved_by, exported_at, exported_by, print_count,
		       frozen_company_name, frozen_company_address, frozen_company_gstin, frozen_company_pan,
		       frozen_customer_name, frozen_customer_address, frozen_customer_gstin, frozen_customer_pan,
		       frozen_customer_state, frozen_customer_pincode, frozen_place_of_supply, frozen_currency,
		       created_by, created_at, updated_at
		FROM credit_notes
		WHERE credit_note_number = ?;
	`, strings.TrimSpace(cnNo)).Scan(
		&h.ID, &h.CreditNoteNumber, &h.InvoiceNumber, &h.CustomerID, &h.CreditNoteDate, &st,
		&reason, &remarks, &h.RevisionNo, &h.SnapshotVersion, &isDel, &delAt, &delBy,
		&subAt, &subBy, &appAt, &appBy, &expAt, &expBy, &h.PrintCount,
		&fCompN, &fCompA, &fCompG, &fCompP,
		&fCustN, &fCustA, &fCustG, &fCustP,
		&fCustS, &fCustPin, &fPOS, &h.FrozenCurrency,
		&h.CreatedBy, &h.CreatedAt, &h.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed loading credit note header", err)
	}

	h.Status = models.CreditNoteStatus(st)
	h.IsDeleted = isDel == 1
	h.Reason = nullStr(reason)
	h.Remarks = nullStr(remarks)
	h.DeletedAt = nullStr(delAt)
	h.DeletedBy = nullStr(delBy)
	h.SubmittedAt = nullStr(subAt)
	h.SubmittedBy = nullStr(subBy)
	h.ApprovedAt = nullStr(appAt)
	h.ApprovedBy = nullStr(appBy)
	h.ExportedAt = nullStr(expAt)
	h.ExportedBy = nullStr(expBy)
	h.FrozenCompanyName = nullStr(fCompN)
	h.FrozenCompanyAddress = nullStr(fCompA)
	h.FrozenCompanyGSTIN = nullStr(fCompG)
	h.FrozenCompanyPAN = nullStr(fCompP)
	h.FrozenCustomerName = nullStr(fCustN)
	h.FrozenCustomerAddress = nullStr(fCustA)
	h.FrozenCustomerGSTIN = nullStr(fCustG)
	h.FrozenCustomerPAN = nullStr(fCustP)
	h.FrozenCustomerState = nullStr(fCustS)
	h.FrozenCustomerPincode = nullStr(fCustPin)
	h.FrozenPlaceOfSupply = nullStr(fPOS)
	return &h, nil
}

// LoadItemsAndSummary loads line items and exact integer-summed tax summary for a Credit Note.
func LoadItemsAndSummary(ctx context.Context, db *sql.DB, cnNo string) ([]models.CreditNoteItemRow, models.CreditNoteTaxSummary, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id, credit_note_number, invoice_item_id, part_code, frozen_unit_of_measure,
		       quantity_e4, rate_pre_unit_paise, assessable_paise,
		       cgst_bps, cgst_paise, sgst_bps, sgst_paise, igst_bps, igst_paise, total_paise,
		       original_quantity_e4, original_rate_paise
		FROM credit_note_items
		WHERE credit_note_number = ?
		ORDER BY id ASC;
	`, cnNo)
	if err != nil {
		return nil, models.CreditNoteTaxSummary{}, apperrors.Wrap(apperrors.CodeDatabase, "failed loading credit note items", err)
	}
	defer rows.Close()

	var items []models.CreditNoteItemRow
	var sumAssP, sumCP, sumSP, sumIP, sumTotP int64
	for rows.Next() {
		var r models.CreditNoteItemRow
		var qtyE4, rateP, assP, cBps, cP, sBps, sP, iBps, iP, totP, oQtyE4, oRateP int64
		if err := rows.Scan(
			&r.ID, &r.CreditNoteNumber, &r.InvoiceItemID, &r.PartCode, &r.FrozenUnitOfMeasure,
			&qtyE4, &rateP, &assP, &cBps, &cP, &sBps, &sP, &iBps, &iP, &totP, &oQtyE4, &oRateP,
		); err != nil {
			return nil, models.CreditNoteTaxSummary{}, err
		}
		r.Quantity = float64(qtyE4) / 10000.0
		r.RatePreUnit = models.PaiseToRupees(rateP)
		r.AssessableValue = models.PaiseToRupees(assP)
		r.CGSTRate = float64(cBps) / 100.0
		r.CGSTAmount = models.PaiseToRupees(cP)
		r.SGSTRate = float64(sBps) / 100.0
		r.SGSTAmount = models.PaiseToRupees(sP)
		r.IGSTRate = float64(iBps) / 100.0
		r.IGSTAmount = models.PaiseToRupees(iP)
		r.TotalValue = models.PaiseToRupees(totP)
		r.OriginalQuantity = float64(oQtyE4) / 10000.0
		r.OriginalRatePreUnit = models.PaiseToRupees(oRateP)

		sumAssP += assP
		sumCP += cP
		sumSP += sP
		sumIP += iP
		sumTotP += totP
		items = append(items, r)
	}

	summary := models.CreditNoteTaxSummary{
		TotalTaxable: models.PaiseToRupees(sumAssP),
		TotalCGST:    models.PaiseToRupees(sumCP),
		TotalSGST:    models.PaiseToRupees(sumSP),
		TotalIGST:    models.PaiseToRupees(sumIP),
		TotalValue:   models.PaiseToRupees(sumTotP),
	}
	return items, summary, rows.Err()
}

func nullStr(ns sql.NullString) *string {
	if !ns.Valid || strings.TrimSpace(ns.String) == "" {
		return nil
	}
	v := ns.String
	return &v
}
