package http

import (
	"encoding/json"
	"io"
	"log/slog"
	stdhttp "net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := serve(t, stdhttp.MethodGet, "/api/v1/health", nil, "")

	if rec.Code != stdhttp.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", got)
	}

	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body %q: %v", rec.Body.String(), err)
	}
	if body["status"] != "ok" {
		t.Errorf("status = %q, want ok", body["status"])
	}
	assertRequestID(t, rec)
}

func TestMajorsNotImplemented(t *testing.T) {
	rec := serve(t, stdhttp.MethodGet, "/api/v1/majors", nil, "")

	assertProblem(t, rec, stdhttp.StatusNotImplemented, "NOT_IMPLEMENTED")
}

func TestLoginInvalidBody(t *testing.T) {
	rec := serve(t, stdhttp.MethodPost, "/api/v1/auth/login",
		stdhttp.Header{"Content-Type": {"application/json"}}, "bukan json")

	assertProblem(t, rec, stdhttp.StatusUnprocessableEntity, "VALIDATION_FAILED")
}

func TestNotFound(t *testing.T) {
	rec := serve(t, stdhttp.MethodGet, "/api/v1/tidak-ada", nil, "")

	assertProblem(t, rec, stdhttp.StatusNotFound, "NOT_FOUND")
}

func TestMethodNotAllowed(t *testing.T) {
	rec := serve(t, stdhttp.MethodPost, "/api/v1/health", nil, "")

	assertProblem(t, rec, stdhttp.StatusNotFound, "NOT_FOUND")
}

func TestRouterReusesClientRequestID(t *testing.T) {
	const id = "client-request-456"
	rec := serve(t, stdhttp.MethodGet, "/api/v1/health", stdhttp.Header{"X-Request-Id": {id}}, "")

	if got := rec.Header().Get("X-Request-Id"); got != id {
		t.Errorf("X-Request-Id = %q, want %q", got, id)
	}
}

func serve(t *testing.T, method, target string, header stdhttp.Header, body string) *httptest.ResponseRecorder {
	t.Helper()

	handler := NewRouter(slog.New(slog.NewTextHandler(io.Discard, nil)))
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	for key, values := range header {
		for _, value := range values {
			req.Header.Add(key, value)
		}
	}

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func assertProblem(t *testing.T, rec *httptest.ResponseRecorder, wantStatus int, wantCode string) {
	t.Helper()

	if rec.Code != wantStatus {
		t.Fatalf("status = %d, want %d", rec.Code, wantStatus)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/problem+json" {
		t.Errorf("Content-Type = %q, want application/problem+json", got)
	}

	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body %q: %v", rec.Body.String(), err)
	}
	if body["code"] != wantCode {
		t.Errorf("code = %v, want %s", body["code"], wantCode)
	}

	assertRequestID(t, rec)
	if body["requestId"] != rec.Header().Get("X-Request-Id") {
		t.Errorf("requestId = %v, want header value %q", body["requestId"], rec.Header().Get("X-Request-Id"))
	}
}

func assertRequestID(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()

	if rec.Header().Get("X-Request-Id") == "" {
		t.Error("X-Request-Id header is empty")
	}
}
