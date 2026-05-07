package service

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/vippro67/novel-vip-backend-go/internal/dto"
	"github.com/vippro67/novel-vip-backend-go/internal/model"
	"github.com/vippro67/novel-vip-backend-go/internal/repository"
	"github.com/vippro67/novel-vip-backend-go/internal/storage"
)

type ChapterService struct {
	chapterRepo *repository.ChapterRepository
	novelRepo   *repository.NovelRepository
	fileRepo    *repository.FileMetadataRepository
	store       storage.Provider
}

func NewChapterService(
	chapterRepo *repository.ChapterRepository,
	novelRepo *repository.NovelRepository,
	fileRepo *repository.FileMetadataRepository,
	store storage.Provider,
) *ChapterService {
	return &ChapterService{chapterRepo: chapterRepo, novelRepo: novelRepo, fileRepo: fileRepo, store: store}
}

// ─── Read ─────────────────────────────────────────────────────────────────────

func (s *ChapterService) GetByID(id uuid.UUID) (*dto.ChapterDTO, error) {
	c, err := s.chapterRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	d := mapChapter(c)
	return &d, nil
}

func (s *ChapterService) GetByNovelAndNumber(novelID uuid.UUID, num int) (*dto.ChapterDetailDTO, error) {
	c, err := s.chapterRepo.FindByNovelAndNumber(novelID, num)
	if err != nil {
		return nil, err
	}

	d := dto.ChapterDetailDTO{ChapterDTO: mapChapter(c)}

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
		dtos = append(dtos, mapChapter(&c))
	}
	totalPages := int(total) / size
	if int(total)%size != 0 {
		totalPages++
	}
	return &dto.ChapterPageResult{
		Content:       dtos,
		TotalElements: total,
		TotalPages:    totalPages,
		CurrentPage:   page,
		PageSize:      size,
		HasNext:       page < totalPages-1,
		HasPrevious:   page > 0,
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

	d := mapChapter(chapter)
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
	d := mapChapter(chapter)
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
	d := mapChapter(chapter)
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
	count := s.chapterRepo.Count(chapter.NovelID)
	s.novelRepo.UpdateChapterCount(chapter.NovelID, count)
	return nil
}

func (s *ChapterService) GetLastChapterNumber(novelID uuid.UUID) int {
	return s.chapterRepo.MaxChapterNumber(novelID)
}

func (s *ChapterService) TotalCount() int64 { return s.chapterRepo.TotalCount() }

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

func mapChapter(c *model.Chapter) dto.ChapterDTO {
	d := dto.ChapterDTO{
		ID:            c.ID,
		ChapterNumber: c.ChapterNumber,
		Title:         c.Title,
		Views:         c.Views,
		Price:         c.Price,
		NovelID:       c.NovelID,
		CreatedAt:     c.CreatedAt,
		UpdatedAt:     c.UpdatedAt,
	}
	if c.JsonFile != nil {
		d.JsonFile = &dto.FileMetadataDTO{
			ID: c.JsonFile.ID, FileName: c.JsonFile.FileName,
			FileURL: c.JsonFile.FileURL, ContentType: c.JsonFile.ContentType,
			Size: c.JsonFile.Size,
		}
	}
	if c.AudioFile != nil {
		d.AudioFile = &dto.FileMetadataDTO{
			ID: c.AudioFile.ID, FileName: c.AudioFile.FileName,
			FileURL: c.AudioFile.FileURL, ContentType: c.AudioFile.ContentType,
			Size: c.AudioFile.Size,
		}
	}
	return d
}

// Dummy time reference to avoid unused import
var _ = time.Now
