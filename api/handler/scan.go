package handler

import (
	"net/http"
	"strconv"

	"check-go-env/service"

	"github.com/gin-gonic/gin"
)

type ScanHandler struct {
	scanService service.ScanService
}

func NewScanHandler(scanService service.ScanService) *ScanHandler {
	return &ScanHandler{
		scanService: scanService,
	}
}

type StartScanRequest struct {
	IPRange string `json:"ip_range"`
	Timeout int    `json:"timeout"`
	Workers int    `json:"workers"`
}

func (h *ScanHandler) StartScan(c *gin.Context) {
	var req StartScanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error": gin.H{
				"message": "无效的请求参数",
				"code":    "INVALID_REQUEST",
			},
		})
		return
	}

	opts := service.ScanOptions{
		IPRange:     req.IPRange,
		Timeout:     req.Timeout,
		Workers:     req.Workers,
		TriggeredBy: "manual",
	}

	history, err := h.scanService.StartScan(c.Request.Context(), opts)
	if err != nil {
		if err == service.ErrScanAlreadyRunning {
			c.JSON(http.StatusConflict, gin.H{
				"success": false,
				"error": gin.H{
					"message": "扫描已在运行中",
					"code":    "SCAN_ALREADY_RUNNING",
				},
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error": gin.H{
				"message": err.Error(),
				"code":    "SCAN_START_FAILED",
			},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    history,
	})
}

func (h *ScanHandler) GetScanStatus(c *gin.Context) {
	status := h.scanService.GetScanStatus()

	var statusStr string
	if status.Running {
		statusStr = "scanning"
	} else {
		statusStr = "idle"
	}

	c.JSON(http.StatusOK, gin.H{
		"status":   statusStr,
		"progress": status.Progress * 100,
		"message":  "",
	})
}

func (h *ScanHandler) StopScan(c *gin.Context) {
	err := h.scanService.StopScan(c.Request.Context())
	if err != nil {
		if err == service.ErrScanNotRunning {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"error": gin.H{
					"message": "没有正在运行的扫描",
					"code":    "NO_SCAN_RUNNING",
				},
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error": gin.H{
				"message": err.Error(),
				"code":    "SCAN_STOP_FAILED",
			},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "扫描已停止",
	})
}

func (h *ScanHandler) GetScanProgress(c *gin.Context) {
	status := h.scanService.GetScanStatus()

	var statusStr string
	if status.Running {
		statusStr = "scanning"
	} else {
		statusStr = "idle"
	}

	c.JSON(http.StatusOK, gin.H{
		"is_running":     status.Running,
		"status":         statusStr,
		"total_ips":      status.Total,
		"scanned_ips":    int(float64(status.Total) * status.Progress),
		"current_ip":     status.CurrentIP,
		"found_devices":  status.Found,
		"progress":       status.Progress * 100,
		"message":        "",
		"elapsed_time":   status.ElapsedTime,
	})
}

func (h *ScanHandler) GetScanHistory(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))

	if page <= 0 {
		page = 1
	}
	if size <= 0 {
		size = 10
	}

	history, total, err := h.scanService.GetScanHistory(c.Request.Context(), page, size)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error": gin.H{
				"message": err.Error(),
				"code":    "GET_HISTORY_FAILED",
			},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"history": history,
			"total":   total,
		},
	})
}
