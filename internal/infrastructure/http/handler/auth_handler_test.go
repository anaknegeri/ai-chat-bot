package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	appdto "github.com/herupras/ai-chat-bot/backend/internal/application/dto"
	domainrepos "github.com/herupras/ai-chat-bot/backend/internal/domain/repositories"
)

type mockAuthService struct {
	loginFn        func(ctx context.Context, tenantID uuid.UUID, req appdto.LoginRequest) (*appdto.LoginResponse, error)
	refreshTokenFn func(ctx context.Context, refreshToken string) (*appdto.LoginResponse, error)
}

func (m *mockAuthService) Login(ctx context.Context, tenantID uuid.UUID, req appdto.LoginRequest) (*appdto.LoginResponse, error) {
	if m.loginFn != nil {
		return m.loginFn(ctx, tenantID, req)
	}
	return nil, domainrepos.ErrInvalidCredentials
}

func (m *mockAuthService) RefreshToken(ctx context.Context, refreshToken string) (*appdto.LoginResponse, error) {
	if m.refreshTokenFn != nil {
		return m.refreshTokenFn(ctx, refreshToken)
	}
	return nil, domainrepos.ErrInvalidCredentials
}

func newAuthTestApp(svc *mockAuthService) *fiber.App {
	app := fiber.New()
	h := NewAuthHandler(svc)
	app.Post("/auth/login", h.Login)
	app.Post("/auth/refresh", h.Refresh)
	return app
}

func successTokenResp() *appdto.LoginResponse {
	return &appdto.LoginResponse{
		AccessToken:  "access.token.here",
		RefreshToken: "refresh.token.here",
		TokenType:    "Bearer",
		ExpiresIn:    900,
	}
}

func doRequest(t *testing.T, app *fiber.App, method, path string, body interface{}, headers map[string]string) *http.Response {
	t.Helper()

	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("failed to encode request body: %v", err)
		}
	}

	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := app.Test(req, int(5*time.Second/time.Millisecond))
	if err != nil {
		t.Fatalf("failed to execute request: %v", err)
	}
	return resp
}

func TestAuthHandler_Login(t *testing.T) {
	tenantID := uuid.New()

	tests := []struct {
		name       string
		body       interface{}
		headers    map[string]string
		mockSvc    *mockAuthService
		wantStatus int
	}{
		{
			name:    "success",
			body:    map[string]string{"email": "user@example.com", "password": "secret"},
			headers: map[string]string{"X-Tenant-ID": tenantID.String()},
			mockSvc: &mockAuthService{
				loginFn: func(_ context.Context, _ uuid.UUID, _ appdto.LoginRequest) (*appdto.LoginResponse, error) {
					return successTokenResp(), nil
				},
			},
			wantStatus: http.StatusOK,
		},
		{
			name:       "missing X-Tenant-ID header",
			body:       map[string]string{"email": "user@example.com", "password": "secret"},
			headers:    map[string]string{},
			mockSvc:    &mockAuthService{},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "invalid tenant ID format",
			body:       map[string]string{"email": "user@example.com", "password": "secret"},
			headers:    map[string]string{"X-Tenant-ID": "not-a-uuid"},
			mockSvc:    &mockAuthService{},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:    "invalid credentials",
			body:    map[string]string{"email": "user@example.com", "password": "wrong"},
			headers: map[string]string{"X-Tenant-ID": tenantID.String()},
			mockSvc: &mockAuthService{
				loginFn: func(_ context.Context, _ uuid.UUID, _ appdto.LoginRequest) (*appdto.LoginResponse, error) {
					return nil, domainrepos.ErrInvalidCredentials
				},
			},
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:    "inactive user",
			body:    map[string]string{"email": "user@example.com", "password": "secret"},
			headers: map[string]string{"X-Tenant-ID": tenantID.String()},
			mockSvc: &mockAuthService{
				loginFn: func(_ context.Context, _ uuid.UUID, _ appdto.LoginRequest) (*appdto.LoginResponse, error) {
					return nil, domainrepos.ErrAuthUserInactive
				},
			},
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:    "internal server error",
			body:    map[string]string{"email": "user@example.com", "password": "secret"},
			headers: map[string]string{"X-Tenant-ID": tenantID.String()},
			mockSvc: &mockAuthService{
				loginFn: func(_ context.Context, _ uuid.UUID, _ appdto.LoginRequest) (*appdto.LoginResponse, error) {
					return nil, domainrepos.ErrAuthUserNotFound
				},
			},
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := newAuthTestApp(tt.mockSvc)
			resp := doRequest(t, app, http.MethodPost, "/auth/login", tt.body, tt.headers)
			if resp.StatusCode != tt.wantStatus {
				t.Fatalf("expected status %d, got %d", tt.wantStatus, resp.StatusCode)
			}
		})
	}
}

func TestAuthHandler_Login_InvalidBody(t *testing.T) {
	tenantID := uuid.New()
	app := newAuthTestApp(&mockAuthService{})

	req := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewBufferString("{invalid json"))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Tenant-ID", tenantID.String())

	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("failed to execute request: %v", err)
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, resp.StatusCode)
	}
}

func TestAuthHandler_Refresh(t *testing.T) {
	tests := []struct {
		name       string
		body       interface{}
		mockSvc    *mockAuthService
		wantStatus int
	}{
		{
			name: "success",
			body: map[string]string{"refresh_token": "valid.refresh.token"},
			mockSvc: &mockAuthService{
				refreshTokenFn: func(_ context.Context, _ string) (*appdto.LoginResponse, error) {
					return successTokenResp(), nil
				},
			},
			wantStatus: http.StatusOK,
		},
		{
			name: "invalid refresh token",
			body: map[string]string{"refresh_token": "bad.token"},
			mockSvc: &mockAuthService{
				refreshTokenFn: func(_ context.Context, _ string) (*appdto.LoginResponse, error) {
					return nil, domainrepos.ErrInvalidCredentials
				},
			},
			wantStatus: http.StatusUnauthorized,
		},
		{
			name: "inactive user on refresh",
			body: map[string]string{"refresh_token": "valid.refresh.token"},
			mockSvc: &mockAuthService{
				refreshTokenFn: func(_ context.Context, _ string) (*appdto.LoginResponse, error) {
					return nil, domainrepos.ErrAuthUserInactive
				},
			},
			wantStatus: http.StatusUnauthorized,
		},
		{
			name: "unexpected error returns 500",
			body: map[string]string{"refresh_token": "valid.refresh.token"},
			mockSvc: &mockAuthService{
				refreshTokenFn: func(_ context.Context, _ string) (*appdto.LoginResponse, error) {
					return nil, domainrepos.ErrAuthUserNotFound
				},
			},
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := newAuthTestApp(tt.mockSvc)
			resp := doRequest(t, app, http.MethodPost, "/auth/refresh", tt.body, nil)
			if resp.StatusCode != tt.wantStatus {
				t.Fatalf("expected status %d, got %d", tt.wantStatus, resp.StatusCode)
			}
		})
	}
}

func TestAuthHandler_Refresh_InvalidBody(t *testing.T) {
	app := newAuthTestApp(&mockAuthService{})

	req := httptest.NewRequest(http.MethodPost, "/auth/refresh", bytes.NewBufferString("{bad json"))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("failed to execute request: %v", err)
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, resp.StatusCode)
	}
}

func TestAuthHandler_Login_ResponseShape(t *testing.T) {
	tenantID := uuid.New()
	app := newAuthTestApp(&mockAuthService{
		loginFn: func(_ context.Context, _ uuid.UUID, _ appdto.LoginRequest) (*appdto.LoginResponse, error) {
			return successTokenResp(), nil
		},
	})

	resp := doRequest(t, app, http.MethodPost, "/auth/login",
		map[string]string{"email": "user@example.com", "password": "secret"},
		map[string]string{"X-Tenant-ID": tenantID.String()},
	)

	var body struct {
		Success bool `json:"success"`
		Data    struct {
			AccessToken  string `json:"access_token"`
			RefreshToken string `json:"refresh_token"`
			TokenType    string `json:"token_type"`
			ExpiresIn    int64  `json:"expires_in"`
		} `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if !body.Success {
		t.Error("expected success=true")
	}
	if body.Data.AccessToken == "" {
		t.Error("expected non-empty access_token")
	}
	if body.Data.RefreshToken == "" {
		t.Error("expected non-empty refresh_token")
	}
	if body.Data.TokenType != "Bearer" {
		t.Errorf("expected token_type Bearer, got %s", body.Data.TokenType)
	}
	if body.Data.ExpiresIn <= 0 {
		t.Errorf("expected positive expires_in, got %d", body.Data.ExpiresIn)
	}
}
