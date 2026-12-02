// Package apperror defines transport-independent application errors. It must
// not import engine or gin so usecases can use it without depending on HTTP.
package apperror

import (
	"errors"
	"net/http"
)

// FieldError describes one invalid field. Code is a stable machine-readable
// string; the frontend translates it.
type FieldError struct {
	Field  string
	Code   string
	Params map[string]any
}

// AppError is an error with an HTTP status, a stable code and optional
// field errors. errors.Is matches by Code.
type AppError struct {
	Status  int
	Code    string
	Message string
	Fields  []FieldError
	Err     error
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return e.Code + ": " + e.Err.Error()
	}
	return e.Code
}

func (e *AppError) Unwrap() error { return e.Err }

// Is reports whether target is an *AppError with the same Code.
func (e *AppError) Is(target error) bool {
	var t *AppError
	if !errors.As(target, &t) {
		return false
	}
	return t.Code == e.Code
}

// New builds an AppError with the given status and code.
func New(status int, code string) *AppError {
	return &AppError{Status: status, Code: code}
}

// Validation builds a 400 VALIDATION_FAILED error with field errors.
func Validation(fields ...FieldError) *AppError {
	return &AppError{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Fields: fields}
}

// Internal wraps an unexpected error as a 500. err is kept for logging only.
func Internal(err error) *AppError {
	return &AppError{Status: http.StatusInternalServerError, Code: "INTERNAL_SERVER_ERROR", Err: err}
}

// Sentinels. Never mutate these; copy before adding Err or Fields.
var (
	ErrEmailTaken              = New(http.StatusConflict, "EMAIL_TAKEN")
	ErrInvalidCredentials      = New(http.StatusUnauthorized, "INVALID_CREDENTIALS")
	ErrAccountDisabled         = New(http.StatusForbidden, "ACCOUNT_DISABLED")
	ErrGoogleTokenInvalid      = New(http.StatusUnauthorized, "GOOGLE_TOKEN_INVALID")
	ErrGoogleNotAllowedForRole = New(http.StatusForbidden, "GOOGLE_NOT_ALLOWED_FOR_ROLE")
	ErrGoogleAccountConflict   = New(http.StatusConflict, "GOOGLE_ACCOUNT_CONFLICT")
	ErrRefreshTokenInvalid     = New(http.StatusUnauthorized, "REFRESH_TOKEN_INVALID")
	ErrResetTokenInvalid       = New(http.StatusBadRequest, "RESET_TOKEN_INVALID")
	ErrUnauthorized            = New(http.StatusUnauthorized, "UNAUTHORIZED")
	ErrForbidden               = New(http.StatusForbidden, "FORBIDDEN")
	ErrTripNotFound            = New(http.StatusNotFound, "TRIP_NOT_FOUND")
	ErrTripNotBookable         = New(http.StatusConflict, "TRIP_NOT_BOOKABLE")
	ErrSeatsUnavailable        = New(http.StatusConflict, "SEATS_UNAVAILABLE")
	ErrHoldNotFound            = New(http.StatusNotFound, "HOLD_NOT_FOUND")
)

// Required reports a missing field.
func Required(field string) FieldError { return FieldError{Field: field, Code: "REQUIRED"} }

// InvalidEmail reports a malformed email.
func InvalidEmail(field string) FieldError { return FieldError{Field: field, Code: "INVALID_EMAIL"} }

// TooShort reports a value shorter than min characters.
func TooShort(field string, min int) FieldError {
	return FieldError{Field: field, Code: "TOO_SHORT", Params: map[string]any{"min": min}}
}

// TooLong reports a value longer than max characters.
func TooLong(field string, max int) FieldError {
	return FieldError{Field: field, Code: "TOO_LONG", Params: map[string]any{"max": max}}
}

// InvalidValue reports any other invalid value.
func InvalidValue(field string) FieldError { return FieldError{Field: field, Code: "INVALID_VALUE"} }

// SameAsOrigin reports a destination equal to the origin.
func SameAsOrigin(field string) FieldError { return FieldError{Field: field, Code: "SAME_AS_ORIGIN"} }

// StationNotFound reports an unknown or inactive station.
func StationNotFound(field string) FieldError {
	return FieldError{Field: field, Code: "STATION_NOT_FOUND"}
}

// DateInPast reports a date before today in Bangkok.
func DateInPast(field string) FieldError { return FieldError{Field: field, Code: "DATE_IN_PAST"} }
