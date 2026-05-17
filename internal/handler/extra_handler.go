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

type RecommendationHandler struct {
	svc *service.RecommendationService
}

func NewRecommendationHandler(svc *service.RecommendationService) *RecommendationHandler {
	return &RecommendationHandler{svc: svc}
}

func (h *RecommendationHandler) GetPersonalized(c *gin.Context) {
	userID, ok := middleware.GetCurrentUserID(c)
	if !ok {
		resp.Fail(c, http.StatusUnauthorized, "Not authenticated")
		return
	}
	page, size, _, _ := pagingParams(c)
	data, err := h.svc.GetPersonalized(userID, page, size)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Recommendations retrieved successfully", data)
}

func (h *RecommendationHandler) GetSimilar(c *gin.Context) {
	novelID, err := uuid.Parse(c.Param("novelId"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid novel ID")
		return
	}
	page, size, _, _ := pagingParams(c)
	data, err := h.svc.GetSimilar(novelID, page, size)
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	resp.OK(c, "Similar novels retrieved successfully", data)
}

func (h *RecommendationHandler) GetPopular(c *gin.Context) {
	page, size, _, _ := pagingParams(c)
	data, err := h.svc.GetPopular(page, size)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Popular novels retrieved successfully", data)
}

type GamificationHandler struct{ svc *service.GamificationService }

func NewGamificationHandler(svc *service.GamificationService) *GamificationHandler {
	return &GamificationHandler{svc: svc}
}

func (h *GamificationHandler) GetProfile(c *gin.Context) {
	userID, ok := middleware.GetCurrentUserID(c)
	if !ok {
		resp.Fail(c, http.StatusUnauthorized, "Not authenticated")
		return
	}
	data, err := h.svc.GetProfile(userID)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Fetched profile", data)
}

func (h *GamificationHandler) AddPoints(c *gin.Context) {
	points, err := strconv.Atoi(c.Query("points"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid points value")
		return
	}
	userID, ok := middleware.GetCurrentUserID(c)
	if !ok {
		resp.Fail(c, http.StatusUnauthorized, "Not authenticated")
		return
	}
	if raw := c.Query("userId"); raw != "" {
		if parsed, err := uuid.Parse(raw); err == nil {
			userID = parsed
		}
	}
	if err := h.svc.AddPoints(userID, points); err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	resp.OK[any](c, "Points added", nil)
}
