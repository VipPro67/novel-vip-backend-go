package model

import "github.com/google/uuid"

// CultivationRank maps to `cultivation_ranks` table
type CultivationRank struct {
	Base

	Name           string `gorm:"not null" json:"name"`
	RequiredPoints int64  `gorm:"not null" json:"requiredPoints"`
	BadgeURL       string `json:"badgeUrl"`
	EffectClass    string `json:"effectClass"`
	Order          int    `gorm:"not null;default:0" json:"order"`
}

// Achievement maps to `achievements` table
type Achievement struct {
	Base

	Name        string `gorm:"not null" json:"name"`
	Description string `gorm:"type:text" json:"description"`
	BadgeURL    string `json:"badgeUrl"`
	Points      int64  `gorm:"default:0" json:"points"`
	Condition   string `gorm:"type:text" json:"condition"` // JSON condition expression
}

// UserAchievement maps to `user_achievements` table (join table with extra data)
type UserAchievement struct {
	Base

	UserID        uuid.UUID    `gorm:"type:uuid;not null;index" json:"userId"`
	User          *User        `gorm:"foreignKey:UserID" json:"-"`
	AchievementID uuid.UUID    `gorm:"type:uuid;not null;index" json:"achievementId"`
	Achievement   *Achievement `gorm:"foreignKey:AchievementID" json:"achievement,omitempty"`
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
