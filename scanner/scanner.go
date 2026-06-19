package scanner

import (
	"context"
	"errors"
	"time"
)

// 错误类型定义
var (
	ErrNetworkUnreachable = errors.New("network unreachable")
	ErrPermissionDenied   = errors.New("permission denied, try UDP mode")
	ErrTimeout            = errors.New("ping timeout")
	ErrContextCancelled   = errors.New("context cancelled")
)

// ProgressCallback 进度回调函数类型
// 参数：
//   - current: 当前已扫描的 IP 数量
//   - total: 总 IP 数量
//   - found: 已发现的设备数量
//   - currentIP: 当前正在扫描的 IP
//   - latency: 当前 IP 的延迟（毫秒），失败时为 0
type ProgressCallback func(current, total, found int, currentIP string, latency int)

// Scanner 网络扫描器接口
type Scanner interface {
	// Ping 单个 IP Ping 检测
	// 参数：
	//   - ctx: 上下文，用于控制取消和超时
	//   - ip: 目标 IP 地址
	//   - timeout: 超时时间
	// 返回：
	//   - bool: 是否在线
	//   - int: 延迟（毫秒）
	//   - error: 错误信息
	Ping(ctx context.Context, ip string, timeout time.Duration) (bool, int, error)

	// PingBatch 批量 Ping 检测（并发控制，支持进度回调）
	// 参数：
	//   - ctx: 上下文，用于控制取消和超时
	//   - ips: 目标 IP 地址列表
	//   - workers: 并发 worker 数量
	//   - callback: 进度回调函数
	// 返回：
	//   - map[string]int: IP 地址到延迟的映射（不在线的 IP 延迟为 0）
	PingBatch(ctx context.Context, ips []string, workers int, callback ProgressCallback) map[string]int

	// GetMAC 获取 MAC 地址
	// 参数：
	//   - ctx: 上下文，用于控制取消和超时
	//   - ip: 目标 IP 地址
	// 返回：
	//   - string: MAC 地址
	//   - error: 错误信息
	GetMAC(ctx context.Context, ip string) (string, error)

	// GetLocalNetwork 获取本机网络信息
	// 返回：
	//   - string: 本机网段（CIDR 格式）
	//   - error: 错误信息
	GetLocalNetwork() (string, error)

	// ParseCIDR 解析 CIDR 网段为 IP 列表
	// 参数：
	//   - cidr: CIDR 格式的网段（例如：192.168.1.0/24）
	// 返回：
	//   - []string: IP 地址列表
	//   - error: 错误信息
	ParseCIDR(cidr string) ([]string, error)
}
