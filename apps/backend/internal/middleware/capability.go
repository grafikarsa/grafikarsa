package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/grafikarsa/backend/internal/dto"
	"github.com/grafikarsa/backend/internal/repository"
)

type CapabilityMiddleware struct {
	adminRepo *repository.AdminRepository
}

func NewCapabilityMiddleware(adminRepo *repository.AdminRepository) *CapabilityMiddleware {
	return &CapabilityMiddleware{adminRepo: adminRepo}
}

// setAdminContext resolves the admin's major scope and caches capabilities.
// A nil scope means the user is global (full admin or an unscoped special role).
func (m *CapabilityMiddleware) setAdminContext(c *fiber.Ctx, userID uuid.UUID) error {
	scope, err := m.adminRepo.GetAdminScope(userID)
	if err != nil {
		return err
	}
	c.Locals("adminScopeJurusanID", scope)
	c.Locals("isGlobalAdmin", false)

	capabilities, _ := m.adminRepo.GetUserCapabilities(userID)
	c.Locals("userCapabilities", capabilities)
	return nil
}

// RequireCapability checks if user has admin role OR the specified capability
func (m *CapabilityMiddleware) RequireCapability(capability string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Get user role from context (set by auth middleware)
		role := c.Locals("userRole")
		if role == nil {
			return c.Status(fiber.StatusUnauthorized).JSON(dto.ErrorResponse(
				"UNAUTHORIZED",
				"User tidak terautentikasi",
			))
		}

		// Admin has all capabilities
		if role.(string) == "admin" {
			c.Locals("adminScopeJurusanID", (*uuid.UUID)(nil))
			c.Locals("isGlobalAdmin", true)
			return c.Next()
		}

		// Get user ID
		userIDLocal := c.Locals("userID")
		if userIDLocal == nil {
			return c.Status(fiber.StatusUnauthorized).JSON(dto.ErrorResponse(
				"UNAUTHORIZED",
				"User tidak terautentikasi",
			))
		}
		userID := userIDLocal.(uuid.UUID)

		// Check if user has the required capability
		hasCapability, err := m.adminRepo.HasCapability(userID, capability)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse(
				"INTERNAL_ERROR",
				"Terjadi kesalahan saat memverifikasi akses",
			))
		}
		if !hasCapability {
			return c.Status(fiber.StatusForbidden).JSON(dto.ErrorResponse(
				"FORBIDDEN",
				"Anda tidak memiliki akses untuk fitur ini",
			))
		}

		if err := m.setAdminContext(c, userID); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse(
				"INTERNAL_ERROR",
				"Terjadi kesalahan saat memverifikasi cakupan akses",
			))
		}

		return c.Next()
	}
}

// RequireAnyCapability checks if user has admin role OR any of the specified capabilities
func (m *CapabilityMiddleware) RequireAnyCapability(capabilities ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Get user role from context
		role := c.Locals("userRole")
		if role == nil {
			return c.Status(fiber.StatusUnauthorized).JSON(dto.ErrorResponse(
				"UNAUTHORIZED",
				"User tidak terautentikasi",
			))
		}

		// Admin has all capabilities
		if role.(string) == "admin" {
			c.Locals("adminScopeJurusanID", (*uuid.UUID)(nil))
			c.Locals("isGlobalAdmin", true)
			return c.Next()
		}

		// Get user ID
		userIDLocal := c.Locals("userID")
		if userIDLocal == nil {
			return c.Status(fiber.StatusUnauthorized).JSON(dto.ErrorResponse(
				"UNAUTHORIZED",
				"User tidak terautentikasi",
			))
		}
		userID := userIDLocal.(uuid.UUID)

		// Check if user has any of the required capabilities
		userCapabilities, err := m.adminRepo.GetUserCapabilities(userID)
		if err != nil {
			return c.Status(fiber.StatusForbidden).JSON(dto.ErrorResponse(
				"FORBIDDEN",
				"Anda tidak memiliki akses untuk fitur ini",
			))
		}

		// Check if any capability matches
		capSet := make(map[string]bool)
		for _, cap := range userCapabilities {
			capSet[cap] = true
		}

		allowed := false
		for _, required := range capabilities {
			if capSet[required] {
				allowed = true
				break
			}
		}
		if !allowed {
			return c.Status(fiber.StatusForbidden).JSON(dto.ErrorResponse(
				"FORBIDDEN",
				"Anda tidak memiliki akses untuk fitur ini",
			))
		}

		if err := m.setAdminContext(c, userID); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse(
				"INTERNAL_ERROR",
				"Terjadi kesalahan saat memverifikasi cakupan akses",
			))
		}

		return c.Next()
	}
}

// GetAdminScope returns the major scope attached to the current admin request.
// nil means global.
func GetAdminScope(c *fiber.Ctx) *uuid.UUID {
	scope, _ := c.Locals("adminScopeJurusanID").(*uuid.UUID)
	return scope
}

// IsScopedAdmin reports whether the current admin is restricted to one major.
func IsScopedAdmin(c *fiber.Ctx) bool {
	return GetAdminScope(c) != nil
}

// RequireGlobalScope blocks scoped admins from global-only routes.
// Full admins and unscoped special roles pass through.
func (m *CapabilityMiddleware) RequireGlobalScope() fiber.Handler {
	return func(c *fiber.Ctx) error {
		if GetUserRole(c) == "admin" {
			return c.Next()
		}
		if GetAdminScope(c) != nil {
			return c.Status(fiber.StatusNotFound).JSON(dto.ErrorResponse(
				"NOT_FOUND",
				"Tidak ditemukan",
			))
		}
		return c.Next()
	}
}

// AdminOrCapability allows admin OR users with specific capability
// This replaces AdminOnly() for routes that should be accessible by special roles
func (m *CapabilityMiddleware) AdminOrCapability(capability string) fiber.Handler {
	return m.RequireCapability(capability)
}
