package repository

import (
	"github.com/google/uuid"
	"github.com/vippro67/novel-vip-backend-go/internal/model"
	"gorm.io/gorm"
)

// ─── Category ─────────────────────────────────────────────────────────────────

type CategoryRepository struct{ db *gorm.DB }

func NewCategoryRepository(db *gorm.DB) *CategoryRepository { return &CategoryRepository{db} }

func (r *CategoryRepository) FindAll() ([]model.Category, error) {
	var cats []model.Category
	return cats, r.db.Find(&cats).Error
}
func (r *CategoryRepository) FindByID(id uuid.UUID) (*model.Category, error) {
	var c model.Category
	return &c, r.db.First(&c, "id = ?", id).Error
}
func (r *CategoryRepository) FindByNameIgnoreCase(name string) (*model.Category, error) {
	var c model.Category
	return &c, r.db.Where("LOWER(name) = LOWER(?)", name).First(&c).Error
}
func (r *CategoryRepository) Save(c *model.Category) error { return r.db.Save(c).Error }
func (r *CategoryRepository) Delete(c *model.Category) error { return r.db.Delete(c).Error }

// ─── Genre ────────────────────────────────────────────────────────────────────

type GenreRepository struct{ db *gorm.DB }

func NewGenreRepository(db *gorm.DB) *GenreRepository { return &GenreRepository{db} }

func (r *GenreRepository) FindAll() ([]model.Genre, error) {
	var gs []model.Genre
	return gs, r.db.Find(&gs).Error
}
func (r *GenreRepository) FindByID(id uuid.UUID) (*model.Genre, error) {
	var g model.Genre
	return &g, r.db.First(&g, "id = ?", id).Error
}
func (r *GenreRepository) FindByNameIgnoreCase(name string) (*model.Genre, error) {
	var g model.Genre
	return &g, r.db.Where("LOWER(name) = LOWER(?)", name).First(&g).Error
}
func (r *GenreRepository) Save(g *model.Genre) error { return r.db.Save(g).Error }
func (r *GenreRepository) Delete(g *model.Genre) error { return r.db.Delete(g).Error }

// ─── Tag ──────────────────────────────────────────────────────────────────────

type TagRepository struct{ db *gorm.DB }

func NewTagRepository(db *gorm.DB) *TagRepository { return &TagRepository{db} }

func (r *TagRepository) FindAll() ([]model.Tag, error) {
	var ts []model.Tag
	return ts, r.db.Find(&ts).Error
}
func (r *TagRepository) FindByID(id uuid.UUID) (*model.Tag, error) {
	var t model.Tag
	return &t, r.db.First(&t, "id = ?", id).Error
}
func (r *TagRepository) FindByNameIgnoreCase(name string) (*model.Tag, error) {
	var t model.Tag
	return &t, r.db.Where("LOWER(name) = LOWER(?)", name).First(&t).Error
}
func (r *TagRepository) Save(t *model.Tag) error { return r.db.Save(t).Error }
func (r *TagRepository) Delete(t *model.Tag) error { return r.db.Delete(t).Error }
