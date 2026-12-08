use rusqlite::Connection;
use crate::error::AppError;
use crate::models::database_models::{CreditNoteItemRow, CreditNoteStatus, CreditNoteUpdatePayload};
use crate::services::financial_period_service::FinancialPeriodService;

pub struct CreditNoteValidator;

impl CreditNoteValidator {
    pub fn normalize_credit_note_number(input: &str) -> String {
        let trimmed = input.trim();
        let words: Vec<&str> = trimmed.split_whitespace().collect();
        let collapsed = words.join(" ");
        collapsed.to_uppercase()
    }

    pub fn validate_input(payload: &CreditNoteUpdatePayload) -> Result<(), AppError> {
        // Validate credit note number (either current or new)
        let target_cn = match payload.new_credit_note_number {
            Some(ref new_no) if !new_no.trim().is_empty() => Self::normalize_credit_note_number(new_no),
            _ => Self::normalize_credit_note_number(&payload.credit_note_number),
        };

        if target_cn.is_empty() {
            return Err(AppError::Validation {
                code: "ERR_VAL_001".to_string(),
                message: "Credit Note number cannot be empty".to_string(),
            });
        }

        if target_cn.len() > 50 {
            return Err(AppError::Validation {
                code: "ERR_VAL_001".to_string(),
                message: "Credit Note number must be 50 characters or less".to_string(),
            });
        }

        let has_alphanumeric = target_cn.chars().any(|c| c.is_ascii_alphanumeric());
        let all_allowed = target_cn.chars().all(|c| c.is_ascii_alphanumeric() || c == '/' || c == '-' || c == '_');
        if !has_alphanumeric || !all_allowed {
            return Err(AppError::Validation {
                code: "ERR_VAL_001".to_string(),
                message: "Credit Note number contains invalid characters or must contain at least one alphanumeric character".to_string(),
            });
        }

        // Validate credit note date format (YYYY-MM-DD)
        if payload.credit_note_date.len() != 10 || !payload.credit_note_date.as_bytes().iter().enumerate().all(|(i, &b)| {
            if i == 4 || i == 7 { b == b'-' } else { b.is_ascii_digit() }
        }) {
            return Err(AppError::Validation {
                code: "ERR_VAL_001".to_string(),
                message: "Credit Note date must be in YYYY-MM-DD format".to_string(),
            });
        }

        // Validate remarks length
        if let Some(ref r) = payload.remarks {
            if r.len() > 1000 {
                return Err(AppError::Validation {
                    code: "ERR_VAL_001".to_string(),
                    message: "Remarks must be 1000 characters or less".to_string(),
                });
            }
        }

        // Validate reason length
        if let Some(ref r) = payload.reason {
            let trimmed_reason = r.trim();
            if trimmed_reason.is_empty() {
                return Err(AppError::Validation {
                    code: "ERR_VAL_001".to_string(),
                    message: "Reason for issuance is required".to_string(),
                });
            }
            if trimmed_reason.len() > 500 {
                return Err(AppError::Validation {
                    code: "ERR_VAL_001".to_string(),
                    message: "Reason must be 500 characters or less".to_string(),
                });
            }
        } else {
            return Err(AppError::Validation {
                code: "ERR_VAL_001".to_string(),
                message: "Reason for issuance is required for editing a credit note".to_string(),
            });
        }

        // Validate items non-negative
        for item in &payload.items {
            if item.quantity < 0.0 {
                return Err(AppError::Validation {
                    code: "ERR_VAL_001".to_string(),
                    message: "Quantity cannot be negative".to_string(),
                });
            }
            if item.rate_pre_unit < 0.0 {
                return Err(AppError::Validation {
                    code: "ERR_VAL_001".to_string(),
                    message: "Rate pre unit cannot be negative".to_string(),
                });
            }
        }

        Ok(())
    }

    pub fn validate_transition(
        current_status: CreditNoteStatus,
        target_status: CreditNoteStatus,
    ) -> Result<(), AppError> {
        match (current_status, target_status) {
            (CreditNoteStatus::Draft, CreditNoteStatus::Review) => Ok(()),
            (CreditNoteStatus::Review, CreditNoteStatus::Draft) => Ok(()),
            (CreditNoteStatus::Review, CreditNoteStatus::Approved) => Ok(()),
            (CreditNoteStatus::Approved, CreditNoteStatus::Exported) => Ok(()),
            // Self transitions are allowed for idempotency
            (s1, s2) if s1 == s2 => Ok(()),
            _ => Err(AppError::Validation {
                code: "ERR_VAL_002".to_string(),
                message: format!(
                    "Invalid state transition from {:?} to {:?}",
                    current_status, target_status
                ),
            }),
        }
    }

    pub fn validate_controlled_edit(
        payload: &CreditNoteUpdatePayload,
        existing_items: &[CreditNoteItemRow],
    ) -> Result<(), AppError> {
        for item_payload in &payload.items {
            // Find corresponding item in existing items
            let existing_item = existing_items
                .iter()
                .find(|i| i.invoice_item_id == item_payload.invoice_item_id)
                .ok_or_else(|| AppError::Validation {
                    code: "ERR_VAL_003".to_string(),
                    message: format!(
                        "Invoice item ID {} does not exist in this credit note",
                        item_payload.invoice_item_id
                    ),
                })?;

            // 1. Quantity constraint: 0 <= quantity <= original_quantity
            if item_payload.quantity > existing_item.original_quantity {
                return Err(AppError::Validation {
                    code: "ERR_VAL_003".to_string(),
                    message: format!(
                        "Credited quantity ({}) cannot exceed original invoice quantity ({})",
                        item_payload.quantity, existing_item.original_quantity
                    ),
                });
            }

            // 2. Credited Value constraint: line total must not exceed original invoice line total (in integer paise)
            let total_line_paise = Self::compute_line_total_paise(
                item_payload.quantity,
                item_payload.rate_pre_unit,
                existing_item.cgst_rate,
                existing_item.sgst_rate,
                existing_item.igst_rate,
            );
            let orig_total_line_paise = Self::compute_line_total_paise(
                existing_item.original_quantity,
                existing_item.original_rate_pre_unit,
                existing_item.cgst_rate,
                existing_item.sgst_rate,
                existing_item.igst_rate,
            );

            if total_line_paise > orig_total_line_paise {
                return Err(AppError::Validation {
                    code: "ERR_VAL_003".to_string(),
                    message: format!(
                        "Credited total value ({:.2}) cannot exceed original invoice line total value ({:.2})",
                        total_line_paise as f64 / 100.0,
                        orig_total_line_paise as f64 / 100.0
                    ),
                });
            }
        }

        Ok(())
    }

    fn compute_line_total_paise(
        quantity: f64,
        rate_pre_unit: f64,
        cgst_rate: f64,
        sgst_rate: f64,
        igst_rate: f64,
    ) -> i64 {
        let rate_paise = (rate_pre_unit * 100.0).round() as i64;
        let assessable_paise = (quantity * rate_paise as f64).round() as i64;
        let cgst_paise = (assessable_paise as f64 * cgst_rate / 100.0).round() as i64;
        let sgst_paise = (assessable_paise as f64 * sgst_rate / 100.0).round() as i64;
        let igst_paise = (assessable_paise as f64 * igst_rate / 100.0).round() as i64;
        assessable_paise + cgst_paise + sgst_paise + igst_paise
    }

    pub fn validate_period_lock(conn: &Connection, date_str: &str) -> Result<(), AppError> {
        let is_locked = FinancialPeriodService::is_period_locked(conn, date_str)?;
        if is_locked {
            return Err(AppError::Validation {
                code: "ERR_VAL_004".to_string(),
                message: format!(
                    "The financial period covering date {} is locked",
                    date_str
                ),
            });
        }
        Ok(())
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::models::database_models::CreditNoteItemUpdatePayload;

    #[test]
    fn test_validate_controlled_edit_uses_paise_precision() {
        let existing_items = vec![CreditNoteItemRow {
            id: Some(1),
            credit_note_number: "CN-1".to_string(),
            invoice_item_id: 10,
            part_code: "PART-01".to_string(),
            original_quantity: 1.0,
            quantity: 1.0,
            original_rate_pre_unit: 105.0,
            rate_pre_unit: 105.0,
            assessable_value: 105.0,
            cgst_rate: 9.0,
            cgst_amount: 9.45,
            sgst_rate: 9.0,
            sgst_amount: 9.45,
            igst_rate: 0.0,
            igst_amount: 0.0,
            total_value: 123.90,
            frozen_unit_of_measure: None,
        }];

        // Rate 105.004 rounds to 10500 paise (same as 105.00), so paise total matches 12390
        let valid_payload = CreditNoteUpdatePayload {
            credit_note_number: "CN-1".to_string(),
            new_credit_note_number: None,
            credit_note_date: "2025-05-10".to_string(),
            reason: Some("Price check".to_string()),
            remarks: None,
            expected_revision_no: 1,
            items: vec![CreditNoteItemUpdatePayload {
                invoice_item_id: 10,
                quantity: 1.0,
                rate_pre_unit: 105.004,
            }],
        };

        assert!(
            CreditNoteValidator::validate_controlled_edit(&valid_payload, &existing_items).is_ok(),
            "Paise-equivalent rate (105.004 -> 10500 paise) must be allowed"
        );

        // Rate 105.01 rounds to 10501 paise -> exceeds 12390 paise
        let over_payload = CreditNoteUpdatePayload {
            items: vec![CreditNoteItemUpdatePayload {
                invoice_item_id: 10,
                quantity: 1.0,
                rate_pre_unit: 105.01,
            }],
            ..valid_payload
        };

        assert!(
            CreditNoteValidator::validate_controlled_edit(&over_payload, &existing_items).is_err(),
            "Rate exceeding original paise total must be rejected"
        );
    }
}
