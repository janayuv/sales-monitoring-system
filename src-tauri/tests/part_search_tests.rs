mod test_utils;

use std::sync::Mutex;
use tauri::State;
use tauri_app_lib::commands::part_commands::{get_part_invoice_history, search_parts};
use tauri_app_lib::repositories::invoice_repo::SqliteInvoiceRepository;
use tauri_app_lib::repositories::InvoiceRepository;
use tauri_app_lib::state::DbState;
use test_utils::{setup_test_db, InvoiceBuilder};

#[test]
fn test_part_search_and_invoice_history() {
    let conn = setup_test_db();

    // 0. Seed a supplier and associate PART-A with this supplier
    conn.execute(
        "INSERT INTO suppliers (id, supplier_code, supplier_name, status)
         VALUES (1, 'SUP-01', 'Bosch Systems', 'Approved')",
        [],
    )
    .unwrap();
    conn.execute(
        "UPDATE items SET supplier_id = 1 WHERE part_code = 'PART-A'",
        [],
    )
    .unwrap();

    // 1. Seed two invoices with different items and dates
    InvoiceBuilder::new("INV-1001")
        .with_status("Verified")
        .with_date("2026-07-28")
        .with_item("PART-A", 5.0, 200.0, 18.0)
        .with_item("PART-B", 2.0, 500.0, 12.0)
        .build(&conn);

    InvoiceBuilder::new("INV-1002")
        .with_status("Imported")
        .with_date("2026-07-29")
        .with_item("PART-A", 10.0, 220.0, 18.0)
        .build(&conn);

    // Also verify list_invoices_paginated includes part_codes, part_descriptions, and supplier_names
    let repo = SqliteInvoiceRepository;
    let paginated = repo.list_invoices_paginated(&conn, None, None, 10).unwrap();
    assert_eq!(paginated.len(), 2);
    let inv1002 = paginated.iter().find(|i| i.invoice_number == "INV-1002").unwrap();
    assert_eq!(inv1002.part_codes.as_deref(), Some("PART-A"));
    assert_eq!(inv1002.part_descriptions.as_deref(), Some("Part Name A"));
    assert_eq!(inv1002.supplier_names.as_deref(), Some("Bosch Systems"));

    let inv1001 = paginated.iter().find(|i| i.invoice_number == "INV-1001").unwrap();
    let p_codes = inv1001.part_codes.as_deref().unwrap();
    assert!(p_codes.contains("PART-A") && p_codes.contains("PART-B"));

    let db_state = DbState {
        conn: Mutex::new(Some(conn)),
        dashboard_cache: Mutex::new(None),
    };

    let state_ref: &DbState = &db_state;
    let state: State<'_, DbState> = unsafe { std::mem::transmute(state_ref) };

    // 2. Search parts with empty query -> returns all parts with supplier data
    let all_parts = search_parts(state.clone(), None, None, None, None, None).unwrap();
    assert!(all_parts.len() >= 2);
    let part_a = all_parts.iter().find(|p| p.part_code == "PART-A").unwrap();
    assert_eq!(part_a.part_name, "Part Name A");
    assert_eq!(part_a.total_quantity_sold, 15.0); // 5 + 10
    assert_eq!(part_a.invoice_count, 2);
    assert_eq!(part_a.supplier_id, Some(1));
    assert_eq!(part_a.supplier_name.as_deref(), Some("Bosch Systems"));
    assert_eq!(part_a.supplier_code.as_deref(), Some("SUP-01"));

    // 3. Search parts filtered by supplier_id = 1
    let supplier_parts = search_parts(state.clone(), None, Some(1), None, None, None).unwrap();
    assert_eq!(supplier_parts.len(), 1);
    assert_eq!(supplier_parts[0].part_code, "PART-A");

    // 4. Search parts by part code
    let search_code = search_parts(state.clone(), Some("PART-B".to_string()), None, None, None, None).unwrap();
    assert_eq!(search_code.len(), 1);
    assert_eq!(search_code[0].part_code, "PART-B");
    assert_eq!(search_code[0].total_quantity_sold, 2.0);

    // 5. Search parts with date range (only 2026-07-29)
    let date_filtered = search_parts(
        state.clone(),
        None,
        None,
        Some("2026-07-29".to_string()),
        Some("2026-07-29".to_string()),
        None,
    )
    .unwrap();
    let part_a_filtered = date_filtered.iter().find(|p| p.part_code == "PART-A").unwrap();
    assert_eq!(part_a_filtered.total_quantity_sold, 10.0); // only INV-1002
    assert_eq!(part_a_filtered.invoice_count, 1);

    let part_b_filtered = date_filtered.iter().find(|p| p.part_code == "PART-B").unwrap();
    assert_eq!(part_b_filtered.total_quantity_sold, 0.0); // was sold on 2026-07-28
    assert_eq!(part_b_filtered.invoice_count, 0);

    // 6. Test get_part_invoice_history with all-time and date filter
    let history_all = get_part_invoice_history(state.clone(), "PART-A".to_string(), None, None, None).unwrap();
    assert_eq!(history_all.len(), 2);
    assert_eq!(history_all[0].invoice_number, "INV-1002"); // Ordered by date DESC
    assert_eq!(history_all[0].supplier_name.as_deref(), Some("Bosch Systems"));

    let history_filtered = get_part_invoice_history(
        state.clone(),
        "PART-A".to_string(),
        Some("2026-07-29".to_string()),
        Some("2026-07-29".to_string()),
        None,
    )
    .unwrap();
    assert_eq!(history_filtered.len(), 1);
    assert_eq!(history_filtered[0].invoice_number, "INV-1002");
}
