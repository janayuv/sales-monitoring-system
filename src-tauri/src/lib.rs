// lib.rs
// Core entry point for the Tauri backend application

pub mod commands;
pub mod config;
pub mod database;
pub mod error;
pub mod models;
pub mod repositories;
pub mod reports;
pub mod services;
pub mod state;
pub mod utils;

use state::DbState;
// lib.rs

#[tauri::command]
fn greet(name: &str) -> String {
    format!("Hello, {}! You've been greeted from Rust!", name)
}

#[cfg_attr(mobile, tauri::mobile_entry_point)]
pub fn run() {
    tauri::Builder::default()
        .plugin(tauri_plugin_opener::init())
        .plugin(tauri_plugin_dialog::init())
        .plugin(tauri_plugin_fs::init())
        .plugin(tauri_plugin_log::Builder::default().build())
        .plugin(tauri_plugin_store::Builder::new().build())
        .plugin(tauri_plugin_process::init())
        .plugin(tauri_plugin_updater::Builder::new().build())
        .manage(commands::maintenance_commands::PendingUpdate(tauri::async_runtime::Mutex::new(None)))
        .manage(DbState::new())
        .invoke_handler(tauri::generate_handler![
            greet,
            commands::profile_commands::switch_company_profile,
            commands::profile_commands::close_active_profile,
            commands::import_commands::get_import_templates,
            commands::import_commands::preview_import_file,
            commands::import_commands::commit_import_batch,
            commands::invoice_commands::list_invoices_paginated,
            commands::invoice_commands::get_invoice_details,
            commands::invoice_commands::update_invoice_status,
            commands::invoice_commands::bulk_verify_invoices,
            commands::invoice_commands::delete_invoice_record,
            commands::invoice_commands::validate_invoice_edit_eligibility,
            commands::invoice_commands::update_invoice_record,
            commands::invoice_commands::get_record_audit_logs,
            commands::invoice_commands::get_suppliers_list,
            commands::invoice_commands::get_customers_list,
            commands::revision_commands::create_price_revision,
            commands::revision_commands::get_price_revisions,
            commands::revision_commands::preview_revision_recovery,
            commands::revision_commands::generate_debit_note,
            commands::revision_commands::list_debit_notes,
            commands::revision_commands::approve_debit_note,
            commands::revision_commands::auto_generate_credit_note,
            commands::credit_note_commands::list_credit_notes,
            commands::credit_note_commands::get_credit_note_details,
            commands::credit_note_commands::generate_credit_note_record,
            commands::credit_note_commands::update_credit_note_record,
            commands::credit_note_commands::submit_credit_note_for_review,
            commands::credit_note_commands::reject_credit_note_to_draft,
            commands::credit_note_commands::approve_credit_note_record,
            commands::credit_note_commands::export_credit_note_record,
            commands::credit_note_commands::delete_credit_note_record,
            commands::credit_note_commands::restore_credit_note_record,
            commands::credit_note_commands::log_credit_note_print,
            // Phase 5: Exporters & Report Center
            commands::export_commands::query_tally_export_rows,
            commands::export_commands::export_tally_excel,
            commands::export_commands::export_standard_excel,
            commands::export_commands::export_csv,
            commands::export_commands::export_pdf,
            commands::export_commands::export_credit_notes_einvoice_json,
            commands::export_commands::get_monthly_sales_summary,
            commands::export_commands::get_gst_rate_summary,
            commands::export_commands::get_top_customers,
            commands::export_commands::get_top_items,
            commands::export_commands::get_dashboard_metrics,
            commands::export_commands::get_category_report,
            commands::export_commands::get_category_customer_breakdown,
            commands::export_commands::get_hsn_report,
            commands::export_commands::get_hsn_item_breakdown,
            commands::export_commands::get_hsn_invoice_breakdown,
            // Customer Master & Category Module
            commands::customer_commands::get_customer_master,
            commands::customer_commands::get_customer_categories,
            commands::customer_commands::create_customer_category,
            commands::customer_commands::delete_customer_category,
            commands::customer_commands::create_customer_master,
            commands::customer_commands::update_customer_master,
            commands::customer_import_commands::preview_customer_master_import,
            commands::customer_import_commands::commit_customer_master_import,
            commands::customer_import_commands::export_customer_master_template,
            // Phase 6: Maintenance & Backup
            commands::maintenance_commands::check_db_integrity,
            commands::maintenance_commands::vacuum_database,
            commands::maintenance_commands::create_db_backup,
            commands::maintenance_commands::get_backup_status,
            commands::maintenance_commands::get_app_setting,
            commands::maintenance_commands::set_app_setting,
            commands::maintenance_commands::get_build_constants,
            commands::maintenance_commands::get_updater_endpoints,
            commands::maintenance_commands::get_diagnostics_info,
            commands::maintenance_commands::check_for_updates_custom,
            commands::maintenance_commands::install_pending_update_custom,
            // Company Profile
            commands::company_commands::get_company_profile,
            commands::company_commands::save_company_profile,
            commands::company_commands::read_logo_as_data_url,
            // Customer Price Revision & Debit Notes Module
            commands::customer_revision_commands::get_customer_parts,
            commands::customer_revision_commands::get_all_items,
            commands::customer_revision_commands::get_customer_price_master,
            commands::customer_revision_commands::save_customer_price_master,
            commands::customer_revision_commands::get_customer_price_history,
            commands::customer_revision_commands::create_customer_price_revision,
            commands::customer_revision_commands::get_customer_price_revisions,
            commands::customer_revision_commands::get_customer_price_revision_details,
            commands::customer_revision_commands::parse_customer_revision_excel,
            commands::customer_revision_commands::export_customer_revision_template,
            commands::customer_revision_commands::simulate_customer_debit_note_recovery,
            commands::customer_revision_commands::generate_customer_debit_note,
            commands::customer_revision_commands::list_customer_debit_notes,
            commands::customer_revision_commands::get_customer_debit_note_details,
            commands::customer_revision_commands::update_customer_debit_note_status,
            commands::customer_revision_commands::update_customer_debit_note_lines,
            commands::customer_revision_commands::cancel_customer_debit_note,
            commands::customer_revision_commands::record_customer_debit_note_payment,
            commands::customer_revision_commands::get_customer_debit_note_reports,
            // Part No & Description Search Module
            commands::part_commands::search_parts,
            commands::part_commands::get_part_invoice_history,
        ])
        .run(tauri::generate_context!())

        .expect("error while running tauri application");
}
