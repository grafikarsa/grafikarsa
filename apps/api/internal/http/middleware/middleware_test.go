package middleware_test

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/grafikarsa/grafikarsa/apps/api/internal/http/middleware"
)

func TestRequestIDGenerates(t *testing.T) {
	var captured string
	handler := middleware.RequestID(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		captured = middleware.RequestIDFrom(r.Context())
	}))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	id := rec.Header().Get("X-Request-Id")
	if id == "" {
		t.Fatal("X-Request-Id header is empty")
	}
	if captured != id {
		t.Errorf("context request id = %q, want header value %q", captured, id)
	}
	if len(id) != 32 {
		t.Errorf("request id length = %d, want 32 hex characters", len(id))
	}
	if _, err := hex.DecodeString(id); err != nil {
		t.Errorf("request id %q is not hex: %v", id, err)
	}
}

func TestRequestIDReusesValidHeader(t *testing.T) {
	const id = "client-request-123"

	var captured string
	handler := middleware.RequestID(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		captured = middleware.RequestIDFrom(r.Context())
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Request-Id", id)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if got := rec.Header().Get("X-Request-Id"); got != id {
		t.Errorf("X-Request-Id = %q, want %q", got, id)
	}
	if captured != id {
		t.Errorf("context request id = %q, want %q", captured, id)
	}
}

func TestRequestIDReplacesInvalidHeader(t *testing.T) {
	const id = "bad request id with spaces"

	var captured string
	handler := middleware.RequestID(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		captured = middleware.RequestIDFrom(r.Context())
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Request-Id", id)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	got := rec.Header().Get("X-Request-Id")
	if got == id {
		t.Fatal("invalid X-Request-Id header was reused")
	}
	if captured != got {
		t.Errorf("context request id = %q, want header value %q", captured, got)
	}
	if _, err := hex.DecodeString(got); err != nil {
		t.Errorf("generated request id %q is not hex: %v", got, err)
	}
}

func TestRecovererWritesProblem(t *testing.T) {
	var logged bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logged, nil))

	handler := middleware.RequestID(middleware.Recoverer(logger)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("boom")
	})))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/problem+json" {
		t.Errorf("Content-Type = %q, want application/problem+json", got)
	}

	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body %q: %v", rec.Body.String(), err)
	}
	if body["code"] != "INTERNAL" {
		t.Errorf("code = %v, want INTERNAL", body["code"])
	}
	if body["title"] != "Terjadi kesalahan di server. Coba lagi nanti." {
		t.Errorf("title = %v", body["title"])
	}
	if body["requestId"] != rec.Header().Get("X-Request-Id") {
		t.Errorf("requestId = %v, want header value %q", body["requestId"], rec.Header().Get("X-Request-Id"))
	}

	logs := logged.String()
	for _, want := range []string{"panic recovered", "boom", "stack=", "request_id="} {
		if !strings.Contains(logs, want) {
			t.Errorf("log = %q, want %q", logs, want)
		}
	}
}

func TestRecovererRepanicsAbortHandler(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := middleware.Recoverer(logger)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic(http.ErrAbortHandler)
	}))

	defer func() {
		recoveredErr, ok := recover().(error)
		if !ok || !errors.Is(recoveredErr, http.ErrAbortHandler) {
			t.Errorf("recovered = %v, want http.ErrAbortHandler", recoveredErr)
		}
	}()

	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
	t.Error("handler did not re-panic")
}

func TestAccessLogOmitsQueryString(t *testing.T) {
	var logged bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logged, nil))

	handler := middleware.RequestID(middleware.AccessLog(logger)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte("ok"))
	})))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/health?token=secret", nil)
	handler.ServeHTTP(httptest.NewRecorder(), req)

	logs := logged.String()
	for _, want := range []string{"method=GET", "path=/api/v1/health", "status=201", "bytes=2", "duration_ms=", "request_id="} {
		if !strings.Contains(logs, want) {
			t.Errorf("log = %q, want %q", logs, want)
		}
	}
	if strings.Contains(logs, "secret") || strings.Contains(logs, "token=") {
		t.Errorf("log = %q, must not contain the query string", logs)
	}
}
