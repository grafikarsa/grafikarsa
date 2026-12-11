package handler

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/grafikarsa/backend/internal/domain"
	"github.com/grafikarsa/backend/internal/middleware"
	"github.com/grafikarsa/backend/internal/repository"
)

// recordAdminAudit records an admin mutation from handlers outside AdminHandler.
// It resolves the actor's major scope through the same helper used by the
// non-admin routes, so a scoped actor is always logged with their scope.
func recordAdminAudit(c *fiber.Ctx, adminRepo *repository.AdminRepository, action, targetType string, targetID *uuid.UUID, metadata domain.JSONB) {
	actorID := middleware.GetUserID(c)
	scope, err := middleware.ResolveAdminScope(c, adminRepo)
	if err != nil {
		log.Printf("failed to resolve admin scope for audit log: %v", err)
	}
	if err := adminRepo.CreateAuditLog(&domain.AdminAuditLog{
		ActorID:             actorID,
		ActorScopeJurusanID: scope,
		Action:              action,
		TargetType:          targetType,
		TargetID:            targetID,
		Metadata:            metadata,
	}); err != nil {
		log.Printf("failed to create admin audit log: %v", err)
	}
}
