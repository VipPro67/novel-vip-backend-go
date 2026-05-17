package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/vippro67/novel-vip-backend-go/internal/cache"
	"github.com/vippro67/novel-vip-backend-go/internal/dto"
	"github.com/vippro67/novel-vip-backend-go/internal/service"
	resp "github.com/vippro67/novel-vip-backend-go/pkg/response"
)

type SSEConnection struct {
	writer     gin.ResponseWriter
	flusher    http.Flusher
	lastSeenAt time.Time
}

type NotificationHandler struct {
	svc         service.NotificationService
	cache       cache.Cache
	connections map[uuid.UUID]map[string]*SSEConnection
	mu          sync.RWMutex
}

func NewNotificationHandler(svc service.NotificationService, cacheClient cache.Cache) *NotificationHandler {
	h := &NotificationHandler{
		svc:         svc,
		cache:       cacheClient,
		connections: make(map[uuid.UUID]map[string]*SSEConnection),
	}
	go h.startHeartbeats()
	go h.startNotificationPolling()
	return h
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
	h.invalidateCachesForNotification(*notif)
	h.sendNotificationToUser(notif.UserID, *notif)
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
	c.Header("Cache-Control", "no-cache, no-transform")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")

	w := c.Writer
	flusher, ok := w.(http.Flusher)
	if !ok {
		resp.Fail(c, http.StatusInternalServerError, "Streaming unsupported")
		return
	}

	cursor, err := h.svc.GetLatestNotificationCursor(userID)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, "Failed to initialize notification stream")
		return
	}

	// Register connection
	h.registerSSE(userID, deviceID, w, flusher, cursor)

	// Send initial event
	fmt.Fprintf(w, "event: connected\ndata: Connection established\n\n")
	flusher.Flush()

	// Keep connection open until client disconnects
	<-c.Request.Context().Done()

	// Cleanup
	h.unregisterSSE(userID, deviceID)
}

func (h *NotificationHandler) registerSSE(userID uuid.UUID, deviceID string, w gin.ResponseWriter, flusher http.Flusher, cursor time.Time) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.connections[userID] == nil {
		h.connections[userID] = make(map[string]*SSEConnection)
	}
	h.connections[userID][deviceID] = &SSEConnection{
		writer:     w,
		flusher:    flusher,
		lastSeenAt: cursor,
	}
}

func (h *NotificationHandler) unregisterSSE(userID uuid.UUID, deviceID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if devices, ok := h.connections[userID]; ok {
		delete(devices, deviceID)
		if len(devices) == 0 {
			delete(h.connections, userID)
		}
	}
}

func (h *NotificationHandler) sendNotificationToUser(userID uuid.UUID, notification dto.NotificationDTO) {
	data, err := json.Marshal(notification)
	if err != nil {
		return
	}

	type target struct {
		deviceID string
		conn     *SSEConnection
	}

	h.mu.RLock()
	devices, ok := h.connections[userID]
	if !ok {
		h.mu.RUnlock()
		return
	}
	targets := make([]target, 0, len(devices))
	for deviceID, conn := range devices {
		if !notification.CreatedAt.After(conn.lastSeenAt) {
			continue
		}
		targets = append(targets, target{
			deviceID: deviceID,
			conn:     conn,
		})
	}
	h.mu.RUnlock()

	var stale []string
	for _, target := range targets {
		if _, err := fmt.Fprintf(target.conn.writer, "event: notification\ndata: %s\n\n", data); err != nil {
			stale = append(stale, target.deviceID)
			continue
		}
		target.conn.flusher.Flush()
		h.markNotificationDelivered(userID, target.deviceID, notification.CreatedAt)
	}

	for _, deviceID := range stale {
		h.unregisterSSE(userID, deviceID)
	}
}

func (h *NotificationHandler) markNotificationDelivered(userID uuid.UUID, deviceID string, createdAt time.Time) {
	h.mu.Lock()
	defer h.mu.Unlock()
	conn := h.connections[userID][deviceID]
	if conn == nil {
		return
	}
	if createdAt.After(conn.lastSeenAt) {
		conn.lastSeenAt = createdAt
	}
}

func (h *NotificationHandler) startNotificationPolling() {
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		cursors := h.snapshotNotificationCursors()
		for userID, since := range cursors {
			notifs, err := h.svc.GetNotificationsSince(userID, since, 25)
			if err != nil {
				continue
			}
			for _, notif := range notifs {
				h.invalidateCachesForNotification(notif)
				h.sendNotificationToUser(userID, notif)
			}
		}
	}
}

func (h *NotificationHandler) snapshotNotificationCursors() map[uuid.UUID]time.Time {
	h.mu.RLock()
	defer h.mu.RUnlock()

	cursors := make(map[uuid.UUID]time.Time, len(h.connections))
	for userID, devices := range h.connections {
		var minCursor time.Time
		for _, conn := range devices {
			if minCursor.IsZero() || conn.lastSeenAt.Before(minCursor) {
				minCursor = conn.lastSeenAt
			}
		}
		cursors[userID] = minCursor
	}
	return cursors
}

func (h *NotificationHandler) invalidateCachesForNotification(notification dto.NotificationDTO) {
	if h.cache == nil || notification.Type != "CHAPTER_UPDATE" || notification.Reference == "" {
		return
	}

	parts := strings.Split(notification.Reference, "/")
	if len(parts) != 3 || parts[1] != "chapters" {
		return
	}

	chapterNumber, err := strconv.Atoi(parts[2])
	if err != nil {
		return
	}

	ctx := context.Background()
	_ = h.cache.Delete(ctx, fmt.Sprintf("chapter:slug:%s:number:%d", parts[0], chapterNumber))
	_ = h.cache.DeletePattern(ctx, fmt.Sprintf("chapter:novel:*:number:%d", chapterNumber))
}

func (h *NotificationHandler) startHeartbeats() {
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		h.mu.RLock()
		snapshot := make(map[uuid.UUID][]string, len(h.connections))
		for userID, devices := range h.connections {
			for deviceID := range devices {
				snapshot[userID] = append(snapshot[userID], deviceID)
			}
		}
		h.mu.RUnlock()

		for userID, deviceIDs := range snapshot {
			for _, deviceID := range deviceIDs {
				h.mu.RLock()
				conn := h.connections[userID][deviceID]
				h.mu.RUnlock()
				if conn == nil {
					continue
				}
				if _, err := fmt.Fprint(conn.writer, "event: heartbeat\ndata: \n\n"); err != nil {
					h.unregisterSSE(userID, deviceID)
					continue
				}
				conn.flusher.Flush()
			}
		}
	}
}

func (h *NotificationHandler) totalConnections() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	total := 0
	for _, devices := range h.connections {
		total += len(devices)
	}
	return total
}

func (h *NotificationHandler) uniqueUsers() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.connections)
}

func (h *NotificationHandler) GetConnectionStats(c *gin.Context) {
	stats := map[string]interface{}{
		"totalConnections": h.totalConnections(),
		"uniqueUsers":      h.uniqueUsers(),
	}
	resp.OK(c, "Connection stats retrieved", stats)
}
