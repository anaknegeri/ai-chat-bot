package dto

import (
	"github.com/cloudwego/eino/schema"
	"github.com/google/uuid"
	"github.com/herupras/ai-chat-bot/backend/internal/domain/entities"
	"gorm.io/datatypes"
)

type CreateChatSessionRequest struct {
	TenantID         uuid.UUID
	DomainConfigID   *uuid.UUID
	UserID           uuid.UUID
	Channel          entities.ChatChannel
	ChannelSessionID *string
	Metadata         datatypes.JSON
}

type SendChatMessageRequest struct {
	TenantID    uuid.UUID
	SessionID   uuid.UUID
	MessageText string
	ContentJSON datatypes.JSON
}

type GetChatHistoryRequest struct {
	TenantID  uuid.UUID
	SessionID uuid.UUID
	Limit     int
	Offset    int
}

type StreamChatMessageResult struct {
	Stream *schema.StreamReader[*schema.Message]
}

type FinalizeStreamMessageRequest struct {
	TenantID    uuid.UUID
	SessionID   uuid.UUID
	MessageText string
	TokenInput  *int
	TokenOutput *int
	RequestID   *string
	TraceID     *string
}
