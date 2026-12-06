// Package apperr defines domain errors that map to problem+json responses.
package apperr

import "errors"

// FieldError describes one invalid request field.
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// Error is a domain error that the HTTP layer renders as problem+json.
type Error struct {
	Status int
	Code   string
	Title  string
	Detail string
	Fields []FieldError
}

// Error implements the error interface.
func (e *Error) Error() string {
	return e.Code + ": " + e.Title
}

// NotFound reports a missing resource or one the caller may not see.
func NotFound() *Error {
	return &Error{Status: 404, Code: "NOT_FOUND", Title: "Data tidak ditemukan."}
}

// Unauthenticated reports a request that requires a signed-in viewer.
func Unauthenticated() *Error {
	return &Error{Status: 401, Code: "UNAUTHENTICATED", Title: "Silakan masuk terlebih dahulu."}
}

// Validation reports invalid request fields.
func Validation(fields ...FieldError) *Error {
	return &Error{
		Status: 422,
		Code:   "VALIDATION_FAILED",
		Title:  "Data yang dikirim belum valid.",
		Fields: fields,
	}
}

// Conflict reports a clash with existing data.
func Conflict(title string) *Error {
	return &Error{Status: 409, Code: "CONFLICT", Title: title}
}

// RateLimited reports too many attempts in a short period.
func RateLimited() *Error {
	return &Error{Status: 429, Code: "RATE_LIMITED", Title: "Terlalu banyak percobaan. Coba lagi sebentar lagi."}
}

// New builds a domain error for cases without a dedicated constructor.
func New(status int, code, title string) *Error {
	return &Error{Status: status, Code: code, Title: title}
}

// As finds an *Error in err's chain.
func As(err error) (*Error, bool) {
	var target *Error
	if !errors.As(err, &target) {
		return nil, false
	}
	return target, true
}
