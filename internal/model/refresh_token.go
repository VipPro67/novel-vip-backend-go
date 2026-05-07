package model

import (
	"time"

	"github.com/google/uuid"
)

// RefreshToken maps to the `refresh_tokens` table
type RefreshToken struct {
	Base

	Token     string    `gorm:"not null" json:"token"`
	ExpiresAt time.Time `json:"expiresAt"`
	Revoked   bool      `gorm:"default:false" json:"revoked"`

	UserID uuid.UUID `gorm:"type:uuid;not null" json:"-"`
	User   *User     `gorm:"foreignKey:UserID" json:"user,omitempty"`
}
