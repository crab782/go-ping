package service

import (
	"bytes"
	"context"
	"encoding/csv"
	"strings"
	"testing"
	"time"

	"check-go-env/models"
	"check-go-env/repository"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockDeviceRepository struct {
	mock.Mock
}

func (m *MockDeviceRepository) Create(ctx context.Context, device *models.Device) error {
	args := m.Called(ctx, device)
	return args.Error(0)
}

func (m *MockDeviceRepository) GetByID(ctx context.Context, id uint) (*models.Device, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Device), args.Error(1)
}

func (m *MockDeviceRepository) GetByIP(ctx context.Context, ip string) (*models.Device, error) {
	args := m.Called(ctx, ip)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Device), args.Error(1)
}

func (m *MockDeviceRepository) GetByMAC(ctx context.Context, mac string) (*models.Device, error) {
	args := m.Called(ctx, mac)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Device), args.Error(1)
}

func (m *MockDeviceRepository) List(ctx context.Context, filter models.DeviceFilter) ([]models.Device, int64, error) {
	args := m.Called(ctx, filter)
	return args.Get(0).([]models.Device), args.Get(1).(int64), args.Error(2)
}

func (m *MockDeviceRepository) ListHistory(ctx context.Context, limit int) ([]models.Device, error) {
	args := m.Called(ctx, limit)
	return args.Get(0).([]models.Device), args.Error(1)
}

func (m *MockDeviceRepository) UpdateOnlineStatus(ctx context.Context, ip string, online bool) error {
	args := m.Called(ctx, ip, online)
	return args.Error(0)
}

func (m *MockDeviceRepository) BatchUpdateOnline(ctx context.Context, onlineIPs []string) error {
	args := m.Called(ctx, onlineIPs)
	return args.Error(0)
}

func (m *MockDeviceRepository) Search(ctx context.Context, keyword string) ([]models.Device, error) {
	args := m.Called(ctx, keyword)
	return args.Get(0).([]models.Device), args.Error(1)
}

func (m *MockDeviceRepository) Update(ctx context.Context, device *models.Device) error {
	args := m.Called(ctx, device)
	return args.Error(0)
}

func (m *MockDeviceRepository) Delete(ctx context.Context, id uint) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func createTestDevice(id uint, ip string, mac string) models.Device {
	now := time.Now()
	lastLatency := 25
	avgLatency := 30

	return models.Device{
		ID:          id,
		IP:          ip,
		MAC:         mac,
		Hostname:    "test-host",
		Vendor:      "Test Vendor",
		IsOnline:    true,
		FirstSeen:   now,
		LastSeen:    now,
		Notes:       "测试备注",
		IsFavorite:  true,
		LastLatency: &lastLatency,
		AvgLatency:  &avgLatency,
	}
}

func TestExportToCSV(t *testing.T) {
	mockRepo := new(MockDeviceRepository)
	exportService := NewExportService(mockRepo)

	devices := []models.Device{
		createTestDevice(1, "192.168.1.1", "AA:BB:CC:DD:EE:01"),
		createTestDevice(2, "192.168.1.2", "AA:BB:CC:DD:EE:02"),
	}

	filter := models.DeviceFilter{}

	mockRepo.On("List", mock.Anything, filter).Return(devices, int64(2), nil)

	var buf bytes.Buffer
	err := exportService.ExportToCSV(context.Background(), filter, &buf)

	assert.NoError(t, err)
	assert.NotEmpty(t, buf.String())

	assert.Contains(t, buf.String(), "ID,IP,MAC,Hostname,Vendor,IsOnline,FirstSeen,LastSeen,Notes,IsFavorite,LastLatency,AvgLatency")
	assert.Contains(t, buf.String(), "192.168.1.1")
	assert.Contains(t, buf.String(), "192.168.1.2")
	assert.Contains(t, buf.String(), "测试备注")

	mockRepo.AssertExpectations(t)
}

func TestExportSelectedToCSV(t *testing.T) {
	mockRepo := new(MockDeviceRepository)
	exportService := NewExportService(mockRepo)

	device1 := createTestDevice(1, "192.168.1.1", "AA:BB:CC:DD:EE:01")
	device2 := createTestDevice(2, "192.168.1.2", "AA:BB:CC:DD:EE:02")

	deviceIDs := []uint{1, 2}

	mockRepo.On("GetByID", mock.Anything, uint(1)).Return(&device1, nil)
	mockRepo.On("GetByID", mock.Anything, uint(2)).Return(&device2, nil)

	var buf bytes.Buffer
	err := exportService.ExportSelectedToCSV(context.Background(), deviceIDs, &buf)

	assert.NoError(t, err)
	assert.NotEmpty(t, buf.String())

	assert.Contains(t, buf.String(), "192.168.1.1")
	assert.Contains(t, buf.String(), "192.168.1.2")

	mockRepo.AssertExpectations(t)
}

func TestExportSelectedToCSV_EmptyList(t *testing.T) {
	mockRepo := new(MockDeviceRepository)
	exportService := NewExportService(mockRepo)

	deviceIDs := []uint{}

	var buf bytes.Buffer
	err := exportService.ExportSelectedToCSV(context.Background(), deviceIDs, &buf)

	assert.NoError(t, err)

	csvReader := csv.NewReader(strings.NewReader(buf.String()))
	records, err := csvReader.ReadAll()
	assert.NoError(t, err)

	assert.Len(t, records, 1)
	assert.Equal(t, []string{"ID", "IP", "MAC", "Hostname", "Vendor", "IsOnline", "FirstSeen", "LastSeen", "Notes", "IsFavorite", "LastLatency", "AvgLatency"}, records[0])
}

func TestExportToCSV_WithFilter(t *testing.T) {
	mockRepo := new(MockDeviceRepository)
	exportService := NewExportService(mockRepo)

	devices := []models.Device{
		createTestDevice(1, "192.168.1.1", "AA:BB:CC:DD:EE:01"),
	}

	filter := models.DeviceFilter{
		OnlineOnly: true,
		Vendor:     "Test Vendor",
	}

	mockRepo.On("List", mock.Anything, filter).Return(devices, int64(1), nil)

	var buf bytes.Buffer
	err := exportService.ExportToCSV(context.Background(), filter, &buf)

	assert.NoError(t, err)
	assert.Contains(t, buf.String(), "192.168.1.1")
	assert.Contains(t, buf.String(), "Test Vendor")

	mockRepo.AssertExpectations(t)
}

func TestCSVContentCorrectness(t *testing.T) {
	mockRepo := new(MockDeviceRepository)
	exportService := NewExportService(mockRepo)

	lastLatency := 25
	avgLatency := 30
	now := time.Now()

	device := models.Device{
		ID:          1,
		IP:          "192.168.1.100",
		MAC:         "AA:BB:CC:DD:EE:FF",
		Hostname:    "router.local",
		Vendor:      "Cisco",
		IsOnline:    true,
		FirstSeen:   time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC),
		LastSeen:    time.Date(2024, 1, 15, 14, 30, 0, 0, time.UTC),
		Notes:       "主路由器",
		IsFavorite:  true,
		LastLatency: &lastLatency,
		AvgLatency:  &avgLatency,
	}

	devices := []models.Device{device}
	filter := models.DeviceFilter{}

	mockRepo.On("List", mock.Anything, filter).Return(devices, int64(1), nil)

	var buf bytes.Buffer
	err := exportService.ExportToCSV(context.Background(), filter, &buf)
	assert.NoError(t, err)

	csvReader := csv.NewReader(strings.NewReader(buf.String()))
	records, err := csvReader.ReadAll()
	assert.NoError(t, err)

	assert.Len(t, records, 2)

	assert.Equal(t, []string{
		"ID", "IP", "MAC", "Hostname", "Vendor", "IsOnline", "FirstSeen", "LastSeen", "Notes", "IsFavorite", "LastLatency", "AvgLatency",
	}, records[0])

	assert.Equal(t, "1", records[1][0])
	assert.Equal(t, "192.168.1.100", records[1][1])
	assert.Equal(t, "AA:BB:CC:DD:EE:FF", records[1][2])
	assert.Equal(t, "router.local", records[1][3])
	assert.Equal(t, "Cisco", records[1][4])
	assert.Equal(t, "true", records[1][5])
	assert.Equal(t, "主路由器", records[1][8])
	assert.Equal(t, "true", records[1][9])
	assert.Equal(t, "25", records[1][10])
	assert.Equal(t, "30", records[1][11])
}

func TestCSVHasBOM(t *testing.T) {
	mockRepo := new(MockDeviceRepository)
	exportService := NewExportService(mockRepo)

	devices := []models.Device{
		createTestDevice(1, "192.168.1.1", "AA:BB:CC:DD:EE:01"),
	}

	filter := models.DeviceFilter{}
	mockRepo.On("List", mock.Anything, filter).Return(devices, int64(1), nil)

	var buf bytes.Buffer
	err := exportService.ExportToCSV(context.Background(), filter, &buf)
	assert.NoError(t, err)

	data := buf.Bytes()
	assert.Len(t, data, 3)
	assert.Equal(t, uint8(0xEF), data[0])
	assert.Equal(t, uint8(0xBB), data[1])
	assert.Equal(t, uint8(0xBF), data[2])
}

func TestExportToCSV_RepositoryError(t *testing.T) {
	mockRepo := new(MockDeviceRepository)
	exportService := NewExportService(mockRepo)

	filter := models.DeviceFilter{}
	mockRepo.On("List", mock.Anything, filter).Return([]models.Device{}, int64(0), assert.AnError)

	var buf bytes.Buffer
	err := exportService.ExportToCSV(context.Background(), filter, &buf)

	assert.Error(t, err)
	assert.Equal(t, assert.AnError, err)

	mockRepo.AssertExpectations(t)
}

func TestExportSelectedToCSV_DeviceNotFound(t *testing.T) {
	mockRepo := new(MockDeviceRepository)
	exportService := NewExportService(mockRepo)

	deviceIDs := []uint{999}

	mockRepo.On("GetByID", mock.Anything, uint(999)).Return((*models.Device)(nil), repository.ErrDeviceNotFound)

	var buf bytes.Buffer
	err := exportService.ExportSelectedToCSV(context.Background(), deviceIDs, &buf)

	assert.Error(t, err)
	assert.Equal(t, repository.ErrDeviceNotFound, err)

	mockRepo.AssertExpectations(t)
}

func TestWriteDevicesToCSV_NilLatency(t *testing.T) {
	mockRepo := new(MockDeviceRepository)
	exportService := NewExportService(mockRepo)

	now := time.Now()
	device := models.Device{
		ID:          1,
		IP:          "192.168.1.1",
		MAC:         "AA:BB:CC:DD:EE:01",
		Hostname:    "test",
		Vendor:      "Test",
		IsOnline:    false,
		FirstSeen:   now,
		LastSeen:    now,
		Notes:       "",
		IsFavorite:  false,
		LastLatency: nil,
		AvgLatency:  nil,
	}

	devices := []models.Device{device}
	filter := models.DeviceFilter{}
	mockRepo.On("List", mock.Anything, filter).Return(devices, int64(1), nil)

	var buf bytes.Buffer
	err := exportService.ExportToCSV(context.Background(), filter, &buf)
	assert.NoError(t, err)

	csvReader := csv.NewReader(strings.NewReader(buf.String()))
	records, err := csvReader.ReadAll()
	assert.NoError(t, err)

	assert.Len(t, records, 2)
	assert.Equal(t, "", records[1][10])
	assert.Equal(t, "", records[1][11])
}
