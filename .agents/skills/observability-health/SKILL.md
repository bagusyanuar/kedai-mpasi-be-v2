---
name: observability-health
description: >-
  Implement and audit production observability, health check probes, and metrics for Go services.
  Use when adding Kubernetes liveness/readiness probes, database health checks, or Prometheus metrics.
---

# Observability & Health Probes Playbook

This skill establishes standards for application health checks (liveness/readiness probes), dependency verification, and metrics instrumentation.

---

## 1. Health Probe Architecture

| Endpoint | Probe Type | Purpose | Failure Consequence |
|---|---|---|---|
| `/health/live` | **Liveness Probe** | Verifies the web server process is responsive and not deadlocked. | Orchestrator restarts the container. |
| `/health/ready` | **Readiness Probe** | Verifies PostgreSQL and critical dependencies are connected. | Orchestrator stops routing traffic until ready. |

---

## 2. Health Check Implementation Recipe

### 2.1 Health Check Delivery Handler (`internal/modules/health/delivery/health_handler.go`)

```go
package delivery

import (
    "context"
    "time"

    "github.com/bagusyanuar/kedai-mpasi-be-v2/pkg/response"
    "github.com/gofiber/fiber/v3"
    "gorm.io/gorm"
)

type HealthHandler struct {
    db *gorm.DB
}

func NewHealthHandler(db *gorm.DB) *HealthHandler {
    return &HealthHandler{db: db}
}

func (h *HealthHandler) Live(c fiber.Ctx) error {
    return response.Success(c, fiber.StatusOK, "service is alive", fiber.Map{
        "status": "UP",
    })
}

func (h *HealthHandler) Ready(c fiber.Ctx) error {
    ctx, cancel := context.WithTimeout(c.Context(), 2*time.Second)
    defer cancel()

    checks := fiber.Map{
        "database": "UP",
    }
    isHealthy := true

    sqlDB, err := h.db.DB()
    if err != nil || sqlDB.PingContext(ctx) != nil {
        checks["database"] = "DOWN"
        isHealthy = false
    }

    if !isHealthy {
        return response.FailWithDetails(c, fiber.StatusServiceUnavailable, "DEPENDENCY_FAILURE", "One or more dependencies are unavailable", checks)
    }

    return response.Success(c, fiber.StatusOK, "service is ready", fiber.Map{
        "status": "UP",
        "checks": checks,
    })
}
```

### 2.2 Route Registration in Bootstrap
```go
healthHandler := healthdelivery.NewHealthHandler(db)
app.Get("/health/live", healthHandler.Live)
app.Get("/health/ready", healthHandler.Ready)
```

---

## 3. Observability Checklist

- [ ] Is `/health/live` fast, lightweight, and independent of external databases?
- [ ] Does `/health/ready` check PostgreSQL ping with a 2-second context timeout?
- [ ] Does a failed readiness check return `503 Service Unavailable` with details in the error payload?
- [ ] Are sensitive connection strings or credentials excluded from health output?
