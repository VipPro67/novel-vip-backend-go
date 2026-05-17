package repository

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/vippro67/novel-vip-backend-go/internal/model"
	"gorm.io/gorm"
)

type FeatureRequestRepository struct{ db *gorm.DB }

func NewFeatureRequestRepository(db *gorm.DB) *FeatureRequestRepository {
	return &FeatureRequestRepository{db: db}
}

func (r *FeatureRequestRepository) FindByID(id uuid.UUID) (*model.FeatureRequest, error) {
	var req model.FeatureRequest
	err := r.db.Preload("Requester").First(&req, "id = ?", id).Error
	return &req, err
}

func (r *FeatureRequestRepository) FindAll(offset, limit int, orderBy, dir string) ([]model.FeatureRequest, int64, error) {
	var items []model.FeatureRequest
	var total int64
	base := r.db.Model(&model.FeatureRequest{}).Where("is_deleted = false")
	base.Count(&total)
	err := base.Preload("Requester").Order(sanitizeOrder(orderBy, dir)).Offset(offset).Limit(limit).Find(&items).Error
	return items, total, err
}

func (r *FeatureRequestRepository) FindByStatus(status string, offset, limit int, orderBy, dir string) ([]model.FeatureRequest, int64, error) {
	var items []model.FeatureRequest
	var total int64
	base := r.db.Model(&model.FeatureRequest{}).Where("status = ? AND is_deleted = false", strings.ToUpper(status))
	base.Count(&total)
	err := base.Preload("Requester").Order(sanitizeOrder(orderBy, dir)).Offset(offset).Limit(limit).Find(&items).Error
	return items, total, err
}

func (r *FeatureRequestRepository) HasUserVoted(featureID, userID uuid.UUID) (bool, error) {
	var count int64
	err := r.db.Table("feature_request_votes").
		Where("feature_request_id = ? AND user_id = ?", featureID, userID).
		Count(&count).Error
	return count > 0, err
}

func (r *FeatureRequestRepository) AddVote(featureID, userID uuid.UUID) error {
	return r.db.Table("feature_request_votes").Create(map[string]any{
		"feature_request_id": featureID,
		"user_id":            userID,
	}).Error
}

func (r *FeatureRequestRepository) Save(req *model.FeatureRequest) error { return r.db.Save(req).Error }
func (r *FeatureRequestRepository) Delete(req *model.FeatureRequest) error {
	return r.db.Delete(req).Error
}

type GroupRepository struct{ db *gorm.DB }

func NewGroupRepository(db *gorm.DB) *GroupRepository { return &GroupRepository{db: db} }

func (r *GroupRepository) FindByID(id uuid.UUID) (*model.Group, error) {
	var group model.Group
	err := r.db.First(&group, "id = ?", id).Error
	return &group, err
}

func (r *GroupRepository) FindAll(offset, limit int, orderBy, dir string) ([]model.Group, int64, error) {
	var groups []model.Group
	var total int64
	base := r.db.Model(&model.Group{}).Where("is_deleted = false")
	base.Count(&total)
	err := base.Order(sanitizeOrder(orderBy, dir)).Offset(offset).Limit(limit).Find(&groups).Error
	return groups, total, err
}

func (r *GroupRepository) Save(group *model.Group) error   { return r.db.Save(group).Error }
func (r *GroupRepository) Delete(group *model.Group) error { return r.db.Delete(group).Error }

type GroupMemberRepository struct{ db *gorm.DB }

func NewGroupMemberRepository(db *gorm.DB) *GroupMemberRepository {
	return &GroupMemberRepository{db: db}
}

func (r *GroupMemberRepository) FindByID(id uuid.UUID) (*model.GroupMember, error) {
	var member model.GroupMember
	err := r.db.Preload("User").Preload("Group").First(&member, "id = ?", id).Error
	return &member, err
}

func (r *GroupMemberRepository) FindByUserAndGroup(userID, groupID uuid.UUID) (*model.GroupMember, error) {
	var member model.GroupMember
	err := r.db.Preload("User").Preload("Group").
		Where("user_id = ? AND group_id = ?", userID, groupID).
		First(&member).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &member, err
}

func (r *GroupMemberRepository) FindByGroup(groupID uuid.UUID, offset, limit int, orderBy, dir string) ([]model.GroupMember, int64, error) {
	var items []model.GroupMember
	var total int64
	base := r.db.Model(&model.GroupMember{}).Where("group_id = ?", groupID)
	base.Count(&total)
	err := base.Preload("User").Order(sanitizeOrder(orderBy, dir)).Offset(offset).Limit(limit).Find(&items).Error
	return items, total, err
}

func (r *GroupMemberRepository) FindGroupsByUser(userID uuid.UUID, offset, limit int, orderBy, dir string) ([]model.Group, int64, error) {
	var groups []model.Group
	var total int64
	base := r.db.Model(&model.Group{}).
		Joins("JOIN group_members gm ON gm.group_id = groups.id").
		Where("gm.user_id = ? AND groups.is_deleted = false", userID).
		Distinct("groups.*")
	base.Count(&total)
	err := base.Order("groups." + sanitizeOrder(orderBy, dir)).Offset(offset).Limit(limit).Find(&groups).Error
	return groups, total, err
}

func (r *GroupMemberRepository) Save(member *model.GroupMember) error { return r.db.Save(member).Error }
func (r *GroupMemberRepository) Delete(member *model.GroupMember) error {
	return r.db.Delete(member).Error
}

type MessageRepository struct{ db *gorm.DB }

func NewMessageRepository(db *gorm.DB) *MessageRepository { return &MessageRepository{db: db} }

func (r *MessageRepository) withGraph(q *gorm.DB) *gorm.DB {
	return q.Preload("Sender").Preload("Receiver").Preload("Group")
}

func (r *MessageRepository) FindByID(id uuid.UUID) (*model.Message, error) {
	var msg model.Message
	err := r.withGraph(r.db).First(&msg, "id = ?", id).Error
	return &msg, err
}

func (r *MessageRepository) FindAll(offset, limit int, orderBy, dir string) ([]model.Message, int64, error) {
	var items []model.Message
	var total int64
	base := r.db.Model(&model.Message{}).Where("is_deleted = false")
	base.Count(&total)
	err := r.withGraph(base).Order(sanitizeOrder(orderBy, dir)).Offset(offset).Limit(limit).Find(&items).Error
	return items, total, err
}

func (r *MessageRepository) Search(content string, userID uuid.UUID) ([]model.Message, error) {
	var items []model.Message
	err := r.withGraph(r.db.Model(&model.Message{})).
		Joins("LEFT JOIN group_members gm ON gm.group_id = messages.group_id").
		Where("messages.content ILIKE ?", "%"+content+"%").
		Where(
			r.db.Where("messages.sender_id = ? OR messages.receiver_id = ?", userID, userID).
				Or("gm.user_id = ?", userID),
		).
		Order("messages.created_at DESC").
		Distinct("messages.*").
		Find(&items).Error
	return items, err
}

func (r *MessageRepository) FindConversation(id, userID uuid.UUID, offset, limit int, orderBy, dir string) ([]model.Message, int64, error) {
	var items []model.Message
	var total int64

	dmBase := r.db.Model(&model.Message{}).
		Where("group_id IS NULL").
		Where("(sender_id = ? AND receiver_id = ?) OR (sender_id = ? AND receiver_id = ?)", userID, id, id, userID)

	var groupMemberCount int64
	_ = r.db.Model(&model.GroupMember{}).Where("group_id = ? AND user_id = ?", id, userID).Count(&groupMemberCount).Error
	if groupMemberCount > 0 {
		groupBase := r.db.Model(&model.Message{}).Where("group_id = ?", id)
		groupBase.Count(&total)
		err := r.withGraph(groupBase).Order(sanitizeOrder(orderBy, dir)).Offset(offset).Limit(limit).Find(&items).Error
		return items, total, err
	}

	dmBase.Count(&total)
	err := r.withGraph(dmBase).Order(sanitizeOrder(orderBy, dir)).Offset(offset).Limit(limit).Find(&items).Error
	return items, total, err
}

func (r *MessageRepository) FindByUser(userID uuid.UUID) ([]model.Message, error) {
	var items []model.Message
	err := r.withGraph(r.db.Model(&model.Message{})).
		Joins("LEFT JOIN group_members gm ON gm.group_id = messages.group_id").
		Where("messages.sender_id = ? OR messages.receiver_id = ? OR gm.user_id = ?", userID, userID, userID).
		Order("messages.created_at DESC").
		Distinct("messages.*").
		Find(&items).Error
	return items, err
}

func (r *MessageRepository) Save(msg *model.Message) error   { return r.db.Save(msg).Error }
func (r *MessageRepository) Delete(msg *model.Message) error { return r.db.Delete(msg).Error }

type NovelSourceRepository struct{ db *gorm.DB }

func NewNovelSourceRepository(db *gorm.DB) *NovelSourceRepository {
	return &NovelSourceRepository{db: db}
}

func (r *NovelSourceRepository) FindByID(id uuid.UUID) (*model.NovelSource, error) {
	var source model.NovelSource
	err := r.db.Preload("Novel").First(&source, "id = ?", id).Error
	return &source, err
}

func (r *NovelSourceRepository) ExistsByNovelIDAndSourceURL(novelID uuid.UUID, url string) bool {
	var count int64
	r.db.Model(&model.NovelSource{}).Where("novel_id = ? AND source_url = ?", novelID, url).Count(&count)
	return count > 0
}

func (r *NovelSourceRepository) FindByNovelID(novelID uuid.UUID) ([]model.NovelSource, error) {
	var items []model.NovelSource
	err := r.db.Preload("Novel").Where("novel_id = ?", novelID).Order("created_at DESC").Find(&items).Error
	return items, err
}

func (r *NovelSourceRepository) FindAll() ([]model.NovelSource, error) {
	var items []model.NovelSource
	err := r.db.Preload("Novel").Order("created_at DESC").Find(&items).Error
	return items, err
}

func (r *NovelSourceRepository) Save(source *model.NovelSource) error { return r.db.Save(source).Error }
func (r *NovelSourceRepository) Delete(source *model.NovelSource) error {
	return r.db.Delete(source).Error
}

type ReportRepository struct{ db *gorm.DB }

func NewReportRepository(db *gorm.DB) *ReportRepository { return &ReportRepository{db: db} }

func (r *ReportRepository) withGraph(q *gorm.DB) *gorm.DB {
	return q.Preload("Reporter.Roles").Preload("Novel.CoverImage").Preload("Chapter").Preload("Comment.User")
}

func (r *ReportRepository) FindByID(id uuid.UUID) (*model.Report, error) {
	var report model.Report
	err := r.withGraph(r.db).First(&report, "id = ?", id).Error
	return &report, err
}

func (r *ReportRepository) FindAll(offset, limit int, orderBy, dir string) ([]model.Report, int64, error) {
	var items []model.Report
	var total int64
	base := r.db.Model(&model.Report{})
	base.Count(&total)
	err := r.withGraph(base).Order(sanitizeOrder(orderBy, dir)).Offset(offset).Limit(limit).Find(&items).Error
	return items, total, err
}

func (r *ReportRepository) FindByStatus(status string, offset, limit int, orderBy, dir string) ([]model.Report, int64, error) {
	var items []model.Report
	var total int64
	base := r.db.Model(&model.Report{}).Where("status = ?", strings.ToUpper(status))
	base.Count(&total)
	err := r.withGraph(base).Order(sanitizeOrder(orderBy, dir)).Offset(offset).Limit(limit).Find(&items).Error
	return items, total, err
}

func (r *ReportRepository) FindByReporter(userID uuid.UUID, offset, limit int, orderBy, dir string) ([]model.Report, int64, error) {
	var items []model.Report
	var total int64
	base := r.db.Model(&model.Report{}).Where("reporter_id = ?", userID)
	base.Count(&total)
	err := r.withGraph(base).Order(sanitizeOrder(orderBy, dir)).Offset(offset).Limit(limit).Find(&items).Error
	return items, total, err
}

func (r *ReportRepository) FindByNovel(novelID uuid.UUID, offset, limit int, orderBy, dir string) ([]model.Report, int64, error) {
	var items []model.Report
	var total int64
	base := r.db.Model(&model.Report{}).Where("novel_id = ?", novelID)
	base.Count(&total)
	err := r.withGraph(base).Order(sanitizeOrder(orderBy, dir)).Offset(offset).Limit(limit).Find(&items).Error
	return items, total, err
}

func (r *ReportRepository) ExistsPendingByReporterAndNovel(userID, novelID uuid.UUID) bool {
	var count int64
	r.db.Model(&model.Report{}).
		Where("reporter_id = ? AND novel_id = ? AND status = 'PENDING'", userID, novelID).
		Count(&count)
	return count > 0
}

func (r *ReportRepository) ExistsPendingByReporterAndChapter(userID, chapterID uuid.UUID) bool {
	var count int64
	r.db.Model(&model.Report{}).
		Where("reporter_id = ? AND chapter_id = ? AND status = 'PENDING'", userID, chapterID).
		Count(&count)
	return count > 0
}

func (r *ReportRepository) ExistsPendingByReporterAndComment(userID, commentID uuid.UUID) bool {
	var count int64
	r.db.Model(&model.Report{}).
		Where("reporter_id = ? AND comment_id = ? AND status = 'PENDING'", userID, commentID).
		Count(&count)
	return count > 0
}

func (r *ReportRepository) Save(report *model.Report) error { return r.db.Save(report).Error }

type CorrectionRequestRepository struct{ db *gorm.DB }

func NewCorrectionRequestRepository(db *gorm.DB) *CorrectionRequestRepository {
	return &CorrectionRequestRepository{db: db}
}

func (r *CorrectionRequestRepository) withGraph(q *gorm.DB) *gorm.DB {
	return q.Preload("User.Roles").Preload("Novel.CoverImage").Preload("Chapter")
}

func (r *CorrectionRequestRepository) FindByID(id uuid.UUID) (*model.CorrectionRequest, error) {
	var req model.CorrectionRequest
	err := r.withGraph(r.db).First(&req, "id = ?", id).Error
	return &req, err
}

func (r *CorrectionRequestRepository) FindPending(offset, limit int) ([]model.CorrectionRequest, int64, error) {
	return r.FindByStatus("PENDING", offset, limit)
}

func (r *CorrectionRequestRepository) FindByStatus(status string, offset, limit int) ([]model.CorrectionRequest, int64, error) {
	var items []model.CorrectionRequest
	var total int64
	base := r.db.Model(&model.CorrectionRequest{}).Where("status = ?", strings.ToUpper(status))
	base.Count(&total)
	err := r.withGraph(base).Order("created_at DESC").Offset(offset).Limit(limit).Find(&items).Error
	return items, total, err
}

func (r *CorrectionRequestRepository) FindByUser(userID uuid.UUID, offset, limit int) ([]model.CorrectionRequest, int64, error) {
	var items []model.CorrectionRequest
	var total int64
	base := r.db.Model(&model.CorrectionRequest{}).Where("user_id = ?", userID)
	base.Count(&total)
	err := r.withGraph(base).Order("created_at DESC").Offset(offset).Limit(limit).Find(&items).Error
	return items, total, err
}

func (r *CorrectionRequestRepository) Save(req *model.CorrectionRequest) error {
	return r.db.Save(req).Error
}

type RoleApprovalRequestRepository struct{ db *gorm.DB }

func NewRoleApprovalRequestRepository(db *gorm.DB) *RoleApprovalRequestRepository {
	return &RoleApprovalRequestRepository{db: db}
}

func (r *RoleApprovalRequestRepository) withGraph(q *gorm.DB) *gorm.DB {
	return q.Preload("User.Roles").Preload("RequestedRole")
}

func (r *RoleApprovalRequestRepository) FindByID(id uuid.UUID) (*model.RoleApprovalRequest, error) {
	var req model.RoleApprovalRequest
	err := r.withGraph(r.db).First(&req, "id = ?", id).Error
	return &req, err
}

func (r *RoleApprovalRequestRepository) FindPendingByUserAndRole(userID uuid.UUID, roleID int) (*model.RoleApprovalRequest, error) {
	var req model.RoleApprovalRequest
	err := r.withGraph(r.db).
		Where("user_id = ? AND role_id = ? AND status = 'PENDING'", userID, roleID).
		First(&req).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &req, err
}

func (r *RoleApprovalRequestRepository) FindByStatus(status string, offset, limit int, orderBy, dir string) ([]model.RoleApprovalRequest, int64, error) {
	var items []model.RoleApprovalRequest
	var total int64
	base := r.db.Model(&model.RoleApprovalRequest{}).Where("status = ?", strings.ToUpper(status))
	base.Count(&total)
	err := r.withGraph(base).Order(sanitizeOrder(orderBy, dir)).Offset(offset).Limit(limit).Find(&items).Error
	return items, total, err
}

func (r *RoleApprovalRequestRepository) FindByUser(userID uuid.UUID, offset, limit int, orderBy, dir string) ([]model.RoleApprovalRequest, int64, error) {
	var items []model.RoleApprovalRequest
	var total int64
	base := r.db.Model(&model.RoleApprovalRequest{}).Where("user_id = ?", userID)
	base.Count(&total)
	err := r.withGraph(base).Order(sanitizeOrder(orderBy, dir)).Offset(offset).Limit(limit).Find(&items).Error
	return items, total, err
}

func (r *RoleApprovalRequestRepository) Save(req *model.RoleApprovalRequest) error {
	return r.db.Save(req).Error
}

type VideoSeriesRepository struct{ db *gorm.DB }

func NewVideoSeriesRepository(db *gorm.DB) *VideoSeriesRepository {
	return &VideoSeriesRepository{db: db}
}

func (r *VideoSeriesRepository) FindByID(id uuid.UUID) (*model.VideoSeries, error) {
	var series model.VideoSeries
	err := r.db.Preload("Videos").First(&series, "id = ?", id).Error
	return &series, err
}

func (r *VideoSeriesRepository) Search(search string, offset, limit int, orderBy, dir string) ([]model.VideoSeries, int64, error) {
	var items []model.VideoSeries
	var total int64
	base := r.db.Model(&model.VideoSeries{})
	if strings.TrimSpace(search) != "" {
		base = base.Where("title ILIKE ? OR description ILIKE ?", "%"+search+"%", "%"+search+"%")
	}
	base.Count(&total)
	err := base.Order(sanitizeOrder(orderBy, dir)).Offset(offset).Limit(limit).Find(&items).Error
	return items, total, err
}

func (r *VideoSeriesRepository) Save(series *model.VideoSeries) error { return r.db.Save(series).Error }
func (r *VideoSeriesRepository) Delete(series *model.VideoSeries) error {
	return r.db.Delete(series).Error
}

type VideoRepository struct{ db *gorm.DB }

func NewVideoRepository(db *gorm.DB) *VideoRepository { return &VideoRepository{db: db} }

func (r *VideoRepository) FindByID(id uuid.UUID) (*model.Video, error) {
	var video model.Video
	err := r.db.First(&video, "id = ?", id).Error
	return &video, err
}

func (r *VideoRepository) FindByVideoURL(url string) (*model.Video, error) {
	var video model.Video
	err := r.db.Where("video_url = ?", url).First(&video).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &video, err
}

func (r *VideoRepository) Search(search string, offset, limit int, orderBy, dir string) ([]model.Video, int64, error) {
	var items []model.Video
	var total int64
	base := r.db.Model(&model.Video{})
	if strings.TrimSpace(search) != "" {
		base = base.Where("title ILIKE ? OR description ILIKE ?", "%"+search+"%", "%"+search+"%")
	}
	base.Count(&total)
	err := base.Order(sanitizeOrder(orderBy, dir)).Offset(offset).Limit(limit).Find(&items).Error
	return items, total, err
}

func (r *VideoRepository) Save(video *model.Video) error   { return r.db.Save(video).Error }
func (r *VideoRepository) Delete(video *model.Video) error { return r.db.Delete(video).Error }

func (r *ReviewRepository) FindAll(offset, limit int, orderBy, dir string) ([]model.Review, int64, error) {
	var items []model.Review
	var total int64
	base := r.db.Model(&model.Review{})
	base.Count(&total)
	err := r.db.Preload("User").Preload("Novel").Order(sanitizeOrder(orderBy, dir)).Offset(offset).Limit(limit).Find(&items).Error
	return items, total, err
}

func (r *ReviewRepository) FindByUser(userID uuid.UUID, offset, limit int, orderBy, dir string) ([]model.Review, int64, error) {
	var items []model.Review
	var total int64
	base := r.db.Model(&model.Review{}).Where("user_id = ?", userID)
	base.Count(&total)
	err := r.db.Preload("User").Preload("Novel").Where("user_id = ?", userID).
		Order(sanitizeOrder(orderBy, dir)).Offset(offset).Limit(limit).Find(&items).Error
	return items, total, err
}

func (r *ReviewRepository) FindByNovelAndUser(novelID, userID uuid.UUID) (*model.Review, error) {
	var review model.Review
	err := r.db.Where("novel_id = ? AND user_id = ?", novelID, userID).First(&review).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &review, err
}

func (r *ReviewRepository) CountByNovelID(novelID uuid.UUID) int64 {
	var count int64
	r.db.Model(&model.Review{}).Where("novel_id = ?", novelID).Count(&count)
	return count
}

func (r *ReviewRepository) CountVerifiedPurchases(novelID uuid.UUID) int64 {
	var count int64
	r.db.Model(&model.Review{}).Where("novel_id = ? AND is_verified_purchase = true", novelID).Count(&count)
	return count
}

func (r *ReviewRepository) AverageRating(novelID uuid.UUID) float64 {
	var avg float64
	r.db.Model(&model.Review{}).Where("novel_id = ?", novelID).Select("COALESCE(AVG(rating), 0)").Scan(&avg)
	return avg
}

func (r *ReviewRepository) RatingDistribution(novelID uuid.UUID) map[int]int64 {
	type row struct {
		Rating int
		Count  int64
	}
	var rows []row
	dist := map[int]int64{1: 0, 2: 0, 3: 0, 4: 0, 5: 0}
	r.db.Model(&model.Review{}).Select("rating, count(*) as count").Where("novel_id = ?", novelID).Group("rating").Scan(&rows)
	for _, item := range rows {
		dist[item.Rating] = item.Count
	}
	return dist
}

func (r *ReviewRepository) FindLatestByNovel(novelID uuid.UUID) (*model.Review, error) {
	var review model.Review
	err := r.db.Preload("User").Preload("Novel").Where("novel_id = ?", novelID).Order("created_at DESC").First(&review).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &review, err
}

func (r *ReviewRepository) FindMostHelpfulByNovel(novelID uuid.UUID) (*model.Review, error) {
	var review model.Review
	err := r.db.Preload("User").Preload("Novel").Where("novel_id = ?", novelID).
		Order("helpful_votes DESC, created_at DESC").First(&review).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &review, err
}

func (r *FileMetadataRepository) FindAllByIDs(ids []uuid.UUID) ([]model.FileMetadata, error) {
	var items []model.FileMetadata
	err := r.db.Where("id IN ?", ids).Find(&items).Error
	return items, err
}

func (r *FileMetadataRepository) FindByStorageKey(key string) (*model.FileMetadata, error) {
	var item model.FileMetadata
	err := r.db.Where("public_id = ?", key).First(&item).Error
	return &item, err
}

func (r *FileMetadataRepository) Update(id uuid.UUID, fileName, fileType string) (*model.FileMetadata, error) {
	item, err := r.FindByID(id)
	if err != nil {
		return nil, err
	}
	item.FileName = fileName
	item.Type = fileType
	err = r.db.Save(item).Error
	return item, err
}

func (r *NovelRepository) FindAllSimple() ([]model.Novel, error) {
	var novels []model.Novel
	err := r.withGraph(r.db.Where("is_deleted = false")).Find(&novels).Error
	return novels, err
}

func (r *NovelRepository) TouchUpdatedAt(id uuid.UUID) error {
	return r.db.Model(&model.Novel{}).Where("id = ?", id).Update("updated_at", time.Now()).Error
}
