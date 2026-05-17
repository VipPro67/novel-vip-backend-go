package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/vippro67/novel-vip-backend-go/internal/dto"
	"github.com/vippro67/novel-vip-backend-go/internal/middleware"
	"github.com/vippro67/novel-vip-backend-go/internal/service"
	resp "github.com/vippro67/novel-vip-backend-go/pkg/response"
)

type FeatureRequestHandler struct {
	svc *service.FeatureRequestService
}

func NewFeatureRequestHandler(svc *service.FeatureRequestService) *FeatureRequestHandler {
	return &FeatureRequestHandler{svc: svc}
}

func (h *FeatureRequestHandler) Create(c *gin.Context) {
	userID, ok := middleware.GetCurrentUserID(c)
	if !ok {
		resp.Fail(c, http.StatusUnauthorized, "Not authenticated")
		return
	}
	var req dto.CreateFeatureRequestDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid request body")
		return
	}
	item, err := h.svc.Create(userID, req)
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	resp.OK(c, "Feature request created successfully", item)
}

func (h *FeatureRequestHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid feature request ID")
		return
	}
	item, err := h.svc.GetByID(id)
	if err != nil {
		resp.Fail(c, http.StatusNotFound, "Feature request not found")
		return
	}
	resp.OK(c, "Feature request retrieved successfully", item)
}

func (h *FeatureRequestHandler) GetAll(c *gin.Context) {
	page, size, orderBy, dir := pagingParams(c)
	item, err := h.svc.GetAll(page, size, orderBy, dir)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Feature requests retrieved successfully", item)
}

func (h *FeatureRequestHandler) GetByStatus(c *gin.Context) {
	page, size, orderBy, dir := pagingParams(c)
	item, err := h.svc.GetByStatus(c.Param("status"), page, size, orderBy, dir)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Feature requests retrieved successfully", item)
}

func (h *FeatureRequestHandler) Vote(c *gin.Context) {
	userID, ok := middleware.GetCurrentUserID(c)
	if !ok {
		resp.Fail(c, http.StatusUnauthorized, "Not authenticated")
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid feature request ID")
		return
	}
	item, err := h.svc.Vote(userID, id)
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	resp.OK(c, "Vote recorded successfully", item)
}

func (h *FeatureRequestHandler) UpdateStatus(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid feature request ID")
		return
	}
	status := c.Query("newStatus")
	if status == "" {
		status = c.Query("status")
	}
	if status == "" {
		resp.Fail(c, http.StatusBadRequest, "Missing newStatus")
		return
	}
	item, err := h.svc.UpdateStatus(id, status)
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	resp.OK(c, "Status updated successfully", item)
}

func (h *FeatureRequestHandler) Delete(c *gin.Context) {
	userID, ok := middleware.GetCurrentUserID(c)
	if !ok {
		resp.Fail(c, http.StatusUnauthorized, "Not authenticated")
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid feature request ID")
		return
	}
	if err := h.svc.Delete(userID, id, hasAnyRole(c, "ADMIN")); err != nil {
		resp.Fail(c, http.StatusForbidden, err.Error())
		return
	}
	resp.OK[any](c, "Feature request deleted successfully", nil)
}

type ReviewHandler struct{ svc *service.ReviewService }

func NewReviewHandler(svc *service.ReviewService) *ReviewHandler { return &ReviewHandler{svc: svc} }

func (h *ReviewHandler) GetAll(c *gin.Context) {
	page, size, orderBy, dir := pagingParams(c)
	data, err := h.svc.GetAll(page, size, orderBy, dir)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Reviews retrieved successfully", data)
}

func (h *ReviewHandler) GetByNovel(c *gin.Context) {
	novelID, err := uuid.Parse(c.Param("novelId"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid novel ID")
		return
	}
	page, size, orderBy, dir := pagingParams(c)
	data, err := h.svc.GetByNovel(novelID, page, size, orderBy, dir)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Reviews retrieved successfully", data)
}

func (h *ReviewHandler) GetByUser(c *gin.Context) {
	userID, err := uuid.Parse(c.Param("userId"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid user ID")
		return
	}
	page, size, orderBy, dir := pagingParams(c)
	data, err := h.svc.GetByUser(userID, page, size, orderBy, dir)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Reviews retrieved successfully", data)
}

func (h *ReviewHandler) Create(c *gin.Context) {
	userID, ok := middleware.GetCurrentUserID(c)
	if !ok {
		resp.Fail(c, http.StatusUnauthorized, "Not authenticated")
		return
	}
	var req dto.ReviewCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid request body")
		return
	}
	data, err := h.svc.Create(userID, req)
	if err != nil {
		status := http.StatusBadRequest
		if strings.Contains(strings.ToLower(err.Error()), "already reviewed") {
			status = http.StatusConflict
		}
		resp.Fail(c, status, err.Error())
		return
	}
	resp.OK(c, "Review created successfully", data)
}

func (h *ReviewHandler) Update(c *gin.Context) {
	userID, ok := middleware.GetCurrentUserID(c)
	if !ok {
		resp.Fail(c, http.StatusUnauthorized, "Not authenticated")
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid review ID")
		return
	}
	var req dto.ReviewUpdateDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid request body")
		return
	}
	data, err := h.svc.Update(userID, id, req)
	if err != nil {
		status := http.StatusBadRequest
		if strings.Contains(err.Error(), "not authorized") {
			status = http.StatusForbidden
		}
		resp.Fail(c, status, err.Error())
		return
	}
	resp.OK(c, "Review updated successfully", data)
}

func (h *ReviewHandler) Delete(c *gin.Context) {
	userID, ok := middleware.GetCurrentUserID(c)
	if !ok {
		resp.Fail(c, http.StatusUnauthorized, "Not authenticated")
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid review ID")
		return
	}
	if err := h.svc.Delete(userID, id); err != nil {
		status := http.StatusBadRequest
		if strings.Contains(err.Error(), "not authorized") {
			status = http.StatusForbidden
		}
		resp.Fail(c, status, err.Error())
		return
	}
	resp.OK[any](c, "Review deleted successfully", nil)
}

func (h *ReviewHandler) GetSummary(c *gin.Context) {
	novelID, err := uuid.Parse(c.Param("novelId"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid novel ID")
		return
	}
	data, err := h.svc.GetSummary(novelID)
	if err != nil {
		resp.Fail(c, http.StatusNotFound, err.Error())
		return
	}
	resp.OK(c, "Review summary retrieved successfully", data)
}

type ReportHandler struct{ svc *service.ReportService }

func NewReportHandler(svc *service.ReportService) *ReportHandler { return &ReportHandler{svc: svc} }

func (h *ReportHandler) GetAll(c *gin.Context) {
	page, size, orderBy, dir := pagingParams(c)
	data, err := h.svc.GetAll(page, size, orderBy, dir)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Reports retrieved successfully", data)
}

func (h *ReportHandler) GetPending(c *gin.Context) {
	page, size, orderBy, dir := pagingParams(c)
	data, err := h.svc.GetPending(page, size, orderBy, dir)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Pending reports retrieved successfully", data)
}

func (h *ReportHandler) GetByUser(c *gin.Context) {
	userID, err := uuid.Parse(c.Param("userId"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid user ID")
		return
	}
	currentUserID, ok := middleware.GetCurrentUserID(c)
	if !ok {
		resp.Fail(c, http.StatusUnauthorized, "Not authenticated")
		return
	}
	if currentUserID != userID && !hasAnyRole(c, "ADMIN") {
		resp.Fail(c, http.StatusForbidden, "Not authorized")
		return
	}
	page, size, orderBy, dir := pagingParams(c)
	data, err := h.svc.GetByUser(userID, page, size, orderBy, dir)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "User reports retrieved successfully", data)
}

func (h *ReportHandler) GetByNovel(c *gin.Context) {
	novelID, err := uuid.Parse(c.Param("novelId"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid novel ID")
		return
	}
	page, size, orderBy, dir := pagingParams(c)
	data, err := h.svc.GetByNovel(novelID, page, size, orderBy, dir)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Novel reports retrieved successfully", data)
}

func (h *ReportHandler) Create(c *gin.Context) {
	userID, ok := middleware.GetCurrentUserID(c)
	if !ok {
		resp.Fail(c, http.StatusUnauthorized, "Not authenticated")
		return
	}
	var req dto.ReportCreateDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid request body")
		return
	}
	data, err := h.svc.Create(userID, req)
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	resp.OK(c, "Report submitted successfully", data)
}

func (h *ReportHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid report ID")
		return
	}
	var req dto.ReportUpdateDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid request body")
		return
	}
	data, err := h.svc.UpdateStatus(id, req)
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	resp.OK(c, "Report status updated successfully", data)
}

func (h *ReportHandler) GetMine(c *gin.Context) {
	userID, ok := middleware.GetCurrentUserID(c)
	if !ok {
		resp.Fail(c, http.StatusUnauthorized, "Not authenticated")
		return
	}
	page, size, orderBy, dir := pagingParams(c)
	data, err := h.svc.GetByUser(userID, page, size, orderBy, dir)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Novel reports retrieved successfully", data)
}

func (h *ReportHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid report ID")
		return
	}
	data, err := h.svc.GetByID(id)
	if err != nil {
		resp.Fail(c, http.StatusNotFound, "Report not found")
		return
	}
	currentUserID, ok := middleware.GetCurrentUserID(c)
	if !ok {
		resp.Fail(c, http.StatusUnauthorized, "Not authenticated")
		return
	}
	if !hasAnyRole(c, "ADMIN") && (data.Reporter == nil || data.Reporter.ID != currentUserID) {
		resp.Fail(c, http.StatusForbidden, "Not authorized")
		return
	}
	resp.OK(c, "Report retrieved successfully", data)
}

type CorrectionRequestHandler struct {
	svc *service.CorrectionRequestService
}

func NewCorrectionRequestHandler(svc *service.CorrectionRequestService) *CorrectionRequestHandler {
	return &CorrectionRequestHandler{svc: svc}
}

func (h *CorrectionRequestHandler) Create(c *gin.Context) {
	userID, ok := middleware.GetCurrentUserID(c)
	if !ok {
		resp.Fail(c, http.StatusUnauthorized, "Not authenticated")
		return
	}
	var req dto.CreateCorrectionRequestDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid request body")
		return
	}
	data, err := h.svc.Submit(userID, req)
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	resp.OK(c, "Correction request submitted", data)
}

func (h *CorrectionRequestHandler) GetPending(c *gin.Context) {
	page, size, _, _ := pagingParams(c)
	data, err := h.svc.GetPending(page, size)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Pending corrections retrieved", data)
}

func (h *CorrectionRequestHandler) GetByStatus(c *gin.Context) {
	page, size, _, _ := pagingParams(c)
	data, err := h.svc.GetByStatus(c.Param("status"), page, size)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Corrections retrieved", data)
}

func (h *CorrectionRequestHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid correction ID")
		return
	}
	data, err := h.svc.GetByID(id)
	if err != nil {
		resp.Fail(c, http.StatusNotFound, "Correction not found")
		return
	}
	resp.OK(c, "Correction retrieved", data)
}

func (h *CorrectionRequestHandler) Approve(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid correction ID")
		return
	}
	data, err := h.svc.Approve(id)
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	resp.OK(c, "Correction approved and S3 file patched", data)
}

func (h *CorrectionRequestHandler) Reject(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid correction ID")
		return
	}
	var req dto.RejectCorrectionDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		req.Reason = "Rejected"
	}
	data, err := h.svc.Reject(id, req.Reason)
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	resp.OK(c, "Correction rejected", data)
}

func (h *CorrectionRequestHandler) GetMine(c *gin.Context) {
	userID, ok := middleware.GetCurrentUserID(c)
	if !ok {
		resp.Fail(c, http.StatusUnauthorized, "Not authenticated")
		return
	}
	page, size, _, _ := pagingParams(c)
	data, err := h.svc.GetByUser(userID, page, size)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "User corrections retrieved", data)
}

type RoleApprovalHandler struct{ svc *service.RoleApprovalService }

func NewRoleApprovalHandler(svc *service.RoleApprovalService) *RoleApprovalHandler {
	return &RoleApprovalHandler{svc: svc}
}

func (h *RoleApprovalHandler) Create(c *gin.Context) {
	userID, ok := middleware.GetCurrentUserID(c)
	if !ok {
		resp.Fail(c, http.StatusUnauthorized, "Not authenticated")
		return
	}
	var req dto.RoleRequestDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid request body")
		return
	}
	data, err := h.svc.Create(userID, req)
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	resp.OK(c, "Role request submitted successfully", data)
}

func (h *RoleApprovalHandler) Approve(c *gin.Context) {
	id, err := uuid.Parse(c.Param("requestId"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid request ID")
		return
	}
	admin := c.GetString(middleware.ContextUsername)
	data, err := h.svc.Approve(id, admin)
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	resp.OK(c, "Role request approved successfully", data)
}

func (h *RoleApprovalHandler) Reject(c *gin.Context) {
	id, err := uuid.Parse(c.Param("requestId"))
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid request ID")
		return
	}
	var req dto.RoleRejectDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.Fail(c, http.StatusBadRequest, "Invalid request body")
		return
	}
	admin := c.GetString(middleware.ContextUsername)
	data, err := h.svc.Reject(id, admin, req.Reason)
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	resp.OK(c, "Role request rejected successfully", data)
}

func (h *RoleApprovalHandler) GetPending(c *gin.Context) {
	page, size, orderBy, dir := pagingParams(c)
	data, err := h.svc.GetPending(page, size, orderBy, dir)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Pending requests retrieved successfully", data)
}

func (h *RoleApprovalHandler) GetMine(c *gin.Context) {
	userID, ok := middleware.GetCurrentUserID(c)
	if !ok {
		resp.Fail(c, http.StatusUnauthorized, "Not authenticated")
		return
	}
	page, size, orderBy, dir := pagingParams(c)
	data, err := h.svc.GetByUser(userID, page, size, orderBy, dir)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "User requests retrieved successfully", data)
}
