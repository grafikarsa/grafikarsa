package api

import (
	"context"
	"net/http"

	"github.com/grafikarsa/grafikarsa/apps/api/internal/apperr"
	"github.com/grafikarsa/grafikarsa/apps/api/internal/http/apigen"
)

// notImplemented reports a contract operation that has no handler yet.
func notImplemented() error {
	return apperr.New(http.StatusNotImplemented, "NOT_IMPLEMENTED", "Fitur ini belum tersedia.")
}

// PostAuthActivation handles POST /auth/activation.
// Implemented in M1-04.
func (s *Server) PostAuthActivation(_ context.Context, _ apigen.PostAuthActivationRequestObject) (apigen.PostAuthActivationResponseObject, error) {
	return nil, notImplemented()
}

// PostAuthLogin handles POST /auth/login.
// Implemented in M1-03.
func (s *Server) PostAuthLogin(_ context.Context, _ apigen.PostAuthLoginRequestObject) (apigen.PostAuthLoginResponseObject, error) {
	return nil, notImplemented()
}

// PostAuthLogout handles POST /auth/logout.
// Implemented in M1-03.
func (s *Server) PostAuthLogout(_ context.Context, _ apigen.PostAuthLogoutRequestObject) (apigen.PostAuthLogoutResponseObject, error) {
	return nil, notImplemented()
}

// PostAuthPassword handles POST /auth/password.
// Implemented in M1-04.
func (s *Server) PostAuthPassword(_ context.Context, _ apigen.PostAuthPasswordRequestObject) (apigen.PostAuthPasswordResponseObject, error) {
	return nil, notImplemented()
}

// PostAuthRecovery handles POST /auth/recovery.
// Implemented in M1-04.
func (s *Server) PostAuthRecovery(_ context.Context, _ apigen.PostAuthRecoveryRequestObject) (apigen.PostAuthRecoveryResponseObject, error) {
	return nil, notImplemented()
}

// PostAuthRecoveryCodes handles POST /auth/recovery-codes.
// Implemented in M1-04.
func (s *Server) PostAuthRecoveryCodes(_ context.Context, _ apigen.PostAuthRecoveryCodesRequestObject) (apigen.PostAuthRecoveryCodesResponseObject, error) {
	return nil, notImplemented()
}

// GetAuthSession handles GET /auth/session.
// Implemented in M1-03.
func (s *Server) GetAuthSession(_ context.Context, _ apigen.GetAuthSessionRequestObject) (apigen.GetAuthSessionResponseObject, error) {
	return nil, notImplemented()
}

// GetAuthSessions handles GET /auth/sessions.
// Implemented in M1-04.
func (s *Server) GetAuthSessions(_ context.Context, _ apigen.GetAuthSessionsRequestObject) (apigen.GetAuthSessionsResponseObject, error) {
	return nil, notImplemented()
}

// PostAuthSessionsRevokeOthers handles POST /auth/sessions/revoke-others.
// Implemented in M1-04.
func (s *Server) PostAuthSessionsRevokeOthers(_ context.Context, _ apigen.PostAuthSessionsRevokeOthersRequestObject) (apigen.PostAuthSessionsRevokeOthersResponseObject, error) {
	return nil, notImplemented()
}

// DeleteAuthSession handles DELETE /auth/sessions/{sessionId}.
// Implemented in M1-04.
func (s *Server) DeleteAuthSession(_ context.Context, _ apigen.DeleteAuthSessionRequestObject) (apigen.DeleteAuthSessionResponseObject, error) {
	return nil, notImplemented()
}

// GetMajors handles GET /majors.
// Implemented in M1-07.
func (s *Server) GetMajors(_ context.Context, _ apigen.GetMajorsRequestObject) (apigen.GetMajorsResponseObject, error) {
	return nil, notImplemented()
}
