package model

import (
	"time"

	"github.com/google/uuid"
)

// Report maps to `reports` table
type Report struct {
	Base

	ReporterID uuid.UUID  `gorm:"type:uuid;not null" json:"reporterId"`
	Reporter   *User      `gorm:"foreignKey:ReporterID" json:"reporter,omitempty"`
	NovelID    *uuid.UUID `gorm:"type:uuid;index" json:"novelId,omitempty"`
	Novel      *Novel     `gorm:"foreignKey:NovelID" json:"novel,omitempty"`
	ChapterID  *uuid.UUID `gorm:"type:uuid;index" json:"chapterId,omitempty"`
	Chapter    *Chapter   `gorm:"foreignKey:ChapterID" json:"chapter,omitempty"`
	CommentID  *uuid.UUID `gorm:"type:uuid;index" json:"commentId,omitempty"`
	Comment    *Comment   `gorm:"foreignKey:CommentID" json:"comment,omitempty"`

	Reason        string     `gorm:"type:text;not null" json:"reason"`
	Description   string     `gorm:"type:text" json:"description"`
	Status        string     `gorm:"default:'PENDING'" json:"status"`
	AdminResponse string     `gorm:"type:text" json:"adminResponse"`
	ResolvedAt    *time.Time `json:"resolvedAt,omitempty"`
}

// CorrectionRequest maps to `correction_requests` table
type CorrectionRequest struct {
	Base

	UserID uuid.UUID `gorm:"type:uuid;not null;index" json:"userId"`
	User   *User     `gorm:"foreignKey:UserID" json:"user,omitempty"`

	NovelID uuid.UUID `gorm:"type:uuid;not null;index" json:"novelId"`
	Novel   *Novel    `gorm:"foreignKey:NovelID" json:"novel,omitempty"`

	ChapterID uuid.UUID `gorm:"type:uuid;not null;index" json:"chapterId"`
	Chapter   *Chapter  `gorm:"foreignKey:ChapterID" json:"chapter,omitempty"`

	ChapterNumber  int    `json:"chapterNumber"`
	ParagraphIndex *int   `json:"paragraphIndex,omitempty"`
	ParagraphsRaw  string `gorm:"column:paragraph_indices;type:text" json:"-"`
	CharIndex      *int   `json:"charIndex,omitempty"`

	OriginalText  string `gorm:"type:text;not null" json:"originalText"`
	SuggestedText string `gorm:"type:text;not null" json:"suggestedText"`
	Reason        string `gorm:"type:text" json:"reason"`

	Status            string `gorm:"default:'PENDING'" json:"status"`
	RejectionReason   string `gorm:"type:text" json:"rejectionReason"`
	PreviousParagraph string `gorm:"type:text" json:"previousParagraph"`
	ParagraphText     string `gorm:"type:text" json:"paragraphText"`
	NextParagraph     string `gorm:"type:text" json:"nextParagraph"`
}
