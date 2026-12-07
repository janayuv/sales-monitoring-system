package connection

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"

	apperrors "salesmonitor/backend/internal/domain/errors"

	sqlite3 "github.com/mutecomm/go-sqlcipher/v4"
)

const customDriverName = "sqlite3_sqlcipher_next"

var registerOnce sync.Once

// OpenOptions configures opening or creating a SQLCipher-encrypted workspace database.
type OpenOptions struct {
	Path          string
	Passphrase    string
	CreateIfMiss  bool
	TestWALMode   bool
}

// Handle wraps an open encrypted SQLCipher *sql.DB connection pool and metadata.
type Handle struct {
	DB          *sql.DB
	Path        string
	CompanyCode string
	CipherVer   string
	JournalMode string
	ForeignKeys bool
}

// Manager serializes safe opening, closing, and path resolution of active company databases.
type Manager struct {
	mu     sync.RWMutex
	active *Handle
}

// NewManager creates an empty SQLCipher connection manager.
func NewManager() *Manager {
	return &Manager{}
}

// OpenEncrypted validates and opens a SQLCipher 4 encrypted database without any fallback to plain SQLite.
func OpenEncrypted(ctx context.Context, opts OpenOptions) (*Handle, error) {
	if strings.TrimSpace(opts.Path) == "" {
		return nil, apperrors.New(apperrors.CodeValidation, "database path is required")
	}
	if len(opts.Passphrase) < 8 {
		return nil, apperrors.New(apperrors.CodeValidation, "database passphrase must be at least 8 characters")
	}

	absPath, err := filepath.Abs(filepath.Clean(opts.Path))
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeValidation, "invalid database path", err)
	}

	if _, statErr := os.Stat(absPath); os.IsNotExist(statErr) && !opts.CreateIfMiss {
		return nil, apperrors.New(apperrors.CodeNotFound, "database file does not exist")
	} else if statErr == nil {
		// Refuse unencrypted SQLite files before SQLCipher touches them.
		if err := rejectPlaintextSQLite(absPath); err != nil {
			return nil, err
		}
	}

	if err := os.MkdirAll(filepath.Dir(absPath), 0o700); err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed to create database directory", err)
	}

	registerSQLCipherDriver()

	// Apply cipher key, page size, foreign keys, busy timeout via DSN supported by go-sqlcipher/v4.
	// Note: go-sqlcipher reads _pragma_* and _fk=1/_busy_timeout; we ALSO enforce them explicitly
	// after open and bound single writer connection for SQLite concurrency safety.
	escapedKey := url.QueryEscape(opts.Passphrase)
	dsn := fmt.Sprintf(
		"file:%s?_pragma_key=%s&_pragma_cipher_page_size=4096&_fk=1&_busy_timeout=5000",
		filepath.ToSlash(absPath),
		escapedKey,
	)

	db, err := sql.Open(customDriverName, dsn)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "failed to initialize SQLCipher handle", err)
	}
	// SQLite/SQLCipher executes safest with single writer connection + foreign_keys verified on that connection.
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	cleanup := func(cause error) (*Handle, error) {
		_ = db.Close()
		return nil, cause
	}

	// Verify SQLCipher engine is active (never silent plain SQLite fallback).
	var cipherVer string
	if err := db.QueryRowContext(ctx, "PRAGMA cipher_version;").Scan(&cipherVer); err != nil || strings.TrimSpace(cipherVer) == "" {
		return cleanup(apperrors.Wrap(apperrors.CodeEncryption, "SQLCipher extension is not active; refusing unencrypted SQLite", err))
	}

	// Verify passphrase can decrypt sqlite_master.
	var tblCount int
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_master;").Scan(&tblCount); err != nil {
		return cleanup(apperrors.Wrap(apperrors.CodeEncryption, "failed to unlock SQLCipher database (wrong passphrase or corrupt file)", err))
	}

	// Enforce foreign keys and runtime pragmas explicitly on the pooled connection.
	if _, err := db.ExecContext(ctx, `
		PRAGMA foreign_keys = ON;
		PRAGMA temp_store = MEMORY;
		PRAGMA cache_size = -64000;
		PRAGMA synchronous = NORMAL;
	`); err != nil {
		return cleanup(apperrors.Wrap(apperrors.CodeDatabase, "failed to apply SQLCipher session pragmas", err))
	}

	journalMode := "delete"
	if opts.TestWALMode {
		if err := db.QueryRowContext(ctx, "PRAGMA journal_mode = WAL;").Scan(&journalMode); err != nil {
			return cleanup(apperrors.Wrap(apperrors.CodeDatabase, "failed to enable WAL mode under SQLCipher", err))
		}
	}

	var fkState int
	if err := db.QueryRowContext(ctx, "PRAGMA foreign_keys;").Scan(&fkState); err != nil || fkState != 1 {
		return cleanup(apperrors.New(apperrors.CodeDatabase, "PRAGMA foreign_keys failed to enforce ON"))
	}

	return &Handle{
		DB:          db,
		Path:        absPath,
		CipherVer:   cipherVer,
		JournalMode: strings.ToUpper(journalMode),
		ForeignKeys: fkState == 1,
	}, nil
}

func registerSQLCipherDriver() {
	registerOnce.Do(func() {
		sql.Register(customDriverName, &sqlite3.SQLiteDriver{
			ConnectHook: func(conn *sqlite3.SQLiteConn) error {
				// Defensive per-connection foreign_keys guard whenever database/sql opens a new connection.
				_, err := conn.Exec("PRAGMA foreign_keys = ON;", nil)
				return err
			},
		})
	})
}

func rejectPlaintextSQLite(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "unable to inspect database header", err)
	}
	defer f.Close()

	var hdr [16]byte
	n, err := f.Read(hdr[:])
	if err != nil && n == 0 {
		return nil // empty newly created 0B file
	}
	if n >= 15 && string(hdr[:15]) == "SQLite format 3" {
		return apperrors.New(apperrors.CodeEncryption, "refusing to open unencrypted plain SQLite database")
	}
	return nil
}

// SetActive closes any previous database cleanly and replaces the active handle.
func (m *Manager) SetActive(h *Handle) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active != nil && m.active.DB != nil {
		_ = m.active.DB.Close()
	}
	m.active = h
	return nil
}

// Active returns the currently active database handle, or ErrAuthRequired/ErrNotFound if none is open.
func (m *Manager) Active() (*Handle, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.active == nil || m.active.DB == nil {
		return nil, apperrors.New(apperrors.CodeNotFound, "no active company workspace is currently open")
	}
	return m.active, nil
}

// Close closes the active database cleanly, checkpointing WAL if enabled.
func (m *Manager) Close(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active == nil || m.active.DB == nil {
		return nil
	}
	_, _ = m.active.DB.ExecContext(ctx, "PRAGMA wal_checkpoint(TRUNCATE);")
	err := m.active.DB.Close()
	m.active = nil
	return err
}
