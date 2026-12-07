package models

// Role defines backend authorization levels for desktop users.
type Role string

const (
	RoleAdmin      Role = "Admin"
	RoleAccountant Role = "Accountant"
	RoleAuditor    Role = "Auditor"
	RoleViewer     Role = "Viewer"
)

// User represents a local workspace user account stored in SQLCipher.
type User struct {
	ID             int64   `json:"id"`
	Username       string  `json:"username"`
	DisplayName    string  `json:"display_name"`
	Role           Role    `json:"role"`
	IsActive       bool    `json:"is_active"`
	FailedAttempts int     `json:"failed_attempts"`
	LockedUntil    *string `json:"locked_until,omitempty"`
	LastLoginAt    *string `json:"last_login_at,omitempty"`
	CreatedAt      string  `json:"created_at"`
}

// SessionInfo describes the currently authenticated desktop session exposed to the UI.
type SessionInfo struct {
	Authenticated bool   `json:"authenticated"`
	UserID        int64  `json:"user_id"`
	Username      string `json:"username"`
	DisplayName   string `json:"display_name"`
	Role          Role   `json:"role"`
	CompanyCode   string `json:"company_code"`
	DatabasePath  string `json:"database_path"`
	SchemaVersion int    `json:"schema_version"`
}

// WorkspaceSummary describes an existing encrypted company database discovered on disk.
type WorkspaceSummary struct {
	CompanyCode   string `json:"company_code"`
	FileName      string `json:"file_name"`
	SizeBytes     int64  `json:"size_bytes"`
	ModifiedAt    string `json:"modified_at"`
	HasSavedKey   bool   `json:"has_saved_key"`
}

// PaiseToRupees converts minor-unit integer paise (1e-2 INR) to float64 ONLY for display DTOs.
func PaiseToRupees(paise int64) float64 {
	return float64(paise) / 100.0
}

// HalfUpDiv computes deterministic half-up integer division for non-negative numerators and positive denominators.
func HalfUpDiv(num, denom int64) int64 {
	if denom <= 0 {
		return 0
	}
	if num >= 0 {
		return (num + denom/2) / denom
	}
	return -((-num + denom/2) / denom)
}

// ComputeTaxPaise computes GST tax in integer paise from assessable paise and rate in basis points (e.g. 900 = 9.00%).
func ComputeTaxPaise(assessablePaise, rateBps int64) int64 {
	return HalfUpDiv(assessablePaise*rateBps, 10000)
}

// ComputeAssessablePaise computes exact assessable paise from quantity (1e-4) and unit rate (1e-4 INR).
// quantity_e4 * rate_e4 yields 1e-8 INR; dividing by 1e6 with half-up rounding yields paise (1e-2 INR).
func ComputeAssessablePaise(quantityE4, rateE4 int64) int64 {
	return HalfUpDiv(quantityE4*rateE4, 1_000_000)
}
