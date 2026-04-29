package repositories

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/herupras/ai-chat-bot/backend/internal/domain/entities"
	domainrepos "github.com/herupras/ai-chat-bot/backend/internal/domain/repositories"
	"gorm.io/gorm"
)

type authUserRepository struct {
	db *gorm.DB
}

func NewAuthUserRepository(db *gorm.DB) domainrepos.AuthUserRepository {
	return &authUserRepository{db: db}
}

func (r *authUserRepository) GetByEmail(ctx context.Context, tenantID uuid.UUID, email string) (*entities.AuthUser, error) {
	var user entities.AuthUser
	err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND email = ? AND is_active = ?", tenantID, email, true).
		First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domainrepos.ErrAuthUserNotFound
		}
		return nil, fmt.Errorf("failed to get auth user by email: %w", err)
	}

	return &user, nil
}

func (r *authUserRepository) GetByID(ctx context.Context, id uuid.UUID) (*entities.AuthUser, error) {
	var user entities.AuthUser
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domainrepos.ErrAuthUserNotFound
		}
		return nil, fmt.Errorf("failed to get auth user by id: %w", err)
	}

	return &user, nil
}

func (r *authUserRepository) UpdateLastLoginAt(ctx context.Context, id uuid.UUID) error {
	now := time.Now()
	result := r.db.WithContext(ctx).
		Model(&entities.AuthUser{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"last_login_at": now,
			"updated_at":    now,
		})
	if result.Error != nil {
		return fmt.Errorf("failed to update last login at: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return domainrepos.ErrAuthUserNotFound
	}

	return nil
}

func (r *authUserRepository) GetRolesByAuthUserID(ctx context.Context, authUserID uuid.UUID) ([]entities.Role, error) {
	var roles []entities.Role
	err := r.db.WithContext(ctx).
		Table("roles").
		Joins("JOIN user_roles ON user_roles.role_id = roles.id").
		Where("user_roles.auth_user_id = ? AND user_roles.is_active = ? AND roles.is_active = ?", authUserID, true, true).
		Find(&roles).Error
	if err != nil {
		return nil, fmt.Errorf("failed to get roles by auth user id: %w", err)
	}

	return roles, nil
}
