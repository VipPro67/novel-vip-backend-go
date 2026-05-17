package service

import (
	"errors"

	"github.com/google/uuid"
	"github.com/vippro67/novel-vip-backend-go/internal/dto"
	"github.com/vippro67/novel-vip-backend-go/internal/model"
	"github.com/vippro67/novel-vip-backend-go/internal/repository"
	resp "github.com/vippro67/novel-vip-backend-go/pkg/response"
	"gorm.io/gorm"
)

type BookmarkService interface {
	GetUserBookmarks(userID uuid.UUID, page, size int) (*resp.PageResponse[dto.BookmarkDTO], error)
	GetNovelBookmarks(novelID uuid.UUID) ([]dto.BookmarkDTO, error)
	CreateBookmark(userID uuid.UUID, req dto.BookmarkCreateRequest) (*dto.BookmarkDTO, error)
	UpdateBookmark(id uuid.UUID, req dto.BookmarkUpdateRequest) (*dto.BookmarkDTO, error)
	DeleteBookmark(id uuid.UUID) error
}

type bookmarkService struct {
	bookmarkRepo *repository.BookmarkRepository
	userRepo     *repository.UserRepository
	novelRepo    *repository.NovelRepository
	chapterRepo  *repository.ChapterRepository
}

func NewBookmarkService(
	bookmarkRepo *repository.BookmarkRepository,
	userRepo *repository.UserRepository,
	novelRepo *repository.NovelRepository,
	chapterRepo *repository.ChapterRepository,
) BookmarkService {
	return &bookmarkService{
		bookmarkRepo: bookmarkRepo,
		userRepo:     userRepo,
		novelRepo:    novelRepo,
		chapterRepo:  chapterRepo,
	}
}

func mapBookmark(bookmark *model.Bookmark) dto.BookmarkDTO {
	if bookmark == nil {
		return dto.BookmarkDTO{}
	}

	mapped := dto.BookmarkDTO{
		ID:        bookmark.ID,
		IsActive:  &bookmark.IsActive,
		IsDeleted: &bookmark.IsDeleted,
		CreatedBy: bookmark.CreatedBy,
		UpdatedBy: bookmark.UpdatedBy,
		CreatedAt: bookmark.CreatedAt,
		UpdatedAt: bookmark.UpdatedAt,
		UserID:    bookmark.UserID,
		NovelID:   bookmark.NovelID,
		Note:      bookmark.Note,
	}
	if bookmark.ChapterID != nil {
		mapped.ChapterID = *bookmark.ChapterID
	}
	if bookmark.Chapter != nil {
		mapped.ChapterTitle = bookmark.Chapter.Title
	}
	if bookmark.Novel != nil {
		mapped.NovelTitle = bookmark.Novel.Title
	}
	if bookmark.Progress != nil {
		mapped.Progress = *bookmark.Progress
	}
	return mapped
}

func (s *bookmarkService) GetUserBookmarks(userID uuid.UUID, page, size int) (*resp.PageResponse[dto.BookmarkDTO], error) {
	if page < 0 {
		page = 0
	}
	if size <= 0 {
		size = 10
	}

	offset := page * size
	bookmarks, total, err := s.bookmarkRepo.FindByUser(userID, offset, size)
	if err != nil {
		return nil, err
	}

	content := make([]dto.BookmarkDTO, 0, len(bookmarks))
	for _, bookmark := range bookmarks {
		mapped := mapBookmark(&bookmark)
		content = append(content, mapped)
	}

	pageResponse := resp.NewPageResponse(content, total, page, size)
	return &pageResponse, nil
}

func (s *bookmarkService) GetNovelBookmarks(novelID uuid.UUID) ([]dto.BookmarkDTO, error) {
	if _, err := s.novelRepo.FindByID(novelID); err != nil {
		return nil, errors.New("novel not found")
	}

	bookmarks, err := s.bookmarkRepo.FindByNovel(novelID)
	if err != nil {
		return nil, err
	}

	content := make([]dto.BookmarkDTO, 0, len(bookmarks))
	for _, bookmark := range bookmarks {
		content = append(content, mapBookmark(&bookmark))
	}
	return content, nil
}

func (s *bookmarkService) CreateBookmark(userID uuid.UUID, req dto.BookmarkCreateRequest) (*dto.BookmarkDTO, error) {
	if _, err := s.userRepo.FindByID(userID); err != nil {
		return nil, errors.New("user not found")
	}
	if _, err := s.novelRepo.FindByID(req.NovelID); err != nil {
		return nil, errors.New("novel not found")
	}
	if _, err := s.chapterRepo.FindByID(req.ChapterID); err != nil {
		return nil, errors.New("chapter not found")
	}

	existing, err := s.bookmarkRepo.FindByUserAndChapter(userID, req.ChapterID)
	if err == nil && existing != nil {
		existing.Note = req.Note
		existing.Progress = req.Progress
		if err := s.bookmarkRepo.Save(existing); err != nil {
			return nil, err
		}
		mapped := mapBookmark(existing)
		return &mapped, nil
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	bookmark := &model.Bookmark{
		UserID:    userID,
		NovelID:   req.NovelID,
		ChapterID: &req.ChapterID,
		Note:      req.Note,
		Progress:  req.Progress,
	}
	if err := s.bookmarkRepo.Save(bookmark); err != nil {
		return nil, err
	}

	saved, err := s.bookmarkRepo.FindByID(bookmark.ID)
	if err != nil {
		return nil, err
	}
	saved.Progress = req.Progress
	mapped := mapBookmark(saved)
	return &mapped, nil
}

func (s *bookmarkService) UpdateBookmark(id uuid.UUID, req dto.BookmarkUpdateRequest) (*dto.BookmarkDTO, error) {
	bookmark, err := s.bookmarkRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("bookmark not found")
		}
		return nil, err
	}

	bookmark.Note = req.Note
	bookmark.Progress = req.Progress
	if err := s.bookmarkRepo.Save(bookmark); err != nil {
		return nil, err
	}

	mapped := mapBookmark(bookmark)
	return &mapped, nil
}

func (s *bookmarkService) DeleteBookmark(id uuid.UUID) error {
	bookmark, err := s.bookmarkRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("bookmark not found")
		}
		return err
	}
	return s.bookmarkRepo.Delete(bookmark)
}
