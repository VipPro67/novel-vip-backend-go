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

type RatingService interface {
	GetNovelRatings(novelID uuid.UUID, page, size int) (*dto.RatingPageResult, error)
	RateNovel(userID, novelID uuid.UUID, req *dto.RatingCreateRequest) (*dto.RatingDTO, error)
	GetUserRating(novelID uuid.UUID, userID uuid.UUID) (*dto.RatingDTO, error)
	DeleteRating(novelID uuid.UUID, userID uuid.UUID) error
	GetRatingStats(novelID uuid.UUID) (*dto.RatingStatsDTO, error)
	GetRatingSummary(novelID uuid.UUID) (*dto.RatingSummaryDTO, error)
	UpdateRating(ratingID uuid.UUID, userID uuid.UUID, req *dto.RatingUpdateRequest) (*dto.RatingDTO, error)
	GetUserRatings(userID uuid.UUID, page, size int) (*dto.RatingPageResult, error)
	GetUserNovelRating(novelID, userID uuid.UUID) (*dto.RatingDTO, error)
	GetRatingDistribution(novelID uuid.UUID) (map[int]int64, error)
}

type ratingService struct {
	ratingRepo *repository.RatingRepository
	novelRepo  *repository.NovelRepository
	userRepo   *repository.UserRepository
	cache      cache.Cache
}

func NewRatingService(ratingRepo *repository.RatingRepository, novelRepo *repository.NovelRepository, userRepo *repository.UserRepository, cacheClient cache.Cache) RatingService {
	return &ratingService{
		ratingRepo: ratingRepo,
		novelRepo:  novelRepo,
		userRepo:   userRepo,
		cache:      cacheClient,
	}
}

func mapUserSummary(u *model.User) *dto.UserSummaryDTO {
	if u == nil {
		return nil
	}
	return &dto.UserSummaryDTO{
		ID:       u.ID,
		Username: u.Username,
		FullName: u.FullName,
		Avatar:   u.Avatar,
	}
}

func mapRating(r *model.Rating) dto.RatingDTO {
	if r == nil {
		return dto.RatingDTO{}
	}
	return dto.RatingDTO{
		ID:         r.ID,
		Score:      r.Score,
		Review:     r.Review,
		UserID:     r.UserID,
		Username:   r.User.Username,
		NovelID:    r.NovelID,
		NovelTitle: r.Novel.Title,
		CreatedAt:  r.CreatedAt,
	}
}

func (s *ratingService) GetNovelRatings(novelID uuid.UUID, page, size int) (*dto.RatingPageResult, error) {
	cacheKey := fmt.Sprintf("ratings:novel:%s:page:%d:size:%d", novelID.String(), page, size)
	if s.cache != nil {
		var cached dto.RatingPageResult
		if found, err := s.cache.Get(context.Background(), cacheKey, &cached); err == nil && found {
			return &cached, nil
		}
	}
	offset := page * size
	ratings, total, err := s.ratingRepo.FindByNovel(novelID, offset, size)
	if err != nil {
		return nil, err
	}

	var content []dto.RatingDTO
	for _, r := range ratings {
		content = append(content, mapRating(&r))
	}

	totalPages := int(math.Ceil(float64(total) / float64(size)))
	result := &dto.RatingPageResult{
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

func (s *ratingService) RateNovel(userID, novelID uuid.UUID, req *dto.RatingCreateRequest) (*dto.RatingDTO, error) {
	_, err := s.novelRepo.FindByID(novelID)
	if err != nil {
		return nil, errors.New("novel not found")
	}

	existing, err := s.ratingRepo.FindByUserAndNovel(userID, novelID)
	if err == nil && existing != nil {
		// Update existing rating instead
		existing.Score = req.Score
		existing.Review = req.Review

		err = s.ratingRepo.Save(existing)
		if err != nil {
			return nil, err
		}
		if s.cache != nil {
			_ = s.cache.DeletePattern(context.Background(), fmt.Sprintf("ratings:novel:%s:*", novelID.String()))
			_ = s.cache.Delete(context.Background(), fmt.Sprintf("ratings:stats:novel:%s", novelID.String()), fmt.Sprintf("ratings:summary:novel:%s", novelID.String()))
		}
		dtoRating := mapRating(existing)
		return &dtoRating, nil
	}

	rating := &model.Rating{
		UserID:  userID,
		NovelID: novelID,
		Score:   req.Score,
		Review:  req.Review,
	}
	err = s.ratingRepo.Save(rating)
	if err != nil {
		return nil, err
	}

	// Fetch to populate user
	savedRating, _ := s.ratingRepo.FindByUserAndNovel(userID, novelID)
	dtoRating := mapRating(savedRating)
	return &dtoRating, nil
}

func (s *ratingService) GetUserRating(novelID uuid.UUID, userID uuid.UUID) (*dto.RatingDTO, error) {
	rating, err := s.ratingRepo.FindByUserAndNovel(userID, novelID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("rating not found")
		}
		return nil, err
	}
	dtoRating := mapRating(rating)
	return &dtoRating, nil
}

func (s *ratingService) DeleteRating(novelID uuid.UUID, userID uuid.UUID) error {
	rating, err := s.ratingRepo.FindByUserAndNovel(userID, novelID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("rating not found")
		}
		return err
	}
	if s.cache != nil {
		_ = s.cache.DeletePattern(context.Background(), fmt.Sprintf("ratings:novel:%s:*", novelID.String()))
		_ = s.cache.Delete(context.Background(), fmt.Sprintf("ratings:stats:novel:%s", novelID.String()), fmt.Sprintf("ratings:summary:novel:%s", novelID.String()))
	}
	return s.ratingRepo.Delete(rating)
}

func (s *ratingService) GetRatingStats(novelID uuid.UUID) (*dto.RatingStatsDTO, error) {
	cacheKey := fmt.Sprintf("ratings:stats:novel:%s", novelID.String())
	if s.cache != nil {
		var cached dto.RatingStatsDTO
		if found, err := s.cache.Get(context.Background(), cacheKey, &cached); err == nil && found {
			return &cached, nil
		}
	}

	_, err := s.novelRepo.FindByID(novelID)
	if err != nil {
		return nil, errors.New("novel not found")
	}

	totalRatings := s.ratingRepo.CountByNovel(novelID)
	avgRating := s.ratingRepo.AvgByNovel(novelID)
	distMap := s.ratingRepo.GetRatingDistribution(novelID)

	distArr := make([]int, 5)
	for i := 1; i <= 5; i++ {
		distArr[i-1] = int(distMap[i])
	}

	result := &dto.RatingStatsDTO{
		AverageRating:      avgRating,
		TotalRatings:       totalRatings,
		RatingDistribution: distArr,
	}
	if s.cache != nil {
		_ = s.cache.Set(context.Background(), cacheKey, result, 10*time.Minute)
	}
	return result, nil
}

func (s *ratingService) GetRatingSummary(novelID uuid.UUID) (*dto.RatingSummaryDTO, error) {
	cacheKey := fmt.Sprintf("ratings:summary:novel:%s", novelID.String())
	if s.cache != nil {
		var cached dto.RatingSummaryDTO
		if found, err := s.cache.Get(context.Background(), cacheKey, &cached); err == nil && found {
			return &cached, nil
		}
	}

	stats, err := s.GetRatingStats(novelID)
	if err != nil {
		return nil, err
	}
	distMap := s.ratingRepo.GetRatingDistribution(novelID)

	// Get latest rating
	var latestRatingDTO *dto.RatingDTO
	latestRatings, _, _ := s.ratingRepo.FindByNovel(novelID, 0, 1)
	if len(latestRatings) > 0 {
		mapped := mapRating(&latestRatings[0])
		latestRatingDTO = &mapped
	}

	return &dto.RatingSummaryDTO{
		AverageRating: stats.AverageRating,
		TotalRatings:  stats.TotalRatings,
		Distribution:  distMap,
		LatestRating:  latestRatingDTO,
		UserRating:    nil, // Filled by handler if user is authenticated
	}, nil
}

func (s *ratingService) UpdateRating(ratingID uuid.UUID, userID uuid.UUID, req *dto.RatingUpdateRequest) (*dto.RatingDTO, error) {
	rating, err := s.ratingRepo.FindByID(ratingID)
	if err != nil {
		return nil, errors.New("rating not found")
	}
	if rating.UserID != userID {
		return nil, errors.New("not authorized")
	}

	rating.Score = req.Score
	rating.Review = req.Review
	err = s.ratingRepo.Save(rating)
	if err != nil {
		return nil, err
	}

	savedRating, _ := s.ratingRepo.FindByID(ratingID)
	dtoRating := mapRating(savedRating)
	return &dtoRating, nil
}

func (s *ratingService) GetUserRatings(userID uuid.UUID, page, size int) (*dto.RatingPageResult, error) {
	offset := page * size
	ratings, total, err := s.ratingRepo.FindByUser(userID, offset, size)
	if err != nil {
		return nil, err
	}

	var content []dto.RatingDTO
	for _, r := range ratings {
		content = append(content, mapRating(&r))
	}

	totalPages := int(math.Ceil(float64(total) / float64(size)))
	return &dto.RatingPageResult{
		Content:       content,
		TotalElements: total,
		TotalPages:    totalPages,
		CurrentPage:   page,
		PageSize:      size,
		HasNext:       page < totalPages-1,
		HasPrevious:   page > 0,
	}, nil
}

func (s *ratingService) GetUserNovelRating(novelID, userID uuid.UUID) (*dto.RatingDTO, error) {
	return s.GetUserRating(novelID, userID)
}

func (s *ratingService) GetRatingDistribution(novelID uuid.UUID) (map[int]int64, error) {
	_, err := s.novelRepo.FindByID(novelID)
	if err != nil {
		return nil, errors.New("novel not found")
	}
	dist := s.ratingRepo.GetRatingDistribution(novelID)
	return dist, nil
}
