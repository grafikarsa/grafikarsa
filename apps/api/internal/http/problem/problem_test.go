package problem_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/grafikarsa/grafikarsa/apps/api/internal/apperr"
	"github.com/grafikarsa/grafikarsa/apps/api/internal/http/problem"
	"github.com/grafikarsa/grafikarsa/apps/api/internal/http/reqctx"
)

func TestWriteDomainError(t *testing.T) {
	var logged bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logged, nil))
	rec := httptest.NewRecorder()
	req := requestWithID("req-12345678")

	err := apperr.Validation(apperr.FieldError{Field: "email", Message: "Email tidak valid."})
	problem.Write(rec, req, logger, err)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422", rec.Code)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/problem+json" {
		t.Errorf("Content-Type = %q, want application/problem+json", got)
	}
	if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Errorf("X-Content-Type-Options = %q, want nosniff", got)
	}

	body := decodeBody(t, rec)
	if body["type"] != "about:blank" {
		t.Errorf("type = %v, want about:blank", body["type"])
	}
	if body["code"] != "VALIDATION_FAILED" {
		t.Errorf("code = %v, want VALIDATION_FAILED", body["code"])
	}
	if body["title"] != "Data yang dikirim belum valid." {
		t.Errorf("title = %v", body["title"])
	}
	if body["status"] != float64(http.StatusUnprocessableEntity) {
		t.Errorf("status = %v, want 422", body["status"])
	}
	if body["requestId"] != "req-12345678" {
		t.Errorf("requestId = %v, want req-12345678", body["requestId"])
	}

	fields, ok := body["errors"].([]any)
	if !ok || len(fields) != 1 {
		t.Fatalf("errors = %#v, want one entry", body["errors"])
	}
	field, ok := fields[0].(map[string]any)
	if !ok {
		t.Fatalf("errors[0] = %#v, want object", fields[0])
	}
	if field["field"] != "email" || field["message"] != "Email tidak valid." {
		t.Errorf("errors[0] = %#v", field)
	}
	if logged.Len() != 0 {
		t.Errorf("domain error was logged: %s", logged.String())
	}
}

func TestWriteUnhandledErrorHidesDetail(t *testing.T) {
	var logged bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logged, nil))
	rec := httptest.NewRecorder()
	req := requestWithID("req-abcdefgh")

	problem.Write(rec, req, logger, errors.New("kata sandi database bocor"))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/problem+json" {
		t.Errorf("Content-Type = %q, want application/problem+json", got)
	}

	body := decodeBody(t, rec)
	if body["code"] != "INTERNAL" {
		t.Errorf("code = %v, want INTERNAL", body["code"])
	}
	if body["title"] != "Terjadi kesalahan di server. Coba lagi nanti." {
		t.Errorf("title = %v", body["title"])
	}
	if body["requestId"] != "req-abcdefgh" {
		t.Errorf("requestId = %v, want req-abcdefgh", body["requestId"])
	}
	if _, ok := body["detail"]; ok {
		t.Error("detail is present, want it omitted for unhandled errors")
	}
	if strings.Contains(rec.Body.String(), "kata sandi database bocor") {
		t.Error("response leaks the original error message")
	}

	logs := logged.String()
	if !strings.Contains(logs, "unhandled error") {
		t.Errorf("log = %q, want unhandled error entry", logs)
	}
	if !strings.Contains(logs, "req-abcdefgh") {
		t.Errorf("log = %q, want request id", logs)
	}
}

func requestWithID(id string) *http.Request {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/tidak-ada", nil)
	return req.WithContext(reqctx.WithRequestID(req.Context(), id))
}

func decodeBody(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()

	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body %q: %v", rec.Body.String(), err)
	}
	return body
}
