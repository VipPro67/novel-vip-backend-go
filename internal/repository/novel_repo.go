package repository

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/vippro67/novel-vip-backend-go/internal/model"
	"gorm.io/gorm"
)

type NovelRepository struct{ db *gorm.DB }

func NewNovelRepository(db *gorm.DB) *NovelRepository {
	return &NovelRepository{db}
}

func (r *NovelRepository) withGraph(q *gorm.DB) *gorm.DB {
	return q.
		Preload("CoverImage").
		Preload("Owner").
		Preload("Categories").
		Preload("Genres").
		Preload("Tags")
}

func (r *NovelRepository) FindByID(id uuid.UUID) (*model.Novel, error) {
	var n model.Novel
	err := r.withGraph(r.db).First(&n, "id = ?", id).Error
	return &n, err
}

func (r *NovelRepository) FindBySlug(slug string) (*model.Novel, error) {
	var n model.Novel
	err := r.withGraph(r.db).Where("slug = ?", slug).First(&n).Error
	return &n, err
}

func (r *NovelRepository) FindAll(offset, limit int, orderBy, dir string) ([]model.Novel, int64, error) {
	var novels []model.Novel
	var total int64

	safeOrder := sanitizeOrder(orderBy, dir)

	r.db.Model(&model.Novel{}).Where("is_deleted = false").Count(&total)

	err := r.withGraph(r.db).
		Where("is_deleted = false").
		Order(safeOrder).
		Offset(offset).Limit(limit).
		Find(&novels).Error

	return novels, total, err
}

func (r *NovelRepository) FindByCategory(categoryID uuid.UUID, offset, limit int, orderBy, dir string) ([]model.Novel, int64, error) {
	var novels []model.Novel
	var total int64

	safeOrder := sanitizeOrder(orderBy, dir)

	base := r.db.Model(&model.Novel{}).
		Joins("JOIN novel_categories nc ON nc.novel_id = novels.id").
		Where("nc.category_id = ? AND novels.is_deleted = false", categoryID)

	base.Count(&total)
	err := r.withGraph(base).Order(safeOrder).Offset(offset).Limit(limit).Find(&novels).Error
	return novels, total, err
}

func (r *NovelRepository) FindByGenre(genreID uuid.UUID, offset, limit int, orderBy, dir string) ([]model.Novel, int64, error) {
	var novels []model.Novel
	var total int64
	safeOrder := sanitizeOrder(orderBy, dir)

	base := r.db.Model(&model.Novel{}).
		Joins("JOIN novel_genres ng ON ng.novel_id = novels.id").
		Where("ng.genre_id = ? AND novels.is_deleted = false", genreID)

	base.Count(&total)
	err := r.withGraph(base).Order(safeOrder).Offset(offset).Limit(limit).Find(&novels).Error
	return novels, total, err
}

func (r *NovelRepository) FindByTag(tagID uuid.UUID, offset, limit int, orderBy, dir string) ([]model.Novel, int64, error) {
	var novels []model.Novel
	var total int64
	safeOrder := sanitizeOrder(orderBy, dir)

	base := r.db.Model(&model.Novel{}).
		Joins("JOIN novel_tags nt ON nt.novel_id = novels.id").
		Where("nt.tag_id = ? AND novels.is_deleted = false", tagID)

	base.Count(&total)
	err := r.withGraph(base).Order(safeOrder).Offset(offset).Limit(limit).Find(&novels).Error
	return novels, total, err
}

func (r *NovelRepository) FindByStatus(status string, offset, limit int, orderBy, dir string) ([]model.Novel, int64, error) {
	var novels []model.Novel
	var total int64
	safeOrder := sanitizeOrder(orderBy, dir)

	base := r.db.Model(&model.Novel{}).Where("status = ? AND is_deleted = false", status)
	base.Count(&total)
	err := r.withGraph(base).Order(safeOrder).Offset(offset).Limit(limit).Find(&novels).Error
	return novels, total, err
}

// Search performs a PostgreSQL full-text / ILIKE search with optional filters.
func (r *NovelRepository) Search(keyword, title, author string, categoryID, genreID, tagID *uuid.UUID, offset, limit int, orderBy, dir string) ([]model.Novel, int64, error) {
	var novels []model.Novel
	var total int64
	safeOrder := sanitizeOrder(orderBy, dir)

	q := r.db.Model(&model.Novel{}).Where("novels.is_deleted = false")

	if keyword != "" {
		q = q.Where("novels.title_normalized ILIKE ? OR novels.author ILIKE ?",
			"%"+keyword+"%", "%"+keyword+"%")
	}
	if title != "" {
		q = q.Where("novels.title_normalized ILIKE ?", "%"+title+"%")
	}
	if author != "" {
		q = q.Where("novels.author ILIKE ?", "%"+author+"%")
	}
	if categoryID != nil {
		q = q.Joins("JOIN novel_categories nc2 ON nc2.novel_id = novels.id").
			Where("nc2.category_id = ?", *categoryID)
	}
	if genreID != nil {
		q = q.Joins("JOIN novel_genres ng2 ON ng2.novel_id = novels.id").
			Where("ng2.genre_id = ?", *genreID)
	}
	if tagID != nil {
		q = q.Joins("JOIN novel_tags nt2 ON nt2.novel_id = novels.id").
			Where("nt2.tag_id = ?", *tagID)
	}

	q.Count(&total)
	err := r.withGraph(q).Order("novels." + safeOrder).Offset(offset).Limit(limit).Find(&novels).Error
	return novels, total, err
}

func (r *NovelRepository) FindTopRated(offset, limit int) ([]model.Novel, int64, error) {
	var novels []model.Novel
	var total int64
	base := r.db.Model(&model.Novel{}).Where("rating >= 4 AND is_deleted = false")
	base.Count(&total)
	err := r.withGraph(base).Order("rating DESC, total_views DESC").Offset(offset).Limit(limit).Find(&novels).Error
	return novels, total, err
}

func (r *NovelRepository) FindMostViewed(offset, limit int) ([]model.Novel, int64, error) {
	var novels []model.Novel
	var total int64
	base := r.db.Model(&model.Novel{}).Where("is_deleted = false")
	base.Count(&total)
	err := r.withGraph(base).Order("total_views DESC").Offset(offset).Limit(limit).Find(&novels).Error
	return novels, total, err
}

func (r *NovelRepository) FindLatestUpdated(offset, limit int) ([]model.Novel, int64, error) {
	var novels []model.Novel
	var total int64
	base := r.db.Model(&model.Novel{}).Where("is_deleted = false")
	base.Count(&total)
	err := r.withGraph(base).Order("updated_at DESC").Offset(offset).Limit(limit).Find(&novels).Error
	return novels, total, err
}

func (r *NovelRepository) FindHot(minRating int, offset, limit int) ([]model.Novel, int64, error) {
	var novels []model.Novel
	var total int64
	base := r.db.Model(&model.Novel{}).Where("rating >= ? AND is_deleted = false", minRating)
	base.Count(&total)
	err := r.withGraph(base).Order("monthly_views DESC").Offset(offset).Limit(limit).Find(&novels).Error
	return novels, total, err
}

func (r *NovelRepository) Suggest(keyword string, limit int) ([]model.Novel, error) {
	var novels []model.Novel
	err := r.db.Select("id, title, slug, author, cover_image_id").
		Where("title_normalized ILIKE ? AND is_deleted = false", "%"+keyword+"%").
		Limit(limit).Find(&novels).Error
	return novels, err
}

func (r *NovelRepository) Save(n *model.Novel) error {
	return r.db.Save(n).Error
}

func (r *NovelRepository) Delete(n *model.Novel) error {
	return r.db.Delete(n).Error
}

func (r *NovelRepository) Count() int64 {
	var c int64
	r.db.Model(&model.Novel{}).Where("is_deleted = false").Count(&c)
	return c
}

func (r *NovelRepository) CountByRatingRange(min, max int) int64 {
	var c int64
	r.db.Model(&model.Novel{}).Where("rating BETWEEN ? AND ? AND is_deleted = false", min, max).Count(&c)
	return c
}

func (r *NovelRepository) CountCreatedAfter(t time.Time) int64 {
	var c int64
	r.db.Model(&model.Novel{}).Where("created_at > ? AND is_deleted = false", t).Count(&c)
	return c
}

func (r *NovelRepository) CountUpdatedAfter(t time.Time) int64 {
	var c int64
	r.db.Model(&model.Novel{}).Where("updated_at > ? AND is_deleted = false", t).Count(&c)
	return c
}

func (r *NovelRepository) TotalViews() int64 {
	var total int64
	r.db.Model(&model.Novel{}).Where("is_deleted = false").Select("COALESCE(SUM(total_views), 0)").Scan(&total)
	return total
}

func (r *NovelRepository) UpdateChapterCount(novelID uuid.UUID, count int64) error {
	return r.db.Model(&model.Novel{}).Where("id = ?", novelID).
		Update("total_chapters", count).Error
}

func (r *NovelRepository) FindByOwner(ownerID uuid.UUID, offset, limit int) ([]model.Novel, int64, error) {
	var novels []model.Novel
	var total int64
	base := r.db.Model(&model.Novel{}).Where("owner_id = ? AND is_deleted = false", ownerID)
	base.Count(&total)
	err := r.withGraph(base).Order("updated_at DESC").Offset(offset).Limit(limit).Find(&novels).Error
	return novels, total, err
}

// ─── helpers ──────────────────────────────────────────────────────────────────

var allowedOrderFields = map[string]bool{
	"updated_at": true, "created_at": true, "rating": true,
	"total_views": true, "monthly_views": true, "title": true,
	"chapter_number": true,
}

var orderFieldMap = map[string]string{
	"chapterNumber": "chapter_number",
	"createdAt":     "created_at",
	"updatedAt":     "updated_at",
	"totalViews":    "total_views",
	"monthlyViews":  "monthly_views",
}

func sanitizeOrder(field, dir string) string {
	if mapped, ok := orderFieldMap[field]; ok {
		field = mapped
	}

	if !allowedOrderFields[field] {
		field = "updated_at"
	}
	dir = strings.ToUpper(dir)
	if dir != "ASC" && dir != "DESC" {
		dir = "DESC"
	}
	return field + " " + dir
}
