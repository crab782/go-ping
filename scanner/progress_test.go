package scanner

import (
	"testing"
	"time"
)

func TestScanProgressTracker_Start(t *testing.T) {
	tracker := NewScanProgressTracker(100)

	if tracker.isRunning {
		t.Error("Expected isRunning to be false before Start()")
	}

	tracker.Start()

	if !tracker.isRunning {
		t.Error("Expected isRunning to be true after Start()")
	}

	if tracker.scannedIPs != 0 {
		t.Errorf("Expected scannedIPs to be 0, got %d", tracker.scannedIPs)
	}

	if tracker.foundDevices != 0 {
		t.Errorf("Expected foundDevices to be 0, got %d", tracker.foundDevices)
	}

	if tracker.startTime.IsZero() {
		t.Error("Expected startTime to be set")
	}
}

func TestScanProgressTracker_Update(t *testing.T) {
	tracker := NewScanProgressTracker(100)
	tracker.Start()

	tracker.Update("192.168.1.1", true)

	progress := tracker.GetProgress()

	if progress.ScannedIPs != 1 {
		t.Errorf("Expected ScannedIPs to be 1, got %d", progress.ScannedIPs)
	}

	if progress.FoundDevices != 1 {
		t.Errorf("Expected FoundDevices to be 1, got %d", progress.FoundDevices)
	}

	if progress.CurrentIP != "192.168.1.1" {
		t.Errorf("Expected CurrentIP to be 192.168.1.1, got %s", progress.CurrentIP)
	}

	tracker.Update("192.168.1.2", false)

	progress = tracker.GetProgress()

	if progress.ScannedIPs != 2 {
		t.Errorf("Expected ScannedIPs to be 2, got %d", progress.ScannedIPs)
	}

	if progress.FoundDevices != 1 {
		t.Errorf("Expected FoundDevices to be still 1, got %d", progress.FoundDevices)
	}
}

func TestScanProgressTracker_GetProgress(t *testing.T) {
	tracker := NewScanProgressTracker(100)
	tracker.Start()

	for i := 0; i < 50; i++ {
		tracker.Update("192.168.1.1", true)
	}

	progress := tracker.GetProgress()

	if progress.TotalIPs != 100 {
		t.Errorf("Expected TotalIPs to be 100, got %d", progress.TotalIPs)
	}

	if progress.ScannedIPs != 50 {
		t.Errorf("Expected ScannedIPs to be 50, got %d", progress.ScannedIPs)
	}

	if progress.Progress != 0.5 {
		t.Errorf("Expected Progress to be 0.5, got %f", progress.Progress)
	}

	if !progress.IsRunning {
		t.Error("Expected IsRunning to be true")
	}
}

func TestScanProgressTracker_MultipleListeners(t *testing.T) {
	tracker := NewScanProgressTracker(10)
	tracker.Start()

	listener1 := tracker.AddListener()
	listener2 := tracker.AddListener()

	if len(tracker.listeners) != 2 {
		t.Errorf("Expected 2 listeners, got %d", len(tracker.listeners))
	}

	tracker.Update("192.168.1.1", true)

	select {
	case progress1 := <-listener1:
		if progress1.ScannedIPs != 1 {
			t.Errorf("Listener1: Expected ScannedIPs to be 1, got %d", progress1.ScannedIPs)
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("Listener1 did not receive update")
	}

	select {
	case progress2 := <-listener2:
		if progress2.ScannedIPs != 1 {
			t.Errorf("Listener2: Expected ScannedIPs to be 1, got %d", progress2.ScannedIPs)
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("Listener2 did not receive update")
	}

	tracker.RemoveListener(listener1)

	if len(tracker.listeners) != 1 {
		t.Errorf("Expected 1 listener after removal, got %d", len(tracker.listeners))
	}
}

func TestScanProgressTracker_Stop(t *testing.T) {
	tracker := NewScanProgressTracker(100)
	tracker.Start()

	if !tracker.isRunning {
		t.Error("Expected isRunning to be true before Stop()")
	}

	tracker.Stop()

	if tracker.isRunning {
		t.Error("Expected isRunning to be false after Stop()")
	}

	progress := tracker.GetProgress()
	if progress.IsRunning {
		t.Error("Expected IsRunning to be false in progress")
	}
}

func TestScanProgressTracker_Reset(t *testing.T) {
	tracker := NewScanProgressTracker(100)
	tracker.Start()
	tracker.Update("192.168.1.1", true)

	listener := tracker.AddListener()

	tracker.Reset()

	if tracker.totalIPs != 0 {
		t.Errorf("Expected totalIPs to be 0, got %d", tracker.totalIPs)
	}

	if tracker.scannedIPs != 0 {
		t.Errorf("Expected scannedIPs to be 0, got %d", tracker.scannedIPs)
	}

	if tracker.foundDevices != 0 {
		t.Errorf("Expected foundDevices to be 0, got %d", tracker.foundDevices)
	}

	if tracker.isRunning {
		t.Error("Expected isRunning to be false")
	}

	if len(tracker.listeners) != 0 {
		t.Errorf("Expected 0 listeners, got %d", len(tracker.listeners))
	}

	select {
	case _, ok := <-listener:
		if ok {
			t.Error("Expected listener channel to be closed")
		}
	default:
		t.Error("Expected listener channel to be closed")
	}
}

func TestScanProgressTracker_ProgressCalculation(t *testing.T) {
	tests := []struct {
		name         string
		totalIPs     int
		scannedIPs   int
		wantProgress float64
	}{
		{"0%", 100, 0, 0.0},
		{"25%", 100, 25, 0.25},
		{"50%", 100, 50, 0.5},
		{"75%", 100, 75, 0.75},
		{"100%", 100, 100, 1.0},
		{"0 total", 0, 0, 0.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tracker := NewScanProgressTracker(tt.totalIPs)
			tracker.Start()

			for i := 0; i < tt.scannedIPs; i++ {
				tracker.Update("192.168.1.1", false)
			}

			progress := tracker.GetProgress()
			if progress.Progress != tt.wantProgress {
				t.Errorf("Expected Progress to be %f, got %f", tt.wantProgress, progress.Progress)
			}
		})
	}
}

func TestScanProgressTracker_ConcurrentAccess(t *testing.T) {
	tracker := NewScanProgressTracker(1000)
	tracker.Start()

	done := make(chan bool)

	go func() {
		for i := 0; i < 100; i++ {
			tracker.Update("192.168.1.1", true)
		}
		done <- true
	}()

	go func() {
		for i := 0; i < 100; i++ {
			tracker.GetProgress()
		}
		done <- true
	}()

	go func() {
		for i := 0; i < 100; i++ {
			tracker.NotifyListeners()
		}
		done <- true
	}()

	<-done
	<-done
	<-done

	tracker.Stop()
	progress := tracker.GetProgress()
	if progress.ScannedIPs != 100 {
		t.Errorf("Expected ScannedIPs to be 100, got %d", progress.ScannedIPs)
	}
}
