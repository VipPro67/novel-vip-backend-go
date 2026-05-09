package model

import (
	"time"

	"github.com/google/uuid"
)

// ReadingHistory maps to `reading_histories` table
type ReadingHistory struct {
	Base

	UserID               uuid.UUID `gorm:"type:uuid;not null;index" json:"userId"`
	User                 *User     `gorm:"foreignKey:UserID" json:"-"`
	NovelID              uuid.UUID `gorm:"type:uuid;not null;index" json:"novelId"`
	Novel                *Novel    `gorm:"foreignKey:NovelID" json:"novel,omitempty"`
	LastReadChapterIndex int       `gorm:"column:last_read_chapter_index;default:0" json:"lastReadChapterIndex"`
	LastReadAt           time.Time `gorm:"column:last_read_at" json:"lastReadAt"`
}

func (ReadingHistory) TableName() string {
	return "reading_history"
}

// ReaderSettings maps to `reader_settings` table
type ReaderSettings struct {
	Base

	UserID uuid.UUID `gorm:"type:uuid;not null" json:"userId"`
	User   *User     `gorm:"foreignKey:UserID" json:"-"`

	FontSize             int     `gorm:"column:font_size;default:16" json:"fontSize"`
	FontFamily           string  `gorm:"column:font_family;default:'Arial'" json:"fontFamily"`
	LineHeight           float64 `gorm:"column:line_height;default:1.5" json:"lineHeight"`
	Theme                string  `gorm:"column:theme;default:'light'" json:"theme"`
	MarginSize           int     `gorm:"column:margin_size;default:20" json:"marginSize"`
	ParagraphSpacing     int     `gorm:"column:paragraph_spacing;default:10" json:"paragraphSpacing"`
	AutoScroll           bool    `gorm:"column:auto_scroll;default:false" json:"autoScroll"`
	AutoScrollSpeed      int     `gorm:"column:auto_scroll_speed;default:1" json:"autoScrollSpeed"`
	KeepScreenOn         bool    `gorm:"column:keep_screen_on;default:true" json:"keepScreenOn"`
	ShowProgress         bool    `gorm:"column:show_progress;default:true" json:"showProgress"`
	ShowChapterTitle     bool    `gorm:"column:show_chapter_title;default:true" json:"showChapterTitle"`
	ShowTime             bool    `gorm:"column:show_time;default:true" json:"showTime"`
	ShowBattery          bool    `gorm:"column:show_battery;default:true" json:"showBattery"`
	TextColor            string  `gorm:"column:text_color;default:'#000000'" json:"textColor"`
	BackgroundColor      string  `gorm:"column:background_color;default:'#FFFFFF'" json:"backgroundColor"`
	AudioEnabled         bool    `gorm:"column:audio_enabled;default:false" json:"audioEnabled"`
	AudioAutoNextChapter bool    `gorm:"column:audio_auto_next_chapter;default:false" json:"audioAutoNextChapter"`
	AudioSpeed           float64 `gorm:"column:audio_speed;default:1.0" json:"audioSpeed"`
	CorrectionEnabled    bool    `gorm:"column:correction_enabled;default:false" json:"correctionEnabled"`
}
