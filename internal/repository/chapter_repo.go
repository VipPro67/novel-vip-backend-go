package repository

import (
	"time"

	"github.com/google/uuid"
	"github.com/vippro67/novel-vip-backend-go/internal/model"
	"gorm.io/gorm"
)

type ChapterRepository struct{ db *gorm.DB }

func NewChapterRepository(db *gorm.DB) *ChapterRepository { return &ChapterRepository{db} }

func (r *ChapterRepository) FindByID(id uuid.UUID) (*model.Chapter, error) {
	var c model.Chapter
	err := r.db.Preload("JsonFile").Preload("AudioFile").First(&c, "id = ?", id).Error
	return &c, err
}

func (r *ChapterRepository) FindByNovelAndSlug(novelID uuid.UUID, slug string) (*model.Chapter, error) {
	var c model.Chapter
	err := r.db.Preload("JsonFile").Preload("AudioFile").
		Where("novel_id = ? AND slug = ?", novelID, slug).First(&c).Error
	return &c, err
}

// find by novel id
func (r *ChapterRepository) FindAllByNovelID(novelID uuid.UUID) ([]model.Chapter, error) {
	var chapters []model.Chapter
	err := r.db.Where("novel_id = ?", novelID).Find(&chapters).Error
	return chapters, err
}

func (r *ChapterRepository) FindByNovelAndNumber(novelID uuid.UUID, num int) (*model.Chapter, error) {
	var c model.Chapter
	err := r.db.Preload("JsonFile").Preload("AudioFile").
		Where("novel_id = ? AND chapter_number = ?", novelID, num).First(&c).Error
	return &c, err
}

func (r *ChapterRepository) FindByNovel(novelID uuid.UUID, offset, limit int, orderBy, dir string) ([]model.Chapter, int64, error) {
	var chapters []model.Chapter
	var total int64
	safeOrder := sanitizeOrder(orderBy, dir)
	base := r.db.Model(&model.Chapter{}).Where("novel_id = ? AND is_deleted = false", novelID)
	base.Count(&total)
	err := r.db.Preload("JsonFile").Preload("AudioFile").
		Where("novel_id = ? AND is_deleted = false", novelID).
		Order(safeOrder).Offset(offset).Limit(limit).Find(&chapters).Error
	return chapters, total, err
}

func (r *ChapterRepository) MaxChapterNumber(novelID uuid.UUID) int {
	var max int
	r.db.Model(&model.Chapter{}).Where("novel_id = ?", novelID).
		Select("COALESCE(MAX(chapter_number), 0)").Scan(&max)
	return max
}

func (r *ChapterRepository) Save(c *model.Chapter) error   { return r.db.Save(c).Error }
func (r *ChapterRepository) Delete(c *model.Chapter) error { return r.db.Delete(c).Error }
func (r *ChapterRepository) CreateBatch(cs []model.Chapter) error {
	return r.db.CreateInBatches(cs, 50).Error
}

func (r *ChapterRepository) Count(novelID uuid.UUID) int64 {
	var n int64
	r.db.Model(&model.Chapter{}).Where("novel_id = ? AND is_deleted = false", novelID).Count(&n)
	return n
}

func (r *ChapterRepository) CountCreatedAfter(t time.Time) int64 {
	var n int64
	r.db.Model(&model.Chapter{}).Where("created_at > ?", t).Count(&n)
	return n
}

func (r *ChapterRepository) TotalCount() int64 {
	var n int64
	r.db.Model(&model.Chapter{}).Count(&n)
	return n
}
