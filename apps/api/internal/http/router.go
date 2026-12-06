// Package http wires the API HTTP router and its middleware.
package http

import (
	"log/slog"
	stdhttp "net/http"

	"github.com/go-chi/chi/v5"

	"github.com/grafikarsa/grafikarsa/apps/api/internal/apperr"
	"github.com/grafikarsa/grafikarsa/apps/api/internal/http/middleware"
	"github.com/grafikarsa/grafikarsa/apps/api/internal/http/problem"
)

// NewRouter builds the API HTTP handler.
func NewRouter(logger *slog.Logger) stdhttp.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.AccessLog(logger))
	r.Use(middleware.Recoverer(logger))

	r.NotFound(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
		problem.Write(w, r, logger, apperr.NotFound())
	})
	r.MethodNotAllowed(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
		problem.Write(w, r, logger, apperr.NotFound())
	})

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/health", health)
	})

	return r
}

func health(w stdhttp.ResponseWriter, _ *stdhttp.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(stdhttp.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}
