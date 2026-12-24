# Legacy API & Feature Inventory (`kedai-mpasi-be-legacy`)

Complete inventory extracted from `../kedai-mpasi-be-legacy/routes/api.php`, `routes/web.php`, and `app/Http/Controllers/`.

---

## 1. Public & Auth API (`/v1/...`, No JWT)

### Auth (`/v1/auth/...`)
| Method | Endpoint | Legacy Controller | Notes |
| :--- | :--- | :--- | :--- |
| `POST` | `/v1/auth/login` | `Shared\LoginController@login` | Shared login (Admin, Member, Reseller) |
| `POST` | `/v1/auth/refresh` | `Shared\LoginController@refreshToken` | Refresh access token |
| `POST` | `/v1/auth/request-reset-password` | `Shared\LoginController@requestResetPassword` | Send password reset email/token |
| `POST` | `/v1/auth/reset-password` | `Shared\LoginController@resetPassword` | Protected by `EnsureResetToken` |
| `POST` | `/v1/auth/member/register` | `Member\AuthController@register` | Member self-registration |
| `POST` | `/v1/auth/reseller/register` | `Reseller\AuthController@register` | Reseller registration |

### Public Storefront & Reference
| Method | Endpoint | Legacy Controller | Notes |
| :--- | :--- | :--- | :--- |
| `GET` | `/v1/group-age` | `Member\GroupAgeController@findAll` | Baby age group filters |
| `GET` | `/v1/category` | `Member\CategoryController@findAll` | Product categories |
| `GET` | `/v1/dish-type` | `Member\DishTypeController@findAll` | Dish types |
| `GET` | `/v1/product` | `Member\ProductController@findAll` | Product catalog listing |
| `GET` | `/v1/product/{slug}` | `Member\ProductController@findBySlug` | Product detail by slug |
| `GET` | `/v1/testimonial` | `Member\TestimonialController@findAll` | Public testimonials |
| `GET` | `/v1/discount` | `Member\DiscountController@findAll` | Active promo discounts |
| `GET` | `/v1/discount/{code}` | `Member\DiscountController@findByCode` | Lookup discount by code |
| `GET` | `/v1/reseller` | `Member\ResellerController@findAll` | Public reseller directory |
| `GET` | `/v1/agent` | `Member\AgentController@findAll` | Public agent directory |
| `GET` | `/v1/shipment/service` | `Shared\ShipmentDeliveryServiceController@findAll` | Available delivery services |
| `GET` | `/v1/shipment/price` | `Member\ShipmentPriceController@getShipmentPrice` | Calculate shipping price |
| `POST` | `/v1/instant-shipment/price` | `Member\ShipmentPriceController@getInstantShipmentPrice` | Instant delivery rate check |
| `GET` | `/v1/jogja-kita` | `Admin\ShipmentPriceController@cek_shipping_cost` | JogjaKita shipping integration |

---

## 2. Member API (`/v1/...`, `JWTVerify` + `role:member`)

### Profile & Addresses
| Method | Endpoint | Legacy Controller | Notes |
| :--- | :--- | :--- | :--- |
| `GET` | `/v1/profile` | `Member\ProfileController@getProfile` | Get logged-in member profile |
| `PUT` | `/v1/profile` | `Member\ProfileController@updateProfile` | Update member profile |
| `POST` | `/v1/address` | `Member\MemberAddressController@create` | Add shipping address |
| `GET` | `/v1/address` | `Member\MemberAddressController@findAll` | List saved addresses |
| `GET` | `/v1/address/{id}` | `Member\MemberAddressController@findByID` | Address detail |
| `PUT` | `/v1/address/{id}` | `Member\MemberAddressController@update` | Update address |
| `DELETE` | `/v1/address/{id}` | `Member\MemberAddressController@delete` | Delete address |

### Member Orders
| Method | Endpoint | Legacy Controller | Notes |
| :--- | :--- | :--- | :--- |
| `GET` | `/v1/order` | `Member\OrderController@findAll` | Member order history |
| `POST` | `/v1/order` | `Member\OrderController@create` | Create order / checkout |
| `GET` | `/v1/order/{id}` | `Member\OrderController@findByID` | Order detail |
| `POST` | `/v1/order/{id}/shipment` | `Member\OrderController@createShipment` | Set shipment details |
| `POST` | `/v1/order/{id}/payment` | `Member\OrderController@createPayment` | Submit payment proof/record |
| `POST` | `/v1/order/{id}/settled/{code}` | `Member\OrderController@createSettledOrder` | Settle order with code |

---

## 3. Reseller API (`/v1/reseller-dashboard/...`, `JWTVerify` + `role:reseller`)

| Method | Endpoint | Legacy Controller | Notes |
| :--- | :--- | :--- | :--- |
| `GET` | `/v1/reseller-dashboard/pre-order` | `Reseller\PreOrderController@findAll` | List reseller pre-orders |
| `GET` | `/v1/reseller-dashboard/pre-order/{id}` | `Reseller\PreOrderController@findByID` | Pre-order detail |
| `POST` | `/v1/reseller-dashboard/pre-order` | `Reseller\PreOrderController@create` | Create reseller pre-order |
| `POST` | `/v1/reseller-dashboard/pre-order/{id}/shipment` | `Reseller\PreOrderController@createShipment` | Set pre-order shipment |
| `POST` | `/v1/reseller-dashboard/pre-order/{id}/payment` | `Reseller\PreOrderController@createPayment` | Submit pre-order payment |

---

## 4. Admin Backoffice API (`/v1/admin/...`, `JWTVerify`)

### Dashboard & Analytics
| Method | Endpoint | Legacy Controller |
| :--- | :--- | :--- |
| `GET` | `/v1/admin/dashboard/best-seller` | `Admin\DashboardController@getBestSeller` |
| `GET` | `/v1/admin/dashboard/total-order` | `Admin\DashboardController@getTotalOrder` |
| `GET` | `/v1/admin/dashboard/user-order` | `Admin\DashboardController@getUserOrder` |

### Access Control & Users
| Resource | Endpoints | Legacy Controller | Notes |
| :--- | :--- | :--- | :--- |
| `permission` | `GET /` | `Admin\PermissionController` | List available permissions |
| `role` | `POST /`, `GET /`, `GET /{id}`, `PUT /{id}`, `DELETE /{id}` | `Admin\RoleController` | Role CRUD + permission assignment |
| `user` | `POST /`, `GET /`, `GET /{id}`, `PUT /{id}`, `DELETE /{id}` | `Admin\UserController` | Admin/staff user CRUD |

### Master Data & Catalog
| Resource | Endpoints | Legacy Controller | v2 Cleanup Note |
| :--- | :--- | :--- | :--- |
| `group-age` | `POST /`, `GET /`, `GET /{id}`, `POST /{id}`, `DELETE /{id}` | `Admin\GroupAgeController` | Change `POST /{id}` -> `PUT /{id}` |
| `category` | `POST /`, `GET /`, `GET /{id}`, `POST /{id}`, `DELETE /{id}` | `Admin\CategoryController` | Change `POST /{id}` -> `PUT /{id}` |
| `dish-type` | `POST /`, `GET /`, `GET /{id}`, `POST /{id}`, `DELETE /{id}` | `Admin\DishTypeController` | Change `POST /{id}` -> `PUT /{id}` |
| `unit` | `POST /`, `GET /`, `GET /{id}`, `PUT /{id}`, `DELETE /{id}` | `Admin\UnitController` | — |
| `material` | `POST /`, `GET /`, `GET /{id}`, `PUT /{id}`, `DELETE /{id}` | `Admin\MaterialController` | — |
| `product` | `POST /`, `GET /`, `GET /{id}`, `PUT /{id}`, `DELETE /{id}`, `POST /{id}/image`, `DELETE /{imageId}/image-delete` | `Admin\ProductController` | Clean `DELETE /products/{id}/images/{imageId}` |

### Inventory & Raw Material Stock
| Resource | Endpoints | Legacy Controller |
| :--- | :--- | :--- |
| `inventory` | `POST /`, `GET /`, `GET /{id}`, `PUT /{id}`, `DELETE /{id}` | `Admin\InventoryController` |
| `inventory-adjustment` | `POST /`, `GET /`, `GET /{id}` | `Admin\InventoryAdjustmentController` |
| `material-inventory` | `POST /`, `GET /`, `GET /{id}`, `PUT /{id}`, `DELETE /{id}` | `Admin\MaterialInventoryController` |
| `material-inventory-adjustment` | `POST /`, `GET /`, `GET /{id}` | `Admin\MaterialInventoryAdjustmentController` |

### Shipping, Discounts, Testimonials & Partners
| Resource | Endpoints | Legacy Controller |
| :--- | :--- | :--- |
| `shipment-price` | `POST /`, `GET /`, `GET /{id}`, `PUT /{id}`, `DELETE /{id}` | `Admin\ShipmentPriceController` |
| `discount` | `POST /`, `GET /`, `GET /{id}`, `PUT /{id}`, `DELETE /{id}` | `Admin\DiscountController` |
| `testimonial` | `POST /`, `GET /`, `GET /{id}`, `DELETE /{id}` | `Admin\TestimonialController` |
| `agent` | `POST /`, `GET /`, `GET /{id}`, `PUT /{id}`, `DELETE /{id}` | `Admin\AgentController` |
| `reseller` | `POST /`, `GET /`, `GET /{id}`, `PUT /{id}`, `DELETE /{id}` | `Admin\ResellerController` |

### Admin Order Operations (`/v1/admin/order/...`)
| Method | Endpoint | Legacy Controller | Notes |
| :--- | :--- | :--- | :--- |
| `GET` | `/v1/admin/order` | `Admin\OrderController@findAll` | List orders |
| `POST` | `/v1/admin/order` | `Admin\OrderController@orderManual` | Create manual order |
| `GET` | `/v1/admin/order/{id}` | `Admin\OrderController@findByID` | Order detail |
| `POST` | `/v1/admin/order/{id}/shipping-cost` | `Admin\OrderController@orderShippingCost` | Set/override shipping cost |
| `POST` | `/v1/admin/order/{id}/approval` | `Admin\OrderController@orderApproval` | Approve/reject order |
| `POST` | `/v1/admin/order/{id}/process` | `Admin\OrderController@orderProcess` | Mark order in process |
| `POST` | `/v1/admin/order/{id}/delivery` | `Admin\OrderController@orderDelivery` | Mark out for delivery |
| `POST` | `/v1/admin/order/{id}/finish` | `Admin\OrderController@orderFinish` | Finish order |
| `POST` | `/v1/admin/order/{id}/evidence` | `Admin\OrderController@orderEvidence` | Upload delivery/order evidence |
| `GET` | `/v1/admin/order/{id}/whatsapp` | `Admin\OrderController@getWhatsappTextConfirmation` | Generate WA confirmation text |
| `GET` | `/v1/admin/order/{id}/print-data` | `Admin\OrderController@getPrintData` | Receipt/label print payload |

---

## 5. Additional Features Found Only in `routes/web.php` (Livewire Admin)

Because the v2 frontend is also being rewritten separately, these features that previously lived in Laravel Livewire web routes will need REST API support in `kedai-mpasi-be-v2`:

- **Store Preferences** (`/preference`, `Preference` model) -> expose `/v1/admin/preferences`
- **Admin Member Management** (`/member`, `Member` + `MemberAddress` + order history) -> expose `/v1/admin/members`
- **Order Invoice PDF / Data** (`/orders/{id}/invoice`, `Admin\OrderInvoiceController@download`) -> expose `/v1/admin/orders/{id}/invoice`
- **Inventory & Material Movement History** (`/product-history`, `/material-history`) -> expose movement history endpoints on `inventory` & `material-inventory`
- **Material Unit Conversion** (`/material-conversion`) -> expose conversion endpoints under `material`
- **Printer Settings** (`/printer`, `PrinterService`) -> verify if needed in v2 FE
- **Public File Serving** (`/files/{path}`) -> static/media serving or object storage strategy
