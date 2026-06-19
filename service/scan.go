package service

import (
	"context"
	"errors"
	"net"
	"strings"
	"sync"
	"time"

	"check-go-env/models"
	"check-go-env/repository"
	"check-go-env/scanner"
)

var (
	ErrScanAlreadyRunning = errors.New("scan already running")
	ErrScanNotRunning     = errors.New("no scan running")
)

type ScanOptions struct {
	IPRange   string `json:"ip_range"`
	Timeout   int    `json:"timeout"`
	Workers   int    `json:"workers"`
	TriggeredBy string `json:"triggered_by"`
}

type ScanStatus struct {
	Running      bool      `json:"running"`
	Progress     float64   `json:"progress"`
	Found        int       `json:"found"`
	Total        int       `json:"total"`
	CurrentIP    string    `json:"current_ip"`
	ElapsedTime  string    `json:"elapsed_time"`
	StartedAt    time.Time `json:"started_at"`
}

type ScanService interface {
	StartScan(ctx context.Context, opts ScanOptions) (*models.ScanHistory, error)
	GetScanStatus() ScanStatus
	StopScan(ctx context.Context) error
	GetScanHistory(ctx context.Context, page, size int) ([]models.ScanHistory, int64, error)
}

type ScanServiceImpl struct {
	scanner         scanner.Scanner
	deviceRepo      repository.DeviceRepository
	pingResultRepo  repository.PingResultRepository
	scanHistoryRepo repository.ScanHistoryRepository
	ouiLookup       *scanner.OUILookup
	mu              sync.Mutex
	currentScan     *models.ScanHistory
	currentCancel   context.CancelFunc
	progressTracker *scanner.ScanProgressTracker
}

func NewScanService(
	sc scanner.Scanner,
	deviceRepo repository.DeviceRepository,
	pingResultRepo repository.PingResultRepository,
	scanHistoryRepo repository.ScanHistoryRepository,
	ouiLookup *scanner.OUILookup,
) ScanService {
	return &ScanServiceImpl{
		scanner:         sc,
		deviceRepo:      deviceRepo,
		pingResultRepo:  pingResultRepo,
		scanHistoryRepo: scanHistoryRepo,
		ouiLookup:       ouiLookup,
	}
}

func (s *ScanServiceImpl) StartScan(ctx context.Context, opts ScanOptions) (*models.ScanHistory, error) {
	s.mu.Lock()
	if s.currentScan != nil && s.currentScan.Status == "running" {
		s.mu.Unlock()
		return nil, ErrScanAlreadyRunning
	}

	if opts.IPRange == "" {
		s.mu.Unlock()
		return nil, errors.New("ip_range is required")
	}

	if opts.Timeout <= 0 {
		opts.Timeout = 1000
	}
	if opts.Workers <= 0 {
		opts.Workers = 50
	}
	if opts.TriggeredBy == "" {
		opts.TriggeredBy = "manual"
	}

	ips, err := s.scanner.ParseCIDR(opts.IPRange)
	if err != nil {
		s.mu.Unlock()
		return nil, err
	}
	total := len(ips)

	history := &models.ScanHistory{
		StartedAt:    time.Now(),
		Status:       "running",
		IPRange:      opts.IPRange,
		TotalIPs:     total,
		ScannedIPs:   0,
		FoundDevices: 0,
		Progress:     0.0,
		TriggeredBy:  opts.TriggeredBy,
	}

	if err := s.scanHistoryRepo.Create(ctx, history); err != nil {
		s.mu.Unlock()
		return nil, err
	}

	s.currentScan = history

	scanCtx, cancel := context.WithCancel(context.Background())
	s.currentCancel = cancel

	s.progressTracker = scanner.NewScanProgressTracker(total)
	s.progressTracker.Start()

	s.mu.Unlock()

	go func() {
		s.executeScan(scanCtx, ips, opts.Timeout, opts.Workers)
	}()

	return history, nil
}

func (s *ScanServiceImpl) executeScan(ctx context.Context, ips []string, timeout, workers int) {
	defer func() {
		s.mu.Lock()
		defer s.mu.Unlock()

		if s.progressTracker != nil {
			s.progressTracker.Stop()
		}

		if s.currentScan != nil && s.currentScan.Status == "running" {
			completed := time.Now()
			s.currentScan.Status = "completed"
			s.currentScan.CompletedAt = &completed
			_ = s.scanHistoryRepo.Update(ctx, s.currentScan)
		}
	}()

	foundCount := 0

	callback := func(current, total, found int, currentIP string, latency int) {
		s.mu.Lock()
		defer s.mu.Unlock()

		if s.currentScan == nil {
			return
		}

		s.currentScan.ScannedIPs = current
		s.currentScan.FoundDevices = found
		s.currentScan.Progress = float64(current) / float64(total)

		if s.progressTracker != nil {
			s.progressTracker.Update(currentIP, latency > 0)
		}

		if latency > 0 {
			foundCount = found
			s.saveDevice(ctx, currentIP, latency)
		}
	}

	_ = s.scanner.PingBatch(ctx, ips, workers, callback)

	s.mu.Lock()
	if s.currentScan != nil {
		s.currentScan.FoundDevices = foundCount
	}
	s.mu.Unlock()
}

func (s *ScanServiceImpl) saveDevice(ctx context.Context, ip string, latency int) {
	mac, err := s.scanner.GetMAC(ctx, ip)
	if err != nil {
		mac = ""
	}

	vendor := ""
	if mac != "" {
		vendor = s.ouiLookup.Lookup(mac)
	}

	hostname, _ := net.LookupAddr(ip)
	if len(hostname) > 0 {
		hostname[0] = strings.TrimSuffix(hostname[0], ".")
	}

	device := &models.Device{
		IP:          ip,
		MAC:         mac,
		Hostname:    hostname[0],
		Vendor:      vendor,
		IsOnline:    true,
		LastSeen:    time.Now(),
		LastLatency: &latency,
	}

	existing, _ := s.deviceRepo.GetByIP(ctx, ip)
	if existing != nil {
		device.ID = existing.ID
		device.IsFavorite = existing.IsFavorite
		device.Notes = existing.Notes
		if existing.AvgLatency != nil {
			newAvg := (*existing.AvgLatency + latency) / 2
			device.AvgLatency = &newAvg
		} else {
			device.AvgLatency = &latency
		}
		_ = s.deviceRepo.Update(ctx, device)
	} else {
		device.AvgLatency = &latency
		_ = s.deviceRepo.Create(ctx, device)
	}

	pingResult := &models.PingResult{
		DeviceID:  device.ID,
		Success:   true,
		LatencyMs: &latency,
	}
	_ = s.pingResultRepo.Create(ctx, pingResult)
}

func (s *ScanServiceImpl) GetScanStatus() ScanStatus {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.currentScan == nil || s.currentScan.Status != "running" {
		return ScanStatus{
			Running: false,
		}
	}

	elapsed := time.Since(s.currentScan.StartedAt)

	return ScanStatus{
		Running:     true,
		Progress:    s.currentScan.Progress,
		Found:       s.currentScan.FoundDevices,
		Total:       s.currentScan.TotalIPs,
		CurrentIP:   "",
		ElapsedTime: elapsed.String(),
		StartedAt:   s.currentScan.StartedAt,
	}
}

func (s *ScanServiceImpl) StopScan(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.currentScan == nil || s.currentScan.Status != "running" {
		return ErrScanNotRunning
	}

	if s.currentCancel != nil {
		s.currentCancel()
	}

	if s.progressTracker != nil {
		s.progressTracker.Stop()
	}

	failed := "failed"
	s.currentScan.Status = failed
	completed := time.Now()
	s.currentScan.CompletedAt = &completed
	_ = s.scanHistoryRepo.Update(ctx, s.currentScan)

	s.currentScan = nil
	s.currentCancel = nil

	return nil
}

func (s *ScanServiceImpl) GetScanHistory(ctx context.Context, page, size int) ([]models.ScanHistory, int64, error) {
	if page <= 0 {
		page = 1
	}
	if size <= 0 {
		size = 20
	}

	return s.scanHistoryRepo.List(ctx, page, size)
}
