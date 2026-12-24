# Legacy Wiki Generation Checklist (`kedai-mpasi-be-legacy` -> `docs/wiki/`)

Checklist for extracting business rules, schemas, and workflows from `../kedai-mpasi-be-legacy` into `docs/wiki/` before starting Phase 1–5 Go rewrites.

> **Important Legacy Context:**
> The legacy Laravel app has two implementation paths:
> 1. **REST API** (`routes/api.php` -> `app/Http/Controllers/{Shared,Member,Reseller,Admin}` + `app/Services/{Shared,Member,Reseller,Admin}`)
> 2. **Livewire Backoffice** (`routes/web.php` -> `app/Services/CMS` + `app/Repositories/CMS` + `resources/views/pages/` + `app/Livewire/Pages/`)
>
> For every domain below, inspect **both** paths so newer rules from the Livewire refactor are not missed.

---

## Standard Template Per Wiki Page
Every page in `docs/wiki/` should capture only actionable rewrite specs:
- [ ] **Tables & Relations** (columns, UUID PKs, FKs, soft deletes, pivot tables, legacy `ENUM` values -> target `VARCHAR` values)
- [ ] **Business Rules & Validation** (constraints, min/max rules, calculations, uniqueness)
- [ ] **State Transitions & Side Effects** (e.g. order statuses, stock deduction/restoration, movement logs)
- [ ] **REST API vs Livewire Parity Gaps** (features present in Livewire/CMS that must be exposed via v2 REST API)
- [ ] **Target v2 Endpoints** (Public, Member, Reseller, Admin)

---

## Page 0: `docs/wiki/README.md` (System Overview & Architecture)
- [ ] Summarize user personas & roles (`app/Commons/Const/Role.php`, `database/migrations/*permission_tables.php`)
- [ ] Document shared conventions in legacy (`app/Commons/Const/App.php`, `Location.php`, `APIResponse.php`, `PaginateResponse.php`, `FileUpload`)
- [ ] Add high-level Mermaid ER/domain dependency diagram across all 5 domain groups
- [ ] List cross-cutting v2 decisions (MySQL -> PostgreSQL, `DECIMAL` -> `BIGINT`/`money.Money`, `ENUM` -> `VARCHAR` + `CHECK`, REST `PUT`/`PATCH` cleanup)

---

## Page 1: `docs/wiki/01-auth-rbac.md` (Auth, Users, Roles & Permissions)
**Legacy Sources to Inspect:**
- [ ] `routes/api.php` (`/v1/auth/*`, `/v1/admin/user/*`, `/v1/admin/role/*`, `/v1/admin/permission`)
- [ ] `routes/web.php` (`/`, `/user`, `/access`, `/logout`)
- [ ] `app/Http/Controllers/Shared/LoginController.php`, `Member/AuthController.php`, `Reseller/AuthController.php`
- [ ] `app/Services/Shared/LoginService.php`, `Member/AuthService.php`, `Reseller/AuthService.php`, `Admin/UserService.php`, `Admin/RoleService.php`, `Admin/PermissionService.php`, `CMS/AuthService.php`
- [ ] `app/Http/Middleware/JWTVerify.php`, `EnsureResetToken.php`, `BlockMemberRole.php`
- [ ] `app/Schemas/Shared/Login/*`, `Member/Register/*`, `Reseller/Register/*`, `Admin/User/*`, `Admin/Role/*`
- [ ] `database/migrations/0001_01_01_000000_create_users_table.php`, `*create_personal_access_tokens_table.php`, `*create_permission_tables.php`
- [ ] `app/Mail/Member/ForgotPassword.php`

**Key Items to Document:**
- [ ] JWT token payload, expiration, refresh flow, and reset-password token flow
- [ ] Registration differences between `member` and `reseller`
- [ ] Exact role names, permission naming conventions, and protected system roles (e.g. non-deletable admin/superadmin roles)
- [ ] Password complexity rules (API vs Livewire CMS)

---

## Page 2: `docs/wiki/02-catalog-master.md` (Master Data & Products)
**Legacy Sources to Inspect:**
- [ ] `database/migrations/*create_categories.php`, `*create_age_groups.php`, `*create_dish_types.php`, `*create_unit.php`, `*create_products.php`, `*create_product_images.php`, `*create_product_categories.php`, `*create_product_group_ages.php`, `*create_product_dish_types.php`, `*add_slug_product.php`
- [ ] `app/Models/{Category,GroupAge,DishType,Unit,Product,ProductImage}.php`
- [ ] `app/Services/Admin/{Category,GroupAge,DishType,Unit,Product}Service.php`
- [ ] `app/Services/CMS/GroupAgeService.php` + `app/Repositories/CMS/{Category,DishType,GroupAge}Repository.php`
- [ ] `app/Services/Member/{Category,GroupAge,DishType,Product}Service.php`
- [ ] `app/Schemas/Admin/{Category,GroupAge,DishType,Unit,Product}/*` and `Member/{Category,GroupAge,DishType,Product}/*`
- [ ] Livewire pages under `resources/views/pages/` for `category`, `group-age`, `dish-type`, `unit`, `product`

**Key Items to Document:**
- [ ] Slug generation & uniqueness rules for products/master items
- [ ] Pivot constraints (e.g., min/max categories, age groups, dish types per product)
- [ ] Product image upload/storage path, max count/size, and deletion behavior
- [ ] Public catalog filter/search/sort query parameters

---

## Page 3: `docs/wiki/03-inventory-materials.md` (Product Stock, Raw Materials & Ledger)
**Legacy Sources to Inspect:**
- [ ] `database/migrations/*create_inventories.php`, `*create_inventory_adjustments.php`, `*create_inventory_movements.php`
- [ ] `database/migrations/*create_materials.php`, `*create_material_inventories.php`, `*create_material_inventory_adjustments.php`, `*create_material_inventory_movements.php`
- [ ] `app/Commons/Enums/{InventoryAdjustmentType,InventoryMovementType,MaterialInventoryAdjustmentType,MaterialInventoryMovementType}.php`
- [ ] `app/Models/{Inventory,InventoryAdjustment,InventoryMovement,Material,MaterialInventory,MaterialInventoryAdjustment,MaterialInventoryMovement}.php`
- [ ] `app/Services/Admin/{Inventory,InventoryAdjustment,Material,MaterialInventory,MaterialInventoryAdjustment}Service.php`
- [ ] Livewire pages for `/product-history`, `/material`, `/material-conversion`, `/material-stock`, `/material-history`

**Key Items to Document:**
- [ ] Adjustment types (`in`, `out`, `opname`, etc.) and how each updates current stock + writes movement ledger rows
- [ ] Material unit conversion formula/rules (`/material-conversion`)
- [ ] Product inventory deduction/restoration triggers during order lifecycle

---

## Page 4: `docs/wiki/04-orders-shipping-payment.md` (Cart, Orders, Pre-Orders, Shipping & Payments)
**Legacy Sources to Inspect:**
- [ ] `database/migrations/*create_carts.php`, `*create_orders.php`, `*create_order_shipments.php`, `*create_order_payments.php`, `*create_shipment_prices.php`, `*create_shipment_services.php` + all `*order*` alter migrations (status enums, `approved_by`, `full_name`, nullable `user_id`, `status_po`, `pre_order_date`, `tracking_number`, `share_link`)
- [ ] `app/Commons/Enums/{OrderStatus,OrderApprovalStatus,OrderPaymentStatus}.php`
- [ ] `app/Commons/JogjaKita/{JogjaKitaSchema,JogjaKitaService}.php` & `app/Commons/Libs/Shipment/ShipmentDistanceService.php`
- [ ] `app/Services/Member/{OrderService,ShipmentService}.php`, `app/Services/Reseller/PreOrderService.php`
- [ ] `app/Services/Admin/{OrderService,ShipmentPriceService}.php`, `app/Services/CMS/OrderService.php`, `app/Http/Controllers/Admin/OrderInvoiceController.php`, `app/Services/PrinterService.php`
- [ ] Livewire pages for `/orders`, `/printer`, and invoice Blade template

**Key Items to Document:**
- [ ] Complete Order & Pre-Order state machine (`created` -> `pending` -> `paid` -> `processed` -> `out_for_delivery` -> `finished` / `cancelled`)
- [ ] Differences between Member Order, Reseller Pre-Order (`status_po`, `pre_order_date`), and Admin Manual Order (nullable `user_id`, `full_name`)
- [ ] Shipping calculation rules (regular `shipment_prices`, instant distance calculation, JogjaKita API integration, `share_link` location)
- [ ] Payment, discount application, `settled/{code}` flow, and evidence upload
- [ ] Admin outputs: WhatsApp confirmation text template, print data payload, and invoice PDF structure

---

## Page 5: `docs/wiki/05-partners-promo-settings.md` (Members, Resellers, Agents, Discounts, Testimonials, Preferences, Dashboard)
**Legacy Sources to Inspect:**
- [ ] `database/migrations/*create_members.php`, `*create_member_addresses.php`, `*create_resellers.php`, `*reseller_*`, `*create_agents.php`, `*agent_*`, `*create_discounts.php`, `*discount_*`, `*create_testimonials.php`, `*create_preferences_table.php`
- [ ] `app/Commons/Enums/DiscountType.php`
- [ ] `app/Services/Member/{Profile,Address,Reseller,Agent,Discount,Testimonial}Service.php`
- [ ] `app/Services/Admin/{Reseller,Agent,Discount,Testimonial,Dashboard}Service.php`
- [ ] Livewire pages for `/member`, `/preference`, `/management-postage`, `/management-testimoni`, `/dashboard`

**Key Items to Document:**
- [ ] Member profile + address fields (coordinates/location for shipping?)
- [ ] Reseller & Agent multi-table structure (`contacts`, `addresses`, `links`, reseller `type`, `user_id` link)
- [ ] Discount calculation rules (`is_percentage` / `DiscountType`, `minimum_transaction`, period dates, `max_usage`, shipment service eligibility)
- [ ] Preference keys/settings and Dashboard aggregation metrics (`best-seller`, `total-order`, `user-order`)

---

## Final Review & Commit Step
- [ ] Cross-check all 6 pages against [docs/legacy-api-inventory.md](../legacy-api-inventory.md) and [docs/legacy-module-map.md](../legacy-module-map.md)
- [ ] Commit `docs/wiki/` using `docs(docs): add legacy domain wiki specifications`
- [ ] Start **Phase 1** (`auth`, `user`, `role`) using `.agents/skills/laravel-to-go-port/SKILL.md`
