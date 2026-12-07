package validation

import (
	"regexp"
	"strings"
	"time"

	apperrors "salesmonitor/backend/internal/domain/errors"
)

var (
	reCompanyCode = regexp.MustCompile(`^[A-Za-z0-9_-]{2,24}$`)
	reGSTIN       = regexp.MustCompile(`^[0-9]{2}[A-Z]{5}[0-9]{4}[A-Z]{1}[1-9A-Z]{1}Z[0-9A-Z]{1}$`)
	rePAN         = regexp.MustCompile(`^[A-Z]{5}[0-9]{4}[A-Z]{1}$`)
	rePincode     = regexp.MustCompile(`^[0-9]{6}$`)
	reStateCode   = regexp.MustCompile(`^[0-9]{2}$`)
)

const mod36Charset = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"

// NormalizeCompanyCode trims and uppercases a workspace code and validates safe filesystem naming.
func NormalizeCompanyCode(raw string) (string, error) {
	code := strings.ToUpper(strings.TrimSpace(raw))
	if !reCompanyCode.MatchString(code) {
		return "", apperrors.New(apperrors.CodeValidation, "company code must be 2–24 alphanumeric, hyphen, or underscore characters")
	}
	return code, nil
}

// ValidateGSTIN validates Indian 15-character GSTIN format and Mod-36 check digit when non-empty.
func ValidateGSTIN(raw string) error {
	g := strings.ToUpper(strings.TrimSpace(raw))
	if g == "" {
		return nil
	}
	if !reGSTIN.MatchString(g) {
		return apperrors.New(apperrors.CodeValidation, "GSTIN must match 15-character format (e.g. 33AAAAA0000A1Z5)")
	}
	if !verifyGSTINChecksum(g) {
		return apperrors.New(apperrors.CodeValidation, "GSTIN check digit is invalid")
	}
	return nil
}

func verifyGSTINChecksum(gstin string) bool {
	factor := 2
	sum := 0
	for i := 13; i >= 0; i-- {
		idx := strings.IndexByte(mod36Charset, gstin[i])
		if idx < 0 {
			return false
		}
		addend := factor * idx
		factor = 3 - factor // alternates 2, 1
		sum += (addend / 36) + (addend % 36)
	}
	checkIdx := (36 - (sum % 36)) % 36
	return gstin[14] == mod36Charset[checkIdx]
}

// ValidatePAN checks 10-character PAN syntax when non-empty.
func ValidatePAN(raw string) error {
	p := strings.ToUpper(strings.TrimSpace(raw))
	if p == "" {
		return nil
	}
	if !rePAN.MatchString(p) {
		return apperrors.New(apperrors.CodeValidation, "PAN must be 10 characters (e.g. AAAAA0000A)")
	}
	return nil
}

// ValidatePincode checks 6-digit Indian pincode when non-empty.
func ValidatePincode(raw string) error {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil
	}
	if !rePincode.MatchString(s) {
		return apperrors.New(apperrors.CodeValidation, "pincode must be exactly 6 digits")
	}
	return nil
}

// ValidateStateCode checks 2-digit numeric GST state code when non-empty.
func ValidateStateCode(raw string) error {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil
	}
	if !reStateCode.MatchString(s) {
		return apperrors.New(apperrors.CodeValidation, "state code must be 2 digits (e.g. 33)")
	}
	return nil
}

// ValidateEmail checks basic email syntax when non-empty.
func ValidateEmail(raw string) error {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil
	}
	if !strings.Contains(s, "@") || strings.HasPrefix(s, "@") || strings.HasSuffix(s, "@") {
		return apperrors.New(apperrors.CodeValidation, "email address is invalid")
	}
	return nil
}

// ValidateDateYYYYMMDD ensures strict ISO-8601 date format (YYYY-MM-DD).
func ValidateDateYYYYMMDD(raw string) error {
	if _, err := time.Parse("2006-01-02", strings.TrimSpace(raw)); err != nil {
		return apperrors.New(apperrors.CodeValidation, "date must be in YYYY-MM-DD format")
	}
	return nil
}

// ValidateCreditNoteNumber verifies Credit Note number characters and bounds.
func ValidateCreditNoteNumber(raw string) error {
	s := strings.TrimSpace(raw)
	if s == "" || len(s) > 50 {
		return apperrors.New(apperrors.CodeValidation, "credit note number must be 1–50 characters")
	}
	hasAlphaNum := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		isAN := (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9')
		isSym := c == '/' || c == '_' || c == '-'
		if !isAN && !isSym {
			return apperrors.New(apperrors.CodeValidation, "credit note number may only contain alphanumeric characters, '/', '_', or '-'")
		}
		if isAN {
			hasAlphaNum = true
		}
	}
	if !hasAlphaNum {
		return apperrors.New(apperrors.CodeValidation, "credit note number must contain at least one letter or digit")
	}
	return nil
}
