package repository

import (
	"context"

	"check-go-env/models"
	"gorm.io/gorm"
)

// scanHistoryRepository ScanHistoryRepository 接口实现
type scanHistoryRepository struct {
	db *gorm.DB
}

// NewScanHistoryRepository 创建 ScanHistoryRepository 实例
func NewScanHistoryRepository(db *gorm.DB) ScanHistoryRepository {
	return &scanHistoryRepository{db: db}
}

// Create 创建扫描历史记录
func (r *scanHistoryRepository) Create(ctx context.Context, history *models.ScanHistory) error {
	return r.db.WithContext(ctx).Create(history).Error
}

// Update 更新扫描历史记录
// 用于扫描过程中更新进度和状态
func (r *scanHistoryRepository) Update(ctx context.Context, history *models.ScanHistory) error {
	updates := map[string]interface{}{
		"completed_at":   history.CompletedAt,
		"status":         history.Status,
		"scanned_ips":    history.ScannedIPs,
		"found_devices":  history.FoundDevices,
		"progress":       history.Progress,
	}

	return r.db.WithContext(ctx).
		Model(&models.ScanHistory{}).
		Where("id = ?", history.ID).
		Updates(updates).Error
}

// List 分页查询扫描历史
// 按 StartedAt 倒序排序
// 返回总记录数
func (r *scanHistoryRepository) List(ctx context.Context, page, size int) ([]models.ScanHistory, int64, error) {
	query := r.db.WithContext(ctx).Model(&models.ScanHistory{})

	// 获取总数
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 应用分页
	if page > 0 && size > 0 {
		offset := (page - 1) * size
		query = query.Offset(offset).Limit(size)
	}

	// 查询数据，按 StartedAt 倒序排序
	var histories []models.ScanHistory
	if err := query.Order("started_at DESC").Find(&histories).Error; err != nil {
		return nil, 0, err
	}

	return histories, total, nil
}

// GetLatest 获取最新的扫描记录
// 按 StartedAt 倒序取第一条
func (r *scanHistoryRepository) GetLatest(ctx context.Context) (*models.ScanHistory, error) {
	var history models.ScanHistory
	if err := r.db.WithContext(ctx).
		Order("started_at DESC").
		First(&history).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &history, nil
}
