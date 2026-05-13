package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/vippro67/novel-vip-backend-go/internal/service"
	resp "github.com/vippro67/novel-vip-backend-go/pkg/response"
)

type AdminDashboardHandler struct {
	svc *service.AdminDashboardService
}

func NewAdminDashboardHandler(svc *service.AdminDashboardService) *AdminDashboardHandler {
	return &AdminDashboardHandler{svc: svc}
}

// GET /api/admin/dashboard/stats
func (h *AdminDashboardHandler) GetStats(c *gin.Context) {
	resp.OK(c, "Dashboard statistics retrieved successfully", h.svc.GetStats())
}
