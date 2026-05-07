package model

import "github.com/google/uuid"

// Group maps to `groups` table (reading groups / chat groups)
type Group struct {
	Base

	Name        string `gorm:"not null" json:"name"`
	Description string `gorm:"type:text" json:"description"`
	AvatarURL   string `json:"avatarUrl"`
	IsPublic    bool   `gorm:"default:true" json:"isPublic"`

	OwnerID uuid.UUID     `gorm:"type:uuid;not null" json:"ownerId"`
	Owner   *User         `gorm:"foreignKey:OwnerID" json:"owner,omitempty"`
	Members []GroupMember `gorm:"foreignKey:GroupID" json:"members,omitempty"`
	Messages []Message    `gorm:"foreignKey:GroupID" json:"-"`
}

// GroupMember maps to `group_members` table
type GroupMember struct {
	Base

	Role string `gorm:"default:'MEMBER'" json:"role"` // OWNER, MOD, MEMBER

	GroupID uuid.UUID `gorm:"type:uuid;not null;index" json:"groupId"`
	Group   *Group    `gorm:"foreignKey:GroupID" json:"-"`
	UserID  uuid.UUID `gorm:"type:uuid;not null;index" json:"userId"`
	User    *User     `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

// Message maps to `messages` table
type Message struct {
	Base

	Content string `gorm:"type:text;not null" json:"content"`

	GroupID  uuid.UUID  `gorm:"type:uuid;not null;index" json:"groupId"`
	Group    *Group     `gorm:"foreignKey:GroupID" json:"-"`
	SenderID uuid.UUID  `gorm:"type:uuid;not null" json:"senderId"`
	Sender   *User      `gorm:"foreignKey:SenderID" json:"sender,omitempty"`

	// Optional file attachment
	FileID *uuid.UUID    `gorm:"type:uuid" json:"fileId,omitempty"`
	File   *FileMetadata `gorm:"foreignKey:FileID" json:"file,omitempty"`
}
