# Kedai MPASI Backend v2: Clean Architecture & DDD Guidelines

Kedai MPASI Backend v2 is a Go rewrite of the legacy Laravel application (`../kedai-mpasi-be-legacy`), built with **Go (1.26+)**, **Fiber v3**, **GORM (PostgreSQL)**, **Viper**, and **Uber Zap**.

> **Rewrite Context (Laravel/MySQL -> Go/PostgreSQL):**
> - **Fresh v2 Backend & Schema**: Both backend and frontend are being rewritten cleanly on a fresh PostgreSQL database. Keep business logic and workflows faithful to the legacy app while cleaning up schema and REST inconsistencies.
> - **Legacy Reference**: Inspect `../kedai-mpasi-be-legacy` (`routes/api.php`, `routes/web.php`, `app/`, `database/migrations/`) before porting any domain. See [docs/legacy-module-map.md](docs/legacy-module-map.md) for the module inventory and rewrite sequence.

## Architecture Overview

```text
├── cmd
│   └── api
│       └── main.go                 # Entry point: process lifecycle only (signals, graceful shutdown)
├── internal
│   ├── bootstrap                   # Central DI wiring: Repository -> Usecase -> Handler, per module
│   ├── config                      # Application configuration (.env, database setup with Viper)
│   ├── middleware                  # Fiber middlewares (Auth, RBAC, Logger, CORS, Recovery)
│   └── modules                     # Domain/Context separation (DDD)
│       └── [module_name]           # e.g., auth, user, role, product, inventory, order, reseller
│           ├── domain              # Layer 1: Core Business (Entities, Repo Interfaces, Errors)
│           ├── usecase             # Layer 2: Application Business Rules & DTOs
│           ├── infrastructure      # Layer 3: GORM implementation, External APIs
│           └── delivery            # Layer 4: Fiber HTTP Handlers & Routes
├── pkg                             # Standardized shared utilities (ptr, pagination, validator, response, jwt, money, trx, etc.)
└── migrations                      # Raw SQL up/down migrations (PostgreSQL)
```

## Critical Agent Instructions

Whenever you are writing, refactoring, or generating code in this repository:
1. **Follow the Rules in `.agents/rules/`**: Read and strictly adhere to all guidelines.
2. **Language Standard**: Keep `AGENTS.md`, `.agents/rules/**`, `.agents/skills/**`, and code comments/docs strictly in **English**.
3. **Domain Layer Independence**: The `domain/` layer must NEVER import `github.com/gofiber/fiber/v3` or `gorm.io/gorm`. It must only contain pure Go domain models, interfaces, and sentinel errors.
4. **Cross-Module Boundaries**: NEVER use cross-module GORM relations or `Preload()` across modules. Usecases must depend on foreign repository interfaces and use minimal summary DTOs with batch fetching (`GetByIDs`).
5. **Use Skill for Legacy Porting**: When migrating a module or endpoint from `../kedai-mpasi-be-legacy`, execute according to `.agents/skills/laravel-to-go-port/SKILL.md`.
6. **Use Skill for New Modules**: When scaffolding a new module or feature, execute according to `.agents/skills/go-module-generator/SKILL.md`.
7. **Use Skill for Commits**: When asked to commit changes or create commit messages, execute according to `.agents/skills/conventional-commit/SKILL.md`.
8. **Use Skill for Best Practices & Optimization**: When writing, refactoring, or optimizing database queries, concurrency, or memory, execute according to `.agents/skills/go-best-practices/SKILL.md`.
9. **Use Skill for Tests**: When writing unit or HTTP delivery tests, execute according to `.agents/skills/go-test-generator/SKILL.md`.
10. **Use Skill for Database Migrations**: When altering database schemas or writing SQL migrations, execute according to `.agents/skills/db-migration/SKILL.md`.
11. **Use Skill for API Docs**: When documenting API endpoints or generating Swagger/OpenAPI docs, execute according to `.agents/skills/api-docs-generator/SKILL.md`.
12. **Use Skill for Security**: When performing security audits or hardening endpoints, execute according to `.agents/skills/go-security-audit/SKILL.md`.
13. **Use Skill for Observability**: When implementing health checks, probes, or metrics, execute according to `.agents/skills/observability-health/SKILL.md`.
14. **Use Skill for Shared Utilities (`pkg/`)**: When implementing, refactoring, or consuming utilities, filters, scopes, transactions, or context claims, execute according to `.agents/skills/go-pkg-utils/SKILL.md`.
15. **Financial Precision**: All prices, taxes, discounts, shipping costs, and monetary amounts MUST use `money.Money` (`pkg/money`) stored as `BIGINT` in PostgreSQL. Never use `float32`/`float64` for currency calculations.
16. **PostgreSQL Status Columns**: Do NOT recreate legacy MySQL `ENUM(...)` columns as PostgreSQL `ENUM` types. Use `VARCHAR(50)` + `CHECK (...)` constraints in SQL migrations and typed `string` constants in `domain/`.
17. **RBAC & Lookup Endpoints**: Strictly adhere to `.agents/rules/rbac-lookup.md`. Decouple administrative CRUD endpoints (`GET /api/v1/admin/<entities>`) from lightweight operational lookup endpoints (`GET /api/v1/<entities>/lookup`), and always register static routes before parameterized routes (`/:id`, `/:slug`).
18. **No Automatic Docker Commands**: NEVER automatically run Docker or Docker Compose commands (`docker ps`, `docker-compose up/down`, etc.) during task execution. Container and Docker daemon management is handled entirely by the user.

## Skills Index

- [laravel-to-go-port](.agents/skills/laravel-to-go-port/SKILL.md): Porting legacy Laravel modules from `../kedai-mpasi-be-legacy` to Go v2.
- [go-module-generator](.agents/skills/go-module-generator/SKILL.md): Scaffolding Clean Architecture + DDD modules.
- [go-pkg-utils](.agents/skills/go-pkg-utils/SKILL.md): Cookbook and recipes for shared utilities in `pkg/`.
- [conventional-commit](.agents/skills/conventional-commit/SKILL.md): Standardized git commit messages with domain scope and changelog.
- [go-best-practices](.agents/skills/go-best-practices/SKILL.md): GORM query optimization, memory preallocation, and concurrency safety.
- [go-test-generator](.agents/skills/go-test-generator/SKILL.md): Table-driven unit tests, repository mocking, and Fiber handler tests.
- [db-migration](.agents/skills/db-migration/SKILL.md): Production SQL up/down migrations and safe PostgreSQL indexing.
- [api-docs-generator](.agents/skills/api-docs-generator/SKILL.md): Swaggo annotations and interactive OpenAPI documentation.
- [go-security-audit](.agents/skills/go-security-audit/SKILL.md): OWASP checklist, SQLi prevention, and log sanitization.
- [observability-health](.agents/skills/observability-health/SKILL.md): Liveness/readiness probes and health instrumentation.

## Rules & Documentation Index

- [architecture.md](.agents/rules/architecture.md): Directory Structure, Layers, Dependency Inversion, and Cross-Module Composition.
- [naming-convention.md](.agents/rules/naming-convention.md): Naming rules across all layers.
- [error-handling.md](.agents/rules/error-handling.md): Sentinel errors, wrapping, and HTTP status mapping.
- [data-modeling.md](.agents/rules/data-modeling.md): Entity/schema conventions (UUID PKs, `BIGINT` money, `VARCHAR` status, timestamps).
- [query-optimization.md](.agents/rules/query-optimization.md): Avoiding N+1, pagination, column projection, and context propagation.
- [logging.md](.agents/rules/logging.md): Structured logging with Zap.
- [response.md](.agents/rules/response.md): Standardized JSON response envelope (`pkg/response`).
- [validation.md](.agents/rules/validation.md): DTO validation conventions using `pkg/validator` + `response.ValidateOrFail`.
- [authentication.md](.agents/rules/authentication.md): JWT access/refresh token pattern, password hashing, and middleware protection.
- [rbac-lookup.md](.agents/rules/rbac-lookup.md): Decoupling administrative CRUD from lookup endpoints and Fiber v3 route ordering.
- [tooling.md](.agents/rules/tooling.md): Tooling policy prohibiting automatic Docker commands.
- [graphify.md](.agents/rules/graphify.md): Always-on rule to consult `graphify-out/` knowledge graph when present.
- [legacy-module-map.md](docs/legacy-module-map.md): Module inventory and rewrite roadmap from `../kedai-mpasi-be-legacy`.
