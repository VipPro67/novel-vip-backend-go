package model

import "github.com/google/uuid"

// ChapterUnlock maps to the `chapter_unlocks` table for paid chapters
type ChapterUnlock struct {
	Base

	UserID uuid.UUID `gorm:"type:uuid;not null;index" json:"userId"`
	User   *User     `gorm:"foreignKey:UserID" json:"-"`

	ChapterID uuid.UUID `gorm:"type:uuid;not null;index" json:"chapterId"`
	Chapter   *Chapter  `gorm:"foreignKey:ChapterID" json:"-"`

	PricePaid int `gorm:"not null" json:"pricePaid"`
}
