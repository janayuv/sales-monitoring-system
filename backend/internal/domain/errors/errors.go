package apperrors

import (
	"errors"
	"fmt"
)

// Code identifies a stable, machine-readable error category exposed across Go and Wails bindings.
type Code string

const (
	CodeValidation       Code = "ERR_VALIDATION"
	CodeAuthRequired     Code = "ERR_AUTH_REQUIRED"
	CodeForbidden        Code = "ERR_FORBIDDEN"
	CodeInvalidCredentials Code = "ERR_INVALID_CREDENTIALS"
	CodeAccountLocked    Code = "ERR_ACCOUNT_LOCKED"
	CodeNotFound         Code = "ERR_NOT_FOUND"
	CodeConflict         Code = "ERR_CONFLICT"
	CodeDatabase         Code = "ERR_DATABASE"
	CodeEncryption       Code = "ERR_ENCRYPTION"
	CodeDowngrade        Code = "ERR_DB_DOWNGRADE"
	CodeMigration        Code = "ERR_MIGRATION"
	CodeBackup           Code = "ERR_BACKUP"
	CodeOAuth            Code = "ERR_OAUTH"
	CodeExternalService  Code = "ERR_EXTERNAL_SERVICE"
	CodeInternal         Code = "ERR_INTERNAL"
)

// AppError represents a structured domain or application error safe for UI presentation.
type AppError struct {
	Code    Code   `json:"code"`
	Message string `json:"message"`
	Cause   error  `json:"-"`
}

func (e *AppError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("[%s] %s: %v", e.Code, e.Message, e.Cause)
	}
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

func (e *AppError) Unwrap() error {
	return e.Cause
}

// New constructs an AppError without an underlying cause.
func New(code Code, message string) *AppError {
	return &AppError{Code: code, Message: message}
}

// Wrap wraps an underlying error with a typed AppError code and message.
func Wrap(code Code, message string, cause error) *AppError {
	return &AppError{Code: code, Message: message, Cause: cause}
}

// HasCode reports whether err or any error in its chain matches the given AppError code.
func HasCode(err error, code Code) bool {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Code == code
	}
	return false
}
