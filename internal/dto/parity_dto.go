package dto

import (
	"time"

	"github.com/google/uuid"
)

type FeatureRequestDTO struct {
	ID          uuid.UUID `json:"id"`
	IsActive    bool      `json:"isActive"`
	IsDeleted   bool      `json:"isDeleted"`
	CreatedBy   uuid.UUID `json:"createdBy"`
	UpdatedBy   uuid.UUID `json:"updatedBy"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	UserID      uuid.UUID `json:"userId"`
	Username    string    `json:"username"`
	FullName    string    `json:"fullName"`
	Status      string    `json:"status"`
	VoteCount   int       `json:"voteCount"`
}

type CreateFeatureRequestDTO struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description" binding:"required"`
}

type FileMetadataUpdateDTO struct {
	FileName string `json:"fileName" binding:"required"`
	Type     string `json:"type"`
}

type GamificationProfileDTO struct {
	Points               int64            `json:"points"`
	RankName             string           `json:"rankName"`
	RankLevel            int              `json:"rankLevel"`
	RankStyle            string           `json:"rankStyle"`
	NextRankPoints       int64            `json:"nextRankPoints"`
	Achievements         []AchievementDTO `json:"achievements"`
	EquippedAchievements []AchievementDTO `json:"equippedAchievements"`
}

type AchievementDTO struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
	IconURL     string `json:"iconUrl"`
	IsEquipped  bool   `json:"isEquipped"`
}

type GroupDTO struct {
	ID          uuid.UUID `json:"id"`
	IsActive    bool      `json:"isActive"`
	IsDeleted   bool      `json:"isDeleted"`
	CreatedBy   uuid.UUID `json:"createdBy"`
	UpdatedBy   uuid.UUID `json:"updatedBy"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
}

type CreateGroupDTO struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description" binding:"required"`
}

type UpdateGroupDTO struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description" binding:"required"`
}

type GroupMemberDTO struct {
	ID          uuid.UUID `json:"id"`
	UserID      uuid.UUID `json:"userId"`
	GroupID     uuid.UUID `json:"groupId"`
	IsAdmin     bool      `json:"isAdmin"`
	DisplayName string    `json:"displayName"`
	JoinedAt    string    `json:"joinedAt"`
}

type CreateGroupMemberDTO struct {
	UserID      uuid.UUID `json:"userId" binding:"required"`
	GroupID     uuid.UUID `json:"groupId,omitempty"`
	IsAdmin     bool      `json:"isAdmin"`
	DisplayName string    `json:"displayName"`
}

type MessageDTO struct {
	ID        uuid.UUID       `json:"id"`
	IsActive  bool            `json:"isActive"`
	IsDeleted bool            `json:"isDeleted"`
	CreatedBy uuid.UUID       `json:"createdBy"`
	UpdatedBy uuid.UUID       `json:"updatedBy"`
	CreatedAt time.Time       `json:"createdAt"`
	UpdatedAt time.Time       `json:"updatedAt"`
	Sender    *UserSummaryDTO `json:"sender,omitempty"`
	Receiver  *UserSummaryDTO `json:"receiver,omitempty"`
	Group     *GroupDTO       `json:"group,omitempty"`
	Content   string          `json:"content"`
	IsRead    bool            `json:"isRead"`
}

type CreateMessageDTO struct {
	ReceiverID *uuid.UUID `json:"receiverId,omitempty"`
	GroupID    *uuid.UUID `json:"groupId,omitempty"`
	Content    string     `json:"content" binding:"required"`
}

type NovelSourceDTO struct {
	ID                  uuid.UUID  `json:"id"`
	NovelID             uuid.UUID  `json:"novelId"`
	NovelTitle          string     `json:"novelTitle"`
	SourceURL           string     `json:"sourceUrl"`
	SourceID            string     `json:"sourceId"`
	SourcePlatform      string     `json:"sourcePlatform"`
	Enabled             bool       `json:"enabled"`
	LastSyncedChapter   *int       `json:"lastSyncedChapter,omitempty"`
	LastSyncTime        *time.Time `json:"lastSyncTime,omitempty"`
	SyncStatus          string     `json:"syncStatus"`
	NextSyncTime        *time.Time `json:"nextSyncTime,omitempty"`
	SyncIntervalMinutes int        `json:"syncIntervalMinutes"`
	ErrorMessage        string     `json:"errorMessage"`
	ConsecutiveFailures int        `json:"consecutiveFailures"`
	CreatedAt           time.Time  `json:"createdAt"`
	UpdatedAt           time.Time  `json:"updatedAt"`
	CreatedBy           uuid.UUID  `json:"createdBy"`
	UpdatedBy           uuid.UUID  `json:"updatedBy"`
}

type CreateNovelSourceDTO struct {
	NovelID             uuid.UUID `json:"novelId" binding:"required"`
	SourceURL           string    `json:"sourceUrl" binding:"required"`
	SourceID            string    `json:"sourceId"`
	SourcePlatform      string    `json:"sourcePlatform"`
	SyncIntervalMinutes *int      `json:"syncIntervalMinutes"`
}

type UpdateNovelSourceDTO struct {
	Enabled             *bool  `json:"enabled"`
	SyncIntervalMinutes *int   `json:"syncIntervalMinutes"`
	SourceID            string `json:"sourceId"`
}

type ShubaImportRequestDTO struct {
	NovelSourceID *uuid.UUID `json:"novelSourceId,omitempty"`
	StartChapter  *int       `json:"startChapter"`
	EndChapter    *int       `json:"endChapter"`
	FullImport    *bool      `json:"fullImport"`
}

type ReportDTO struct {
	ID            uuid.UUID   `json:"id"`
	IsActive      bool        `json:"isActive"`
	IsDeleted     bool        `json:"isDeleted"`
	CreatedBy     uuid.UUID   `json:"createdBy"`
	UpdatedBy     uuid.UUID   `json:"updatedBy"`
	CreatedAt     time.Time   `json:"createdAt"`
	UpdatedAt     time.Time   `json:"updatedAt"`
	Reporter      *UserDTO    `json:"reporter,omitempty"`
	Novel         *NovelDTO   `json:"novel,omitempty"`
	Chapter       *ChapterDTO `json:"chapter,omitempty"`
	Comment       *CommentDTO `json:"comment,omitempty"`
	Reason        string      `json:"reason"`
	Description   string      `json:"description"`
	Status        string      `json:"status"`
	AdminResponse string      `json:"adminResponse"`
}

type ReportCreateDTO struct {
	NovelID     *uuid.UUID `json:"novelId,omitempty"`
	ChapterID   *uuid.UUID `json:"chapterId,omitempty"`
	CommentID   *uuid.UUID `json:"commentId,omitempty"`
	Reason      string     `json:"reason" binding:"required"`
	Description string     `json:"description"`
}

type ReportUpdateDTO struct {
	Status        string `json:"status" binding:"required"`
	AdminResponse string `json:"adminResponse"`
}

type RoleApprovalDTO struct {
	ID              uuid.UUID `json:"id"`
	UserID          uuid.UUID `json:"userId"`
	Username        string    `json:"username"`
	RequestedRole   string    `json:"requestedRole"`
	Status          string    `json:"status"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
	ProcessedBy     string    `json:"processedBy"`
	RejectionReason string    `json:"rejectionReason"`
}

type RoleRequestDTO struct {
	RequestedRole string `json:"requestedRole" binding:"required"`
	Reason        string `json:"reason"`
}

type RoleRejectDTO struct {
	Reason string `json:"reason" binding:"required"`
}

type VideoDTO struct {
	ID            uuid.UUID  `json:"id"`
	Title         string     `json:"title"`
	Description   string     `json:"description"`
	VideoURL      string     `json:"videoUrl"`
	EmbedURL      string     `json:"embedUrl"`
	Platform      string     `json:"platform"`
	ExternalID    string     `json:"externalId"`
	VideoSeriesID *uuid.UUID `json:"videoSeriesId,omitempty"`
	CreatedAt     time.Time  `json:"createdAt"`
	UpdatedAt     time.Time  `json:"updatedAt"`
}

type CreateVideoDTO struct {
	Title         string     `json:"title" binding:"required"`
	Description   string     `json:"description"`
	VideoURL      string     `json:"videoUrl" binding:"required"`
	VideoSeriesID *uuid.UUID `json:"videoSeriesId,omitempty"`
}

type UpdateVideoDTO struct {
	Title         string     `json:"title" binding:"required"`
	Description   string     `json:"description"`
	VideoURL      string     `json:"videoUrl" binding:"required"`
	VideoSeriesID *uuid.UUID `json:"videoSeriesId,omitempty"`
}

type VideoSeriesDTO struct {
	ID          uuid.UUID `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type CreateVideoSeriesDTO struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description"`
}

type UpdateVideoSeriesDTO struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description"`
}

type CorrectionRequestDTO struct {
	ID                uuid.UUID `json:"id"`
	UserID            uuid.UUID `json:"userId"`
	NovelID           uuid.UUID `json:"novelId"`
	ChapterID         uuid.UUID `json:"chapterId"`
	ChapterNumber     int       `json:"chapterNumber"`
	CharIndex         *int      `json:"charIndex,omitempty"`
	ParagraphIndex    *int      `json:"paragraphIndex,omitempty"`
	ParagraphIndices  []int     `json:"paragraphIndices,omitempty"`
	OriginalText      string    `json:"originalText"`
	SuggestedText     string    `json:"suggestedText"`
	Reason            string    `json:"reason"`
	Status            string    `json:"status"`
	RejectionReason   string    `json:"rejectionReason"`
	PreviousParagraph string    `json:"previousParagraph"`
	ParagraphText     string    `json:"paragraphText"`
	NextParagraph     string    `json:"nextParagraph"`
	CreatedAt         time.Time `json:"createdAt"`
	UpdatedAt         time.Time `json:"updatedAt"`
}

type CreateCorrectionRequestDTO struct {
	NovelID          uuid.UUID `json:"novelId" binding:"required"`
	ChapterID        uuid.UUID `json:"chapterId" binding:"required"`
	ChapterNumber    int       `json:"chapterNumber"`
	CharIndex        *int      `json:"charIndex,omitempty"`
	ParagraphIndex   *int      `json:"paragraphIndex,omitempty"`
	ParagraphIndices []int     `json:"paragraphIndices,omitempty"`
	OriginalText     string    `json:"originalText" binding:"required"`
	SuggestedText    string    `json:"suggestedText" binding:"required"`
	Reason           string    `json:"reason"`
}

type CorrectionRequestWithDetailsDTO struct {
	CorrectionRequestDTO
	User    *UserDTO    `json:"user,omitempty"`
	Novel   *NovelDTO   `json:"novel,omitempty"`
	Chapter *ChapterDTO `json:"chapter,omitempty"`
}

type RejectCorrectionDTO struct {
	Reason string `json:"reason"`
}
