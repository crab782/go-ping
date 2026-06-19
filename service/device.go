package service

import (
	"context"
	"errors"
	"sort"
	"time"

	"check-go-env/models"
	"check-go-env/repository"
)

var (
	ErrDeviceNotFound = errors.New("device not found")
)

type ListDevicesResult struct {
	Devices []models.Device `json:"devices"`
	Total   int64           `json:"total"`
}

type DeviceDetail struct {
	Device      *models.Device     `json:"device"`
	PingHistory []models.PingResult `json:"ping_history"`
}

type DeviceService interface {
	ListDevices(ctx context.Context, filter models.DeviceFilter) (*ListDevicesResult, error)
	GetDeviceDetail(ctx context.Context, id uint) (*DeviceDetail, error)
	GetDeviceHistory(ctx context.Context, limit int) ([]models.Device, error)
	UpdateDevice(ctx context.Context, device *models.Device) (*models.Device, error)
	DeleteDevice(ctx context.Context, id uint) error
	SearchDevices(ctx context.Context, keyword string) ([]models.Device, error)
}

type DeviceServiceImpl struct {
	deviceRepo    repository.DeviceRepository
	pingResultRepo repository.PingResultRepository
}

func NewDeviceService(deviceRepo repository.DeviceRepository, pingResultRepo repository.PingResultRepository) DeviceService {
	return &DeviceServiceImpl{
		deviceRepo:    deviceRepo,
		pingResultRepo: pingResultRepo,
	}
}

func (s *DeviceServiceImpl) ListDevices(ctx context.Context, filter models.DeviceFilter) (*ListDevicesResult, error) {
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.PageSize <= 0 {
		filter.PageSize = 20
	}

	devices, total, err := s.deviceRepo.List(ctx, filter)
	if err != nil {
		return nil, err
	}

	if filter.SortBy == "latency" {
		sort.Slice(devices, func(i, j int) bool {
			if devices[i].AvgLatency == nil {
				return false
			}
			if devices[j].AvgLatency == nil {
				return true
			}
			if filter.SortOrder == "desc" {
				return *devices[i].AvgLatency > *devices[j].AvgLatency
			}
			return *devices[i].AvgLatency < *devices[j].AvgLatency
		})
	}

	return &ListDevicesResult{
		Devices: devices,
		Total:   total,
	}, nil
}

func (s *DeviceServiceImpl) GetDeviceDetail(ctx context.Context, id uint) (*DeviceDetail, error) {
	device, err := s.deviceRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if device == nil {
		return nil, ErrDeviceNotFound
	}

	pingHistory, err := s.pingResultRepo.ListByDevice(ctx, id, 50)
	if err != nil {
		pingHistory = []models.PingResult{}
	}

	return &DeviceDetail{
		Device:      device,
		PingHistory: pingHistory,
	}, nil
}

func (s *DeviceServiceImpl) GetDeviceHistory(ctx context.Context, limit int) ([]models.Device, error) {
	if limit <= 0 {
		limit = 20
	}

	return s.deviceRepo.ListHistory(ctx, limit)
}

func (s *DeviceServiceImpl) UpdateDevice(ctx context.Context, device *models.Device) (*models.Device, error) {
	if device.ID == 0 {
		return nil, errors.New("device ID is required")
	}

	existing, err := s.deviceRepo.GetByID(ctx, device.ID)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, ErrDeviceNotFound
	}

	existing.MAC = device.MAC
	existing.Hostname = device.Hostname
	existing.Vendor = device.Vendor
	existing.Notes = device.Notes
	existing.IsFavorite = device.IsFavorite

	if device.LastLatency != nil {
		existing.LastLatency = device.LastLatency
	}
	if device.AvgLatency != nil {
		existing.AvgLatency = device.AvgLatency
	}

	if err := s.deviceRepo.Update(ctx, existing); err != nil {
		return nil, err
	}

	return existing, nil
}

func (s *DeviceServiceImpl) DeleteDevice(ctx context.Context, id uint) error {
	if id == 0 {
		return errors.New("device ID is required")
	}

	device, err := s.deviceRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if device == nil {
		return ErrDeviceNotFound
	}

	now := time.Now()
	device.DeletedAt = &now

	if err := s.deviceRepo.Update(ctx, device); err != nil {
		return err
	}

	if err := s.pingResultRepo.DeleteByDeviceID(ctx, id); err != nil {
		return err
	}

	return nil
}

func (s *DeviceServiceImpl) SearchDevices(ctx context.Context, keyword string) ([]models.Device, error) {
	if keyword == "" {
		return []models.Device{}, nil
	}

	return s.deviceRepo.Search(ctx, keyword)
}
