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
	SyncStatusIdle    SyncStatus = "IDLE"
)

// NovelSource maps to `novel_sources` table (for crawler/sync)
type NovelSource struct {
	Base

	NovelID uuid.UUID `gorm:"type:uuid;not null;index" json:"novelId"`
	Novel   *Novel    `gorm:"foreignKey:NovelID" json:"novel,omitempty"`

	SourceURL string `gorm:"not null" json:"sourceUrl"`
	SourceID  string `json:"sourceId"`

	SourcePlatform string `json:"sourcePlatform"`
	Enabled        bool   `gorm:"default:true" json:"enabled"`

	LastSyncedChapter *int       `json:"lastSyncedChapter,omitempty"`
	LastSyncTime      *time.Time `json:"lastSyncTime,omitempty"`
	SyncStatus        SyncStatus `gorm:"default:'IDLE'" json:"syncStatus"`
	NextSyncTime      *time.Time `json:"nextSyncTime,omitempty"`

	SyncIntervalMinutes int    `gorm:"default:60" json:"syncIntervalMinutes"`
	ErrorMessage        string `json:"errorMessage"`
	ConsecutiveFailures int    `gorm:"default:0" json:"consecutiveFailures"`
}

// VideoSeries maps to `video_series` table
type VideoSeries struct {
	Base

	Title       string `gorm:"not null" json:"title"`
	Description string `gorm:"type:text" json:"description"`

	Videos []Video `gorm:"foreignKey:VideoSeriesID" json:"videos,omitempty"`
	Novels []Novel `gorm:"many2many:novel_video_series;" json:"-"`
}

// Video maps to `videos` table
type Video struct {
	Base

	Title       string `gorm:"not null" json:"title"`
	Description string `gorm:"type:text" json:"description"`
	VideoURL    string `gorm:"not null" json:"videoUrl"`
	Platform    string `gorm:"not null" json:"platform"`
	EmbedURL    string `gorm:"not null" json:"embedUrl"`
	ExternalID  string `json:"externalId"`

	VideoSeriesID *uuid.UUID   `gorm:"column:video_series_id;type:uuid;index" json:"videoSeriesId,omitempty"`
	VideoSeries   *VideoSeries `gorm:"foreignKey:VideoSeriesID" json:"-"`
}

// ViewStat maps to `view_stats` table
type ViewStat struct {
	Base

	NovelID uuid.UUID `gorm:"type:uuid;not null;index" json:"novelId"`
	Novel   *Novel    `gorm:"foreignKey:NovelID" json:"-"`

	ChapterID *uuid.UUID `gorm:"type:uuid;index" json:"chapterId,omitempty"`
	Chapter   *Chapter   `gorm:"foreignKey:ChapterID" json:"-"`

	UserID *uuid.UUID `gorm:"type:uuid;index" json:"userId,omitempty"`
	User   *User      `gorm:"foreignKey:UserID" json:"-"`

	ViewDate time.Time `gorm:"column:view_date;not null;index" json:"viewDate"`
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

// SystemJob maps to `epub_import_jobs` so Go jobs stay compatible with the
// existing Java workers and job history.
type SystemJob struct {
	Base

	Type       SystemJobType   `gorm:"column:job_type;not null" json:"type"`
	Status     SystemJobStatus `gorm:"not null;default:'QUEUED'" json:"status"`
	ImportType *EpubImportType `gorm:"type:varchar(50)" json:"importType,omitempty"`

	ImportFileID *uuid.UUID    `gorm:"column:file_metadata_id;type:uuid;index" json:"importFileId,omitempty"`
	ImportFile   *FileMetadata `gorm:"foreignKey:ImportFileID" json:"importFile,omitempty"`

	UserID uuid.UUID `gorm:"type:uuid;not null;index" json:"userId"`

	NovelID *uuid.UUID `gorm:"type:uuid;index" json:"novelId,omitempty"`

	Slug            string `gorm:"type:varchar(255)" json:"slug,omitempty"`
	RequestedStatus string `gorm:"type:varchar(50)" json:"requestedStatus,omitempty"`

	ChapterID     *uuid.UUID `gorm:"type:uuid;index" json:"chapterId,omitempty"`
	ChapterNumber *int       `gorm:"column:chapter_number" json:"chapterNumber,omitempty"`

	StatusMessage string `gorm:"type:text" json:"statusMessage,omitempty"`

	TotalChapters     int `gorm:"default:0" json:"totalChapters"`
	ChaptersProcessed int `gorm:"default:0" json:"chaptersProcessed"`
	AudioCompleted    int `gorm:"default:0" json:"audioCompleted"`

	CompletedAt *time.Time `json:"completedAt,omitempty"`

	OriginalFileName string `gorm:"type:varchar(255)" json:"originalFileName,omitempty"`
}

func (SystemJob) TableName() string {
	return "epub_import_jobs"
}
