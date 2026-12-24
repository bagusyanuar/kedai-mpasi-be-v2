---
trigger: model_decision
description: Apply when designing or modifying domain entities, GORM persistence models, UUID primary keys, money.Money fields, or PostgreSQL status columns.
---

# Data Modeling & Entity Guidelines

Conventions for designing Domain Entities and GORM Persistence Models (PostgreSQL) conforming to Strict Clean Architecture.

## 1. Domain Entities (`internal/modules/[module]/domain/`)

*   **Zero Third-Party DB Dependencies**: The `domain/` layer must NEVER import `gorm.io/gorm` or use `gorm:"..."` struct tags.
*   **Primary Keys**: Use **UUID v4** (string representation) generated inside entity constructors using `github.com/google/uuid`. The application constructor is the source of truth; the SQL `DEFAULT gen_random_uuid()` is only a safety net for manual inserts and seeds.
*   **Financial Precision**: Store monetary values (prices, totals, discounts, shipping costs) as `money.Money` (`pkg/money`, backed by `int64` minor/integer units, persisted as `BIGINT`). Avoid `float64` or legacy `DECIMAL` conversions for arithmetic.
    *   `money.Money` implements `json.Marshaler` (encodes as a plain integer, e.g. `25000`) and `sql.Scanner` / `driver.Valuer` (`BIGINT`). Currency is not serialized; decoding always yields `IDR`.
    *   Nullable money columns use `*money.Money`.
*   **Status / Enum Values**: Model statuses as typed `string` constants in `domain/` rather than PostgreSQL `ENUM` types so status additions never require `ALTER TYPE` migrations.
*   **Timestamps & Soft Delete**: Standard audit fields use native standard library types:
    ```go
    type Product struct {
        ID        string      `json:"id"`
        Name      string      `json:"name"`
        Slug      string      `json:"slug"`
        Price     money.Money `json:"price"`
        CreatedAt time.Time   `json:"created_at"`
        UpdatedAt time.Time   `json:"updated_at"`
        DeletedAt *time.Time  `json:"-"`
    }
    ```
*   **Constructors**: Use constructor functions initializing default UUIDs and timestamps:
    ```go
    func NewProduct(name, slug string, price money.Money) *Product {
        now := time.Now()
        return &Product{
            ID:        uuid.NewString(),
            Name:      name,
            Slug:      slug,
            Price:     price,
            CreatedAt: now,
            UpdatedAt: now,
        }
    }
    ```

## 2. GORM Persistence Models (`internal/modules/[module]/infrastructure/`)

*   Define database models in `infrastructure/<entity>_model.go` named `<Entity>Model`.
*   **GORM Tags**: Use explicit lowercase `column:name` tags and PostgreSQL-compatible types:
    ```go
    type ProductModel struct {
        ID        string         `gorm:"column:id;type:uuid;primaryKey"`
        Name      string         `gorm:"column:name;type:varchar(255);not null"`
        Slug      string         `gorm:"column:slug;type:varchar(255);not null"`
        Price     money.Money    `gorm:"column:price;type:bigint;not null"`
        CreatedAt time.Time      `gorm:"column:created_at;not null"`
        UpdatedAt time.Time      `gorm:"column:updated_at;not null"`
        DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;index"`
    }

    func (ProductModel) TableName() string {
        return "products"
    }
    ```
*   **Mappers**: Every model provides bidirectional mapping:
    - `(m *ProductModel) ToDomain() *domain.Product`
    - `FromDomain(p *domain.Product) *ProductModel`
*   **Database Migrations**: Schema changes must be versioned in `migrations/` via `golang-migrate` (see `.agents/skills/db-migration/SKILL.md`). Do NOT use GORM `AutoMigrate`.
