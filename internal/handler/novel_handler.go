package handler

import (
	"io"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/vippro67/novel-vip-backend-go/internal/dto"
	"github.com/vippro67/novel-vip-backend-go/internal/middleware"
	"github.com/vippro67/novel-vip-backend-go/internal/service"
	resp "github.com/vippro67/novel-vip-backend-go/pkg/response"
)

type NovelHandler struct {
	svc        *service.NovelService
	chapterSvc *service.ChapterService
	commentSvc service.CommentService
}

func NewNovelHandler(svc *service.NovelService, chapterSvc *service.ChapterService, commentSvc service.CommentService) *NovelHandler {
	return &NovelHandler{svc: svc, chapterSvc: chapterSvc, commentSvc: commentSvc}
}

// GET /api/novels
func (h *NovelHandler) GetAll(c *gin.Context) {
	page, size, orderBy, dir := pagingParams(c)
	result, err := h.svc.GetAll(page, size, orderBy, dir)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Novels retrieved successfully", result)
}

// GET /api/novels/:id
func (h *NovelHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid novel ID")
		return
	}
	novel, err := h.svc.GetByID(id)
	if err != nil {
		resp.Fail(c, http.StatusNotFound, "Novel not found")
		return
	}
	resp.OK(c, "Novel retrieved successfully", novel)
}

// GET /api/novels/slug/:slug
func (h *NovelHandler) GetBySlug(c *gin.Context) {
	novel, err := h.svc.GetBySlug(c.Param("slug"))
	if err != nil {
		resp.Fail(c, http.StatusNotFound, "Novel not found")
		return
	}
	resp.OK(c, "Novel retrieved successfully", novel)
}

// GET /api/novels/category/:id
func (h *NovelHandler) GetByCategory(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid category ID")
		return
	}
	page, size, orderBy, dir := pagingParams(c)
	result, err := h.svc.GetByCategory(id, page, size, orderBy, dir)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Novels retrieved successfully", result)
}

// GET /api/novels/genre/:id
func (h *NovelHandler) GetByGenre(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid genre ID")
		return
	}
	page, size, orderBy, dir := pagingParams(c)
	result, err := h.svc.GetByGenre(id, page, size, orderBy, dir)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Novels retrieved successfully", result)
}

// GET /api/novels/tag/:id
func (h *NovelHandler) GetByTag(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid tag ID")
		return
	}
	page, size, orderBy, dir := pagingParams(c)
	result, err := h.svc.GetByTag(id, page, size, orderBy, dir)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Novels retrieved successfully", result)
}

// GET /api/novels/status/:status
func (h *NovelHandler) GetByStatus(c *gin.Context) {
	page, size, orderBy, dir := pagingParams(c)
	result, err := h.svc.GetByStatus(c.Param("status"), page, size, orderBy, dir)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Novels retrieved successfully", result)
}

// GET /api/novels/search
func (h *NovelHandler) Search(c *gin.Context) {
	var req dto.NovelSearchRequest
	c.ShouldBindQuery(&req)
	page, size, orderBy, dir := pagingParams(c)
	result, err := h.svc.Search(req, page, size, orderBy, dir)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Novels retrieved successfully", result)
}

// GET /api/novels/hot
func (h *NovelHandler) GetHot(c *gin.Context) {
	page, size, _, _ := pagingParams(c)
	result, err := h.svc.GetHot(page, size)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Hot novels retrieved successfully", result)
}

// GET /api/novels/hot/stats
func (h *NovelHandler) GetHotStats(c *gin.Context) {
	resp.OK(c, "Hot novels stats retrieved successfully", h.svc.GetHotStats())
}

// GET /api/novels/top-rated
func (h *NovelHandler) GetTopRated(c *gin.Context) {
	page, size, _, _ := pagingParams(c)
	result, err := h.svc.GetTopRated(page, size)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Top rated novels retrieved successfully", result)
}

// GET /api/novels/top-rated/stats
func (h *NovelHandler) GetTopRatedStats(c *gin.Context) {
	resp.OK(c, "Top rated novels stats retrieved successfully", h.svc.GetTopRatedStats())
}

// GET /api/novels/latest-updates
func (h *NovelHandler) GetLatestUpdated(c *gin.Context) {
	page, size, _, _ := pagingParams(c)
	result, err := h.svc.GetLatestUpdated(page, size)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Latest updated novels retrieved successfully", result)
}

// GET /api/novels/latest-updates/stats
func (h *NovelHandler) GetLatestUpdatesStats(c *gin.Context) {
	resp.OK(c, "Latest updated novels stats retrieved successfully", h.svc.GetLatestUpdatesStats())
}

// GET /api/novels/suggest?q=...&limit=8
func (h *NovelHandler) Suggest(c *gin.Context) {
	q := c.Query("q")
	if q == "" {
		c.JSON(http.StatusOK, []dto.SearchSuggestion{})
		return
	}
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "8"))
	if limit < 1 {
		limit = 1
	}
	if limit > 20 {
		limit = 20
	}
	suggestions, err := h.svc.Suggest(q, limit)
	if err != nil {
		c.JSON(http.StatusOK, []dto.SearchSuggestion{})
		return
	}
	c.JSON(http.StatusOK, suggestions)
}

// POST /api/novels
func (h *NovelHandler) Create(c *gin.Context) {
	userID, ok := middleware.GetCurrentUserID(c)
	if !ok {
		resp.Fail(c, http.StatusUnauthorized, "Authentication required")
		return
	}
	var req dto.NovelCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	novel, err := h.svc.Create(req, userID)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Novel created successfully", novel)
}

// PUT /api/novels/:id
func (h *NovelHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid novel ID")
		return
	}
	var req dto.NovelCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	novel, err := h.svc.Update(id, req)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Novel updated successfully", novel)
}

// PUT /api/novels/:id/cover  (multipart)
func (h *NovelHandler) UpdateCover(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid novel ID")
		return
	}
	file, err := c.FormFile("coverImage")
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Cover image file is required")
		return
	}
	f, err := file.Open()
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, "Failed to open file")
		return
	}
	defer f.Close()
	data, err := io.ReadAll(f)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, "Failed to read file")
		return
	}

	novel, err := h.svc.UpdateCover(id, data, file.Filename, file.Header.Get("Content-Type"))
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, "Failed to update cover: "+err.Error())
		return
	}
	resp.OK(c, "Novel cover image updated successfully", novel)
}

// DELETE /api/novels/:id
func (h *NovelHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid novel ID")
		return
	}
	if err := h.svc.Delete(id); err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK[any](c, "Novel deleted successfully", nil)
}

// PUT /api/novels/:id/rating
func (h *NovelHandler) UpdateRating(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid novel ID")
		return
	}
	ratingStr := c.Query("rating")
	rating, _ := strconv.Atoi(ratingStr)
	novel, err := h.svc.UpdateRating(id, rating)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Novel rating updated successfully", novel)
}

// POST /api/novels/import-epub  (multipart)
func (h *NovelHandler) ImportEpub(c *gin.Context) {
	userID, ok := middleware.GetCurrentUserID(c)
	if !ok {
		resp.Fail(c, http.StatusUnauthorized, "Authentication required")
		return
	}

	file, err := c.FormFile("epub")
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "EPUB file is required")
		return
	}
	slug := c.PostForm("slug")
	if slug == "" {
		resp.Fail(c, http.StatusBadRequest, "slug is required")
		return
	}
	status := c.DefaultPostForm("status", "ongoing")

	f, _ := file.Open()
	defer f.Close()
	data, _ := io.ReadAll(f)

	novel, err := h.svc.CreateFromEpub(data, slug, status, userID, h.chapterSvc)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, "EPUB import failed: "+err.Error())
		return
	}
	resp.OK(c, "EPUB imported successfully", novel)
}

// POST /api/novels/:id/import-epub  (multipart)
func (h *NovelHandler) AddChaptersFromEpub(c *gin.Context) {
	// Similar to ImportEpub but for adding chapters to an existing novel
	// Implementation omitted for brevity – follows same pattern as ImportEpub
	resp.Fail(c, http.StatusNotImplemented, "Not implemented yet")
}

// GET /api/novels/:id/chapters
func (h *NovelHandler) GetChapters(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid novel ID")
		return
	}
	page, size, orderBy, dir := pagingParams(c)
	result, err := h.chapterSvc.GetByNovel(id, page, size, orderBy, dir)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Chapters retrieved successfully", result)
}

// GET /api/novels/:id/views
func (h *NovelHandler) GetViewStats(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid novel ID")
		return
	}
	data, err := h.svc.GetViewStats(id)
	if err != nil {
		resp.Fail(c, http.StatusNotFound, "Novel not found")
		return
	}
	resp.OK(c, "Novel view stats retrieved successfully", data)
}

// GET /api/novels/:novelId/comments
func (h *NovelHandler) GetComments(c *gin.Context) {
	novelID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid novel ID")
		return
	}
	page, size, _, _ := pagingParams(c)
	data, err := h.commentSvc.GetNovelComments(novelID, page, size)
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	resp.OK(c, "Comments retrieved successfully", data)
}

// POST /api/novels/reindex
func (h *NovelHandler) ReindexAll(c *gin.Context) {
	count, err := h.svc.ReindexAll()
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Novels reindexed successfully", gin.H{"chaptersReindexed": count})
}

// ─── helpers ──────────────────────────────────────────────────────────────────

func pagingParams(c *gin.Context) (page, size int, orderBy, dir string) {
	page, _ = strconv.Atoi(c.DefaultQuery("page", "0"))
	size, _ = strconv.Atoi(c.DefaultQuery("size", "10"))
	orderBy = c.DefaultQuery("sortBy", "updated_at")
	dir = c.DefaultQuery("sortDir", "desc")
	if page < 0 {
		page = 0
	}
	if size < 1 || size > 100 {
		size = 10
	}
	return
}
