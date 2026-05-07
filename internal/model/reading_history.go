package model

import "github.com/google/uuid"

// ReadingHistory maps to `reading_histories` table
type ReadingHistory struct {
	Base

	Progress float64 `gorm:"default:0" json:"progress"` // 0-100 percentage
	LastPage int     `gorm:"default:0" json:"lastPage"`

	UserID    uuid.UUID  `gorm:"type:uuid;not null;index" json:"userId"`
	User      *User      `gorm:"foreignKey:UserID" json:"-"`
	NovelID   uuid.UUID  `gorm:"type:uuid;not null;index" json:"novelId"`
	Novel     *Novel     `gorm:"foreignKey:NovelID" json:"novel,omitempty"`
	ChapterID *uuid.UUID `gorm:"type:uuid;index" json:"chapterId,omitempty"`
	Chapter   *Chapter   `gorm:"foreignKey:ChapterID" json:"chapter,omitempty"`
}

// ReaderSettings maps to `reader_settings` table
type ReaderSettings struct {
	Base

	UserID uuid.UUID `gorm:"type:uuid;not null" json:"userId"`
	User   *User     `gorm:"foreignKey:UserID" json:"-"`

	FontSize         int     `gorm:"default:16" json:"fontSize"`
	FontFamily       string  `gorm:"default:'serif'" json:"fontFamily"`
	Theme            string  `gorm:"default:'light'" json:"theme"` // light, dark, sepia
	LineHeight       float64 `gorm:"default:1.6" json:"lineHeight"`
	TextAlign        string  `gorm:"default:'left'" json:"textAlign"`
	PageWidth        int     `gorm:"default:800" json:"pageWidth"`
	ShowChapterTitle bool    `gorm:"default:true" json:"showChapterTitle"`
}
