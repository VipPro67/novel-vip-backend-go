package model

import (
	"time"

	"github.com/google/uuid"
)

// Base mirrors Spring's BaseEntity.
// Every model embeds this struct.
type Base struct {
	ID        uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	CreatedAt time.Time  `json:"createdAt"`
	UpdatedAt time.Time  `json:"updatedAt"`
	CreatedBy *uuid.UUID `gorm:"type:uuid" json:"createdBy,omitempty"`
	UpdatedBy *uuid.UUID `gorm:"type:uuid" json:"updatedBy,omitempty"`
	IsDeleted bool       `gorm:"default:false" json:"isDeleted"`
	IsActive  bool       `gorm:"default:true" json:"isActive"`
}
