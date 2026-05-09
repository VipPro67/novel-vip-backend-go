package service

import (
	"errors"
	"math"

	"github.com/google/uuid"
	"github.com/vippro67/novel-vip-backend-go/internal/dto"
	"github.com/vippro67/novel-vip-backend-go/internal/model"
	"github.com/vippro67/novel-vip-backend-go/internal/repository"
)

type NotificationService interface {
	CreateNotification(req dto.CreateNotificationDTO) (*dto.NotificationDTO, error)
	GetUserNotifications(userID uuid.UUID, page, size int) (*dto.NotificationPageResult, error)
	MarkAsRead(id uuid.UUID, userID uuid.UUID) (*dto.NotificationDTO, error)
	MarkAllAsRead(userID uuid.UUID) error
	GetUnreadCount(userID uuid.UUID) int64
	DeleteNotification(id uuid.UUID, userID uuid.UUID) error
	DeleteAllUserNotifications(userID uuid.UUID) error
}

type notificationService struct {
	repo *repository.NotificationRepository
}

func NewNotificationService(repo *repository.NotificationRepository) NotificationService {
	return &notificationService{repo}
}

func mapNotification(n *model.Notification) dto.NotificationDTO {
	if n == nil {
		return dto.NotificationDTO{}
	}
	createdBy := uuid.Nil
	if n.CreatedBy != nil {
		createdBy = *n.CreatedBy
	}
	updatedBy := uuid.Nil
	if n.UpdatedBy != nil {
		updatedBy = *n.UpdatedBy
	}
	return dto.NotificationDTO{
		ID:        n.ID,
		IsActive:  &n.IsActive,
		IsDeleted: &n.IsDeleted,
		CreatedBy: createdBy,
		UpdatedBy: updatedBy,
		CreatedAt: n.CreatedAt,
		UpdatedAt: n.UpdatedAt,
		UserID:    n.UserID,
		Title:     n.Title,
		Message:   n.Content,
		Read:      n.IsRead,
		Type:      string(n.Type),
		Reference: n.Link,
	}
}

func (s *notificationService) CreateNotification(req dto.CreateNotificationDTO) (*dto.NotificationDTO, error) {
	n := &model.Notification{
		UserID:  req.UserID,
		Title:   req.Title,
		Content: req.Message,
		Type:    model.NotificationType(req.Type),
		Link:    req.Reference,
		IsRead:  false,
	}
	if n.Type == "" {
		n.Type = model.NotificationTypeInfo
	}
	if err := s.repo.Save(n); err != nil {
		return nil, err
	}
	d := mapNotification(n)
	return &d, nil
}

func (s *notificationService) GetUserNotifications(userID uuid.UUID, page, size int) (*dto.NotificationPageResult, error) {
	offset := page * size
	notifs, total, err := s.repo.FindByUser(userID, offset, size)
	if err != nil {
		return nil, err
	}

	var content []dto.NotificationDTO
	for _, n := range notifs {
		content = append(content, mapNotification(&n))
	}

	totalPages := int(math.Ceil(float64(total) / float64(size)))
	return &dto.NotificationPageResult{
		Content:       content,
		TotalElements: total,
		TotalPages:    totalPages,
		CurrentPage:   page,
		PageSize:      size,
		HasNext:       page < totalPages-1,
		HasPrevious:   page > 0,
	}, nil
}

func (s *notificationService) MarkAsRead(id uuid.UUID, userID uuid.UUID) (*dto.NotificationDTO, error) {
	n, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if n.UserID != userID {
		return nil, errors.New("unauthorized")
	}
	n.IsRead = true
	if err := s.repo.Save(n); err != nil {
		return nil, err
	}
	d := mapNotification(n)
	return &d, nil
}

func (s *notificationService) MarkAllAsRead(userID uuid.UUID) error {
	return s.repo.MarkAllRead(userID)
}

func (s *notificationService) GetUnreadCount(userID uuid.UUID) int64 {
	return s.repo.CountUnread(userID)
}

func (s *notificationService) DeleteNotification(id uuid.UUID, userID uuid.UUID) error {
	n, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	if n.UserID != userID {
		return errors.New("unauthorized")
	}
	return s.repo.Delete(n)
}

func (s *notificationService) DeleteAllUserNotifications(userID uuid.UUID) error {
	return s.repo.DeleteAllByUser(userID)
}
