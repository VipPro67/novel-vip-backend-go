package model

import "github.com/google/uuid"

// Chapter maps to the `chapters` table
type Chapter struct {
	Base

	ChapterNumber int    `gorm:"not null" json:"chapterNumber"`
	Title         string `gorm:"not null" json:"title"`
	Views         int    `gorm:"default:0" json:"views"`
	Price         int    `gorm:"default:0" json:"price"`

	NovelID uuid.UUID `gorm:"type:uuid;not null;index" json:"novelId"`
	Novel   *Novel    `gorm:"foreignKey:NovelID" json:"-"`

	// Content stored as JSON file
	JsonFileID *uuid.UUID    `gorm:"type:uuid" json:"-"`
	JsonFile   *FileMetadata `gorm:"foreignKey:JsonFileID" json:"jsonFile,omitempty"`

	// Audio TTS
	AudioFileID *uuid.UUID    `gorm:"type:uuid" json:"-"`
	AudioFile   *FileMetadata `gorm:"foreignKey:AudioFileID" json:"audioFile,omitempty"`

	Comments    []Comment           `gorm:"foreignKey:ChapterID" json:"-"`
	Corrections []CorrectionRequest `gorm:"foreignKey:ChapterID" json:"-"`
}
