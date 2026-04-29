package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	appdto "github.com/herupras/ai-chat-bot/backend/internal/application/dto"
	"github.com/herupras/ai-chat-bot/backend/internal/config"
	"github.com/herupras/ai-chat-bot/backend/internal/domain/entities"
	domainrepos "github.com/herupras/ai-chat-bot/backend/internal/domain/repositories"
)

type mockAuthUserRepository struct {
	getByEmailFn         func(ctx context.Context, tenantID uuid.UUID, email string) (*entities.AuthUser, error)
	getByIDFn            func(ctx context.Context, id uuid.UUID) (*entities.AuthUser, error)
	updateLastLoginAtFn  func(ctx context.Context, id uuid.UUID) error
	getRolesByAuthUserID func(ctx context.Context, authUserID uuid.UUID) ([]entities.Role, error)
}

func (m *mockAuthUserRepository) GetByEmail(ctx context.Context, tenantID uuid.UUID, email string) (*entities.AuthUser, error) {
	if m.getByEmailFn != nil {
		return m.getByEmailFn(ctx, tenantID, email)
	}
	return nil, domainrepos.ErrAuthUserNotFound
}

func (m *mockAuthUserRepository) GetByID(ctx context.Context, id uuid.UUID) (*entities.AuthUser, error) {
	if m.getByIDFn != nil {
		return m.getByIDFn(ctx, id)
	}
	return nil, domainrepos.ErrAuthUserNotFound
}

func (m *mockAuthUserRepository) UpdateLastLoginAt(ctx context.Context, id uuid.UUID) error {
	if m.updateLastLoginAtFn != nil {
		return m.updateLastLoginAtFn(ctx, id)
	}
	return nil
}

func (m *mockAuthUserRepository) GetRolesByAuthUserID(ctx context.Context, authUserID uuid.UUID) ([]entities.Role, error) {
	if m.getRolesByAuthUserID != nil {
		return m.getRolesByAuthUserID(ctx, authUserID)
	}
	return []entities.Role{}, nil
}

func testJWTConfig() config.JWTConfig {
	return config.JWTConfig{
		Secret:     "supersecretkey-for-testing-only-32chars",
		AccessTTL:  15 * time.Minute,
		RefreshTTL: 7 * 24 * time.Hour,
	}
}

func hashPassword(t *testing.T, plain string) string {
	t.Helper()
	h, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("failed to hash password: %v", err)
	}
	return string(h)
}

func activeLocalUser(t *testing.T, tenantID uuid.UUID, email, password string) *entities.AuthUser {
	t.Helper()
	hash := hashPassword(t, password)
	return &entities.AuthUser{
		BaseModel:    entities.BaseModel{ID: uuid.New()},
		TenantID:     tenantID,
		Email:        email,
		PasswordHash: &hash,
		AuthProvider: entities.AuthProviderLocal,
		IsActive:     true,
	}
}

func TestAuthService_Login(t *testing.T) {
	ctx := context.Background()
	tenantID := uuid.New()

	tests := []struct {
		name        string
		req         appdto.LoginRequest
		mockRepo    *mockAuthUserRepository
		wantErr     error
		wantTokens  bool
	}{
		{
			name: "success",
			req:  appdto.LoginRequest{Email: "user@example.com", Password: "secret"},
			mockRepo: &mockAuthUserRepository{
				getByEmailFn: func(_ context.Context, _ uuid.UUID, _ string) (*entities.AuthUser, error) {
					return activeLocalUser(t, tenantID, "user@example.com", "secret"), nil
				},
			},
			wantTokens: true,
		},
		{
			name: "user not found maps to invalid credentials",
			req:  appdto.LoginRequest{Email: "nobody@example.com", Password: "secret"},
			mockRepo: &mockAuthUserRepository{
				getByEmailFn: func(_ context.Context, _ uuid.UUID, _ string) (*entities.AuthUser, error) {
					return nil, domainrepos.ErrAuthUserNotFound
				},
			},
			wantErr: domainrepos.ErrInvalidCredentials,
		},
		{
			name: "wrong password",
			req:  appdto.LoginRequest{Email: "user@example.com", Password: "wrongpass"},
			mockRepo: &mockAuthUserRepository{
				getByEmailFn: func(_ context.Context, _ uuid.UUID, _ string) (*entities.AuthUser, error) {
					return activeLocalUser(t, tenantID, "user@example.com", "correctpass"), nil
				},
			},
			wantErr: domainrepos.ErrInvalidCredentials,
		},
		{
			name: "inactive user",
			req:  appdto.LoginRequest{Email: "user@example.com", Password: "secret"},
			mockRepo: &mockAuthUserRepository{
				getByEmailFn: func(_ context.Context, _ uuid.UUID, _ string) (*entities.AuthUser, error) {
					u := activeLocalUser(t, tenantID, "user@example.com", "secret")
					u.IsActive = false
					return u, nil
				},
			},
			wantErr: domainrepos.ErrAuthUserInactive,
		},
		{
			name: "non-local provider rejected",
			req:  appdto.LoginRequest{Email: "oauth@example.com", Password: "irrelevant"},
			mockRepo: &mockAuthUserRepository{
				getByEmailFn: func(_ context.Context, _ uuid.UUID, _ string) (*entities.AuthUser, error) {
					hash := hashPassword(t, "irrelevant")
					return &entities.AuthUser{
						BaseModel:    entities.BaseModel{ID: uuid.New()},
						TenantID:     tenantID,
						Email:        "oauth@example.com",
						PasswordHash: &hash,
						AuthProvider: entities.AuthProviderGoogle,
						IsActive:     true,
					}, nil
				},
			},
			wantErr: domainrepos.ErrInvalidCredentials,
		},
		{
			name: "no password hash (oauth user) rejected",
			req:  appdto.LoginRequest{Email: "oauth@example.com", Password: "secret"},
			mockRepo: &mockAuthUserRepository{
				getByEmailFn: func(_ context.Context, _ uuid.UUID, _ string) (*entities.AuthUser, error) {
					return &entities.AuthUser{
						BaseModel:    entities.BaseModel{ID: uuid.New()},
						TenantID:     tenantID,
						Email:        "oauth@example.com",
						PasswordHash: nil,
						AuthProvider: entities.AuthProviderLocal,
						IsActive:     true,
					}, nil
				},
			},
			wantErr: domainrepos.ErrInvalidCredentials,
		},
		{
			name: "repo error propagates",
			req:  appdto.LoginRequest{Email: "user@example.com", Password: "secret"},
			mockRepo: &mockAuthUserRepository{
				getByEmailFn: func(_ context.Context, _ uuid.UUID, _ string) (*entities.AuthUser, error) {
					return nil, errors.New("db connection lost")
				},
			},
			wantErr: errors.New("db connection lost"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewAuthService(tt.mockRepo, testJWTConfig())

			resp, err := svc.Login(ctx, tenantID, tt.req)

			if tt.wantErr != nil {
				if err == nil {
					t.Fatalf("expected error containing %v, got nil", tt.wantErr)
				}
				if errors.Is(tt.wantErr, domainrepos.ErrInvalidCredentials) ||
					errors.Is(tt.wantErr, domainrepos.ErrAuthUserInactive) {
					if !errors.Is(err, tt.wantErr) {
						t.Fatalf("expected error %v, got %v", tt.wantErr, err)
					}
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !tt.wantTokens {
				return
			}
			if resp.AccessToken == "" {
				t.Error("expected non-empty access token")
			}
			if resp.RefreshToken == "" {
				t.Error("expected non-empty refresh token")
			}
			if resp.TokenType != "Bearer" {
				t.Errorf("expected token type Bearer, got %s", resp.TokenType)
			}
			if resp.ExpiresIn <= 0 {
				t.Errorf("expected positive expires_in, got %d", resp.ExpiresIn)
			}
		})
	}
}

func TestAuthService_RefreshToken(t *testing.T) {
	ctx := context.Background()
	tenantID := uuid.New()
	cfg := testJWTConfig()

	user := activeLocalUser(t, tenantID, "user@example.com", "secret")
	repo := &mockAuthUserRepository{
		getByEmailFn: func(_ context.Context, _ uuid.UUID, _ string) (*entities.AuthUser, error) {
			return user, nil
		},
		getByIDFn: func(_ context.Context, _ uuid.UUID) (*entities.AuthUser, error) {
			return user, nil
		},
	}
	svc := NewAuthService(repo, cfg)

	loginResp, err := svc.Login(ctx, tenantID, appdto.LoginRequest{
		Email:    "user@example.com",
		Password: "secret",
	})
	if err != nil {
		t.Fatalf("setup login failed: %v", err)
	}

	t.Run("success", func(t *testing.T) {
		freshRepo := &mockAuthUserRepository{
			getByIDFn: func(_ context.Context, _ uuid.UUID) (*entities.AuthUser, error) {
				return user, nil
			},
		}
		freshSvc := NewAuthService(freshRepo, cfg)

		resp, err := freshSvc.RefreshToken(ctx, loginResp.RefreshToken)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.AccessToken == "" {
			t.Error("expected non-empty access token")
		}
		if resp.RefreshToken == "" {
			t.Error("expected non-empty refresh token")
		}
	})

	t.Run("invalid token string", func(t *testing.T) {
		_, err := svc.RefreshToken(ctx, "this.is.not.a.jwt")
		if !errors.Is(err, domainrepos.ErrInvalidCredentials) {
			t.Fatalf("expected ErrInvalidCredentials, got %v", err)
		}
	})

	t.Run("access token rejected as refresh", func(t *testing.T) {
		_, err := svc.RefreshToken(ctx, loginResp.AccessToken)
		if !errors.Is(err, domainrepos.ErrInvalidCredentials) {
			t.Fatalf("expected ErrInvalidCredentials, got %v", err)
		}
	})

	t.Run("user not found", func(t *testing.T) {
		notFoundRepo := &mockAuthUserRepository{
			getByIDFn: func(_ context.Context, _ uuid.UUID) (*entities.AuthUser, error) {
				return nil, domainrepos.ErrAuthUserNotFound
			},
		}
		notFoundSvc := NewAuthService(notFoundRepo, cfg)

		_, err := notFoundSvc.RefreshToken(ctx, loginResp.RefreshToken)
		if !errors.Is(err, domainrepos.ErrInvalidCredentials) {
			t.Fatalf("expected ErrInvalidCredentials, got %v", err)
		}
	})

	t.Run("inactive user", func(t *testing.T) {
		inactiveRepo := &mockAuthUserRepository{
			getByIDFn: func(_ context.Context, _ uuid.UUID) (*entities.AuthUser, error) {
				u := *user
				u.IsActive = false
				return &u, nil
			},
		}
		inactiveSvc := NewAuthService(inactiveRepo, cfg)

		_, err := inactiveSvc.RefreshToken(ctx, loginResp.RefreshToken)
		if !errors.Is(err, domainrepos.ErrAuthUserInactive) {
			t.Fatalf("expected ErrAuthUserInactive, got %v", err)
		}
	})
}
