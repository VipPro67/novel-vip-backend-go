package service

import (
	"time"

	"github.com/vippro67/novel-vip-backend-go/internal/dto"
	"github.com/vippro67/novel-vip-backend-go/internal/repository"
)

type AdminDashboardService struct {
	userRepo    *repository.UserRepository
	novelRepo   *repository.NovelRepository
	chapterRepo *repository.ChapterRepository
	ratingRepo  *repository.RatingRepository
	commentRepo *repository.CommentRepository
}

func NewAdminDashboardService(
	userRepo *repository.UserRepository,
	novelRepo *repository.NovelRepository,
	chapterRepo *repository.ChapterRepository,
	ratingRepo *repository.RatingRepository,
	commentRepo *repository.CommentRepository,
) *AdminDashboardService {
	return &AdminDashboardService{
		userRepo:    userRepo,
		novelRepo:   novelRepo,
		chapterRepo: chapterRepo,
		ratingRepo:  ratingRepo,
		commentRepo: commentRepo,
	}
}

func (s *AdminDashboardService) GetStats() dto.DashboardStatsDTO {
	startOfToday := time.Now().Truncate(24 * time.Hour)

	return dto.DashboardStatsDTO{
		TotalUsers:     s.userRepo.Count(),
		TotalNovels:    s.novelRepo.Count(),
		TotalChapters:  s.chapterRepo.TotalCount(),
		TotalViews:     s.novelRepo.TotalViews(),
		NewUsersToday:  s.userRepo.CountCreatedAfter(startOfToday),
		NewNovelsToday: s.novelRepo.CountCreatedAfter(startOfToday),
		PopularNovels:  s.novelRepo.CountByRatingRange(4, 5),
		ChaptersToday:  s.chapterRepo.CountCreatedAfter(startOfToday),
		ViewsGrowth:    0,
		ActiveUsers:    0,
		AvgRating:      s.ratingRepo.AvgAll(),
		CommentsToday:  s.commentRepo.CountCreatedAfter(startOfToday),
		CommentsGrowth: 0,
	}
}
