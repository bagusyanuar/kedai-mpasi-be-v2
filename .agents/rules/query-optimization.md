---
trigger: model_decision
description: Apply when writing or refactoring GORM database queries, pagination, batch fetching (GetByIDs), selective column projection, or context propagation.
---

# Query Optimization Guidelines

Guidelines for high-performance GORM database interactions with PostgreSQL.

## 1. Avoid N+1 Queries (Batch Fetching)
*   **NEVER** query related records in a loop (N+1 queries).
*   For cross-module relations, collect foreign IDs in a slice, call `GetByIDs(ctx, ids)` once, and build an in-memory map:
    ```go
    // In Usecase:
    userIDs := make([]string, 0, len(orders))
    for _, o := range orders {
        userIDs = append(userIDs, o.UserID)
    }
    users, err := uc.userRepo.GetByIDs(ctx, unique(userIDs))
    userMap := toMap(users)
    ```

## 2. Mandatory Pagination & Scopes
*   List endpoints **MUST** use pagination. Never return unbounded result sets (`SELECT * FROM table`).
*   Delivery parses params with `response.ParsePagination(c)`, which returns a framework-free `pagination.Params` (`pkg/pagination`) clamping `page`, `per_page` (default 20, max 100), `sort_by`, and `sort_order`.
*   Repositories apply them with `gormscope.Paginate(params)` and `gormscope.Sort(params, defaultSort, allowedColumns)`. `Sort` only accepts whitelisted keys (GORM does not parameterize `ORDER BY`).
*   Count with the **same filters** as the page query, and reuse the filtered query only through `Session(&gorm.Session{})` so `Count` state does not leak into `Find`:
    ```go
    var userSortColumns = map[string]string{"name": "name", "created_at": "created_at"}

    func (r *userRepository) List(ctx context.Context, filter domain.UserFilter, params pagination.Params) ([]*domain.User, int64, error) {
        base := trx.GetDB(ctx, r.db).Model(&UserModel{}).
            Scopes(gormscope.FilterLike("name", filter.Search))

        var total int64
        if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
            return nil, 0, fmt.Errorf("count users: %w", err)
        }

        var models []UserModel
        err := base.Session(&gorm.Session{}).
            Select("id", "email", "name", "is_active", "created_at", "updated_at").
            Scopes(gormscope.Sort(params, "created_at DESC", userSortColumns), gormscope.Paginate(params)).
            Find(&models).Error
        if err != nil {
            return nil, 0, fmt.Errorf("list users: %w", err)
        }
        // map models -> domain via ToDomain()
    }
    ```

## 3. Explicit Column Selection
*   Avoid `SELECT *`. Explicitly specify columns needed using `.Select("id", "name", "price", ...)` to reduce memory allocation and database I/O.

## 4. Context Propagation
*   Always obtain the DB handle via `trx.GetDB(ctx, r.db)` (it applies `.WithContext(ctx)` and joins an active transaction). Never call `r.db` directly in repository methods.
*   If an HTTP client disconnects or times out, the database query will be promptly aborted.
