package entities

type AuthProvider string

const (
	AuthProviderLocal     AuthProvider = "local"
	AuthProviderSakreta   AuthProvider = "sakreta"
	AuthProviderGoogle    AuthProvider = "google"
	AuthProviderMicrosoft AuthProvider = "microsoft"
	AuthProviderGithub    AuthProvider = "github"
)

type ChatChannel string

const (
	ChatChannelWhatsApp ChatChannel = "whatsapp"
	ChatChannelTelegram ChatChannel = "telegram"
	ChatChannelWebchat  ChatChannel = "webchat"
	ChatChannelAPI      ChatChannel = "api"
)

type ChatSessionStatus string

const (
	ChatSessionStatusActive  ChatSessionStatus = "active"
	ChatSessionStatusClosed  ChatSessionStatus = "closed"
	ChatSessionStatusExpired ChatSessionStatus = "expired"
)

type ChatMessageDirection string

const (
	ChatMessageDirectionInbound  ChatMessageDirection = "inbound"
	ChatMessageDirectionOutbound ChatMessageDirection = "outbound"
	ChatMessageDirectionSystem   ChatMessageDirection = "system"
	ChatMessageDirectionTool     ChatMessageDirection = "tool"
)

type ChatMessageRole string

const (
	ChatMessageRoleUser       ChatMessageRole = "user"
	ChatMessageRoleAssistant  ChatMessageRole = "assistant"
	ChatMessageRoleHumanAgent ChatMessageRole = "human_agent"
	ChatMessageRoleTool       ChatMessageRole = "tool"
	ChatMessageRoleSystem     ChatMessageRole = "system"
)

type ToolDefinitionType string

const (
	ToolDefinitionTypeHTTP     ToolDefinitionType = "http"
	ToolDefinitionTypeWebhook  ToolDefinitionType = "webhook"
	ToolDefinitionTypeWorkflow ToolDefinitionType = "workflow"
	ToolDefinitionTypeInternal ToolDefinitionType = "internal"
)

type ToolDefinitionStatus string

const (
	ToolDefinitionStatusDraft     ToolDefinitionStatus = "draft"
	ToolDefinitionStatusReview    ToolDefinitionStatus = "review"
	ToolDefinitionStatusPublished ToolDefinitionStatus = "published"
	ToolDefinitionStatusArchived  ToolDefinitionStatus = "archived"
)

type ToolApprovalStatus string

const (
	ToolApprovalStatusDraft     ToolApprovalStatus = "draft"
	ToolApprovalStatusInReview  ToolApprovalStatus = "in_review"
	ToolApprovalStatusApproved  ToolApprovalStatus = "approved"
	ToolApprovalStatusPublished ToolApprovalStatus = "published"
	ToolApprovalStatusRejected  ToolApprovalStatus = "rejected"
)

type ToolExecutionStatus string

const (
	ToolExecutionStatusQueued  ToolExecutionStatus = "queued"
	ToolExecutionStatusRunning ToolExecutionStatus = "running"
	ToolExecutionStatusSuccess ToolExecutionStatus = "success"
	ToolExecutionStatusFailed  ToolExecutionStatus = "failed"
	ToolExecutionStatusTimeout ToolExecutionStatus = "timeout"
	ToolExecutionStatusBlocked ToolExecutionStatus = "blocked"
)

type RequestLogLevel string

const (
	RequestLogLevelDebug RequestLogLevel = "DEBUG"
	RequestLogLevelInfo  RequestLogLevel = "INFO"
	RequestLogLevelWarn  RequestLogLevel = "WARN"
	RequestLogLevelError RequestLogLevel = "ERROR"
)

type DeliveryStatus string

const (
	DeliveryStatusQueued    DeliveryStatus = "queued"
	DeliveryStatusSent      DeliveryStatus = "sent"
	DeliveryStatusDelivered DeliveryStatus = "delivered"
	DeliveryStatusFailed    DeliveryStatus = "failed"
)

type AuditActorType string

const (
	AuditActorTypeSystem    AuditActorType = "system"
	AuditActorTypeUser      AuditActorType = "user"
	AuditActorTypeAdmin     AuditActorType = "admin"
	AuditActorTypeDeveloper AuditActorType = "developer"
)

type RuleScopeLevel string

const (
	RuleScopeLevelGlobal  RuleScopeLevel = "global"
	RuleScopeLevelTenant  RuleScopeLevel = "tenant"
	RuleScopeLevelDomain  RuleScopeLevel = "domain"
	RuleScopeLevelChannel RuleScopeLevel = "channel"
	RuleScopeLevelIntent  RuleScopeLevel = "intent"
)

type RuleLifecycleStatus string

const (
	RuleLifecycleStatusDraft     RuleLifecycleStatus = "draft"
	RuleLifecycleStatusReview    RuleLifecycleStatus = "review"
	RuleLifecycleStatusPublished RuleLifecycleStatus = "published"
	RuleLifecycleStatusArchived  RuleLifecycleStatus = "archived"
)

type RuleActionType string

const (
	RuleActionTypeInjectPrompt     RuleActionType = "inject_prompt"
	RuleActionTypeRequireTool      RuleActionType = "require_tool"
	RuleActionTypeDenyResponse     RuleActionType = "deny_response"
	RuleActionTypeFallbackTemplate RuleActionType = "fallback_template"
	RuleActionTypeHandoffHuman     RuleActionType = "handoff_human"
	RuleActionTypeSetGuardrail     RuleActionType = "set_guardrail"
)

type RuleBindingType string

const (
	RuleBindingTypeTenant      RuleBindingType = "tenant"
	RuleBindingTypeDomain      RuleBindingType = "domain"
	RuleBindingTypeChannel     RuleBindingType = "channel"
	RuleBindingTypeIntent      RuleBindingType = "intent"
	RuleBindingTypeUserSegment RuleBindingType = "user_segment"
	RuleBindingTypeTimeWindow  RuleBindingType = "time_window"
)

type RuleExecutionDecision string

const (
	RuleExecutionDecisionSkip    RuleExecutionDecision = "skip"
	RuleExecutionDecisionApply   RuleExecutionDecision = "apply"
	RuleExecutionDecisionBlocked RuleExecutionDecision = "blocked"
	RuleExecutionDecisionError   RuleExecutionDecision = "error"
)

type MessageIntentSource string

const (
	MessageIntentSourceLLM     MessageIntentSource = "llm"
	MessageIntentSourceRule    MessageIntentSource = "rule"
	MessageIntentSourceKeyword MessageIntentSource = "keyword"
	MessageIntentSourceManual  MessageIntentSource = "manual"
)

type HumanAgentStatus string

const (
	HumanAgentStatusOffline   HumanAgentStatus = "offline"
	HumanAgentStatusAvailable HumanAgentStatus = "available"
	HumanAgentStatusBusy      HumanAgentStatus = "busy"
	HumanAgentStatusAway      HumanAgentStatus = "away"
)

type HandoffInitiatedBy string

const (
	HandoffInitiatedByAI     HandoffInitiatedBy = "ai"
	HandoffInitiatedByUser   HandoffInitiatedBy = "user"
	HandoffInitiatedBySystem HandoffInitiatedBy = "system"
	HandoffInitiatedByAgent  HandoffInitiatedBy = "agent"
)

type HandoffPriority string

const (
	HandoffPriorityLow    HandoffPriority = "low"
	HandoffPriorityNormal HandoffPriority = "normal"
	HandoffPriorityHigh   HandoffPriority = "high"
	HandoffPriorityUrgent HandoffPriority = "urgent"
)

type HandoffTicketStatus string

const (
	HandoffTicketStatusPending   HandoffTicketStatus = "pending"
	HandoffTicketStatusQueued    HandoffTicketStatus = "queued"
	HandoffTicketStatusAssigned  HandoffTicketStatus = "assigned"
	HandoffTicketStatusAccepted  HandoffTicketStatus = "accepted"
	HandoffTicketStatusResolved  HandoffTicketStatus = "resolved"
	HandoffTicketStatusCancelled HandoffTicketStatus = "cancelled"
	HandoffTicketStatusExpired   HandoffTicketStatus = "expired"
)

type HandoffAssignmentType string

const (
	HandoffAssignmentTypeAuto         HandoffAssignmentType = "auto"
	HandoffAssignmentTypeManual       HandoffAssignmentType = "manual"
	HandoffAssignmentTypeReassignment HandoffAssignmentType = "reassignment"
)

type HandoffAssignmentStatus string

const (
	HandoffAssignmentStatusAssigned  HandoffAssignmentStatus = "assigned"
	HandoffAssignmentStatusAccepted  HandoffAssignmentStatus = "accepted"
	HandoffAssignmentStatusDeclined  HandoffAssignmentStatus = "declined"
	HandoffAssignmentStatusTimeout   HandoffAssignmentStatus = "timeout"
	HandoffAssignmentStatusReleased  HandoffAssignmentStatus = "released"
	HandoffAssignmentStatusCompleted HandoffAssignmentStatus = "completed"
)

type HandoffAssignmentBy string

const (
	HandoffAssignmentBySystem HandoffAssignmentBy = "system"
	HandoffAssignmentByAI     HandoffAssignmentBy = "ai"
	HandoffAssignmentByAdmin  HandoffAssignmentBy = "admin"
	HandoffAssignmentByAgent  HandoffAssignmentBy = "agent"
)

type HandoffEventType string

const (
	HandoffEventTypeCreated          HandoffEventType = "created"
	HandoffEventTypeQueued           HandoffEventType = "queued"
	HandoffEventTypeAssigned         HandoffEventType = "assigned"
	HandoffEventTypeAccepted         HandoffEventType = "accepted"
	HandoffEventTypeMessageFromUser  HandoffEventType = "message_from_user"
	HandoffEventTypeMessageFromAgent HandoffEventType = "message_from_agent"
	HandoffEventTypeResolved         HandoffEventType = "resolved"
	HandoffEventTypeCancelled        HandoffEventType = "cancelled"
	HandoffEventTypeExpired          HandoffEventType = "expired"
	HandoffEventTypeSLABreach        HandoffEventType = "sla_breach"
	HandoffEventTypeReopened         HandoffEventType = "reopened"
)

type HandoffEventSource string

const (
	HandoffEventSourceAI     HandoffEventSource = "ai"
	HandoffEventSourceSystem HandoffEventSource = "system"
	HandoffEventSourceUser   HandoffEventSource = "user"
	HandoffEventSourceAgent  HandoffEventSource = "agent"
	HandoffEventSourceAdmin  HandoffEventSource = "admin"
)
