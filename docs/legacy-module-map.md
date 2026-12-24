# Legacy-to-Go Module Map (`kedai-mpasi-be-legacy` -> `kedai-mpasi-be-v2`)

Inventory of domains derived from `../kedai-mpasi-be-legacy/routes/api.php`, `routes/web.php`, and `database/migrations/`, organized into a recommended rewrite sequence.

## Core v2 Upgrades Applied Across Modules
- **Database**: MySQL -> PostgreSQL; `DECIMAL(15,2)` money -> `BIGINT` (`money.Money`); MySQL `ENUM` -> `VARCHAR(50)` + `CHECK` constraint; UUID PKs retained.
- **HTTP/REST**: Consistent `PUT`/`PATCH` for updates (replacing legacy `POST /{id}` on `group-age`, `category`, `dish-type`), standardized `pkg/response` envelope, and explicit `/lookup` endpoints where needed.
- **Livewire Backoffice Parity**: Features that lived solely in `routes/web.php` (e.g., `preference`, `orders/{id}/invoice`, `material-conversion`, `member` admin list, file serving) must be exposed via REST API endpoints for the rewritten frontend.

---

## Rewrite Sequence & Module Status

### Phase 0: Core Foundation (Must Exist First)
| Component | Target Path | Status | Notes |
| :--- | :--- | :--- | :--- |
| App Entrypoint & Graceful Shutdown | `cmd/api/main.go` | Done | Viper config, Zap logger, Fiber v3 lifecycle |
| Config & Bootstrap DI | `internal/config/`, `internal/bootstrap/` | Done | PostgreSQL GORM connection, CORS, Recover, Rate Limiter |
| Shared Packages | `pkg/` | Done | `response`, `pagination`, `validator`, `trx`, `gormscope`, `ptr`, `contextutil`, `strutil`, `jwt`, `password`, `money`, `logger`, `limiter` |
| Auth & RBAC Middlewares | `internal/middleware/` | Done | `Auth`, `RequireRoles` (`developer` bypass, case-insensitive) |
| Health Probes | `internal/modules/health/` | Done | `/health`, `/health/live`, `/health/ready` |

### Phase 1: Auth, Users & Access Control
| Target Module | Legacy Sources (Routes / Migrations) | Status | Notes |
| :--- | :--- | :--- | :--- |
| `auth` | `/v1/auth/*` (`login`, `refresh`, `request-reset-password`, `reset-password`, `member/register`, `reseller/register`), `personal_access_tokens` | Pending | Replace Sanctum/custom JWT with standardized access + revocable `refresh_tokens` |
| `user` | `/v1/admin/user/*`, `users` | Pending | Admin user CRUD + profile/password management |
| `role` | `/v1/admin/role/*`, `/v1/admin/permission`, Spatie `permission_tables` | Pending | Roles & permissions management |

### Phase 2: Master Data & Catalog
| Target Module | Legacy Sources (Routes / Migrations) | Status | Notes |
| :--- | :--- | :--- | :--- |
| `category` | `/v1/category`, `/v1/admin/category/*`, `categories` | Pending | Fix legacy `POST /{id}` update -> `PUT /{id}` |
| `age-group` | `/v1/group-age`, `/v1/admin/group-age/*`, `age_groups` | Pending | Fix legacy `POST /{id}` update -> `PUT /{id}` |
| `dish-type` | `/v1/dish-type`, `/v1/admin/dish-type/*`, `dish_types` | Pending | Fix legacy `POST /{id}` update -> `PUT /{id}` |
| `unit` | `/v1/admin/unit/*`, `unit` | Pending | Measurement units |
| `product` | `/v1/product`, `/v1/product/{slug}`, `/v1/admin/product/*`, `products`, `product_images`, `product_categories`, `product_group_ages`, `product_dish_types` | Pending | Includes slug handling and image upload/delete |

### Phase 3: Customers, Partners & Preferences
| Target Module | Legacy Sources (Routes / Migrations) | Status | Notes |
| :--- | :--- | :--- | :--- |
| `member` | `/v1/profile`, `/v1/address/*`, `members`, `member_addresses`, Livewire `/member` | Pending | Member profile, saved addresses, and admin member management |
| `reseller` | `/v1/reseller`, `/v1/admin/reseller/*`, `resellers`, `reseller_contacts`, `reseller_addresses`, `reseller_links` | Pending | Reseller directory, type, and linked user accounts |
| `agent` | `/v1/agent`, `/v1/admin/agent/*`, `agents`, `agent_contacts`, `agent_addresses`, `agent_links` | Pending | Agent directory, contacts, addresses, links |
| `preference` | `preferences`, Livewire `/preference` | Pending | Store/application preferences API |
| `testimonial` | `/v1/testimonial`, `/v1/admin/testimonial/*`, `testimonials` | Pending | Customer testimonials |

### Phase 4: Inventory & Raw Materials
| Target Module | Legacy Sources (Routes / Migrations) | Status | Notes |
| :--- | :--- | :--- | :--- |
| `material` | `/v1/admin/material/*`, `materials`, Livewire `/material-conversion` | Pending | Raw materials & unit conversion |
| `material-inventory` | `/v1/admin/material-inventory/*`, `/v1/admin/material-inventory-adjustment/*`, `material_inventories`, `material_inventory_adjustments`, `material_inventory_movements` | Pending | Atomic stock adjustments and movement ledger |
| `inventory` | `/v1/admin/inventory/*`, `/v1/admin/inventory-adjustment/*`, `inventories`, `inventory_adjustments`, `inventory_movements` | Pending | Finished-product inventory, adjustments, and movement ledger |

### Phase 5: Shipping, Discounts, Cart, Orders & Reporting
| Target Module | Legacy Sources (Routes / Migrations) | Status | Notes |
| :--- | :--- | :--- | :--- |
| `shipment` | `/v1/shipment/*`, `/v1/instant-shipment/price`, `/v1/jogja-kita`, `/v1/admin/shipment-price/*`, `shipment_prices`, `shipment_services` | Pending | Delivery services, shipping rate calculation, JogjaKita integration |
| `discount` | `/v1/discount`, `/v1/discount/{code}`, `/v1/admin/discount/*`, `discounts`, `discount_shipment_services` | Pending | Promo periods, usage limits, shipment service eligibility |
| `cart` | `carts` | Pending | Shopping cart persistence |
| `order` | `/v1/order/*`, `/v1/reseller-dashboard/pre-order/*`, `/v1/admin/order/*`, `orders`, `order_shipments`, `order_payments`, `web.php` invoice/print | Pending | Member checkout, reseller pre-order, admin manual order, approval/process/delivery/finish, evidence, WhatsApp confirmation text, print/invoice data |
| `dashboard` | `/v1/admin/dashboard/*` (`best-seller`, `total-order`, `user-order`) | Pending | Aggregated reporting queries |
