package handler

import (
	"net/http"

	"check-go-env/models"
	"check-go-env/service"

	"github.com/gin-gonic/gin"
)

type SettingsHandler struct {
	settingsService service.SettingsService
}

func NewSettingsHandler(settingsService service.SettingsService) *SettingsHandler {
	return &SettingsHandler{
		settingsService: settingsService,
	}
}

func (h *SettingsHandler) GetSettings(c *gin.Context) {
	settings, err := h.settingsService.GetSettings(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error": gin.H{
				"message": "获取配置失败",
				"code":    "SETTINGS_GET_FAILED",
			},
		})
		return
	}

	c.JSON(http.StatusOK, settings)
}

func (h *SettingsHandler) UpdateSettings(c *gin.Context) {
	var req models.Settings
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error": gin.H{
				"message": "请求参数格式错误",
				"code":    "INVALID_REQUEST",
			},
		})
		return
	}

	if err := h.settingsService.UpdateSettings(c.Request.Context(), &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error": gin.H{
				"message": "更新配置失败",
				"code":    "SETTINGS_UPDATE_FAILED",
			},
		})
		return
	}

	updatedSettings, err := h.settingsService.GetSettings(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error": gin.H{
				"message": "获取更新后配置失败",
				"code":    "SETTINGS_GET_FAILED",
			},
		})
		return
	}

	c.JSON(http.StatusOK, updatedSettings)
}
