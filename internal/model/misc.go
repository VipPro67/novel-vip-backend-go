package model

import (
	"time"

	"github.com/google/uuid"
)

type SyncStatus string

const (
	SyncStatusPending SyncStatus = "PENDING"
	SyncStatusSyncing SyncStatus = "SYNCING"
	SyncStatusSuccess SyncStatus = "SUCCESS"
	SyncStatusFailed  SyncStatus = "FAILED"
)

// NovelSource maps to `novel_sources` table (for crawler/sync)
type NovelSource struct {
	Base

	SourceURL    string     `gorm:"not null" json:"sourceUrl"`
	SourceName   string     `json:"sourceName"`
	LastSyncedAt *time.Time `json:"lastSyncedAt,omitempty"`
	SyncStatus   SyncStatus `gorm:"default:'PENDING'" json:"syncStatus"`
	AutoSync     bool       `gorm:"default:false" json:"autoSync"`
	SyncInterval int        `gorm:"default:24" json:"syncInterval"` // hours

	NovelID uuid.UUID `gorm:"type:uuid;not null;index" json:"novelId"`
	Novel   *Novel    `gorm:"foreignKey:NovelID" json:"-"`
}

// VideoSeries maps to `video_series` table
type VideoSeries struct {
	Base

	Title        string `gorm:"not null" json:"title"`
	Description  string `gorm:"type:text" json:"description"`
	ThumbnailURL string `json:"thumbnailUrl"`
	Order        int    `gorm:"default:0" json:"order"`

	Videos []Video `gorm:"foreignKey:SeriesID" json:"videos,omitempty"`
	Novels []Novel `gorm:"many2many:novel_video_series;" json:"-"`
}

// Video maps to `videos` table
type Video struct {
	Base

	Title    string `gorm:"not null" json:"title"`
	VideoURL string `gorm:"not null" json:"videoUrl"`
	Duration int    `gorm:"default:0" json:"duration"` // seconds
	Order    int    `gorm:"default:0" json:"order"`

	SeriesID uuid.UUID    `gorm:"type:uuid;not null;index" json:"seriesId"`
	Series   *VideoSeries `gorm:"foreignKey:SeriesID" json:"-"`
}

// ViewStat maps to `view_stats` table
type ViewStat struct {
	Base

	Date     time.Time `gorm:"not null;index" json:"date"`
	Count    int64     `gorm:"default:0" json:"count"`
	ViewType string    `gorm:"default:'daily'" json:"viewType"` // daily, monthly

	NovelID   uuid.UUID  `gorm:"type:uuid;not null;index" json:"novelId"`
	Novel     *Novel     `gorm:"foreignKey:NovelID" json:"-"`
	ChapterID *uuid.UUID `gorm:"type:uuid;index" json:"chapterId,omitempty"`
	Chapter   *Chapter   `gorm:"foreignKey:ChapterID" json:"-"`
}

type SystemJobStatus string
type SystemJobType string

const (
	SystemJobStatusQueued     SystemJobStatus = "QUEUED"
	SystemJobStatusProcessing SystemJobStatus = "PROCESSING"
	SystemJobStatusDone       SystemJobStatus = "DONE"
	SystemJobStatusFailed     SystemJobStatus = "FAILED"

	SystemJobTypeEmailVerification SystemJobType = "EMAIL_VERIFICATION"
	SystemJobTypeEpubImport        SystemJobType = "EPUB_IMPORT"
	SystemJobTypeNovelSync         SystemJobType = "NOVEL_SYNC"
	SystemJobTypeTTS               SystemJobType = "TTS_GENERATION"
	SystemJobTypeChapterAudio      SystemJobType = "CHAPTER_AUDIO"
)

type EpubImportType string

const (
	EpubImportTypeCreateNovel    EpubImportType = "CREATE_NOVEL"
	EpubImportTypeAppendChapters EpubImportType = "APPEND_CHAPTERS"
)

// SystemJob maps to `system_jobs` table
type SystemJob struct {
	Base

	Type       SystemJobType   `gorm:"not null" json:"type"`
	Status     SystemJobStatus `gorm:"not null;default:'QUEUED'" json:"status"`
	ImportType *EpubImportType `gorm:"type:varchar(50)" json:"importType,omitempty"`

	ImportFileID *uuid.UUID    `gorm:"type:uuid;index" json:"importFileId,omitempty"`
	ImportFile   *FileMetadata `gorm:"foreignKey:ImportFileID" json:"importFile,omitempty"`

	UserID uuid.UUID `gorm:"type:uuid;not null;index" json:"userId"`

	NovelID *uuid.UUID `gorm:"type:uuid;index" json:"novelId,omitempty"`

	Slug            string `gorm:"type:varchar(255)" json:"slug,omitempty"`
	RequestedStatus string `gorm:"type:varchar(50)" json:"requestedStatus,omitempty"`

	ChapterID     *uuid.UUID `gorm:"type:uuid;index" json:"chapterId,omitempty"`
	ChapterNumber *int       `json:"chapterNumber,omitempty"`

	StatusMessage string `gorm:"type:text" json:"statusMessage,omitempty"`

	TotalChapters     int `gorm:"default:0" json:"totalChapters"`
	ChaptersProcessed int `gorm:"default:0" json:"chaptersProcessed"`
	AudioCompleted    int `gorm:"default:0" json:"audioCompleted"`

	CompletedAt *time.Time `json:"completedAt,omitempty"`

	OriginalFileName string `gorm:"type:varchar(255)" json:"originalFileName,omitempty"`
}
