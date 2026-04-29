package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type ToolDefinition struct {
	BaseModel
	TenantID       uuid.UUID            `json:"tenant_id" gorm:"column:tenant_id;type:uuid;not null;uniqueIndex:idx_tool_definitions_tenant_domain_slug,priority:1;index:idx_tool_definitions_tenant_domain_status,priority:1"`
	DomainConfigID *uuid.UUID           `json:"domain_config_id,omitempty" gorm:"column:domain_config_id;type:uuid;uniqueIndex:idx_tool_definitions_tenant_domain_slug,priority:2;index:idx_tool_definitions_tenant_domain_status,priority:2"`
	Slug           string               `json:"slug" gorm:"column:slug;type:varchar(120);not null;uniqueIndex:idx_tool_definitions_tenant_domain_slug,priority:3"`
	Name           string               `json:"name" gorm:"column:name;type:varchar(255);not null"`
	Description    *string              `json:"description,omitempty" gorm:"column:description;type:text"`
	ToolType       ToolDefinitionType   `json:"tool_type" gorm:"column:tool_type;type:varchar(30);not null"`
	CurrentVersion int                  `json:"current_version" gorm:"column:current_version;not null;default:1"`
	Status         ToolDefinitionStatus `json:"status" gorm:"column:status;type:varchar(30);not null;default:'draft';index:idx_tool_definitions_tenant_domain_status,priority:3"`
	IsActive       bool                 `json:"is_active" gorm:"column:is_active;not null;default:true"`
	OwnerRef       *string              `json:"owner_ref,omitempty" gorm:"column:owner_ref;type:varchar(255)"`
}

func (ToolDefinition) TableName() string { return "tool_definitions" }

type ToolDefinitionVersion struct {
	BaseModelNoUpdatedAt
	ToolDefinitionID uuid.UUID          `json:"tool_definition_id" gorm:"column:tool_definition_id;type:uuid;not null;uniqueIndex:idx_tool_definition_versions_definition_version"`
	Version          int                `json:"version" gorm:"column:version;not null;uniqueIndex:idx_tool_definition_versions_definition_version"`
	InputSchema      datatypes.JSON     `json:"input_schema" gorm:"column:input_schema;type:jsonb;not null"`
	OutputSchema     datatypes.JSON     `json:"output_schema" gorm:"column:output_schema;type:jsonb;not null"`
	ExecutionConfig  datatypes.JSON     `json:"execution_config" gorm:"column:execution_config;type:jsonb;not null;default:'{}'::jsonb"`
	EndpointURL      *string            `json:"endpoint_url,omitempty" gorm:"column:endpoint_url;type:text"`
	HTTPMethod       *string            `json:"http_method,omitempty" gorm:"column:http_method;type:varchar(10)"`
	HeadersTemplate  datatypes.JSON     `json:"headers_template" gorm:"column:headers_template;type:jsonb;not null;default:'{}'::jsonb"`
	AuthBindingKey   *string            `json:"auth_binding_key,omitempty" gorm:"column:auth_binding_key;type:varchar(255)"`
	TimeoutMS        int                `json:"timeout_ms" gorm:"column:timeout_ms;not null;default:5000"`
	ApprovalStatus   ToolApprovalStatus `json:"approval_status" gorm:"column:approval_status;type:varchar(30);not null;default:'draft';index:idx_tool_definition_versions_status"`
	ApprovedBy       *string            `json:"approved_by,omitempty" gorm:"column:approved_by;type:varchar(255)"`
	ApprovedAt       *time.Time         `json:"approved_at,omitempty" gorm:"column:approved_at"`
	PublishedAt      *time.Time         `json:"published_at,omitempty" gorm:"column:published_at"`
	CreatedBy        *string            `json:"created_by,omitempty" gorm:"column:created_by;type:varchar(255)"`
}

func (ToolDefinitionVersion) TableName() string { return "tool_definition_versions" }

type ToolExecution struct {
	BaseModelNoUpdatedAt
	TenantID                uuid.UUID           `json:"tenant_id" gorm:"column:tenant_id;type:uuid;not null;index:idx_tool_executions_tenant_status,priority:1"`
	SessionID               *uuid.UUID          `json:"session_id,omitempty" gorm:"column:session_id;type:uuid"`
	MessageID               *uuid.UUID          `json:"message_id,omitempty" gorm:"column:message_id;type:uuid"`
	ToolDefinitionID        uuid.UUID           `json:"tool_definition_id" gorm:"column:tool_definition_id;type:uuid;not null"`
	ToolDefinitionVersionID uuid.UUID           `json:"tool_definition_version_id" gorm:"column:tool_definition_version_id;type:uuid;not null"`
	RequestID               *string             `json:"request_id,omitempty" gorm:"column:request_id;type:varchar(120);index:idx_tool_executions_request_id"`
	TraceID                 *string             `json:"trace_id,omitempty" gorm:"column:trace_id;type:varchar(120);index:idx_tool_executions_trace_id"`
	Status                  ToolExecutionStatus `json:"status" gorm:"column:status;type:varchar(30);not null;index:idx_tool_executions_tenant_status,priority:2"`
	InputPayload            datatypes.JSON      `json:"input_payload" gorm:"column:input_payload;type:jsonb;not null;default:'{}'::jsonb"`
	OutputPayload           datatypes.JSON      `json:"output_payload" gorm:"column:output_payload;type:jsonb;not null;default:'{}'::jsonb"`
	ErrorCode               *string             `json:"error_code,omitempty" gorm:"column:error_code;type:varchar(100)"`
	ErrorMessage            *string             `json:"error_message,omitempty" gorm:"column:error_message;type:text"`
	RetryCount              int                 `json:"retry_count" gorm:"column:retry_count;not null;default:0"`
	LatencyMS               *int                `json:"latency_ms,omitempty" gorm:"column:latency_ms"`
	StartedAt               *time.Time          `json:"started_at,omitempty" gorm:"column:started_at"`
	FinishedAt              *time.Time          `json:"finished_at,omitempty" gorm:"column:finished_at"`
}

func (ToolExecution) TableName() string { return "tool_executions" }
