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

type CommentHandler struct {
	svc service.CommentService
}

func NewCommentHandler(svc service.CommentService) *CommentHandler {
	return &CommentHandler{svc: svc}
}

// GET /api/comments/novel/:novelId
func (h *CommentHandler) GetNovelComments(c *gin.Context) {
	novelID, err := uuid.Parse(c.Param("novelId"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid novel ID")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "0"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	comments, err := h.svc.GetNovelComments(novelID, page, size)
	if err != nil {
		switch err.Error() {
		case "novel not found":
			resp.Fail(c, http.StatusNotFound, err.Error())
		default:
			resp.Fail(c, http.StatusInternalServerError, err.Error())
		}
		return
	}
	resp.OK(c, "Comments retrieved successfully", comments)
}

// GET /api/comments/chapter/:chapterId
func (h *CommentHandler) GetChapterComments(c *gin.Context) {
	chapterID, err := uuid.Parse(c.Param("chapterId"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid chapter ID")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "0"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	comments, err := h.svc.GetChapterComments(chapterID, page, size)
	if err != nil {
		switch err.Error() {
		case "chapter not found":
			resp.Fail(c, http.StatusNotFound, err.Error())
		default:
			resp.Fail(c, http.StatusInternalServerError, err.Error())
		}
		return
	}
	resp.OK(c, "Comments retrieved successfully", comments)
}

// GET /api/comments/user/:userId
func (h *CommentHandler) GetUserComments(c *gin.Context) {
	userID, err := uuid.Parse(c.Param("userId"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid user ID")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "0"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	comments, err := h.svc.GetUserComments(userID, page, size)
	if err != nil {
		switch err.Error() {
		case "user not found":
			resp.Fail(c, http.StatusNotFound, err.Error())
		default:
			resp.Fail(c, http.StatusInternalServerError, err.Error())
		}
		return
	}
	resp.OK(c, "Comments retrieved successfully", comments)
}

// POST /api/comments
func (h *CommentHandler) AddComment(c *gin.Context) {
	userID, ok := middleware.GetCurrentUserID(c)
	if !ok {
		resp.Fail(c, http.StatusUnauthorized, "Not authenticated")
		return
	}

	var req dto.CommentCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid comment data")
		return
	}

	comment, err := h.svc.AddComment(userID, req)
	if err != nil {
		switch err.Error() {
		case "user not found", "novel not found", "chapter not found", "comment not found":
			resp.Fail(c, http.StatusNotFound, err.Error())
		default:
			resp.Fail(c, http.StatusInternalServerError, err.Error())
		}
		return
	}
	resp.OK(c, "Comment added successfully", comment)
}

// PUT /api/comments/:id
func (h *CommentHandler) UpdateComment(c *gin.Context) {
	userID, ok := middleware.GetCurrentUserID(c)
	if !ok {
		resp.Fail(c, http.StatusUnauthorized, "Not authenticated")
		return
	}

	commentID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid comment ID")
		return
	}

	var req dto.CommentUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid comment data")
		return
	}

	comment, err := h.svc.UpdateComment(commentID, userID, req)
	if err != nil {
		switch err.Error() {
		case "comment not found":
			resp.Fail(c, http.StatusNotFound, err.Error())
		case "not authorized":
			resp.Fail(c, http.StatusForbidden, "You do not have permission to edit this comment")
		default:
			resp.Fail(c, http.StatusInternalServerError, err.Error())
		}
		return
	}
	resp.OK(c, "Comment updated successfully", comment)
}

// DELETE /api/comments/:id
func (h *CommentHandler) DeleteComment(c *gin.Context) {
	userID, ok := middleware.GetCurrentUserID(c)
	if !ok {
		resp.Fail(c, http.StatusUnauthorized, "Not authenticated")
		return
	}

	commentID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid comment ID")
		return
	}

	if err := h.svc.DeleteComment(commentID, userID); err != nil {
		switch err.Error() {
		case "comment not found":
			resp.Fail(c, http.StatusNotFound, err.Error())
		case "not authorized":
			resp.Fail(c, http.StatusForbidden, "You do not have permission to delete this comment")
		default:
			resp.Fail(c, http.StatusInternalServerError, err.Error())
		}
		return
	}
	resp.OK[any](c, "Comment deleted successfully", nil)
}

// GET /api/comments/:commentId/replies
func (h *CommentHandler) GetReplies(c *gin.Context) {
	commentID, err := uuid.Parse(c.Param("commentId"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid comment ID")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "0"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	comments, err := h.svc.GetCommentReplies(commentID, page, size)
	if err != nil {
		switch err.Error() {
		case "comment not found":
			resp.Fail(c, http.StatusNotFound, err.Error())
		default:
			resp.Fail(c, http.StatusInternalServerError, err.Error())
		}
		return
	}
	resp.OK(c, "Replies retrieved successfully", comments)
}
