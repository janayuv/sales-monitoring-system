package backup

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"salesmonitor/backend/internal/config"
	"salesmonitor/backend/internal/database/connection"
	"salesmonitor/backend/internal/database/integrity"
	apperrors "salesmonitor/backend/internal/domain/errors"
	"salesmonitor/backend/internal/security"
)

// BackupMetadata describes the encrypted .smsbak envelope manifest authenticated via AES-256-GCM AAD.
type BackupMetadata struct {
	FormatVersion   int    `json:"format_version"`
	CompanyCode     string `json:"company_code"`
	SchemaVersion   int    `json:"schema_version"`
	AppVersion      string `json:"app_version"`
	CreatedAtUTC    string `json:"created_at_utc"`
	PlaintextSHA256 string `json:"plaintext_sha256"`
	PayloadBytes    int64  `json:"payload_bytes"`
}

// CreateEncryptedBackup creates an atomic SQLCipher checkpoint copy and wraps it inside
// an AES-256-GCM .smsbak file protected with backupPassphrase.
func CreateEncryptedBackup(
	ctx context.Context,
	db *sql.DB,
	sourceDBPath, outputPath, companyCode, backupPassphrase, appVersion string,
) (*BackupMetadata, error) {
	if db == nil {
		return nil, apperrors.New(apperrors.CodeBackup, "no active database connection")
	}
	if _, err := db.ExecContext(ctx, "PRAGMA wal_checkpoint(TRUNCATE);"); err != nil {
		return nil, apperrors.Wrap(apperrors.CodeBackup, "failed to checkpoint WAL before backup", err)
	}

	if err := os.MkdirAll(filepath.Dir(outputPath), 0o700); err != nil {
		return nil, apperrors.Wrap(apperrors.CodeBackup, "failed to prepare backup directory", err)
	}

	// Stage an exact binary copy of the SQLCipher-encrypted database after WAL truncation.
	rawDB, err := os.ReadFile(sourceDBPath)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeBackup, "failed to read checkpointed database file", err)
	}

	var schemaVer sql.NullInt64
	_ = db.QueryRowContext(ctx, "SELECT COALESCE(MAX(version), 0) FROM schema_migrations;").Scan(&schemaVer)

	sum := sha256.Sum256(rawDB)
	meta := &BackupMetadata{
		FormatVersion:   1,
		CompanyCode:     companyCode,
		SchemaVersion:   int(schemaVer.Int64),
		AppVersion:      appVersion,
		CreatedAtUTC:    time.Now().UTC().Format(time.RFC3339),
		PlaintextSHA256: hex.EncodeToString(sum[:]),
		PayloadBytes:    int64(len(rawDB)),
	}

	metaJSON, err := json.Marshal(meta)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeBackup, "failed to encode backup manifest", err)
	}

	envelope, err := security.EncryptBackupAES256GCM(backupPassphrase, metaJSON, rawDB)
	if err != nil {
		return nil, err
	}

	tmpOut := outputPath + ".tmp"
	if err := os.WriteFile(tmpOut, envelope, 0o600); err != nil {
		return nil, apperrors.Wrap(apperrors.CodeBackup, "failed to write encrypted backup file", err)
	}
	if err := os.Rename(tmpOut, outputPath); err != nil {
		_ = os.Remove(tmpOut)
		return nil, apperrors.Wrap(apperrors.CodeBackup, "failed to finalize encrypted backup file", err)
	}
	return meta, nil
}

// CreateSnapshotFile creates a pre-migration encrypted backup snapshot and enforces retention policy.
func CreateSnapshotFile(
	ctx context.Context,
	db *sql.DB,
	sourceDBPath, snapshotDir, companyCode string,
	schemaVersion int,
	passphrase, appVersion string,
) (string, error) {
	ts := time.Now().UTC().Format("20060102T150405Z")
	name := fmt.Sprintf("company_%s_pre_v%d_%s.smsbak", companyCode, schemaVersion, ts)
	target := filepath.Join(snapshotDir, name)
	if _, err := CreateEncryptedBackup(ctx, db, sourceDBPath, target, companyCode, passphrase, appVersion); err != nil {
		return "", err
	}
	enforceRetention(snapshotDir, fmt.Sprintf("company_%s_pre_", companyCode), config.PreMigRetentionCount)
	return target, nil
}

// RestoreEncryptedBackup decrypts a .smsbak file, verifies SHA-256, unlocks the inner SQLCipher DB,
// runs PRAGMA integrity_check and foreign_key_check in staging, and then atomically replaces destDBPath.
func RestoreEncryptedBackup(
	ctx context.Context,
	backupPath, destDBPath, backupPassphrase, dbPassphrase string,
) (*BackupMetadata, error) {
	envelope, err := os.ReadFile(backupPath)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeBackup, "failed to read backup file", err)
	}

	metaJSON, rawDB, err := security.DecryptBackupAES256GCM(backupPassphrase, envelope)
	if err != nil {
		return nil, err
	}

	var meta BackupMetadata
	if err := json.Unmarshal(metaJSON, &meta); err != nil {
		return nil, apperrors.Wrap(apperrors.CodeBackup, "invalid backup manifest metadata", err)
	}

	sum := sha256.Sum256(rawDB)
	if hex.EncodeToString(sum[:]) != meta.PlaintextSHA256 {
		return nil, apperrors.New(apperrors.CodeBackup, "backup SHA-256 checksum mismatch after decryption")
	}

	if err := os.MkdirAll(filepath.Dir(destDBPath), 0o700); err != nil {
		return nil, apperrors.Wrap(apperrors.CodeBackup, "failed to create restore directory", err)
	}

	stagingPath := destDBPath + ".restore_staging"
	_ = os.Remove(stagingPath)
	if err := os.WriteFile(stagingPath, rawDB, 0o600); err != nil {
		return nil, apperrors.Wrap(apperrors.CodeBackup, "failed to write staging database", err)
	}

	// Verify the restored SQLCipher DB opens cleanly and passes integrity & FK checks before replacing live file.
	handle, err := connection.OpenEncrypted(ctx, connection.OpenOptions{
		Path:         stagingPath,
		Passphrase:   dbPassphrase,
		CreateIfMiss: false,
		TestWALMode:  false,
	})
	if err != nil {
		_ = os.Remove(stagingPath)
		return nil, apperrors.Wrap(apperrors.CodeBackup, "restored database failed SQLCipher unlock verification", err)
	}

	check, err := integrity.Verify(ctx, handle.DB)
	_ = handle.DB.Close()
	if err != nil || !check.IntegrityOK || check.ForeignKeyErrors > 0 {
		_ = os.Remove(stagingPath)
		return nil, apperrors.Wrap(apperrors.CodeBackup, "restored database failed integrity/foreign_key check", err)
	}

	// Remove stale WAL/SHM sidecars on destination before swapping.
	_ = os.Remove(destDBPath + "-wal")
	_ = os.Remove(destDBPath + "-shm")
	_ = os.Remove(destDBPath)

	if err := os.Rename(stagingPath, destDBPath); err != nil {
		_ = os.Remove(stagingPath)
		return nil, apperrors.Wrap(apperrors.CodeBackup, "failed to finalize restored database", err)
	}
	return &meta, nil
}

func enforceRetention(dir, prefix string, maxKeep int) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	var matching []os.DirEntry
	for _, e := range entries {
		if !e.IsDir() && strings.HasPrefix(e.Name(), prefix) && strings.HasSuffix(e.Name(), ".smsbak") {
			matching = append(matching, e)
		}
	}
	if len(matching) <= maxKeep {
		return
	}
	sort.Slice(matching, func(i, j int) bool {
		return matching[i].Name() < matching[j].Name()
	})
	for i := 0; i < len(matching)-maxKeep; i++ {
		_ = os.Remove(filepath.Join(dir, matching[i].Name()))
	}
}
