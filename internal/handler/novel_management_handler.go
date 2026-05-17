package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/vippro67/novel-vip-backend-go/internal/dto"
	"github.com/vippro67/novel-vip-backend-go/internal/service"
	resp "github.com/vippro67/novel-vip-backend-go/pkg/response"
)

type NovelManagementHandler struct {
	svc *service.NovelManagementService
}

func NewNovelManagementHandler(svc *service.NovelManagementService) *NovelManagementHandler {
	return &NovelManagementHandler{svc: svc}
}

func (h *NovelManagementHandler) GetAllCategories(c *gin.Context) {
	categories, err := h.svc.GetAllCategories()
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Categories retrieved successfully", categories)
}

func (h *NovelManagementHandler) CreateCategory(c *gin.Context) {
	var req dto.CategoryDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	category, err := h.svc.CreateCategory(req)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Category created successfully", category)
}

func (h *NovelManagementHandler) UpdateCategory(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid category ID")
		return
	}
	var req dto.CategoryDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	category, err := h.svc.UpdateCategory(id, req)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Category updated successfully", category)
}

func (h *NovelManagementHandler) DeleteCategory(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid category ID")
		return
	}
	if err := h.svc.DeleteCategory(id); err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK[any](c, "Category deleted successfully", nil)
}

func (h *NovelManagementHandler) GetAllGenres(c *gin.Context) {
	genres, err := h.svc.GetAllGenres()
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Genres retrieved successfully", genres)
}

func (h *NovelManagementHandler) CreateGenre(c *gin.Context) {
	var req dto.GenreDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	genre, err := h.svc.CreateGenre(req)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Genre created successfully", genre)
}

func (h *NovelManagementHandler) UpdateGenre(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid genre ID")
		return
	}
	var req dto.GenreDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	genre, err := h.svc.UpdateGenre(id, req)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Genre updated successfully", genre)
}

func (h *NovelManagementHandler) DeleteGenre(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid genre ID")
		return
	}
	if err := h.svc.DeleteGenre(id); err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK[any](c, "Genre deleted successfully", nil)
}

func (h *NovelManagementHandler) GetAllTags(c *gin.Context) {
	tags, err := h.svc.GetAllTags()
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Tags retrieved successfully", tags)
}

func (h *NovelManagementHandler) CreateTag(c *gin.Context) {
	var req dto.TagDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	tag, err := h.svc.CreateTag(req)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Tag created successfully", tag)
}

func (h *NovelManagementHandler) UpdateTag(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid tag ID")
		return
	}
	var req dto.TagDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	tag, err := h.svc.UpdateTag(id, req)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Tag updated successfully", tag)
}

func (h *NovelManagementHandler) DeleteTag(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid tag ID")
		return
	}
	if err := h.svc.DeleteTag(id); err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK[any](c, "Tag deleted successfully", nil)
}
