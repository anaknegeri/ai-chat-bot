package entities

import (
	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type KnowledgeDocument struct {
	BaseModel
	TenantID       uuid.UUID      `json:"tenant_id" gorm:"column:tenant_id;type:uuid;not null;uniqueIndex:idx_knowledge_documents_tenant_domain_document,priority:1;index:idx_knowledge_documents_tenant_domain,priority:1"`
	DomainConfigID *uuid.UUID     `json:"domain_config_id,omitempty" gorm:"column:domain_config_id;type:uuid;uniqueIndex:idx_knowledge_documents_tenant_domain_document,priority:2;index:idx_knowledge_documents_tenant_domain,priority:2"`
	DocumentKey    string         `json:"document_key" gorm:"column:document_key;type:varchar(255);not null;uniqueIndex:idx_knowledge_documents_tenant_domain_document,priority:3"`
	Source         *string        `json:"source,omitempty" gorm:"column:source;type:varchar(255)"`
	Title          *string        `json:"title,omitempty" gorm:"column:title;type:varchar(500)"`
	ContentHash    *string        `json:"content_hash,omitempty" gorm:"column:content_hash;type:varchar(128)"`
	Metadata       datatypes.JSON `json:"metadata" gorm:"column:metadata;type:jsonb;not null;default:'{}'::jsonb"`
	IsActive       bool           `json:"is_active" gorm:"column:is_active;not null;default:true"`
}

func (KnowledgeDocument) TableName() string { return "knowledge_documents" }
