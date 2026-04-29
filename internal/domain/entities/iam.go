package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type User struct {
	BaseModel
	TenantID       uuid.UUID      `json:"tenant_id" gorm:"column:tenant_id;type:uuid;not null;uniqueIndex:idx_users_tenant_external_user_id"`
	ExternalUserID string         `json:"external_user_id" gorm:"column:external_user_id;type:varchar(255);not null;uniqueIndex:idx_users_tenant_external_user_id"`
	Name           *string        `json:"name,omitempty" gorm:"column:name;type:varchar(255)"`
	Metadata       datatypes.JSON `json:"metadata" gorm:"column:metadata;type:jsonb;not null;default:'{}'::jsonb"`
}

func (User) TableName() string { return "users" }

type AuthUser struct {
	BaseModel
	TenantID        uuid.UUID    `json:"tenant_id" gorm:"column:tenant_id;type:uuid;not null;uniqueIndex:idx_auth_users_tenant_email"`
	Email           string       `json:"email" gorm:"column:email;type:varchar(255);not null;uniqueIndex:idx_auth_users_tenant_email"`
	PasswordHash    *string      `json:"password_hash,omitempty" gorm:"column:password_hash;type:text"`
	AuthProvider    AuthProvider `json:"auth_provider" gorm:"column:auth_provider;type:varchar(30);not null;default:'local';uniqueIndex:idx_auth_users_tenant_provider_subject"`
	ProviderSubject *string      `json:"provider_subject,omitempty" gorm:"column:provider_subject;type:varchar(255);uniqueIndex:idx_auth_users_tenant_provider_subject"`
	Name            *string      `json:"name,omitempty" gorm:"column:name;type:varchar(255)"`
	IsActive        bool         `json:"is_active" gorm:"column:is_active;not null;default:true"`
	LastLoginAt     *time.Time   `json:"last_login_at,omitempty" gorm:"column:last_login_at"`
}

func (AuthUser) TableName() string { return "auth_users" }

type Role struct {
	BaseModel
	TenantID    uuid.UUID `json:"tenant_id" gorm:"column:tenant_id;type:uuid;not null;uniqueIndex:idx_roles_tenant_name"`
	Name        string    `json:"name" gorm:"column:name;type:varchar(100);not null;uniqueIndex:idx_roles_tenant_name"`
	Description *string   `json:"description,omitempty" gorm:"column:description;type:text"`
	IsSystem    bool      `json:"is_system" gorm:"column:is_system;not null;default:false"`
	IsActive    bool      `json:"is_active" gorm:"column:is_active;not null;default:true;index:idx_roles_tenant_active,priority:2"`
}

func (Role) TableName() string { return "roles" }

type Permission struct {
	BaseModel
	Code        string  `json:"code" gorm:"column:code;type:varchar(120);not null;uniqueIndex"`
	Name        string  `json:"name" gorm:"column:name;type:varchar(120);not null"`
	Description *string `json:"description,omitempty" gorm:"column:description;type:text"`
	Resource    *string `json:"resource,omitempty" gorm:"column:resource;type:varchar(100);index:idx_permissions_resource_action,priority:1"`
	Action      *string `json:"action,omitempty" gorm:"column:action;type:varchar(100);index:idx_permissions_resource_action,priority:2"`
	IsActive    bool    `json:"is_active" gorm:"column:is_active;not null;default:true"`
}

func (Permission) TableName() string { return "permissions" }

type RolePermission struct {
	BaseModelNoUpdatedAt
	RoleID       uuid.UUID `json:"role_id" gorm:"column:role_id;type:uuid;not null;uniqueIndex:idx_role_permissions_role_permission;index:idx_role_permissions_role_id"`
	PermissionID uuid.UUID `json:"permission_id" gorm:"column:permission_id;type:uuid;not null;uniqueIndex:idx_role_permissions_role_permission;index:idx_role_permissions_permission_id"`
}

func (RolePermission) TableName() string { return "role_permissions" }

type UserRole struct {
	BaseModelNoUpdatedAt
	AuthUserID           uuid.UUID  `json:"auth_user_id" gorm:"column:auth_user_id;type:uuid;not null;uniqueIndex:idx_user_roles_auth_user_role;index:idx_user_roles_auth_user_active,priority:1"`
	RoleID               uuid.UUID  `json:"role_id" gorm:"column:role_id;type:uuid;not null;uniqueIndex:idx_user_roles_auth_user_role;index:idx_user_roles_role_active,priority:1"`
	AssignedByAuthUserID *uuid.UUID `json:"assigned_by_auth_user_id,omitempty" gorm:"column:assigned_by_auth_user_id;type:uuid"`
	AssignedAt           time.Time  `json:"assigned_at" gorm:"column:assigned_at;not null;default:now()"`
	ExpiresAt            *time.Time `json:"expires_at,omitempty" gorm:"column:expires_at"`
	IsActive             bool       `json:"is_active" gorm:"column:is_active;not null;default:true;index:idx_user_roles_auth_user_active,priority:2;index:idx_user_roles_role_active,priority:2"`
}

func (UserRole) TableName() string { return "user_roles" }
