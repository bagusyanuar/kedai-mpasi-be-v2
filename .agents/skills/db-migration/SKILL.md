---
name: db-migration
description: >-
  Manage production-grade database schema migrations, SQL up/down scripts,
  zero-downtime schema evolution, and safe PostgreSQL indexing.
  Use when adding, altering, or dropping database tables, indexes, and columns.
---

# Production Database Migration Playbook

This skill outlines the standard operating procedure for database schema versioning, writing robust PostgreSQL SQL up/down migrations, and applying zero-downtime database updates.

---

## 1. GORM AutoMigrate vs. Production Migrations

* **Production & Team Standard**: **NEVER** rely on GORM `AutoMigrate` in production. It cannot safely delete columns, does not handle column renames cleanly, cannot apply non-blocking index creation, and cannot be rolled back.
* **Standard**: Version-controlled raw SQL files in `migrations/` managed by `golang-migrate`.

---

## 2. Migration File Conventions

All migration files are stored in the `migrations/` directory at the project root:

```text
migrations/
├── 000001_create_users_table.up.sql
├── 000001_create_users_table.down.sql
├── 000002_create_orders_table.up.sql
└── 000002_create_orders_table.down.sql
```

### 2.1 File Naming & Structure
* Sequential 6-digit prefix: `000001_`, `000002_`, etc.
* Always create matching `.up.sql` and `.down.sql` pairs.
* The `.down.sql` must cleanly invert every change made in `.up.sql`.

---

## 3. SQL Migration Recipes (PostgreSQL)

### 3.1 Creating a Table (`.up.sql`)
```sql
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(), -- safety net; app constructors generate the UUID
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    role VARCHAR(50) NOT NULL DEFAULT 'member',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL
);

-- Indexes
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_email ON users(email) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_users_deleted_at ON users(deleted_at);
```

### 3.2 Status Columns (Prefer `VARCHAR` + `CHECK` over `ENUM`)
When migrating from legacy MySQL `ENUM(...)` columns, use `VARCHAR(50)` with a `CHECK` constraint so future status additions only require updating the constraint rather than `ALTER TYPE`:
```sql
status VARCHAR(50) NOT NULL DEFAULT 'created'
    CHECK (status IN ('created', 'pending', 'paid', 'processed', 'out_for_delivery', 'finished', 'cancelled'))
```

### 3.3 Inverting the Table (`.down.sql`)
```sql
DROP TABLE IF EXISTS users CASCADE;
```

---

## 4. Zero-Downtime Migration Principles

* **Adding NOT NULL columns**: Add nullable or with `DEFAULT` first, backfill, then apply `SET NOT NULL`.
* **Renaming columns**: Use Expand-and-Contract across releases rather than direct `RENAME COLUMN` on live traffic.
* **Large indexes**: Use `CREATE INDEX CONCURRENTLY IF NOT EXISTS ...` outside transactions on large live tables.

---

## 5. Migration Execution via CLI & Makefile

```bash
# Generate new migration files
migrate create -ext sql -dir migrations -seq create_products_table

# Run all pending migrations
migrate -path migrations -database "$DATABASE_URL" up

# Rollback the last migration
migrate -path migrations -database "$DATABASE_URL" down 1

# Check current migration version
migrate -path migrations -database "$DATABASE_URL" version
```

---

## 6. Migration Review Checklist

- [ ] Does every `.up.sql` file have a corresponding `.down.sql` file?
- [ ] Is every `.down.sql` idempotent (`DROP TABLE IF EXISTS`, `DROP INDEX IF EXISTS`)?
- [ ] Are UUID primary keys, `BIGINT` money columns, and `TIMESTAMPTZ` columns formatted consistently?
- [ ] Are soft-delete queries protected with partial indexes (`WHERE deleted_at IS NULL`)?
- [ ] Are legacy MySQL `ENUM` columns converted to `VARCHAR` + `CHECK` constraints?
