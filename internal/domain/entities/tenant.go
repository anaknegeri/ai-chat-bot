package entities

import (
	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type Tenant struct {
	BaseModel
	Code     string         `json:"code" gorm:"column:code;type:varchar(64);not null;uniqueIndex"`
	Name     string         `json:"name" gorm:"column:name;type:varchar(255);not null"`
	Config   datatypes.JSON `json:"config" gorm:"column:config;type:jsonb;not null;default:'{}'::jsonb"`
	IsActive bool           `json:"is_active" gorm:"column:is_active;not null;default:true"`
}

func (Tenant) TableName() string { return "tenants" }

type DomainConfig struct {
	BaseModel
	TenantID    uuid.UUID      `json:"tenant_id" gorm:"column:tenant_id;type:uuid;not null;uniqueIndex:idx_domain_configs_tenant_domain_key"`
	DomainKey   string         `json:"domain_key" gorm:"column:domain_key;type:varchar(100);not null;uniqueIndex:idx_domain_configs_tenant_domain_key"`
	Name        string         `json:"name" gorm:"column:name;type:varchar(255);not null"`
	PromptRules datatypes.JSON `json:"prompt_rules" gorm:"column:prompt_rules;type:jsonb;not null;default:'{}'::jsonb"`
	KBConfig    datatypes.JSON `json:"kb_config" gorm:"column:kb_config;type:jsonb;not null;default:'{}'::jsonb"`
	IsActive    bool           `json:"is_active" gorm:"column:is_active;not null;default:true"`
}

func (DomainConfig) TableName() string { return "domain_configs" }
