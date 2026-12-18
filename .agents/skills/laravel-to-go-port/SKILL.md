---
name: laravel-to-go-port
description: >-
  Port a domain or feature from the legacy Laravel backend (../kedai-mpasi-be-legacy)
  into Clean Architecture Go in this repository while upgrading schema/HTTP conventions
  cleanly for PostgreSQL and v2 API standards. Use whenever migrating a legacy module,
  endpoint, or workflow from kedai-mpasi-be-legacy.
---

# Laravel-to-Go Rewrite Playbook

This skill guides porting a module or endpoint from `../kedai-mpasi-be-legacy` into `kedai-mpasi-be-v2` without losing business rules while keeping v2 clean and idiomatic.

## Step 1: Inspect the Legacy Source First
Before writing Go code, locate and read all relevant legacy artifacts in `../kedai-mpasi-be-legacy`:
1. **Routes**: `routes/api.php` (identify public, `member`, `reseller`, and `admin` endpoints + middleware).
2. **Migrations & Models**: `database/migrations/*` and `app/Models/*` (table columns, foreign keys, soft deletes, pivot tables, status values).
3. **Controllers, Requests & Resources**: `app/Http/Controllers/**`, `app/Http/Requests/**`, `app/Services/**`, `app/Http/Resources/**`.
4. **Tests / Docs**: Check `tests/**` and `docs/**` for edge cases or business assumptions.

## Step 2: Apply Controlled v2 Upgrades (Keep Business Logic Faithful)
Preserve the core business workflow, state transitions, and validation intent, while applying these v2 improvements:
1. **Database (MySQL -> PostgreSQL)**:
   - Keep `UUID` primary keys (`type:uuid`).
   - Convert legacy `DECIMAL(15,2)` money fields to `BIGINT` (`money.Money` / `int64`) unless fractional precision is explicitly required.
   - Convert legacy MySQL `ENUM(...)` columns to `VARCHAR(50)` with PostgreSQL `CHECK (...)` constraints and typed `string` constants in `domain/`.
   - Use `TIMESTAMPTZ` for all timestamps (`created_at`, `updated_at`, `deleted_at`).
2. **HTTP & REST Cleanup**:
   - Normalize legacy `POST /{id}` update routes (e.g. `group-age`, `category`, `dish-type`) to `PUT /{id}` or `PATCH /{id}`.
   - Use standardized `pkg/response` envelopes and `response.ValidateOrFail` (`400 INVALID_BODY`, `422 VALIDATION_ERROR`).
   - Register static routes (`/lookup`, `/best-seller`) BEFORE parameterized routes (`/:id`, `/:slug`).
3. **Architecture**:
   - Split fat Laravel controllers into `domain/`, `usecase/`, `infrastructure/`, `delivery/`.
   - Replace Eloquent `with(...)` cross-module relations with usecase-level composition + batch fetching (`GetByIDs`).
   - Wrap multi-step stock/order/payment updates in `trx.Manager.Execute(ctx, ...)`.

## Step 3: Scaffold & Implement via Project Standards
1. Follow `.agents/skills/go-module-generator/SKILL.md` for the 4-layer module structure and `migrations/`.
2. Write unit tests for usecases and HTTP handlers using `.agents/skills/go-test-generator/SKILL.md`.
3. Update `docs/legacy-module-map.md` status for the ported module when complete.

## Step 4: Verify Before Finishing
- Run `go vet ./...` and `go test -race ./...`.
- Verify `go build ./cmd/api` (when `cmd/api` exists).
- Confirm no legacy business rule (role guard, stock check, discount rule, state transition) was accidentally dropped.
