package dto

import (
	"time"

	"github.com/google/uuid"
)

// ─── Novel Request DTOs ───────────────────────────────────────────────────────

type NovelCreateRequest struct {
	Title       string   `json:"title" binding:"required"`
	Slug        string   `json:"slug" binding:"required"`
	Description string   `json:"description"`
	Author      string   `json:"author" binding:"required"`
	Status      string   `json:"status" binding:"required,oneof=ongoing completed"`
	IsPublic    bool     `json:"isPublic"`
	Categories  []string `json:"categories"`
	Genres      []string `json:"genres"`
	Tags        []string `json:"tags"`
}

type NovelSearchRequest struct {
	Keyword  string     `form:"keyword"`
	Title    string     `form:"title"`
	Author   string     `form:"author"`
	Category *uuid.UUID `form:"category"`
	Genre    *uuid.UUID `form:"genre"`
	Tag      *uuid.UUID `form:"tag"`
	Status   string     `form:"status"`
}

// ─── Novel Response DTOs ──────────────────────────────────────────────────────

type NovelDTO struct {
	ID              uuid.UUID       `json:"id"`
	Title           string          `json:"title"`
	Slug            string          `json:"slug"`
	Description     string          `json:"description"`
	Author          string          `json:"author"`
	Status          string          `json:"status"`
	IsPublic        bool            `json:"isPublic"`
	TotalChapters   int             `json:"totalChapters"`
	Rating          int             `json:"rating"`
	TotalViews      int64           `json:"totalViews"`
	MonthlyViews    int64           `json:"monthlyViews"`
	DailyViews      int64           `json:"dailyViews"`
	CoverImage      *FileMetadataDTO `json:"coverImage,omitempty"`
	Owner           *UserSummaryDTO  `json:"owner,omitempty"`
	Categories      []CategoryDTO    `json:"categories,omitempty"`
	Genres          []GenreDTO       `json:"genres,omitempty"`
	Tags            []TagDTO         `json:"tags,omitempty"`
	CreatedAt       time.Time        `json:"createdAt"`
	UpdatedAt       time.Time        `json:"updatedAt"`
}

type NovelStatsDTO struct {
	MostViewedWeek  int64   `json:"mostViewedWeek,omitempty"`
	RisingStars     int64   `json:"risingStars,omitempty"`
	PopularAvgRating float64 `json:"popularAvgRating,omitempty"`
	HotStreakDays   int64   `json:"hotStreakDays,omitempty"`
	FiveStarNovels  int64   `json:"fiveStarNovels,omitempty"`
	FourPlusStarNovels int64 `json:"fourPlusStarNovels,omitempty"`
	HallOfFame      int64   `json:"hallOfFame,omitempty"`
	HighlyRatedAvg  float64 `json:"highlyRatedAvg,omitempty"`
	UpdatedToday    int64   `json:"updatedToday,omitempty"`
	UpdatedThisWeek int64   `json:"updatedThisWeek,omitempty"`
	RegularUpdates  int64   `json:"regularUpdates,omitempty"`
	FreshChapters   int64   `json:"freshChapters,omitempty"`
}

// NovelPageResult is the paginated response for novel lists.
type NovelPageResult struct {
	Content       []NovelDTO `json:"content"`
	TotalElements int64      `json:"totalElements"`
	TotalPages    int        `json:"totalPages"`
	CurrentPage   int        `json:"currentPage"`
	PageSize      int        `json:"pageSize"`
	HasNext       bool       `json:"hasNext"`
	HasPrevious   bool       `json:"hasPrevious"`
}

type SearchSuggestion struct {
	ID    uuid.UUID `json:"id"`
	Title string    `json:"title"`
	Slug  string    `json:"slug"`
	Author string   `json:"author"`
	CoverURL string `json:"coverUrl"`
}

// ─── Category / Genre / Tag DTOs ─────────────────────────────────────────────

type CategoryDTO struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	Slug string    `json:"slug"`
}

type GenreDTO struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	Slug string    `json:"slug"`
}

type TagDTO struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	Slug string    `json:"slug"`
}

// ─── File DTO ─────────────────────────────────────────────────────────────────

type FileMetadataDTO struct {
	ID          uuid.UUID `json:"id"`
	FileName    string    `json:"fileName"`
	FileURL     string    `json:"fileUrl"`
	ContentType string    `json:"contentType"`
	Size        int64     `json:"size"`
}

// ─── User summary ─────────────────────────────────────────────────────────────

type UserSummaryDTO struct {
	ID       uuid.UUID `json:"id"`
	Username string    `json:"username"`
	FullName string    `json:"fullName"`
	Avatar   string    `json:"avatar"`
}
