package dto

import (
	"time"

	"github.com/google/uuid"
)

// ─── Reading History Response DTOs ────────────────────────────────────────────

type ReadingHistoryDTO struct {
	ID        uuid.UUID   `json:"id"`
	Progress  float64     `json:"progress"` // 0-100 percentage
	LastPage  int         `json:"lastPage"`
	UserID    uuid.UUID   `json:"userId"`
	NovelID   uuid.UUID   `json:"novelId"`
	ChapterID *uuid.UUID  `json:"chapterId,omitempty"`
	Novel     *NovelDTO   `json:"novel,omitempty"`
	Chapter   *ChapterDTO `json:"chapter,omitempty"`
	CreatedAt time.Time   `json:"createdAt"`
	UpdatedAt time.Time   `json:"updatedAt"`
}

type ReadingStatsDTO struct {
	TotalNovelsRead   int64     `json:"totalNovelsRead"`
	TotalChaptersRead int64     `json:"totalChaptersRead"`
	TotalReadingTime  int64     `json:"totalReadingTime"` // in minutes
	AverageProgress   float64   `json:"averageProgress"`
	MostActiveDay     string    `json:"mostActiveDay"`
	LastReadTime      time.Time `json:"lastReadTime"`
	CurrentStreak     int       `json:"currentStreak"` // consecutive days
	LongestStreak     int       `json:"longestStreak"`
}

type ReadingHistoryPageResult struct {
	Content       []ReadingHistoryDTO `json:"content"`
	TotalElements int64               `json:"totalElements"`
	TotalPages    int                 `json:"totalPages"`
	CurrentPage   int                 `json:"currentPage"`
	PageSize      int                 `json:"pageSize"`
	HasNext       bool                `json:"hasNext"`
	HasPrevious   bool                `json:"hasPrevious"`
}

// ─── Reader Settings Response DTOs ────────────────────────────────────────────

type ReaderSettingsDTO struct {
	ID               uuid.UUID `json:"id"`
	UserID           uuid.UUID `json:"userId"`
	FontSize         int       `json:"fontSize"`
	FontFamily       string    `json:"fontFamily"`
	Theme            string    `json:"theme"` // light, dark, sepia
	LineHeight       float64   `json:"lineHeight"`
	TextAlign        string    `json:"textAlign"`
	PageWidth        int       `json:"pageWidth"`
	ShowChapterTitle bool      `json:"showChapterTitle"`
	CreatedAt        time.Time `json:"createdAt"`
	UpdatedAt        time.Time `json:"updatedAt"`
}

type UpdateReaderSettingsRequest struct {
	FontSize         *int     `json:"fontSize"`
	FontFamily       *string  `json:"fontFamily"`
	Theme            *string  `json:"theme"`
	LineHeight       *float64 `json:"lineHeight"`
	TextAlign        *string  `json:"textAlign"`
	PageWidth        *int     `json:"pageWidth"`
	ShowChapterTitle *bool    `json:"showChapterTitle"`
}
