package repositories

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/herupras/ai-chat-bot/backend/internal/domain/entities"
)

var (
	ErrAuthUserNotFound = errors.New("auth user not found")
	ErrInvalidCredentials  = errors.New("invalid credentials")
	ErrAuthUserInactive    = errors.New("auth user is inactive")
)

type AuthUserRepository interface {
	GetByEmail(ctx context.Context, tenantID uuid.UUID, email string) (*entities.AuthUser, error)
	GetByID(ctx context.Context, id uuid.UUID) (*entities.AuthUser, error)
	UpdateLastLoginAt(ctx context.Context, id uuid.UUID) error
	GetRolesByAuthUserID(ctx context.Context, authUserID uuid.UUID) ([]entities.Role, error)
}
