package model

import "github.com/google/uuid"

// RoleApprovalRequest maps to `role_approval_requests` table
type RoleApprovalRequest struct {
	Base

	RequestedRole ERole  `gorm:"not null" json:"requestedRole"`
	Reason        string `gorm:"type:text" json:"reason"`
	Status        string `gorm:"default:'PENDING'" json:"status"` // PENDING, APPROVED, REJECTED
	AdminNote     string `gorm:"type:text" json:"adminNote"`

	UserID    uuid.UUID  `gorm:"type:uuid;not null;index" json:"userId"`
	User      *User      `gorm:"foreignKey:UserID" json:"user,omitempty"`
	ReviewedBy *uuid.UUID `gorm:"type:uuid" json:"reviewedBy,omitempty"`
}

// FeatureRequest maps to `feature_requests` table
type FeatureRequest struct {
	Base

	Title       string `gorm:"not null" json:"title"`
	Description string `gorm:"type:text;not null" json:"description"`
	Status      string `gorm:"default:'OPEN'" json:"status"` // OPEN, IN_PROGRESS, DONE, CLOSED
	Priority    string `gorm:"default:'NORMAL'" json:"priority"` // LOW, NORMAL, HIGH
	VoteCount   int    `gorm:"default:0" json:"voteCount"`

	UserID uuid.UUID `gorm:"type:uuid;not null;index" json:"userId"`
	User   *User     `gorm:"foreignKey:UserID" json:"user,omitempty"`
}
