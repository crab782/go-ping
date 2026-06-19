package api

import (
	"check-go-env/api/handler"
	"check-go-env/api/middleware"
	authmiddleware "check-go-env/middleware"
	"check-go-env/service"

	"github.com/gin-gonic/gin"
)

type Router struct {
	authHandler     *handler.AuthHandler
	deviceHandler   *handler.DeviceHandler
	scanHandler     *handler.ScanHandler
	settingsHandler *handler.SettingsHandler
	scheduleHandler *handler.ScheduleHandler
	authService     service.AuthService
}

func NewRouter(
	authHandler *handler.AuthHandler,
	deviceHandler *handler.DeviceHandler,
	scanHandler *handler.ScanHandler,
	settingsHandler *handler.SettingsHandler,
	scheduleHandler *handler.ScheduleHandler,
	authService service.AuthService,
) *Router {
	return &Router{
		authHandler:     authHandler,
		deviceHandler:   deviceHandler,
		scanHandler:     scanHandler,
		settingsHandler: settingsHandler,
		scheduleHandler: scheduleHandler,
		authService:     authService,
	}
}

func (r *Router) Setup(engine *gin.Engine) {
	engine.Use(middleware.CORSMiddleware())

	apiGroup := engine.Group("/api")

	authGroup := apiGroup.Group("/auth")
	{
		authGroup.POST("/login", r.authHandler.Login)
		authGroup.POST("/logout", r.authHandler.Logout)
		authGroup.GET("/me", r.authHandler.GetCurrentUser)
	}

	protected := apiGroup.Group("")
	protected.Use(authmiddleware.SessionAuth(r.authService))
	{
		devices := protected.Group("/devices")
		{
			devices.GET("", r.deviceHandler.ListDevices)
			devices.GET("/:id", r.deviceHandler.GetDevice)
			devices.PUT("/:id", r.deviceHandler.UpdateDevice)
			devices.DELETE("/:id", r.deviceHandler.DeleteDevice)
			devices.GET("/export", r.deviceHandler.ExportDevices)
			devices.GET("/history", r.deviceHandler.GetDeviceHistory)
		}

		scan := protected.Group("/scan")
		{
			scan.POST("/start", r.scanHandler.StartScan)
			scan.GET("/status", r.scanHandler.GetScanStatus)
			scan.POST("/stop", r.scanHandler.StopScan)
			scan.GET("/progress", r.scanHandler.GetScanProgress)
			scan.GET("/history", r.scanHandler.GetScanHistory)
		}

		settings := protected.Group("/settings")
		{
			settings.GET("", r.settingsHandler.GetSettings)
			settings.PUT("", r.settingsHandler.UpdateSettings)
		}

		schedules := protected.Group("/schedules")
		{
			schedules.GET("", r.scheduleHandler.ListSchedules)
			schedules.POST("", r.scheduleHandler.CreateSchedule)
			schedules.PUT("/:id", r.scheduleHandler.UpdateSchedule)
			schedules.DELETE("/:id", r.scheduleHandler.DeleteSchedule)
			schedules.POST("/:id/toggle", r.scheduleHandler.ToggleSchedule)
		}
	}
}
