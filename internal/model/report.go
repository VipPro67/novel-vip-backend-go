package model

import "github.com/google/uuid"

// Report maps to `reports` table
type Report struct {
	Base

	Reason  string `gorm:"type:text;not null" json:"reason"`
	Status  string `gorm:"default:'PENDING'" json:"status"` // PENDING, RESOLVED, REJECTED
	AdminNote string `gorm:"type:text" json:"adminNote"`

	ReporterID uuid.UUID  `gorm:"type:uuid;not null" json:"reporterId"`
	Reporter   *User      `gorm:"foreignKey:ReporterID" json:"reporter,omitempty"`
	NovelID    *uuid.UUID `gorm:"type:uuid;index" json:"novelId,omitempty"`
	Novel      *Novel     `gorm:"foreignKey:NovelID" json:"novel,omitempty"`
	ChapterID  *uuid.UUID `gorm:"type:uuid;index" json:"chapterId,omitempty"`
	Chapter    *Chapter   `gorm:"foreignKey:ChapterID" json:"chapter,omitempty"`
	CommentID  *uuid.UUID `gorm:"type:uuid;index" json:"commentId,omitempty"`
	Comment    *Comment   `gorm:"foreignKey:CommentID" json:"comment,omitempty"`
}

// CorrectionRequest maps to `correction_requests` table
type CorrectionRequest struct {
	Base

	OriginalText   string `gorm:"type:text;not null" json:"originalText"`
	CorrectedText  string `gorm:"type:text;not null" json:"correctedText"`
	Note           string `gorm:"type:text" json:"note"`
	Status         string `gorm:"default:'PENDING'" json:"status"` // PENDING, APPROVED, REJECTED
	RejectionReason string `gorm:"type:text" json:"rejectionReason"`

	UserID    uuid.UUID  `gorm:"type:uuid;not null;index" json:"userId"`
	User      *User      `gorm:"foreignKey:UserID" json:"user,omitempty"`
	NovelID   *uuid.UUID `gorm:"type:uuid;index" json:"novelId,omitempty"`
	Novel     *Novel     `gorm:"foreignKey:NovelID" json:"novel,omitempty"`
	ChapterID *uuid.UUID `gorm:"type:uuid;index" json:"chapterId,omitempty"`
	Chapter   *Chapter   `gorm:"foreignKey:ChapterID" json:"chapter,omitempty"`
}
