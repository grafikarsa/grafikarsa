package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/grafikarsa/backend/internal/dto"
	"github.com/grafikarsa/backend/internal/repository"
)

// ResolveAdminScope returns the current user's Admin Jurusan scope (nil = global
// or not an admin). On /admin routes RequireCapability already stored it in
// Locals; on other routes (e.g. /portfolios/..., content blocks) it is loaded
// from the database and cached in Locals for the rest of the request.
func ResolveAdminScope(c *fiber.Ctx, adminRepo *repository.AdminRepository) (*uuid.UUID, error) {
	if v := c.Locals("adminScopeJurusanID"); v != nil {
		scope, _ := v.(*uuid.UUID)
		return scope, nil
	}
	if GetUserRole(c) == "admin" {
		return nil, nil
	}
	userID := GetUserID(c)
	if userID == nil {
		return nil, nil
	}
	scope, err := adminRepo.GetAdminScope(*userID)
	if err != nil {
		return nil, err
	}
	c.Locals("adminScopeJurusanID", scope)
	return scope, nil
}

// OutOfScope is the response for a resource outside the admin's major scope.
// It is a 404 (not 403) so the resource's existence is not revealed.
func OutOfScope(c *fiber.Ctx) error {
	return c.Status(fiber.StatusNotFound).JSON(dto.ErrorResponse("NOT_FOUND", "Tidak ditemukan"))
}
