package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/vippro67/novel-vip-backend-go/internal/cache"
	"github.com/vippro67/novel-vip-backend-go/internal/dto"
	"github.com/vippro67/novel-vip-backend-go/internal/model"
	"github.com/vippro67/novel-vip-backend-go/internal/repository"
)

type NotificationService interface {
	CreateNotification(req dto.CreateNotificationDTO) (*dto.NotificationDTO, error)
	GetUserNotifications(userID uuid.UUID, page, size int) (*dto.NotificationPageResult, error)
	GetNotificationsSince(userID uuid.UUID, since time.Time, limit int) ([]dto.NotificationDTO, error)
	GetLatestNotificationCursor(userID uuid.UUID) (time.Time, error)
	MarkAsRead(id uuid.UUID, userID uuid.UUID) (*dto.NotificationDTO, error)
	MarkAllAsRead(userID uuid.UUID) error
	GetUnreadCount(userID uuid.UUID) int64
	DeleteNotification(id uuid.UUID, userID uuid.UUID) error
	DeleteAllUserNotifications(userID uuid.UUID) error
}

type notificationService struct {
	repo  *repository.NotificationRepository
	cache cache.Cache
}

func NewNotificationService(repo *repository.NotificationRepository, cacheClient cache.Cache) NotificationService {
	return &notificationService{repo: repo, cache: cacheClient}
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
		Message:   n.Message,
		Read:      n.Read,
		Type:      string(n.NotificationType),
		Reference: n.Reference,
	}
}

func (s *notificationService) CreateNotification(req dto.CreateNotificationDTO) (*dto.NotificationDTO, error) {
	n := &model.Notification{
		UserID:           req.UserID,
		Title:            req.Title,
		Message:          req.Message,
		NotificationType: model.NotificationType(req.Type),
		Reference:        req.Reference,
		Read:             false,
	}
	if n.NotificationType == "" {
		n.NotificationType = model.NotificationTypeInfo
	}
	if err := s.repo.Save(n); err != nil {
		return nil, err
	}
	if s.cache != nil {
		_ = s.cache.DeletePattern(context.Background(), fmt.Sprintf("notifications:user:%s:*", req.UserID.String()))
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
	result := &dto.NotificationPageResult{
		Content:       content,
		TotalElements: total,
		TotalPages:    totalPages,
		PageNumber:    page,
		PageSize:      size,
	}
	return result, nil
}

func (s *notificationService) GetNotificationsSince(userID uuid.UUID, since time.Time, limit int) ([]dto.NotificationDTO, error) {
	if limit <= 0 {
		limit = 20
	}
	notifs, err := s.repo.FindByUserSince(userID, since, limit)
	if err != nil {
		return nil, err
	}
	out := make([]dto.NotificationDTO, 0, len(notifs))
	for _, n := range notifs {
		out = append(out, mapNotification(&n))
	}
	return out, nil
}

func (s *notificationService) GetLatestNotificationCursor(userID uuid.UUID) (time.Time, error) {
	latest, err := s.repo.FindLatestByUser(userID)
	if err != nil || latest == nil {
		return time.Time{}, err
	}
	return latest.CreatedAt, nil
}

func (s *notificationService) MarkAsRead(id uuid.UUID, userID uuid.UUID) (*dto.NotificationDTO, error) {
	n, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if n.UserID != userID {
		return nil, errors.New("unauthorized")
	}
	n.Read = true
	if err := s.repo.Save(n); err != nil {
		return nil, err
	}
	if s.cache != nil {
		_ = s.cache.DeletePattern(context.Background(), fmt.Sprintf("notifications:user:%s:*", userID.String()))
	}
	d := mapNotification(n)
	return &d, nil
}

func (s *notificationService) MarkAllAsRead(userID uuid.UUID) error {
	if s.cache != nil {
		_ = s.cache.DeletePattern(context.Background(), fmt.Sprintf("notifications:user:%s:*", userID.String()))
	}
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
	if s.cache != nil {
		_ = s.cache.DeletePattern(context.Background(), fmt.Sprintf("notifications:user:%s:*", userID.String()))
	}
	return s.repo.Delete(n)
}

func (s *notificationService) DeleteAllUserNotifications(userID uuid.UUID) error {
	if s.cache != nil {
		_ = s.cache.DeletePattern(context.Background(), fmt.Sprintf("notifications:user:%s:*", userID.String()))
	}
	return s.repo.DeleteAllByUser(userID)
}
