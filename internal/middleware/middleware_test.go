package middleware_test

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"

	"github.com/bagusyanuar/kedai-mpasi-be-v2/internal/middleware"
	"github.com/bagusyanuar/kedai-mpasi-be-v2/pkg/contextutil"
	"github.com/bagusyanuar/kedai-mpasi-be-v2/pkg/jwt"
)

func TestAuthAndRequireRolesMiddleware(t *testing.T) {
	mgr := jwt.NewManager("test-secret", "iss", "aud")

	memberToken, err := mgr.GenerateToken(jwt.TokenPayload{
		UserID:   "usr-member",
		Role:     "MEMBER",
		Duration: time.Hour,
	})
	assert.NoError(t, err)

	adminToken, err := mgr.GenerateToken(jwt.TokenPayload{
		UserID:   "usr-admin",
		Role:     "ADMIN",
		Duration: time.Hour,
	})
	assert.NoError(t, err)

	devToken, err := mgr.GenerateToken(jwt.TokenPayload{
		UserID:   "usr-dev",
		Role:     "DEVELOPER",
		Duration: time.Hour,
	})
	assert.NoError(t, err)

	app := fiber.New()
	app.Get("/admin-only", middleware.Auth(mgr), middleware.RequireRoles("ADMIN"), func(c fiber.Ctx) error {
		return c.SendString(contextutil.MustGetUserID(c))
	})

	// Missing Authorization header -> 401
	resp, err := app.Test(httptest.NewRequest("GET", "/admin-only", nil))
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusUnauthorized, resp.StatusCode)

	// Insufficient role -> 403
	reqMember := httptest.NewRequest("GET", "/admin-only", nil)
	reqMember.Header.Set("Authorization", "Bearer "+memberToken)
	resp, err = app.Test(reqMember)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusForbidden, resp.StatusCode)

	// Allowed ADMIN role -> 200
	reqAdmin := httptest.NewRequest("GET", "/admin-only", nil)
	reqAdmin.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err = app.Test(reqAdmin)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)

	// DEVELOPER bypass -> 200
	reqDev := httptest.NewRequest("GET", "/admin-only", nil)
	reqDev.Header.Set("Authorization", "Bearer "+devToken)
	resp, err = app.Test(reqDev)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)
}
