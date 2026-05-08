package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/vippro67/novel-vip-backend-go/internal/service"
	resp "github.com/vippro67/novel-vip-backend-go/pkg/response"
)

type ReadingHistoryHandler struct {
	svc *service.ReadingHistoryService
}

func NewReadingHistoryHandler(svc *service.ReadingHistoryService) *ReadingHistoryHandler {
	return &ReadingHistoryHandler{svc: svc}
}

// ─── Handlers ──────────────────────────────────────────────────────────────────

// GET /api/reading-history
// Get user reading history with pagination
func (h *ReadingHistoryHandler) GetReadingHistory(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		resp.Fail(c, http.StatusUnauthorized, "User not authenticated")
		return
	}

	uid, err := uuid.Parse(userID.(string))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid user ID")
		return
	}

	page, size, orderBy, dir := pagingParams(c)

	result, err := h.svc.GetUserReadingHistory(uid, page, size, orderBy, dir)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}

	resp.OK(c, "Reading history retrieved successfully", result)
}

// GET /api/reading-history/novel/:novelId
// Get novel reading history with pagination
func (h *ReadingHistoryHandler) GetNovelReadingHistory(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		resp.Fail(c, http.StatusUnauthorized, "User not authenticated")
		return
	}

	uid, err := uuid.Parse(userID.(string))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid user ID")
		return
	}

	novelID, err := uuid.Parse(c.Param("novelId"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid novel ID")
		return
	}

	page, size, orderBy, dir := pagingParams(c)

	result, err := h.svc.GetNovelReadingHistory(uid, novelID, page, size, orderBy, dir)
	if err != nil {
		resp.Fail(c, http.StatusNotFound, err.Error())
		return
	}

	resp.OK(c, "Novel reading history retrieved successfully", result)
}

// POST /api/reading-history/novel/:novelId
// Update reading progress
func (h *ReadingHistoryHandler) UpdateReadingProgress(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		resp.Fail(c, http.StatusUnauthorized, "User not authenticated")
		return
	}

	uid, err := uuid.Parse(userID.(string))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid user ID")
		return
	}

	novelID, err := uuid.Parse(c.Param("novelId"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid novel ID")
		return
	}

	lastReadChapterIndexStr := c.Query("lastReadChapterIndex")
	if lastReadChapterIndexStr == "" {
		resp.Fail(c, http.StatusBadRequest, "lastReadChapterIndex parameter is required")
		return
	}

	lastReadChapterIndex, err := strconv.Atoi(lastReadChapterIndexStr)
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid lastReadChapterIndex")
		return
	}

	dto, err := h.svc.UpdateReadingProgress(uid, novelID, lastReadChapterIndex)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}

	resp.OK(c, "Reading progress updated", dto)
}

// GET /api/reading-history/novel/:novelId/last-read
// Get last read chapter for a novel
func (h *ReadingHistoryHandler) GetLastReadChapter(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		resp.Fail(c, http.StatusUnauthorized, "User not authenticated")
		return
	}

	uid, err := uuid.Parse(userID.(string))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid user ID")
		return
	}

	novelID, err := uuid.Parse(c.Param("novelId"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid novel ID")
		return
	}

	dto, err := h.svc.GetLastReadChapter(uid, novelID)
	if err != nil {
		resp.Fail(c, http.StatusNotFound, err.Error())
		return
	}

	resp.OK(c, "Last read chapter retrieved successfully", dto)
}

// DELETE /api/reading-history/:id
// Delete a specific reading history entry
func (h *ReadingHistoryHandler) DeleteReadingHistory(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		resp.Fail(c, http.StatusUnauthorized, "User not authenticated")
		return
	}

	uid, err := uuid.Parse(userID.(string))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid user ID")
		return
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid reading history ID")
		return
	}

	err = h.svc.DeleteReadingHistory(uid, id)
	if err != nil {
		if err.Error() == "not authorized" {
			resp.Fail(c, http.StatusForbidden, err.Error())
		} else {
			resp.Fail(c, http.StatusNotFound, err.Error())
		}
		return
	}

	resp.OK[any](c, "Reading history deleted successfully", nil)
}

// DELETE /api/reading-history/clear
// Clear all reading history for the current user
func (h *ReadingHistoryHandler) ClearReadingHistory(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		resp.Fail(c, http.StatusUnauthorized, "User not authenticated")
		return
	}

	uid, err := uuid.Parse(userID.(string))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid user ID")
		return
	}

	err = h.svc.ClearReadingHistory(uid)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}

	resp.OK[any](c, "Reading history cleared successfully", nil)
}

// GET /api/reading-history/stats
// Get reading statistics for the current user
func (h *ReadingHistoryHandler) GetReadingStats(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		resp.Fail(c, http.StatusUnauthorized, "User not authenticated")
		return
	}

	uid, err := uuid.Parse(userID.(string))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid user ID")
		return
	}

	stats, err := h.svc.GetReadingStats(uid)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}

	resp.OK(c, "Reading statistics retrieved", stats)
}
