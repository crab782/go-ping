package scanner

import (
	"context"
	"sync"
	"testing"
	"time"
)

func TestARPScanner_GetFromCache(t *testing.T) {
	scanner := NewARPScanner()

	t.Run("cache miss", func(t *testing.T) {
		_, ok := scanner.getFromCache("192.168.1.1")
		if ok {
			t.Error("expected cache miss, but got hit")
		}
	})

	t.Run("cache hit", func(t *testing.T) {
		scanner.addToCache("192.168.1.1", "aa:bb:cc:dd:ee:ff")
		
		mac, ok := scanner.getFromCache("192.168.1.1")
		if !ok {
			t.Error("expected cache hit, but got miss")
		}
		if mac != "aa:bb:cc:dd:ee:ff" {
			t.Errorf("expected aa:bb:cc:dd:ee:ff, got %s", mac)
		}
	})

	t.Run("cache expired", func(t *testing.T) {
		scanner.cache.Store("192.168.1.2", &macEntry{
			mac:       "11:22:33:44:55:66",
			timestamp: time.Now().Add(-10 * time.Minute),
			ttl:       5 * time.Minute,
		})

		_, ok := scanner.getFromCache("192.168.1.2")
		if ok {
			t.Error("expected expired cache to be missed")
		}
	})
}

func TestARPScanner_AddToCache(t *testing.T) {
	scanner := NewARPScanner()

	scanner.addToCache("192.168.1.100", "aa:bb:cc:11:22:33")

	val, ok := scanner.cache.Load("192.168.1.100")
	if !ok {
		t.Error("expected entry to be added to cache")
	}

	entry := val.(*macEntry)
	if entry.mac != "aa:bb:cc:11:22:33" {
		t.Errorf("expected mac aa:bb:cc:11:22:33, got %s", entry.mac)
	}

	if time.Since(entry.timestamp) > time.Second {
		t.Error("timestamp should be recent")
	}

	if entry.ttl != arpCacheTTL {
		t.Errorf("expected ttl %v, got %v", arpCacheTTL, entry.ttl)
	}
}

func TestARPScanner_ClearCache(t *testing.T) {
	scanner := NewARPScanner()

	scanner.addToCache("192.168.1.1", "aa:bb:cc:dd:ee:ff")
	scanner.addToCache("192.168.1.2", "11:22:33:44:55:66")

	scanner.ClearCache()

	_, ok := scanner.getFromCache("192.168.1.1")
	if ok {
		t.Error("expected cache to be cleared")
	}

	_, ok = scanner.getFromCache("192.168.1.2")
	if ok {
		t.Error("expected cache to be cleared")
	}
}

func TestARPScanner_CleanExpiredCache(t *testing.T) {
	scanner := NewARPScanner()

	scanner.cache.Store("192.168.1.1", &macEntry{
		mac:       "aa:bb:cc:dd:ee:ff",
		timestamp: time.Now().Add(-10 * time.Minute),
		ttl:       5 * time.Minute,
	})

	scanner.cache.Store("192.168.1.2", &macEntry{
		mac:       "11:22:33:44:55:66",
		timestamp: time.Now(),
		ttl:       5 * time.Minute,
	})

	scanner.CleanExpiredCache()

	_, ok := scanner.getFromCache("192.168.1.1")
	if ok {
		t.Error("expected expired entry to be cleaned")
	}

	_, ok = scanner.getFromCache("192.168.1.2")
	if !ok {
		t.Error("expected valid entry to remain")
	}
}

func TestARPScanner_GetMAC_WithCache(t *testing.T) {
	scanner := NewARPScanner()

	scanner.addToCache("192.168.1.50", "de:ad:be:ef:ca:fe")

	ctx := context.Background()
	mac, err := scanner.GetMAC(ctx, "192.168.1.50")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if mac != "de:ad:be:ef:ca:fe" {
		t.Errorf("expected de:ad:be:ef:ca:fe, got %s", mac)
	}
}

func TestARPScanner_GetMAC_InvalidIP(t *testing.T) {
	scanner := NewARPScanner()

	ctx := context.Background()
	_, err := scanner.GetMAC(ctx, "invalid-ip")
	if err == nil {
		t.Error("expected error for invalid IP")
	}
}

func TestARPScanner_GetMAC_ContextCancelled(t *testing.T) {
	scanner := NewARPScanner()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := scanner.GetMAC(ctx, "192.168.1.1")
	if err == nil {
		t.Error("expected error when context is cancelled")
	}
}

func TestARPScanner_CacheThreadSafety(t *testing.T) {
	scanner := NewARPScanner()

	var wg sync.WaitGroup
	numGoroutines := 100
	numOperations := 100

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < numOperations; j++ {
				ip := "192.168.1." + string(rune('0'+id))
				scanner.addToCache(ip, "aa:bb:cc:dd:ee:ff")
				scanner.getFromCache(ip)
			}
		}(i)
	}

	wg.Wait()
}

func TestARPScanner_CacheTTL(t *testing.T) {
	scanner := NewARPScanner()

	scanner.cache.Store("192.168.1.1", &macEntry{
		mac:       "aa:bb:cc:dd:ee:ff",
		timestamp: time.Now(),
		ttl:       100 * time.Millisecond,
	})

	_, ok := scanner.getFromCache("192.168.1.1")
	if !ok {
		t.Error("expected cache hit before TTL")
	}

	time.Sleep(150 * time.Millisecond)

	_, ok = scanner.getFromCache("192.168.1.1")
	if ok {
		t.Error("expected cache miss after TTL")
	}
}

func TestFormatMAC(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"AA:BB:CC:DD:EE:FF", "AA:BB:CC:DD:EE:FF"},
		{"aa:bb:cc:dd:ee:ff", "aa:bb:cc:dd:ee:ff"},
		{"11:22:33:44:55:66", "11:22:33:44:55:66"},
	}

	for _, tt := range tests {
		result := formatMAC(tt.input)
		if result != tt.expected {
			t.Errorf("formatMAC(%s) = %s; expected %s", tt.input, result, tt.expected)
		}
	}
}

func TestNewARPScanner(t *testing.T) {
	scanner := NewARPScanner()
	if scanner == nil {
		t.Error("expected non-nil scanner")
	}
}
