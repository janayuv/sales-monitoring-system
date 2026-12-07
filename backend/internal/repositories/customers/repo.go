package customers

import (
	"context"
	"database/sql"
	"strings"

	apperrors "salesmonitor/backend/internal/domain/errors"
	"salesmonitor/backend/internal/domain/models"
)

// DeriveMatchStatus mirrors the original Customer Master match completeness rules.
func DeriveMatchStatus(tallyName, gstin, address1, stateCode *string) string {
	if tallyName == nil || strings.TrimSpace(*tallyName) == "" {
		return "Needs Tally name"
	}
	missing := func(p *string) bool { return p == nil || strings.TrimSpace(*p) == "" }
	if missing(gstin) || missing(address1) || missing(stateCode) {
		return "Incomplete"
	}
	return "Complete"
}

// List returns all customers joined with category names and derived match_status.
func List(ctx context.Context, db *sql.DB) ([]models.CustomerMasterRow, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT c.id, c.customer_code, c.report_name, c.tally_customer_name, c.legal_name,
		       c.gstin, c.address1, c.address2, c.location, c.pincode, c.state_code,
		       c.place_of_supply, c.phone, c.email, c.category_id, cat.name, c.remarks, c.status
		FROM customers c
		LEFT JOIN customer_categories cat ON cat.id = c.category_id
		ORDER BY c.report_name COLLATE NOCASE ASC;
	`)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed querying customer master", err)
	}
	defer rows.Close()

	var out []models.CustomerMasterRow
	for rows.Next() {
		var r models.CustomerMasterRow
		var tally, legal, gstin, addr1, addr2, loc, pin, sc, pos, phone, email, catName, rem sql.NullString
		var catID sql.NullInt64
		if err := rows.Scan(
			&r.ID, &r.CustomerCode, &r.ReportName, &tally, &legal,
			&gstin, &addr1, &addr2, &loc, &pin, &sc,
			&pos, &phone, &email, &catID, &catName, &rem, &r.Status,
		); err != nil {
			return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed scanning customer row", err)
		}
		r.TallyName = nullStr(tally)
		r.LegalName = nullStr(legal)
		r.GSTIN = nullStr(gstin)
		r.Address1 = nullStr(addr1)
		r.Address2 = nullStr(addr2)
		r.Location = nullStr(loc)
		r.Pincode = nullStr(pin)
		r.StateCode = nullStr(sc)
		r.PlaceOfSupply = nullStr(pos)
		r.Phone = nullStr(phone)
		r.Email = nullStr(email)
		r.CategoryName = nullStr(catName)
		r.Remarks = nullStr(rem)
		if catID.Valid {
			v := catID.Int64
			r.CategoryID = &v
		}
		r.MatchStatus = DeriveMatchStatus(r.TallyName, r.GSTIN, r.Address1, r.StateCode)
		out = append(out, r)
	}
	return out, rows.Err()
}

// GetByCode retrieves a single customer row by normalized customer_code.
func GetByCode(ctx context.Context, db *sql.DB, code string) (*models.CustomerMasterRow, error) {
	var r models.CustomerMasterRow
	var tally, legal, gstin, addr1, addr2, loc, pin, sc, pos, phone, email, catName, rem sql.NullString
	var catID sql.NullInt64
	err := db.QueryRowContext(ctx, `
		SELECT c.id, c.customer_code, c.report_name, c.tally_customer_name, c.legal_name,
		       c.gstin, c.address1, c.address2, c.location, c.pincode, c.state_code,
		       c.place_of_supply, c.phone, c.email, c.category_id, cat.name, c.remarks, c.status
		FROM customers c
		LEFT JOIN customer_categories cat ON cat.id = c.category_id
		WHERE UPPER(c.customer_code) = UPPER(?);
	`, strings.TrimSpace(code)).Scan(
		&r.ID, &r.CustomerCode, &r.ReportName, &tally, &legal,
		&gstin, &addr1, &addr2, &loc, &pin, &sc,
		&pos, &phone, &email, &catID, &catName, &rem, &r.Status,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed looking up customer by code", err)
	}
	r.TallyName = nullStr(tally)
	r.LegalName = nullStr(legal)
	r.GSTIN = nullStr(gstin)
	r.Address1 = nullStr(addr1)
	r.Address2 = nullStr(addr2)
	r.Location = nullStr(loc)
	r.Pincode = nullStr(pin)
	r.StateCode = nullStr(sc)
	r.PlaceOfSupply = nullStr(pos)
	r.Phone = nullStr(phone)
	r.Email = nullStr(email)
	r.CategoryName = nullStr(catName)
	r.Remarks = nullStr(rem)
	if catID.Valid {
		v := catID.Int64
		r.CategoryID = &v
	}
	r.MatchStatus = DeriveMatchStatus(r.TallyName, r.GSTIN, r.Address1, r.StateCode)
	return &r, nil
}

// ResolveCategoryIDTx looks up or optionally creates a customer category ID inside a transaction.
func ResolveCategoryIDTx(ctx context.Context, tx *sql.Tx, name *string, createIfMissing bool) (*int64, error) {
	if name == nil || strings.TrimSpace(*name) == "" {
		return nil, nil
	}
	clean := strings.TrimSpace(*name)
	var id int64
	err := tx.QueryRowContext(ctx, "SELECT id FROM customer_categories WHERE LOWER(name) = LOWER(?);", clean).Scan(&id)
	if err == nil {
		return &id, nil
	}
	if err != sql.ErrNoRows {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed querying category", err)
	}
	if !createIfMissing {
		return nil, apperrors.New(apperrors.CodeNotFound, "category not found: "+clean)
	}
	res, err := tx.ExecContext(ctx, "INSERT INTO customer_categories (name) VALUES (?);", clean)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed inserting category", err)
	}
	newID, _ := res.LastInsertId()
	return &newID, nil
}

// CreateTx inserts a new customer master record.
func CreateTx(ctx context.Context, tx *sql.Tx, p models.CustomerMasterPayload, categoryID *int64) (int64, error) {
	res, err := tx.ExecContext(ctx, `
		INSERT INTO customers (
			customer_code, report_name, tally_customer_name, legal_name, gstin,
			address1, address2, location, pincode, state_code, place_of_supply,
			phone, email, category_id, remarks, status
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);
	`,
		strings.TrimSpace(p.CustomerCode), strings.TrimSpace(p.ReportName), p.TallyName, p.LegalName, p.GSTIN,
		p.Address1, p.Address2, p.Location, p.Pincode, p.StateCode, p.PlaceOfSupply,
		p.Phone, p.Email, categoryID, p.Remarks, p.Status,
	)
	if err != nil {
		return 0, apperrors.Wrap(apperrors.CodeConflict, "failed inserting customer (code may already exist)", err)
	}
	return res.LastInsertId()
}

// UpdateTx updates an existing customer master record by ID.
func UpdateTx(ctx context.Context, tx *sql.Tx, id int64, p models.CustomerMasterPayload, categoryID *int64) error {
	res, err := tx.ExecContext(ctx, `
		UPDATE customers SET
			customer_code = ?, report_name = ?, tally_customer_name = ?, legal_name = ?, gstin = ?,
			address1 = ?, address2 = ?, location = ?, pincode = ?, state_code = ?, place_of_supply = ?,
			phone = ?, email = ?, category_id = ?, remarks = ?, status = ?, updated_at = datetime('now')
		WHERE id = ?;
	`,
		strings.TrimSpace(p.CustomerCode), strings.TrimSpace(p.ReportName), p.TallyName, p.LegalName, p.GSTIN,
		p.Address1, p.Address2, p.Location, p.Pincode, p.StateCode, p.PlaceOfSupply,
		p.Phone, p.Email, categoryID, p.Remarks, p.Status, id,
	)
	if err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "failed updating customer record", err)
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return apperrors.New(apperrors.CodeNotFound, "customer record not found")
	}
	return nil
}

// ListCategories returns all customer categories ordered alphabetically.
func ListCategories(ctx context.Context, db *sql.DB) ([]models.CustomerCategory, error) {
	rows, err := db.QueryContext(ctx, "SELECT id, name, created_at FROM customer_categories ORDER BY name COLLATE NOCASE ASC;")
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed querying customer categories", err)
	}
	defer rows.Close()

	var out []models.CustomerCategory
	for rows.Next() {
		var c models.CustomerCategory
		if err := rows.Scan(&c.ID, &c.Name, &c.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// CreateCategory inserts a new category.
func CreateCategory(ctx context.Context, db *sql.DB, name string) (*models.CustomerCategory, error) {
	clean := strings.TrimSpace(name)
	res, err := db.ExecContext(ctx, "INSERT INTO customer_categories (name) VALUES (?);", clean)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeConflict, "category already exists or invalid", err)
	}
	id, _ := res.LastInsertId()
	var c models.CustomerCategory
	if err := db.QueryRowContext(ctx, "SELECT id, name, created_at FROM customer_categories WHERE id = ?;", id).Scan(&c.ID, &c.Name, &c.CreatedAt); err != nil {
		return nil, err
	}
	return &c, nil
}

// DeleteCategory deletes a category by ID. Linked customers become uncategorized via ON DELETE SET NULL.
func DeleteCategory(ctx context.Context, db *sql.DB, id int64) error {
	res, err := db.ExecContext(ctx, "DELETE FROM customer_categories WHERE id = ?;", id)
	if err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "failed deleting category", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return apperrors.New(apperrors.CodeNotFound, "category not found")
	}
	return nil
}

func nullStr(ns sql.NullString) *string {
	if !ns.Valid || strings.TrimSpace(ns.String) == "" {
		return nil
	}
	v := ns.String
	return &v
}
