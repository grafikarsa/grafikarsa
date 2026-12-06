package apperr_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/grafikarsa/grafikarsa/apps/api/internal/apperr"
)

func TestAsFindsWrappedError(t *testing.T) {
	wrapped := fmt.Errorf("handler failed: %w", apperr.NotFound())

	got, ok := apperr.As(wrapped)
	if !ok {
		t.Fatal("As() ok = false, want true")
	}
	if got.Status != 404 {
		t.Errorf("Status = %d, want 404", got.Status)
	}
	if got.Code != "NOT_FOUND" {
		t.Errorf("Code = %q, want NOT_FOUND", got.Code)
	}
	if got.Error() != "NOT_FOUND: Data tidak ditemukan." {
		t.Errorf("Error() = %q, want %q", got.Error(), "NOT_FOUND: Data tidak ditemukan.")
	}
}

func TestAsRejectsPlainError(t *testing.T) {
	if _, ok := apperr.As(errors.New("boom")); ok {
		t.Error("As() ok = true, want false for a plain error")
	}
}

func TestConstructors(t *testing.T) {
	field := apperr.FieldError{Field: "email", Message: "Email tidak valid."}

	tests := []struct {
		name   string
		err    *apperr.Error
		status int
		code   string
		title  string
	}{
		{"NotFound", apperr.NotFound(), 404, "NOT_FOUND", "Data tidak ditemukan."},
		{"Unauthenticated", apperr.Unauthenticated(), 401, "UNAUTHENTICATED", "Silakan masuk terlebih dahulu."},
		{"Validation", apperr.Validation(field), 422, "VALIDATION_FAILED", "Data yang dikirim belum valid."},
		{"Conflict", apperr.Conflict("Username sudah dipakai."), 409, "CONFLICT", "Username sudah dipakai."},
		{"RateLimited", apperr.RateLimited(), 429, "RATE_LIMITED", "Terlalu banyak percobaan. Coba lagi sebentar lagi."},
		{"New", apperr.New(403, "CSRF_FAILED", "Token CSRF tidak cocok."), 403, "CSRF_FAILED", "Token CSRF tidak cocok."},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.err.Status != tt.status {
				t.Errorf("Status = %d, want %d", tt.err.Status, tt.status)
			}
			if tt.err.Code != tt.code {
				t.Errorf("Code = %q, want %q", tt.err.Code, tt.code)
			}
			if tt.err.Title != tt.title {
				t.Errorf("Title = %q, want %q", tt.err.Title, tt.title)
			}
		})
	}

	if got := apperr.Validation(field).Fields; len(got) != 1 || got[0] != field {
		t.Errorf("Validation().Fields = %#v, want [%#v]", got, field)
	}
}
