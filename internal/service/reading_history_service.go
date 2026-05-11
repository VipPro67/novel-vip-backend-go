package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/vippro67/novel-vip-backend-go/internal/cache"
	"github.com/vippro67/novel-vip-backend-go/internal/dto"
	"github.com/vippro67/novel-vip-backend-go/internal/model"
	"github.com/vippro67/novel-vip-backend-go/internal/repository"
	"gorm.io/gorm"
)

type ReadingHistoryService struct {
	readingHistoryRepo *repository.ReadingHistoryRepository
	novelRepo          *repository.NovelRepository
	chapterRepo        *repository.ChapterRepository
	userRepo           *repository.UserRepository
	cache              cache.Cache
}

func NewReadingHistoryService(
	readingHistoryRepo *repository.ReadingHistoryRepository,
	novelRepo *repository.NovelRepository,
	chapterRepo *repository.ChapterRepository,
	userRepo *repository.UserRepository,
	cacheClient cache.Cache,
) *ReadingHistoryService {
	return &ReadingHistoryService{
		readingHistoryRepo: readingHistoryRepo,
		novelRepo:          novelRepo,
		chapterRepo:        chapterRepo,
		userRepo:           userRepo,
		cache:              cacheClient,
	}
}

// ─── Read ─────────────────────────────────────────────────────────────────────

// GetUserReadingHistory gets paginated reading history for the current user
func (s *ReadingHistoryService) GetUserReadingHistory(userID uuid.UUID, page, size int, sortBy, sortDir string) (*dto.ReadingHistoryPageResult, error) {
	cacheKey := fmt.Sprintf("reading_history:user:%s:page:%d:size:%d:sortBy:%s:sortDir:%s", userID.String(), page, size, sortBy, sortDir)
	if s.cache != nil {
		var cached dto.ReadingHistoryPageResult
		if found, err := s.cache.Get(context.Background(), cacheKey, &cached); err == nil && found {
			return &cached, nil
		}
	}
	offset := page * size
	histories, total, err := s.readingHistoryRepo.FindByUserID(userID, offset, size, sortBy, sortDir)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	content := make([]dto.ReadingHistoryDTO, 0)
	for _, h := range histories {
		content = append(content, s.modelToDTO(&h))
	}

	totalPages := int(total) / size
	if int(total)%size != 0 {
		totalPages++
	}

	result := &dto.ReadingHistoryPageResult{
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

// GetNovelReadingHistory gets reading history for a specific novel
func (s *ReadingHistoryService) GetNovelReadingHistory(userID, novelID uuid.UUID, page, size int, sortBy, sortDir string) (*dto.ReadingHistoryPageResult, error) {
	// Verify novel exists
	_, err := s.novelRepo.FindByID(novelID)
	if err != nil {
		return nil, errors.New("novel not found")
	}

	offset := page * size
	histories, _, err := s.readingHistoryRepo.FindByNovelID(novelID, offset, size, sortBy, sortDir)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	// Filter to only current user's history if needed for privacy
	userHistories := make([]model.ReadingHistory, 0)
	for _, h := range histories {
		if h.UserID == userID {
			userHistories = append(userHistories, h)
		}
	}

	content := make([]dto.ReadingHistoryDTO, 0)
	for _, h := range userHistories {
		content = append(content, s.modelToDTO(&h))
	}

	return &dto.ReadingHistoryPageResult{
		Content:       content,
		TotalElements: int64(len(userHistories)),
		TotalPages:    1,
		CurrentPage:   0,
		PageSize:      size,
		HasNext:       false,
		HasPrevious:   false,
	}, nil
}

// GetLastReadChapter gets the last read chapter for a novel
func (s *ReadingHistoryService) GetLastReadChapter(userID, novelID uuid.UUID) (*dto.ReadingHistoryDTO, error) {
	cacheKey := fmt.Sprintf("reading_history:last_read:user:%s:novel:%s", userID.String(), novelID.String())
	if s.cache != nil {
		var cached dto.ReadingHistoryDTO
		if found, err := s.cache.Get(context.Background(), cacheKey, &cached); err == nil && found {
			return &cached, nil
		}
	}

	rh, err := s.readingHistoryRepo.FindLatestByUserAndNovel(userID, novelID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("no reading history found")
		}
		return nil, err
	}

	dto := s.modelToDTO(rh)
	if s.cache != nil {
		_ = s.cache.Set(context.Background(), cacheKey, dto, 10*time.Minute)
	}
	return &dto, nil
}

// ─── Write ────────────────────────────────────────────────────────────────────

// UpdateReadingProgress updates the reading progress for a novel
func (s *ReadingHistoryService) UpdateReadingProgress(userID, novelID uuid.UUID, lastReadChapterIndex int) (*dto.ReadingHistoryDTO, error) {
	// Verify novel exists
	if _, err := s.novelRepo.FindByID(novelID); err != nil {
		return nil, errors.New("novel not found")
	}

	// Find or create reading history entry
	rh, err := s.readingHistoryRepo.FindByUserAndNovel(userID, novelID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			rh = &model.ReadingHistory{
				Base: model.Base{
					ID: uuid.New(),
				},
				UserID:  userID,
				NovelID: novelID,
			}
		} else {
			return nil, err
		}
	}

	rh.LastReadChapterIndex = lastReadChapterIndex
	rh.LastReadAt = time.Now()

	if err := s.readingHistoryRepo.Save(rh); err != nil {
		return nil, err
	}
	if s.cache != nil {
		_ = s.cache.DeletePattern(context.Background(), fmt.Sprintf("reading_history:user:%s:*", userID.String()))
		_ = s.cache.Delete(context.Background(), fmt.Sprintf("reading_history:last_read:user:%s:novel:%s", userID.String(), novelID.String()))
	}
	dto := s.modelToDTO(rh)
	return &dto, nil
}

// DeleteReadingHistory deletes a reading history entry
func (s *ReadingHistoryService) DeleteReadingHistory(userID, id uuid.UUID) error {
	rh, err := s.readingHistoryRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("reading history not found")
		}
		return err
	}

	// Verify ownership
	if rh.UserID != userID {
		return errors.New("not authorized")
	}
	if s.cache != nil {
		_ = s.cache.DeletePattern(context.Background(), fmt.Sprintf("reading_history:user:%s:*", userID.String()))
		_ = s.cache.Delete(context.Background(), fmt.Sprintf("reading_history:last_read:user:%s:novel:%s", userID.String(), rh.NovelID.String()))
	}

	return s.readingHistoryRepo.Delete(id)
}

// ClearReadingHistory deletes all reading history for the current user
func (s *ReadingHistoryService) ClearReadingHistory(userID uuid.UUID) error {
	if s.cache != nil {
		_ = s.cache.DeletePattern(context.Background(), fmt.Sprintf("reading_history:user:%s:*", userID.String()))
		_ = s.cache.DeletePattern(context.Background(), fmt.Sprintf("reading_history:last_read:user:%s:*", userID.String()))
	}
	return s.readingHistoryRepo.DeleteByUserID(userID)
}

// GetReadingStats gets reading statistics for the user
func (s *ReadingHistoryService) GetReadingStats(userID uuid.UUID) (*dto.ReadingStatsDTO, error) {
	totalNovels := s.readingHistoryRepo.CountUserReadingHistory(userID)
	totalChapters := s.readingHistoryRepo.CountChaptersReadByUser(userID)

	// Get latest reading activity
	rh, err := s.readingHistoryRepo.GetReadingStats(userID)
	var lastReadTime time.Time
	if err == nil && rh != nil {
		lastReadTime = rh.UpdatedAt
	}

	stats := &dto.ReadingStatsDTO{
		TotalNovelsRead:   totalNovels,
		TotalChaptersRead: totalChapters,
		LastReadTime:      lastReadTime,
		AverageProgress:   0,
		MostActiveDay:     "",
		CurrentStreak:     0,
		LongestStreak:     0,
	}

	return stats, nil
}

// ─── Helpers ──────────────────────────────────────────────────────────────────

func (s *ReadingHistoryService) modelToDTO(rh *model.ReadingHistory) dto.ReadingHistoryDTO {
	result := dto.ReadingHistoryDTO{
		ID:                   rh.ID,
		IsActive:             &rh.IsActive,
		IsDeleted:            &rh.IsDeleted,
		CreatedBy:            rh.CreatedBy,
		UpdatedBy:            rh.UpdatedBy,
		CreatedAt:            rh.CreatedAt,
		UpdatedAt:            rh.UpdatedAt,
		UserID:               rh.UserID,
		LastReadChapterIndex: rh.LastReadChapterIndex,
		LastReadAt:           rh.LastReadAt,
	}

	if rh.Novel != nil {
		result.Novel = &dto.NovelDTO{
			ID:            rh.Novel.ID,
			Title:         rh.Novel.Title,
			Slug:          rh.Novel.Slug,
			Description:   rh.Novel.Description,
			Author:        rh.Novel.Author,
			Status:        rh.Novel.Status,
			IsPublic:      rh.Novel.IsPublic,
			TotalChapters: rh.Novel.TotalChapters,
			CreatedAt:     rh.Novel.CreatedAt,
			UpdatedAt:     rh.Novel.UpdatedAt,
		}
	}

	return result
}
