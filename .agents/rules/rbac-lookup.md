---
trigger: model_decision
description: Apply when designing RBAC role access, admin CRUD vs /lookup endpoints, or registering Fiber v3 static and parameterized routes.
---

# RBAC & Lookup Endpoints Guidelines

This document governs the Role-Based Access Control (RBAC) architecture and lightweight Reference/Lookup endpoints across Kedai MPASI Backend.

---

## 1. The RBAC & Combobox Problem

*   **Administrative CRUD Endpoints** (`GET /api/v1/admin/users`, `GET /api/v1/admin/products`, `GET /api/v1/admin/resellers`) manage full entities with sensitive data (PII, cost/margin, audit timestamps, internal flags). These endpoints are restricted to administrative/staff roles.
*   **Operational / Form Needs**: Admin forms, reseller portals, or public storefront filters often need lightweight reference data for dropdowns/comboboxes (categories, age groups, dish types, units, materials, shipment services).
*   **The Solution**: Decouple **Administrative Management Endpoints** from **Lightweight Lookup Endpoints**.

---

## 2. Role Structure

| Role | Access Scope | Typical Responsibilities |
| :--- | :--- | :--- |
| **`developer`** | System / Bypass | Platform maintenance and full technical access (hidden from UI lookup). |
| **`admin`** | Backoffice | Full catalog, inventory, material inventory, order approval/delivery, discounts, resellers, agents, users & roles. |
| **`reseller`** | Reseller Portal | Pre-order placement, reseller shipment & payment management. |
| **`member`** | Customer Storefront | Profile & addresses, cart, checkout/orders, shipment & payment confirmation. |

Role values are stored and compared **lowercase** (matching legacy `role:member` / `role:reseller`). `middleware.RequireRoles` compares case-insensitively and lets `developer` bypass every guard.

*(Fine-grained backoffice permissions can be layered via `roles` and `permissions` tables, preserving compatibility with the legacy RBAC model. `middleware.RequirePermission` does not exist yet; it is planned with the `role` module).*

---

## 3. Lookup Endpoint Contract & Security Rules

All lookup endpoints MUST adhere to the following rules:

### A. Endpoint URI Convention
*   Nest under the plural resource: `GET /api/v1/<resources>/lookup` (e.g. `GET /api/v1/categories/lookup`, `GET /api/v1/units/lookup`).

### B. Minimal, Safe Payload (Zero Data Leakage)
*   **ALLOW**: Primary identifier (`id`), display label (`name` or `title`), and essential reference fields (`slug`, `code`).
*   **STRICTLY FORBIDDEN**: `password_hash`, PII (`email`, `phone`, `address`), internal cost/margin data, and audit timestamps (`created_at`, `updated_at`, `deleted_at`).

### C. Active Status Filtering by Default
*   Lookup queries MUST default to filtering only active records (`is_active = true` where applicable).

### D. Pagination & Performance Guardrails
*   Lookup endpoints MUST support pagination (`page`, `per_page`) and search (`search`) using `response.SuccessWithMeta`.

---

## 4. Fiber v3 Routing Order (Critical Guardrail)

In Fiber v3, routes are matched sequentially in registration order. Parameterized routes (`/:id` or `/:slug`) will greedily match sub-paths if registered first:

```go
// CORRECT: Specific static routes registered BEFORE parameterized routes
productGroup.Get("", h.List)
productGroup.Get("/lookup", h.GetLookup) // Matches /products/lookup
productGroup.Get("/:id", h.GetByID)      // Matches /products/<uuid>

// FATAL BUG: Parameterized route registered first
productGroup.Get("/:id", h.GetByID)      // Greedily captures "lookup" as :id parameter!
productGroup.Get("/lookup", h.GetLookup) // Dead route, never reached
```

---

## 5. Architectural Layer Separation for Lookups

1. **Domain Layer**: Define minimal lookup struct (e.g., `CategoryLookup`) and `GetLookup(ctx context.Context, filter Filter, params pagination.Params) ([]*Lookup, int64, error)` (`pkg/pagination`, never `pkg/response`).
2. **Infrastructure Layer**: Execute selective projection (`.Select("id", "name", "slug")`) with active status filter.
3. **Usecase Layer**: Apply any scope/role filtering and return clean summary DTOs.
4. **Delivery Layer**: Protect admin/backoffice lookups with `middleware.Auth(jwtManager)`; keep public catalog lookups explicitly scoped.
