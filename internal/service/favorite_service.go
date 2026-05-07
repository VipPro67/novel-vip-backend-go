package service

import (
	"errors"
	"math"

	"github.com/google/uuid"
	"github.com/vippro67/novel-vip-backend-go/internal/dto"
	"github.com/vippro67/novel-vip-backend-go/internal/model"
	"github.com/vippro67/novel-vip-backend-go/internal/repository"
	"gorm.io/gorm"
)

type FavoriteService interface {
	GetUserFavorites(userID uuid.UUID, page, size int) (*dto.NovelPageResult, error)
	AddToFavorites(userID, novelID uuid.UUID) error
	RemoveFromFavorites(userID, novelID uuid.UUID) error
	IsFavorite(userID, novelID uuid.UUID) bool
	GetFavoriteCount(novelID uuid.UUID) int64
}

type favoriteService struct {
	favRepo   *repository.FavoriteRepository
	novelRepo *repository.NovelRepository
}

func NewFavoriteService(favRepo *repository.FavoriteRepository, novelRepo *repository.NovelRepository) FavoriteService {
	return &favoriteService{
		favRepo:   favRepo,
		novelRepo: novelRepo,
	}
}

func (s *favoriteService) GetUserFavorites(userID uuid.UUID, page, size int) (*dto.NovelPageResult, error) {
	offset := page * size
	favs, total, err := s.favRepo.FindByUser(userID, offset, size)
	if err != nil {
		return nil, err
	}

	var content []dto.NovelDTO
	for _, f := range favs {
		if f.Novel != nil {
			content = append(content, mapNovel(f.Novel))
		}
	}

	totalPages := int(math.Ceil(float64(total) / float64(size)))
	return &dto.NovelPageResult{
		Content:       content,
		TotalElements: total,
		TotalPages:    totalPages,
		CurrentPage:   page,
		PageSize:      size,
		HasNext:       page < totalPages-1,
		HasPrevious:   page > 0,
	}, nil
}

func (s *favoriteService) AddToFavorites(userID, novelID uuid.UUID) error {
	_, err := s.novelRepo.FindByID(novelID)
	if err != nil {
		return errors.New("novel not found")
	}

	existing, err := s.favRepo.FindByUserAndNovel(userID, novelID)
	if existing != nil && err == nil {
		return errors.New("novel already in favorites")
	}

	fav := &model.Favorite{
		UserID:  userID,
		NovelID: novelID,
	}
	return s.favRepo.Save(fav)
}

func (s *favoriteService) RemoveFromFavorites(userID, novelID uuid.UUID) error {
	fav, err := s.favRepo.FindByUserAndNovel(userID, novelID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("favorite not found")
		}
		return err
	}
	return s.favRepo.Delete(fav)
}

func (s *favoriteService) IsFavorite(userID, novelID uuid.UUID) bool {
	_, err := s.favRepo.FindByUserAndNovel(userID, novelID)
	return err == nil
}

func (s *favoriteService) GetFavoriteCount(novelID uuid.UUID) int64 {
	return s.favRepo.CountByNovel(novelID)
}
