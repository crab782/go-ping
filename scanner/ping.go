package scanner

import (
	"context"
	"sync"
	"time"

	"github.com/go-ping/ping"
)

// PingScanner Ping 扫描器实现
type PingScanner struct {
	timeout time.Duration
	workers int
	mu      sync.RWMutex
	stats   ScanSummary
}

// ScanSummary 扫描统计信息
type ScanSummary struct {
	Total    int
	Scanned  int
	Found    int
	Failed   int
	Duration time.Duration
}

// NewPingScanner 创建 Ping 扫描器实例
func NewPingScanner(timeout time.Duration, workers int) *PingScanner {
	if timeout <= 0 {
		timeout = 2 * time.Second
	}
	if workers <= 0 {
		workers = 10
	}
	return &PingScanner{
		timeout: timeout,
		workers: workers,
	}
}

// Ping 单个 IP Ping 检测
// 使用 go-ping 库实现，默认 UDP 模式（无需管理员权限）
func (s *PingScanner) Ping(ctx context.Context, ip string, timeout time.Duration) (bool, int, error) {
	if timeout <= 0 {
		timeout = s.timeout
	}

	pinger, err := ping.NewPinger(ip)
	if err != nil {
		return false, 0, err
	}

	// 设置为非特权模式（UDP 模式）
	pinger.SetPrivileged(false)

	// 设置网络类型为 udp
	pinger.SetNetwork("udp")

	// 设置超时
	pinger.Timeout = timeout

	// 设置发送次数
	pinger.Count = 1

	// 设置发送间隔
	pinger.Interval = 100 * time.Millisecond

	// 使用上下文控制
	done := make(chan error, 1)
	var stats *ping.Statistics

	go func() {
		err := pinger.Run()
		stats = pinger.Statistics()
		done <- err
	}()

	select {
	case <-ctx.Done():
		pinger.Stop()
		return false, 0, ErrContextCancelled
	case err := <-done:
		if stats == nil {
			return false, 0, ErrTimeout
		}

		// 如果有响应的包，说明在线
		if stats.PacketsRecv > 0 {
			// 返回平均延迟（毫秒）
			avgLatency := int(stats.AvgRtt.Milliseconds())
			if avgLatency <= 0 {
				avgLatency = 1
			}
			return true, avgLatency, nil
		}

		// 检查是否有错误
		if err != nil {
			return false, 0, err
		}

		return false, 0, ErrTimeout
	}
}

// PingBatch 批量 Ping 检测（并发控制，支持进度回调）
func (s *PingScanner) PingBatch(ctx context.Context, ips []string, workers int, callback ProgressCallback) map[string]int {
	if len(ips) == 0 {
		return make(map[string]int)
	}

	if workers <= 0 {
		workers = s.workers
	}

	// 限制 workers 数量不超过 IP 数量
	if workers > len(ips) {
		workers = len(ips)
	}

	results := make(map[string]int)
	var mu sync.Mutex

	// 创建任务 channel
	taskChan := make(chan string, len(ips))
	// 创建完成信号
	doneChan := make(chan struct{}, workers)

	// 启动 worker 池
	for i := 0; i < workers; i++ {
		go func() {
			defer func() {
				doneChan <- struct{}{}
			}()

			for ip := range taskChan {
				// 检查上下文是否取消
				select {
				case <-ctx.Done():
					return
				default:
				}

				// 执行 Ping
				online, latency, _ := s.Ping(ctx, ip, s.timeout)

				// 记录结果
				mu.Lock()
				if online {
					results[ip] = latency
				} else {
					results[ip] = 0
				}

				current := len(results)
				found := 0
				for _, lat := range results {
					if lat > 0 {
						found++
					}
				}
				mu.Unlock()

				// 调用进度回调
				if callback != nil {
					callback(current, len(ips), found, ip, latency)
				}
			}
		}()
	}

	// 发送任务
	for _, ip := range ips {
		select {
		case <-ctx.Done():
			break
		case taskChan <- ip:
		}
	}

	// 关闭任务 channel
	close(taskChan)

	// 等待所有 worker 完成
	for i := 0; i < workers; i++ {
		select {
		case <-ctx.Done():
			break
		case <-doneChan:
		}
	}

	return results
}

// GetStats 获取扫描统计信息
func (s *PingScanner) GetStats() ScanSummary {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.stats
}

// SetWorkers 设置 worker 数量
func (s *PingScanner) SetWorkers(workers int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.workers = workers
}

// SetTimeout 设置超时时间
func (s *PingScanner) SetTimeout(timeout time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.timeout = timeout
}
