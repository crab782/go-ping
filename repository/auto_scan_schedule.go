package repository

import (
	"context"
	"errors"

	"check-go-env/models"
	"gorm.io/gorm"
)

var (
	ErrScheduleNotFound = errors.New("schedule not found")
)

type autoScanScheduleRepository struct {
	db *gorm.DB
}

func NewAutoScanScheduleRepository(db *gorm.DB) AutoScanScheduleRepository {
	return &autoScanScheduleRepository{db: db}
}

func (r *autoScanScheduleRepository) Create(ctx context.Context, schedule *models.AutoScanSchedule) error {
	return r.db.WithContext(ctx).Create(schedule).Error
}

func (r *autoScanScheduleRepository) Update(ctx context.Context, schedule *models.AutoScanSchedule) error {
	var existing models.AutoScanSchedule
	if err := r.db.WithContext(ctx).First(&existing, schedule.ID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrScheduleNotFound
		}
		return err
	}

	updates := map[string]interface{}{
		"name":             schedule.Name,
		"is_active":        schedule.IsActive,
		"ip_range":         schedule.IPRange,
		"cron_expression":  schedule.CronExpression,
		"interval_seconds": schedule.IntervalSeconds,
		"last_run_at":      schedule.LastRunAt,
		"next_run_at":      schedule.NextRunAt,
	}

	return r.db.WithContext(ctx).
		Model(&models.AutoScanSchedule{}).
		Where("id = ?", schedule.ID).
		Updates(updates).Error
}

func (r *autoScanScheduleRepository) Delete(ctx context.Context, id uint) error {
	var existing models.AutoScanSchedule
	if err := r.db.WithContext(ctx).First(&existing, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrScheduleNotFound
		}
		return err
	}

	return r.db.WithContext(ctx).Delete(&models.AutoScanSchedule{}, id).Error
}

func (r *autoScanScheduleRepository) List(ctx context.Context) ([]models.AutoScanSchedule, error) {
	var schedules []models.AutoScanSchedule
	if err := r.db.WithContext(ctx).
		Model(&models.AutoScanSchedule{}).
		Order("id ASC").
		Find(&schedules).Error; err != nil {
		return nil, err
	}
	return schedules, nil
}

func (r *autoScanScheduleRepository) GetActive(ctx context.Context) ([]models.AutoScanSchedule, error) {
	var schedules []models.AutoScanSchedule
	if err := r.db.WithContext(ctx).
		Model(&models.AutoScanSchedule{}).
		Where("is_active = ?", true).
		Order("id ASC").
		Find(&schedules).Error; err != nil {
		return nil, err
	}
	return schedules, nil
}

func (r *autoScanScheduleRepository) GetByID(ctx context.Context, id uint) (*models.AutoScanSchedule, error) {
	var schedule models.AutoScanSchedule
	if err := r.db.WithContext(ctx).First(&schedule, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrScheduleNotFound
		}
		return nil, err
	}
	return &schedule, nil
}
