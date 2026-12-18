package bootstrap

import (
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/bagusyanuar/kedai-mpasi-be-v2/internal/config"
	"github.com/bagusyanuar/kedai-mpasi-be-v2/internal/middleware"
	healthdelivery "github.com/bagusyanuar/kedai-mpasi-be-v2/internal/modules/health/delivery"
	"github.com/bagusyanuar/kedai-mpasi-be-v2/pkg/jwt"
	"github.com/bagusyanuar/kedai-mpasi-be-v2/pkg/response"
)

// SetupApp initializes and configures the Fiber application with core middlewares,
// health probes, JWT manager, and module routes.
func SetupApp(cfg *config.Config, db *gorm.DB, log *zap.Logger) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName: "Kedai MPASI API v2",
	})

	// Global Middlewares
	app.Use(recover.New())
	app.Use(middleware.ZapLogger(log))
	app.Use(middleware.CORS(cfg.CORSAllowedOrigins))

	// Health Probes
	healthHandler := healthdelivery.NewHealthHandler(db, cfg.AppName, cfg.AppEnv)
	app.Get("/health", healthHandler.Health)
	app.Get("/health/live", healthHandler.Live)
	app.Get("/health/ready", healthHandler.Ready)

	// Root API Info Endpoint
	app.Get("/", func(c fiber.Ctx) error {
		return response.Success(c, fiber.StatusOK, "welcome to Kedai MPASI API v2", fiber.Map{
			"name":    cfg.AppName,
			"version": "2.0.0",
		})
	})

	// Shared dependencies for modules
	_ = jwt.NewManager(cfg.JWTSecret, cfg.JWTIssuer, cfg.JWTAudience)

	// Base API v1 route group (modules will be wired here)
	_ = app.Group("/api/v1")

	return app
}
