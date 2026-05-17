package repository

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/vippro67/novel-vip-backend-go/internal/model"
	"gorm.io/gorm"
)

// ─── Comment ──────────────────────────────────────────────────────────────────

type CommentRepository struct{ db *gorm.DB }

func NewCommentRepository(db *gorm.DB) *CommentRepository { return &CommentRepository{db} }

func (r *CommentRepository) FindByID(id uuid.UUID) (*model.Comment, error) {
	var c model.Comment
	err := r.db.Preload("User").Preload("Replies.User").First(&c, "id = ?", id).Error
	return &c, err
}

func (r *CommentRepository) FindByNovel(novelID uuid.UUID, offset, limit int) ([]model.Comment, int64, error) {
	var comments []model.Comment
	var total int64
	base := r.db.Model(&model.Comment{}).Where("novel_id = ? AND is_deleted = false", novelID)
	base.Count(&total)
	err := r.db.Preload("User").
		Where("novel_id = ? AND is_deleted = false", novelID).
		Order("created_at DESC").Offset(offset).Limit(limit).Find(&comments).Error
	return comments, total, err
}

func (r *CommentRepository) FindByChapter(chapterID uuid.UUID, offset, limit int) ([]model.Comment, int64, error) {
	var comments []model.Comment
	var total int64
	base := r.db.Model(&model.Comment{}).Where("chapter_id = ? AND is_deleted = false", chapterID)
	base.Count(&total)
	err := r.db.Preload("User").
		Where("chapter_id = ? AND is_deleted = false", chapterID).
		Order("created_at DESC").Offset(offset).Limit(limit).Find(&comments).Error
	return comments, total, err
}

func (r *CommentRepository) FindByUser(userID uuid.UUID, offset, limit int) ([]model.Comment, int64, error) {
	var comments []model.Comment
	var total int64
	base := r.db.Model(&model.Comment{}).Where("user_id = ? AND is_deleted = false", userID)
	base.Count(&total)
	err := r.db.Preload("User").
		Where("user_id = ? AND is_deleted = false", userID).
		Order("created_at DESC").Offset(offset).Limit(limit).Find(&comments).Error
	return comments, total, err
}

func (r *CommentRepository) FindByParent(parentID uuid.UUID, offset, limit int) ([]model.Comment, int64, error) {
	var comments []model.Comment
	var total int64
	base := r.db.Model(&model.Comment{}).Where("parent_id = ? AND is_deleted = false", parentID)
	base.Count(&total)
	err := r.db.Preload("User").
		Where("parent_id = ? AND is_deleted = false", parentID).
		Order("created_at ASC").Offset(offset).Limit(limit).Find(&comments).Error
	return comments, total, err
}

func (r *CommentRepository) ExistsByID(id uuid.UUID) bool {
	var count int64
	r.db.Model(&model.Comment{}).Where("id = ?", id).Count(&count)
	return count > 0
}

func (r *CommentRepository) Save(c *model.Comment) error   { return r.db.Save(c).Error }
func (r *CommentRepository) Delete(c *model.Comment) error { return r.db.Delete(c).Error }

func (r *CommentRepository) CountCreatedAfter(t time.Time) int64 {
	var count int64
	r.db.Model(&model.Comment{}).Where("created_at > ? AND is_deleted = false", t).Count(&count)
	return count
}

// ─── Rating ───────────────────────────────────────────────────────────────────

type RatingRepository struct{ db *gorm.DB }

func NewRatingRepository(db *gorm.DB) *RatingRepository { return &RatingRepository{db} }

func (r *RatingRepository) FindByUserAndNovel(userID, novelID uuid.UUID) (*model.Rating, error) {
	var rating model.Rating

	err := r.db.Preload("User").Preload("Novel").
		Where("user_id = ? AND novel_id = ?", userID, novelID).
		First(&rating).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}

	return &rating, err
}

func (r *RatingRepository) FindByNovel(novelID uuid.UUID, offset, limit int) ([]model.Rating, int64, error) {
	var ratings []model.Rating
	var total int64
	r.db.Model(&model.Rating{}).Where("novel_id = ?", novelID).Count(&total)
	err := r.db.Preload("User").Where("novel_id = ?", novelID).
		Order("created_at DESC").Offset(offset).Limit(limit).Find(&ratings).Error
	return ratings, total, err
}

func (r *RatingRepository) AvgByNovel(novelID uuid.UUID) float64 {
	var avg float64
	r.db.Model(&model.Rating{}).Where("novel_id = ?", novelID).Select("AVG(score)").Scan(&avg)
	return avg
}

func (r *RatingRepository) Save(rating *model.Rating) error   { return r.db.Save(rating).Error }
func (r *RatingRepository) Delete(rating *model.Rating) error { return r.db.Delete(rating).Error }

func (r *RatingRepository) FindByID(id uuid.UUID) (*model.Rating, error) {
	var rating model.Rating
	err := r.db.Preload("User").First(&rating, "id = ?", id).Error
	return &rating, err
}

func (r *RatingRepository) FindByUser(userID uuid.UUID, offset, limit int) ([]model.Rating, int64, error) {
	var ratings []model.Rating
	var total int64
	r.db.Model(&model.Rating{}).Where("user_id = ?", userID).Count(&total)
	err := r.db.Preload("Novel").Where("user_id = ?", userID).
		Order("created_at DESC").Offset(offset).Limit(limit).Find(&ratings).Error
	return ratings, total, err
}

func (r *RatingRepository) CountByNovel(novelID uuid.UUID) int64 {
	var count int64
	r.db.Model(&model.Rating{}).Where("novel_id = ?", novelID).Count(&count)
	return count
}

func (r *RatingRepository) GetRatingDistribution(novelID uuid.UUID) map[int]int64 {
	type Result struct {
		Score int
		Count int64
	}
	var results []Result
	r.db.Model(&model.Rating{}).Select("score, count(*) as count").Where("novel_id = ?", novelID).Group("score").Scan(&results)

	dist := make(map[int]int64)
	for i := 1; i <= 5; i++ {
		dist[i] = 0
	}
	for _, res := range results {
		dist[res.Score] = res.Count
	}
	return dist
}

func (r *RatingRepository) AvgAll() float64 {
	var avg float64
	r.db.Model(&model.Rating{}).Select("COALESCE(AVG(score), 0)").Scan(&avg)
	return avg
}

// ─── Review ───────────────────────────────────────────────────────────────────

type ReviewRepository struct{ db *gorm.DB }

func NewReviewRepository(db *gorm.DB) *ReviewRepository { return &ReviewRepository{db} }

func (r *ReviewRepository) FindByNovel(novelID uuid.UUID, offset, limit int) ([]model.Review, int64, error) {
	var reviews []model.Review
	var total int64
	r.db.Model(&model.Review{}).Where("novel_id = ?", novelID).Count(&total)
	err := r.db.Preload("User").Where("novel_id = ?", novelID).
		Order("created_at DESC").Offset(offset).Limit(limit).Find(&reviews).Error
	return reviews, total, err
}

func (r *ReviewRepository) FindByID(id uuid.UUID) (*model.Review, error) {
	var review model.Review
	return &review, r.db.Preload("User").First(&review, "id = ?", id).Error
}

func (r *ReviewRepository) Save(rv *model.Review) error   { return r.db.Save(rv).Error }
func (r *ReviewRepository) Delete(rv *model.Review) error { return r.db.Delete(rv).Error }

// ─── Favorite ─────────────────────────────────────────────────────────────────

type FavoriteRepository struct{ db *gorm.DB }

func NewFavoriteRepository(db *gorm.DB) *FavoriteRepository { return &FavoriteRepository{db} }

func (r *FavoriteRepository) FindByUserAndNovel(userID, novelID uuid.UUID) (*model.Favorite, error) {
	var f model.Favorite
	err := r.db.Where("user_id = ? AND novel_id = ?", userID, novelID).First(&f).Error
	return &f, err
}

func (r *FavoriteRepository) FindByUser(userID uuid.UUID, offset, limit int) ([]model.Favorite, int64, error) {
	var favs []model.Favorite
	var total int64
	r.db.Model(&model.Favorite{}).Where("user_id = ?", userID).Count(&total)
	err := r.db.Preload("Novel.CoverImage").Preload("Novel.Categories").
		Where("user_id = ?", userID).Order("created_at DESC").Offset(offset).Limit(limit).Find(&favs).Error
	return favs, total, err
}

func (r *FavoriteRepository) Save(f *model.Favorite) error   { return r.db.Save(f).Error }
func (r *FavoriteRepository) Delete(f *model.Favorite) error { return r.db.Delete(f).Error }

func (r *FavoriteRepository) CountByNovel(novelID uuid.UUID) int64 {
	var count int64
	r.db.Model(&model.Favorite{}).Where("novel_id = ?", novelID).Count(&count)
	return count
}

// ─── Bookmark ─────────────────────────────────────────────────────────────────

type BookmarkRepository struct{ db *gorm.DB }

func NewBookmarkRepository(db *gorm.DB) *BookmarkRepository { return &BookmarkRepository{db} }

func (r *BookmarkRepository) FindByUser(userID uuid.UUID, offset, limit int) ([]model.Bookmark, int64, error) {
	var bms []model.Bookmark
	var total int64
	r.db.Model(&model.Bookmark{}).Where("user_id = ?", userID).Count(&total)
	err := r.db.Preload("Novel.CoverImage").Preload("Chapter").
		Where("user_id = ?", userID).Order("created_at DESC").Offset(offset).Limit(limit).Find(&bms).Error
	return bms, total, err
}

func (r *BookmarkRepository) FindByNovel(novelID uuid.UUID) ([]model.Bookmark, error) {
	var bookmarks []model.Bookmark
	err := r.db.Preload("Novel").Preload("Chapter").Preload("User").
		Where("novel_id = ?", novelID).Order("updated_at DESC").Find(&bookmarks).Error
	return bookmarks, err
}

func (r *BookmarkRepository) FindByUserAndChapter(userID, chapterID uuid.UUID) (*model.Bookmark, error) {
	var bm model.Bookmark
	err := r.db.Preload("Novel").Preload("Chapter").Preload("User").
		Where("user_id = ? AND chapter_id = ?", userID, chapterID).First(&bm).Error
	return &bm, err
}

func (r *BookmarkRepository) FindByID(id uuid.UUID) (*model.Bookmark, error) {
	var bm model.Bookmark
	return &bm, r.db.Preload("Novel").Preload("Chapter").Preload("User").First(&bm, "id = ?", id).Error
}

func (r *BookmarkRepository) Save(bm *model.Bookmark) error   { return r.db.Save(bm).Error }
func (r *BookmarkRepository) Delete(bm *model.Bookmark) error { return r.db.Delete(bm).Error }
func (r *BookmarkRepository) ExistsByID(id uuid.UUID) bool {
	var count int64
	r.db.Model(&model.Bookmark{}).Where("id = ?", id).Count(&count)
	return count > 0
}

// ─── Notification ─────────────────────────────────────────────────────────────

type NotificationRepository struct{ db *gorm.DB }

func NewNotificationRepository(db *gorm.DB) *NotificationRepository {
	return &NotificationRepository{db}
}

func (r *NotificationRepository) FindByUser(userID uuid.UUID, offset, limit int) ([]model.Notification, int64, error) {
	var notifs []model.Notification
	var total int64
	r.db.Model(&model.Notification{}).Where("user_id = ?", userID).Count(&total)
	err := r.db.Where("user_id = ?", userID).Order("created_at DESC").
		Offset(offset).Limit(limit).Find(&notifs).Error
	return notifs, total, err
}

func (r *NotificationRepository) FindByUserSince(userID uuid.UUID, since time.Time, limit int) ([]model.Notification, error) {
	var notifs []model.Notification
	query := r.db.Where("user_id = ?", userID)
	if !since.IsZero() {
		query = query.Where("created_at > ?", since)
	}
	err := query.Order("created_at ASC").Limit(limit).Find(&notifs).Error
	return notifs, err
}

func (r *NotificationRepository) Save(n *model.Notification) error { return r.db.Save(n).Error }

func (r *NotificationRepository) FindByID(id uuid.UUID) (*model.Notification, error) {
	var n model.Notification
	err := r.db.First(&n, "id = ?", id).Error
	return &n, err
}

func (r *NotificationRepository) FindLatestByUser(userID uuid.UUID) (*model.Notification, error) {
	var n model.Notification
	err := r.db.Where("user_id = ?", userID).Order("created_at DESC").First(&n).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &n, err
}

func (r *NotificationRepository) Delete(n *model.Notification) error {
	return r.db.Delete(n).Error
}

func (r *NotificationRepository) DeleteAllByUser(userID uuid.UUID) error {
	return r.db.Where("user_id = ?", userID).Delete(&model.Notification{}).Error
}

func (r *NotificationRepository) MarkAllRead(userID uuid.UUID) error {
	return r.db.Model(&model.Notification{}).Where("user_id = ?", userID).
		Update("read", true).Error
}

func (r *NotificationRepository) CountUnread(userID uuid.UUID) int64 {
	var count int64
	r.db.Model(&model.Notification{}).Where("user_id = ? AND read = false", userID).Count(&count)
	return count
}

// ─── ReaderSettings ───────────────────────────────────────────────────────────

type ReaderSettingsRepository struct{ db *gorm.DB }

func NewReaderSettingsRepository(db *gorm.DB) *ReaderSettingsRepository {
	return &ReaderSettingsRepository{db}
}

func (r *ReaderSettingsRepository) FindByUser(userID uuid.UUID) (*model.ReaderSettings, error) {
	var s model.ReaderSettings
	err := r.db.Where("user_id = ?", userID).First(&s).Error
	return &s, err
}

func (r *ReaderSettingsRepository) Save(s *model.ReaderSettings) error {
	return r.db.Save(s).Error
}

// ─── ReadingHistory ───────────────────────────────────────────────────────────

type ReadingHistoryRepository struct{ db *gorm.DB }

func NewReadingHistoryRepository(db *gorm.DB) *ReadingHistoryRepository {
	return &ReadingHistoryRepository{db}
}

func (r *ReadingHistoryRepository) FindByID(id uuid.UUID) (*model.ReadingHistory, error) {
	var rh model.ReadingHistory
	err := r.db.Preload("Novel").First(&rh, "id = ?", id).Error
	return &rh, err
}

func (r *ReadingHistoryRepository) FindByUserAndNovel(userID, novelID uuid.UUID) (*model.ReadingHistory, error) {
	var rh model.ReadingHistory
	err := r.db.Where("user_id = ? AND novel_id = ?", userID, novelID).First(&rh).Error
	return &rh, err
}

func (r *ReadingHistoryRepository) FindByUser(userID uuid.UUID, offset, limit int) ([]model.ReadingHistory, int64, error) {
	var rhs []model.ReadingHistory
	var total int64
	r.db.Model(&model.ReadingHistory{}).Where("user_id = ?", userID).Count(&total)
	err := r.db.Preload("Novel.CoverImage").
		Where("user_id = ?", userID).Order("updated_at DESC").Offset(offset).Limit(limit).Find(&rhs).Error
	return rhs, total, err
}

// FindByUserID gets all reading history for a user with pagination using sortBy and sortDir
func (r *ReadingHistoryRepository) FindByUserID(userID uuid.UUID, offset, limit int, sortBy, sortDir string) ([]model.ReadingHistory, int64, error) {
	var histories []model.ReadingHistory
	var total int64

	query := r.db.Where("user_id = ?", userID)
	err := query.Model(&model.ReadingHistory{}).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	//orderClause := sortBy + " " + sortDir
	err = query.Preload("Novel").
		//Order(orderClause).
		Offset(offset).
		Limit(limit).
		Find(&histories).Error

	return histories, total, err
}

// FindByNovelID gets reading history for a novel with pagination
func (r *ReadingHistoryRepository) FindByNovelID(novelID uuid.UUID, offset, limit int, sortBy, sortDir string) ([]model.ReadingHistory, int64, error) {
	var histories []model.ReadingHistory
	var total int64

	query := r.db.Where("novel_id = ?", novelID)
	err := query.Model(&model.ReadingHistory{}).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	orderClause := sortBy + " " + sortDir
	err = query.Preload("Novel").
		Order(orderClause).
		Offset(offset).
		Limit(limit).
		Find(&histories).Error

	return histories, total, err
}

// FindLatestByUserAndNovel gets the latest reading history entry for a user's novel
func (r *ReadingHistoryRepository) FindLatestByUserAndNovel(userID, novelID uuid.UUID) (*model.ReadingHistory, error) {
	var rh model.ReadingHistory
	err := r.db.Preload("Novel").
		Where("user_id = ? AND novel_id = ?", userID, novelID).
		Order("updated_at DESC").
		First(&rh).Error
	return &rh, err
}

func (r *ReadingHistoryRepository) Save(rh *model.ReadingHistory) error { return r.db.Save(rh).Error }

// Delete deletes a reading history entry
func (r *ReadingHistoryRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&model.ReadingHistory{}, "id = ?", id).Error
}

// DeleteByUserID deletes all reading history for a user
func (r *ReadingHistoryRepository) DeleteByUserID(userID uuid.UUID) error {
	return r.db.Where("user_id = ?", userID).Delete(&model.ReadingHistory{}).Error
}

// CountUserReadingHistory counts total novels read by a user
func (r *ReadingHistoryRepository) CountUserReadingHistory(userID uuid.UUID) int64 {
	var count int64
	r.db.Model(&model.ReadingHistory{}).Where("user_id = ?", userID).Distinct("novel_id").Count(&count)
	return count
}

// CountChaptersReadByUser counts chapters read by a user
func (r *ReadingHistoryRepository) CountChaptersReadByUser(userID uuid.UUID) int64 {
	var count int64
	r.db.Model(&model.ReadingHistory{}).Where("user_id = ? AND chapter_id IS NOT NULL", userID).Distinct("chapter_id").Count(&count)
	return count
}

// GetReadingStats gets various statistics for a user
func (r *ReadingHistoryRepository) GetReadingStats(userID uuid.UUID) (*model.ReadingHistory, error) {
	var rh model.ReadingHistory
	err := r.db.Where("user_id = ?", userID).
		Order("updated_at DESC").
		First(&rh).Error
	return &rh, err
}

// ─── SystemJob ────────────────────────────────────────────────────────────────

type SystemJobRepository struct{ db *gorm.DB }

func NewSystemJobRepository(db *gorm.DB) *SystemJobRepository { return &SystemJobRepository{db} }

func (r *SystemJobRepository) FindByID(id uuid.UUID) (*model.SystemJob, error) {
	var j model.SystemJob
	return &j, r.db.First(&j, "id = ?", id).Error
}

func (r *SystemJobRepository) Save(j *model.SystemJob) error { return r.db.Save(j).Error }

// ─── FileMetadata ─────────────────────────────────────────────────────────────

type FileMetadataRepository struct{ db *gorm.DB }

func NewFileMetadataRepository(db *gorm.DB) *FileMetadataRepository {
	return &FileMetadataRepository{db}
}

func (r *FileMetadataRepository) FindByID(id uuid.UUID) (*model.FileMetadata, error) {
	var f model.FileMetadata
	return &f, r.db.First(&f, "id = ?", id).Error
}

func (r *FileMetadataRepository) Save(f *model.FileMetadata) error   { return r.db.Save(f).Error }
func (r *FileMetadataRepository) Delete(f *model.FileMetadata) error { return r.db.Delete(f).Error }
