// Package problem writes RFC 9457 problem+json error responses.
package problem

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/grafikarsa/grafikarsa/apps/api/internal/apperr"
	"github.com/grafikarsa/grafikarsa/apps/api/internal/http/reqctx"
)

const contentType = "application/problem+json"

type response struct {
	Type      string              `json:"type"`
	Title     string              `json:"title"`
	Status    int                 `json:"status"`
	Code      string              `json:"code"`
	Detail    string              `json:"detail,omitempty"`
	RequestID string              `json:"requestId,omitempty"`
	Errors    []apperr.FieldError `json:"errors,omitempty"`
}

// Write renders err as problem+json. Domain errors keep their status, code,
// and title. Any other error is logged and reported as a generic 500 without
// exposing its message.
func Write(w http.ResponseWriter, r *http.Request, logger *slog.Logger, err error) {
	requestID := reqctx.RequestID(r.Context())

	if domainErr, ok := apperr.As(err); ok && domainErr != nil {
		write(w, response{
			Type:      "about:blank",
			Title:     domainErr.Title,
			Status:    domainErr.Status,
			Code:      domainErr.Code,
			Detail:    domainErr.Detail,
			RequestID: requestID,
			Errors:    domainErr.Fields,
		})
		return
	}

	if logger != nil {
		logger.ErrorContext(r.Context(), "unhandled error", "err", err, "request_id", requestID)
	}

	write(w, response{
		Type:      "about:blank",
		Title:     "Terjadi kesalahan di server. Coba lagi nanti.",
		Status:    http.StatusInternalServerError,
		Code:      "INTERNAL",
		RequestID: requestID,
	})
}

func write(w http.ResponseWriter, resp response) {
	payload, err := json.Marshal(resp)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", contentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(resp.Status)
	_, _ = w.Write(payload)
}
