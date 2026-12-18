---
name: go-best-practices
description: >-
  Apply high-performance, robust, and idiomatic Go and GORM best practices.
  Use when writing, refactoring, optimizing database queries, auditing memory allocations,
  or ensuring concurrency safety in Go backend code.
---

# Go & GORM Best Practices Playbook

This skill provides actionable guidelines, patterns, and code checklists for writing high-performance, robust, and memory-efficient backend services using Go, Fiber v3, GORM, and PostgreSQL.

---

## 1. Database & GORM Optimization

### 1.1 Eliminate N+1 Queries (Batch Fetching)
* **Never** issue database queries inside a loop.
* When orchestrating cross-module entities (e.g. attaching User details to a list of Orders), collect IDs, query once with `GetByIDs(ctx, ids)`, and index in an in-memory hash map:
```go
userIDs := make([]string, 0, len(orders))
for _, o := range orders {
    userIDs = append(userIDs, o.UserID)
}

users, err := uc.userRepo.GetByIDs(ctx, uniqueStrings(userIDs))
if err != nil {
    return nil, fmt.Errorf("failed to fetch users: %w", err)
}

userMap := make(map[string]*userdomain.User, len(users))
for _, u := range users {
    userMap[u.ID] = u
}
```

### 1.2 Bulk Insert with `CreateInBatches`
* Do not call `db.Create(&singleItem)` in a loop.
* Use `CreateInBatches` with a batch size of 100–500:
```go
if err := r.db.WithContext(ctx).CreateInBatches(items, 100).Error; err != nil {
    return fmt.Errorf("failed to bulk insert items: %w", err)
}
```

### 1.3 Selective Projection (`SELECT`)
* Never do `SELECT *` on tables with large columns (`TEXT`, `JSONB`).
* Explicitly select only necessary fields using `.Select(...)`.

### 1.4 Database Indexing Conventions
* Add explicit GORM index tags / migration indexes for frequently filtered, sorted, or joined columns.
* Align composite index column order with query predicates.
* Always index `deleted_at` (or use partial indexes `WHERE deleted_at IS NULL`) for soft-deleted tables.

### 1.5 Safe Atomic Transactions
* Always use `trx.Manager` / `db.Transaction(...)` for multi-table updates (e.g. order checkout + inventory deduction + movement log).

### 1.6 Mandatory Context & Cancellation
* Every GORM call **must** chain `.WithContext(ctx)` (or route through `trx.GetDB(ctx, r.db)`).

---

## 2. Go Memory & CPU Optimization

### 2.1 Slice & Map Pre-allocation
* Always specify capacity when size is known or estimable (`make([]T, 0, n)`, `make(map[K]V, n)`).

### 2.2 Efficient String Concatenation
* For loops or multiple concatenations, use `strings.Builder` with `Grow`.

### 2.3 Pointer vs Value Semantics
* Small structs (`<= 64` bytes): pass by value.
* Large structs & mutated state: pass by pointer.
* Never pass `*[]T` or `*map[K]V` unless mutating the header itself.

### 2.4 Struct Field Alignment
* Group large/pointer/64-bit fields before smaller fields (`int32`, `uint8`, `bool`) on high-volume structs.

---

## 3. Concurrency & Goroutine Safety

### 3.1 Goroutine Panic Recovery
* Any background goroutine spawned outside the HTTP lifecycle **must** include `defer recover()` and structured Zap logging.

### 3.2 Structured Concurrency with `errgroup`
* Prefer `golang.org/x/sync/errgroup` with `WithContext` over uncoordinated goroutines.

### 3.3 Channel Safety & Timeouts
* Always guard channel reads/writes with `select` and `ctx.Done()`.

---

## 4. Defensive Coding & Error Semantics

### 4.1 Sentinel Errors & Wrapping
* Define domain errors as package-level sentinels and wrap technical errors with `%w`.

### 4.2 Never Swallow Errors
* Never write `_ = fn()` in business logic; handle, log, or bubble up errors.

### 4.3 Financial Precision (Never Float for Money)
* **Never** use `float32` or `float64` for money, prices, discounts, or order totals.
* Use `money.Money` from `github.com/bagusyanuar/kedai-mpasi-be-v2/pkg/money` persisted as `BIGINT`.

---

## 5. Review Checklist
- [ ] Are all GORM calls chained with `.WithContext(ctx)`?
- [ ] Are all loops free from database queries (no N+1)?
- [ ] Are slices and maps initialized with `make(..., 0, capacity)`?
- [ ] Are all foreign keys and filtered columns indexed properly?
- [ ] Does any newly spawned goroutine have `defer recover()`?
- [ ] Are database errors mapped to domain sentinel errors?
- [ ] Is input validation handled at the delivery DTO layer before usecase execution?
- [ ] Are all monetary calculations using `money.Money` rather than float?
