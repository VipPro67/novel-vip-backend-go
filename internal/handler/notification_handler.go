package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/vippro67/novel-vip-backend-go/internal/dto"
	"github.com/vippro67/novel-vip-backend-go/internal/service"
	resp "github.com/vippro67/novel-vip-backend-go/pkg/response"
)

type SSEConnection struct {
	writer  gin.ResponseWriter
	flusher http.Flusher
}

type NotificationHandler struct {
	svc         service.NotificationService
	connections map[uuid.UUID]map[string]*SSEConnection
}

func NewNotificationHandler(svc service.NotificationService) *NotificationHandler {
	return &NotificationHandler{
		svc:         svc,
		connections: make(map[uuid.UUID]map[string]*SSEConnection),
	}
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
	// Send to SSE connections
	h.sendNotificationToUser(notif.UserID, notif)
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

// GET /api/notifications/stream
func (h *NotificationHandler) StreamNotifications(c *gin.Context) {
	userIDRaw, _ := c.Get("userID")
	userID, _ := userIDRaw.(uuid.UUID)
	deviceID := c.DefaultQuery("deviceId", "default")

	// Set headers for SSE
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("Access-Control-Allow-Origin", "*")
	c.Header("Access-Control-Allow-Headers", "Cache-Control")

	w := c.Writer
	flusher, ok := w.(http.Flusher)
	if !ok {
		resp.Fail(c, http.StatusInternalServerError, "Streaming unsupported")
		return
	}

	// Register connection
	h.registerSSE(userID, deviceID, w, flusher)

	// Send initial event
	fmt.Fprintf(w, "event: connected\ndata: Connection established\n\n")
	flusher.Flush()

	// Keep connection open until client disconnects
	<-c.Request.Context().Done()

	// Cleanup
	h.unregisterSSE(userID, deviceID)
}

func (h *NotificationHandler) registerSSE(userID uuid.UUID, deviceID string, w gin.ResponseWriter, flusher http.Flusher) {
	if h.connections[userID] == nil {
		h.connections[userID] = make(map[string]*SSEConnection)
	}
	h.connections[userID][deviceID] = &SSEConnection{writer: w, flusher: flusher}
}

func (h *NotificationHandler) unregisterSSE(userID uuid.UUID, deviceID string) {
	if devices, ok := h.connections[userID]; ok {
		delete(devices, deviceID)
		if len(devices) == 0 {
			delete(h.connections, userID)
		}
	}
}

func (h *NotificationHandler) sendNotificationToUser(userID uuid.UUID, notification interface{}) {
	if devices, ok := h.connections[userID]; ok {
		data, _ := json.Marshal(notification)
		for _, conn := range devices {
			fmt.Fprintf(conn.writer, "event: notification\ndata: %s\n\n", data)
			conn.flusher.Flush()
		}
	}
}

// GET /api/notifications/connections/stats
func (h *NotificationHandler) GetConnectionStats(c *gin.Context) {
	totalConnections := 0
	uniqueUsers := len(h.connections)
	for _, devices := range h.connections {
		totalConnections += len(devices)
	}
	stats := map[string]interface{}{
		"totalConnections": totalConnections,
		"uniqueUsers":      uniqueUsers,
	}
	resp.OK(c, "Connection stats retrieved", stats)
}
