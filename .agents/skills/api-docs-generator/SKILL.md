---
name: api-docs-generator
description: >-
  Generate and maintain OpenAPI / Swagger documentation for Fiber v3 REST APIs.
  Use when adding swagger annotations to handlers, generating swagger.json/yaml,
  or configuring Swagger UI.
---

# API Documentation Generator (Swagger / OpenAPI)

This skill guides adding Swagger (swaggo) annotations to Fiber v3 handlers, documenting standardized request/response envelopes, and serving interactive API docs via Swagger UI.

---

## 1. General API Annotations (`cmd/api/main.go`)

Add high-level metadata at the entry point of the application:

```go
// @title           Kedai MPASI API v2
// @version         2.0
// @description     Kedai MPASI E-Commerce & Backoffice Backend built with Go, Fiber v3, and GORM.
// @termsOfService  http://swagger.io/terms/

// @contact.name    Kedai MPASI Engineering
// @contact.email   dev@kedaimpasi.com

// @license.name    Proprietary

// @host            localhost:8080
// @BasePath        /api/v1

// @securityDefinitions.apikey  BearerAuth
// @in                          header
// @name                        Authorization
// @description                 Type "Bearer" followed by a space and your JWT token.
```

---

## 2. Handler Method Annotations

Every Fiber handler function must be decorated with standard annotations matching the standardized `pkg/response` envelope.

### 2.1 Standard GET (Paginated List) Example
```go
// List godoc
// @Summary      List products
// @Description  Get a paginated list of products
// @Tags         products
// @Accept       json
// @Produce      json
// @Param        page      query     int     false  "Page number (default 1)"   default(1)
// @Param        per_page  query     int     false  "Items per page (default 20, max 100)" default(20)
// @Success      200       {object}  response.Response{data=[]usecase.ProductResponse,meta=response.PaginationMeta}
// @Failure      500       {object}  response.Response
// @Router       /products [get]
func (h *ProductHandler) List(c fiber.Ctx) error {
    // ...
}
```

### 2.2 Standard POST (Creation / Mutation) Example
```go
// Create godoc
// @Summary      Create product
// @Description  Create a new MPASI product
// @Tags         admin-products
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request  body      delivery.CreateProductRequest  true  "Create Product Payload"
// @Success      201      {object}  response.Response{data=usecase.ProductResponse}
// @Failure      400      {object}  response.Response  "Invalid request body format"
// @Failure      422      {object}  response.Response  "Validation error with field details"
// @Router       /admin/products [post]
func (h *ProductHandler) Create(c fiber.Ctx) error {
    // ...
}
```

---

## 3. Serving Swagger UI in Fiber v3

Register the Swagger handler in `internal/bootstrap/bootstrap.go`:

```go
import (
    _ "github.com/bagusyanuar/kedai-mpasi-be-v2/docs" // generated docs package
    "github.com/gofiber/swagger"
)

// In SetupApp:
app.Get("/swagger/*", swagger.HandlerDefault)
```

---

## 4. Generating Documentation

```bash
go install github.com/swaggo/swag/cmd/swag@latest
swag init -g cmd/api/main.go -o docs --parseDependency --parseInternal
```

---

## 5. Documentation Checklist

- [ ] Does every endpoint specify `@Summary`, `@Tags`, and `@Router`?
- [ ] Are path parameters declared in both `@Router` (e.g. `/products/{id}`) and `@Param id path string true "Product ID"`?
- [ ] Do response definitions match the `pkg/response` structure (`data`, `meta`, `error`)?
- [ ] Are protected endpoints marked with `@Security BearerAuth`?
- [ ] Has `swag init` been rerun after updating annotations or DTO structs?
