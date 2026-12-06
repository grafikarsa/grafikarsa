// Package http wires the API HTTP router and its middleware.
package http

import (
	"log/slog"
	stdhttp "net/http"

	"github.com/go-chi/chi/v5"

	"github.com/grafikarsa/grafikarsa/apps/api/internal/apperr"
	"github.com/grafikarsa/grafikarsa/apps/api/internal/http/api"
	"github.com/grafikarsa/grafikarsa/apps/api/internal/http/apigen"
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

	strict := apigen.NewStrictHandlerWithOptions(api.NewServer(logger), nil, apigen.StrictHTTPServerOptions{
		RequestErrorHandlerFunc: func(w stdhttp.ResponseWriter, r *stdhttp.Request, _ error) {
			problem.Write(w, r, logger, apperr.Validation(apperr.FieldError{Field: "body", Message: "Format data tidak valid."}))
		},
		ResponseErrorHandlerFunc: func(w stdhttp.ResponseWriter, r *stdhttp.Request, err error) {
			problem.Write(w, r, logger, err)
		},
	})
	apigen.HandlerWithOptions(strict, apigen.ChiServerOptions{
		BaseURL:    "/api/v1",
		BaseRouter: r,
		ErrorHandlerFunc: func(w stdhttp.ResponseWriter, r *stdhttp.Request, _ error) {
			problem.Write(w, r, logger, apperr.Validation(apperr.FieldError{Field: "params", Message: "Parameter tidak valid."}))
		},
	})

	return r
}
