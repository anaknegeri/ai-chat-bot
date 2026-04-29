package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type ChatSession struct {
	BaseModel
	TenantID         uuid.UUID         `json:"tenant_id" gorm:"column:tenant_id;type:uuid;not null;index:idx_chat_sessions_tenant_user,priority:1"`
	DomainConfigID   *uuid.UUID        `json:"domain_config_id,omitempty" gorm:"column:domain_config_id;type:uuid"`
	UserID           uuid.UUID         `json:"user_id" gorm:"column:user_id;type:uuid;not null;index:idx_chat_sessions_tenant_user,priority:2"`
	Channel          ChatChannel       `json:"channel" gorm:"column:channel;type:varchar(30);not null;index:idx_chat_sessions_channel_session_id,priority:1"`
	ChannelSessionID *string           `json:"channel_session_id,omitempty" gorm:"column:channel_session_id;type:varchar(255);index:idx_chat_sessions_channel_session_id,priority:2"`
	Status           ChatSessionStatus `json:"status" gorm:"column:status;type:varchar(30);not null;default:'active'"`
	ContextSummary   datatypes.JSON    `json:"context_summary" gorm:"column:context_summary;type:jsonb;not null;default:'{}'::jsonb"`
	Metadata         datatypes.JSON    `json:"metadata" gorm:"column:metadata;type:jsonb;not null;default:'{}'::jsonb"`
	StartedAt        time.Time         `json:"started_at" gorm:"column:started_at;not null;default:now()"`
	LastMessageAt    *time.Time        `json:"last_message_at,omitempty" gorm:"column:last_message_at;index:idx_chat_sessions_last_message_at,sort:desc"`
}

func (ChatSession) TableName() string { return "chat_sessions" }

type ChatMessage struct {
	BaseModelNoUpdatedAt
	TenantID    uuid.UUID            `json:"tenant_id" gorm:"column:tenant_id;type:uuid;not null"`
	SessionID   uuid.UUID            `json:"session_id" gorm:"column:session_id;type:uuid;not null;index:idx_chat_messages_session_created_at,priority:1"`
	Direction   ChatMessageDirection `json:"direction" gorm:"column:direction;type:varchar(20);not null"`
	Role        ChatMessageRole      `json:"role" gorm:"column:role;type:varchar(20);not null"`
	MessageText *string              `json:"message_text,omitempty" gorm:"column:message_text;type:text"`
	ContentJSON datatypes.JSON       `json:"content_json" gorm:"column:content_json;type:jsonb;not null;default:'{}'::jsonb"`
	ModelName   *string              `json:"model_name,omitempty" gorm:"column:model_name;type:varchar(120)"`
	TokenInput  *int                 `json:"token_input,omitempty" gorm:"column:token_input"`
	TokenOutput *int                 `json:"token_output,omitempty" gorm:"column:token_output"`
	Confidence  *float64             `json:"confidence,omitempty" gorm:"column:confidence;type:numeric(5,4)"`
	RequestID   *string              `json:"request_id,omitempty" gorm:"column:request_id;type:varchar(120);index:idx_chat_messages_request_id"`
	TraceID     *string              `json:"trace_id,omitempty" gorm:"column:trace_id;type:varchar(120);index:idx_chat_messages_trace_id"`
}

func (ChatMessage) TableName() string { return "chat_messages" }
