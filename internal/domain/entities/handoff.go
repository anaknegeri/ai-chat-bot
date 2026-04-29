package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type HumanAgent struct {
	BaseModel
	TenantID             uuid.UUID        `json:"tenant_id" gorm:"column:tenant_id;type:uuid;not null;index:idx_human_agents_tenant_status,priority:1"`
	AuthUserID           *uuid.UUID       `json:"auth_user_id,omitempty" gorm:"column:auth_user_id;type:uuid;uniqueIndex"`
	ExternalAgentID      *string          `json:"external_agent_id,omitempty" gorm:"column:external_agent_id;type:varchar(255);uniqueIndex:idx_human_agents_tenant_external_agent_id"`
	Name                 string           `json:"name" gorm:"column:name;type:varchar(255);not null"`
	Email                *string          `json:"email,omitempty" gorm:"column:email;type:varchar(255)"`
	Status               HumanAgentStatus `json:"status" gorm:"column:status;type:varchar(30);not null;default:'offline';index:idx_human_agents_tenant_status,priority:2"`
	MaxActiveTickets     int              `json:"max_active_tickets" gorm:"column:max_active_tickets;not null;default:5"`
	CurrentActiveTickets int              `json:"current_active_tickets" gorm:"column:current_active_tickets;not null;default:0"`
	Metadata             datatypes.JSON   `json:"metadata" gorm:"column:metadata;type:jsonb;not null;default:'{}'::jsonb"`
	IsActive             bool             `json:"is_active" gorm:"column:is_active;not null;default:true"`
}

func (HumanAgent) TableName() string { return "human_agents" }

type HumanAgentSkill struct {
	BaseModelNoUpdatedAt
	AgentID          uuid.UUID  `json:"agent_id" gorm:"column:agent_id;type:uuid;not null;uniqueIndex:idx_human_agent_skills_agent_skill_key,priority:1"`
	IntentTaxonomyID *uuid.UUID `json:"intent_taxonomy_id,omitempty" gorm:"column:intent_taxonomy_id;type:uuid"`
	SkillKey         string     `json:"skill_key" gorm:"column:skill_key;type:varchar(100);not null;uniqueIndex:idx_human_agent_skills_agent_skill_key,priority:2;index:idx_human_agent_skills_skill_key"`
	ProficiencyLevel int        `json:"proficiency_level" gorm:"column:proficiency_level;not null;default:3"`
	IsActive         bool       `json:"is_active" gorm:"column:is_active;not null;default:true"`
}

func (HumanAgentSkill) TableName() string { return "human_agent_skills" }

type HandoffTicket struct {
	BaseModel
	TenantID          uuid.UUID           `json:"tenant_id" gorm:"column:tenant_id;type:uuid;not null;index:idx_handoff_tickets_tenant_status_priority,priority:1"`
	SessionID         uuid.UUID           `json:"session_id" gorm:"column:session_id;type:uuid;not null;index:idx_handoff_tickets_session"`
	TriggerMessageID  *uuid.UUID          `json:"trigger_message_id,omitempty" gorm:"column:trigger_message_id;type:uuid"`
	RequestLogID      *uuid.UUID          `json:"request_log_id,omitempty" gorm:"column:request_log_id;type:uuid"`
	IntentTaxonomyID  *uuid.UUID          `json:"intent_taxonomy_id,omitempty" gorm:"column:intent_taxonomy_id;type:uuid"`
	AssignedAgentID   *uuid.UUID          `json:"assigned_agent_id,omitempty" gorm:"column:assigned_agent_id;type:uuid;index:idx_handoff_tickets_assigned_agent_status,priority:1"`
	AutoHandoffRuleID *uuid.UUID          `json:"auto_handoff_rule_id,omitempty" gorm:"column:auto_handoff_rule_id;type:uuid"`
	InitiatedBy       HandoffInitiatedBy  `json:"initiated_by" gorm:"column:initiated_by;type:varchar(30);not null"`
	ReasonCode        string              `json:"reason_code" gorm:"column:reason_code;type:varchar(50);not null"`
	ReasonText        *string             `json:"reason_text,omitempty" gorm:"column:reason_text;type:text"`
	Priority          HandoffPriority     `json:"priority" gorm:"column:priority;type:varchar(20);not null;default:'normal';index:idx_handoff_tickets_tenant_status_priority,priority:3"`
	Status            HandoffTicketStatus `json:"status" gorm:"column:status;type:varchar(30);not null;default:'pending';index:idx_handoff_tickets_tenant_status_priority,priority:2;index:idx_handoff_tickets_assigned_agent_status,priority:2"`
	RequiredSkillKey  *string             `json:"required_skill_key,omitempty" gorm:"column:required_skill_key;type:varchar(100)"`
	SLADeadlineAt     *time.Time          `json:"sla_deadline_at,omitempty" gorm:"column:sla_deadline_at"`
	Metadata          datatypes.JSON      `json:"metadata" gorm:"column:metadata;type:jsonb;not null;default:'{}'::jsonb"`
	OpenedAt          time.Time           `json:"opened_at" gorm:"column:opened_at;not null;default:now()"`
	AssignedAt        *time.Time          `json:"assigned_at,omitempty" gorm:"column:assigned_at"`
	AcceptedAt        *time.Time          `json:"accepted_at,omitempty" gorm:"column:accepted_at"`
	ResolvedAt        *time.Time          `json:"resolved_at,omitempty" gorm:"column:resolved_at"`
	ClosedAt          *time.Time          `json:"closed_at,omitempty" gorm:"column:closed_at"`
}

func (HandoffTicket) TableName() string { return "handoff_tickets" }

type HandoffAssignment struct {
	BaseModelNoUpdatedAt
	TicketID       uuid.UUID               `json:"ticket_id" gorm:"column:ticket_id;type:uuid;not null;index:idx_handoff_assignments_ticket_status,priority:1"`
	AgentID        uuid.UUID               `json:"agent_id" gorm:"column:agent_id;type:uuid;not null;index:idx_handoff_assignments_agent_status,priority:1"`
	AssignmentType HandoffAssignmentType   `json:"assignment_type" gorm:"column:assignment_type;type:varchar(30);not null"`
	Status         HandoffAssignmentStatus `json:"status" gorm:"column:status;type:varchar(30);not null;default:'assigned';index:idx_handoff_assignments_ticket_status,priority:2;index:idx_handoff_assignments_agent_status,priority:2"`
	AssignedBy     HandoffAssignmentBy     `json:"assigned_by" gorm:"column:assigned_by;type:varchar(30);not null"`
	AssignedByRef  *string                 `json:"assigned_by_ref,omitempty" gorm:"column:assigned_by_ref;type:varchar(255)"`
	Reason         *string                 `json:"reason,omitempty" gorm:"column:reason;type:text"`
	AssignedAt     time.Time               `json:"assigned_at" gorm:"column:assigned_at;not null;default:now()"`
	RespondedAt    *time.Time              `json:"responded_at,omitempty" gorm:"column:responded_at"`
	CompletedAt    *time.Time              `json:"completed_at,omitempty" gorm:"column:completed_at"`
}

func (HandoffAssignment) TableName() string { return "handoff_assignments" }

type HandoffEvent struct {
	BaseModelNoUpdatedAt
	TenantID    uuid.UUID          `json:"tenant_id" gorm:"column:tenant_id;type:uuid;not null"`
	TicketID    uuid.UUID          `json:"ticket_id" gorm:"column:ticket_id;type:uuid;not null;index:idx_handoff_events_ticket_created_at,priority:1"`
	EventType   HandoffEventType   `json:"event_type" gorm:"column:event_type;type:varchar(40);not null"`
	EventSource HandoffEventSource `json:"event_source" gorm:"column:event_source;type:varchar(30);not null"`
	ActorRef    *string            `json:"actor_ref,omitempty" gorm:"column:actor_ref;type:varchar(255)"`
	Notes       *string            `json:"notes,omitempty" gorm:"column:notes;type:text"`
	Payload     datatypes.JSON     `json:"payload" gorm:"column:payload;type:jsonb;not null;default:'{}'::jsonb"`
	RequestID   *string            `json:"request_id,omitempty" gorm:"column:request_id;type:varchar(120)"`
	TraceID     *string            `json:"trace_id,omitempty" gorm:"column:trace_id;type:varchar(120);index:idx_handoff_events_trace_id"`
}

func (HandoffEvent) TableName() string { return "handoff_events" }
