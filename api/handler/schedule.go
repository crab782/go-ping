package handler

import (
	"net/http"
	"strconv"

	"check-go-env/models"
	"check-go-env/service"

	"github.com/gin-gonic/gin"
)

type ScheduleHandler struct {
	scheduler service.ScanScheduler
}

func NewScheduleHandler(scheduler service.ScanScheduler) *ScheduleHandler {
	return &ScheduleHandler{
		scheduler: scheduler,
	}
}

func (h *ScheduleHandler) ListSchedules(c *gin.Context) {
	schedules, err := h.scheduler.ListSchedules(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error": gin.H{
				"message": err.Error(),
			},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"schedules": schedules,
		},
	})
}

type CreateScheduleRequest struct {
	Name           string `json:"name" binding:"required"`
	IPRange        string `json:"ip_range" binding:"required"`
	CronExpression string `json:"cron_expression"`
	Enabled        bool   `json:"enabled"`
}

func (h *ScheduleHandler) CreateSchedule(c *gin.Context) {
	var req CreateScheduleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error": gin.H{
				"message": err.Error(),
			},
		})
		return
	}

	schedule := &models.AutoScanSchedule{
		Name:     req.Name,
		IPRange:  req.IPRange,
		IsActive: req.Enabled,
	}

	if req.CronExpression != "" {
		schedule.CronExpression = &req.CronExpression
	}

	if err := h.scheduler.AddSchedule(c.Request.Context(), schedule); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error": gin.H{
				"message": err.Error(),
			},
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"data": gin.H{
			"schedule": schedule,
		},
	})
}

type UpdateScheduleRequest struct {
	Name           string `json:"name"`
	IPRange        string `json:"ip_range"`
	CronExpression string `json:"cron_expression"`
}

func (h *ScheduleHandler) UpdateSchedule(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error": gin.H{
				"message": "invalid schedule id",
			},
		})
		return
	}

	var req UpdateScheduleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error": gin.H{
				"message": err.Error(),
			},
		})
		return
	}

	schedule := &models.AutoScanSchedule{
		ID: uint(id),
	}

	if req.Name != "" {
		schedule.Name = req.Name
	}
	if req.IPRange != "" {
		schedule.IPRange = req.IPRange
	}
	if req.CronExpression != "" {
		schedule.CronExpression = &req.CronExpression
	}

	if err := h.scheduler.UpdateSchedule(c.Request.Context(), schedule); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error": gin.H{
				"message": err.Error(),
			},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"schedule": schedule,
		},
	})
}

func (h *ScheduleHandler) DeleteSchedule(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error": gin.H{
				"message": "invalid schedule id",
			},
		})
		return
	}

	if err := h.scheduler.RemoveSchedule(c.Request.Context(), uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error": gin.H{
				"message": err.Error(),
			},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "删除成功",
	})
}

type ToggleScheduleRequest struct {
	IsActive bool `json:"is_active"`
}

func (h *ScheduleHandler) ToggleSchedule(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error": gin.H{
				"message": "invalid schedule id",
			},
		})
		return
	}

	var req ToggleScheduleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error": gin.H{
				"message": err.Error(),
			},
		})
		return
	}

	if err := h.scheduler.ToggleSchedule(c.Request.Context(), uint(id), req.IsActive); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error": gin.H{
				"message": err.Error(),
			},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "状态已更新",
	})
}
