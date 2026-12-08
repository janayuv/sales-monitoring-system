use crate::database::migrate::run_migrations;
use crate::error::AppError;
use rusqlite::Connection;
use std::fs;
use std::path::{Path, PathBuf};
use tauri::AppHandle;
use tauri::Manager;

pub struct DbConnectionManager;

impl DbConnectionManager {
    /// Validates `company_code` so it cannot escape the `databases` directory via path traversal.
    pub fn validate_company_code(company_code: &str) -> Result<&str, AppError> {
        if company_code.is_empty()
            || company_code.len() > 32
            || !company_code
                .chars()
                .all(|c| c.is_ascii_alphanumeric() || c == '_' || c == '-')
        {
            return Err(AppError::Validation {
                code: "ERR_VAL_COMPANY_CODE".to_string(),
                message: "Company code must be 1-32 characters using only letters, digits, '_' or '-'."
                    .to_string(),
            });
        }
        Ok(company_code)
    }

    /// Resolves `company_<company_code>.db` strictly inside `db_dir`.
    pub fn resolve_company_db_path(db_dir: &Path, company_code: &str) -> Result<PathBuf, AppError> {
        let valid_code = Self::validate_company_code(company_code)?;
        Ok(db_dir.join(format!("company_{}.db", valid_code)))
    }

    /// Opens an encrypted SQLCipher database, verifies decryption immediately so
    /// incorrect passphrases fail with `ERR_DB_002`, and applies connection PRAGMAs.
    pub fn open_encrypted_connection(
        db_path: &Path,
        company_code: &str,
        encryption_key: &str,
    ) -> Result<Connection, AppError> {
        let conn = Connection::open(db_path).map_err(|e| AppError::Db {
            code: "ERR_DB_002".to_string(),
            message: format!("Failed to open database file: {}", e),
        })?;

        conn.pragma_update(None, "key", encryption_key)
            .map_err(|e| AppError::Db {
                code: "ERR_DB_002".to_string(),
                message: format!("SQLCipher authentication failed: {}", e),
            })?;

        conn.query_row("SELECT count(*) FROM sqlite_master", [], |r| r.get::<_, i64>(0))
            .map_err(|_| AppError::Db {
                code: "ERR_DB_002".to_string(),
                message: format!(
                    "Unable to unlock profile '{}': incorrect SQLCipher password or invalid database file.",
                    company_code
                ),
            })?;

        conn.execute_batch(
            "PRAGMA journal_mode = WAL;
             PRAGMA synchronous = NORMAL;
             PRAGMA temp_store = MEMORY;
             PRAGMA cache_size = -64000;
             PRAGMA foreign_keys = ON;",
        )
        .map_err(|e| AppError::Db {
            code: "ERR_DB_003".to_string(),
            message: format!("Failed to configure connection PRAGMAs: {}", e),
        })?;

        Ok(conn)
    }

    /// Establishes an encrypted SQLCipher connection to a company's database file.
    /// The database is saved under the user AppData directory dynamically resolved by Tauri.
    pub fn connect(
        app_handle: &AppHandle,
        company_code: &str,
        encryption_key: &str,
    ) -> Result<Connection, AppError> {
        let valid_code = Self::validate_company_code(company_code)?;
        let app_data_dir = app_handle
            .path()
            .app_data_dir()
            .map_err(|e| AppError::Internal(format!("Failed to resolve AppData path: {}", e)))?;

        let db_dir = app_data_dir.join("databases");
        if !db_dir.exists() {
            fs::create_dir_all(&db_dir).map_err(AppError::Io)?;
        }

        let db_path = Self::resolve_company_db_path(&db_dir, valid_code)?;
        log::info!("Connecting to database: {:?}", db_path);

        let mut conn =
            Self::open_encrypted_connection(&db_path, valid_code, encryption_key)?;

        // Check if there are pending migrations on an existing populated database
        let current_version: i32 = conn
            .query_row(
                "SELECT COALESCE(MAX(version), 0) FROM schema_migrations",
                [],
                |row| row.get(0),
            )
            .unwrap_or(0);

        let target_version = crate::database::migrate::get_migrations()
            .iter()
            .map(|m| m.version)
            .max()
            .unwrap_or(0);

        // If an existing database has pending migrations, take an encrypted snapshot before proceeding
        if current_version > 0 && current_version < target_version && db_path.exists() {
            let backup_dir = app_data_dir.join("backups").join("migrations");
            log::info!(
                "Existing database version (v{}) is behind target (v{}). Creating pre-migration snapshot for {}...",
                current_version,
                target_version,
                company_code
            );
            crate::database::snapshot::create_pre_migration_snapshot(
                &conn,
                &db_path,
                &backup_dir,
                company_code,
                target_version,
            )?;
        }

        // Run migrations
        run_migrations(&mut conn)?;

        Ok(conn)
    }

    /// Verifies database file health before restoring a backup.
    pub fn verify_integrity(conn: &Connection) -> Result<bool, AppError> {
        let integrity: String = conn
            .query_row("PRAGMA integrity_check;", [], |row| row.get(0))
            .map_err(|e| AppError::Db {
                code: "ERR_BACKUP_001".to_string(),
                message: format!("Integrity check failed: {}", e),
            })?;

        Ok(integrity == "ok")
    }

    /// Runs database optimization: VACUUM, ANALYZE and PRAGMA optimize.
    pub fn optimize(conn: &Connection) -> Result<(), AppError> {
        conn.execute("VACUUM;", []).map_err(|e| AppError::Db {
            code: "ERR_DB_003".to_string(),
            message: format!("VACUUM failed: {}", e),
        })?;

        conn.execute("ANALYZE;", []).map_err(|e| AppError::Db {
            code: "ERR_DB_003".to_string(),
            message: format!("ANALYZE failed: {}", e),
        })?;

        conn.execute("PRAGMA optimize;", [])
            .map_err(|e| AppError::Db {
                code: "ERR_DB_003".to_string(),
                message: format!("PRAGMA optimize failed: {}", e),
            })?;

        Ok(())
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::path::PathBuf;

    #[test]
    fn test_validate_company_code_rejects_path_traversal_and_invalid_chars() {
        let base = PathBuf::from("C:\\temp\\databases");
        for bad in [
            "",
            "   ",
            "../secret",
            "..\\secret",
            "sub/dir",
            "sub\\dir",
            "DEMO.db",
            "DEMO:stream",
            "BAD CODE",
            "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA",
        ] {
            let res = DbConnectionManager::resolve_company_db_path(&base, bad);
            assert!(res.is_err(), "Expected rejection for company_code {:?}", bad);
        }

        for good in ["DEMO", "ACME_2026", "plant-01"] {
            let path = DbConnectionManager::resolve_company_db_path(&base, good).unwrap();
            assert_eq!(path, base.join(format!("company_{}.db", good)));
        }
    }

    #[test]
    fn test_open_encrypted_connection_rejects_wrong_password_with_clear_err_db_002() {
        let temp_dir = std::env::temp_dir().join(format!(
            "sms_conn_test_{}_{}",
            std::process::id(),
            chrono::Utc::now().timestamp_nanos_opt().unwrap_or(0)
        ));
        fs::create_dir_all(&temp_dir).unwrap();
        let db_path = temp_dir.join("company_TEST.db");

        {
            let mut conn =
                DbConnectionManager::open_encrypted_connection(&db_path, "TEST", "secret123")
                    .unwrap();
            run_migrations(&mut conn).unwrap();
        }

        let err = DbConnectionManager::open_encrypted_connection(&db_path, "TEST", "wrong-pass")
            .unwrap_err();
        match err {
            AppError::Db { code, message } => {
                assert_eq!(code, "ERR_DB_002");
                assert!(
                    message.contains("incorrect SQLCipher password"),
                    "Unexpected message: {}",
                    message
                );
            }
            other => panic!("Expected ERR_DB_002, got {:?}", other),
        }

        let reopened =
            DbConnectionManager::open_encrypted_connection(&db_path, "TEST", "secret123").unwrap();
        let ver: i32 = reopened
            .query_row("SELECT MAX(version) FROM schema_migrations", [], |r| r.get(0))
            .unwrap();
        assert!(ver >= 15);
        drop(reopened);
        let _ = fs::remove_dir_all(&temp_dir);
    }
}
