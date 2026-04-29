package entities

import (
	"time"

	"github.com/google/uuid"
)

type BaseModel struct {
	ID        uuid.UUID `json:"id" gorm:"column:id;type:uuid;primaryKey;default:gen_random_uuid()"`
	CreatedAt time.Time `json:"created_at" gorm:"column:created_at;not null;default:now()"`
	UpdatedAt time.Time `json:"updated_at" gorm:"column:updated_at;not null;default:now()"`
}

type BaseModelNoUpdatedAt struct {
	ID        uuid.UUID `json:"id" gorm:"column:id;type:uuid;primaryKey;default:gen_random_uuid()"`
	CreatedAt time.Time `json:"created_at" gorm:"column:created_at;not null;default:now()"`
}
