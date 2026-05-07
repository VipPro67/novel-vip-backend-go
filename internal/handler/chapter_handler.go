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
	chapter, err := h.svc.GetByID(id)
	if err != nil {
		resp.Fail(c, http.StatusNotFound, "Chapter not found")
		return
	}
	resp.OK(c, "Chapter retrieved successfully", chapter)
}

// GET /api/chapters/novel/:novelId/number/:number
func (h *ChapterHandler) GetByNumber(c *gin.Context) {
	novelID, err := uuid.Parse(c.Param("novelId"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid novel ID")
		return
	}
	num, err := strconv.Atoi(c.Param("number"))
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
