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

type ChapterHandler struct {
	svc *service.ChapterService
}

func NewChapterHandler(svc *service.ChapterService) *ChapterHandler {
	return &ChapterHandler{svc: svc}
}

// GET /api/chapters/:id
func (h *ChapterHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid chapter ID")
		return
	}
	chapter, err := h.svc.GetDetailByID(id)
	if err != nil {
		resp.Fail(c, http.StatusNotFound, "Chapter not found")
		return
	}
	resp.OK(c, "Chapter retrieved successfully", chapter)
}

// GET /api/chapters/novel/:novelId
func (h *ChapterHandler) GetByNovelID(c *gin.Context) {
	novelID, err := uuid.Parse(c.Param("novelId"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid novel ID")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "0"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "50"))
	sortBy := c.DefaultQuery("sortBy", "chapterNumber")
	sortDir := c.DefaultQuery("sortDir", "asc")

	result, err := h.svc.GetByNovelID(novelID, page, size, sortBy, sortDir)
	if err != nil {
		resp.Fail(c, http.StatusNotFound, "Chapters not found")
		return
	}
	resp.OK(c, "Chapters retrieved successfully", result)
}

// GET /api/chapters/novel/:novelId/chapter/:chapterNumber
func (h *ChapterHandler) GetByNumber(c *gin.Context) {
	novelID, err := uuid.Parse(c.Param("novelId"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid novel ID")
		return
	}
	num, err := strconv.Atoi(c.Param("chapterNumber"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid chapter number")
		return
	}
	chapter, err := h.svc.GetByNovelAndNumber(novelID, num)
	if err != nil {
		resp.Fail(c, http.StatusNotFound, "Chapter not found")
		return
	}
	resp.OK(c, "Chapter retrieved successfully", chapter)
}

// POST /api/chapters
func (h *ChapterHandler) Create(c *gin.Context) {
	var req dto.CreateChapterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}

	// Get author ID from context (set by JWTAuth middleware)
	authorIDRaw, _ := c.Get("userID")
	authorID, _ := authorIDRaw.(uuid.UUID)

	chapter, err := h.svc.Create(req, authorID)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Chapter created successfully", chapter)
}

// PUT /api/chapters/:id/info
func (h *ChapterHandler) UpdateInfo(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid chapter ID")
		return
	}
	var req dto.UpdateChapterInfoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	chapter, err := h.svc.UpdateInfo(id, req)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Chapter updated successfully", chapter)
}

// PUT /api/chapters/:id/content
func (h *ChapterHandler) UpdateContent(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid chapter ID")
		return
	}
	var req dto.UpdateChapterContentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	chapter, err := h.svc.UpdateContent(id, req)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Chapter content updated successfully", chapter)
}

// DELETE /api/chapters/:id
func (h *ChapterHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid chapter ID")
		return
	}
	if err := h.svc.Delete(id); err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK[any](c, "Chapter deleted successfully", nil)
}

// GET /api/chapters/novel/slug/:slug/chapter/:chapterNumber
func (h *ChapterHandler) GetByNumberSlug(c *gin.Context) {
	slug := c.Param("slug")
	num, err := strconv.Atoi(c.Param("chapterNumber"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid chapter number")
		return
	}
	chapter, err := h.svc.GetByNovelSlugAndNumber(slug, num)
	if err != nil {
		resp.Fail(c, http.StatusNotFound, "Chapter not found")
		return
	}
	resp.OK(c, "Chapter retrieved successfully", chapter)
}

// GET /api/chapters/:id/audio
func (h *ChapterHandler) CreateChapterAudio(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid chapter ID")
		return
	}
	userIDRaw, _ := c.Get("userID")
	userID, _ := userIDRaw.(uuid.UUID)

	chapter, err := h.svc.GetDetailByID(id)
	if err != nil {
		resp.Fail(c, http.StatusNotFound, "Chapter not found")
		return
	}

	queued, err := h.svc.EnqueueChapterAudio(id, userID)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	msg := "Chapter audio generation queued"
	if !queued {
		msg = "Chapter audio already available"
	}
	resp.OK(c, msg, chapter)
}

// POST /api/chapters/novel/:novelId/chapter/:chapterNumber/unlock
func (h *ChapterHandler) UnlockChapter(c *gin.Context) {
	novelID, err := uuid.Parse(c.Param("novelId"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid novel ID")
		return
	}
	num, err := strconv.Atoi(c.Param("chapterNumber"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid chapter number")
		return
	}
	userIDRaw, _ := c.Get("userID")
	userID, _ := userIDRaw.(uuid.UUID)

	chapter, err := h.svc.UnlockChapter(novelID, num, userID)
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	resp.OK(c, "Chapter unlocked successfully", chapter)
}

// GET /api/chapters/:id/json-metadata
func (h *ChapterHandler) GetJsonMetadata(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid chapter ID")
		return
	}
	meta, err := h.svc.GetChapterJsonMetadata(id)
	if err != nil {
		resp.Fail(c, http.StatusNotFound, err.Error())
		return
	}
	resp.OK(c, "JSON file metadata retrieved successfully", meta)
}

// GET /api/chapters/:id/audio-metadata
func (h *ChapterHandler) GetAudioMetadata(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid chapter ID")
		return
	}
	meta, err := h.svc.GetChapterAudioMetadata(id)
	if err != nil {
		resp.Fail(c, http.StatusNotFound, err.Error())
		return
	}
	resp.OK(c, "Audio file metadata retrieved successfully", meta)
}

// POST /api/chapters/novel/:novelId/reindex
func (h *ChapterHandler) ReindexChapterNumbers(c *gin.Context) {
	novelID, err := uuid.Parse(c.Param("novelId"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid novel ID")
		return
	}
	count, err := h.svc.ReindexChapterNumbers(novelID)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Chapters reindexed successfully", count)
}

// POST /api/chapters/upload
func (h *ChapterHandler) UploadOne(c *gin.Context) {
	novelIDStr := c.PostForm("novelId")
	novelID, err := uuid.Parse(novelIDStr)
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid novel ID")
		return
	}
	chapterNumberStr := c.PostForm("chapterNumber")
	chapterNumber, _ := strconv.Atoi(chapterNumberStr)
	title := c.PostForm("title")
	overwriteStr := c.DefaultPostForm("overwrite", "false")
	overwrite := overwriteStr == "true"

	file, err := c.FormFile("file")
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "File is required")
		return
	}
	f, _ := file.Open()
	defer f.Close()
	data := make([]byte, file.Size)
	f.Read(data)

	result, err := h.svc.UploadOneAdvanced(novelID, data, file.Filename, file.Header.Get("Content-Type"), chapterNumber, title, overwrite)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Processed", result)
}

// POST /api/chapters/upload/batch
func (h *ChapterHandler) UploadBatch(c *gin.Context) {
	novelIDStr := c.PostForm("novelId")
	novelID, err := uuid.Parse(novelIDStr)
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid novel ID")
		return
	}
	overwriteStr := c.DefaultPostForm("overwrite", "false")
	overwrite := overwriteStr == "true"

	form, _ := c.MultipartForm()
	files := form.File["files"]

	var parsedFiles []map[string]interface{}
	for _, file := range files {
		f, _ := file.Open()
		defer f.Close()
		data := make([]byte, file.Size)
		f.Read(data)
		parsedFiles = append(parsedFiles, map[string]interface{}{
			"data":        data,
			"fileName":    file.Filename,
			"contentType": file.Header.Get("Content-Type"),
		})
	}

	results, err := h.svc.UploadManyAdvanced(novelID, parsedFiles, overwrite)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Processed", results)
}
