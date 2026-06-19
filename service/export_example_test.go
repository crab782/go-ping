package service_test

import (
	"bytes"
	"context"
	"fmt"
	"time"

	"check-go-env/models"
	"check-go-env/service"
)

type exampleDeviceRepo struct{}

func (r *exampleDeviceRepo) Create(ctx context.Context, device *models.Device) error {
	return nil
}

func (r *exampleDeviceRepo) GetByID(ctx context.Context, id uint) (*models.Device, error) {
	return nil, nil
}

func (r *exampleDeviceRepo) GetByIP(ctx context.Context, ip string) (*models.Device, error) {
	return nil, nil
}

func (r *exampleDeviceRepo) GetByMAC(ctx context.Context, mac string) (*models.Device, error) {
	return nil, nil
}

func (r *exampleDeviceRepo) List(ctx context.Context, filter models.DeviceFilter) ([]models.Device, int64, error) {
	now := time.Now()
	lastLatency := 25
	avgLatency := 30

	devices := []models.Device{
		{
			ID:          1,
			IP:          "192.168.1.1",
			MAC:         "AA:BB:CC:DD:EE:01",
			Hostname:    "router.local",
			Vendor:      "Cisco",
			IsOnline:    true,
			FirstSeen:   time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC),
			LastSeen:    time.Date(2024, 1, 15, 14, 30, 0, 0, time.UTC),
			Notes:       "主路由器",
			IsFavorite:  true,
			LastLatency: &lastLatency,
			AvgLatency:  &avgLatency,
		},
		{
			ID:          2,
			IP:          "192.168.1.2",
			MAC:         "AA:BB:CC:DD:EE:02",
			Hostname:    "pc-office",
			Vendor:      "Dell",
			IsOnline:    false,
			FirstSeen:   time.Date(2024, 1, 5, 9, 0, 0, 0, time.UTC),
			LastSeen:    time.Date(2024, 1, 14, 18, 0, 0, 0, time.UTC),
			Notes:       "办公室电脑",
			IsFavorite:  false,
			LastLatency: nil,
			AvgLatency:  nil,
		},
	}
	return devices, int64(2), nil
}

func (r *exampleDeviceRepo) ListHistory(ctx context.Context, limit int) ([]models.Device, error) {
	return []models.Device{}, nil
}

func (r *exampleDeviceRepo) UpdateOnlineStatus(ctx context.Context, ip string, online bool) error {
	return nil
}

func (r *exampleDeviceRepo) BatchUpdateOnline(ctx context.Context, onlineIPs []string) error {
	return nil
}

func (r *exampleDeviceRepo) Search(ctx context.Context, keyword string) ([]models.Device, error) {
	return []models.Device{}, nil
}

func (r *exampleDeviceRepo) Update(ctx context.Context, device *models.Device) error {
	return nil
}

func (r *exampleDeviceRepo) Delete(ctx context.Context, id uint) error {
	return nil
}

func ExampleExportService_ExportToCSV() {
	repo := &exampleDeviceRepo{}
	exportService := service.NewExportService(repo)

	filter := models.DeviceFilter{
		OnlineOnly: false,
	}

	var buf bytes.Buffer
	err := exportService.ExportToCSV(context.Background(), filter, &buf)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("Exported %d bytes\n", buf.Len())
	fmt.Println("CSV content preview:")
	content := buf.String()
	if len(content) > 200 {
		fmt.Println(content[:200])
	} else {
		fmt.Println(content)
	}
}

func ExampleExportService_ExportSelectedToCSV() {
	repo := &exampleDeviceRepo{}
	exportService := service.NewExportService(repo)

	deviceIDs := []uint{1, 2}

	var buf bytes.Buffer
	err := exportService.ExportSelectedToCSV(context.Background(), deviceIDs, &buf)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("Exported %d bytes\n", buf.Len())
	fmt.Println("Selected devices exported successfully")
}
