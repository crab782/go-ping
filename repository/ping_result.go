package repository

import (
	"context"
	"time"

	"check-go-env/models"
	"gorm.io/gorm"
)

type pingResultRepository struct {
	db *gorm.DB
}

func NewPingResultRepository(db *gorm.DB) PingResultRepository {
	return &pingResultRepository{db: db}
}

func (r *pingResultRepository) Create(ctx context.Context, result *models.PingResult) error {
	return r.db.WithContext(ctx).Create(result).Error
}

func (r *pingResultRepository) ListByDevice(ctx context.Context, deviceID uint, limit int) ([]models.PingResult, error) {
	var results []models.PingResult
	if err := r.db.WithContext(ctx).
		Where("device_id = ?", deviceID).
		Order("scanned_at DESC").
		Limit(limit).
		Find(&results).Error; err != nil {
		return nil, err
	}
	return results, nil
}

func (r *pingResultRepository) DeleteOlderThan(ctx context.Context, t time.Time) error {
	return r.db.WithContext(ctx).
		Where("scanned_at < ?", t).
		Delete(&models.PingResult{}).Error
}

func (r *pingResultRepository) DeleteByDeviceID(ctx context.Context, deviceID uint) error {
	return r.db.WithContext(ctx).
		Where("device_id = ?", deviceID).
		Delete(&models.PingResult{}).Error
}
