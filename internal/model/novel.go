package model

import (
	"time"

	"github.com/google/uuid"
)

// Novel maps to the `novels` table
type Novel struct {
	Base

	Title           string `gorm:"not null" json:"title"`
	TitleNormalized string `gorm:"not null" json:"titleNormalized"`
	Slug            string `gorm:"not null" json:"slug"`
	Description     string `gorm:"type:text" json:"description"`
	Author          string `gorm:"not null" json:"author"`
	Status          string `gorm:"not null;default:'ongoing'" json:"status"` // ongoing, completed

	// Cover
	CoverImageID *uuid.UUID    `gorm:"type:uuid" json:"-"`
	CoverImage   *FileMetadata `gorm:"foreignKey:CoverImageID" json:"coverImage,omitempty"`

	// Ownership
	OwnerID *uuid.UUID `gorm:"type:uuid" json:"-"`
	Owner   *User      `gorm:"foreignKey:OwnerID" json:"owner,omitempty"`

	// Flags
	IsPublic      bool `gorm:"default:false" json:"isPublic"`
	TotalChapters int  `gorm:"default:0" json:"totalChapters"`
	Rating        int  `gorm:"default:0" json:"rating"`

	// View stats (denormalized for performance)
	TotalViews    int64      `gorm:"default:0;column:total_views" json:"totalViews"`
	MonthlyViews  int64      `gorm:"default:0;column:monthly_views" json:"monthlyViews"`
	DailyViews    int64      `gorm:"default:0;column:daily_views" json:"dailyViews"`
	LastViewReset *time.Time `gorm:"column:last_view_reset" json:"lastViewReset,omitempty"`

	// Many-to-many
	Categories  []Category    `gorm:"many2many:novel_categories;" json:"categories,omitempty"`
	Genres      []Genre       `gorm:"many2many:novel_genres;" json:"genres,omitempty"`
	Tags        []Tag         `gorm:"many2many:novel_tags;" json:"tags,omitempty"`
	VideoSeries []VideoSeries `gorm:"many2many:novel_video_series;" json:"videoSeries,omitempty"`

	// One-to-many (lazy — not preloaded by default)
	Chapters         []Chapter           `gorm:"foreignKey:NovelID" json:"chapters,omitempty"`
	Comments         []Comment           `gorm:"foreignKey:NovelID" json:"comments,omitempty"`
	Ratings          []Rating            `gorm:"foreignKey:NovelID" json:"-"`
	Reviews          []Review            `gorm:"foreignKey:NovelID" json:"-"`
	Favorites        []Favorite          `gorm:"foreignKey:NovelID" json:"-"`
	Bookmarks        []Bookmark          `gorm:"foreignKey:NovelID" json:"-"`
	ReadingHistories []ReadingHistory    `gorm:"foreignKey:NovelID" json:"-"`
	ViewStats        []ViewStat          `gorm:"foreignKey:NovelID" json:"-"`
	NovelSources     []NovelSource       `gorm:"foreignKey:NovelID" json:"-"`
	Reports          []Report            `gorm:"foreignKey:NovelID" json:"-"`
	Corrections      []CorrectionRequest `gorm:"foreignKey:NovelID" json:"-"`
}
