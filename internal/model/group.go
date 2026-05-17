package model

import "github.com/google/uuid"

// Group maps to `groups` table (reading groups / chat groups)
type Group struct {
	Base

	Name        string `gorm:"not null" json:"name"`
	Description string `gorm:"type:text" json:"description"`

	Members  []GroupMember `gorm:"foreignKey:GroupID" json:"members,omitempty"`
	Messages []Message     `gorm:"foreignKey:GroupID" json:"-"`
}

// GroupMember maps to `group_members` table
type GroupMember struct {
	Base

	UserID uuid.UUID `gorm:"type:uuid;not null;index" json:"userId"`
	User   *User     `gorm:"foreignKey:UserID" json:"user,omitempty"`

	GroupID uuid.UUID `gorm:"type:uuid;not null;index" json:"groupId"`
	Group   *Group    `gorm:"foreignKey:GroupID" json:"-"`

	IsAdmin     bool   `gorm:"column:is_admin;default:false" json:"isAdmin"`
	DisplayName string `json:"displayName"`
}

// Message maps to `messages` table
type Message struct {
	Base

	SenderID uuid.UUID `gorm:"type:uuid;not null;index" json:"senderId"`
	Sender   *User     `gorm:"foreignKey:SenderID" json:"sender,omitempty"`

	ReceiverID *uuid.UUID `gorm:"type:uuid;index" json:"receiverId,omitempty"`
	Receiver   *User      `gorm:"foreignKey:ReceiverID" json:"receiver,omitempty"`

	GroupID *uuid.UUID `gorm:"type:uuid;index" json:"groupId,omitempty"`
	Group   *Group     `gorm:"foreignKey:GroupID" json:"group,omitempty"`

	Content string `gorm:"type:text;not null" json:"content"`
	IsRead  bool   `gorm:"column:is_read;default:false" json:"isRead"`
}
