package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/vippro67/novel-vip-backend-go/internal/cache"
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
	cache     cache.Cache
}

func NewFavoriteService(favRepo *repository.FavoriteRepository, novelRepo *repository.NovelRepository, cacheClient cache.Cache) FavoriteService {
	return &favoriteService{
		favRepo:   favRepo,
		novelRepo: novelRepo,
		cache:     cacheClient,
	}
}

func (s *favoriteService) GetUserFavorites(userID uuid.UUID, page, size int) (*dto.NovelPageResult, error) {
	cacheKey := fmt.Sprintf("favorites:user:%s:page:%d:size:%d", userID.String(), page, size)
	if s.cache != nil {
		var cached dto.NovelPageResult
		if found, err := s.cache.Get(context.Background(), cacheKey, &cached); err == nil && found {
			return &cached, nil
		}
	}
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
	result := &dto.NovelPageResult{
		Content:       content,
		TotalElements: total,
		TotalPages:    totalPages,
		CurrentPage:   page,
		PageSize:      size,
		HasNext:       page < totalPages-1,
		HasPrevious:   page > 0,
	}
	if s.cache != nil {
		_ = s.cache.Set(context.Background(), cacheKey, result, 10*time.Minute)
	}
	return result, nil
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
	if err := s.favRepo.Save(fav); err != nil {
		return err
	}
	if s.cache != nil {
		_ = s.cache.DeletePattern(context.Background(), fmt.Sprintf("favorites:user:%s:*", userID.String()))
	}
	return nil
}

func (s *favoriteService) RemoveFromFavorites(userID, novelID uuid.UUID) error {
	fav, err := s.favRepo.FindByUserAndNovel(userID, novelID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("favorite not found")
		}
		return err
	}
	if err := s.favRepo.Delete(fav); err != nil {
		return err
	}
	if s.cache != nil {
		_ = s.cache.DeletePattern(context.Background(), fmt.Sprintf("favorites:user:%s:*", userID.String()))
	}
	return nil
}

func (s *favoriteService) IsFavorite(userID, novelID uuid.UUID) bool {
	_, err := s.favRepo.FindByUserAndNovel(userID, novelID)
	return err == nil
}

func (s *favoriteService) GetFavoriteCount(novelID uuid.UUID) int64 {
	return s.favRepo.CountByNovel(novelID)
}
