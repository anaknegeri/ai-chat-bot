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

type chatSessionRepository struct {
	db *gorm.DB
}

func NewChatSessionRepository(db *gorm.DB) domainrepos.ChatSessionRepository {
	return &chatSessionRepository{db: db}
}

func (r *chatSessionRepository) Create(ctx context.Context, session *entities.ChatSession) error {
	if err := r.db.WithContext(ctx).Create(session).Error; err != nil {
		return fmt.Errorf("failed to create chat session: %w", err)
	}

	return nil
}

func (r *chatSessionRepository) GetByID(ctx context.Context, tenantID, sessionID uuid.UUID) (*entities.ChatSession, error) {
	var session entities.ChatSession
	err := r.db.WithContext(ctx).
		Where("id = ? AND tenant_id = ?", sessionID, tenantID).
		First(&session).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domainrepos.ErrChatSessionNotFound
		}

		return nil, fmt.Errorf("failed to get chat session: %w", err)
	}

	return &session, nil
}

func (r *chatSessionRepository) UpdateLastMessageAt(ctx context.Context, tenantID, sessionID uuid.UUID, lastMessageAt time.Time) error {
	result := r.db.WithContext(ctx).
		Model(&entities.ChatSession{}).
		Where("id = ? AND tenant_id = ?", sessionID, tenantID).
		Updates(map[string]interface{}{
			"last_message_at": lastMessageAt,
			"updated_at":      lastMessageAt,
		})
	if result.Error != nil {
		return fmt.Errorf("failed to update chat session last message time: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return domainrepos.ErrChatSessionNotFound
	}

	return nil
}

type chatMessageRepository struct {
	db *gorm.DB
}

func NewChatMessageRepository(db *gorm.DB) domainrepos.ChatMessageRepository {
	return &chatMessageRepository{db: db}
}

func (r *chatMessageRepository) Create(ctx context.Context, message *entities.ChatMessage) error {
	if err := r.db.WithContext(ctx).Create(message).Error; err != nil {
		return fmt.Errorf("failed to create chat message: %w", err)
	}

	return nil
}

func (r *chatMessageRepository) ListBySessionID(ctx context.Context, tenantID, sessionID uuid.UUID, limit, offset int) ([]entities.ChatMessage, error) {
	query := r.db.WithContext(ctx).
		Where("tenant_id = ? AND session_id = ?", tenantID, sessionID).
		Order("created_at ASC")

	if limit > 0 {
		query = query.Limit(limit)
	}
	if offset > 0 {
		query = query.Offset(offset)
	}

	messages := make([]entities.ChatMessage, 0)
	if err := query.Find(&messages).Error; err != nil {
		return nil, fmt.Errorf("failed to list chat messages: %w", err)
	}

	return messages, nil
}
