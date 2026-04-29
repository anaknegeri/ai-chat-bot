package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	appdto "github.com/herupras/ai-chat-bot/backend/internal/application/dto"
	"github.com/herupras/ai-chat-bot/backend/internal/config"
	"github.com/herupras/ai-chat-bot/backend/internal/domain/entities"
	domainrepos "github.com/herupras/ai-chat-bot/backend/internal/domain/repositories"
)

type AuthService interface {
	Login(ctx context.Context, tenantID uuid.UUID, req appdto.LoginRequest) (*appdto.LoginResponse, error)
	RefreshToken(ctx context.Context, refreshToken string) (*appdto.LoginResponse, error)
}

type authClaims struct {
	jwt.RegisteredClaims
	TenantID string   `json:"tenant_id"`
	Email    string   `json:"email"`
	Roles    []string `json:"roles"`
	Type     string   `json:"type"`
}

type authService struct {
	repo domainrepos.AuthUserRepository
	cfg  config.JWTConfig
}

func NewAuthService(repo domainrepos.AuthUserRepository, cfg config.JWTConfig) AuthService {
	return &authService{repo: repo, cfg: cfg}
}

func (s *authService) Login(ctx context.Context, tenantID uuid.UUID, req appdto.LoginRequest) (*appdto.LoginResponse, error) {
	user, err := s.repo.GetByEmail(ctx, tenantID, strings.ToLower(strings.TrimSpace(req.Email)))
	if err != nil {
		if errors.Is(err, domainrepos.ErrAuthUserNotFound) {
			return nil, domainrepos.ErrInvalidCredentials
		}
		return nil, fmt.Errorf("failed to get auth user by email: %w", err)
	}

	if user.AuthProvider != entities.AuthProviderLocal || user.PasswordHash == nil {
		return nil, domainrepos.ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(*user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, domainrepos.ErrInvalidCredentials
	}

	if !user.IsActive {
		return nil, domainrepos.ErrAuthUserInactive
	}

	roles, err := s.repo.GetRolesByAuthUserID(ctx, user.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get roles: %w", err)
	}

	roleNames := make([]string, 0, len(roles))
	for _, r := range roles {
		roleNames = append(roleNames, r.Name)
	}

	accessToken, accessExp, err := s.signToken(user, tenantID, roleNames, "access", s.cfg.AccessTTL)
	if err != nil {
		return nil, fmt.Errorf("failed to sign access token: %w", err)
	}

	refreshToken, _, err := s.signToken(user, tenantID, roleNames, "refresh", s.cfg.RefreshTTL)
	if err != nil {
		return nil, fmt.Errorf("failed to sign refresh token: %w", err)
	}

	go func() {
		_ = s.repo.UpdateLastLoginAt(context.Background(), user.ID)
	}()

	return &appdto.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int64(time.Until(accessExp).Seconds()),
	}, nil
}

func (s *authService) RefreshToken(ctx context.Context, refreshToken string) (*appdto.LoginResponse, error) {
	claims, err := s.parseToken(refreshToken)
	if err != nil {
		return nil, domainrepos.ErrInvalidCredentials
	}

	if claims.Type != "refresh" {
		return nil, domainrepos.ErrInvalidCredentials
	}

	tenantID, err := uuid.Parse(claims.TenantID)
	if err != nil {
		return nil, domainrepos.ErrInvalidCredentials
	}

	user, err := s.repo.GetByID(ctx, uuid.MustParse(claims.Subject))
	if err != nil {
		return nil, domainrepos.ErrInvalidCredentials
	}

	if !user.IsActive {
		return nil, domainrepos.ErrAuthUserInactive
	}

	accessToken, accessExp, err := s.signToken(user, tenantID, claims.Roles, "access", s.cfg.AccessTTL)
	if err != nil {
		return nil, fmt.Errorf("failed to sign access token: %w", err)
	}

	newRefreshToken, _, err := s.signToken(user, tenantID, claims.Roles, "refresh", s.cfg.RefreshTTL)
	if err != nil {
		return nil, fmt.Errorf("failed to sign refresh token: %w", err)
	}

	return &appdto.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int64(time.Until(accessExp).Seconds()),
	}, nil
}

func (s *authService) signToken(user *entities.AuthUser, tenantID uuid.UUID, roles []string, tokenType string, ttl time.Duration) (string, time.Time, error) {
	now := time.Now().UTC()
	exp := now.Add(ttl)

	claims := authClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   user.ID.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(exp),
		},
		TenantID: tenantID.String(),
		Email:    user.Email,
		Roles:    roles,
		Type:     tokenType,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(s.cfg.Secret))
	if err != nil {
		return "", time.Time{}, fmt.Errorf("failed to sign token: %w", err)
	}

	return signed, exp, nil
}

func (s *authService) parseToken(tokenStr string) (*authClaims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &authClaims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(s.cfg.Secret), nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*authClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token claims")
	}

	return claims, nil
}
