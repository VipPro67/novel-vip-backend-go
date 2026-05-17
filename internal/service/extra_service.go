package service

import (
	"sort"

	"github.com/google/uuid"
	"github.com/vippro67/novel-vip-backend-go/internal/dto"
	"github.com/vippro67/novel-vip-backend-go/internal/model"
	"github.com/vippro67/novel-vip-backend-go/internal/repository"
	resp "github.com/vippro67/novel-vip-backend-go/pkg/response"
	"gorm.io/gorm"
)

type RecommendationService struct {
	novelRepo          *repository.NovelRepository
	ratingRepo         *repository.RatingRepository
	readingHistoryRepo *repository.ReadingHistoryRepository
}

type scoredNovel struct {
	novel dto.NovelDTO
	score int
}

func NewRecommendationService(novelRepo *repository.NovelRepository, ratingRepo *repository.RatingRepository, readingHistoryRepo *repository.ReadingHistoryRepository) *RecommendationService {
	return &RecommendationService{novelRepo: novelRepo, ratingRepo: ratingRepo, readingHistoryRepo: readingHistoryRepo}
}

func (s *RecommendationService) GetPopular(page, size int) (*resp.PageResponse[dto.NovelDTO], error) {
	novels, total, err := s.novelRepo.FindMostViewed(page*size, size)
	if err != nil {
		return nil, err
	}
	out := make([]dto.NovelDTO, 0, len(novels))
	for i := range novels {
		out = append(out, mapNovel(&novels[i]))
	}
	return toPage(out, total, page, size), nil
}

func (s *RecommendationService) GetSimilar(novelID uuid.UUID, page, size int) (*resp.PageResponse[dto.NovelDTO], error) {
	target, err := s.novelRepo.FindByID(novelID)
	if err != nil {
		return nil, err
	}
	all, err := s.novelRepo.FindAllSimple()
	if err != nil {
		return nil, err
	}
	scoredItems := make([]scoredNovel, 0, len(all))
	for i := range all {
		item := &all[i]
		if item.ID == novelID {
			continue
		}
		score := overlapCategories(target.Categories, item.Categories)*3 +
			overlapGenres(target.Genres, item.Genres)*4 +
			overlapTags(target.Tags, item.Tags)*2 +
			int(item.Rating)
		if score > 0 {
			scoredItems = append(scoredItems, scoredNovel{novel: mapNovel(item), score: score})
		}
	}
	sort.SliceStable(scoredItems, func(i, j int) bool { return scoredItems[i].score > scoredItems[j].score })
	return pagedNovelScores(scoredItems, page, size), nil
}

func (s *RecommendationService) GetPersonalized(userID uuid.UUID, page, size int) (*resp.PageResponse[dto.NovelDTO], error) {
	all, err := s.novelRepo.FindAllSimple()
	if err != nil {
		return nil, err
	}
	history, _, _ := s.readingHistoryRepo.FindByUser(userID, 0, 200)
	ratings, _, _ := s.ratingRepo.FindByUser(userID, 0, 200)

	readNovelIDs := make(map[uuid.UUID]bool)
	genrePrefs := make(map[uuid.UUID]bool)
	tagPrefs := make(map[uuid.UUID]bool)
	categoryPrefs := make(map[uuid.UUID]bool)

	for i := range history {
		readNovelIDs[history[i].NovelID] = true
		if history[i].Novel != nil {
			for _, g := range history[i].Novel.Genres {
				genrePrefs[g.ID] = true
			}
			for _, t := range history[i].Novel.Tags {
				tagPrefs[t.ID] = true
			}
			for _, c := range history[i].Novel.Categories {
				categoryPrefs[c.ID] = true
			}
		}
	}
	for i := range ratings {
		readNovelIDs[ratings[i].NovelID] = true
		if ratings[i].Novel != nil && ratings[i].Score >= 4 {
			for _, g := range ratings[i].Novel.Genres {
				genrePrefs[g.ID] = true
			}
			for _, t := range ratings[i].Novel.Tags {
				tagPrefs[t.ID] = true
			}
			for _, c := range ratings[i].Novel.Categories {
				categoryPrefs[c.ID] = true
			}
		}
	}

	scoredItems := make([]scoredNovel, 0, len(all))
	for i := range all {
		item := &all[i]
		if readNovelIDs[item.ID] {
			continue
		}
		score := 0
		for _, g := range item.Genres {
			if genrePrefs[g.ID] {
				score += 4
			}
		}
		for _, t := range item.Tags {
			if tagPrefs[t.ID] {
				score += 2
			}
		}
		for _, c := range item.Categories {
			if categoryPrefs[c.ID] {
				score += 3
			}
		}
		score += int(item.Rating) + int(item.TotalViews/1000)
		scoredItems = append(scoredItems, scoredNovel{novel: mapNovel(item), score: score})
	}
	sort.SliceStable(scoredItems, func(i, j int) bool { return scoredItems[i].score > scoredItems[j].score })
	return pagedNovelScores(scoredItems, page, size), nil
}

func overlapCategories(a, b []model.Category) int {
	ids := make(map[uuid.UUID]bool, len(a))
	for _, item := range a {
		ids[item.ID] = true
	}
	count := 0
	for _, item := range b {
		if ids[item.ID] {
			count++
		}
	}
	return count
}

func overlapGenres(a, b []model.Genre) int {
	ids := make(map[uuid.UUID]bool, len(a))
	for _, item := range a {
		ids[item.ID] = true
	}
	count := 0
	for _, item := range b {
		if ids[item.ID] {
			count++
		}
	}
	return count
}

func overlapTags(a, b []model.Tag) int {
	ids := make(map[uuid.UUID]bool, len(a))
	for _, item := range a {
		ids[item.ID] = true
	}
	count := 0
	for _, item := range b {
		if ids[item.ID] {
			count++
		}
	}
	return count
}

func pagedNovelScores(items []scoredNovel, page, size int) *resp.PageResponse[dto.NovelDTO] {
	total := len(items)
	start := page * size
	if start > total {
		start = total
	}
	end := start + size
	if end > total {
		end = total
	}
	out := make([]dto.NovelDTO, 0, end-start)
	for _, item := range items[start:end] {
		out = append(out, item.novel)
	}
	return toPage(out, int64(total), page, size)
}

type GamificationService struct {
	db       *gorm.DB
	userRepo *repository.UserRepository
}

func NewGamificationService(db *gorm.DB, userRepo *repository.UserRepository) *GamificationService {
	return &GamificationService{db: db, userRepo: userRepo}
}

func (s *GamificationService) GetProfile(userID uuid.UUID) (*dto.GamificationProfileDTO, error) {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, err
	}
	out := &dto.GamificationProfileDTO{
		Points:               user.CultivationPoints,
		RankName:             "Phàm Nhân",
		RankLevel:            0,
		RankStyle:            "",
		NextRankPoints:       user.CultivationPoints,
		Achievements:         []dto.AchievementDTO{},
		EquippedAchievements: []dto.AchievementDTO{},
	}
	if user.CurrentRank != nil {
		out.RankName = user.CurrentRank.Name
		out.RankLevel = user.CurrentRank.RankLevel
		out.RankStyle = user.CurrentRank.StyleEffect
	}
	var nextRank model.CultivationRank
	if err := s.db.Where("required_points > ?", user.CultivationPoints).Order("required_points ASC").First(&nextRank).Error; err == nil {
		out.NextRankPoints = nextRank.RequiredPoints
	}
	var userAchievements []model.UserAchievement
	_ = s.db.Preload("Achievement").Where("user_id = ?", userID).Find(&userAchievements).Error
	for _, item := range userAchievements {
		achievement := dto.AchievementDTO{
			Code:        item.Achievement.Code,
			Name:        item.Achievement.Name,
			Description: item.Achievement.Description,
			IconURL:     item.Achievement.IconURL,
			IsEquipped:  item.IsEquipped,
		}
		out.Achievements = append(out.Achievements, achievement)
		if item.IsEquipped {
			out.EquippedAchievements = append(out.EquippedAchievements, achievement)
		}
	}
	return out, nil
}

func (s *GamificationService) AddPoints(userID uuid.UUID, points int) error {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return err
	}
	user.CultivationPoints += int64(points)
	var rank model.CultivationRank
	if err := s.db.Where("required_points <= ?", user.CultivationPoints).Order("required_points DESC").First(&rank).Error; err == nil {
		user.CurrentRank = &rank
		user.RankID = &rank.ID
	}
	return s.userRepo.Save(user)
}
