package entities

import (
	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type RequestLog struct {
	BaseModelNoUpdatedAt
	TenantID            uuid.UUID       `json:"tenant_id" gorm:"column:tenant_id;type:uuid;not null;uniqueIndex:idx_request_logs_tenant_request_id,priority:1"`
	SessionID           *uuid.UUID      `json:"session_id,omitempty" gorm:"column:session_id;type:uuid"`
	UserID              *uuid.UUID      `json:"user_id,omitempty" gorm:"column:user_id;type:uuid"`
	Channel             ChatChannel     `json:"channel" gorm:"column:channel;type:varchar(30);not null"`
	RequestID           string          `json:"request_id" gorm:"column:request_id;type:varchar(120);not null;uniqueIndex:idx_request_logs_tenant_request_id,priority:2"`
	TraceID             string          `json:"trace_id" gorm:"column:trace_id;type:varchar(120);not null;index:idx_request_logs_trace_id"`
	GatewayStatus       *string         `json:"gateway_status,omitempty" gorm:"column:gateway_status;type:varchar(30)"`
	OrchestrationStatus *string         `json:"orchestration_status,omitempty" gorm:"column:orchestration_status;type:varchar(30)"`
	ModelName           *string         `json:"model_name,omitempty" gorm:"column:model_name;type:varchar(120)"`
	TokenInput          *int            `json:"token_input,omitempty" gorm:"column:token_input"`
	TokenOutput         *int            `json:"token_output,omitempty" gorm:"column:token_output"`
	ModelLatencyMS      *int            `json:"model_latency_ms,omitempty" gorm:"column:model_latency_ms"`
	TotalLatencyMS      *int            `json:"total_latency_ms,omitempty" gorm:"column:total_latency_ms"`
	FallbackUsed        bool            `json:"fallback_used" gorm:"column:fallback_used;not null;default:false"`
	LogLevel            RequestLogLevel `json:"log_level" gorm:"column:log_level;type:varchar(10);not null;default:'INFO'"`
	ErrorCode           *string         `json:"error_code,omitempty" gorm:"column:error_code;type:varchar(100)"`
	ErrorMessage        *string         `json:"error_message,omitempty" gorm:"column:error_message;type:text"`
}

func (RequestLog) TableName() string { return "request_logs" }

type DeliveryLog struct {
	BaseModel
	TenantID          uuid.UUID      `json:"tenant_id" gorm:"column:tenant_id;type:uuid;not null"`
	SessionID         *uuid.UUID     `json:"session_id,omitempty" gorm:"column:session_id;type:uuid"`
	MessageID         *uuid.UUID     `json:"message_id,omitempty" gorm:"column:message_id;type:uuid;index:idx_delivery_logs_message_id"`
	Channel           ChatChannel    `json:"channel" gorm:"column:channel;type:varchar(30);not null"`
	ProviderMessageID *string        `json:"provider_message_id,omitempty" gorm:"column:provider_message_id;type:varchar(255)"`
	Status            DeliveryStatus `json:"status" gorm:"column:status;type:varchar(30);not null;index:idx_delivery_logs_status_created_at,priority:1"`
	AttemptNo         int            `json:"attempt_no" gorm:"column:attempt_no;not null;default:1"`
	ErrorCode         *string        `json:"error_code,omitempty" gorm:"column:error_code;type:varchar(100)"`
	ErrorMessage      *string        `json:"error_message,omitempty" gorm:"column:error_message;type:text"`
}

func (DeliveryLog) TableName() string { return "delivery_logs" }

type AuditEvent struct {
	BaseModelNoUpdatedAt
	TenantID     uuid.UUID       `json:"tenant_id" gorm:"column:tenant_id;type:uuid;not null;index:idx_audit_events_tenant_created_at,priority:1"`
	ActorType    AuditActorType  `json:"actor_type" gorm:"column:actor_type;type:varchar(30);not null"`
	ActorID      *string         `json:"actor_id,omitempty" gorm:"column:actor_id;type:varchar(255)"`
	Action       string          `json:"action" gorm:"column:action;type:varchar(120);not null;index:idx_audit_events_action"`
	ResourceType string          `json:"resource_type" gorm:"column:resource_type;type:varchar(120);not null"`
	ResourceID   *string         `json:"resource_id,omitempty" gorm:"column:resource_id;type:varchar(255)"`
	BeforeState  *datatypes.JSON `json:"before_state,omitempty" gorm:"column:before_state;type:jsonb"`
	AfterState   *datatypes.JSON `json:"after_state,omitempty" gorm:"column:after_state;type:jsonb"`
	Metadata     datatypes.JSON  `json:"metadata" gorm:"column:metadata;type:jsonb;not null;default:'{}'::jsonb"`
	RequestID    *string         `json:"request_id,omitempty" gorm:"column:request_id;type:varchar(120)"`
	TraceID      *string         `json:"trace_id,omitempty" gorm:"column:trace_id;type:varchar(120);index:idx_audit_events_trace_id"`
}

func (AuditEvent) TableName() string { return "audit_events" }

type IntentTaxonomy struct {
	BaseModel
	TenantID       uuid.UUID `json:"tenant_id" gorm:"column:tenant_id;type:uuid;not null;uniqueIndex:idx_intent_taxonomy_tenant_domain_intent_key,priority:1;index:idx_intent_taxonomy_tenant_domain_active,priority:1"`
	DomainConfigID uuid.UUID `json:"domain_config_id" gorm:"column:domain_config_id;type:uuid;not null;uniqueIndex:idx_intent_taxonomy_tenant_domain_intent_key,priority:2;index:idx_intent_taxonomy_tenant_domain_active,priority:2"`
	IntentKey      string    `json:"intent_key" gorm:"column:intent_key;type:varchar(100);not null;uniqueIndex:idx_intent_taxonomy_tenant_domain_intent_key,priority:3"`
	Name           string    `json:"name" gorm:"column:name;type:varchar(255);not null"`
	Description    *string   `json:"description,omitempty" gorm:"column:description;type:text"`
	IntentGroup    *string   `json:"intent_group,omitempty" gorm:"column:intent_group;type:varchar(100)"`
	DefaultHandoff bool      `json:"default_handoff" gorm:"column:default_handoff;not null;default:false"`
	IsActive       bool      `json:"is_active" gorm:"column:is_active;not null;default:true;index:idx_intent_taxonomy_tenant_domain_active,priority:3"`
}

func (IntentTaxonomy) TableName() string { return "intent_taxonomy" }

type MessageIntent struct {
	BaseModelNoUpdatedAt
	TenantID         uuid.UUID           `json:"tenant_id" gorm:"column:tenant_id;type:uuid;not null"`
	SessionID        *uuid.UUID          `json:"session_id,omitempty" gorm:"column:session_id;type:uuid;index:idx_message_intents_session_created_at,priority:1"`
	MessageID        uuid.UUID           `json:"message_id" gorm:"column:message_id;type:uuid;not null;index:idx_message_intents_message_rank,priority:1"`
	RequestLogID     *uuid.UUID          `json:"request_log_id,omitempty" gorm:"column:request_log_id;type:uuid"`
	IntentTaxonomyID *uuid.UUID          `json:"intent_taxonomy_id,omitempty" gorm:"column:intent_taxonomy_id;type:uuid"`
	IntentKey        string              `json:"intent_key" gorm:"column:intent_key;type:varchar(100);not null;index:idx_message_intents_intent_key"`
	Confidence       *float64            `json:"confidence,omitempty" gorm:"column:confidence;type:numeric(5,4)"`
	ClassifierSource MessageIntentSource `json:"classifier_source" gorm:"column:classifier_source;type:varchar(30);not null"`
	ModelName        *string             `json:"model_name,omitempty" gorm:"column:model_name;type:varchar(120)"`
	ModelVersion     *string             `json:"model_version,omitempty" gorm:"column:model_version;type:varchar(120)"`
	RankOrder        int                 `json:"rank_order" gorm:"column:rank_order;not null;default:1;index:idx_message_intents_message_rank,priority:2"`
	IsFinal          bool                `json:"is_final" gorm:"column:is_final;not null;default:false"`
}

func (MessageIntent) TableName() string { return "message_intents" }
