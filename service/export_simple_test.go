package service_test

import (
	"bytes"
	"context"
	"encoding/csv"
	"strings"
	"testing"
	"time"

	"check-go-env/models"
	"check-go-env/service"
)

type simpleDeviceRepo struct{}

func (r *simpleDeviceRepo) Create(ctx context.Context, device *models.Device) error {
	return nil
}

func (r *simpleDeviceRepo) GetByID(ctx context.Context, id uint) (*models.Device, error) {
	if id == 1 {
		lastLatency := 25
		avgLatency := 30
		now := time.Now()
		return &models.Device{
			ID:          1,
			IP:          "192.168.1.1",
			MAC:         "AA:BB:CC:DD:EE:01",
			Hostname:    "test-host",
			Vendor:      "Test Vendor",
			IsOnline:    true,
			FirstSeen:   now,
			LastSeen:    now,
			Notes:       "测试备注",
			IsFavorite:  true,
			LastLatency: &lastLatency,
			AvgLatency:  &avgLatency,
		}, nil
	}
	return nil, nil
}

func (r *simpleDeviceRepo) GetByIP(ctx context.Context, ip string) (*models.Device, error) {
	return nil, nil
}

func (r *simpleDeviceRepo) GetByMAC(ctx context.Context, mac string) (*models.Device, error) {
	return nil, nil
}

func (r *simpleDeviceRepo) List(ctx context.Context, filter models.DeviceFilter) ([]models.Device, int64, error) {
	lastLatency := 25
	avgLatency := 30
	now := time.Now()
	
	devices := []models.Device{
		{
			ID:          1,
			IP:          "192.168.1.1",
			MAC:         "AA:BB:CC:DD:EE:01",
			Hostname:    "test-host-1",
			Vendor:      "Vendor 1",
			IsOnline:    true,
			FirstSeen:   now,
			LastSeen:    now,
			Notes:       "备注 1",
			IsFavorite:  true,
			LastLatency: &lastLatency,
			AvgLatency:  &avgLatency,
		},
		{
			ID:          2,
			IP:          "192.168.1.2",
			MAC:         "AA:BB:CC:DD:EE:02",
			Hostname:    "test-host-2",
			Vendor:      "Vendor 2",
			IsOnline:    false,
			FirstSeen:   now,
			LastSeen:    now,
			Notes:       "备注 2",
			IsFavorite:  false,
			LastLatency: nil,
			AvgLatency:  nil,
		},
	}
	return devices, int64(2), nil
}

func (r *simpleDeviceRepo) ListHistory(ctx context.Context, limit int) ([]models.Device, error) {
	return []models.Device{}, nil
}

func (r *simpleDeviceRepo) UpdateOnlineStatus(ctx context.Context, ip string, online bool) error {
	return nil
}

func (r *simpleDeviceRepo) BatchUpdateOnline(ctx context.Context, onlineIPs []string) error {
	return nil
}

func (r *simpleDeviceRepo) Search(ctx context.Context, keyword string) ([]models.Device, error) {
	return []models.Device{}, nil
}

func (r *simpleDeviceRepo) Update(ctx context.Context, device *models.Device) error {
	return nil
}

func (r *simpleDeviceRepo) Delete(ctx context.Context, id uint) error {
	return nil
}

func TestExportToCSV(t *testing.T) {
	repo := &simpleDeviceRepo{}
	exportService := service.NewExportService(repo)

	filter := models.DeviceFilter{}
	var buf bytes.Buffer
	
	err := exportService.ExportToCSV(context.Background(), filter, &buf)
	if err != nil {
		t.Fatalf("ExportToCSV failed: %v", err)
	}

	content := buf.String()
	if content == "" {
		t.Fatal("CSV content is empty")
	}

	if !strings.Contains(content, "ID,IP,MAC,Hostname,Vendor,IsOnline,FirstSeen,LastSeen,Notes,IsFavorite,LastLatency,AvgLatency") {
		t.Errorf("CSV header not found in content")
	}

	if !strings.Contains(content, "192.168.1.1") {
		t.Errorf("Device IP 192.168.1.1 not found")
	}

	if !strings.Contains(content, "192.168.1.2") {
		t.Errorf("Device IP 192.168.1.2 not found")
	}

	if !strings.Contains(content, "测试备注") {
		t.Errorf("Chinese characters not found")
	}

	data := buf.Bytes()
	if len(data) < 3 || data[0] != 0xEF || data[1] != 0xBB || data[2] != 0xBF {
		t.Errorf("BOM header not found")
	}

	csvReader := csv.NewReader(strings.NewReader(content))
	records, err := csvReader.ReadAll()
	if err != nil {
		t.Fatalf("Failed to parse CSV: %v", err)
	}

	if len(records) != 3 {
		t.Fatalf("Expected 3 records (header + 2 devices), got %d", len(records))
	}

	if records[0][0] != "ID" || records[0][11] != "AvgLatency" {
		t.Errorf("Header incorrect: %v", records[0])
	}

	if records[1][0] != "1" || records[1][1] != "192.168.1.1" {
		t.Errorf("First device data incorrect: %v", records[1])
	}

	if records[2][10] != "" || records[2][11] != "" {
		t.Errorf("Nil latency should be empty strings, got: %v, %v", records[2][10], records[2][11])
	}
}

func TestExportSelectedToCSV(t *testing.T) {
	repo := &simpleDeviceRepo{}
	exportService := service.NewExportService(repo)

	deviceIDs := []uint{1}
	var buf bytes.Buffer
	
	err := exportService.ExportSelectedToCSV(context.Background(), deviceIDs, &buf)
	if err != nil {
		t.Fatalf("ExportSelectedToCSV failed: %v", err)
	}

	content := buf.String()
	if !strings.Contains(content, "192.168.1.1") {
		t.Errorf("Selected device not found")
	}

	csvReader := csv.NewReader(strings.NewReader(content))
	records, err := csvReader.ReadAll()
	if err != nil {
		t.Fatalf("Failed to parse CSV: %v", err)
	}

	if len(records) != 2 {
		t.Fatalf("Expected 2 records (header + 1 device), got %d", len(records))
	}
}

func TestExportSelectedToCSV_Empty(t *testing.T) {
	repo := &simpleDeviceRepo{}
	exportService := service.NewExportService(repo)

	deviceIDs := []uint{}
	var buf bytes.Buffer
	
	err := exportService.ExportSelectedToCSV(context.Background(), deviceIDs, &buf)
	if err != nil {
		t.Fatalf("ExportSelectedToCSV failed: %v", err)
	}

	csvReader := csv.NewReader(strings.NewReader(buf.String()))
	records, err := csvReader.ReadAll()
	if err != nil {
		t.Fatalf("Failed to parse CSV: %v", err)
	}

	if len(records) != 1 {
		t.Fatalf("Expected 1 record (header only), got %d", len(records))
	}
}
