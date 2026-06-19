package service

import (
	"context"
	"errors"

	"check-go-env/models"
	"check-go-env/repository"
)

var (
	ErrSettingsServiceUnavailable = errors.New("settings service unavailable")
)

// SettingsService 配置服务接口
type SettingsService interface {
	// GetSettings 获取配置
	GetSettings(ctx context.Context) (*models.Settings, error)

	// UpdateSettings 更新配置
	// 如果 EnableAutoScan 变更则重启定时任务
	UpdateSettings(ctx context.Context, settings *models.Settings) error

	// ResetToDefault 恢复默认配置
	ResetToDefault(ctx context.Context) error
}

// SettingsServiceImpl 配置服务实现
type SettingsServiceImpl struct {
	settingsRepo repository.SettingsRepository
	scanScheduler ScanScheduler
}

// NewSettingsService 创建 SettingsService 实例
func NewSettingsService(settingsRepo repository.SettingsRepository, scanScheduler ScanScheduler) SettingsService {
	return &SettingsServiceImpl{
		settingsRepo:  settingsRepo,
		scanScheduler: scanScheduler,
	}
}

// GetSettings 获取配置
func (s *SettingsServiceImpl) GetSettings(ctx context.Context) (*models.Settings, error) {
	return s.settingsRepo.Get(ctx)
}

// UpdateSettings 更新配置
// 业务规则：
// 1. 配置修改后立即生效
// 2. 如果 EnableAutoScan 开启，立即执行一次扫描
// 3. 如果 EnableAutoScan 变更，则重启定时任务
func (s *SettingsServiceImpl) UpdateSettings(ctx context.Context, settings *models.Settings) error {
	if settings == nil {
		return ErrSettingsServiceUnavailable
	}

	// 获取当前配置
	currentSettings, err := s.settingsRepo.Get(ctx)
	if err != nil {
		return err
	}

	// 验证参数范围
	if settings.ScanInterval <= 0 {
		return repository.ErrInvalidSettings
	}
	if settings.PingTimeout <= 0 {
		return repository.ErrInvalidSettings
	}
	if settings.Workers <= 0 {
		return repository.ErrInvalidSettings
	}
	if settings.RetentionDays < 0 {
		return repository.ErrInvalidSettings
	}

	// 设置 ID 为 1（单例模式）
	settings.ID = 1

	// 更新配置
	if err := s.settingsRepo.Update(ctx, settings); err != nil {
		return err
	}

	// 处理 EnableAutoScan 变更
	if s.scanScheduler != nil {
		if settings.EnableAutoScan && !currentSettings.EnableAutoScan {
			s.scanScheduler.Start()
		} else if !settings.EnableAutoScan && currentSettings.EnableAutoScan {
			s.scanScheduler.Stop()
		} else if settings.EnableAutoScan && settings.AutoScanCron != currentSettings.AutoScanCron {
			s.scanScheduler.Stop()
			s.scanScheduler.Start()
		}
	}

	return nil
}

// ResetToDefault 恢复默认配置
func (s *SettingsServiceImpl) ResetToDefault(ctx context.Context) error {
	// 停止当前的自动扫描任务
	if s.scanScheduler != nil {
		s.scanScheduler.Stop()
	}

	// 初始化默认配置
	return s.settingsRepo.InitDefault(ctx)
}
