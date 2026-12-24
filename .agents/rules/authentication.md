---
trigger: model_decision
description: Apply when implementing or reviewing JWT access/refresh tokens, bcrypt password hashing, auth middlewares, or role/permission guards.
---

# Authentication & Security Rules

Guidelines for JWT authentication, refresh token handling, password hashing, and route protection.

## 1. Token & Session Strategy

### A. Access & Refresh Tokens (JWT)
*   **Access Token**: Short-lived JWT signed with an explicit algorithm (`HS256` or `RS256`, configured via `pkg/jwt`), carrying `user_id`, `email`, and `role` claims. Always reject tokens with `alg: "none"` or mismatched signing methods.
*   **Refresh Token**: Long-lived token backed by revocable `refresh_tokens` records (hashed in PostgreSQL) so sessions can be rotated and revoked on logout or password reset.
*   **Web Clients (Backoffice / Storefront)**: Deliver refresh tokens via `HttpOnly`, `Secure` (in production), `SameSite=Lax` (or `Strict`) cookies when cookie mode is enabled.
*   **Password Reset Tokens**: Short-lived single-use reset tokens validated with constant-time comparison (`crypto/subtle`) or hashed lookup, invalidated immediately after use.

### B. Password Security
*   Always hash passwords with **bcrypt** (`pkg/password`) with an adequate cost factor (at least 10–12).
*   Never store or log plaintext passwords or expose `password_hash` in any DTO or response.

## 2. Route Protection & Authorization Middleware
*   Use `middleware.Auth(jwtManager)` to protect authenticated endpoints (`/api/v1/profile`, `/api/v1/orders`, `/api/v1/reseller/...`, `/api/v1/admin/...`).
*   Retrieve authenticated user metadata cleanly via `pkg/contextutil` (`contextutil.GetUserID(c)`, `contextutil.GetUserEmail(c)`, `contextutil.GetUserRole(c)`).
*   Enforce role guards with `middleware.RequireRoles(...)` separating public catalog routes, `member` routes, `reseller` routes, and `admin` backoffice routes. Role values are lowercase (`developer`, `admin`, `reseller`, `member`); matching is case-insensitive and `developer` bypasses all role guards.
*   **Not yet implemented**: `middleware.RequirePermission(...)` (fine-grained permissions). It is planned together with the `role` module (Phase 1). Do not reference it in code until it exists in `internal/middleware/`.
