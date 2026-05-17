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

type UserHandler struct {
	svc     service.UserService
	authSvc *service.AuthService
}

func NewUserHandler(svc service.UserService, authSvc *service.AuthService) *UserHandler {
	return &UserHandler{svc: svc, authSvc: authSvc}
}

// GET /api/users
func (h *UserHandler) GetAllUsers(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "0"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	sortBy := c.DefaultQuery("sortBy", "id")
	sortDir := c.DefaultQuery("sortDir", "asc")

	result, err := h.svc.GetAllUsers(page, size, sortBy, sortDir)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Users retrieved successfully", result)
}

// GET /api/users/profile
func (h *UserHandler) GetUserProfile(c *gin.Context) {
	userID, ok := middleware.GetCurrentUserID(c)
	if !ok {
		resp.Fail(c, http.StatusUnauthorized, "Not authenticated")
		return
	}

	user, err := h.svc.GetUserProfile(userID)
	if err != nil {
		resp.Fail(c, http.StatusNotFound, "User not found")
		return
	}
	resp.OK(c, "User profile retrieved successfully", user)
}

// PUT /api/users/profile
func (h *UserHandler) UpdateUserProfile(c *gin.Context) {
	userID, ok := middleware.GetCurrentUserID(c)
	if !ok {
		resp.Fail(c, http.StatusUnauthorized, "Not authenticated")
		return
	}

	var req dto.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid input")
		return
	}

	user, err := h.svc.UpdateUserProfile(userID, req)
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	resp.OK(c, "User profile updated successfully", user)
}

// PUT /api/users/change-password
func (h *UserHandler) ChangePassword(c *gin.Context) {
	userID, ok := middleware.GetCurrentUserID(c)
	if !ok {
		resp.Fail(c, http.StatusUnauthorized, "Not authenticated")
		return
	}

	var req dto.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid password format")
		return
	}

	if err := (*h.authSvc).ChangePassword(userID, req); err != nil {
		switch err.Error() {
		case "invalid_old_password":
			resp.Fail(c, http.StatusBadRequest, "Old password is incorrect")
		case "password_mismatch":
			resp.Fail(c, http.StatusBadRequest, "New password and confirm password do not match")
		default:
			resp.Fail(c, http.StatusBadRequest, err.Error())
		}
		return
	}
	resp.OK[any](c, "Password changed successfully", nil)
}

// GET /api/users/search
func (h *UserHandler) SearchUsers(c *gin.Context) {
	var req dto.UserSearchRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid search criteria")
		return
	}

	// Default values if not provided
	if req.Size == 0 {
		req.Size = 10
	}
	if req.SortBy == "" {
		req.SortBy = "id"
	}
	if req.SortDir == "" {
		req.SortDir = "asc"
	}

	result, err := h.svc.SearchUsers(req)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Users retrieved successfully", result)
}

// GET /api/users/:id
func (h *UserHandler) GetUserById(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid user ID")
		return
	}

	user, err := h.svc.GetUserProfile(id)
	if err != nil {
		resp.Fail(c, http.StatusNotFound, "User not found")
		return
	}
	resp.OK(c, "User retrieved successfully", user)
}

// PUT /api/users/:id/roles
func (h *UserHandler) UpdateUserRoles(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid user ID")
		return
	}

	var roles []string
	if err := c.ShouldBindJSON(&roles); err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid role data")
		return
	}

	updatedUser, err := h.svc.UpdateUserRoles(id, roles)
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	resp.OK(c, "User roles updated successfully", updatedUser)
}

// DELETE /api/users/:id
func (h *UserHandler) DeleteUser(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid user ID")
		return
	}

	if err := h.svc.DeleteUser(id); err != nil {
		resp.Fail(c, http.StatusNotFound, err.Error())
		return
	}
	resp.OK[any](c, "User deleted successfully", nil)
}
