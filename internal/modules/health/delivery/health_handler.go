package delivery

import (
	"context"
	"time"

	"github.com/bagusyanuar/kedai-mpasi-be-v2/pkg/response"
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

type HealthHandler struct {
	db      *gorm.DB
	appName string
	appEnv  string
}

func NewHealthHandler(db *gorm.DB, appName, appEnv string) *HealthHandler {
	return &HealthHandler{
		db:      db,
		appName: appName,
		appEnv:  appEnv,
	}
}

func (h *HealthHandler) Health(c fiber.Ctx) error {
	return response.Success(c, fiber.StatusOK, "service is healthy", fiber.Map{
		"status": "ok",
		"app":    h.appName,
		"env":    h.appEnv,
	})
}

func (h *HealthHandler) Live(c fiber.Ctx) error {
	return response.Success(c, fiber.StatusOK, "service is alive", fiber.Map{
		"status": "UP",
	})
}

func (h *HealthHandler) Ready(c fiber.Ctx) error {
	if h.db == nil {
		return response.FailWithDetails(c, fiber.StatusServiceUnavailable, "DEPENDENCY_FAILURE", "database is not initialized", fiber.Map{
			"database": "DOWN",
		})
	}

	ctx, cancel := context.WithTimeout(c.Context(), 2*time.Second)
	defer cancel()

	sqlDB, err := h.db.DB()
	if err != nil || sqlDB.PingContext(ctx) != nil {
		return response.FailWithDetails(c, fiber.StatusServiceUnavailable, "DEPENDENCY_FAILURE", "one or more dependencies are unavailable", fiber.Map{
			"database": "DOWN",
		})
	}

	return response.Success(c, fiber.StatusOK, "service is ready", fiber.Map{
		"status": "UP",
		"checks": fiber.Map{"database": "UP"},
	})
}
