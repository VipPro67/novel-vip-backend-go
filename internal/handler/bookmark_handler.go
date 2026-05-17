package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/vippro67/novel-vip-backend-go/internal/dto"
	"github.com/vippro67/novel-vip-backend-go/internal/middleware"
	"github.com/vippro67/novel-vip-backend-go/internal/service"
	resp "github.com/vippro67/novel-vip-backend-go/pkg/response"
)

type BookmarkHandler struct {
	svc service.BookmarkService
}

func NewBookmarkHandler(svc service.BookmarkService) *BookmarkHandler {
	return &BookmarkHandler{svc: svc}
}

// GET /api/bookmarks
func (h *BookmarkHandler) GetUserBookmarks(c *gin.Context) {
	userID, ok := middleware.GetCurrentUserID(c)
	if !ok {
		resp.Fail(c, http.StatusUnauthorized, "Not authenticated")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "0"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	bookmarks, err := h.svc.GetUserBookmarks(userID, page, size)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Bookmarks retrieved successfully", bookmarks)
}

// GET /api/bookmarks/novel/:novelId
func (h *BookmarkHandler) GetNovelBookmarks(c *gin.Context) {
	novelID, err := uuid.Parse(c.Param("novelId"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid novel ID")
		return
	}

	bookmarks, err := h.svc.GetNovelBookmarks(novelID)
	if err != nil {
		switch err.Error() {
		case "novel not found":
			resp.Fail(c, http.StatusNotFound, err.Error())
		default:
			resp.Fail(c, http.StatusInternalServerError, err.Error())
		}
		return
	}
	resp.OK(c, "Bookmarks retrieved successfully", bookmarks)
}

// POST /api/bookmarks
func (h *BookmarkHandler) CreateBookmark(c *gin.Context) {
	userID, ok := middleware.GetCurrentUserID(c)
	if !ok {
		resp.Fail(c, http.StatusUnauthorized, "Not authenticated")
		return
	}

	var req dto.BookmarkCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid bookmark data")
		return
	}

	bookmark, err := h.svc.CreateBookmark(userID, req)
	if err != nil {
		switch err.Error() {
		case "user not found", "novel not found", "chapter not found":
			resp.Fail(c, http.StatusNotFound, err.Error())
		default:
			resp.Fail(c, http.StatusInternalServerError, err.Error())
		}
		return
	}
	resp.OK(c, "Bookmark created successfully", bookmark)
}

// PUT /api/bookmarks/:id
func (h *BookmarkHandler) UpdateBookmark(c *gin.Context) {
	if _, ok := middleware.GetCurrentUserID(c); !ok {
		resp.Fail(c, http.StatusUnauthorized, "Not authenticated")
		return
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid bookmark ID")
		return
	}

	var req dto.BookmarkUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid bookmark data")
		return
	}

	bookmark, err := h.svc.UpdateBookmark(id, req)
	if err != nil {
		switch err.Error() {
		case "bookmark not found":
			resp.Fail(c, http.StatusNotFound, err.Error())
		default:
			resp.Fail(c, http.StatusInternalServerError, err.Error())
		}
		return
	}
	resp.OK(c, "Bookmark updated successfully", bookmark)
}

// DELETE /api/bookmarks/:id
func (h *BookmarkHandler) DeleteBookmark(c *gin.Context) {
	if _, ok := middleware.GetCurrentUserID(c); !ok {
		resp.Fail(c, http.StatusUnauthorized, "Not authenticated")
		return
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid bookmark ID")
		return
	}

	if err := h.svc.DeleteBookmark(id); err != nil {
		switch err.Error() {
		case "bookmark not found":
			resp.Fail(c, http.StatusNotFound, err.Error())
		default:
			resp.Fail(c, http.StatusInternalServerError, err.Error())
		}
		return
	}
	resp.OK[any](c, "Bookmark deleted successfully", nil)
}
