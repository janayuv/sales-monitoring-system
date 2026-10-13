use crate::error::AppError;
use crate::models::domain_models::{PartInvoiceHistoryRow, PartSearchResult};
use crate::state::DbState;
use rusqlite::params;
use tauri::State;

#[tauri::command]
pub fn search_parts(
    state: State<'_, DbState>,
    query: Option<String>,
    supplier_id: Option<i64>,
    start_date: Option<String>,
    end_date: Option<String>,
    limit: Option<u32>,
) -> Result<Vec<PartSearchResult>, AppError> {
    let conn_guard = state
        .conn
        .lock()
        .map_err(|e| AppError::Internal(format!("Failed to acquire connection lock: {}", e)))?;
    let conn = conn_guard.as_ref().ok_or_else(|| AppError::Db {
        code: "ERR_DB_002".to_string(),
        message: "No active database connection profile".to_string(),
    })?;

    let max_limit = limit.unwrap_or(500);
    let search_pattern = query
        .as_deref()
        .map(str::trim)
        .filter(|s| !s.is_empty())
        .map(|s| format!("%{}%", s));
    let start_date_clean = start_date
        .as_deref()
        .map(str::trim)
        .filter(|s| !s.is_empty())
        .map(str::to_string);
    let end_date_clean = end_date
        .as_deref()
        .map(str::trim)
        .filter(|s| !s.is_empty())
        .map(str::to_string);

    let sql = "
        SELECT
            it.part_code,
            it.part_name,
            it.hsn_code,
            it.uom_code,
            it.default_gst_rate,
            COALESCE(SUM(CASE WHEN i.invoice_number IS NOT NULL THEN ii.quantity ELSE 0.0 END), 0.0) AS total_quantity_sold,
            COALESCE(SUM(CASE WHEN i.invoice_number IS NOT NULL THEN ii.total_value ELSE 0.0 END), 0.0) AS total_sales_value,
            COUNT(DISTINCT i.invoice_number) AS invoice_count,
            COUNT(DISTINCT i.customer_id) AS customer_count,
            MAX(i.invoice_date) AS last_sold_date,
            (
                SELECT ii2.rate_pre_unit
                FROM invoice_items ii2
                JOIN invoices i2 ON ii2.invoice_number = i2.invoice_number
                WHERE ii2.part_code = it.part_code
                  AND i2.status NOT IN ('Cancelled', 'Draft')
                  AND (?1 IS NULL OR i2.invoice_date >= ?1)
                  AND (?2 IS NULL OR i2.invoice_date <= ?2)
                ORDER BY i2.invoice_date DESC, ii2.id DESC
                LIMIT 1
            ) AS last_sold_rate,
            it.supplier_id,
            s.supplier_name,
            s.supplier_code
        FROM items it
        LEFT JOIN suppliers s ON it.supplier_id = s.id
        LEFT JOIN invoice_items ii ON it.part_code = ii.part_code
        LEFT JOIN invoices i ON ii.invoice_number = i.invoice_number
            AND i.status NOT IN ('Cancelled', 'Draft')
            AND (?1 IS NULL OR i.invoice_date >= ?1)
            AND (?2 IS NULL OR i.invoice_date <= ?2)
        WHERE
            (?3 IS NULL OR (it.part_code LIKE ?3 OR it.part_name LIKE ?3 OR it.hsn_code LIKE ?3))
            AND (?4 IS NULL OR it.supplier_id = ?4)
        GROUP BY it.part_code, it.part_name, it.hsn_code, it.uom_code, it.default_gst_rate, it.supplier_id, s.supplier_name, s.supplier_code
        ORDER BY total_sales_value DESC, it.part_code ASC
        LIMIT ?5
    ";

    let mut stmt = conn.prepare(sql).map_err(|e| AppError::Db {
        code: "ERR_DB_003".to_string(),
        message: format!("Failed to prepare search parts query: {}", e),
    })?;

    let query_iter = stmt
        .query_map(
            params![
                start_date_clean,
                end_date_clean,
                search_pattern,
                supplier_id,
                max_limit
            ],
            |row| {
                Ok(PartSearchResult {
                    part_code: row.get(0)?,
                    part_name: row.get(1)?,
                    hsn_code: row.get(2)?,
                    uom_code: row.get(3)?,
                    default_gst_rate: row.get(4)?,
                    total_quantity_sold: row.get(5)?,
                    total_sales_value: row.get(6)?,
                    invoice_count: row.get(7)?,
                    customer_count: row.get(8)?,
                    last_sold_date: row.get(9).ok(),
                    last_sold_rate: row.get(10).ok(),
                    supplier_id: row.get(11).ok(),
                    supplier_name: row.get(12).ok(),
                    supplier_code: row.get(13).ok(),
                })
            },
        )
        .map_err(|e| AppError::Db {
            code: "ERR_DB_003".to_string(),
            message: format!("Failed to execute search parts query: {}", e),
        })?;

    let mut list = Vec::new();
    for r in query_iter {
        list.push(r.map_err(|e| AppError::Db {
            code: "ERR_DB_003".to_string(),
            message: format!("Failed to parse part search row: {}", e),
        })?);
    }

    Ok(list)
}

#[tauri::command]
pub fn get_part_invoice_history(
    state: State<'_, DbState>,
    part_code: String,
    start_date: Option<String>,
    end_date: Option<String>,
    limit: Option<u32>,
) -> Result<Vec<PartInvoiceHistoryRow>, AppError> {
    let conn_guard = state
        .conn
        .lock()
        .map_err(|e| AppError::Internal(format!("Failed to acquire connection lock: {}", e)))?;
    let conn = conn_guard.as_ref().ok_or_else(|| AppError::Db {
        code: "ERR_DB_002".to_string(),
        message: "No active database connection profile".to_string(),
    })?;

    let max_limit = limit.unwrap_or(250);
    let start_date_clean = start_date
        .as_deref()
        .map(str::trim)
        .filter(|s| !s.is_empty())
        .map(str::to_string);
    let end_date_clean = end_date
        .as_deref()
        .map(str::trim)
        .filter(|s| !s.is_empty())
        .map(str::to_string);

    let sql = "
        SELECT
            i.invoice_number,
            i.invoice_date,
            c.customer_code,
            c.report_name AS customer_name,
            ii.quantity,
            ii.rate_pre_unit,
            ii.assessable_value,
            ii.cgst_amount,
            ii.sgst_amount,
            ii.igst_amount,
            ii.total_value,
            i.status,
            COALESCE(ii.hsn_code, it.hsn_code) AS hsn_code,
            s.supplier_name
        FROM invoice_items ii
        JOIN invoices i ON ii.invoice_number = i.invoice_number
        JOIN customers c ON i.customer_id = c.id
        LEFT JOIN items it ON ii.part_code = it.part_code
        LEFT JOIN suppliers s ON it.supplier_id = s.id
        WHERE ii.part_code = ?1
          AND (?2 IS NULL OR i.invoice_date >= ?2)
          AND (?3 IS NULL OR i.invoice_date <= ?3)
        ORDER BY i.invoice_date DESC, i.invoice_number DESC
        LIMIT ?4
    ";

    let mut stmt = conn.prepare(sql).map_err(|e| AppError::Db {
        code: "ERR_DB_003".to_string(),
        message: format!("Failed to prepare part invoice history query: {}", e),
    })?;

    let query_iter = stmt
        .query_map(
            params![part_code, start_date_clean, end_date_clean, max_limit],
            |row| {
                Ok(PartInvoiceHistoryRow {
                    invoice_number: row.get(0)?,
                    invoice_date: row.get(1)?,
                    customer_code: row.get(2)?,
                    customer_name: row.get(3)?,
                    quantity: row.get(4)?,
                    rate_pre_unit: row.get(5)?,
                    assessable_value: row.get(6)?,
                    cgst_amount: row.get(7)?,
                    sgst_amount: row.get(8)?,
                    igst_amount: row.get(9)?,
                    total_value: row.get(10)?,
                    status: row.get(11)?,
                    hsn_code: row.get(12).ok(),
                    supplier_name: row.get(13).ok(),
                })
            },
        )
        .map_err(|e| AppError::Db {
            code: "ERR_DB_003".to_string(),
            message: format!("Failed to execute part invoice history query: {}", e),
        })?;

    let mut list = Vec::new();
    for r in query_iter {
        list.push(r.map_err(|e| AppError::Db {
            code: "ERR_DB_003".to_string(),
            message: format!("Failed to parse part invoice history row: {}", e),
        })?);
    }

    Ok(list)
}
