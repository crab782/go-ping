package models

import "time"

// ScanResult 单个 IP 的扫描结果
type ScanResult struct {
	IP        string    `json:"ip"`         // IP 地址
	Online    bool      `json:"online"`     // 是否在线
	LatencyMs int       `json:"latency_ms"` // 延迟（毫秒）
	MAC       string    `json:"mac"`        // MAC 地址
	Vendor    string    `json:"vendor"`     // MAC 厂商
	Hostname  string    `json:"hostname"`   // 主机名
	ScannedAt time.Time `json:"scanned_at"` // 扫描时间
}

// ScanSummary 扫描汇总信息
type ScanSummary struct {
	TotalIPs    int           `json:"total_ips"`    // 总 IP 数
	ScannedIPs  int           `json:"scanned_ips"`  // 已扫描 IP 数
	FoundDevices int          `json:"found_devices"` // 发现设备数
	Progress    float64       `json:"progress"`     // 进度 0.0-1.0
	CurrentIP   string        `json:"current_ip"`   // 当前扫描 IP
	ElapsedTime time.Duration `json:"elapsed_time"` // 已用时间
	StartTime   time.Time     `json:"start_time"`   // 开始时间
}

// ScanProgress 扫描进度快照
type ScanProgress struct {
	TotalIPs    int           `json:"total_ips"`    // 总 IP 数
	ScannedIPs  int           `json:"scanned_ips"`  // 已扫描 IP 数
	FoundDevices int          `json:"found_devices"` // 发现设备数
	Progress    float64       `json:"progress"`     // 进度 0.0-1.0
	CurrentIP   string        `json:"current_ip"`   // 当前扫描 IP
	ElapsedTime time.Duration `json:"elapsed_time"` // 已用时间
	IsRunning   bool          `json:"is_running"`   // 是否正在运行
	StartTime   time.Time     `json:"start_time"`   // 开始时间
}
