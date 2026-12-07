package migrations

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"io/fs"
	"sort"
	"strconv"
	"strings"

	"salesmonitor/backend/internal/database/backup"
	"salesmonitor/backend/internal/database/integrity"
	apperrors "salesmonitor/backend/internal/domain/errors"
	embedded "salesmonitor/backend/migrations"
)

// Migration describes a single embedded, checksum-verified SQL migration.
type Migration struct {
	Version         int
	Description     string
	Filename        string
	SQL             string
	ChecksumSHA256  string
	RequiresRebuild bool
}

// MigrationStatus reports the outcome of running migrations.
type MigrationStatus struct {
	PreviousVersion int    `json:"previous_version"`
	CurrentVersion  int    `json:"current_version"`
	AppliedCount    int    `json:"applied_count"`
	SnapshotPath    string `json:"snapshot_path,omitempty"`
}

// LoadEmbedded reads all *.sql migrations from backend/migrations and computes SHA-256 checksums.
func LoadEmbedded() ([]Migration, error) {
	entries, err := fs.ReadDir(embedded.Files, ".")
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeMigration, "failed to read embedded migrations", err)
	}

	var list []Migration
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}
		parts := strings.SplitN(strings.TrimSuffix(entry.Name(), ".sql"), "_", 2)
		if len(parts) < 2 {
			continue
		}
		ver, err := strconv.Atoi(parts[0])
		if err != nil {
			return nil, apperrors.Wrap(apperrors.CodeMigration, "invalid migration version prefix: "+entry.Name(), err)
		}
		raw, err := fs.ReadFile(embedded.Files, entry.Name())
		if err != nil {
			return nil, apperrors.Wrap(apperrors.CodeMigration, "failed to read migration "+entry.Name(), err)
		}
		sqlStr := string(raw)
		sum := sha256.Sum256(raw)
		list = append(list, Migration{
			Version:         ver,
			Description:     strings.ReplaceAll(parts[1], "_", " "),
			Filename:        entry.Name(),
			SQL:             sqlStr,
			ChecksumSHA256:  hex.EncodeToString(sum[:]),
			RequiresRebuild: strings.Contains(sqlStr, "-- rebuild:true"),
		})
	}

	sort.Slice(list, func(i, j int) bool { return list[i].Version < list[j].Version })

	for i := 1; i < len(list); i++ {
		if list[i].Version == list[i-1].Version {
			return nil, apperrors.New(apperrors.CodeMigration, fmt.Sprintf("duplicate migration version %d", list[i].Version))
		}
	}
	return list, nil
}

// Run executes pending migrations atomically with downgrade protection, checksum drift detection,
// encrypted pre-migration backup snapshot (when upgrading an existing non-empty DB), and post-check.
func Run(ctx context.Context, db *sql.DB, dbPath, snapshotDir, companyCode, passphrase, appVersion string) (*MigrationStatus, error) {
	if db == nil {
		return nil, apperrors.New(apperrors.CodeDatabase, "database connection is nil")
	}

	all, err := LoadEmbedded()
	if err != nil {
		return nil, err
	}
	if len(all) == 0 {
		return nil, apperrors.New(apperrors.CodeMigration, "no embedded migrations found")
	}

	if _, err := db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version         INTEGER PRIMARY KEY,
			description     TEXT NOT NULL,
			applied_at      TEXT NOT NULL DEFAULT (datetime('now')),
			checksum_sha256 TEXT NOT NULL,
			app_version     TEXT NOT NULL
		);
	`); err != nil {
		return nil, apperrors.Wrap(apperrors.CodeMigration, "failed to ensure schema_migrations table", err)
	}

	applied := make(map[int]string)
	rows, err := db.QueryContext(ctx, "SELECT version, checksum_sha256 FROM schema_migrations ORDER BY version ASC;")
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeMigration, "failed to read schema_migrations", err)
	}
	maxApplied := 0
	for rows.Next() {
		var ver int
		var chk string
		if err := rows.Scan(&ver, &chk); err != nil {
			_ = rows.Close()
			return nil, apperrors.Wrap(apperrors.CodeMigration, "failed to scan schema_migrations", err)
		}
		applied[ver] = chk
		if ver > maxApplied {
			maxApplied = ver
		}
	}
	_ = rows.Close()

	latestVer := all[len(all)-1].Version
	if maxApplied > latestVer {
		return nil, apperrors.New(
			apperrors.CodeDowngrade,
			fmt.Sprintf("database schema v%d is newer than application target v%d; upgrade application to avoid data loss", maxApplied, latestVer),
		)
	}

	// Verify previously applied migration checksums against drift/tampering.
	for _, m := range all {
		if existingChk, ok := applied[m.Version]; ok {
			if existingChk != m.ChecksumSHA256 {
				return nil, apperrors.New(
					apperrors.CodeMigration,
					fmt.Sprintf("migration v%d checksum mismatch (stored=%s, embedded=%s); refusing unsafe startup", m.Version, existingChk, m.ChecksumSHA256),
				)
			}
		}
	}

	status := &MigrationStatus{PreviousVersion: maxApplied, CurrentVersion: maxApplied}

	var pending []Migration
	for _, m := range all {
		if _, ok := applied[m.Version]; !ok {
			pending = append(pending, m)
		}
	}
	if len(pending) == 0 {
		return status, nil
	}

	// Create encrypted pre-migration backup snapshot if upgrading an existing populated DB.
	if maxApplied > 0 && dbPath != "" && snapshotDir != "" && passphrase != "" {
		snapPath, err := backup.CreateSnapshotFile(ctx, db, dbPath, snapshotDir, companyCode, maxApplied, passphrase, appVersion)
		if err != nil {
			return nil, apperrors.Wrap(apperrors.CodeBackup, "pre-migration encrypted backup failed; aborting upgrade safely", err)
		}
		status.SnapshotPath = snapPath
	}

	for _, m := range pending {
		if m.RequiresRebuild {
			if _, err := db.ExecContext(ctx, "PRAGMA foreign_keys = OFF;"); err != nil {
				return nil, apperrors.Wrap(apperrors.CodeMigration, "failed to disable foreign keys for table rebuild", err)
			}
		}

		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			if m.RequiresRebuild {
				_, _ = db.ExecContext(ctx, "PRAGMA foreign_keys = ON;")
			}
			return nil, apperrors.Wrap(apperrors.CodeMigration, fmt.Sprintf("failed to begin tx for v%d", m.Version), err)
		}

		if _, err := tx.ExecContext(ctx, m.SQL); err != nil {
			_ = tx.Rollback()
			if m.RequiresRebuild {
				_, _ = db.ExecContext(ctx, "PRAGMA foreign_keys = ON;")
			}
			return nil, apperrors.Wrap(apperrors.CodeMigration, fmt.Sprintf("migration v%d (%s) failed and rolled back", m.Version, m.Filename), err)
		}

		if _, err := tx.ExecContext(
			ctx,
			"INSERT INTO schema_migrations (version, description, checksum_sha256, app_version) VALUES (?, ?, ?, ?);",
			m.Version, m.Description, m.ChecksumSHA256, appVersion,
		); err != nil {
			_ = tx.Rollback()
			if m.RequiresRebuild {
				_, _ = db.ExecContext(ctx, "PRAGMA foreign_keys = ON;")
			}
			return nil, apperrors.Wrap(apperrors.CodeMigration, fmt.Sprintf("failed recording migration v%d", m.Version), err)
		}

		if err := tx.Commit(); err != nil {
			if m.RequiresRebuild {
				_, _ = db.ExecContext(ctx, "PRAGMA foreign_keys = ON;")
			}
			return nil, apperrors.Wrap(apperrors.CodeMigration, fmt.Sprintf("failed committing migration v%d", m.Version), err)
		}

		if m.RequiresRebuild {
			_, _ = db.ExecContext(ctx, "PRAGMA foreign_keys = ON;")
		}

		// Verify foreign keys after every structural change.
		check, err := integrity.Verify(ctx, db)
		if err != nil {
			return nil, apperrors.Wrap(apperrors.CodeMigration, fmt.Sprintf("post-migration verification failed at v%d", m.Version), err)
		}
		if check.ForeignKeyErrors > 0 || !check.IntegrityOK {
			return nil, apperrors.New(
				apperrors.CodeMigration,
				fmt.Sprintf("integrity/foreign-key violation detected after migration v%d (fk_errors=%d, integrity=%v); restore snapshot %s",
					m.Version, check.ForeignKeyErrors, check.IntegrityOK, status.SnapshotPath),
			)
		}

		status.AppliedCount++
		status.CurrentVersion = m.Version
	}

	return status, nil
}
