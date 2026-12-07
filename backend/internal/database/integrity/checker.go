package integrity

import (
	"context"
	"database/sql"
	"strings"

	apperrors "salesmonitor/backend/internal/domain/errors"
)

// CheckResult summarizes database health, foreign key integrity, and optimization status.
type CheckResult struct {
	IntegrityOK       bool     `json:"integrity_ok"`
	IntegrityMessages []string `json:"integrity_messages"`
	ForeignKeyErrors  int      `json:"foreign_key_errors"`
	SchemaVersion     int      `json:"schema_version"`
	CipherVersion     string   `json:"cipher_version"`
	JournalMode       string   `json:"journal_mode"`
}

// Verify runs PRAGMA integrity_check and PRAGMA foreign_key_check against db.
func Verify(ctx context.Context, db *sql.DB) (*CheckResult, error) {
	if db == nil {
		return nil, apperrors.New(apperrors.CodeDatabase, "database connection is nil")
	}

	res := &CheckResult{}
	rows, err := db.QueryContext(ctx, "PRAGMA integrity_check;")
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "PRAGMA integrity_check failed", err)
	}
	defer rows.Close()

	for rows.Next() {
		var msg string
		if err := rows.Scan(&msg); err != nil {
			return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed to read integrity_check output", err)
		}
		res.IntegrityMessages = append(res.IntegrityMessages, msg)
	}
	if err := rows.Err(); err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "integrity_check iteration failed", err)
	}
	res.IntegrityOK = len(res.IntegrityMessages) == 1 && strings.EqualFold(strings.TrimSpace(res.IntegrityMessages[0]), "ok")

	fkRows, err := db.QueryContext(ctx, "PRAGMA foreign_key_check;")
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "PRAGMA foreign_key_check failed", err)
	}
	defer fkRows.Close()

	for fkRows.Next() {
		res.ForeignKeyErrors++
	}
	if err := fkRows.Err(); err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "foreign_key_check iteration failed", err)
	}

	_ = db.QueryRowContext(ctx, "PRAGMA cipher_version;").Scan(&res.CipherVersion)
	_ = db.QueryRowContext(ctx, "PRAGMA journal_mode;").Scan(&res.JournalMode)

	var ver sql.NullInt64
	_ = db.QueryRowContext(ctx, "SELECT COALESCE(MAX(version), 0) FROM schema_migrations;").Scan(&ver)
	res.SchemaVersion = int(ver.Int64)

	return res, nil
}

// Optimize runs PRAGMA wal_checkpoint(TRUNCATE), VACUUM, and ANALYZE on the encrypted database.
func Optimize(ctx context.Context, db *sql.DB) error {
	if db == nil {
		return apperrors.New(apperrors.CodeDatabase, "database connection is nil")
	}
	if _, err := db.ExecContext(ctx, "PRAGMA wal_checkpoint(TRUNCATE);"); err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "WAL checkpoint failed during optimize", err)
	}
	if _, err := db.ExecContext(ctx, "VACUUM;"); err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "VACUUM failed", err)
	}
	if _, err := db.ExecContext(ctx, "ANALYZE;"); err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "ANALYZE failed", err)
	}
	return nil
}
