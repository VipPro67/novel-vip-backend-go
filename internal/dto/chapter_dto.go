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
	ID            uuid.UUID `json:"id"`
	IsActive      bool      `json:"isActive"`
	IsDeleted     bool      `json:"isDeleted"`
	CreatedBy     *string   `json:"createdBy"`
	UpdatedBy     *string   `json:"updatedBy"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
	ChapterNumber int       `json:"chapterNumber"`
	Title         string    `json:"title"`
	NovelID       uuid.UUID `json:"novelId"`
	NovelTitle    string    `json:"novelTitle,omitempty"`
	Views         int       `json:"views"`
	JsonUrl       *string   `json:"jsonUrl"`
	AudioUrl      *string   `json:"audioUrl"`
	Price         int       `json:"price"`
	IsLocked      bool      `json:"isLocked"`
	IsUnlocked    bool      `json:"isUnlocked"`
}

type ChapterDetailDTO struct {
	ChapterDTO
	Content    string `json:"content,omitempty"`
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
	PageNumber    int          `json:"pageNumber"`
	PageSize      int          `json:"pageSize"`
}
