package scanner

import (
	"context"
	"sync"
	"time"

	"check-go-env/models"
)

type ScanProgressTracker struct {
	mu          sync.RWMutex
	totalIPs    int
	scannedIPs  int
	foundDevices int
	currentIP   string
	startTime   time.Time
	elapsedTime time.Duration
	isRunning   bool
	listeners   []chan models.ScanProgress
	cancelFunc  context.CancelFunc
}

func NewScanProgressTracker(totalIPs int) *ScanProgressTracker {
	return &ScanProgressTracker{
		totalIPs:  totalIPs,
		listeners: make([]chan models.ScanProgress, 0),
	}
}

func (t *ScanProgressTracker) Start() {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.startTime = time.Now()
	t.isRunning = true
	t.scannedIPs = 0
	t.foundDevices = 0
	t.currentIP = ""
	t.elapsedTime = 0
}

func (t *ScanProgressTracker) Update(currentIP string, found bool) {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.currentIP = currentIP
	t.scannedIPs++
	if found {
		t.foundDevices++
	}
	t.elapsedTime = time.Since(t.startTime)

	t.notifyListeners()
}

func (t *ScanProgressTracker) GetProgress() models.ScanProgress {
	t.mu.RLock()
	defer t.mu.RUnlock()

	progress := 0.0
	if t.totalIPs > 0 {
		progress = float64(t.scannedIPs) / float64(t.totalIPs)
	}

	return models.ScanProgress{
		TotalIPs:     t.totalIPs,
		ScannedIPs:   t.scannedIPs,
		FoundDevices: t.foundDevices,
		Progress:     progress,
		CurrentIP:    t.currentIP,
		ElapsedTime:  t.elapsedTime,
		IsRunning:    t.isRunning,
		StartTime:    t.startTime,
	}
}

func (t *ScanProgressTracker) AddListener() chan models.ScanProgress {
	t.mu.Lock()
	defer t.mu.Unlock()

	ch := make(chan models.ScanProgress, 10)
	t.listeners = append(t.listeners, ch)
	return ch
}

func (t *ScanProgressTracker) RemoveListener(ch chan models.ScanProgress) {
	t.mu.Lock()
	defer t.mu.Unlock()

	for i, listener := range t.listeners {
		if listener == ch {
			t.listeners = append(t.listeners[:i], t.listeners[i+1:]...)
			close(ch)
			break
		}
	}
}

func (t *ScanProgressTracker) NotifyListeners() {
	t.mu.RLock()
	defer t.mu.RUnlock()

	progress := t.getProgressWithoutLock()
	for _, listener := range t.listeners {
		select {
		case listener <- progress:
		default:
		}
	}
}

func (t *ScanProgressTracker) Stop() {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.isRunning = false
	t.elapsedTime = time.Since(t.startTime)

	t.notifyListeners()
}

func (t *ScanProgressTracker) Reset() {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.totalIPs = 0
	t.scannedIPs = 0
	t.foundDevices = 0
	t.currentIP = ""
	t.startTime = time.Time{}
	t.elapsedTime = 0
	t.isRunning = false

	for _, listener := range t.listeners {
		close(listener)
	}
	t.listeners = make([]chan models.ScanProgress, 0)
}

func (t *ScanProgressTracker) notifyListeners() {
	progress := t.getProgressWithoutLock()
	for _, listener := range t.listeners {
		select {
		case listener <- progress:
		default:
		}
	}
}

func (t *ScanProgressTracker) getProgressWithoutLock() models.ScanProgress {
	progress := 0.0
	if t.totalIPs > 0 {
		progress = float64(t.scannedIPs) / float64(t.totalIPs)
	}

	return models.ScanProgress{
		TotalIPs:     t.totalIPs,
		ScannedIPs:   t.scannedIPs,
		FoundDevices: t.foundDevices,
		Progress:     progress,
		CurrentIP:    t.currentIP,
		ElapsedTime:  t.elapsedTime,
		IsRunning:    t.isRunning,
		StartTime:    t.startTime,
	}
}
