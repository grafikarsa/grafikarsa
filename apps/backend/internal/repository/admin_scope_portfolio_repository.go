package repository

import (
	"github.com/google/uuid"
)

// Helpers that combine the Admin Jurusan membership checks from
// admin_scope_repository.go with the "nil scope means global" convention.

// PortfolioInScope reports whether the portfolio is inside the admin's major
// scope. A nil scope means global access, so every portfolio is in scope.
func (r *AdminRepository) PortfolioInScope(portfolioID uuid.UUID, scope *uuid.UUID) (bool, error) {
	if scope == nil {
		return true, nil
	}
	return r.PortfolioInJurusan(portfolioID, *scope)
}

// UserInScope reports whether the user is inside the admin's major scope.
// A nil scope means global access, so every user is in scope.
func (r *AdminRepository) UserInScope(userID uuid.UUID, scope *uuid.UUID) (bool, error) {
	if scope == nil {
		return true, nil
	}
	return r.UserInJurusan(userID, *scope)
}
