package model

import "github.com/google/uuid"

// Comment maps to the `comments` table
type Comment struct {
	Base

	Content  string `gorm:"type:text;not null" json:"content"`
	IsEdited bool   `gorm:"default:false" json:"isEdited"`

	UserID uuid.UUID `gorm:"type:uuid;not null;index" json:"userId"`
	User   *User     `gorm:"foreignKey:UserID" json:"user,omitempty"`

	NovelID *uuid.UUID `gorm:"type:uuid;index" json:"novelId,omitempty"`
	Novel   *Novel     `gorm:"foreignKey:NovelID" json:"-"`

	ChapterID *uuid.UUID `gorm:"type:uuid;index" json:"chapterId,omitempty"`
	Chapter   *Chapter   `gorm:"foreignKey:ChapterID" json:"-"`

	// Self-referencing for replies
	ParentID *uuid.UUID `gorm:"type:uuid;index" json:"parentId,omitempty"`
	Parent   *Comment   `gorm:"foreignKey:ParentID" json:"-"`
	Replies  []Comment  `gorm:"foreignKey:ParentID" json:"replies,omitempty"`

	LikeCount int `gorm:"default:0" json:"likeCount"`
}
