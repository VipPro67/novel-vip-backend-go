package model

import (
	"time"

	"github.com/google/uuid"
)

// CultivationRank maps to `cultivation_ranks` table
type CultivationRank struct {
	Base

	RankLevel      int    `gorm:"column:rank_level" json:"rankLevel"`
	Name           string `gorm:"not null" json:"name"`
	RequiredPoints int64  `gorm:"not null" json:"requiredPoints"`
	StyleColor     string `json:"styleColor"`
	StyleEffect    string `json:"styleEffect"`
	Description    string `gorm:"type:text" json:"description"`
	IconURL        string `json:"iconUrl"`

	// Legacy compatibility fields.
	BadgeURL    string `gorm:"-" json:"badgeUrl,omitempty"`
	EffectClass string `gorm:"-" json:"effectClass,omitempty"`
	Order       int    `gorm:"-" json:"order,omitempty"`
}

// Achievement maps to `achievements` table
type Achievement struct {
	Base

	Code        string `json:"code"`
	Name        string `gorm:"not null" json:"name"`
	Description string `gorm:"type:text" json:"description"`
	IconURL     string `json:"iconUrl"`

	// Legacy compatibility fields.
	BadgeURL  string `gorm:"-" json:"badgeUrl,omitempty"`
	Points    int64  `gorm:"-" json:"points,omitempty"`
	Condition string `gorm:"-" json:"condition,omitempty"`
}

// UserAchievement maps to `user_achievements` table (join table with extra data)
type UserAchievement struct {
	Base

	UserID        uuid.UUID    `gorm:"type:uuid;not null;index" json:"userId"`
	User          *User        `gorm:"foreignKey:UserID" json:"-"`
	AchievementID uuid.UUID    `gorm:"type:uuid;not null;index" json:"achievementId"`
	Achievement   *Achievement `gorm:"foreignKey:AchievementID" json:"achievement,omitempty"`
	ObtainedAt    *time.Time   `json:"obtainedAt,omitempty"`
	IsEquipped    bool         `json:"isEquipped"`
}

// UserPreferences maps to `user_preferences` table
type UserPreferences struct {
	Base

	UserID uuid.UUID `gorm:"type:uuid;not null" json:"userId"`
	User   *User     `gorm:"foreignKey:UserID" json:"-"`

	EmailNotifications bool   `gorm:"default:true" json:"emailNotifications"`
	PushNotifications  bool   `gorm:"default:true" json:"pushNotifications"`
	PreferredGenres    string `gorm:"type:text" json:"preferredGenres"` // JSON array
	Language           string `gorm:"default:'vi'" json:"language"`
}
