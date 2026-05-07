package model

import "github.com/google/uuid"

// FileMetadata maps to `file_metadata` table (used for cover images, audio, json content)
type FileMetadata struct {
	Base

	FileName    string `gorm:"not null" json:"fileName"`
	FileURL     string `gorm:"not null" json:"fileUrl"`
	ContentType string `json:"contentType"`
	Size        int64  `json:"size"`
	StorageKey  string `json:"storageKey"`   // public_id for Cloudinary, key for S3
	Provider    string `json:"provider"`     // cloudinary, s3, gcs
	Bucket      string `json:"bucket"`       // S3 bucket name if applicable
	UploadedBy  *uuid.UUID `gorm:"type:uuid" json:"uploadedBy,omitempty"`
}
