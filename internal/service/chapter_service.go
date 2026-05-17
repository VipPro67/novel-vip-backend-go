package service

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/vippro67/novel-vip-backend-go/internal/cache"
	"github.com/vippro67/novel-vip-backend-go/internal/dto"
	"github.com/vippro67/novel-vip-backend-go/internal/messaging"
	"github.com/vippro67/novel-vip-backend-go/internal/model"
	"github.com/vippro67/novel-vip-backend-go/internal/repository"
	"github.com/vippro67/novel-vip-backend-go/internal/storage"
)

type ChapterService struct {
	chapterRepo       *repository.ChapterRepository
	novelRepo         *repository.NovelRepository
	fileRepo          *repository.FileMetadataRepository
	chapterUnlockRepo *repository.ChapterUnlockRepository
	userRepo          *repository.UserRepository
	systemJobRepo     *repository.SystemJobRepository
	chapterAudioPub   messaging.ChapterAudioPublisher
	store             storage.Provider
	cache             cache.Cache
}

func NewChapterService(
	chapterRepo *repository.ChapterRepository,
	novelRepo *repository.NovelRepository,
	fileRepo *repository.FileMetadataRepository,
	chapterUnlockRepo *repository.ChapterUnlockRepository,
	userRepo *repository.UserRepository,
	systemJobRepo *repository.SystemJobRepository,
	chapterAudioPub messaging.ChapterAudioPublisher,
	store storage.Provider,
	cacheClient cache.Cache,
) *ChapterService {
	return &ChapterService{
		chapterRepo:       chapterRepo,
		novelRepo:         novelRepo,
		fileRepo:          fileRepo,
		chapterUnlockRepo: chapterUnlockRepo,
		userRepo:          userRepo,
		systemJobRepo:     systemJobRepo,
		chapterAudioPub:   chapterAudioPub,
		store:             store,
		cache:             cacheClient,
	}
}

// ─── Read ─────────────────────────────────────────────────────────────────────

func (s *ChapterService) GetByID(id uuid.UUID) (*dto.ChapterDTO, error) {
	cacheKey := fmt.Sprintf("chapter:id:%s", id.String())
	if s.cache != nil {
		var cached dto.ChapterDTO
		if found, err := s.cache.Get(context.Background(), cacheKey, &cached); err == nil && found {
			return &cached, nil
		}
	}

	c, err := s.chapterRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	d := s.mapChapter(c)
	if s.cache != nil {
		_ = s.cache.Set(context.Background(), cacheKey, d, 10*time.Minute)
	}
	return &d, nil
}

func (s *ChapterService) GetDetailByID(id uuid.UUID) (*dto.ChapterDetailDTO, error) {
	c, err := s.chapterRepo.FindByID(id)
	if err != nil {
		return nil, err
	}

	detail := s.mapChapterDetail(c, false)
	if c.JsonFile != nil {
		content, err := s.loadChapterContent(c.JsonFile)
		if err == nil {
			detail.Content = content
		}
	}
	return &detail, nil
}

func (s *ChapterService) GetByNovelID(novelID uuid.UUID, page, size int, sortBy, sortDir string) (*dto.ChapterPageResult, error) {
	if size <= 0 {
		size = 50
	}
	offset := page * size

	chapters, total, err := s.chapterRepo.FindByNovel(novelID, offset, size, sortBy, sortDir)
	if err != nil {
		return nil, err
	}

	dtos := make([]dto.ChapterDTO, 0, len(chapters))
	for _, c := range chapters {
		dtos = append(dtos, s.mapChapter(&c))
	}

	totalPages := int(math.Ceil(float64(total) / float64(size)))
	return &dto.ChapterPageResult{
		Content:       dtos,
		TotalElements: total,
		TotalPages:    totalPages,
		PageNumber:    page,
		PageSize:      size,
	}, nil
}

func (s *ChapterService) GetByNovelSlugAndNumber(slug string, num int) (*dto.ChapterDetailDTO, error) {
	novel, err := s.novelRepo.FindBySlug(slug)
	if err != nil {
		return nil, fmt.Errorf("novel not found: %w", err)
	}
	return s.GetByNovelAndNumber(novel.ID, num)
}

func (s *ChapterService) GetByNovelAndNumber(novelID uuid.UUID, num int) (*dto.ChapterDetailDTO, error) {
	c, err := s.chapterRepo.FindByNovelAndNumber(novelID, num)
	if err != nil {
		return nil, err
	}

	d := dto.ChapterDetailDTO{ChapterDTO: s.mapChapter(c)}

	// Load JSON content if available
	if c.JsonFile != nil {
		content, err := s.loadChapterContent(c.JsonFile)
		if err == nil {
			d.Content = content
		}
	}
	return &d, nil
}

func (s *ChapterService) GetByNovel(novelID uuid.UUID, page, size int, orderBy, dir string) (*dto.ChapterPageResult, error) {
	chapters, total, err := s.chapterRepo.FindByNovel(novelID, page*size, size, orderBy, dir)
	if err != nil {
		return nil, err
	}
	dtos := make([]dto.ChapterDTO, 0, len(chapters))
	for _, c := range chapters {
		dtos = append(dtos, s.mapChapter(&c))
	}
	totalPages := int(total) / size
	if int(total)%size != 0 {
		totalPages++
	}
	return &dto.ChapterPageResult{
		Content:       dtos,
		TotalElements: total,
		TotalPages:    totalPages,
		PageNumber:    page,
		PageSize:      size,
	}, nil
}

// ─── Write ────────────────────────────────────────────────────────────────────

func (s *ChapterService) Create(req dto.CreateChapterRequest, createdBy uuid.UUID) (*dto.ChapterDTO, error) {
	chapter := &model.Chapter{
		NovelID:       req.NovelID,
		ChapterNumber: req.ChapterNumber,
		Title:         req.Title,
		Price:         req.Price,
	}

	// Store HTML content as JSON file in storage
	if req.ContentHTML != "" {
		fm, err := s.saveContent(req.NovelID, req.ChapterNumber, req.ContentHTML)
		if err == nil {
			chapter.JsonFileID = &fm.ID
			chapter.JsonFile = fm
		}
	}

	if err := s.chapterRepo.Save(chapter); err != nil {
		return nil, err
	}

	// Update novel chapter count
	count := s.chapterRepo.Count(req.NovelID)
	s.novelRepo.UpdateChapterCount(req.NovelID, count)

	d := s.mapChapter(chapter)
	if s.cache != nil {
		cacheKey := fmt.Sprintf("chapter:id:%s", chapter.ID.String())
		_ = s.cache.Set(context.Background(), cacheKey, d, 10*time.Minute)
	}
	return &d, nil
}

func (s *ChapterService) UpdateContent(id uuid.UUID, req dto.UpdateChapterContentRequest) (*dto.ChapterDTO, error) {
	chapter, err := s.chapterRepo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if req.ContentHTML != "" {
		fm, err := s.saveContent(chapter.NovelID, chapter.ChapterNumber, req.ContentHTML)
		if err == nil {
			// Delete old file if exists
			if chapter.JsonFile != nil {
				s.store.Delete(chapter.JsonFile.StorageKey)
				s.fileRepo.Delete(chapter.JsonFile)
			}
			chapter.JsonFileID = &fm.ID
			chapter.JsonFile = fm
		}
	}

	if err := s.chapterRepo.Save(chapter); err != nil {
		return nil, err
	}
	d := s.mapChapter(chapter)
	if s.cache != nil {
		_ = s.cache.Delete(context.Background(), fmt.Sprintf("chapter:id:%s", chapter.ID.String()), fmt.Sprintf("chapter:novel:%s:number:%d", chapter.NovelID.String(), chapter.ChapterNumber))
	}
	return &d, nil
}

func (s *ChapterService) UpdateInfo(id uuid.UUID, req dto.UpdateChapterInfoRequest) (*dto.ChapterDTO, error) {
	chapter, err := s.chapterRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if req.Title != "" {
		chapter.Title = req.Title
	}
	if req.ChapterNumber > 0 {
		chapter.ChapterNumber = req.ChapterNumber
	}
	chapter.Price = req.Price

	if err := s.chapterRepo.Save(chapter); err != nil {
		return nil, err
	}
	d := s.mapChapter(chapter)
	if s.cache != nil {
		_ = s.cache.Delete(context.Background(), fmt.Sprintf("chapter:id:%s", chapter.ID.String()), fmt.Sprintf("chapter:novel:%s:number:%d", chapter.NovelID.String(), chapter.ChapterNumber))
	}
	return &d, nil
}

func (s *ChapterService) Delete(id uuid.UUID) error {
	chapter, err := s.chapterRepo.FindByID(id)
	if err != nil {
		return err
	}
	if chapter.JsonFile != nil {
		s.store.Delete(chapter.JsonFile.StorageKey)
	}
	if chapter.AudioFile != nil {
		s.store.Delete(chapter.AudioFile.StorageKey)
	}
	if err := s.chapterRepo.Delete(chapter); err != nil {
		return err
	}
	if s.cache != nil {
		_ = s.cache.Delete(context.Background(), fmt.Sprintf("chapter:id:%s", chapter.ID.String()), fmt.Sprintf("chapter:novel:%s:number:%d", chapter.NovelID.String(), chapter.ChapterNumber))
	}
	count := s.chapterRepo.Count(chapter.NovelID)
	s.novelRepo.UpdateChapterCount(chapter.NovelID, count)
	return nil
}

func (s *ChapterService) GetLastChapterNumber(novelID uuid.UUID) int {
	return s.chapterRepo.MaxChapterNumber(novelID)
}

func (s *ChapterService) TotalCount() int64 { return s.chapterRepo.TotalCount() }

func (s *ChapterService) UnlockChapter(novelID uuid.UUID, chapterNumber int, userID uuid.UUID) (*dto.ChapterDetailDTO, error) {
	c, err := s.chapterRepo.FindByNovelAndNumber(novelID, chapterNumber)
	if err != nil {
		return nil, fmt.Errorf("chapter not found")
	}
	if c.Price <= 0 {
		return nil, fmt.Errorf("chapter is free")
	}
	if s.chapterUnlockRepo.ExistsByUserIDAndChapterID(userID, c.ID) {
		d := s.mapChapterDetail(c, true)
		if c.JsonFile != nil {
			content, _ := s.loadChapterContent(c.JsonFile)
			d.Content = content
		}
		return &d, nil
	}

	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}
	if user.Wallet < int64(c.Price) {
		return nil, fmt.Errorf("insufficient balance")
	}

	user.Wallet -= int64(c.Price)
	if err := s.userRepo.Save(user); err != nil {
		return nil, err
	}

	unlock := &model.ChapterUnlock{
		UserID:    userID,
		ChapterID: c.ID,
		PricePaid: c.Price,
	}
	if err := s.chapterUnlockRepo.Save(unlock); err != nil {
		return nil, err
	}

	d := s.mapChapterDetail(c, true)
	if c.JsonFile != nil {
		content, _ := s.loadChapterContent(c.JsonFile)
		d.Content = content
	}
	return &d, nil
}

func (s *ChapterService) ReindexChapterNumbers(novelID uuid.UUID) (int, error) {
	chapters, _, err := s.chapterRepo.FindByNovel(novelID, 0, 10000, "chapter_number", "asc")
	if err != nil {
		return 0, err
	}
	// First set them to negative to avoid unique constraint issues
	for i := range chapters {
		chapters[i].ChapterNumber = -(i + 1)
		s.chapterRepo.Save(&chapters[i])
	}
	// Then set them to proper positive 1-indexed numbers
	for i := range chapters {
		chapters[i].ChapterNumber = i + 1
		s.chapterRepo.Save(&chapters[i])
	}
	s.novelRepo.UpdateChapterCount(novelID, int64(len(chapters)))
	return len(chapters), nil
}

func (s *ChapterService) EnqueueChapterAudio(chapterID, userID uuid.UUID) (bool, error) {
	c, err := s.chapterRepo.FindByID(chapterID)
	if err != nil {
		return false, err
	}
	if c.AudioFile != nil {
		return false, nil // already exists
	}

	var novelSlug string
	if novel, err := s.novelRepo.FindByID(c.NovelID); err == nil {
		novelSlug = novel.Slug
	}

	job := &model.SystemJob{
		Type:          model.SystemJobTypeChapterAudio,
		Status:        model.SystemJobStatusQueued,
		UserID:        userID,
		NovelID:       &c.NovelID,
		Slug:          novelSlug,
		ChapterID:     &c.ID,
		ChapterNumber: &c.ChapterNumber,
		StatusMessage: "Queued chapter audio generation",
	}
	if err := s.systemJobRepo.Save(job); err != nil {
		return false, err
	}

	message := messaging.ChapterAudioMessage{
		ChapterID:     c.ID,
		JobID:         job.ID,
		NovelID:       &c.NovelID,
		NovelSlug:     novelSlug,
		ChapterNumber: &c.ChapterNumber,
		UserID:        userID,
	}
	if s.chapterAudioPub == nil {
		now := time.Now()
		job.Status = model.SystemJobStatusFailed
		job.CompletedAt = &now
		job.StatusMessage = "Chapter audio publisher is not configured"
		_ = s.systemJobRepo.Save(job)
		return false, fmt.Errorf("chapter audio publisher is not configured")
	}
	if err := s.chapterAudioPub.PublishChapterAudio(context.Background(), message); err != nil {
		now := time.Now()
		job.Status = model.SystemJobStatusFailed
		job.CompletedAt = &now
		job.StatusMessage = fmt.Sprintf("Failed to publish chapter audio job: %v", err)
		_ = s.systemJobRepo.Save(job)
		return false, err
	}

	return true, nil
}

func (s *ChapterService) GetChapterJsonMetadata(id uuid.UUID) (*dto.FileMetadataDTO, error) {
	c, err := s.chapterRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if c.JsonFile == nil {
		return nil, fmt.Errorf("json file not found")
	}
	return &dto.FileMetadataDTO{
		ID: c.JsonFile.ID, FileName: c.JsonFile.FileName,
		FileURL: c.JsonFile.FileURL, ContentType: c.JsonFile.ContentType,
		Size: c.JsonFile.Size,
	}, nil
}

func (s *ChapterService) GetChapterAudioMetadata(id uuid.UUID) (*dto.FileMetadataDTO, error) {
	c, err := s.chapterRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if c.AudioFile == nil {
		return nil, fmt.Errorf("audio file not found")
	}
	return &dto.FileMetadataDTO{
		ID: c.AudioFile.ID, FileName: c.AudioFile.FileName,
		FileURL: c.AudioFile.FileURL, ContentType: c.AudioFile.ContentType,
		Size: c.AudioFile.Size,
	}, nil
}

func (s *ChapterService) UploadOneAdvanced(novelID uuid.UUID, data []byte, fileName, contentType string, chapterNumber int, title string, overwrite bool) (*dto.UploadChapterResult, error) {
	// Dummy text to html conversion
	html := fmt.Sprintf("<p>%s</p>", string(data))
	if title == "" {
		title = fmt.Sprintf("Chapter %d", chapterNumber)
	}

	req := dto.CreateChapterRequest{
		NovelID:       novelID,
		ChapterNumber: chapterNumber,
		Title:         title,
		ContentHTML:   html,
	}

	// check if exists
	existing, err := s.chapterRepo.FindByNovelAndNumber(novelID, chapterNumber)
	if err == nil {
		if !overwrite {
			return &dto.UploadChapterResult{FileName: fileName, ChapterNumber: chapterNumber, Title: title, Status: "FAILED", ErrorMessage: "Chapter exists"}, nil
		}
		// overwrite
		_, err = s.UpdateContent(existing.ID, dto.UpdateChapterContentRequest{ContentHTML: html})
		if err != nil {
			return &dto.UploadChapterResult{FileName: fileName, ChapterNumber: chapterNumber, Title: title, Status: "FAILED", ErrorMessage: err.Error()}, nil
		}
		return &dto.UploadChapterResult{FileName: fileName, ChapterNumber: chapterNumber, Title: title, Status: "SUCCESS"}, nil
	}

	// Create new
	// Note: authorID would be passed from context, we use zero UUID here for simplicity or change signature.
	_, err = s.Create(req, uuid.Nil)
	if err != nil {
		return &dto.UploadChapterResult{FileName: fileName, ChapterNumber: chapterNumber, Title: title, Status: "FAILED", ErrorMessage: err.Error()}, nil
	}
	return &dto.UploadChapterResult{FileName: fileName, ChapterNumber: chapterNumber, Title: title, Status: "SUCCESS"}, nil
}

func (s *ChapterService) UploadManyAdvanced(novelID uuid.UUID, files []map[string]interface{}, overwrite bool) ([]dto.UploadChapterResult, error) {
	var results []dto.UploadChapterResult
	for i, f := range files {
		data := f["data"].([]byte)
		fileName := f["fileName"].(string)
		contentType := f["contentType"].(string)
		chapterNum := i + 1 // dummy extract
		res, _ := s.UploadOneAdvanced(novelID, data, fileName, contentType, chapterNum, "", overwrite)
		results = append(results, *res)
	}
	return results, nil
}

// ─── Private helpers ──────────────────────────────────────────────────────────

type chapterContent struct {
	HTML string `json:"html"`
}

func (s *ChapterService) saveContent(novelID uuid.UUID, chapterNumber int, html string) (*model.FileMetadata, error) {
	payload, err := json.Marshal(chapterContent{HTML: html})
	if err != nil {
		return nil, err
	}

	key := fmt.Sprintf("novels/%s/chapters/%d.json", novelID, chapterNumber)
	url, err := s.store.UploadWithKey(payload, key, fmt.Sprintf("chapter_%d.json", chapterNumber), "application/json")
	if err != nil {
		return nil, err
	}

	fm := &model.FileMetadata{
		FileName:    fmt.Sprintf("chapter_%d.json", chapterNumber),
		FileURL:     url,
		ContentType: "application/json",
		Size:        int64(len(payload)),
		StorageKey:  key,
	}
	s.fileRepo.Save(fm)
	return fm, nil
}

func (s *ChapterService) loadChapterContent(fm *model.FileMetadata) (string, error) {
	rc, err := s.store.Download(fm.StorageKey)
	if err != nil {
		return "", err
	}
	defer rc.Close()

	var content chapterContent
	if err := json.NewDecoder(rc).Decode(&content); err != nil {
		return "", err
	}
	return content.HTML, nil
}

func (s *ChapterService) mapChapter(c *model.Chapter) dto.ChapterDTO {
	d := dto.ChapterDTO{
		ID:            c.ID,
		IsActive:      c.IsActive,
		IsDeleted:     c.IsDeleted,
		ChapterNumber: c.ChapterNumber,
		Title:         c.Title,
		Price:         c.Price,
		NovelID:       c.NovelID,
		CreatedAt:     c.CreatedAt,
		UpdatedAt:     c.UpdatedAt,
		IsLocked:      c.Price > 0,
	}

	if c.Novel != nil {
		d.NovelTitle = c.Novel.Title
	}

	if c.JsonFile != nil {
		url, err := s.store.GetSignedURL(c.JsonFile.FileURL, 21600) // 6 hours
		if err != nil {
			url = c.JsonFile.FileURL // fallback
		}
		d.JsonUrl = &url
	}
	if c.AudioFile != nil {
		url, err := s.store.GetSignedURL(c.AudioFile.FileURL, 21600)
		if err != nil {
			url = c.AudioFile.FileURL // fallback
		}
		d.AudioUrl = &url
	}
	return d
}

func (s *ChapterService) mapChapterDetail(c *model.Chapter, isUnlocked bool) dto.ChapterDetailDTO {
	d := dto.ChapterDetailDTO{
		ChapterDTO: s.mapChapter(c),
		IsLocked:   c.Price > 0 && !isUnlocked,
		IsUnlocked: isUnlocked,
	}
	d.ChapterDTO.IsLocked = d.IsLocked
	d.ChapterDTO.IsUnlocked = isUnlocked
	return d
}

// Dummy time reference to avoid unused import
var _ = time.Now
