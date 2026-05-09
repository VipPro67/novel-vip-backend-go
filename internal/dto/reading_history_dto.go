package dto

import (
	"time"

	"github.com/google/uuid"
)

// ─── Reading History Response DTOs ────────────────────────────────────────────

type ReadingHistoryDTO struct {
	ID                   uuid.UUID  `json:"id"`
	IsActive             *bool      `json:"isActive"`
	IsDeleted            *bool      `json:"isDeleted"`
	CreatedBy            *uuid.UUID `json:"createdBy"`
	UpdatedBy            *uuid.UUID `json:"updatedBy"`
	CreatedAt            time.Time  `json:"createdAt"`
	UpdatedAt            time.Time  `json:"updatedAt"`
	UserID               uuid.UUID  `json:"userId"`
	Novel                *NovelDTO  `json:"novel,omitempty"`
	LastReadChapterIndex int        `json:"lastReadChapterIndex"`
	LastReadAt           time.Time  `json:"lastReadAt"`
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
	ID                   uuid.UUID `json:"id"`
	UserID               uuid.UUID `json:"userId"`
	FontSize             int       `json:"fontSize"`
	FontFamily           string    `json:"fontFamily"`
	LineHeight           float64   `json:"lineHeight"`
	Theme                string    `json:"theme"`
	MarginSize           int       `json:"marginSize"`
	ParagraphSpacing     int       `json:"paragraphSpacing"`
	AutoScroll           bool      `json:"autoScroll"`
	AutoScrollSpeed      int       `json:"autoScrollSpeed"`
	KeepScreenOn         bool      `json:"keepScreenOn"`
	ShowProgress         bool      `json:"showProgress"`
	ShowChapterTitle     bool      `json:"showChapterTitle"`
	ShowTime             bool      `json:"showTime"`
	ShowBattery          bool      `json:"showBattery"`
	TextColor            string    `json:"textColor"`
	BackgroundColor      string    `json:"backgroundColor"`
	AudioEnabled         bool      `json:"audioEnabled"`
	AudioAutoNextChapter bool      `json:"audioAutoNextChapter"`
	AudioSpeed           float64   `json:"audioSpeed"`
	CorrectionEnabled    bool      `json:"correctionEnabled"`
	CreatedAt            time.Time `json:"createdAt"`
	UpdatedAt            time.Time `json:"updatedAt"`
}

type UpdateReaderSettingsRequest struct {
	FontSize             *int     `json:"fontSize"`
	FontFamily           *string  `json:"fontFamily"`
	Theme                *string  `json:"theme"`
	LineHeight           *float64 `json:"lineHeight"`
	MarginSize           *int     `json:"marginSize"`
	ParagraphSpacing     *int     `json:"paragraphSpacing"`
	AutoScroll           *bool    `json:"autoScroll"`
	AutoScrollSpeed      *int     `json:"autoScrollSpeed"`
	KeepScreenOn         *bool    `json:"keepScreenOn"`
	ShowProgress         *bool    `json:"showProgress"`
	ShowChapterTitle     *bool    `json:"showChapterTitle"`
	ShowTime             *bool    `json:"showTime"`
	ShowBattery          *bool    `json:"showBattery"`
	TextColor            *string  `json:"textColor"`
	BackgroundColor      *string  `json:"backgroundColor"`
	AudioEnabled         *bool    `json:"audioEnabled"`
	AudioAutoNextChapter *bool    `json:"audioAutoNextChapter"`
	AudioSpeed           *float64 `json:"audioSpeed"`
	CorrectionEnabled    *bool    `json:"correctionEnabled"`
}
