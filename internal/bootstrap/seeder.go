package bootstrap

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Seeder struct {
	db *gorm.DB
}

type roleSeed struct {
	Name        string
	Description string
}

var defaultRoles = []roleSeed{
	{Name: "admin", Description: "Administrator with full access"},
	{Name: "operator", Description: "Operator handling daily support operations"},
	{Name: "viewer", Description: "Read-only observer"},
}

func NewSeeder(db *gorm.DB) *Seeder {
	return &Seeder{db: db}
}

func (s *Seeder) Run(ctx context.Context, opts Options) error {
	if s == nil || s.db == nil {
		return errors.New("seeder database is nil")
	}

	resolved := opts.withDefaults()
	if err := resolved.Validate(); err != nil {
		return fmt.Errorf("invalid seed options: %w", err)
	}

	tx, err := s.beginTx(ctx)
	if err != nil {
		return err
	}

	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback().Error
		}
	}()

	tenantID, err := s.upsertTenant(tx, resolved)
	if err != nil {
		return err
	}

	domainConfigID, err := s.upsertDomainConfig(tx, tenantID, resolved)
	if err != nil {
		return err
	}

	_, err = s.upsertUser(tx, tenantID, resolved)
	if err != nil {
		return err
	}

	adminAuthUserID, err := s.upsertLocalAuthUser(tx, tenantID, resolved)
	if err != nil {
		return err
	}

	roleIDs, err := s.upsertRoles(tx, tenantID)
	if err != nil {
		return err
	}

	permissionIDs, err := s.upsertPermissions(tx)
	if err != nil {
		return err
	}

	if err := s.upsertRolePermissions(tx, roleIDs, permissionIDs); err != nil {
		return err
	}

	if err := s.upsertUserRole(tx, adminAuthUserID, roleIDs["admin"]); err != nil {
		return err
	}

	intentIDs, err := s.upsertIntents(tx, tenantID, domainConfigID)
	if err != nil {
		return err
	}

	toolDefinitionID, err := s.upsertToolDefinition(tx, tenantID, domainConfigID)
	if err != nil {
		return err
	}

	if _, err := s.upsertToolDefinitionVersion(tx, toolDefinitionID); err != nil {
		return err
	}

	ruleSetID, err := s.upsertRuleSet(tx, tenantID, domainConfigID)
	if err != nil {
		return err
	}

	ruleSetVersionID, err := s.upsertRuleSetVersion(tx, ruleSetID)
	if err != nil {
		return err
	}

	ruleID, err := s.upsertRule(tx, ruleSetVersionID)
	if err != nil {
		return err
	}

	if err := s.upsertRuleBinding(tx, ruleSetVersionID, resolved.TenantCode); err != nil {
		return err
	}

	humanAgentID, err := s.upsertHumanAgent(tx, tenantID, adminAuthUserID, resolved)
	if err != nil {
		return err
	}

	if err := s.upsertHumanAgentSkills(tx, humanAgentID, intentIDs); err != nil {
		return err
	}

	if err := tx.Exec(
		`UPDATE rules SET action_payload = jsonb_set(action_payload, '{rule_id}', to_jsonb($2::text), true), updated_at = NOW() WHERE id = $1`,
		ruleID,
		ruleID.String(),
	).Error; err != nil {
		return fmt.Errorf("update rule payload with rule id: %w", err)
	}

	if resolved.DryRun {
		if err := tx.Rollback().Error; err != nil {
			return fmt.Errorf("rollback dry run transaction: %w", err)
		}
		committed = true
		return nil
	}

	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("commit seed transaction: %w", err)
	}
	committed = true

	return nil
}

func (s *Seeder) Rollback(ctx context.Context, opts Options) error {
	if s == nil || s.db == nil {
		return errors.New("seeder database is nil")
	}

	resolved := opts.withDefaults()
	if err := resolved.ValidateRollback(); err != nil {
		return fmt.Errorf("invalid rollback options: %w", err)
	}

	tx, err := s.beginTx(ctx)
	if err != nil {
		return err
	}

	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback().Error
		}
	}()

	tenantID, err := s.findTenantID(tx, resolved.TenantCode)
	if err != nil {
		return err
	}
	if tenantID == uuid.Nil {
		if resolved.DryRun {
			if err := tx.Rollback().Error; err != nil {
				return fmt.Errorf("rollback dry run transaction: %w", err)
			}
			committed = true
			return nil
		}
		if err := tx.Commit().Error; err != nil {
			return fmt.Errorf("commit empty rollback transaction: %w", err)
		}
		committed = true
		return nil
	}

	domainConfigID, err := s.findDomainConfigID(tx, tenantID, resolved.DomainKey)
	if err != nil {
		return err
	}

	if err := s.deleteHumanAgentSkills(tx, tenantID); err != nil {
		return err
	}
	if err := s.deleteHumanAgents(tx, tenantID); err != nil {
		return err
	}
	if domainConfigID != uuid.Nil {
		if err := s.deleteRuleBindings(tx, tenantID, domainConfigID); err != nil {
			return err
		}
		if err := s.deleteRules(tx, tenantID, domainConfigID); err != nil {
			return err
		}
		if err := s.deleteRuleSetVersions(tx, tenantID, domainConfigID); err != nil {
			return err
		}
		if err := s.deleteRuleSets(tx, tenantID, domainConfigID); err != nil {
			return err
		}
		if err := s.deleteToolDefinitionVersions(tx, tenantID, domainConfigID); err != nil {
			return err
		}
		if err := s.deleteToolDefinitions(tx, tenantID, domainConfigID); err != nil {
			return err
		}
		if err := s.deleteIntentTaxonomy(tx, tenantID, domainConfigID); err != nil {
			return err
		}
	}

	if err := s.deleteUserRoles(tx, tenantID, resolved.AdminEmail); err != nil {
		return err
	}
	if err := s.deleteRolePermissions(tx, tenantID); err != nil {
		return err
	}
	if err := s.deleteRoles(tx, tenantID); err != nil {
		return err
	}
	if err := s.deleteAuthUser(tx, tenantID, resolved.AdminEmail); err != nil {
		return err
	}
	if err := s.deletePermissionsIfUnused(tx); err != nil {
		return err
	}
	if err := s.deleteUser(tx, tenantID, resolved.UserExternalID); err != nil {
		return err
	}
	if domainConfigID != uuid.Nil {
		if err := s.deleteDomainConfig(tx, tenantID, resolved.DomainKey); err != nil {
			return err
		}
	}

	if resolved.DryRun {
		if err := tx.Rollback().Error; err != nil {
			return fmt.Errorf("rollback dry run transaction: %w", err)
		}
		committed = true
		return nil
	}

	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("commit rollback transaction: %w", err)
	}
	committed = true

	return nil
}

func (s *Seeder) beginTx(ctx context.Context) (*gorm.DB, error) {
	tx := s.db.WithContext(ctx).Begin()
	if tx.Error != nil {
		return nil, fmt.Errorf("begin transaction: %w", tx.Error)
	}
	return tx, nil
}

func (s *Seeder) upsertTenant(tx *gorm.DB, opts Options) (uuid.UUID, error) {
	id, err := queryRequiredID(
		tx,
		`INSERT INTO tenants (code, name, config, is_active)
		 VALUES ($1, $2, '{}'::jsonb, TRUE)
		 ON CONFLICT (code)
		 DO UPDATE SET
			name = EXCLUDED.name,
			is_active = TRUE,
			updated_at = NOW()
		 RETURNING id`,
		opts.TenantCode,
		opts.TenantName,
	)
	if err != nil {
		return uuid.Nil, fmt.Errorf("upsert tenant: %w", err)
	}
	return id, nil
}

func (s *Seeder) upsertDomainConfig(tx *gorm.DB, tenantID uuid.UUID, opts Options) (uuid.UUID, error) {
	id, err := queryRequiredID(
		tx,
		`INSERT INTO domain_configs (tenant_id, domain_key, name, prompt_rules, kb_config, is_active)
		 VALUES ($1, $2, $3, $4::jsonb, $5::jsonb, TRUE)
		 ON CONFLICT (tenant_id, domain_key)
		 DO UPDATE SET
			name = EXCLUDED.name,
			prompt_rules = EXCLUDED.prompt_rules,
			kb_config = EXCLUDED.kb_config,
			is_active = TRUE,
			updated_at = NOW()
		 RETURNING id`,
		tenantID,
		opts.DomainKey,
		opts.DomainName,
		domainPromptRulesJSON,
		domainKnowledgeCfgJSON,
	)
	if err != nil {
		return uuid.Nil, fmt.Errorf("upsert domain config: %w", err)
	}
	return id, nil
}

func (s *Seeder) upsertUser(tx *gorm.DB, tenantID uuid.UUID, opts Options) (uuid.UUID, error) {
	id, err := queryRequiredID(
		tx,
		`INSERT INTO users (tenant_id, external_user_id, name, metadata)
		 VALUES ($1, $2, $3, '{}'::jsonb)
		 ON CONFLICT (tenant_id, external_user_id)
		 DO UPDATE SET
			name = EXCLUDED.name,
			updated_at = NOW()
		 RETURNING id`,
		tenantID,
		opts.UserExternalID,
		opts.UserName,
	)
	if err != nil {
		return uuid.Nil, fmt.Errorf("upsert user: %w", err)
	}
	return id, nil
}

func (s *Seeder) upsertLocalAuthUser(tx *gorm.DB, tenantID uuid.UUID, opts Options) (uuid.UUID, error) {
	id, err := queryRequiredID(
		tx,
		`INSERT INTO auth_users (tenant_id, email, password_hash, auth_provider, provider_subject, name, is_active)
		 VALUES ($1, $2, $3, 'local', NULL, $4, TRUE)
		 ON CONFLICT (tenant_id, email)
		 DO UPDATE SET
			password_hash = EXCLUDED.password_hash,
			auth_provider = 'local',
			provider_subject = NULL,
			name = EXCLUDED.name,
			is_active = TRUE,
			updated_at = NOW()
		 RETURNING id`,
		tenantID,
		opts.AdminEmail,
		opts.AdminPasswordHash,
		opts.AdminName,
	)
	if err != nil {
		return uuid.Nil, fmt.Errorf("upsert local auth user: %w", err)
	}
	return id, nil
}

func (s *Seeder) upsertRoles(tx *gorm.DB, tenantID uuid.UUID) (map[string]uuid.UUID, error) {
	roleIDs := make(map[string]uuid.UUID, len(defaultRoles))

	for _, role := range defaultRoles {
		id, err := queryRequiredID(
			tx,
			`INSERT INTO roles (tenant_id, name, description, is_system, is_active)
			 VALUES ($1, $2, $3, TRUE, TRUE)
			 ON CONFLICT (tenant_id, name)
			 DO UPDATE SET
				description = EXCLUDED.description,
				is_system = TRUE,
				is_active = TRUE,
				updated_at = NOW()
			 RETURNING id`,
			tenantID,
			role.Name,
			role.Description,
		)
		if err != nil {
			return nil, fmt.Errorf("upsert role %q: %w", role.Name, err)
		}
		roleIDs[role.Name] = id
	}

	return roleIDs, nil
}

func (s *Seeder) upsertPermissions(tx *gorm.DB) (map[string]uuid.UUID, error) {
	permissionIDs := make(map[string]uuid.UUID, len(defaultPermissions))

	for _, permission := range defaultPermissions {
		id, err := queryRequiredID(
			tx,
			`INSERT INTO permissions (code, name, description, resource, action, is_active)
			 VALUES ($1, $2, $3, $4, $5, TRUE)
			 ON CONFLICT (code)
			 DO UPDATE SET
				name = EXCLUDED.name,
				description = EXCLUDED.description,
				resource = EXCLUDED.resource,
				action = EXCLUDED.action,
				is_active = TRUE,
				updated_at = NOW()
			 RETURNING id`,
			permission.Code,
			permission.Name,
			permission.Description,
			permission.Resource,
			permission.Action,
		)
		if err != nil {
			return nil, fmt.Errorf("upsert permission %q: %w", permission.Code, err)
		}
		permissionIDs[permission.Code] = id
	}

	return permissionIDs, nil
}

func (s *Seeder) upsertRolePermissions(tx *gorm.DB, roleIDs map[string]uuid.UUID, permissionIDs map[string]uuid.UUID) error {
	for roleName, permissionCodes := range defaultRolePermissions {
		roleID, ok := roleIDs[roleName]
		if !ok || roleID == uuid.Nil {
			return fmt.Errorf("role id not found for %q", roleName)
		}

		for _, permissionCode := range permissionCodes {
			permissionID, exists := permissionIDs[permissionCode]
			if !exists || permissionID == uuid.Nil {
				return fmt.Errorf("permission id not found for %q", permissionCode)
			}

			if err := tx.Exec(
				`INSERT INTO role_permissions (role_id, permission_id)
				 VALUES ($1, $2)
				 ON CONFLICT (role_id, permission_id) DO NOTHING`,
				roleID,
				permissionID,
			).Error; err != nil {
				return fmt.Errorf("upsert role permission role=%s permission=%s: %w", roleName, permissionCode, err)
			}
		}
	}

	return nil
}

func (s *Seeder) upsertUserRole(tx *gorm.DB, authUserID uuid.UUID, adminRoleID uuid.UUID) error {
	if adminRoleID == uuid.Nil {
		return errors.New("admin role id is nil")
	}

	if err := tx.Exec(
		`INSERT INTO user_roles (auth_user_id, role_id, assigned_by_auth_user_id, is_active)
		 VALUES ($1, $2, $1, TRUE)
		 ON CONFLICT (auth_user_id, role_id)
		 DO UPDATE SET is_active = TRUE`,
		authUserID,
		adminRoleID,
	).Error; err != nil {
		return fmt.Errorf("upsert user role: %w", err)
	}

	return nil
}

func (s *Seeder) upsertIntents(tx *gorm.DB, tenantID uuid.UUID, domainConfigID uuid.UUID) (map[string]uuid.UUID, error) {
	intentIDs := make(map[string]uuid.UUID, len(defaultIntents))

	for _, intent := range defaultIntents {
		id, err := queryRequiredID(
			tx,
			`INSERT INTO intent_taxonomy (tenant_id, domain_config_id, intent_key, name, description, intent_group, default_handoff, is_active)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, TRUE)
			 ON CONFLICT (tenant_id, domain_config_id, intent_key)
			 DO UPDATE SET
				name = EXCLUDED.name,
				description = EXCLUDED.description,
				intent_group = EXCLUDED.intent_group,
				default_handoff = EXCLUDED.default_handoff,
				is_active = TRUE,
				updated_at = NOW()
			 RETURNING id`,
			tenantID,
			domainConfigID,
			intent.IntentKey,
			intent.Name,
			intent.Description,
			intent.IntentGroup,
			intent.DefaultHandoff,
		)
		if err != nil {
			return nil, fmt.Errorf("upsert intent %q: %w", intent.IntentKey, err)
		}
		intentIDs[intent.IntentKey] = id
	}

	return intentIDs, nil
}

func (s *Seeder) upsertToolDefinition(tx *gorm.DB, tenantID uuid.UUID, domainConfigID uuid.UUID) (uuid.UUID, error) {
	id, err := queryRequiredID(
		tx,
		`INSERT INTO tool_definitions (tenant_id, domain_config_id, slug, name, description, tool_type, current_version, status, is_active, owner_ref)
		 VALUES ($1, $2, $3, $4, $5, 'internal', 1, 'published', TRUE, $6)
		 ON CONFLICT (tenant_id, domain_config_id, slug)
		 DO UPDATE SET
			name = EXCLUDED.name,
			description = EXCLUDED.description,
			tool_type = 'internal',
			current_version = 1,
			status = 'published',
			is_active = TRUE,
			owner_ref = EXCLUDED.owner_ref,
			updated_at = NOW()
		 RETURNING id`,
		tenantID,
		domainConfigID,
		defaultToolSlug,
		defaultToolName,
		defaultToolDescription,
		defaultCreatedBy,
	)
	if err != nil {
		return uuid.Nil, fmt.Errorf("upsert tool definition: %w", err)
	}
	return id, nil
}

func (s *Seeder) upsertToolDefinitionVersion(tx *gorm.DB, toolDefinitionID uuid.UUID) (uuid.UUID, error) {
	id, err := queryRequiredID(
		tx,
		`INSERT INTO tool_definition_versions (
			tool_definition_id,
			version,
			input_schema,
			output_schema,
			execution_config,
			headers_template,
			timeout_ms,
			approval_status,
			approved_by,
			approved_at,
			published_at,
			created_by
		 ) VALUES (
			$1,
			1,
			$2::jsonb,
			$3::jsonb,
			$4::jsonb,
			$5::jsonb,
			5000,
			'published',
			$6,
			NOW(),
			NOW(),
			$6
		 )
		 ON CONFLICT (tool_definition_id, version)
		 DO UPDATE SET
			input_schema = EXCLUDED.input_schema,
			output_schema = EXCLUDED.output_schema,
			execution_config = EXCLUDED.execution_config,
			headers_template = EXCLUDED.headers_template,
			timeout_ms = EXCLUDED.timeout_ms,
			approval_status = 'published',
			approved_by = EXCLUDED.approved_by,
			approved_at = EXCLUDED.approved_at,
			published_at = EXCLUDED.published_at
		 RETURNING id`,
		toolDefinitionID,
		toolInputSchemaJSON,
		toolOutputSchemaJSON,
		toolExecConfigJSON,
		toolHeadersTemplateJSON,
		defaultCreatedBy,
	)
	if err != nil {
		return uuid.Nil, fmt.Errorf("upsert tool definition version: %w", err)
	}
	return id, nil
}

func (s *Seeder) upsertRuleSet(tx *gorm.DB, tenantID uuid.UUID, domainConfigID uuid.UUID) (uuid.UUID, error) {
	existingID, err := queryOptionalID(
		tx,
		`SELECT id
		 FROM rule_sets
		 WHERE tenant_id = $1
		   AND domain_config_id = $2
		   AND name = $3
		   AND scope_level = 'tenant'
		 LIMIT 1`,
		tenantID,
		domainConfigID,
		defaultRuleSetName,
	)
	if err != nil {
		return uuid.Nil, fmt.Errorf("find existing rule set: %w", err)
	}

	if existingID != uuid.Nil {
		if err := tx.Exec(
			`UPDATE rule_sets
			 SET description = $2,
				 status = 'published',
				 current_version = 1,
				 is_active = TRUE,
				 updated_by = $3,
				 updated_at = NOW()
			 WHERE id = $1`,
			existingID,
			"Default tenant rule set for handoff path",
			defaultCreatedBy,
		).Error; err != nil {
			return uuid.Nil, fmt.Errorf("update existing rule set: %w", err)
		}
		return existingID, nil
	}

	id, err := queryRequiredID(
		tx,
		`INSERT INTO rule_sets (tenant_id, domain_config_id, name, description, scope_level, status, current_version, is_active, created_by, updated_by)
		 VALUES ($1, $2, $3, $4, 'tenant', 'published', 1, TRUE, $5, $5)
		 RETURNING id`,
		tenantID,
		domainConfigID,
		defaultRuleSetName,
		"Default tenant rule set for handoff path",
		defaultCreatedBy,
	)
	if err != nil {
		return uuid.Nil, fmt.Errorf("insert rule set: %w", err)
	}
	return id, nil
}

func (s *Seeder) upsertRuleSetVersion(tx *gorm.DB, ruleSetID uuid.UUID) (uuid.UUID, error) {
	id, err := queryRequiredID(
		tx,
		`INSERT INTO rule_set_versions (rule_set_id, version, status, notes, approved_by, approved_at, published_at, created_by)
		 VALUES ($1, 1, 'published', $2, $3, NOW(), NOW(), $3)
		 ON CONFLICT (rule_set_id, version)
		 DO UPDATE SET
			status = 'published',
			notes = EXCLUDED.notes,
			approved_by = EXCLUDED.approved_by,
			approved_at = EXCLUDED.approved_at,
			published_at = EXCLUDED.published_at
		 RETURNING id`,
		ruleSetID,
		"Initial bootstrap published version",
		defaultCreatedBy,
	)
	if err != nil {
		return uuid.Nil, fmt.Errorf("upsert rule set version: %w", err)
	}
	return id, nil
}

func (s *Seeder) upsertRule(tx *gorm.DB, ruleSetVersionID uuid.UUID) (uuid.UUID, error) {
	existingID, err := queryOptionalID(
		tx,
		`SELECT id
		 FROM rules
		 WHERE rule_set_version_id = $1
		   AND name = $2
		   AND priority = 10
		 LIMIT 1`,
		ruleSetVersionID,
		defaultRuleName,
	)
	if err != nil {
		return uuid.Nil, fmt.Errorf("find existing rule: %w", err)
	}

	if existingID != uuid.Nil {
		if err := tx.Exec(
			`UPDATE rules
			 SET condition_expression = $2::jsonb,
				 action_type = 'handoff_human',
				 action_payload = $3::jsonb,
				 stop_on_match = TRUE,
				 is_active = TRUE,
				 updated_at = NOW()
			 WHERE id = $1`,
			existingID,
			ruleConditionJSON,
			ruleActionPayloadJSON,
		).Error; err != nil {
			return uuid.Nil, fmt.Errorf("update existing rule: %w", err)
		}
		return existingID, nil
	}

	id, err := queryRequiredID(
		tx,
		`INSERT INTO rules (rule_set_version_id, name, priority, condition_expression, action_type, action_payload, stop_on_match, is_active)
		 VALUES ($1, $2, 10, $3::jsonb, 'handoff_human', $4::jsonb, TRUE, TRUE)
		 RETURNING id`,
		ruleSetVersionID,
		defaultRuleName,
		ruleConditionJSON,
		ruleActionPayloadJSON,
	)
	if err != nil {
		return uuid.Nil, fmt.Errorf("insert rule: %w", err)
	}
	return id, nil
}

func (s *Seeder) upsertRuleBinding(tx *gorm.DB, ruleSetVersionID uuid.UUID, tenantCode string) error {
	if err := tx.Exec(
		`INSERT INTO rule_bindings (rule_set_version_id, binding_type, binding_value, is_active)
		 VALUES ($1, 'tenant', $2, TRUE)
		 ON CONFLICT (rule_set_version_id, binding_type, binding_value)
		 DO UPDATE SET is_active = TRUE`,
		ruleSetVersionID,
		tenantCode,
	).Error; err != nil {
		return fmt.Errorf("upsert rule binding: %w", err)
	}

	return nil
}

func (s *Seeder) upsertHumanAgent(tx *gorm.DB, tenantID uuid.UUID, authUserID uuid.UUID, opts Options) (uuid.UUID, error) {
	id, err := queryRequiredID(
		tx,
		`INSERT INTO human_agents (
			tenant_id,
			auth_user_id,
			external_agent_id,
			name,
			email,
			status,
			max_active_tickets,
			current_active_tickets,
			metadata,
			is_active
		 ) VALUES (
			$1,
			$2,
			$3,
			$4,
			$5,
			'available',
			5,
			0,
			$6::jsonb,
			TRUE
		 )
		 ON CONFLICT (tenant_id, external_agent_id)
		 DO UPDATE SET
			auth_user_id = EXCLUDED.auth_user_id,
			name = EXCLUDED.name,
			email = EXCLUDED.email,
			status = 'available',
			max_active_tickets = EXCLUDED.max_active_tickets,
			current_active_tickets = 0,
			metadata = EXCLUDED.metadata,
			is_active = TRUE,
			updated_at = NOW()
		 RETURNING id`,
		tenantID,
		authUserID,
		defaultHumanAgentRef,
		opts.AdminName,
		opts.AdminEmail,
		humanAgentMetadataJSON,
	)
	if err != nil {
		return uuid.Nil, fmt.Errorf("upsert human agent: %w", err)
	}
	return id, nil
}

func (s *Seeder) upsertHumanAgentSkills(tx *gorm.DB, humanAgentID uuid.UUID, intentIDs map[string]uuid.UUID) error {
	for _, intent := range defaultIntents {
		intentID, ok := intentIDs[intent.IntentKey]
		if !ok || intentID == uuid.Nil {
			return fmt.Errorf("intent id not found for %q", intent.IntentKey)
		}

		if err := tx.Exec(
			`INSERT INTO human_agent_skills (agent_id, intent_taxonomy_id, skill_key, proficiency_level, is_active)
			 VALUES ($1, $2, $3, $4, TRUE)
			 ON CONFLICT (agent_id, skill_key)
			 DO UPDATE SET
				intent_taxonomy_id = EXCLUDED.intent_taxonomy_id,
				proficiency_level = EXCLUDED.proficiency_level,
				is_active = TRUE`,
			humanAgentID,
			intentID,
			intent.SkillKey,
			intent.Proficiency,
		).Error; err != nil {
			return fmt.Errorf("upsert human agent skill %q: %w", intent.SkillKey, err)
		}
	}

	return nil
}

func (s *Seeder) findTenantID(tx *gorm.DB, tenantCode string) (uuid.UUID, error) {
	id, err := queryOptionalID(
		tx,
		`SELECT id FROM tenants WHERE code = $1 LIMIT 1`,
		tenantCode,
	)
	if err != nil {
		return uuid.Nil, fmt.Errorf("find tenant id: %w", err)
	}
	return id, nil
}

func (s *Seeder) findDomainConfigID(tx *gorm.DB, tenantID uuid.UUID, domainKey string) (uuid.UUID, error) {
	id, err := queryOptionalID(
		tx,
		`SELECT id FROM domain_configs WHERE tenant_id = $1 AND domain_key = $2 LIMIT 1`,
		tenantID,
		domainKey,
	)
	if err != nil {
		return uuid.Nil, fmt.Errorf("find domain config id: %w", err)
	}
	return id, nil
}

func (s *Seeder) deleteHumanAgentSkills(tx *gorm.DB, tenantID uuid.UUID) error {
	if err := tx.Exec(
		`DELETE FROM human_agent_skills
		 WHERE agent_id IN (
			SELECT id FROM human_agents WHERE tenant_id = $1 AND external_agent_id = $2
		 )`,
		tenantID,
		defaultHumanAgentRef,
	).Error; err != nil {
		return fmt.Errorf("delete human agent skills: %w", err)
	}
	return nil
}

func (s *Seeder) deleteHumanAgents(tx *gorm.DB, tenantID uuid.UUID) error {
	if err := tx.Exec(
		`DELETE FROM human_agents WHERE tenant_id = $1 AND external_agent_id = $2`,
		tenantID,
		defaultHumanAgentRef,
	).Error; err != nil {
		return fmt.Errorf("delete human agents: %w", err)
	}
	return nil
}

func (s *Seeder) deleteRuleBindings(tx *gorm.DB, tenantID uuid.UUID, domainConfigID uuid.UUID) error {
	if err := tx.Exec(
		`DELETE FROM rule_bindings
		 WHERE rule_set_version_id IN (
			SELECT rsv.id
			FROM rule_set_versions rsv
			JOIN rule_sets rs ON rs.id = rsv.rule_set_id
			WHERE rs.tenant_id = $1
			  AND rs.domain_config_id = $2
			  AND rs.name = $3
			  AND rs.scope_level = 'tenant'
			  AND rsv.version = 1
		 )`,
		tenantID,
		domainConfigID,
		defaultRuleSetName,
	).Error; err != nil {
		return fmt.Errorf("delete rule bindings: %w", err)
	}
	return nil
}

func (s *Seeder) deleteRules(tx *gorm.DB, tenantID uuid.UUID, domainConfigID uuid.UUID) error {
	if err := tx.Exec(
		`DELETE FROM rules
		 WHERE rule_set_version_id IN (
			SELECT rsv.id
			FROM rule_set_versions rsv
			JOIN rule_sets rs ON rs.id = rsv.rule_set_id
			WHERE rs.tenant_id = $1
			  AND rs.domain_config_id = $2
			  AND rs.name = $3
			  AND rs.scope_level = 'tenant'
			  AND rsv.version = 1
		 )`,
		tenantID,
		domainConfigID,
		defaultRuleSetName,
	).Error; err != nil {
		return fmt.Errorf("delete rules: %w", err)
	}
	return nil
}

func (s *Seeder) deleteRuleSetVersions(tx *gorm.DB, tenantID uuid.UUID, domainConfigID uuid.UUID) error {
	if err := tx.Exec(
		`DELETE FROM rule_set_versions
		 WHERE rule_set_id IN (
			SELECT id
			FROM rule_sets
			WHERE tenant_id = $1
			  AND domain_config_id = $2
			  AND name = $3
			  AND scope_level = 'tenant'
		 )
		 AND version = 1`,
		tenantID,
		domainConfigID,
		defaultRuleSetName,
	).Error; err != nil {
		return fmt.Errorf("delete rule set versions: %w", err)
	}
	return nil
}

func (s *Seeder) deleteRuleSets(tx *gorm.DB, tenantID uuid.UUID, domainConfigID uuid.UUID) error {
	if err := tx.Exec(
		`DELETE FROM rule_sets
		 WHERE tenant_id = $1
		   AND domain_config_id = $2
		   AND name = $3
		   AND scope_level = 'tenant'`,
		tenantID,
		domainConfigID,
		defaultRuleSetName,
	).Error; err != nil {
		return fmt.Errorf("delete rule sets: %w", err)
	}
	return nil
}

func (s *Seeder) deleteToolDefinitionVersions(tx *gorm.DB, tenantID uuid.UUID, domainConfigID uuid.UUID) error {
	if err := tx.Exec(
		`DELETE FROM tool_definition_versions
		 WHERE tool_definition_id IN (
			SELECT id
			FROM tool_definitions
			WHERE tenant_id = $1
			  AND domain_config_id = $2
			  AND slug = $3
		 )
		 AND version = 1`,
		tenantID,
		domainConfigID,
		defaultToolSlug,
	).Error; err != nil {
		return fmt.Errorf("delete tool definition versions: %w", err)
	}
	return nil
}

func (s *Seeder) deleteToolDefinitions(tx *gorm.DB, tenantID uuid.UUID, domainConfigID uuid.UUID) error {
	if err := tx.Exec(
		`DELETE FROM tool_definitions
		 WHERE tenant_id = $1
		   AND domain_config_id = $2
		   AND slug = $3`,
		tenantID,
		domainConfigID,
		defaultToolSlug,
	).Error; err != nil {
		return fmt.Errorf("delete tool definitions: %w", err)
	}
	return nil
}

func (s *Seeder) deleteIntentTaxonomy(tx *gorm.DB, tenantID uuid.UUID, domainConfigID uuid.UUID) error {
	if err := tx.Exec(
		`DELETE FROM intent_taxonomy
		 WHERE tenant_id = $1
		   AND domain_config_id = $2
		   AND intent_key IN ('general_support', 'handoff_request')`,
		tenantID,
		domainConfigID,
	).Error; err != nil {
		return fmt.Errorf("delete intent taxonomy: %w", err)
	}
	return nil
}

func (s *Seeder) deleteUserRoles(tx *gorm.DB, tenantID uuid.UUID, adminEmail string) error {
	if err := tx.Exec(
		`DELETE FROM user_roles
		 WHERE auth_user_id IN (
			SELECT id FROM auth_users WHERE tenant_id = $1 AND email = $2
		 )`,
		tenantID,
		adminEmail,
	).Error; err != nil {
		return fmt.Errorf("delete user roles: %w", err)
	}
	return nil
}

func (s *Seeder) deleteRolePermissions(tx *gorm.DB, tenantID uuid.UUID) error {
	if err := tx.Exec(
		`DELETE FROM role_permissions
		 WHERE role_id IN (
			SELECT id
			FROM roles
			WHERE tenant_id = $1
			  AND name IN ('admin', 'operator', 'viewer')
		 )`,
		tenantID,
	).Error; err != nil {
		return fmt.Errorf("delete role permissions: %w", err)
	}
	return nil
}

func (s *Seeder) deleteRoles(tx *gorm.DB, tenantID uuid.UUID) error {
	if err := tx.Exec(
		`DELETE FROM roles
		 WHERE tenant_id = $1
		   AND name IN ('admin', 'operator', 'viewer')`,
		tenantID,
	).Error; err != nil {
		return fmt.Errorf("delete roles: %w", err)
	}
	return nil
}

func (s *Seeder) deleteAuthUser(tx *gorm.DB, tenantID uuid.UUID, adminEmail string) error {
	if err := tx.Exec(
		`DELETE FROM auth_users WHERE tenant_id = $1 AND email = $2`,
		tenantID,
		adminEmail,
	).Error; err != nil {
		return fmt.Errorf("delete auth user: %w", err)
	}
	return nil
}

func (s *Seeder) deletePermissionsIfUnused(tx *gorm.DB) error {
	codes := make([]string, 0, len(defaultPermissions))
	for _, permission := range defaultPermissions {
		codes = append(codes, permission.Code)
	}
	placeholders := make([]string, 0, len(codes))
	args := make([]any, 0, len(codes))
	for i, code := range codes {
		placeholders = append(placeholders, fmt.Sprintf("$%d", i+1))
		args = append(args, code)
	}

	query := fmt.Sprintf(
		`DELETE FROM permissions p
		 WHERE p.code IN (%s)
		   AND NOT EXISTS (
			SELECT 1 FROM role_permissions rp WHERE rp.permission_id = p.id
		 )`,
		strings.Join(placeholders, ", "),
	)

	if err := tx.Exec(query, args...).Error; err != nil {
		return fmt.Errorf("delete permissions if unused: %w", err)
	}
	return nil
}

func (s *Seeder) deleteUser(tx *gorm.DB, tenantID uuid.UUID, externalUserID string) error {
	if err := tx.Exec(
		`DELETE FROM users WHERE tenant_id = $1 AND external_user_id = $2`,
		tenantID,
		externalUserID,
	).Error; err != nil {
		return fmt.Errorf("delete users: %w", err)
	}
	return nil
}

func (s *Seeder) deleteDomainConfig(tx *gorm.DB, tenantID uuid.UUID, domainKey string) error {
	if err := tx.Exec(
		`DELETE FROM domain_configs WHERE tenant_id = $1 AND domain_key = $2`,
		tenantID,
		domainKey,
	).Error; err != nil {
		return fmt.Errorf("delete domain config: %w", err)
	}
	return nil
}

func queryRequiredID(tx *gorm.DB, query string, args ...any) (uuid.UUID, error) {
	var id uuid.UUID
	row := tx.Raw(query, args...).Row()
	if err := row.Scan(&id); err != nil {
		return uuid.Nil, err
	}
	if id == uuid.Nil {
		return uuid.Nil, errors.New("query returned nil uuid")
	}
	return id, nil
}

func queryOptionalID(tx *gorm.DB, query string, args ...any) (uuid.UUID, error) {
	var id uuid.UUID
	row := tx.Raw(query, args...).Row()
	if err := row.Scan(&id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return uuid.Nil, nil
		}
		return uuid.Nil, err
	}
	return id, nil
}
