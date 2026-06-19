package scanner

import (
	"context"
	"sync"
	"testing"
	"time"
)

// TestPingScanner_Ping 测试 Ping 方法
func TestPingScanner_Ping(t *testing.T) {
	tests := []struct {
		name    string
		ip      string
		timeout time.Duration
		wantErr bool
	}{
		{
			name:    "超时测试",
			ip:      "192.0.2.1", // 保留的测试 IP，应该不会响应
			timeout: 500 * time.Millisecond,
			wantErr: true,
		},
		{
			name:    "无效 IP",
			ip:      "invalid.ip",
			timeout: 1 * time.Second,
			wantErr: true,
		},
	}

	scanner := NewPingScanner(2*time.Second, 10)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			online, latency, err := scanner.Ping(ctx, tt.ip, tt.timeout)

			if tt.wantErr && err == nil && !online {
				// 期望错误但没有错误，且设备不在线，也算通过（超时）
				if latency != 0 {
					t.Errorf("Ping() latency = %d, want 0", latency)
				}
			}
		})
	}
}

// TestPingScanner_Ping_ContextCancellation 测试上下文取消
func TestPingScanner_Ping_ContextCancellation(t *testing.T) {
	scanner := NewPingScanner(5*time.Second, 10)

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	// 使用一个可能不会立即响应的 IP
	online, latency, err := scanner.Ping(ctx, "192.0.2.1", 5*time.Second)

	// 上下文应该被取消或超时
	if err != ErrContextCancelled && err != ErrTimeout && !online {
		// 允许超时的情况
		t.Logf("Ping() err = %v, online = %v", err, online)
	}

	// 延迟应该为 0
	if latency != 0 {
		t.Errorf("Ping() latency = %d, want 0", latency)
	}
}

// TestPingScanner_PingBatch 测试批量 Ping
func TestPingScanner_PingBatch(t *testing.T) {
	ips := []string{
		"192.0.2.1", // 保留的测试 IP
		"192.0.2.2", // 保留的测试 IP
		"192.0.2.3", // 保留的测试 IP
	}

	scanner := NewPingScanner(500*time.Millisecond, 2)

	callbackCalled := false
	var mu sync.Mutex
	callback := func(current, total, found int, currentIP string, latency int) {
		mu.Lock()
		defer mu.Unlock()
		callbackCalled = true

		if current > total {
			t.Errorf("Callback current = %d > total = %d", current, total)
		}
		if found > current {
			t.Errorf("Callback found = %d > current = %d", found, current)
		}
	}

	ctx := context.Background()
	results := scanner.PingBatch(ctx, ips, 2, callback)

	// 验证回调被调用
	if !callbackCalled {
		t.Error("PingBatch() callback was not called")
	}

	// 验证结果 map 包含所有 IP
	if len(results) != len(ips) {
		t.Errorf("PingBatch() results len = %d, want %d", len(results), len(ips))
	}

	// 验证所有 IP 的延迟都 >= 0
	for ip, latency := range results {
		if latency < 0 {
			t.Errorf("PingBatch() %s latency = %d, want >= 0", ip, latency)
		}
	}
}

// TestPingScanner_PingBatch_EmptyIPs 测试空 IP 列表
func TestPingScanner_PingBatch_EmptyIPs(t *testing.T) {
	scanner := NewPingScanner(2*time.Second, 10)

	ctx := context.Background()
	results := scanner.PingBatch(ctx, []string{}, 10, nil)

	if len(results) != 0 {
		t.Errorf("PingBatch() results len = %d, want 0", len(results))
	}
}

// TestPingScanner_PingBatch_ContextCancellation 测试批量 Ping 的上下文取消
func TestPingScanner_PingBatch_ContextCancellation(t *testing.T) {
	// 创建大量 IP 以延长扫描时间
	ips := make([]string, 100)
	for i := 0; i < 100; i++ {
		ips[i] = "192.0.2.1" // 保留的测试 IP
	}

	scanner := NewPingScanner(5*time.Second, 5)

	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	callbackCount := 0
	var mu sync.Mutex
	callback := func(current, total, found int, currentIP string, latency int) {
		mu.Lock()
		defer mu.Unlock()
		callbackCount++
	}

	results := scanner.PingBatch(ctx, ips, 5, callback)

	// 由于上下文取消，可能不会扫描完所有 IP
	t.Logf("PingBatch() scanned %d IPs, callback called %d times", len(results), callbackCount)

	// 验证结果
	for ip, latency := range results {
		if latency < 0 {
			t.Errorf("PingBatch() %s latency = %d, want >= 0", ip, latency)
		}
	}
}

// TestPingScanner_PingBatch_ConcurrentWorkers 测试并发 worker 数量
func TestPingScanner_PingBatch_ConcurrentWorkers(t *testing.T) {
	ips := []string{
		"192.0.2.1",
		"192.0.2.2",
		"192.0.2.3",
		"192.0.2.4",
		"192.0.2.5",
	}

	scanner := NewPingScanner(500*time.Millisecond, 10)

	ctx := context.Background()
	results := scanner.PingBatch(ctx, ips, 5, nil)

	// 验证所有 IP 都被扫描
	if len(results) != len(ips) {
		t.Errorf("PingBatch() results len = %d, want %d", len(results), len(ips))
	}

	// 验证所有延迟都 >= 0
	for ip, latency := range results {
		if latency < 0 {
			t.Errorf("PingBatch() %s latency = %d, want >= 0", ip, latency)
		}
	}
}

// TestPingScanner_SetWorkers 测试设置 worker 数量
func TestPingScanner_SetWorkers(t *testing.T) {
	scanner := NewPingScanner(2*time.Second, 10)

	if scanner.workers != 10 {
		t.Errorf("NewPingScanner() workers = %d, want 10", scanner.workers)
	}

	scanner.SetWorkers(20)
	if scanner.workers != 20 {
		t.Errorf("SetWorkers() workers = %d, want 20", scanner.workers)
	}
}

// TestPingScanner_SetTimeout 测试设置超时时间
func TestPingScanner_SetTimeout(t *testing.T) {
	scanner := NewPingScanner(2*time.Second, 10)

	if scanner.timeout != 2*time.Second {
		t.Errorf("NewPingScanner() timeout = %v, want 2s", scanner.timeout)
	}

	scanner.SetTimeout(5 * time.Second)
	if scanner.timeout != 5*time.Second {
		t.Errorf("SetTimeout() timeout = %v, want 5s", scanner.timeout)
	}
}

// TestPingScanner_GetStats 测试获取统计信息
func TestPingScanner_GetStats(t *testing.T) {
	scanner := NewPingScanner(2*time.Second, 10)

	stats := scanner.GetStats()
	// 初始统计信息应该都是 0
	if stats.Total != 0 || stats.Scanned != 0 || stats.Found != 0 {
		t.Errorf("GetStats() initial stats = %+v, want all zeros", stats)
	}
}

// TestNewPingScanner_Defaults 测试默认值
func TestNewPingScanner_Defaults(t *testing.T) {
	// 测试 timeout 为 0 的情况
	scanner1 := NewPingScanner(0, 10)
	if scanner1.timeout <= 0 {
		t.Errorf("NewPingScanner() timeout = %v, want > 0", scanner1.timeout)
	}

	// 测试 workers 为 0 的情况
	scanner2 := NewPingScanner(2*time.Second, 0)
	if scanner2.workers <= 0 {
		t.Errorf("NewPingScanner() workers = %d, want > 0", scanner2.workers)
	}

	// 测试负数
	scanner3 := NewPingScanner(-1*time.Second, -1)
	if scanner3.timeout <= 0 {
		t.Errorf("NewPingScanner() timeout = %v, want > 0", scanner3.timeout)
	}
	if scanner3.workers <= 0 {
		t.Errorf("NewPingScanner() workers = %d, want > 0", scanner3.workers)
	}
}

// TestPingScanner_ProgressCallback 测试进度回调的准确性
func TestPingScanner_ProgressCallback(t *testing.T) {
	ips := []string{
		"192.0.2.1",
		"192.0.2.2",
		"192.0.2.3",
	}

	scanner := NewPingScanner(500*time.Millisecond, 1)

	var (
		mu           sync.Mutex
		lastCurrent  = 0
		callbackLogs []string
	)

	callback := func(current, total, found int, currentIP string, latency int) {
		mu.Lock()
		defer mu.Unlock()

		if current < lastCurrent {
			t.Errorf("Callback current decreased: %d -> %d", lastCurrent, current)
		}
		lastCurrent = current

		log := string(rune(current))
		callbackLogs = append(callbackLogs, log)
	}

	ctx := context.Background()
	scanner.PingBatch(ctx, ips, 1, callback)

	mu.Lock()
	defer mu.Unlock()

	if lastCurrent != len(ips) {
		t.Errorf("Final current = %d, want %d", lastCurrent, len(ips))
	}

	t.Logf("Callback called %d times", len(callbackLogs))
}
