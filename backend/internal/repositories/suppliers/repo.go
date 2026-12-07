package suppliers

import (
	"context"
	"database/sql"

	apperrors "salesmonitor/backend/internal/domain/errors"
	"salesmonitor/backend/internal/domain/models"
)

// List returns all suppliers ordered by supplier_name.
func List(ctx context.Context, db *sql.DB) ([]models.SupplierRow, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id, supplier_code, supplier_name, gstin, state_code, address
		FROM suppliers
		ORDER BY supplier_name COLLATE NOCASE ASC;
	`)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed listing suppliers", err)
	}
	defer rows.Close()

	var out []models.SupplierRow
	for rows.Next() {
		var r models.SupplierRow
		var gstin, sc, addr sql.NullString
		if err := rows.Scan(&r.ID, &r.SupplierCode, &r.SupplierName, &gstin, &sc, &addr); err != nil {
			return nil, err
		}
		if gstin.Valid {
			r.GSTIN = &gstin.String
		}
		if sc.Valid {
			r.StateCode = &sc.String
		}
		if addr.Valid {
			r.Address = &addr.String
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
