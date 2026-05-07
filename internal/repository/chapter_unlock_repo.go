package repository

import (
	"github.com/google/uuid"
	"github.com/vippro67/novel-vip-backend-go/internal/model"
	"gorm.io/gorm"
)

type ChapterUnlockRepository struct {
	db *gorm.DB
}

func NewChapterUnlockRepository(db *gorm.DB) *ChapterUnlockRepository {
	return &ChapterUnlockRepository{db: db}
}

func (r *ChapterUnlockRepository) ExistsByUserIDAndChapterID(userID, chapterID uuid.UUID) bool {
	var count int64
	r.db.Model(&model.ChapterUnlock{}).Where("user_id = ? AND chapter_id = ?", userID, chapterID).Count(&count)
	return count > 0
}

func (r *ChapterUnlockRepository) Save(unlock *model.ChapterUnlock) error {
	return r.db.Save(unlock).Error
}
