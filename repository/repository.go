package repository

import (
	"context"
	"time"

	"check-go-env/models"
)

type DeviceRepository interface {
	Create(ctx context.Context, device *models.Device) error
	GetByID(ctx context.Context, id uint) (*models.Device, error)
	GetByIP(ctx context.Context, ip string) (*models.Device, error)
	GetByMAC(ctx context.Context, mac string) (*models.Device, error)
	List(ctx context.Context, filter models.DeviceFilter) ([]models.Device, int64, error)
	ListHistory(ctx context.Context, limit int) ([]models.Device, error)
	UpdateOnlineStatus(ctx context.Context, ip string, online bool) error
	Update(ctx context.Context, device *models.Device) error
	BatchUpdateOnline(ctx context.Context, onlineIPs []string) error
	Search(ctx context.Context, keyword string) ([]models.Device, error)
	Delete(ctx context.Context, id uint) error
}

type UserRepository interface {
	Create(ctx context.Context, user *models.User) error
	GetByID(ctx context.Context, id uint) (*models.User, error)
	GetByUsername(ctx context.Context, username string) (*models.User, error)
	Update(ctx context.Context, user *models.User) error
	List(ctx context.Context, page, size int) ([]models.User, int64, error)
}

type PingResultRepository interface {
	Create(ctx context.Context, result *models.PingResult) error
	ListByDevice(ctx context.Context, deviceID uint, limit int) ([]models.PingResult, error)
	DeleteOlderThan(ctx context.Context, t time.Time) error
	DeleteByDeviceID(ctx context.Context, deviceID uint) error
}

type ScanHistoryRepository interface {
	Create(ctx context.Context, history *models.ScanHistory) error
	Update(ctx context.Context, history *models.ScanHistory) error
	List(ctx context.Context, page, size int) ([]models.ScanHistory, int64, error)
	GetLatest(ctx context.Context) (*models.ScanHistory, error)
}

type AutoScanScheduleRepository interface {
	Create(ctx context.Context, schedule *models.AutoScanSchedule) error
	Update(ctx context.Context, schedule *models.AutoScanSchedule) error
	Delete(ctx context.Context, id uint) error
	List(ctx context.Context) ([]models.AutoScanSchedule, error)
	GetActive(ctx context.Context) ([]models.AutoScanSchedule, error)
	GetByID(ctx context.Context, id uint) (*models.AutoScanSchedule, error)
}

type SettingsRepository interface {
	Get(ctx context.Context) (*models.Settings, error)
	Update(ctx context.Context, settings *models.Settings) error
	InitDefault(ctx context.Context) error
}
