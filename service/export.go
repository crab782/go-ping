package service

import (
	"context"
	"encoding/csv"
	"io"
	"strconv"
	"unicode/utf8"

	"check-go-env/models"
	"check-go-env/repository"
)

type ExportService interface {
	ExportToCSV(ctx context.Context, filter models.DeviceFilter, writer io.Writer) error
	ExportSelectedToCSV(ctx context.Context, deviceIDs []uint, writer io.Writer) error
}

type ExportServiceImpl struct {
	deviceRepo repository.DeviceRepository
}

func NewExportService(deviceRepo repository.DeviceRepository) ExportService {
	return &ExportServiceImpl{
		deviceRepo: deviceRepo,
	}
}

func (s *ExportServiceImpl) ExportToCSV(ctx context.Context, filter models.DeviceFilter, writer io.Writer) error {
	filter.Page = 0
	filter.PageSize = 0

	devices, _, err := s.deviceRepo.List(ctx, filter)
	if err != nil {
		return err
	}

	return s.writeDevicesToCSV(devices, writer)
}

func (s *ExportServiceImpl) ExportSelectedToCSV(ctx context.Context, deviceIDs []uint, writer io.Writer) error {
	if len(deviceIDs) == 0 {
		return s.writeDevicesToCSV([]models.Device{}, writer)
	}

	devices := make([]models.Device, 0, len(deviceIDs))
	for _, id := range deviceIDs {
		device, err := s.deviceRepo.GetByID(ctx, id)
		if err != nil {
			return err
		}
		if device != nil {
			devices = append(devices, *device)
		}
	}

	return s.writeDevicesToCSV(devices, writer)
}

func (s *ExportServiceImpl) writeDevicesToCSV(devices []models.Device, writer io.Writer) error {
	if _, err := writer.Write([]byte("\xef\xbb\xbf")); err != nil {
		return err
	}

	csvWriter := csv.NewWriter(writer)

	headers := []string{"ID", "IP", "MAC", "Hostname", "Vendor", "IsOnline", "FirstSeen", "LastSeen", "Notes", "IsFavorite", "LastLatency", "AvgLatency"}
	if err := csvWriter.Write(headers); err != nil {
		return err
	}

	for _, device := range devices {
		record := []string{
			strconv.FormatUint(uint64(device.ID), 10),
			device.IP,
			device.MAC,
			device.Hostname,
			device.Vendor,
			strconv.FormatBool(device.IsOnline),
			device.FirstSeen.Format("2006-01-02T15:04:05Z07:00"),
			device.LastSeen.Format("2006-01-02T15:04:05Z07:00"),
			device.Notes,
			strconv.FormatBool(device.IsFavorite),
		}

		if device.LastLatency != nil {
			record = append(record, strconv.Itoa(*device.LastLatency))
		} else {
			record = append(record, "")
		}

		if device.AvgLatency != nil {
			record = append(record, strconv.Itoa(*device.AvgLatency))
		} else {
			record = append(record, "")
		}

		if err := csvWriter.Write(record); err != nil {
			return err
		}
	}

	csvWriter.Flush()
	if err := csvWriter.Error(); err != nil {
		return err
	}

	return nil
}

func validateUTF8(data string) bool {
	return utf8.ValidString(data)
}
