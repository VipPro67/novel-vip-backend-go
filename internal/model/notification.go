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

	Title            string           `gorm:"not null" json:"title"`
	Message          string           `gorm:"type:text" json:"message"`
	NotificationType NotificationType `gorm:"not null;default:'INFO'" json:"notification_type"`
	Read             bool             `gorm:"default:false" json:"read"`
	Reference        string           `json:"reference"`

	UserID uuid.UUID `gorm:"type:uuid;not null;index" json:"userId"`
	User   *User     `gorm:"foreignKey:UserID" json:"-"`
}
