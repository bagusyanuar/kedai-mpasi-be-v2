---
name: go-security-audit
description: >-
  Audit and harden Go backend applications against security vulnerabilities.
  Use when reviewing endpoints for OWASP Top 10, SQL injection risks, sensitive data exposure in logs,
  JWT authentication hardening, and CORS/security headers.
---

# Go Security Audit & API Hardening Playbook

This skill provides security guidelines, defensive patterns, and an audit checklist based on the OWASP API Security Top 10 to ensure production-grade security for Go backend services.

---

## 1. Injection Prevention (SQLi & Command Injection)

### 1.1 Parameterized Queries Only
* **Fatal Mistake**: String concatenation or `fmt.Sprintf` in SQL / GORM conditions:
  ```go
  // FORBIDDEN:
  db.Where("email = '" + req.Email + "'")
  ```
* **Correct**: Always use placeholder arguments (`?`):
  ```go
  db.WithContext(ctx).Where("email = ?", req.Email).First(&user)
  ```

### 1.2 Dynamic `ORDER BY` Whitelisting
* GORM does not parameterize `.Order(...)` clauses. Always validate sort keys against a strict whitelist:
  ```go
  var allowedSorts = map[string]string{
      "name":        "name ASC",
      "-name":       "name DESC",
      "created_at":  "created_at ASC",
      "-created_at": "created_at DESC",
  }

  sortBy := "created_at DESC"
  if order, ok := allowedSorts[c.Query("sort")]; ok {
      sortBy = order
  }
  db.Order(sortBy)
  ```

---

## 2. Sensitive Data & Log Sanitization

* **Never** log passwords, JWT tokens, reset tokens, or raw `Authorization` headers in Zap logs.
* Never return domain entities containing `PasswordHash` directly in HTTP responses; always map to explicit Response DTOs.

---

## 3. Authentication & JWT Security

* **Timing-Attack Safe Comparison**: Use `crypto/subtle.ConstantTimeCompare` when comparing secret tokens, verification codes, or webhook signatures.
* **Algorithm Validation**: Explicitly verify that parsed JWTs use the expected signing method (`HS256` or `RS256`) and reject `alg: "none"`.
* **Refresh Token Cookies**: When issuing refresh tokens to web clients via cookies, set `HTTPOnly: true`, `Secure: cfg.AppEnv == "production"`, and `SameSite: "Lax"` or `"Strict"`.
* **Role & Ownership Enforcement**: Verify not only role (`member`, `reseller`, `admin`), but also resource ownership (e.g. a `member` can only read/pay/update their own orders and addresses, never another member's).

---

## 4. Middleware & Network Defense

* Apply rate limiting (`limiter.New(...)`) on `/auth/login`, `/auth/register`, `/auth/request-reset-password`, and `/auth/reset-password`.
* Never use `AllowOrigins: "*"` in production when `AllowCredentials: true` is enabled.

---

## 5. Security Audit Checklist

- [ ] Are all database query parameters bound with `?` (no string formatting)?
- [ ] Are dynamic `ORDER BY` columns validated against a strict whitelist?
- [ ] Are passwords hashed with bcrypt (`pkg/password`) with adequate cost?
- [ ] Are sensitive fields (passwords, tokens, PII) excluded from logs and response DTOs?
- [ ] Are member/reseller endpoints checking resource ownership (`user_id` / `member_id` / `reseller_id`)?
- [ ] Are authentication endpoints protected with rate limiting?
- [ ] Are refresh token cookies marked `HttpOnly`, `Secure`, and `SameSite`?
