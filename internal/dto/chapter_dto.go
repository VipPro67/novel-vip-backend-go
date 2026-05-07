package dto

import (
	"time"

	"github.com/google/uuid"
)

// ─── Chapter Request DTOs ─────────────────────────────────────────────────────

type CreateChapterRequest struct {
	NovelID       uuid.UUID `json:"novelId" binding:"required"`
	ChapterNumber int       `json:"chapterNumber" binding:"required,min=1"`
	Title         string    `json:"title" binding:"required"`
	ContentHTML   string    `json:"contentHtml"`
	ContentText   string    `json:"contentText"`
	Price         int       `json:"price"`
}

type UpdateChapterInfoRequest struct {
	Title         string `json:"title"`
	ChapterNumber int    `json:"chapterNumber"`
	Price         int    `json:"price"`
}

type UpdateChapterContentRequest struct {
	ContentHTML string `json:"contentHtml"`
	ContentText string `json:"contentText"`
}

// ─── Chapter Response DTOs ────────────────────────────────────────────────────

type ChapterDTO struct {
	ID            uuid.UUID        `json:"id"`
	ChapterNumber int              `json:"chapterNumber"`
	Title         string           `json:"title"`
	Views         int              `json:"views"`
	Price         int              `json:"price"`
	NovelID       uuid.UUID        `json:"novelId"`
	JsonFile      *FileMetadataDTO `json:"jsonFile,omitempty"`
	AudioFile     *FileMetadataDTO `json:"audioFile,omitempty"`
	CreatedAt     time.Time        `json:"createdAt"`
	UpdatedAt     time.Time        `json:"updatedAt"`
}

type ChapterDetailDTO struct {
	ChapterDTO
	Content    string `json:"content"` // fetched from JSON file
	IsLocked   bool   `json:"isLocked"`
	IsUnlocked bool   `json:"isUnlocked"`
}

type UploadChapterResult struct {
	FileName      string `json:"fileName"`
	ChapterNumber int    `json:"chapterNumber"`
	Title         string `json:"title"`
	Status        string `json:"status"` // "SUCCESS" or "FAILED"
	ErrorMessage  string `json:"errorMessage,omitempty"`
}

type ChapterPageResult struct {
	Content       []ChapterDTO `json:"content"`
	TotalElements int64        `json:"totalElements"`
	TotalPages    int          `json:"totalPages"`
	CurrentPage   int          `json:"currentPage"`
	PageSize      int          `json:"pageSize"`
	HasNext       bool         `json:"hasNext"`
	HasPrevious   bool         `json:"hasPrevious"`
}

