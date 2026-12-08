use crate::error::AppError;
use rusqlite::Connection;
use serde::{Deserialize, Serialize};
use std::fs;
use std::path::{Path, PathBuf};
use ts_rs::TS;

/// Header metadata stored inside backup archives for verification
#[derive(Debug, Serialize, Deserialize, Clone, TS)]
#[ts(export, export_to = "../../src/types/bindings/BackupMetadata.ts")]
pub struct BackupMetadata {
    pub schema_version: i32,
    pub app_version: String,
    pub timestamp: String,
    pub company_code: String,
    pub financial_year: String,
    pub db_file_name: String,
    pub db_size_bytes: u64,
}

/// Result payload for database maintenance routines
#[derive(Debug, Serialize, Deserialize, Clone, TS)]
#[ts(export, export_to = "../../src/types/bindings/MaintenanceResult.ts")]
pub struct MaintenanceResult {
    pub routine: String,
    pub status: String,
    pub details: String,
    pub duration_ms: u64,
}

pub struct MaintenanceService;

impl MaintenanceService {
    /// Runs SQLite PRAGMA integrity_check to verify database file health.
    pub fn run_integrity_check(conn: &Connection) -> Result<MaintenanceResult, AppError> {
        let start = std::time::Instant::now();
        let mut stmt = conn
            .prepare("PRAGMA integrity_check")
            .map_err(|e| AppError::Db {
                code: "ERR_DB_003".to_string(),
                message: format!("Failed to prepare integrity check: {}", e),
            })?;

        let result_str: String =
            stmt.query_row([], |row| row.get(0))
                .map_err(|e| AppError::Db {
                    code: "ERR_DB_003".to_string(),
                    message: format!("Failed to run integrity check: {}", e),
                })?;

        let duration = start.elapsed().as_millis() as u64;

        if result_str == "ok" {
            Ok(MaintenanceResult {
                routine: "PRAGMA integrity_check".to_string(),
                status: "HEALTHY".to_string(),
                details: "Database file passed integrity verification with zero errors."
                    .to_string(),
                duration_ms: duration,
            })
        } else {
            Err(AppError::Backup {
                code: "ERR_BACKUP_001".to_string(),
                message: format!("Database integrity check failed: {}", result_str),
            })
        }
    }

    /// Runs VACUUM and ANALYZE to defragment SQLite storage and rebuild query optimizer statistics.
    pub fn optimize_and_vacuum(conn: &Connection) -> Result<MaintenanceResult, AppError> {
        let start = std::time::Instant::now();

        // Run ANALYZE first to gather statistics
        conn.execute("ANALYZE", []).map_err(|e| AppError::Db {
            code: "ERR_DB_003".to_string(),
            message: format!("Failed to run ANALYZE: {}", e),
        })?;

        // Run VACUUM to reclaim free pages and defragment
        conn.execute("VACUUM", []).map_err(|e| AppError::Db {
            code: "ERR_DB_003".to_string(),
            message: format!("Failed to run VACUUM: {}", e),
        })?;

        let duration = start.elapsed().as_millis() as u64;

        Ok(MaintenanceResult {
            routine: "VACUUM & ANALYZE".to_string(),
            status: "OPTIMIZED".to_string(),
            details: "Database storage defragmented and query execution plans updated.".to_string(),
            duration_ms: duration,
        })
    }

    /// Fetches the current database schema version from schema_migrations table.
    pub fn get_schema_version(conn: &Connection) -> Result<i32, AppError> {
        let version: i32 = conn
            .query_row(
                "SELECT COALESCE(MAX(version), 0) FROM schema_migrations",
                [],
                |row| row.get(0),
            )
            .unwrap_or(0);
        Ok(version)
    }

    /// Generates backup metadata for a given company profile connection.
    pub fn build_backup_metadata(
        conn: &Connection,
        company_code: &str,
        financial_year: &str,
        db_size_bytes: u64,
    ) -> Result<BackupMetadata, AppError> {
        let schema_version = Self::get_schema_version(conn)?;
        let timestamp = chrono::Local::now().to_rfc3339();

        Ok(BackupMetadata {
            schema_version,
            app_version: env!("CARGO_PKG_VERSION").to_string(),
            timestamp,
            company_code: company_code.to_string(),
            financial_year: financial_year.to_string(),
            db_file_name: format!("company_{}.db", company_code),
            db_size_bytes,
        })
    }

    /// Creates a real encrypted SQLite/SQLCipher backup at `output_path` and writes a
    /// companion `.meta.json` sidecar containing `BackupMetadata`.
    pub fn create_backup(
        conn: &Connection,
        company_code: &str,
        financial_year: &str,
        output_path: &Path,
    ) -> Result<BackupMetadata, AppError> {
        if output_path.as_os_str().is_empty() {
            return Err(AppError::Backup {
                code: "ERR_BACKUP_001".to_string(),
                message: "Backup output path cannot be empty".to_string(),
            });
        }

        // 1. Verify database integrity before backing up
        Self::run_integrity_check(conn)?;

        // 2. Ensure target parent directory exists
        if let Some(parent) = output_path.parent() {
            if !parent.as_os_str().is_empty() && !parent.exists() {
                fs::create_dir_all(parent).map_err(|e| AppError::Backup {
                    code: "ERR_BACKUP_001".to_string(),
                    message: format!("Failed to create backup directory: {}", e),
                })?;
            }
        }

        // 3. Resolve attached `main` database file path
        let main_db_path: Option<String> = conn
            .query_row(
                "SELECT file FROM pragma_database_list WHERE name = 'main'",
                [],
                |row| row.get(0),
            )
            .ok();

        let source_path = main_db_path
            .as_deref()
            .map(str::trim)
            .filter(|p| !p.is_empty())
            .map(PathBuf::from);

        // Stage to a temporary file in the same directory for atomic replacement
        let temp_name = format!(
            ".{}.tmp.{}",
            output_path
                .file_name()
                .and_then(|n| n.to_str())
                .unwrap_or("backup"),
            std::process::id()
        );
        let temp_path = output_path.with_file_name(temp_name);

        if let Some(src) = source_path {
            if !src.exists() {
                return Err(AppError::Backup {
                    code: "ERR_BACKUP_001".to_string(),
                    message: format!("Source database file not found: {:?}", src),
                });
            }

            // Flush all WAL pages into the main encrypted database file
            conn.query_row("PRAGMA wal_checkpoint(TRUNCATE);", [], |_| Ok(()))
                .map_err(|e| AppError::Backup {
                    code: "ERR_BACKUP_001".to_string(),
                    message: format!("Failed to checkpoint WAL before backup: {}", e),
                })?;

            if let Err(e) = fs::copy(&src, &temp_path) {
                let _ = fs::remove_file(&temp_path);
                return Err(AppError::Backup {
                    code: "ERR_BACKUP_001".to_string(),
                    message: format!("Failed to copy database to backup path: {}", e),
                });
            }
        } else {
            // In-memory database fallback (used by unit tests)
            let backup_res = {
                let mut dest_conn = Connection::open(&temp_path).map_err(|e| AppError::Backup {
                    code: "ERR_BACKUP_001".to_string(),
                    message: format!("Failed to open backup destination: {}", e),
                })?;
                let backup = rusqlite::backup::Backup::new(conn, &mut dest_conn).map_err(|e| {
                    AppError::Backup {
                        code: "ERR_BACKUP_001".to_string(),
                        message: format!("Failed to initialize SQLite backup: {}", e),
                    }
                })?;
                backup
                    .run_to_completion(100, std::time::Duration::from_millis(5), None)
                    .map_err(|e| AppError::Backup {
                        code: "ERR_BACKUP_001".to_string(),
                        message: format!("Failed to run SQLite backup: {}", e),
                    })
            };
            if let Err(e) = backup_res {
                let _ = fs::remove_file(&temp_path);
                return Err(e);
            }
        }

        if let Err(e) = fs::rename(&temp_path, output_path) {
            let _ = fs::remove_file(&temp_path);
            return Err(AppError::Backup {
                code: "ERR_BACKUP_001".to_string(),
                message: format!("Failed to finalize backup file: {}", e),
            });
        }

        let db_size_bytes = fs::metadata(output_path)
            .map(|m| m.len())
            .map_err(|e| AppError::Backup {
                code: "ERR_BACKUP_001".to_string(),
                message: format!("Failed to inspect backup file size: {}", e),
            })?;

        if db_size_bytes == 0 {
            return Err(AppError::Backup {
                code: "ERR_BACKUP_001".to_string(),
                message: "Backup file was created empty (0 bytes)".to_string(),
            });
        }

        let meta = Self::build_backup_metadata(conn, company_code, financial_year, db_size_bytes)?;

        // Write companion metadata sidecar next to the binary backup file
        if let Ok(meta_json) = serde_json::to_string_pretty(&meta) {
            let sidecar_path = PathBuf::from(format!("{}.meta.json", output_path.display()));
            if let Err(e) = fs::write(&sidecar_path, meta_json) {
                log::warn!(
                    "Backup succeeded, but failed to write metadata sidecar {:?}: {}",
                    sidecar_path,
                    e
                );
            }
        }

        Ok(meta)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_integrity_check_on_in_memory_db() {
        let conn = Connection::open_in_memory().unwrap();
        let res = MaintenanceService::run_integrity_check(&conn).unwrap();
        assert_eq!(res.status, "HEALTHY");
        assert_eq!(res.routine, "PRAGMA integrity_check");
    }

    #[test]
    fn test_vacuum_and_analyze_on_in_memory_db() {
        let conn = Connection::open_in_memory().unwrap();
        conn.execute("CREATE TABLE test_tbl (id INT PRIMARY KEY, val TEXT)", [])
            .unwrap();
        conn.execute("INSERT INTO test_tbl VALUES (1, 'hello')", [])
            .unwrap();

        let res = MaintenanceService::optimize_and_vacuum(&conn).unwrap();
        assert_eq!(res.status, "OPTIMIZED");
    }

    #[test]
    fn test_schema_version_lookup() {
        let conn = Connection::open_in_memory().unwrap();
        conn.execute(
            "CREATE TABLE schema_migrations (version INT PRIMARY KEY, applied_at TEXT)",
            [],
        )
        .unwrap();
        conn.execute("INSERT INTO schema_migrations VALUES (1, '2026-07-20')", [])
            .unwrap();

        let ver = MaintenanceService::get_schema_version(&conn).unwrap();
        assert_eq!(ver, 1);
    }

    #[test]
    fn test_create_backup_copies_encrypted_sqlite_data_and_metadata() {
        let test_dir = std::env::temp_dir().join(format!(
            "sms_backup_cmd_test_{}",
            chrono::Local::now().timestamp_nanos_opt().unwrap_or(0)
        ));
        std::fs::create_dir_all(&test_dir).unwrap();
        let db_path = test_dir.join("company_ACME.db");
        let backup_path = test_dir.join("ACME_backup.bak");
        let key = "TestCipherKey#2026";

        {
            let conn = Connection::open(&db_path).unwrap();
            conn.pragma_update(None, "key", key).unwrap();
            conn.execute_batch(
                "PRAGMA journal_mode = WAL;
                 CREATE TABLE schema_migrations (version INTEGER PRIMARY KEY, applied_at TEXT);
                 INSERT INTO schema_migrations VALUES (14, '2026-12-07');
                 CREATE TABLE invoices (id INTEGER PRIMARY KEY, invoice_number TEXT NOT NULL);
                 INSERT INTO invoices (invoice_number) VALUES ('INV-BACKUP-001');",
            )
            .unwrap();

            let meta = MaintenanceService::create_backup(
                &conn,
                "ACME",
                "FY 2025-26",
                &backup_path,
            )
            .unwrap();

            assert_eq!(meta.schema_version, 14);
            assert_eq!(meta.app_version, env!("CARGO_PKG_VERSION"));
            assert_eq!(meta.company_code, "ACME");
            assert_eq!(meta.db_file_name, "company_ACME.db");
            assert!(meta.db_size_bytes > 0, "Backup size must be non-zero");
        }

        assert!(backup_path.exists(), "Backup file must exist");

        // Must remain SQLCipher encrypted
        let unauth = Connection::open(&backup_path).unwrap();
        assert!(
            unauth
                .query_row("SELECT invoice_number FROM invoices", [], |r| r.get::<_, String>(0))
                .is_err(),
            "Backup file must remain SQLCipher encrypted"
        );

        // Must decrypt with key and contain full data
        let auth = Connection::open(&backup_path).unwrap();
        auth.pragma_update(None, "key", key).unwrap();
        let inv_no: String = auth
            .query_row("SELECT invoice_number FROM invoices", [], |r| r.get(0))
            .unwrap();
        assert_eq!(inv_no, "INV-BACKUP-001");

        let _ = std::fs::remove_dir_all(&test_dir);
    }
}
