// Package api implements the HTTP handlers declared in the generated OpenAPI server interface.
package api

import (
	"context"
	"log/slog"

	"github.com/grafikarsa/grafikarsa/apps/api/internal/http/apigen"
)

// Server implements the generated strict server interface.
type Server struct {
	logger *slog.Logger
}

var _ apigen.StrictServerInterface = (*Server)(nil)

// NewServer returns a Server that logs through logger.
func NewServer(logger *slog.Logger) *Server {
	return &Server{logger: logger}
}

// GetHealth reports that the API process is alive.
func (s *Server) GetHealth(_ context.Context, _ apigen.GetHealthRequestObject) (apigen.GetHealthResponseObject, error) {
	return apigen.GetHealth200JSONResponse{Status: apigen.GetHealth200JSONResponseBodyStatusOk}, nil
}
