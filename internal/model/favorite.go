package model

import "github.com/google/uuid"

// Favorite maps to `favorites` table
type Favorite struct {
	Base

	UserID  uuid.UUID `gorm:"type:uuid;not null;index" json:"userId"`
	User    *User     `gorm:"foreignKey:UserID" json:"user,omitempty"`
	NovelID uuid.UUID `gorm:"type:uuid;not null;index" json:"novelId"`
	Novel   *Novel    `gorm:"foreignKey:NovelID" json:"novel,omitempty"`
}

// Bookmark maps to `bookmarks` table
type Bookmark struct {
	Base

	Note     string `gorm:"type:text" json:"note"`
	Label    string `gorm:"size:100" json:"label"`
	Progress *int   `gorm:"-" json:"progress,omitempty"`

	UserID    uuid.UUID  `gorm:"type:uuid;not null;index" json:"userId"`
	User      *User      `gorm:"foreignKey:UserID" json:"user,omitempty"`
	NovelID   uuid.UUID  `gorm:"type:uuid;not null;index" json:"novelId"`
	Novel     *Novel     `gorm:"foreignKey:NovelID" json:"novel,omitempty"`
	ChapterID *uuid.UUID `gorm:"type:uuid;index" json:"chapterId,omitempty"`
	Chapter   *Chapter   `gorm:"foreignKey:ChapterID" json:"chapter,omitempty"`
}
