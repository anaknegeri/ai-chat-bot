package repositories

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/herupras/ai-chat-bot/backend/internal/domain/entities"
)

var ErrChatSessionNotFound = errors.New("chat session not found")

type ChatSessionRepository interface {
	Create(ctx context.Context, session *entities.ChatSession) error
	GetByID(ctx context.Context, tenantID, sessionID uuid.UUID) (*entities.ChatSession, error)
	UpdateLastMessageAt(ctx context.Context, tenantID, sessionID uuid.UUID, lastMessageAt time.Time) error
}

type ChatMessageRepository interface {
	Create(ctx context.Context, message *entities.ChatMessage) error
	ListBySessionID(ctx context.Context, tenantID, sessionID uuid.UUID, limit, offset int) ([]entities.ChatMessage, error)
}
