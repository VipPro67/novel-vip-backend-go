package dto

import (
	"time"

	"github.com/google/uuid"
)

// ─── User DTOs ────────────────────────────────────────────────────────────────

type UserDTO struct {
	ID                uuid.UUID `json:"id"`
	Username          string    `json:"username"`
	Email             string    `json:"email"`
	FullName          string    `json:"fullName"`
	Avatar            string    `json:"avatar"`
	EmailVerified     bool      `json:"emailVerified"`
	Wallet            int64     `json:"wallet"`
	CultivationPoints int64     `json:"cultivationPoints"`
	DisplayRankEffect bool      `json:"displayRankEffect"`
	Roles             []string  `json:"roles"`
	CreatedAt         time.Time `json:"createdAt"`
}

type UpdateUserRequest struct {
	FullName string `json:"fullName"`
	Avatar   string `json:"avatar"`
}

type UserSearchRequest struct {
	Username string `form:"username"`
	Email    string `form:"email"`
	Role     string `form:"role"`
	Active   *bool  `form:"active"`
	Page     int    `form:"page"`
	Size     int    `form:"size"`
	SortBy   string `form:"sortBy"`
	SortDir  string `form:"sortDir"`
}

type UserPageResult struct {
	Content       []UserDTO `json:"content"`
	TotalElements int64     `json:"totalElements"`
	TotalPages    int       `json:"totalPages"`
	PageNumber    int       `json:"pageNumber"`
	PageSize      int       `json:"pageSize"`
}

// ─── Comment DTOs ─────────────────────────────────────────────────────────────

type CommentCreateRequest struct {
	Content   string     `json:"content" binding:"required"`
	NovelID   *uuid.UUID `json:"novelId"`
	ChapterID *uuid.UUID `json:"chapterId"`
	ParentID  *uuid.UUID `json:"parentId"`
}

type CommentDTO struct {
	ID        uuid.UUID    `json:"id"`
	IsActive  *bool        `json:"isActive,omitempty"`
	IsDeleted *bool        `json:"isDeleted,omitempty"`
	CreatedBy *uuid.UUID   `json:"createdBy,omitempty"`
	UpdatedBy *uuid.UUID   `json:"updatedBy,omitempty"`
	CreatedAt time.Time    `json:"createdAt"`
	UpdatedAt time.Time    `json:"updatedAt"`
	Content   string       `json:"content"`
	UserID    uuid.UUID    `json:"userId"`
	Username  string       `json:"username"`
	NovelID   *uuid.UUID   `json:"novelId,omitempty"`
	ChapterID *uuid.UUID   `json:"chapterId,omitempty"`
	ParentID  *uuid.UUID   `json:"parentId,omitempty"`
	Replies   []CommentDTO `json:"replies,omitempty"`
	Edited    bool         `json:"edited,omitempty"`
}

type CommentUpdateRequest struct {
	Content string `json:"content" binding:"required"`
}

// ─── Rating DTOs ──────────────────────────────────────────────────────────────

type RatingCreateRequest struct {
	Score  int    `json:"score" binding:"required,min=1,max=5"`
	Review string `json:"review"`
}

type RatingDTO struct {
	ID         uuid.UUID `json:"id"`
	IsActive   bool      `json:"isActive"`
	IsDeleted  bool      `json:"isDeleted"`
	CreatedBy  uuid.UUID `json:"createdBy"`
	UpdatedBy  uuid.UUID `json:"updatedBy"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
	UserID     uuid.UUID `json:"userId"`
	Username   string    `json:"username"`
	NovelID    uuid.UUID `json:"novelId"`
	NovelTitle string    `json:"novelTitle"`
	Score      int       `json:"score"`
	Review     string    `json:"review"`
}

type RatingPageResult struct {
	Content       []RatingDTO `json:"content"`
	TotalElements int64       `json:"totalElements"`
	TotalPages    int         `json:"totalPages"`
	PageNumber    int         `json:"pageNumber"`
	PageSize      int         `json:"pageSize"`
}

type RatingUpdateRequest struct {
	Score  int    `json:"score" binding:"required,min=1,max=5"`
	Review string `json:"review"`
}

type RatingStatsDTO struct {
	AverageRating      float64 `json:"averageRating"`
	TotalRatings       int64   `json:"totalRatings"`
	RatingDistribution []int   `json:"ratingDistribution"`
}

type RatingSummaryDTO struct {
	AverageRating float64       `json:"averageRating"`
	TotalRatings  int64         `json:"totalRatings"`
	Distribution  map[int]int64 `json:"distribution"`
	LatestRating  *RatingDTO    `json:"latestRating,omitempty"`
	UserRating    *RatingDTO    `json:"userRating,omitempty"`
}

// ─── Review DTOs ──────────────────────────────────────────────────────────────

type ReviewCreateRequest struct {
	NovelID uuid.UUID `json:"novelId" binding:"required"`
	Title   string    `json:"title" binding:"required"`
	Content string    `json:"content" binding:"required"`
	Rating  int       `json:"rating" binding:"required,min=1,max=5"`
}

type ReviewDTO struct {
	ID               uuid.UUID `json:"id"`
	IsActive         bool      `json:"isActive"`
	IsDeleted        bool      `json:"isDeleted"`
	CreatedBy        uuid.UUID `json:"createdBy"`
	UpdatedBy        uuid.UUID `json:"updatedBy"`
	CreatedAt        time.Time `json:"createdAt"`
	UpdatedAt        time.Time `json:"updatedAt"`
	NovelID          uuid.UUID `json:"novelId"`
	NovelTitle       string    `json:"novelTitle"`
	UserID           uuid.UUID `json:"userId"`
	Username         string    `json:"username"`
	UserAvatar       string    `json:"userAvatar"`
	Title            string    `json:"title"`
	Content          string    `json:"content"`
	Rating           int       `json:"rating"`
	VerifiedPurchase bool      `json:"isVerifiedPurchase"`
	HelpfulVotes     int       `json:"helpfulVotes"`
	UnhelpfulVotes   int       `json:"unhelpfulVotes"`
	Edited           bool      `json:"isEdited"`
}

type ReviewUpdateDTO struct {
	Title   string `json:"title" binding:"required"`
	Content string `json:"content" binding:"required"`
	Rating  int    `json:"rating" binding:"required,min=1,max=5"`
}

type ReviewSummaryDTO struct {
	AverageRating      float64       `json:"averageRating"`
	TotalReviews       int64         `json:"totalReviews"`
	RatingDistribution map[int]int64 `json:"ratingDistribution"`
	VerifiedPurchases  int64         `json:"verifiedPurchases"`
	LatestReview       *ReviewDTO    `json:"latestReview,omitempty"`
	MostHelpfulReview  *ReviewDTO    `json:"mostHelpfulReview,omitempty"`
}

// ─── Bookmark DTOs ────────────────────────────────────────────────────────────

type BookmarkCreateRequest struct {
	ChapterID uuid.UUID `json:"chapterId" binding:"required"`
	NovelID   uuid.UUID `json:"novelId" binding:"required"`
	Note      string    `json:"note"`
	Progress  *int      `json:"progress,omitempty"`
}

type BookmarkDTO struct {
	ID           uuid.UUID  `json:"id"`
	IsActive     *bool      `json:"isActive,omitempty"`
	IsDeleted    *bool      `json:"isDeleted,omitempty"`
	CreatedBy    *uuid.UUID `json:"createdBy,omitempty"`
	UpdatedBy    *uuid.UUID `json:"updatedBy,omitempty"`
	CreatedAt    time.Time  `json:"createdAt"`
	UpdatedAt    time.Time  `json:"updatedAt"`
	UserID       uuid.UUID  `json:"userId"`
	ChapterID    uuid.UUID  `json:"chapterId"`
	NovelID      uuid.UUID  `json:"novelId"`
	ChapterTitle string     `json:"chapterTitle"`
	NovelTitle   string     `json:"novelTitle"`
	Note         string     `json:"note"`
	Progress     int        `json:"progress"`
}

type BookmarkUpdateRequest struct {
	Note     string `json:"note"`
	Progress *int   `json:"progress,omitempty"`
}

// ─── Notification DTOs ────────────────────────────────────────────────────────

type NotificationDTO struct {
	ID        uuid.UUID `json:"id"`
	IsActive  *bool     `json:"isActive"`
	IsDeleted *bool     `json:"isDeleted"`
	CreatedBy uuid.UUID `json:"createdBy"`
	UpdatedBy uuid.UUID `json:"updatedBy"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
	UserID    uuid.UUID `json:"userId"`
	Title     string    `json:"title"`
	Message   string    `json:"message"`
	Read      bool      `json:"read"`
	Type      string    `json:"type"`
	Reference string    `json:"reference"`
}

type CreateNotificationDTO struct {
	UserID    uuid.UUID `json:"userId" binding:"required"`
	Title     string    `json:"title" binding:"required"`
	Message   string    `json:"message"`
	Type      string    `json:"type"`
	Reference string    `json:"reference"`
}

type NotificationPageResult struct {
	Content       []NotificationDTO `json:"content"`
	TotalElements int64             `json:"totalElements"`
	TotalPages    int               `json:"totalPages"`
	PageNumber    int               `json:"pageNumber"`
	PageSize      int               `json:"pageSize"`
}

// ─── System Job DTO ───────────────────────────────────────────────────────────

type SystemJobDTO struct {
	ID            uuid.UUID `json:"id"`
	Type          string    `json:"type"`
	Status        string    `json:"status"`
	StatusMessage string    `json:"statusMessage"`
	CreatedAt     time.Time `json:"createdAt"`
}

type ReaderSettingsUpdateDTO struct {
	FontSize             *int     `json:"fontSize,omitempty"`
	FontFamily           *string  `json:"fontFamily,omitempty"`
	LineHeight           *float64 `json:"lineHeight,omitempty"`
	Theme                *string  `json:"theme,omitempty"`
	MarginSize           *int     `json:"marginSize,omitempty"`
	ParagraphSpacing     *int     `json:"paragraphSpacing,omitempty"`
	AutoScroll           *bool    `json:"autoScroll,omitempty"`
	AutoScrollSpeed      *int     `json:"autoScrollSpeed,omitempty"`
	KeepScreenOn         *bool    `json:"keepScreenOn,omitempty"`
	ShowProgress         *bool    `json:"showProgress,omitempty"`
	ShowChapterTitle     *bool    `json:"showChapterTitle,omitempty"`
	ShowTime             *bool    `json:"showTime,omitempty"`
	ShowBattery          *bool    `json:"showBattery,omitempty"`
	TextColor            *string  `json:"textColor,omitempty"`
	BackgroundColor      *string  `json:"backgroundColor,omitempty"`
	AudioEnabled         *bool    `json:"audioEnabled,omitempty"`
	AudioAutoNextChapter *bool    `json:"audioAutoNextChapter,omitempty"`
	AudioSpeed           *float64 `json:"audioSpeed,omitempty"`
	CorrectionEnabled    *bool    `json:"correctionEnabled,omitempty"`
}

// ─── Admin Dashboard ──────────────────────────────────────────────────────────

type DashboardStatsDTO struct {
	TotalUsers     int64   `json:"totalUsers"`
	TotalNovels    int64   `json:"totalNovels"`
	TotalChapters  int64   `json:"totalChapters"`
	TotalViews     int64   `json:"totalViews"`
	NewUsersToday  int64   `json:"newUsersToday"`
	NewNovelsToday int64   `json:"newNovelsToday"`
	PopularNovels  int64   `json:"popularNovels"`
	ChaptersToday  int64   `json:"chaptersToday"`
	ViewsGrowth    int64   `json:"viewsGrowth"`
	ActiveUsers    int64   `json:"activeUsers"`
	AvgRating      float64 `json:"avgRating"`
	CommentsToday  int64   `json:"commentsToday"`
	CommentsGrowth int64   `json:"commentsGrowth"`
}
