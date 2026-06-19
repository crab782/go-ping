package repository

import (
	"context"
	"errors"
	"time"

	"check-go-env/models"
	"gorm.io/gorm"
)

var (
	ErrDeviceExists = errors.New("device with this IP already exists")
	ErrDeviceNotFound = errors.New("device not found")
)

// deviceRepository DeviceRepository 接口实现
type deviceRepository struct {
	db *gorm.DB
}

// NewDeviceRepository 创建 DeviceRepository 实例
func NewDeviceRepository(db *gorm.DB) DeviceRepository {
	return &deviceRepository{db: db}
}

// Create 创建新设备记录
// 如果 IP 已存在，返回错误
// 自动设置 FirstSeen 和 LastSeen
func (r *deviceRepository) Create(ctx context.Context, device *models.Device) error {
	// 检查 IP 是否已存在
	var existing models.Device
	if err := r.db.WithContext(ctx).Where("ip = ?", device.IP).First(&existing).Error; err == nil {
		return ErrDeviceExists
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	// 自动设置时间
	now := time.Now()
	device.FirstSeen = now
	device.LastSeen = now

	// 创建记录
	return r.db.WithContext(ctx).Create(device).Error
}

// GetByID 根据 ID 查询设备
func (r *deviceRepository) GetByID(ctx context.Context, id uint) (*models.Device, error) {
	var device models.Device
	if err := r.db.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", id).First(&device).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &device, nil
}

// GetByIP 根据 IP 查询设备
func (r *deviceRepository) GetByIP(ctx context.Context, ip string) (*models.Device, error) {
	var device models.Device
	if err := r.db.WithContext(ctx).Where("ip = ?", ip).First(&device).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &device, nil
}

// GetByMAC 根据 MAC 查询设备
func (r *deviceRepository) GetByMAC(ctx context.Context, mac string) (*models.Device, error) {
	var device models.Device
	if err := r.db.WithContext(ctx).Where("mac = ?", mac).First(&device).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &device, nil
}

// List 分页查询设备列表
// 支持过滤条件：OnlineOnly, OfflineOnly, Vendor, Search
// 支持分页：Page, PageSize
// 返回总记录数
func (r *deviceRepository) List(ctx context.Context, filter models.DeviceFilter) ([]models.Device, int64, error) {
	query := r.db.WithContext(ctx).Model(&models.Device{})

	// 过滤已删除的设备
	query = query.Where("deleted_at IS NULL")

	// 应用过滤条件
	if filter.OnlineOnly {
		query = query.Where("is_online = ?", true)
	}
	if filter.OfflineOnly {
		query = query.Where("is_online = ?", false)
	}
	if filter.Vendor != "" {
		query = query.Where("vendor = ?", filter.Vendor)
	}
	if filter.Search != "" {
		query = query.Where("ip LIKE ? OR mac LIKE ? OR vendor LIKE ?", 
			"%"+filter.Search+"%", 
			"%"+filter.Search+"%", 
			"%"+filter.Search+"%")
	}

	// 获取总数
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 应用分页
	if filter.Page > 0 && filter.PageSize > 0 {
		offset := (filter.Page - 1) * filter.PageSize
		query = query.Offset(offset).Limit(filter.PageSize)
	}

	// 应用排序
	order := "last_seen DESC"
	if filter.SortBy != "" {
		switch filter.SortBy {
		case "ip":
			order = "ip ASC"
		case "mac":
			order = "mac ASC"
		case "vendor":
			order = "vendor ASC"
		case "latency":
			if filter.SortOrder == "desc" {
				order = "avg_latency DESC NULLS LAST"
			} else {
				order = "avg_latency ASC NULLS LAST"
			}
		case "last_seen":
			if filter.SortOrder == "asc" {
				order = "last_seen ASC"
			} else {
				order = "last_seen DESC"
			}
		}
	}
	query = query.Order(order)

	// 查询数据
	var devices []models.Device
	if err := query.Find(&devices).Error; err != nil {
		return nil, 0, err
	}

	return devices, total, nil
}

// ListHistory 获取历史记录
// 按 LastSeen 倒序排序，限制返回数量
func (r *deviceRepository) ListHistory(ctx context.Context, limit int) ([]models.Device, error) {
	var devices []models.Device
	if err := r.db.WithContext(ctx).
		Model(&models.Device{}).
		Where("deleted_at IS NULL").
		Order("last_seen DESC").
		Limit(limit).
		Find(&devices).Error; err != nil {
		return nil, err
	}
	return devices, nil
}

// UpdateOnlineStatus 更新设备在线状态
// 只更新 IsOnline 和 LastSeen 字段
// 高性能单条更新
func (r *deviceRepository) UpdateOnlineStatus(ctx context.Context, ip string, online bool) error {
	return r.db.WithContext(ctx).
		Model(&models.Device{}).
		Where("ip = ?", ip).
		Updates(map[string]interface{}{
			"is_online": online,
			"last_seen": time.Now(),
		}).Error
}

// BatchUpdateOnline 批量更新设备在线状态
// 将指定 IP 列表设为在线，其他 IP 设为离线
// 使用事务操作，保证一致性
func (r *deviceRepository) BatchUpdateOnline(ctx context.Context, onlineIPs []string) error {
	if len(onlineIPs) == 0 {
		// 如果在线列表为空，将所有设备设为离线
		return r.db.WithContext(ctx).
			Model(&models.Device{}).
			Updates(map[string]interface{}{
				"is_online": false,
			}).Error
	}

	// 开启事务
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 将所有设备设为离线
		if err := tx.Model(&models.Device{}).
			Updates(map[string]interface{}{
				"is_online": false,
			}).Error; err != nil {
			return err
		}

		// 将指定 IP 列表设为在线
		for _, ip := range onlineIPs {
			if err := tx.Model(&models.Device{}).
				Where("ip = ?", ip).
				Updates(map[string]interface{}{
					"is_online": true,
					"last_seen": time.Now(),
				}).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

// Search 搜索设备
// 支持 IP、MAC、厂商模糊匹配
func (r *deviceRepository) Search(ctx context.Context, keyword string) ([]models.Device, error) {
	var devices []models.Device
	searchPattern := "%" + keyword + "%"
	
	if err := r.db.WithContext(ctx).
		Model(&models.Device{}).
		Where("deleted_at IS NULL").
		Where("ip LIKE ? OR mac LIKE ? OR vendor LIKE ?", 
			searchPattern, 
			searchPattern, 
			searchPattern).
		Order("last_seen DESC").
		Find(&devices).Error; err != nil {
		return nil, err
	}
	
	return devices, nil
}

// Update 更新设备信息
func (r *deviceRepository) Update(ctx context.Context, device *models.Device) error {
	// 检查设备是否存在
	var existing models.Device
	if err := r.db.WithContext(ctx).First(&existing, device.ID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrDeviceNotFound
		}
		return err
	}

	// 更新设备信息（不覆盖 FirstSeen）
	updates := map[string]interface{}{
		"mac":          device.MAC,
		"hostname":     device.Hostname,
		"vendor":       device.Vendor,
		"is_online":    device.IsOnline,
		"last_seen":    device.LastSeen,
		"notes":        device.Notes,
		"is_favorite":  device.IsFavorite,
		"last_latency": device.LastLatency,
		"avg_latency":  device.AvgLatency,
	}

	// 如果有 DeletedAt，也更新
	if device.DeletedAt != nil {
		updates["deleted_at"] = device.DeletedAt
	}

	return r.db.WithContext(ctx).
		Model(&models.Device{}).
		Where("id = ?", device.ID).
		Updates(updates).Error
}

// Delete 删除设备
func (r *deviceRepository) Delete(ctx context.Context, id uint) error {
	// 检查设备是否存在
	var existing models.Device
	if err := r.db.WithContext(ctx).First(&existing, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrDeviceNotFound
		}
		return err
	}

	// 删除设备
	return r.db.WithContext(ctx).Delete(&models.Device{}, id).Error
}
