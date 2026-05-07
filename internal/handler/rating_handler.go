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

type RatingHandler struct {
	svc service.RatingService
}

func NewRatingHandler(svc service.RatingService) *RatingHandler {
	return &RatingHandler{svc: svc}
}

// GET /api/ratings/novel/:novelId
func (h *RatingHandler) GetNovelRatings(c *gin.Context) {
	novelID, err := uuid.Parse(c.Param("novelId"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid novel ID")
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "0"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))

	result, err := h.svc.GetNovelRatings(novelID, page, size)
	if err != nil {
		resp.Fail(c, http.StatusNotFound, err.Error())
		return
	}
	resp.OK(c, "Ratings retrieved successfully", result)
}

// POST /api/ratings/novel/:novelId
func (h *RatingHandler) RateNovel(c *gin.Context) {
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

	var req dto.RatingCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid rating data")
		return
	}

	rating, err := h.svc.RateNovel(userID, novelID, &req)
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	resp.OK(c, "Rating submitted successfully", rating)
}

// GET /api/ratings/novel/:novelId/user
func (h *RatingHandler) GetUserRating(c *gin.Context) {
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

	rating, err := h.svc.GetUserRating(novelID, userID)
	if err != nil {
		resp.Fail(c, http.StatusNotFound, "Rating not found")
		return
	}
	resp.OK(c, "Rating retrieved successfully", rating)
}

// DELETE /api/ratings/novel/:novelId
func (h *RatingHandler) DeleteRating(c *gin.Context) {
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
	err = h.svc.DeleteRating(novelID, userID)
	if err != nil {
		resp.Fail(c, http.StatusNotFound, "Rating not found")
		return
	}
	resp.OK[any](c, "Rating deleted successfully", nil)
}

// GET /api/ratings/novel/:novelId/stats
func (h *RatingHandler) GetRatingStats(c *gin.Context) {
	novelID, err := uuid.Parse(c.Param("novelId"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid novel ID")
		return
	}
	stats, err := h.svc.GetRatingStats(novelID)
	if err != nil {
		resp.Fail(c, http.StatusNotFound, "Novel not found")
		return
	}
	resp.OK(c, "Rating statistics retrieved successfully", stats)
}

// GET /api/ratings/novel/:novelId/summary
func (h *RatingHandler) GetRatingSummary(c *gin.Context) {
	novelID, err := uuid.Parse(c.Param("novelId"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid novel ID")
		return
	}
	summary, err := h.svc.GetRatingSummary(novelID)
	if err != nil {
		resp.Fail(c, http.StatusNotFound, "Novel not found")
		return
	}
	
	// Add userRating if authenticated
	if userID, ok := middleware.GetCurrentUserID(c); ok {
		userRating, _ := h.svc.GetUserRating(novelID, userID)
		summary.UserRating = userRating
	}

	resp.OK(c, "Rating summary retrieved successfully", summary)
}

// PUT /api/ratings/:id
func (h *RatingHandler) UpdateRating(c *gin.Context) {
	userID, ok := middleware.GetCurrentUserID(c)
	if !ok {
		resp.Fail(c, http.StatusUnauthorized, "Not authenticated")
		return
	}
	ratingID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid rating ID")
		return
	}

	var req dto.RatingUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid rating value")
		return
	}

	rating, err := h.svc.UpdateRating(ratingID, userID, &req)
	if err != nil {
		resp.Fail(c, http.StatusNotFound, err.Error())
		return
	}
	resp.OK(c, "Rating updated successfully", rating)
}

// GET /api/ratings/user/:userId
func (h *RatingHandler) GetUserRatings(c *gin.Context) {
	userID, err := uuid.Parse(c.Param("userId"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid user ID")
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "0"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))

	result, err := h.svc.GetUserRatings(userID, page, size)
	if err != nil {
		resp.Fail(c, http.StatusNotFound, "User not found")
		return
	}
	resp.OK(c, "User ratings retrieved successfully", result)
}

// GET /api/ratings/novel/:novelId/user/:userId
func (h *RatingHandler) GetUserNovelRating(c *gin.Context) {
	novelID, err := uuid.Parse(c.Param("novelId"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid novel ID")
		return
	}
	userID, err := uuid.Parse(c.Param("userId"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid user ID")
		return
	}

	rating, err := h.svc.GetUserNovelRating(novelID, userID)
	if err != nil {
		resp.Fail(c, http.StatusNotFound, "Rating not found")
		return
	}
	resp.OK(c, "Rating retrieved successfully", rating)
}

// GET /api/ratings/novel/:novelId/distribution
func (h *RatingHandler) GetRatingDistribution(c *gin.Context) {
	novelID, err := uuid.Parse(c.Param("novelId"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid novel ID")
		return
	}
	dist, err := h.svc.GetRatingDistribution(novelID)
	if err != nil {
		resp.Fail(c, http.StatusNotFound, "Novel not found")
		return
	}
	resp.OK(c, "Rating distribution retrieved successfully", dist)
}
