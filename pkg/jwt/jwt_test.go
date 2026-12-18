package jwt_test

import (
	"testing"
	"time"

	"github.com/bagusyanuar/kedai-mpasi-be-v2/pkg/jwt"
	"github.com/stretchr/testify/assert"
)

func TestJWTManager(t *testing.T) {
	mgr := jwt.NewManager("test-secret-key", "kedai-mpasi-api", "kedai-mpasi-clients")

	token, err := mgr.GenerateToken(jwt.TokenPayload{
		UserID:   "usr-123",
		Email:    "member@example.com",
		Name:     "Siti",
		Role:     "MEMBER",
		Duration: time.Hour,
	})
	assert.NoError(t, err)
	assert.NotEmpty(t, token)

	claims, err := mgr.ParseToken(token)
	assert.NoError(t, err)
	assert.Equal(t, "usr-123", claims.UserID)
	assert.Equal(t, "MEMBER", claims.Role)

	_, err = mgr.ParseToken("invalid.token.value")
	assert.ErrorIs(t, err, jwt.ErrInvalidToken)
}
