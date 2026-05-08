package service

import (
	"errors"
	"time"

	"github.com/google/uuid"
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
}

func NewReadingHistoryService(
	readingHistoryRepo *repository.ReadingHistoryRepository,
	novelRepo *repository.NovelRepository,
	chapterRepo *repository.ChapterRepository,
	userRepo *repository.UserRepository,
) *ReadingHistoryService {
	return &ReadingHistoryService{
		readingHistoryRepo: readingHistoryRepo,
		novelRepo:          novelRepo,
		chapterRepo:        chapterRepo,
		userRepo:           userRepo,
	}
}

// ─── Read ─────────────────────────────────────────────────────────────────────

// GetUserReadingHistory gets paginated reading history for the current user
func (s *ReadingHistoryService) GetUserReadingHistory(userID uuid.UUID, page, size int, sortBy, sortDir string) (*dto.ReadingHistoryPageResult, error) {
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

	return &dto.ReadingHistoryPageResult{
		Content:       content,
		TotalElements: total,
		TotalPages:    totalPages,
		CurrentPage:   page,
		PageSize:      size,
		HasNext:       page < totalPages-1,
		HasPrevious:   page > 0,
	}, nil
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
	rh, err := s.readingHistoryRepo.FindLatestByUserAndNovel(userID, novelID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("no reading history found")
		}
		return nil, err
	}

	dto := s.modelToDTO(rh)
	return &dto, nil
}

// ─── Write ────────────────────────────────────────────────────────────────────

// UpdateReadingProgress updates the reading progress for a novel
func (s *ReadingHistoryService) UpdateReadingProgress(userID, novelID uuid.UUID, lastReadChapterIndex int) (*dto.ReadingHistoryDTO, error) {
	// Verify novel and chapter exist
	novel, err := s.novelRepo.FindByID(novelID)
	if err != nil {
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

	// Update progress based on chapter index and total chapters
	if novel.TotalChapters > 0 {
		progress := (float64(lastReadChapterIndex) / float64(novel.TotalChapters)) * 100
		if progress > 100 {
			progress = 100
		}
		rh.Progress = progress
	}

	rh.LastPage = lastReadChapterIndex
	rh.UpdatedAt = time.Now()

	if err := s.readingHistoryRepo.Save(rh); err != nil {
		return nil, err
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

	return s.readingHistoryRepo.Delete(id)
}

// ClearReadingHistory deletes all reading history for the current user
func (s *ReadingHistoryService) ClearReadingHistory(userID uuid.UUID) error {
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
		ID:        rh.ID,
		Progress:  rh.Progress,
		LastPage:  rh.LastPage,
		UserID:    rh.UserID,
		NovelID:   rh.NovelID,
		ChapterID: rh.ChapterID,
		CreatedAt: rh.CreatedAt,
		UpdatedAt: rh.UpdatedAt,
	}

	// Include related novel and chapter if available
	if rh.Novel != nil {
		// Convert model.Novel to dto.NovelDTO (basic fields)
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

	if rh.Chapter != nil {
		// Convert model.Chapter to dto.ChapterDTO (basic fields)
		result.Chapter = &dto.ChapterDTO{
			ID:            rh.Chapter.ID,
			ChapterNumber: rh.Chapter.ChapterNumber,
			Title:         rh.Chapter.Title,
			NovelID:       rh.Chapter.NovelID,
			Price:         rh.Chapter.Price,
			CreatedAt:     rh.Chapter.CreatedAt,
			UpdatedAt:     rh.Chapter.UpdatedAt,
		}
	}

	return result
}
