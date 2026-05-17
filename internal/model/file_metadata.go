package model

import "github.com/google/uuid"

// FileMetadata maps to `file_metadata` table (used for cover images, audio, json content)
type FileMetadata struct {
	Base

	FileName    string `gorm:"not null" json:"fileName"`
	FileURL     string `gorm:"not null" json:"fileUrl"`
	ContentType string `json:"contentType"`
	StorageKey  string `gorm:"column:public_id" json:"storageKey"`
	Type        string `json:"type"`
	Size        int64  `json:"size"`

	// Legacy fields kept for compile compatibility with existing upload flows.
	Provider   string     `gorm:"-" json:"provider,omitempty"`
	Bucket     string     `gorm:"-" json:"bucket,omitempty"`
	UploadedBy *uuid.UUID `gorm:"-" json:"uploadedBy,omitempty"`
}
