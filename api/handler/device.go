package handler

import (
	"net/http"
	"strconv"
	"strings"

	"check-go-env/models"
	"check-go-env/service"

	"github.com/gin-gonic/gin"
)

type DeviceHandler struct {
	deviceService service.DeviceService
	exportService service.ExportService
}

func NewDeviceHandler(deviceService service.DeviceService, exportService service.ExportService) *DeviceHandler {
	return &DeviceHandler{
		deviceService: deviceService,
		exportService: exportService,
	}
}

func (h *DeviceHandler) ListDevices(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	search := c.Query("search")
	status := c.DefaultQuery("status", "all")
	vendor := c.Query("vendor")
	isFavoriteStr := c.Query("is_favorite")

	filter := models.DeviceFilter{
		Page:     page,
		PageSize: size,
		Search:   search,
		Vendor:   vendor,
	}

	switch status {
	case "online":
		filter.OnlineOnly = true
	case "offline":
		filter.OfflineOnly = true
	}

	if isFavoriteStr != "" {
		isFavorite, err := strconv.ParseBool(isFavoriteStr)
		if err == nil && isFavorite {
			filter.SortBy = "favorite"
		}
	}

	result, err := h.deviceService.ListDevices(c.Request.Context(), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error": gin.H{
				"message": "获取设备列表失败",
				"code":    "LIST_DEVICES_FAILED",
			},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"devices": result.Devices,
		"total":   result.Total,
	})
}

func (h *DeviceHandler) GetDevice(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error": gin.H{
				"message": "无效的设备 ID",
				"code":    "INVALID_DEVICE_ID",
			},
		})
		return
	}

	result, err := h.deviceService.GetDeviceDetail(c.Request.Context(), uint(id))
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"error": gin.H{
					"message": "设备不存在",
					"code":    "DEVICE_NOT_FOUND",
				},
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error": gin.H{
				"message": "获取设备详情失败",
				"code":    "GET_DEVICE_FAILED",
			},
		})
		return
	}

	c.JSON(http.StatusOK, result.Device)
}

type UpdateDeviceRequest struct {
	Notes      *string `json:"notes"`
	IsFavorite *bool   `json:"is_favorite"`
	Hostname   *string `json:"hostname"`
}

func (h *DeviceHandler) UpdateDevice(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error": gin.H{
				"message": "无效的设备 ID",
				"code":    "INVALID_DEVICE_ID",
			},
		})
		return
	}

	var req UpdateDeviceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error": gin.H{
				"message": "请求参数格式错误",
				"code":    "INVALID_REQUEST_BODY",
			},
		})
		return
	}

	device := &models.Device{
		ID: uint(id),
	}

	if req.Notes != nil {
		device.Notes = *req.Notes
	}
	if req.IsFavorite != nil {
		device.IsFavorite = *req.IsFavorite
	}
	if req.Hostname != nil {
		device.Hostname = *req.Hostname
	}

	updatedDevice, err := h.deviceService.UpdateDevice(c.Request.Context(), device)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"error": gin.H{
					"message": "设备不存在",
					"code":    "DEVICE_NOT_FOUND",
				},
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error": gin.H{
				"message": "更新设备失败",
				"code":    "UPDATE_DEVICE_FAILED",
			},
		})
		return
	}

	c.JSON(http.StatusOK, updatedDevice)
}

func (h *DeviceHandler) DeleteDevice(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error": gin.H{
				"message": "无效的设备 ID",
				"code":    "INVALID_DEVICE_ID",
			},
		})
		return
	}

	err = h.deviceService.DeleteDevice(c.Request.Context(), uint(id))
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"error": gin.H{
					"message": "设备不存在",
					"code":    "DEVICE_NOT_FOUND",
				},
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error": gin.H{
				"message": "删除设备失败",
				"code":    "DELETE_DEVICE_FAILED",
			},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "删除成功",
	})
}

func (h *DeviceHandler) ExportDevices(c *gin.Context) {
	status := c.Query("status")
	vendor := c.Query("vendor")

	filter := models.DeviceFilter{
		Vendor: vendor,
	}

	switch status {
	case "online":
		filter.OnlineOnly = true
	case "offline":
		filter.OfflineOnly = true
	}

	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", "attachment; filename=devices.csv")

	err := h.exportService.ExportToCSV(c.Request.Context(), filter, c.Writer)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error": gin.H{
				"message": "导出设备失败",
				"code":    "EXPORT_DEVICES_FAILED",
			},
		})
		return
	}
}

func (h *DeviceHandler) GetDeviceHistory(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}

	devices, err := h.deviceService.GetDeviceHistory(c.Request.Context(), limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error": gin.H{
				"message": "获取设备历史失败",
				"code":    "GET_HISTORY_FAILED",
			},
		})
		return
	}

	c.JSON(http.StatusOK, devices)
}

func (h *DeviceHandler) RegisterRoutes(r *gin.RouterGroup) {
	devices := r.Group("/devices")
	{
		devices.GET("", h.ListDevices)
		devices.GET("/export", h.ExportDevices)
		devices.GET("/history", h.GetDeviceHistory)
		devices.GET("/:id", h.GetDevice)
		devices.PUT("/:id", h.UpdateDevice)
		devices.DELETE("/:id", h.DeleteDevice)
	}
}

func (h *DeviceHandler) RegisterRoutesWithPrefix(r *gin.Engine, prefix string) {
	group := r.Group(prefix)
	h.RegisterRoutes(group)
}
