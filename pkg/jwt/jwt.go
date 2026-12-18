package jwt

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var (
	ErrInvalidToken  = errors.New("invalid or expired token")
	ErrInvalidSecret = errors.New("jwt secret is required")
	ErrTokenExpired  = errors.New("token has expired")
	ErrInvalidMethod = errors.New("unexpected signing method")
)

// Claims represents the JWT payload.
type Claims struct {
	UserID string `json:"user_id,omitempty"`
	Email  string `json:"email,omitempty"`
	Name   string `json:"name,omitempty"`
	Role   string `json:"role,omitempty"`
	RoleID string `json:"role_id,omitempty"`
	jwt.RegisteredClaims
}

// TokenPayload carries claims to be embedded into newly issued JWT tokens.
type TokenPayload struct {
	UserID   string
	Email    string
	Name     string
	Role     string
	RoleID   string
	Duration time.Duration
}

// Manager handles HMAC-SHA256 (HS256) JWT creation and validation.
type Manager struct {
	secret   []byte
	issuer   string
	audience string
}

// NewManager creates a new HS256 JWT Manager.
func NewManager(secret, issuer, audience string) *Manager {
	return &Manager{
		secret:   []byte(secret),
		issuer:   issuer,
		audience: audience,
	}
}

// GenerateToken issues a signed HS256 JWT token based on the provided payload and duration.
func (m *Manager) GenerateToken(p TokenPayload) (string, error) {
	if len(m.secret) == 0 {
		return "", ErrInvalidSecret
	}

	now := time.Now()
	claims := Claims{
		UserID: p.UserID,
		Email:  p.Email,
		Name:   p.Name,
		Role:   p.Role,
		RoleID: p.RoleID,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    m.issuer,
			Audience:  jwt.ClaimStrings{m.audience},
			Subject:   p.UserID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(p.Duration)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(m.secret)
}

// ParseToken validates and extracts claims from an HS256 token string.
func (m *Manager) ParseToken(tokenString string) (*Claims, error) {
	if len(m.secret) == 0 {
		return nil, ErrInvalidSecret
	}

	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (any, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("%w: %v", ErrInvalidMethod, t.Header["alg"])
		}
		return m.secret, nil
	})

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrTokenExpired
		}
		return nil, ErrInvalidToken
	}

	if !token.Valid {
		return nil, ErrInvalidToken
	}

	if claims.UserID == "" {
		claims.UserID = claims.Subject
	}

	return claims, nil
}
