package middleware

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/herupras/ai-chat-bot/backend/internal/config"
)

const testSecret = "supersecretkey-for-testing-only-32chars"

func testJWTCfg() config.JWTConfig {
	return config.JWTConfig{Secret: testSecret}
}

func makeToken(t *testing.T, claims jwt.Claims, secret string) string {
	t.Helper()
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := tok.SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("failed to sign token: %v", err)
	}
	return signed
}

func validAccessToken(t *testing.T) string {
	t.Helper()
	return makeToken(t, authClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   uuid.New().String(),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
		TenantID: uuid.New().String(),
		Email:    "user@example.com",
		Roles:    []string{"admin"},
		Type:     "access",
	}, testSecret)
}

func refreshToken(t *testing.T) string {
	t.Helper()
	return makeToken(t, authClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   uuid.New().String(),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(7 * 24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
		TenantID: uuid.New().String(),
		Email:    "user@example.com",
		Roles:    []string{"admin"},
		Type:     "refresh",
	}, testSecret)
}

func expiredToken(t *testing.T) string {
	t.Helper()
	return makeToken(t, authClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   uuid.New().String(),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-1 * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(time.Now().Add(-2 * time.Minute)),
		},
		TenantID: uuid.New().String(),
		Email:    "user@example.com",
		Roles:    []string{},
		Type:     "access",
	}, testSecret)
}

func wrongSecretToken(t *testing.T) string {
	t.Helper()
	return makeToken(t, authClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   uuid.New().String(),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
		TenantID: uuid.New().String(),
		Email:    "user@example.com",
		Roles:    []string{},
		Type:     "access",
	}, "wrong-secret-key-that-does-not-match-anything")
}

func newMiddlewareTestApp(cfg config.JWTConfig) *fiber.App {
	app := fiber.New()
	app.Use(NewAuthMiddleware(cfg))
	app.Get("/protected", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"auth_user_id": c.Locals("auth_user_id"),
			"tenant_id":    c.Locals("tenant_id"),
			"email":        c.Locals("email"),
		})
	})
	return app
}

func TestAuthMiddleware(t *testing.T) {
	cfg := testJWTCfg()

	tests := []struct {
		name            string
		authHeader      string
		wantStatus      int
	}{
		{
			name:       "valid bearer token",
			authHeader: fmt.Sprintf("Bearer %s", validAccessToken(t)),
			wantStatus: http.StatusOK,
		},
		{
			name:       "missing authorization header",
			authHeader: "",
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "malformed header - no bearer prefix",
			authHeader: validAccessToken(t),
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "malformed header - wrong scheme",
			authHeader: fmt.Sprintf("Basic %s", validAccessToken(t)),
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "expired token",
			authHeader: fmt.Sprintf("Bearer %s", expiredToken(t)),
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "wrong signing secret",
			authHeader: fmt.Sprintf("Bearer %s", wrongSecretToken(t)),
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "refresh token rejected",
			authHeader: fmt.Sprintf("Bearer %s", refreshToken(t)),
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "completely invalid token string",
			authHeader: "Bearer not.a.jwt",
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "empty token after bearer",
			authHeader: "Bearer ",
			wantStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := newMiddlewareTestApp(cfg)

			req := httptest.NewRequest(http.MethodGet, "/protected", nil)
			if tt.authHeader != "" {
				req.Header.Set("Authorization", tt.authHeader)
			}

			resp, err := app.Test(req, -1)
			if err != nil {
				t.Fatalf("failed to execute request: %v", err)
			}
			if resp.StatusCode != tt.wantStatus {
				t.Fatalf("expected status %d, got %d", tt.wantStatus, resp.StatusCode)
			}
		})
	}
}

func TestAuthMiddleware_LocalsPopulated(t *testing.T) {
	cfg := testJWTCfg()
	tenantID := uuid.New()
	userID := uuid.New()

	token := makeToken(t, authClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID.String(),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
		TenantID: tenantID.String(),
		Email:    "user@example.com",
		Roles:    []string{"admin", "user"},
		Type:     "access",
	}, testSecret)

	var capturedLocals struct {
		AuthUserID string
		TenantID   string
		Email      string
		Roles      []string
	}

	app := fiber.New()
	app.Use(NewAuthMiddleware(cfg))
	app.Get("/protected", func(c *fiber.Ctx) error {
		capturedLocals.AuthUserID = c.Locals("auth_user_id").(string)
		capturedLocals.TenantID = c.Locals("tenant_id").(string)
		capturedLocals.Email = c.Locals("email").(string)
		capturedLocals.Roles = c.Locals("roles").([]string)
		return c.SendStatus(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("failed to execute request: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	if capturedLocals.AuthUserID != userID.String() {
		t.Errorf("expected auth_user_id %s, got %s", userID.String(), capturedLocals.AuthUserID)
	}
	if capturedLocals.TenantID != tenantID.String() {
		t.Errorf("expected tenant_id %s, got %s", tenantID.String(), capturedLocals.TenantID)
	}
	if capturedLocals.Email != "user@example.com" {
		t.Errorf("expected email user@example.com, got %s", capturedLocals.Email)
	}
	if len(capturedLocals.Roles) != 2 {
		t.Errorf("expected 2 roles, got %d", len(capturedLocals.Roles))
	}
}
