package model

import (
	"time"

	"github.com/google/uuid"
)

// User maps to the `users` table
type User struct {
	Base

	Username string `gorm:"size:20;not null" json:"username"`
	Email    string `gorm:"size:50;not null" json:"email"`
	Password string `gorm:"size:120;not null" json:"-"`
	FullName string `gorm:"size:120" json:"fullName"`
	Avatar   string `gorm:"size:255" json:"avatar"`

	// Email verification
	EmailVerified              bool       `gorm:"default:true" json:"emailVerified"`
	EmailVerificationToken     *string    `gorm:"size:128;index" json:"-"`
	EmailVerificationSentAt    *time.Time `json:"-"`
	EmailVerificationExpiresAt *time.Time `json:"-"`
	EmailVerifiedAt            *time.Time `json:"-"`

	// Gamification
	Wallet            int64            `gorm:"default:0" json:"wallet"`
	CultivationPoints int64            `gorm:"default:0" json:"cultivationPoints"`
	RankID            *uuid.UUID       `gorm:"type:uuid" json:"-"`
	CurrentRank       *CultivationRank `gorm:"foreignKey:RankID" json:"currentRank,omitempty"`
	DisplayRankEffect bool             `gorm:"default:true" json:"displayRankEffect"`

	// Relations
	Roles       []Role  `gorm:"many2many:user_roles;" json:"roles,omitempty"`
	OwnedNovels []Novel `gorm:"foreignKey:OwnerID" json:"-"`
}
