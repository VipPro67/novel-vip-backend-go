package model

import "github.com/google/uuid"

// Rating maps to `ratings` table
type Rating struct {
	Base

	UserID uuid.UUID `gorm:"type:uuid;not null;index" json:"userId"`
	User   *User     `gorm:"foreignKey:UserID" json:"user,omitempty"`

	NovelID uuid.UUID `gorm:"type:uuid;not null;index" json:"novelId"`
	Novel   *Novel    `gorm:"foreignKey:NovelID" json:"novel,omitempty"`

	Score int `gorm:"not null;check:score >= 1 AND score <= 5" json:"score"`

	Review string `gorm:"type:text" json:"review"`
}

// Review maps to `reviews` table
type Review struct {
	Base

	Title   string `gorm:"not null" json:"title"`
	Content string `gorm:"type:text;not null" json:"content"`
	Score   int    `gorm:"not null;check:score >= 1 AND score <= 5" json:"score"`
	Helpful int    `gorm:"default:0" json:"helpful"`

	UserID  uuid.UUID `gorm:"type:uuid;not null;index" json:"userId"`
	User    *User     `gorm:"foreignKey:UserID" json:"user,omitempty"`
	NovelID uuid.UUID `gorm:"type:uuid;not null;index" json:"novelId"`
	Novel   *Novel    `gorm:"foreignKey:NovelID" json:"-"`
}
