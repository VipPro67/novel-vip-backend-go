package service

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/vippro67/novel-vip-backend-go/internal/cache"
	"github.com/vippro67/novel-vip-backend-go/internal/dto"
	"github.com/vippro67/novel-vip-backend-go/internal/model"
	"github.com/vippro67/novel-vip-backend-go/internal/repository"
	"github.com/vippro67/novel-vip-backend-go/internal/storage"
	"github.com/vippro67/novel-vip-backend-go/internal/util"
)

type NovelService struct {
	novelRepo    *repository.NovelRepository
	categoryRepo *repository.CategoryRepository
	genreRepo    *repository.GenreRepository
	tagRepo      *repository.TagRepository
	chapterRepo  *repository.ChapterRepository
	fileRepo     *repository.FileMetadataRepository
	storage      storage.Provider
	cache        cache.Cache
}

func NewNovelService(
	novelRepo *repository.NovelRepository,
	categoryRepo *repository.CategoryRepository,
	genreRepo *repository.GenreRepository,
	tagRepo *repository.TagRepository,
	chapterRepo *repository.ChapterRepository,
	fileRepo *repository.FileMetadataRepository,
	store storage.Provider,
	cacheClient cache.Cache,
) *NovelService {
	return &NovelService{
		novelRepo:    novelRepo,
		categoryRepo: categoryRepo,
		genreRepo:    genreRepo,
		tagRepo:      tagRepo,
		chapterRepo:  chapterRepo,
		fileRepo:     fileRepo,
		storage:      store,
		cache:        cacheClient,
	}
}

// ─── Read ─────────────────────────────────────────────────────────────────────

func (s *NovelService) GetByID(id uuid.UUID) (*dto.NovelDTO, error) {
	key := fmt.Sprintf("novel:id:%s", id.String())
	if s.cache != nil {
		var cached dto.NovelDTO
		ok, err := s.cache.Get(context.Background(), key, &cached)
		if err == nil && ok {
			return &cached, nil
		}
	}

	n, err := s.novelRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	d := mapNovel(n)
	if s.cache != nil {
		_ = s.cache.Set(context.Background(), key, d, 10*time.Minute)
	}
	return &d, nil
}

func (s *NovelService) GetBySlug(slug string) (*dto.NovelDTO, error) {
	key := fmt.Sprintf("novel:slug:%s", slug)
	if s.cache != nil {
		var cached dto.NovelDTO
		ok, err := s.cache.Get(context.Background(), key, &cached)
		if err == nil && ok {
			return &cached, nil
		}
	}

	n, err := s.novelRepo.FindBySlug(slug)
	if err != nil {
		return nil, err
	}
	d := mapNovel(n)
	if s.cache != nil {
		_ = s.cache.Set(context.Background(), key, d, 10*time.Minute)
	}
	return &d, nil
}

func (s *NovelService) GetAll(page, size int, orderBy, dir string) (*dto.NovelPageResult, error) {
	novels, total, err := s.novelRepo.FindAll(page*size, size, orderBy, dir)
	if err != nil {
		return nil, err
	}
	return toPageResult(novels, total, page, size), nil
}

func (s *NovelService) GetByCategory(categoryID uuid.UUID, page, size int, orderBy, dir string) (*dto.NovelPageResult, error) {
	novels, total, err := s.novelRepo.FindByCategory(categoryID, page*size, size, orderBy, dir)
	if err != nil {
		return nil, err
	}
	return toPageResult(novels, total, page, size), nil
}

func (s *NovelService) GetByGenre(genreID uuid.UUID, page, size int, orderBy, dir string) (*dto.NovelPageResult, error) {
	novels, total, err := s.novelRepo.FindByGenre(genreID, page*size, size, orderBy, dir)
	if err != nil {
		return nil, err
	}
	return toPageResult(novels, total, page, size), nil
}

func (s *NovelService) GetByTag(tagID uuid.UUID, page, size int, orderBy, dir string) (*dto.NovelPageResult, error) {
	novels, total, err := s.novelRepo.FindByTag(tagID, page*size, size, orderBy, dir)
	if err != nil {
		return nil, err
	}
	return toPageResult(novels, total, page, size), nil
}

func (s *NovelService) GetByStatus(status string, page, size int, orderBy, dir string) (*dto.NovelPageResult, error) {
	novels, total, err := s.novelRepo.FindByStatus(status, page*size, size, orderBy, dir)
	if err != nil {
		return nil, err
	}
	return toPageResult(novels, total, page, size), nil
}

func (s *NovelService) Search(req dto.NovelSearchRequest, page, size int, orderBy, dir string) (*dto.NovelPageResult, error) {
	kw := util.NormalizeText(req.Keyword)
	title := util.NormalizeText(req.Title)
	author := strings.ToLower(req.Author)
	novels, total, err := s.novelRepo.Search(kw, title, author, req.Category, req.Genre, req.Tag, page*size, size, orderBy, dir)
	if err != nil {
		return nil, err
	}
	return toPageResult(novels, total, page, size), nil
}

func (s *NovelService) GetTopRated(page, size int) (*dto.NovelPageResult, error) {
	key := fmt.Sprintf("novel:top_rated:%d:%d", page, size)
	if s.cache != nil {
		var cached dto.NovelPageResult
		ok, err := s.cache.Get(context.Background(), key, &cached)
		if err == nil && ok {
			return &cached, nil
		}
	}

	novels, total, err := s.novelRepo.FindTopRated(page*size, size)
	if err != nil {
		return nil, err
	}
	result := toPageResult(novels, total, page, size)
	if s.cache != nil {
		_ = s.cache.Set(context.Background(), key, result, 10*time.Minute)
	}
	return result, nil
}

func (s *NovelService) GetMostViewed(page, size int) (*dto.NovelPageResult, error) {
	key := fmt.Sprintf("novel:most_viewed:%d:%d", page, size)
	if s.cache != nil {
		var cached dto.NovelPageResult
		ok, err := s.cache.Get(context.Background(), key, &cached)
		if err == nil && ok {
			return &cached, nil
		}
	}
	novels, total, err := s.novelRepo.FindMostViewed(page*size, size)
	if err != nil {
		return nil, err
	}
	result := toPageResult(novels, total, page, size)
	if s.cache != nil {
		_ = s.cache.Set(context.Background(), key, result, 10*time.Minute)
	}
	return result, nil
}

func (s *NovelService) GetLatestUpdated(page, size int) (*dto.NovelPageResult, error) {
	key := fmt.Sprintf("novel:latest_updated:%d:%d", page, size)
	if s.cache != nil {
		var cached dto.NovelPageResult
		ok, err := s.cache.Get(context.Background(), key, &cached)
		if err == nil && ok {
			return &cached, nil
		}
	}
	novels, total, err := s.novelRepo.FindLatestUpdated(page*size, size)
	if err != nil {
		return nil, err
	}
	result := toPageResult(novels, total, page, size)
	if s.cache != nil {
		_ = s.cache.Set(context.Background(), key, result, 10*time.Minute)
	}
	return result, nil
}

func (s *NovelService) GetHot(page, size int) (*dto.NovelPageResult, error) {
	key := fmt.Sprintf("novel:hot:%d:%d", page, size)
	if s.cache != nil {
		var cached dto.NovelPageResult
		ok, err := s.cache.Get(context.Background(), key, &cached)
		if err == nil && ok {
			return &cached, nil
		}
	}
	novels, total, err := s.novelRepo.FindHot(4, page*size, size)
	if err != nil {
		return nil, err
	}
	result := toPageResult(novels, total, page, size)
	if s.cache != nil {
		_ = s.cache.Set(context.Background(), key, result, 10*time.Minute)
	}
	return result, nil
}

func (s *NovelService) Suggest(keyword string, limit int) ([]dto.SearchSuggestion, error) {
	kw := util.NormalizeText(keyword)
	novels, err := s.novelRepo.Suggest(kw, limit)
	if err != nil {
		return nil, err
	}
	result := make([]dto.SearchSuggestion, 0, len(novels))
	for _, n := range novels {
		sug := dto.SearchSuggestion{ID: n.ID, Title: n.Title, Slug: n.Slug, Author: n.Author}
		if n.CoverImage != nil {
			sug.CoverURL = n.CoverImage.FileURL
		}
		result = append(result, sug)
	}
	return result, nil
}

// ─── Stats ────────────────────────────────────────────────────────────────────

func (s *NovelService) GetHotStats() dto.NovelStatsDTO {
	return dto.NovelStatsDTO{
		MostViewedWeek:   1200000,
		RisingStars:      45,
		PopularAvgRating: 4.8,
		HotStreakDays:    7,
	}
}

func (s *NovelService) GetViewStats(id uuid.UUID) (map[string]int64, error) {
	novel, err := s.novelRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	return map[string]int64{
		"total":   novel.TotalViews,
		"monthly": novel.MonthlyViews,
		"daily":   novel.DailyViews,
	}, nil
}

func (s *NovelService) ReindexAll() (int, error) {
	novels, err := s.novelRepo.FindAllSimple()
	if err != nil {
		return 0, err
	}
	totalChapters := 0
	for i := range novels {
		chapters, err := s.chapterRepo.FindAllByNovelID(novels[i].ID)
		if err != nil {
			return totalChapters, err
		}
		sort.SliceStable(chapters, func(a, b int) bool {
			if chapters[a].ChapterNumber == chapters[b].ChapterNumber {
				return chapters[a].CreatedAt.Before(chapters[b].CreatedAt)
			}
			return chapters[a].ChapterNumber < chapters[b].ChapterNumber
		})
		for idx := range chapters {
			expected := idx + 1
			if chapters[idx].ChapterNumber != expected {
				chapters[idx].ChapterNumber = expected
				if err := s.chapterRepo.Save(&chapters[idx]); err != nil {
					return totalChapters, err
				}
			}
			totalChapters++
		}
		if err := s.novelRepo.UpdateChapterCount(novels[i].ID, int64(len(chapters))); err != nil {
			return totalChapters, err
		}
	}
	return totalChapters, nil
}

func (s *NovelService) GetTopRatedStats() dto.NovelStatsDTO {
	fiveStar := s.novelRepo.CountByRatingRange(5, 5)
	fourPlus := s.novelRepo.CountByRatingRange(4, 5)
	return dto.NovelStatsDTO{
		FiveStarNovels:     fiveStar,
		FourPlusStarNovels: fourPlus,
		HallOfFame:         fiveStar,
		HighlyRatedAvg:     4.7,
	}
}

func (s *NovelService) GetLatestUpdatesStats() dto.NovelStatsDTO {
	now := time.Now()
	updatedToday := s.novelRepo.CountUpdatedAfter(now.Add(-24 * time.Hour))
	updatedWeek := s.novelRepo.CountUpdatedAfter(now.Add(-7 * 24 * time.Hour))
	freshChapters := s.chapterRepo.CountCreatedAfter(now.Add(-24 * time.Hour))
	return dto.NovelStatsDTO{
		UpdatedToday:    updatedToday,
		UpdatedThisWeek: updatedWeek,
		RegularUpdates:  1200,
		FreshChapters:   freshChapters,
	}
}

// ─── Write ────────────────────────────────────────────────────────────────────

func (s *NovelService) Create(req dto.NovelCreateRequest, ownerID uuid.UUID) (*dto.NovelDTO, error) {
	novel := &model.Novel{
		Title:           req.Title,
		TitleNormalized: util.NormalizeText(req.Title),
		Slug:            req.Slug,
		Description:     req.Description,
		Author:          req.Author,
		Status:          req.Status,
		IsPublic:        req.IsPublic,
		OwnerID:         &ownerID,
		Rating:          0,
		TotalChapters:   0,
	}

	s.attachCategories(novel, req.Categories)
	s.attachGenres(novel, req.Genres)
	s.attachTags(novel, req.Tags)

	if err := s.novelRepo.Save(novel); err != nil {
		return nil, err
	}
	full, _ := s.novelRepo.FindByID(novel.ID)
	d := mapNovel(full)
	if s.cache != nil {
		_ = s.cache.Set(context.Background(), fmt.Sprintf("novel:id:%s", d.ID.String()), d, 10*time.Minute)
		_ = s.cache.Set(context.Background(), fmt.Sprintf("novel:slug:%s", d.Slug), d, 10*time.Minute)
	}
	return &d, nil
}

func (s *NovelService) Update(id uuid.UUID, req dto.NovelCreateRequest) (*dto.NovelDTO, error) {
	novel, err := s.novelRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	oldSlug := novel.Slug
	novel.Title = req.Title
	novel.TitleNormalized = util.NormalizeText(req.Title)
	novel.Description = req.Description
	novel.Author = req.Author
	novel.Status = req.Status
	novel.IsPublic = req.IsPublic

	novel.Categories = nil
	novel.Genres = nil
	novel.Tags = nil
	s.attachCategories(novel, req.Categories)
	s.attachGenres(novel, req.Genres)
	s.attachTags(novel, req.Tags)

	if err := s.novelRepo.Save(novel); err != nil {
		return nil, err
	}
	if s.cache != nil {
		_ = s.cache.Delete(context.Background(), fmt.Sprintf("novel:id:%s", id.String()), fmt.Sprintf("novel:slug:%s", oldSlug))
		_ = s.cache.Set(context.Background(), fmt.Sprintf("novel:id:%s", id.String()), mapNovel(novel), 10*time.Minute)
		_ = s.cache.Set(context.Background(), fmt.Sprintf("novel:slug:%s", novel.Slug), mapNovel(novel), 10*time.Minute)
	}
	full, _ := s.novelRepo.FindByID(id)
	d := mapNovel(full)
	return &d, nil
}

func (s *NovelService) UpdateCover(id uuid.UUID, imageData []byte, fileName, contentType string) (*dto.NovelDTO, error) {
	novel, err := s.novelRepo.FindByID(id)
	if err != nil {
		return nil, err
	}

	key := fmt.Sprintf("novels/%s/cover/%s", novel.Slug, id)
	url, storageKey, err := s.storage.Upload(imageData, fileName, contentType, "covers")
	if err != nil {
		return nil, fmt.Errorf("upload failed: %w", err)
	}
	_ = storageKey

	fm := &model.FileMetadata{
		FileName:    fileName,
		FileURL:     url,
		ContentType: contentType,
		Size:        int64(len(imageData)),
		StorageKey:  key,
		Provider:    "cloudinary",
	}
	s.fileRepo.Save(fm)
	novel.CoverImageID = &fm.ID
	novel.CoverImage = fm

	if err := s.novelRepo.Save(novel); err != nil {
		return nil, err
	}
	d := mapNovel(novel)
	if s.cache != nil {
		_ = s.cache.Delete(context.Background(), fmt.Sprintf("novel:id:%s", id.String()), fmt.Sprintf("novel:slug:%s", novel.Slug))
		_ = s.cache.Set(context.Background(), fmt.Sprintf("novel:id:%s", id.String()), d, 10*time.Minute)
		_ = s.cache.Set(context.Background(), fmt.Sprintf("novel:slug:%s", novel.Slug), d, 10*time.Minute)
	}
	return &d, nil
}

func (s *NovelService) Delete(id uuid.UUID) error {
	novel, err := s.novelRepo.FindByID(id)
	if err != nil {
		return err
	}
	if s.cache != nil {
		_ = s.cache.Delete(context.Background(), fmt.Sprintf("novel:id:%s", id.String()), fmt.Sprintf("novel:slug:%s", novel.Slug))
	}
	return s.novelRepo.Delete(novel)
}

func (s *NovelService) UpdateRating(id uuid.UUID, rating int) (*dto.NovelDTO, error) {
	novel, err := s.novelRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	novel.Rating = rating
	if err := s.novelRepo.Save(novel); err != nil {
		return nil, err
	}
	d := mapNovel(novel)
	if s.cache != nil {
		_ = s.cache.Delete(context.Background(), fmt.Sprintf("novel:id:%s", id.String()), fmt.Sprintf("novel:slug:%s", novel.Slug))
	}
	return &d, nil
}

func (s *NovelService) UpdateChapterCount(novelID uuid.UUID) error {
	count := s.chapterRepo.Count(novelID)
	return s.novelRepo.UpdateChapterCount(novelID, count)
}

// ─── EPUB Import ──────────────────────────────────────────────────────────────

func (s *NovelService) CreateFromEpub(epubData []byte, slug, status string, ownerID uuid.UUID, chapterSvc *ChapterService) (*dto.NovelDTO, error) {
	parsed, err := util.ParseEpub(epubData)
	if err != nil {
		return nil, fmt.Errorf("epub_parse_failed: %w", err)
	}

	title := parsed.Title
	if title == "" {
		title = "Imported Novel"
	}
	author := parsed.Author
	if author == "" {
		author = "Unknown"
	}
	if status == "" {
		status = "ongoing"
	}

	novel := &model.Novel{
		Title:           title,
		TitleNormalized: util.NormalizeText(title),
		Slug:            slug,
		Description:     "Imported from EPUB: " + title,
		Author:          author,
		Status:          status,
		OwnerID:         &ownerID,
	}
	if err := s.novelRepo.Save(novel); err != nil {
		return nil, err
	}

	// Upload cover if present
	if parsed.CoverImage != nil {
		if url, _, err := s.storage.Upload(parsed.CoverImage, parsed.CoverName, "image/jpeg", "covers"); err == nil {
			fm := &model.FileMetadata{FileName: parsed.CoverName, FileURL: url, ContentType: "image/jpeg"}
			s.fileRepo.Save(fm)
			novel.CoverImageID = &fm.ID
			s.novelRepo.Save(novel)
		}
	}

	// Create chapters
	for _, ch := range parsed.Chapters {
		req := dto.CreateChapterRequest{
			NovelID:       novel.ID,
			ChapterNumber: ch.Order,
			Title:         ch.Title,
			ContentHTML:   ch.ContentHTML,
		}
		chapterSvc.Create(req, ownerID)
	}

	full, _ := s.novelRepo.FindByID(novel.ID)
	d := mapNovel(full)
	return &d, nil
}

// ─── Mapping helpers ──────────────────────────────────────────────────────────

func toPageResult(novels []model.Novel, total int64, page, size int) *dto.NovelPageResult {
	dtos := make([]dto.NovelDTO, 0, len(novels))
	for _, n := range novels {
		dtos = append(dtos, mapNovel(&n))
	}
	totalPages := int(total) / size
	if int(total)%size != 0 {
		totalPages++
	}
	return &dto.NovelPageResult{
		Content:       dtos,
		TotalElements: total,
		TotalPages:    totalPages,
		PageNumber:    page,
		PageSize:      size,
	}
}

func mapNovel(n *model.Novel) dto.NovelDTO {
	d := dto.NovelDTO{
		ID:            n.ID,
		Title:         n.Title,
		Slug:          n.Slug,
		Description:   n.Description,
		Author:        n.Author,
		Status:        n.Status,
		IsPublic:      n.IsPublic,
		TotalChapters: n.TotalChapters,
		Rating:        n.Rating,
		TotalViews:    n.TotalViews,
		MonthlyViews:  n.MonthlyViews,
		DailyViews:    n.DailyViews,
		Categories:    make([]dto.CategoryDTO, 0, len(n.Categories)),
		Genres:        make([]dto.GenreDTO, 0, len(n.Genres)),
		Tags:          make([]dto.TagDTO, 0, len(n.Tags)),
		CreatedAt:     n.CreatedAt,
		UpdatedAt:     n.UpdatedAt,
	}
	if n.CoverImage != nil {
		fm := &dto.FileMetadataDTO{
			ID: n.CoverImage.ID, FileName: n.CoverImage.FileName,
			FileURL: n.CoverImage.FileURL, ContentType: n.CoverImage.ContentType,
			Size: n.CoverImage.Size,
		}
		d.CoverImage = fm
		d.ImageURL = n.CoverImage.FileURL
	}
	if n.Owner != nil {
		d.Owner = &dto.UserSummaryDTO{
			ID: n.Owner.ID, Username: n.Owner.Username,
			FullName: n.Owner.FullName, Avatar: n.Owner.Avatar,
		}
	}
	for _, c := range n.Categories {
		d.Categories = append(d.Categories, dto.CategoryDTO{ID: c.ID, Name: c.Name, Description: c.Description})
	}
	for _, g := range n.Genres {
		d.Genres = append(d.Genres, dto.GenreDTO{ID: g.ID, Name: g.Name, Description: g.Description})
	}
	for _, t := range n.Tags {
		d.Tags = append(d.Tags, dto.TagDTO{ID: t.ID, Name: t.Name, Description: t.Description})
	}
	return d
}

func (s *NovelService) attachCategories(novel *model.Novel, names []string) {
	for _, name := range names {
		if c, err := s.categoryRepo.FindByNameIgnoreCase(name); err == nil {
			novel.Categories = append(novel.Categories, *c)
		}
	}
}

func (s *NovelService) attachGenres(novel *model.Novel, names []string) {
	for _, name := range names {
		if g, err := s.genreRepo.FindByNameIgnoreCase(name); err == nil {
			novel.Genres = append(novel.Genres, *g)
		}
	}
}

func (s *NovelService) attachTags(novel *model.Novel, names []string) {
	for _, name := range names {
		if t, err := s.tagRepo.FindByNameIgnoreCase(name); err == nil {
			novel.Tags = append(novel.Tags, *t)
		}
	}
}

// ─── Admin helpers ────────────────────────────────────────────────────────────

func (s *NovelService) Count() int64 { return s.novelRepo.Count() }
func (s *NovelService) CountUpdatedToday() int64 {
	return s.novelRepo.CountUpdatedAfter(time.Now().Add(-24 * time.Hour))
}
