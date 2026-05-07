package repository

import (
	"github.com/google/uuid"
	"github.com/vippro67/novel-vip-backend-go/internal/model"
	"gorm.io/gorm"
)

type RefreshTokenRepository struct{ db *gorm.DB }

func NewRefreshTokenRepository(db *gorm.DB) *RefreshTokenRepository {
	return &RefreshTokenRepository{db}
}

func (r *RefreshTokenRepository) FindByToken(token string) (*model.RefreshToken, error) {
	var rt model.RefreshToken
	err := r.db.Preload("User.Roles").Where("token = ?", token).First(&rt).Error
	return &rt, err
}

func (r *RefreshTokenRepository) DeleteByUserID(userID uuid.UUID) error {
	return r.db.Where("user_id = ?", userID).Delete(&model.RefreshToken{}).Error
}

func (r *RefreshTokenRepository) Save(rt *model.RefreshToken) error {
	return r.db.Save(rt).Error
}

func (r *RefreshTokenRepository) Delete(rt *model.RefreshToken) error {
	return r.db.Delete(rt).Error
}
