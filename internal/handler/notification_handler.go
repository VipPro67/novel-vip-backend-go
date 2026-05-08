package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/vippro67/novel-vip-backend-go/internal/dto"
	"github.com/vippro67/novel-vip-backend-go/internal/service"
	resp "github.com/vippro67/novel-vip-backend-go/pkg/response"
)

type NotificationHandler struct {
	svc service.NotificationService
}

func NewNotificationHandler(svc service.NotificationService) *NotificationHandler {
	return &NotificationHandler{svc}
}

// POST /api/notifications
func (h *NotificationHandler) Create(c *gin.Context) {
	var req dto.CreateNotificationDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	notif, err := h.svc.CreateNotification(req)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Notification created successfully", notif)
}

// GET /api/notifications/user/:userId
func (h *NotificationHandler) GetUserNotificationsByPath(c *gin.Context) {
	userID, err := uuid.Parse(c.Param("userId"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid user ID")
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "0"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))

	notifs, err := h.svc.GetUserNotifications(userID, page, size)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Notifications retrieved successfully", notifs)
}

// PUT /api/notifications/:notificationId/read
func (h *NotificationHandler) MarkAsRead(c *gin.Context) {
	notifID, err := uuid.Parse(c.Param("notificationId"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid notification ID")
		return
	}
	userIDRaw, _ := c.Get("userID")
	userID, _ := userIDRaw.(uuid.UUID)

	notif, err := h.svc.MarkAsRead(notifID, userID)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Notification marked as read", notif)
}

// PUT /api/notifications/user/:userId/read-all
func (h *NotificationHandler) MarkAllAsReadByPath(c *gin.Context) {
	userID, err := uuid.Parse(c.Param("userId"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid user ID")
		return
	}
	if err := h.svc.MarkAllAsRead(userID); err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK[any](c, "All notifications marked as read for user", nil)
}

// GET /api/notifications/user/:userId/unread-count
func (h *NotificationHandler) GetUnreadCountByPath(c *gin.Context) {
	userID, err := uuid.Parse(c.Param("userId"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid user ID")
		return
	}
	count := h.svc.GetUnreadCount(userID)
	resp.OK(c, "Unread count retrieved successfully", count)
}

// DELETE /api/notifications/:notificationId
func (h *NotificationHandler) DeleteNotification(c *gin.Context) {
	notifID, err := uuid.Parse(c.Param("notificationId"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid notification ID")
		return
	}
	userIDRaw, _ := c.Get("userID")
	userID, _ := userIDRaw.(uuid.UUID)

	if err := h.svc.DeleteNotification(notifID, userID); err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK[any](c, "Notification deleted successfully", nil)
}

// DELETE /api/notifications/user/:userId
func (h *NotificationHandler) DeleteAllUserNotificationsByPath(c *gin.Context) {
	userID, err := uuid.Parse(c.Param("userId"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid user ID")
		return
	}
	if err := h.svc.DeleteAllUserNotifications(userID); err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK[any](c, "All notifications deleted for user", nil)
}

// GET /api/notifications
func (h *NotificationHandler) GetUserNotifications(c *gin.Context) {
	userIDRaw, _ := c.Get("userID")
	userID, _ := userIDRaw.(uuid.UUID)

	page, _ := strconv.Atoi(c.DefaultQuery("page", "0"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))

	notifs, err := h.svc.GetUserNotifications(userID, page, size)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Notifications retrieved successfully", notifs)
}

// GET /api/notifications/unread-count
func (h *NotificationHandler) GetUnreadCount(c *gin.Context) {
	userIDRaw, _ := c.Get("userID")
	userID, _ := userIDRaw.(uuid.UUID)

	count := h.svc.GetUnreadCount(userID)
	resp.OK(c, "Unread count retrieved successfully", count)
}

// PUT /api/notifications/read-all
func (h *NotificationHandler) MarkAllAsRead(c *gin.Context) {
	userIDRaw, _ := c.Get("userID")
	userID, _ := userIDRaw.(uuid.UUID)

	if err := h.svc.MarkAllAsRead(userID); err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	// The Java controller wraps it twice, but we'll return standard
	resp.OK[any](c, "All notifications marked as read", nil)
}

// DELETE /api/notifications/all
func (h *NotificationHandler) DeleteAllNotifications(c *gin.Context) {
	userIDRaw, _ := c.Get("userID")
	userID, _ := userIDRaw.(uuid.UUID)

	if err := h.svc.DeleteAllUserNotifications(userID); err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK[any](c, "All notifications deleted", nil)
}
