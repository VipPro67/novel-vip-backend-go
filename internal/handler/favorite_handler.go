package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/vippro67/novel-vip-backend-go/internal/middleware"
	"github.com/vippro67/novel-vip-backend-go/internal/service"
	resp "github.com/vippro67/novel-vip-backend-go/pkg/response"
)

type FavoriteHandler struct {
	svc service.FavoriteService
}

func NewFavoriteHandler(svc service.FavoriteService) *FavoriteHandler {
	return &FavoriteHandler{svc: svc}
}

// GET /api/favorites
func (h *FavoriteHandler) GetUserFavorites(c *gin.Context) {
	userID, ok := middleware.GetCurrentUserID(c)
	if !ok {
		resp.Fail(c, http.StatusUnauthorized, "Not authenticated")
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "0"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))

	result, err := h.svc.GetUserFavorites(userID, page, size)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Favorites retrieved successfully", result)
}

// POST /api/favorites/:novelId
func (h *FavoriteHandler) AddToFavorites(c *gin.Context) {
	userID, ok := middleware.GetCurrentUserID(c)
	if !ok {
		resp.Fail(c, http.StatusUnauthorized, "Not authenticated")
		return
	}
	novelID, err := uuid.Parse(c.Param("novelId"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid novel ID")
		return
	}
	err = h.svc.AddToFavorites(userID, novelID)
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	resp.OK[any](c, "Novel added to favorites", nil)
}

// DELETE /api/favorites/:novelId
func (h *FavoriteHandler) RemoveFromFavorites(c *gin.Context) {
	userID, ok := middleware.GetCurrentUserID(c)
	if !ok {
		resp.Fail(c, http.StatusUnauthorized, "Not authenticated")
		return
	}
	novelID, err := uuid.Parse(c.Param("novelId"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid novel ID")
		return
	}
	err = h.svc.RemoveFromFavorites(userID, novelID)
	if err != nil {
		resp.Fail(c, http.StatusNotFound, err.Error())
		return
	}
	resp.OK[any](c, "Novel removed from favorites", nil)
}

// GET /api/favorites/:novelId/status
func (h *FavoriteHandler) CheckFavoriteStatus(c *gin.Context) {
	userID, ok := middleware.GetCurrentUserID(c)
	if !ok {
		resp.Fail(c, http.StatusUnauthorized, "Not authenticated")
		return
	}
	novelID, err := uuid.Parse(c.Param("novelId"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid novel ID")
		return
	}
	isFav := h.svc.IsFavorite(userID, novelID)
	resp.OK(c, "Favorite status retrieved", isFav)
}

// GET /api/favorites/:novelId/count
func (h *FavoriteHandler) GetFavoriteCount(c *gin.Context) {
	novelID, err := uuid.Parse(c.Param("novelId"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid novel ID")
		return
	}
	count := h.svc.GetFavoriteCount(novelID)
	resp.OK(c, "Favorite count retrieved", count)
}
