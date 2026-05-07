package model

import "github.com/google/uuid"

type NotificationType string

const (
	NotificationTypeInfo    NotificationType = "INFO"
	NotificationTypeWarning NotificationType = "WARNING"
	NotificationTypeSystem  NotificationType = "SYSTEM"
	NotificationTypeNovel   NotificationType = "NOVEL"
	NotificationTypeComment NotificationType = "COMMENT"
)

// Notification maps to `notifications` table
type Notification struct {
	Base

	Title   string           `gorm:"not null" json:"title"`
	Content string           `gorm:"type:text" json:"content"`
	Type    NotificationType `gorm:"not null;default:'INFO'" json:"type"`
	IsRead  bool             `gorm:"default:false" json:"isRead"`
	Link    string           `json:"link"`

	UserID uuid.UUID `gorm:"type:uuid;not null;index" json:"userId"`
	User   *User     `gorm:"foreignKey:UserID" json:"-"`
}
