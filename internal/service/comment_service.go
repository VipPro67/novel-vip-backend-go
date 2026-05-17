package service

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/vippro67/novel-vip-backend-go/internal/dto"
	"github.com/vippro67/novel-vip-backend-go/internal/model"
	"github.com/vippro67/novel-vip-backend-go/internal/repository"
	resp "github.com/vippro67/novel-vip-backend-go/pkg/response"
	"gorm.io/gorm"
)

type CommentService interface {
	GetNovelComments(novelID uuid.UUID, page, size int) (*resp.PageResponse[dto.CommentDTO], error)
	GetChapterComments(chapterID uuid.UUID, page, size int) (*resp.PageResponse[dto.CommentDTO], error)
	GetUserComments(userID uuid.UUID, page, size int) (*resp.PageResponse[dto.CommentDTO], error)
	AddComment(userID uuid.UUID, req dto.CommentCreateRequest) (*dto.CommentDTO, error)
	UpdateComment(id, userID uuid.UUID, req dto.CommentUpdateRequest) (*dto.CommentDTO, error)
	DeleteComment(id, userID uuid.UUID) error
	GetCommentReplies(commentID uuid.UUID, page, size int) (*resp.PageResponse[dto.CommentDTO], error)
}

type commentService struct {
	commentRepo     *repository.CommentRepository
	novelRepo       *repository.NovelRepository
	chapterRepo     *repository.ChapterRepository
	userRepo        *repository.UserRepository
	notificationSvc NotificationService
}

func NewCommentService(
	commentRepo *repository.CommentRepository,
	novelRepo *repository.NovelRepository,
	chapterRepo *repository.ChapterRepository,
	userRepo *repository.UserRepository,
	notificationSvc NotificationService,
) CommentService {
	return &commentService{
		commentRepo:     commentRepo,
		novelRepo:       novelRepo,
		chapterRepo:     chapterRepo,
		userRepo:        userRepo,
		notificationSvc: notificationSvc,
	}
}

func mapComment(comment *model.Comment) dto.CommentDTO {
	if comment == nil {
		return dto.CommentDTO{}
	}

	mapped := dto.CommentDTO{
		ID:        comment.ID,
		IsActive:  &comment.IsActive,
		IsDeleted: &comment.IsDeleted,
		CreatedBy: comment.CreatedBy,
		UpdatedBy: comment.UpdatedBy,
		CreatedAt: comment.CreatedAt,
		UpdatedAt: comment.UpdatedAt,
		Content:   comment.Content,
		UserID:    comment.UserID,
		NovelID:   comment.NovelID,
		ChapterID: comment.ChapterID,
		ParentID:  comment.ParentID,
		Edited:    comment.IsEdited,
	}
	if comment.User != nil {
		mapped.Username = comment.User.Username
	}
	return mapped
}

func (s *commentService) GetNovelComments(novelID uuid.UUID, page, size int) (*resp.PageResponse[dto.CommentDTO], error) {
	if _, err := s.novelRepo.FindByID(novelID); err != nil {
		return nil, errors.New("novel not found")
	}
	return s.getCommentPage(func(offset int) ([]model.Comment, int64, error) {
		return s.commentRepo.FindByNovel(novelID, offset, size)
	}, page, size)
}

func (s *commentService) GetChapterComments(chapterID uuid.UUID, page, size int) (*resp.PageResponse[dto.CommentDTO], error) {
	if _, err := s.chapterRepo.FindByID(chapterID); err != nil {
		return nil, errors.New("chapter not found")
	}
	return s.getCommentPage(func(offset int) ([]model.Comment, int64, error) {
		return s.commentRepo.FindByChapter(chapterID, offset, size)
	}, page, size)
}

func (s *commentService) GetUserComments(userID uuid.UUID, page, size int) (*resp.PageResponse[dto.CommentDTO], error) {
	if _, err := s.userRepo.FindByID(userID); err != nil {
		return nil, errors.New("user not found")
	}
	return s.getCommentPage(func(offset int) ([]model.Comment, int64, error) {
		return s.commentRepo.FindByUser(userID, offset, size)
	}, page, size)
}

func (s *commentService) AddComment(userID uuid.UUID, req dto.CommentCreateRequest) (*dto.CommentDTO, error) {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, errors.New("user not found")
	}

	comment := &model.Comment{
		Content: req.Content,
		UserID:  userID,
		User:    user,
	}

	if req.NovelID != nil {
		novel, err := s.novelRepo.FindByID(*req.NovelID)
		if err != nil {
			return nil, errors.New("novel not found")
		}
		comment.NovelID = &novel.ID
		comment.Novel = novel
	}

	if req.ChapterID != nil {
		chapter, err := s.chapterRepo.FindByID(*req.ChapterID)
		if err != nil {
			return nil, errors.New("chapter not found")
		}
		comment.ChapterID = &chapter.ID
		comment.Chapter = chapter
	}

	if req.ParentID != nil {
		parentComment, err := s.commentRepo.FindByID(*req.ParentID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, errors.New("comment not found")
			}
			return nil, err
		}
		comment.ParentID = &parentComment.ID
		comment.Parent = parentComment

		if parentComment.UserID != user.ID && s.notificationSvc != nil {
			location := ""
			switch {
			case comment.Novel != nil:
				location = " at Novel: " + comment.Novel.Title
			case comment.Chapter != nil:
				location = " at Chapter: " + comment.Chapter.Title
			}
			_, _ = s.notificationSvc.CreateNotification(dto.CreateNotificationDTO{
				UserID:  parentComment.UserID,
				Title:   fmt.Sprintf("%s replied to your comment", user.Username),
				Message: fmt.Sprintf("You have a new reply on your comment: %s%s", parentComment.Content, location),
				Type:    string(model.NotificationTypeComment),
			})
		}
	}

	if err := s.commentRepo.Save(comment); err != nil {
		return nil, err
	}

	saved, err := s.commentRepo.FindByID(comment.ID)
	if err != nil {
		return nil, err
	}
	mapped := mapComment(saved)
	return &mapped, nil
}

func (s *commentService) UpdateComment(id, userID uuid.UUID, req dto.CommentUpdateRequest) (*dto.CommentDTO, error) {
	comment, err := s.commentRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("comment not found")
		}
		return nil, err
	}
	if comment.UserID != userID {
		return nil, errors.New("not authorized")
	}

	comment.Content = req.Content
	comment.IsEdited = true
	if err := s.commentRepo.Save(comment); err != nil {
		return nil, err
	}

	mapped := mapComment(comment)
	return &mapped, nil
}

func (s *commentService) DeleteComment(id, userID uuid.UUID) error {
	comment, err := s.commentRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("comment not found")
		}
		return err
	}
	if comment.UserID != userID {
		return errors.New("not authorized")
	}
	return s.commentRepo.Delete(comment)
}

func (s *commentService) GetCommentReplies(commentID uuid.UUID, page, size int) (*resp.PageResponse[dto.CommentDTO], error) {
	if !s.commentRepo.ExistsByID(commentID) {
		return nil, errors.New("comment not found")
	}
	return s.getCommentPage(func(offset int) ([]model.Comment, int64, error) {
		return s.commentRepo.FindByParent(commentID, offset, size)
	}, page, size)
}

func (s *commentService) getCommentPage(
	find func(offset int) ([]model.Comment, int64, error),
	page, size int,
) (*resp.PageResponse[dto.CommentDTO], error) {
	if page < 0 {
		page = 0
	}
	if size <= 0 {
		size = 10
	}

	offset := page * size
	comments, total, err := find(offset)
	if err != nil {
		return nil, err
	}

	content := make([]dto.CommentDTO, 0, len(comments))
	for _, comment := range comments {
		content = append(content, mapComment(&comment))
	}

	pageResponse := resp.NewPageResponse(content, total, page, size)
	return &pageResponse, nil
}
