package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/vippro67/novel-vip-backend-go/internal/dto"
	"github.com/vippro67/novel-vip-backend-go/internal/service"
	resp "github.com/vippro67/novel-vip-backend-go/pkg/response"
)

type ReaderSettingsHandler struct {
	svc service.ReaderSettingsService
}

func NewReaderSettingsHandler(svc service.ReaderSettingsService) *ReaderSettingsHandler {
	return &ReaderSettingsHandler{svc}
}

// GET /api/reader-settings
func (h *ReaderSettingsHandler) GetUserSettings(c *gin.Context) {
	userIDRaw, _ := c.Get("userID")
	userID, _ := userIDRaw.(uuid.UUID)

	settings, err := h.svc.GetUserSettings(userID)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Settings retrieved successfully", settings)
}

// PUT /api/reader-settings
func (h *ReaderSettingsHandler) UpdateSettings(c *gin.Context) {
	userIDRaw, _ := c.Get("userID")
	userID, _ := userIDRaw.(uuid.UUID)

	var req dto.ReaderSettingsUpdateDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}

	settings, err := h.svc.UpdateSettings(userID, req)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Settings updated successfully", settings)
}

// POST /api/reader-settings/reset
func (h *ReaderSettingsHandler) ResetSettings(c *gin.Context) {
	userIDRaw, _ := c.Get("userID")
	userID, _ := userIDRaw.(uuid.UUID)

	settings, err := h.svc.ResetSettings(userID)
	if err != nil {
		resp.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	resp.OK(c, "Settings reset successfully", settings)
}

// GET /api/reader-settings/fonts
func (h *ReaderSettingsHandler) GetFontOptions(c *gin.Context) {
	fonts := h.svc.GetFontOptions()
	resp.OK(c, "Font options retrieved successfully", fonts)
}

// GET /api/reader-settings/themes
func (h *ReaderSettingsHandler) GetThemeOptions(c *gin.Context) {
	themes := h.svc.GetThemeOptions()
	resp.OK(c, "Theme options retrieved successfully", themes)
}

// PUT /api/reader-settings/theme/:themeId
func (h *ReaderSettingsHandler) ApplyTheme(c *gin.Context) {
	userIDRaw, _ := c.Get("userID")
	userID, _ := userIDRaw.(uuid.UUID)
	themeID := c.Param("themeId")

	settings, err := h.svc.ApplyTheme(userID, themeID)
	if err != nil {
		resp.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	resp.OK(c, "Theme applied successfully", settings)
}
