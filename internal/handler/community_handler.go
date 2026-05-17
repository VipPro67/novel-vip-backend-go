package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/vippro67/novel-vip-backend-go/internal/dto"
	"github.com/vippro67/novel-vip-backend-go/internal/middleware"
	"github.com/vippro67/novel-vip-backend-go/internal/service"
	resp "github.com/vippro67/novel-vip-backend-go/pkg/response"
)

type GroupHandler struct{ svc *service.GroupService }

func NewGroupHandler(svc *service.GroupService) *GroupHandler { return &GroupHandler{svc: svc} }

func (h *GroupHandler) GetAll(c *gin.Context) {
	page, size, orderBy, dir := pagingParams(c)
	data, err := h.svc.GetAll(page, size, orderBy, dir)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Groups retrieved successfully", data)
}

func (h *GroupHandler) GetMine(c *gin.Context) {
	userID, ok := middleware.GetCurrentUserID(c)
	if !ok {
		resp.Fail(c, http.StatusUnauthorized, "Not authenticated")
		return
	}
	page, size, orderBy, dir := pagingParams(c)
	data, err := h.svc.GetMyGroups(userID, page, size, orderBy, dir)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "User's groups retrieved successfully", data)
}

func (h *GroupHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid group ID")
		return
	}
	data, err := h.svc.GetByID(id)
	if err != nil {
		resp.Fail(c, http.StatusNotFound, "Group not found")
		return
	}
	resp.OK(c, "Group retrieved successfully", data)
}

func (h *GroupHandler) Create(c *gin.Context) {
	userID, ok := middleware.GetCurrentUserID(c)
	if !ok {
		resp.Fail(c, http.StatusUnauthorized, "Not authenticated")
		return
	}
	var req dto.CreateGroupDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid request body")
		return
	}
	data, err := h.svc.Create(userID, req)
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	resp.OK(c, "Group created successfully", data)
}

func (h *GroupHandler) Update(c *gin.Context) {
	userID, ok := middleware.GetCurrentUserID(c)
	if !ok {
		resp.Fail(c, http.StatusUnauthorized, "Not authenticated")
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid group ID")
		return
	}
	var req dto.UpdateGroupDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid request body")
		return
	}
	data, err := h.svc.Update(userID, id, req)
	if err != nil {
		resp.Fail(c, http.StatusForbidden, err.Error())
		return
	}
	resp.OK(c, "Group updated successfully", data)
}

func (h *GroupHandler) Delete(c *gin.Context) {
	userID, ok := middleware.GetCurrentUserID(c)
	if !ok {
		resp.Fail(c, http.StatusUnauthorized, "Not authenticated")
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid group ID")
		return
	}
	if err := h.svc.Delete(userID, id); err != nil {
		resp.Fail(c, http.StatusForbidden, err.Error())
		return
	}
	resp.OK[any](c, "Group deleted successfully", nil)
}

func (h *GroupHandler) GetMembers(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid group ID")
		return
	}
	page, size, orderBy, dir := pagingParams(c)
	data, err := h.svc.GetMembers(id, page, size, orderBy, dir)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Group members retrieved successfully", data)
}

func (h *GroupHandler) AddMember(c *gin.Context) {
	currentUserID, ok := middleware.GetCurrentUserID(c)
	if !ok {
		resp.Fail(c, http.StatusUnauthorized, "Not authenticated")
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid group ID")
		return
	}
	var req dto.GroupMemberDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid request body")
		return
	}
	data, err := h.svc.AddMember(currentUserID, id, req)
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	resp.OK(c, "Group member added successfully", data)
}

func (h *GroupHandler) RemoveMember(c *gin.Context) {
	currentUserID, ok := middleware.GetCurrentUserID(c)
	if !ok {
		resp.Fail(c, http.StatusUnauthorized, "Not authenticated")
		return
	}
	groupID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid group ID")
		return
	}
	memberID, err := uuid.Parse(c.Param("memberId"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid member ID")
		return
	}
	if err := h.svc.RemoveMember(currentUserID, groupID, memberID); err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	resp.OK[any](c, "Group member removed successfully", nil)
}

func (h *GroupHandler) Leave(c *gin.Context) {
	currentUserID, ok := middleware.GetCurrentUserID(c)
	if !ok {
		resp.Fail(c, http.StatusUnauthorized, "Not authenticated")
		return
	}
	groupID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid group ID")
		return
	}
	if err := h.svc.Leave(currentUserID, groupID); err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	resp.OK[any](c, "Left group successfully", nil)
}

type MessageHandler struct{ svc *service.MessageService }

func NewMessageHandler(svc *service.MessageService) *MessageHandler { return &MessageHandler{svc: svc} }

func (h *MessageHandler) GetAll(c *gin.Context) {
	page, size, orderBy, dir := pagingParams(c)
	data, err := h.svc.GetAll(page, size, orderBy, dir)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Messages retrieved successfully", data)
}

func (h *MessageHandler) Search(c *gin.Context) {
	userID, ok := middleware.GetCurrentUserID(c)
	if !ok {
		resp.Fail(c, http.StatusUnauthorized, "Not authenticated")
		return
	}
	data, err := h.svc.Search(userID, c.Query("content"))
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Messages retrieved successfully", data)
}

func (h *MessageHandler) GetMyConversations(c *gin.Context) {
	userID, ok := middleware.GetCurrentUserID(c)
	if !ok {
		resp.Fail(c, http.StatusUnauthorized, "Not authenticated")
		return
	}
	data, err := h.svc.GetMyConversations(userID)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Conversations retrieved successfully", data)
}

func (h *MessageHandler) GetByReceiverOrGroup(c *gin.Context) {
	userID, ok := middleware.GetCurrentUserID(c)
	if !ok {
		resp.Fail(c, http.StatusUnauthorized, "Not authenticated")
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid target ID")
		return
	}
	page, size, orderBy, dir := pagingParams(c)
	data, err := h.svc.GetByReceiverOrGroup(userID, id, page, size, orderBy, dir)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Messages retrieved successfully", data)
}

func (h *MessageHandler) Create(c *gin.Context) {
	userID, ok := middleware.GetCurrentUserID(c)
	if !ok {
		resp.Fail(c, http.StatusUnauthorized, "Not authenticated")
		return
	}
	var req dto.CreateMessageDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid request body")
		return
	}
	data, err := h.svc.Create(userID, req)
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	resp.OK(c, "Message created successfully", data)
}

func (h *MessageHandler) Update(c *gin.Context) {
	userID, ok := middleware.GetCurrentUserID(c)
	if !ok {
		resp.Fail(c, http.StatusUnauthorized, "Not authenticated")
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid message ID")
		return
	}
	var req dto.MessageDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid request body")
		return
	}
	data, err := h.svc.Update(userID, id, req)
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	resp.OK(c, "Message updated successfully", data)
}

func (h *MessageHandler) Delete(c *gin.Context) {
	userID, ok := middleware.GetCurrentUserID(c)
	if !ok {
		resp.Fail(c, http.StatusUnauthorized, "Not authenticated")
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid message ID")
		return
	}
	if err := h.svc.Delete(userID, id); err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	resp.OK[any](c, "Message deleted successfully", nil)
}
