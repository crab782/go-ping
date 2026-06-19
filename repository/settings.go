package repository

import (
	"context"
	"errors"

	"check-go-env/models"
	"gorm.io/gorm"
)

var (
	ErrSettingsNotFound = errors.New("settings not found")
	ErrInvalidSettings  = errors.New("invalid settings parameters")
)

// settingsRepository SettingsRepository 接口实现
type settingsRepository struct {
	db *gorm.DB
}

// NewSettingsRepository 创建 SettingsRepository 实例
func NewSettingsRepository(db *gorm.DB) SettingsRepository {
	return &settingsRepository{db: db}
}

// Get 获取配置
// 查询 ID=1 的记录
// 不存在则创建默认配置
func (r *settingsRepository) Get(ctx context.Context) (*models.Settings, error) {
	var settings models.Settings
	if err := r.db.WithContext(ctx).First(&settings, 1).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// 不存在则创建默认配置
			if err := r.InitDefault(ctx); err != nil {
				return nil, err
			}
			// 重新查询
			if err := r.db.WithContext(ctx).First(&settings, 1).Error; err != nil {
				return nil, err
			}
			return &settings, nil
		}
		return nil, err
	}
	return &settings, nil
}

// Update 更新配置
// 只允许更新 ID=1 的记录
// 验证参数范围（如 ScanInterval > 0）
func (r *settingsRepository) Update(ctx context.Context, settings *models.Settings) error {
	// 验证 ID 必须为 1（单例模式）
	if settings.ID != 1 {
		return ErrSettingsNotFound
	}

	// 验证参数范围
	if settings.ScanInterval <= 0 {
		return ErrInvalidSettings
	}
	if settings.PingTimeout <= 0 {
		return ErrInvalidSettings
	}
	if settings.Workers <= 0 {
		return ErrInvalidSettings
	}
	if settings.RetentionDays < 0 {
		return ErrInvalidSettings
	}

	// 检查配置是否存在
	var existing models.Settings
	if err := r.db.WithContext(ctx).First(&existing, 1).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrSettingsNotFound
		}
		return err
	}

	// 更新配置
	updates := map[string]interface{}{
		"auto_scan":         settings.AutoScan,
		"scan_interval":     settings.ScanInterval,
		"ip_range":          settings.IPRange,
		"ping_timeout":      settings.PingTimeout,
		"workers":           settings.Workers,
		"enable_auto_scan":  settings.EnableAutoScan,
		"auto_scan_cron":    settings.AutoScanCron,
		"retention_days":    settings.RetentionDays,
		"notify_offline":    settings.NotifyOffline,
	}

	return r.db.WithContext(ctx).
		Model(&models.Settings{}).
		Where("id = ?", 1).
		Updates(updates).Error
}

// InitDefault 初始化默认配置
// 应用启动时调用
// 如果不存在则创建默认记录
func (r *settingsRepository) InitDefault(ctx context.Context) error {
	// 检查是否已存在
	var existing models.Settings
	if err := r.db.WithContext(ctx).First(&existing, 1).Error; err == nil {
		// 已存在，无需初始化
		return nil
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		// 其他错误
		return err
	}

	// 创建默认配置
	defaultSettings := &models.Settings{
		ID:              1,
		AutoScan:        true,
		ScanInterval:    30,
		IPRange:         "192.168.1.0/24",
		PingTimeout:     1000,
		Workers:         50,
		EnableAutoScan:  false,
		AutoScanCron:    "",
		RetentionDays:   30,
		NotifyOffline:   false,
	}

	return r.db.WithContext(ctx).Create(defaultSettings).Error
}
