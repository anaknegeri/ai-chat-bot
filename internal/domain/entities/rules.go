package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type RuleSet struct {
	BaseModel
	TenantID       uuid.UUID           `json:"tenant_id" gorm:"column:tenant_id;type:uuid;not null;index:idx_rule_sets_tenant_scope_status,priority:1"`
	DomainConfigID *uuid.UUID          `json:"domain_config_id,omitempty" gorm:"column:domain_config_id;type:uuid"`
	Name           string              `json:"name" gorm:"column:name;type:varchar(255);not null"`
	Description    *string             `json:"description,omitempty" gorm:"column:description;type:text"`
	ScopeLevel     RuleScopeLevel      `json:"scope_level" gorm:"column:scope_level;type:varchar(30);not null;index:idx_rule_sets_tenant_scope_status,priority:2"`
	Status         RuleLifecycleStatus `json:"status" gorm:"column:status;type:varchar(30);not null;default:'draft';index:idx_rule_sets_tenant_scope_status,priority:3"`
	CurrentVersion int                 `json:"current_version" gorm:"column:current_version;not null;default:1"`
	IsActive       bool                `json:"is_active" gorm:"column:is_active;not null;default:true"`
	CreatedBy      *string             `json:"created_by,omitempty" gorm:"column:created_by;type:varchar(255)"`
	UpdatedBy      *string             `json:"updated_by,omitempty" gorm:"column:updated_by;type:varchar(255)"`
}

func (RuleSet) TableName() string { return "rule_sets" }

type RuleSetVersion struct {
	BaseModelNoUpdatedAt
	RuleSetID         uuid.UUID           `json:"rule_set_id" gorm:"column:rule_set_id;type:uuid;not null;uniqueIndex:idx_rule_set_versions_rule_set_version;index:idx_rule_set_versions_rule_set_status,priority:1"`
	Version           int                 `json:"version" gorm:"column:version;not null;uniqueIndex:idx_rule_set_versions_rule_set_version"`
	Status            RuleLifecycleStatus `json:"status" gorm:"column:status;type:varchar(30);not null;default:'draft';index:idx_rule_set_versions_rule_set_status,priority:2"`
	ActivationStartAt *time.Time          `json:"activation_start_at,omitempty" gorm:"column:activation_start_at"`
	ActivationEndAt   *time.Time          `json:"activation_end_at,omitempty" gorm:"column:activation_end_at"`
	Notes             *string             `json:"notes,omitempty" gorm:"column:notes;type:text"`
	ApprovedBy        *string             `json:"approved_by,omitempty" gorm:"column:approved_by;type:varchar(255)"`
	ApprovedAt        *time.Time          `json:"approved_at,omitempty" gorm:"column:approved_at"`
	PublishedAt       *time.Time          `json:"published_at,omitempty" gorm:"column:published_at"`
	CreatedBy         *string             `json:"created_by,omitempty" gorm:"column:created_by;type:varchar(255)"`
}

func (RuleSetVersion) TableName() string { return "rule_set_versions" }

type Rule struct {
	BaseModel
	RuleSetVersionID    uuid.UUID      `json:"rule_set_version_id" gorm:"column:rule_set_version_id;type:uuid;not null;index:idx_rules_version_priority,priority:1"`
	Name                string         `json:"name" gorm:"column:name;type:varchar(255);not null"`
	Priority            int            `json:"priority" gorm:"column:priority;not null;index:idx_rules_version_priority,priority:2"`
	ConditionExpression datatypes.JSON `json:"condition_expression" gorm:"column:condition_expression;type:jsonb;not null"`
	ActionType          RuleActionType `json:"action_type" gorm:"column:action_type;type:varchar(40);not null"`
	ActionPayload       datatypes.JSON `json:"action_payload" gorm:"column:action_payload;type:jsonb;not null;default:'{}'::jsonb"`
	StopOnMatch         bool           `json:"stop_on_match" gorm:"column:stop_on_match;not null;default:false"`
	IsActive            bool           `json:"is_active" gorm:"column:is_active;not null;default:true"`
}

func (Rule) TableName() string { return "rules" }

type RuleBinding struct {
	BaseModelNoUpdatedAt
	RuleSetVersionID uuid.UUID       `json:"rule_set_version_id" gorm:"column:rule_set_version_id;type:uuid;not null;uniqueIndex:idx_rule_bindings_version_type_value,priority:1;index:idx_rule_bindings_version_type,priority:1"`
	BindingType      RuleBindingType `json:"binding_type" gorm:"column:binding_type;type:varchar(30);not null;uniqueIndex:idx_rule_bindings_version_type_value,priority:2;index:idx_rule_bindings_version_type,priority:2"`
	BindingValue     string          `json:"binding_value" gorm:"column:binding_value;type:varchar(255);not null;uniqueIndex:idx_rule_bindings_version_type_value,priority:3"`
	IsActive         bool            `json:"is_active" gorm:"column:is_active;not null;default:true"`
}

func (RuleBinding) TableName() string { return "rule_bindings" }

type RuleExecutionLog struct {
	BaseModelNoUpdatedAt
	TenantID         uuid.UUID             `json:"tenant_id" gorm:"column:tenant_id;type:uuid;not null;index:idx_rule_execution_logs_tenant_request,priority:1"`
	SessionID        *uuid.UUID            `json:"session_id,omitempty" gorm:"column:session_id;type:uuid;index:idx_rule_execution_logs_session_created_at,priority:1"`
	RequestLogID     *uuid.UUID            `json:"request_log_id,omitempty" gorm:"column:request_log_id;type:uuid"`
	RuleSetID        *uuid.UUID            `json:"rule_set_id,omitempty" gorm:"column:rule_set_id;type:uuid"`
	RuleSetVersionID *uuid.UUID            `json:"rule_set_version_id,omitempty" gorm:"column:rule_set_version_id;type:uuid"`
	RuleID           *uuid.UUID            `json:"rule_id,omitempty" gorm:"column:rule_id;type:uuid"`
	EvaluationOrder  *int                  `json:"evaluation_order,omitempty" gorm:"column:evaluation_order"`
	Matched          bool                  `json:"matched" gorm:"column:matched;not null;default:false"`
	Decision         RuleExecutionDecision `json:"decision" gorm:"column:decision;type:varchar(30);not null"`
	Reason           *string               `json:"reason,omitempty" gorm:"column:reason;type:text"`
	InputSnapshot    datatypes.JSON        `json:"input_snapshot" gorm:"column:input_snapshot;type:jsonb;not null;default:'{}'::jsonb"`
	OutputSnapshot   datatypes.JSON        `json:"output_snapshot" gorm:"column:output_snapshot;type:jsonb;not null;default:'{}'::jsonb"`
	RequestID        *string               `json:"request_id,omitempty" gorm:"column:request_id;type:varchar(120);index:idx_rule_execution_logs_tenant_request,priority:2"`
	TraceID          *string               `json:"trace_id,omitempty" gorm:"column:trace_id;type:varchar(120);index:idx_rule_execution_logs_trace_id"`
}

func (RuleExecutionLog) TableName() string { return "rule_execution_logs" }
