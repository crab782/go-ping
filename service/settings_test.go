package service

import (
	"context"
	"testing"

	"check-go-env/models"
	"check-go-env/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockSettingsRepository struct {
	mock.Mock
}

func (m *MockSettingsRepository) Get(ctx context.Context) (*models.Settings, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Settings), args.Error(1)
}

func (m *MockSettingsRepository) Update(ctx context.Context, settings *models.Settings) error {
	args := m.Called(ctx, settings)
	return args.Error(0)
}

func (m *MockSettingsRepository) InitDefault(ctx context.Context) error {
	args := m.Called(ctx)
	return args.Error(0)
}

type MockScanScheduler struct {
	mock.Mock
}

func (m *MockScanScheduler) Start() {
	m.Called()
}

func (m *MockScanScheduler) Stop() {
	m.Called()
}

func (m *MockScanScheduler) AddSchedule(ctx context.Context, schedule *models.AutoScanSchedule) error {
	args := m.Called(ctx, schedule)
	return args.Error(0)
}

func (m *MockScanScheduler) UpdateSchedule(ctx context.Context, schedule *models.AutoScanSchedule) error {
	args := m.Called(ctx, schedule)
	return args.Error(0)
}

func (m *MockScanScheduler) RemoveSchedule(ctx context.Context, id uint) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockScanScheduler) ToggleSchedule(ctx context.Context, id uint, active bool) error {
	args := m.Called(ctx, id, active)
	return args.Error(0)
}

func (m *MockScanScheduler) ListSchedules(ctx context.Context) ([]models.AutoScanSchedule, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]models.AutoScanSchedule), args.Error(1)
}

func TestSettingsServiceImpl_GetSettings(t *testing.T) {
	t.Run("成功获取配置", func(t *testing.T) {
		ctx := context.Background()
		expectedSettings := &models.Settings{
			ID:             1,
			AutoScan:       true,
			ScanInterval:   30,
			IPRange:        "192.168.1.0/24",
			PingTimeout:    1000,
			Workers:        50,
			EnableAutoScan: false,
			AutoScanCron:   "",
			RetentionDays:  30,
		}

		mockRepo := new(MockSettingsRepository)
		mockRepo.On("Get", ctx).Return(expectedSettings, nil)

		service := NewSettingsService(mockRepo, nil)

		settings, err := service.GetSettings(ctx)

		assert.NoError(t, err)
		assert.NotNil(t, settings)
		assert.Equal(t, expectedSettings.ID, settings.ID)
		assert.Equal(t, expectedSettings.AutoScan, settings.AutoScan)
		assert.Equal(t, expectedSettings.ScanInterval, settings.ScanInterval)

		mockRepo.AssertExpectations(t)
	})

	t.Run("获取配置失败", func(t *testing.T) {
		ctx := context.Background()
		expectedError := repository.ErrSettingsNotFound

		mockRepo := new(MockSettingsRepository)
		mockRepo.On("Get", ctx).Return((*models.Settings)(nil), expectedError)

		service := NewSettingsService(mockRepo, nil)

		settings, err := service.GetSettings(ctx)

		assert.Error(t, err)
		assert.Nil(t, settings)
		assert.Equal(t, expectedError, err)

		mockRepo.AssertExpectations(t)
	})
}

func TestSettingsServiceImpl_UpdateSettings(t *testing.T) {
	t.Run("成功更新配置", func(t *testing.T) {
		ctx := context.Background()
		currentSettings := &models.Settings{
			ID:             1,
			AutoScan:       true,
			ScanInterval:   30,
			PingTimeout:    1000,
			Workers:        50,
			EnableAutoScan: false,
			AutoScanCron:   "",
		}

		newSettings := &models.Settings{
			ID:             1,
			AutoScan:       true,
			ScanInterval:   60,
			PingTimeout:    1000,
			Workers:        50,
			EnableAutoScan: false,
			AutoScanCron:   "",
		}

		mockRepo := new(MockSettingsRepository)
		mockRepo.On("Get", ctx).Return(currentSettings, nil)
		mockRepo.On("Update", ctx, mock.MatchedBy(func(s *models.Settings) bool {
			return s.ScanInterval == 60
		})).Return(nil)

		service := NewSettingsService(mockRepo, nil)

		err := service.UpdateSettings(ctx, newSettings)

		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("开启自动扫描时启动定时任务", func(t *testing.T) {
		ctx := context.Background()
		currentSettings := &models.Settings{
			ID:             1,
			ScanInterval:   30,
			PingTimeout:    1000,
			Workers:        50,
			EnableAutoScan: false,
			AutoScanCron:   "",
		}

		newSettings := &models.Settings{
			ID:             1,
			ScanInterval:   30,
			PingTimeout:    1000,
			Workers:        50,
			EnableAutoScan: true,
			AutoScanCron:   "0 */6 * * *",
		}

		mockRepo := new(MockSettingsRepository)
		mockRepo.On("Get", ctx).Return(currentSettings, nil)
		mockRepo.On("Update", ctx, mock.Anything).Return(nil)

		mockScheduler := new(MockScanScheduler)
		mockScheduler.On("Start").Return()

		service := NewSettingsService(mockRepo, mockScheduler)

		err := service.UpdateSettings(ctx, newSettings)

		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
		mockScheduler.AssertExpectations(t)
	})

	t.Run("关闭自动扫描时停止定时任务", func(t *testing.T) {
		ctx := context.Background()
		currentSettings := &models.Settings{
			ID:             1,
			ScanInterval:   30,
			PingTimeout:    1000,
			Workers:        50,
			EnableAutoScan: true,
			AutoScanCron:   "0 */6 * * *",
		}

		newSettings := &models.Settings{
			ID:             1,
			ScanInterval:   30,
			PingTimeout:    1000,
			Workers:        50,
			EnableAutoScan: false,
			AutoScanCron:   "0 */6 * * *",
		}

		mockRepo := new(MockSettingsRepository)
		mockRepo.On("Get", ctx).Return(currentSettings, nil)
		mockRepo.On("Update", ctx, mock.Anything).Return(nil)

		mockScheduler := new(MockScanScheduler)
		mockScheduler.On("Stop").Return()

		service := NewSettingsService(mockRepo, mockScheduler)

		err := service.UpdateSettings(ctx, newSettings)

		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
		mockScheduler.AssertExpectations(t)
	})

	t.Run("Cron 表达式变更时重启定时任务", func(t *testing.T) {
		ctx := context.Background()
		currentSettings := &models.Settings{
			ID:             1,
			ScanInterval:   30,
			PingTimeout:    1000,
			Workers:        50,
			EnableAutoScan: true,
			AutoScanCron:   "0 */6 * * *",
		}

		newSettings := &models.Settings{
			ID:             1,
			ScanInterval:   30,
			PingTimeout:    1000,
			Workers:        50,
			EnableAutoScan: true,
			AutoScanCron:   "0 */12 * * *",
		}

		mockRepo := new(MockSettingsRepository)
		mockRepo.On("Get", ctx).Return(currentSettings, nil)
		mockRepo.On("Update", ctx, mock.Anything).Return(nil)

		mockScheduler := new(MockScanScheduler)
		mockScheduler.On("Stop").Return()
		mockScheduler.On("Start").Return()

		service := NewSettingsService(mockRepo, mockScheduler)

		err := service.UpdateSettings(ctx, newSettings)

		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
		mockScheduler.AssertExpectations(t)
	})

	t.Run("参数验证失败 - ScanInterval 无效", func(t *testing.T) {
		ctx := context.Background()
		currentSettings := &models.Settings{
			ID:           1,
			ScanInterval: 30,
		}

		invalidSettings := &models.Settings{
			ID:           1,
			ScanInterval: 0,
		}

		mockRepo := new(MockSettingsRepository)
		mockRepo.On("Get", ctx).Return(currentSettings, nil)

		service := NewSettingsService(mockRepo, nil)

		err := service.UpdateSettings(ctx, invalidSettings)

		assert.Error(t, err)
		assert.Equal(t, repository.ErrInvalidSettings, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("参数验证失败 - PingTimeout 无效", func(t *testing.T) {
		ctx := context.Background()
		currentSettings := &models.Settings{
			ID:          1,
			PingTimeout: 1000,
		}

		invalidSettings := &models.Settings{
			ID:          1,
			PingTimeout: -1,
		}

		mockRepo := new(MockSettingsRepository)
		mockRepo.On("Get", ctx).Return(currentSettings, nil)

		service := NewSettingsService(mockRepo, nil)

		err := service.UpdateSettings(ctx, invalidSettings)

		assert.Error(t, err)
		assert.Equal(t, repository.ErrInvalidSettings, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("参数验证失败 - Workers 无效", func(t *testing.T) {
		ctx := context.Background()
		currentSettings := &models.Settings{
			ID:      1,
			Workers: 50,
		}

		invalidSettings := &models.Settings{
			ID:      1,
			Workers: 0,
		}

		mockRepo := new(MockSettingsRepository)
		mockRepo.On("Get", ctx).Return(currentSettings, nil)

		service := NewSettingsService(mockRepo, nil)

		err := service.UpdateSettings(ctx, invalidSettings)

		assert.Error(t, err)
		assert.Equal(t, repository.ErrInvalidSettings, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("参数验证失败 - RetentionDays 无效", func(t *testing.T) {
		ctx := context.Background()
		currentSettings := &models.Settings{
			ID:            1,
			RetentionDays: 30,
		}

		invalidSettings := &models.Settings{
			ID:            1,
			RetentionDays: -1,
		}

		mockRepo := new(MockSettingsRepository)
		mockRepo.On("Get", ctx).Return(currentSettings, nil)

		service := NewSettingsService(mockRepo, nil)

		err := service.UpdateSettings(ctx, invalidSettings)

		assert.Error(t, err)
		assert.Equal(t, repository.ErrInvalidSettings, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("传入 nil 配置", func(t *testing.T) {
		ctx := context.Background()

		service := NewSettingsService(nil, nil)

		err := service.UpdateSettings(ctx, nil)

		assert.Error(t, err)
		assert.Equal(t, ErrSettingsServiceUnavailable, err)
	})
}

func TestSettingsServiceImpl_ResetToDefault(t *testing.T) {
	t.Run("成功恢复默认配置", func(t *testing.T) {
		ctx := context.Background()

		mockRepo := new(MockSettingsRepository)
		mockRepo.On("InitDefault", ctx).Return(nil)

		service := NewSettingsService(mockRepo, nil)

		err := service.ResetToDefault(ctx)

		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("恢复默认配置时停止定时任务", func(t *testing.T) {
		ctx := context.Background()

		mockRepo := new(MockSettingsRepository)
		mockRepo.On("InitDefault", ctx).Return(nil)

		mockScheduler := new(MockScanScheduler)
		mockScheduler.On("Stop").Return()

		service := NewSettingsService(mockRepo, mockScheduler)

		err := service.ResetToDefault(ctx)

		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
		mockScheduler.AssertExpectations(t)
	})

	t.Run("恢复默认配置失败", func(t *testing.T) {
		ctx := context.Background()
		expectedError := repository.ErrSettingsNotFound

		mockRepo := new(MockSettingsRepository)
		mockRepo.On("InitDefault", ctx).Return(expectedError)

		service := NewSettingsService(mockRepo, nil)

		err := service.ResetToDefault(ctx)

		assert.Error(t, err)
		assert.Equal(t, expectedError, err)
		mockRepo.AssertExpectations(t)
	})
}
