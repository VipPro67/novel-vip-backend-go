package model

import "github.com/google/uuid"

// RoleApprovalRequest maps to `role_approval_requests` table
type RoleApprovalRequest struct {
	Base

	UserID uuid.UUID `gorm:"type:uuid;not null;index" json:"userId"`
	User   *User     `gorm:"foreignKey:UserID" json:"user,omitempty"`

	RequestedRoleID int   `gorm:"column:role_id;not null" json:"-"`
	RequestedRole   *Role `gorm:"foreignKey:RequestedRoleID" json:"requestedRole,omitempty"`

	Status          string `gorm:"default:'PENDING'" json:"status"`
	Reason          string `gorm:"type:text" json:"reason"`
	ProcessedBy     string `json:"processedBy"`
	RejectionReason string `gorm:"type:text" json:"rejectionReason"`
}

// FeatureRequest maps to `feature_requests` table
type FeatureRequest struct {
	Base

	Title       string `gorm:"not null" json:"title"`
	Description string `gorm:"type:text;not null" json:"description"`
	Status      string `gorm:"default:'VOTING'" json:"status"`

	RequesterID uuid.UUID `gorm:"column:requester_id;type:uuid;not null;index" json:"userId"`
	Requester   *User     `gorm:"foreignKey:RequesterID" json:"requester,omitempty"`

	VoteCount int `gorm:"default:0" json:"voteCount"`

	// Read-only join for vote checks.
	Voters []User `gorm:"many2many:feature_request_votes;" json:"-"`
}
