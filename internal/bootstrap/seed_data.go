package bootstrap

const (
	defaultTenantCode       = "default"
	defaultTenantName       = "Default Tenant"
	defaultDomainKey        = "default"
	defaultDomainName       = "Default Domain"
	defaultUserExternalID   = "bootstrap-user"
	defaultUserName         = "Bootstrap User"
	defaultAdminEmail       = "admin@default.local"
	defaultAdminName        = "Bootstrap Admin"
	defaultHumanAgentRef    = "bootstrap-agent"
	defaultRuleSetName      = "Default Tenant Rules"
	defaultRuleName         = "Auto Handoff Rule"
	defaultToolSlug         = "handoff-placeholder"
	defaultToolName         = "Handoff Placeholder Tool"
	defaultToolDescription  = "Internal placeholder tool for handoff path"
	defaultCreatedBy        = "bootstrap-seeder"
	domainPromptRulesJSON   = `{"style":"default"}`
	domainKnowledgeCfgJSON  = `{"mode":"basic"}`
	toolInputSchemaJSON     = `{"type":"object","properties":{"ticket_id":{"type":"string"}},"required":["ticket_id"]}`
	toolOutputSchemaJSON    = `{"type":"object","properties":{"status":{"type":"string"}},"required":["status"]}`
	toolExecConfigJSON      = `{"mode":"internal"}`
	toolHeadersTemplateJSON = `{"x-seed":"bootstrap"}`
	ruleConditionJSON       = `{"intent":"handoff_request"}`
	ruleActionPayloadJSON   = `{"reason":"customer_requested_human"}`
	humanAgentMetadataJSON  = `{"source":"seed"}`
)

type permissionSeed struct {
	Code        string
	Name        string
	Description string
	Resource    string
	Action      string
}

type intentSeed struct {
	IntentKey      string
	Name           string
	Description    string
	IntentGroup    string
	DefaultHandoff bool
	SkillKey       string
	Proficiency    int
}

var defaultPermissions = []permissionSeed{
	{Code: "tenant.manage", Name: "Manage Tenant", Description: "Manage tenant configuration", Resource: "tenant", Action: "manage"},
	{Code: "auth.manage", Name: "Manage Auth", Description: "Manage authentication users", Resource: "auth", Action: "manage"},
	{Code: "chat.read", Name: "Read Chat", Description: "Read chat sessions and messages", Resource: "chat", Action: "read"},
	{Code: "chat.write", Name: "Write Chat", Description: "Create chat sessions and send messages", Resource: "chat", Action: "write"},
	{Code: "tools.manage", Name: "Manage Tools", Description: "Manage internal tools", Resource: "tools", Action: "manage"},
	{Code: "rules.manage", Name: "Manage Rules", Description: "Manage routing and policy rules", Resource: "rules", Action: "manage"},
	{Code: "handoff.manage", Name: "Manage Handoff", Description: "Manage human handoff tickets", Resource: "handoff", Action: "manage"},
	{Code: "audit.read", Name: "Read Audit", Description: "Read audit events", Resource: "audit", Action: "read"},
}

var defaultRolePermissions = map[string][]string{
	"admin": {
		"tenant.manage",
		"auth.manage",
		"chat.read",
		"chat.write",
		"tools.manage",
		"rules.manage",
		"handoff.manage",
		"audit.read",
	},
	"operator": {
		"chat.read",
		"chat.write",
		"handoff.manage",
	},
	"viewer": {
		"chat.read",
		"audit.read",
	},
}

var defaultIntents = []intentSeed{
	{
		IntentKey:      "general_support",
		Name:           "General Support",
		Description:    "General conversation and support intent",
		IntentGroup:    "support",
		DefaultHandoff: false,
		SkillKey:       "general_support",
		Proficiency:    4,
	},
	{
		IntentKey:      "handoff_request",
		Name:           "Handoff Request",
		Description:    "User explicitly asks for human handoff",
		IntentGroup:    "handoff",
		DefaultHandoff: true,
		SkillKey:       "handoff_request",
		Proficiency:    5,
	},
}
