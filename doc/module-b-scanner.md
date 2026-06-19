# 模块 B：扫描层（Scanner Layer）- 版本 2.0

## 模块概述

**版本**: 2.0  
**最后更新**: 2024-01-15  
**状态**: 待开发

**职责**：实现网络探测功能，包括 Ping、ARP、MAC 厂商查询，支持进度回调和实时通知

**核心文件**：
```
scanner/
├── scanner.go        # 接口定义（含进度回调）
├── ping.go           # Ping 实现（记录延迟、进度通知）
├── arp.go            # ARP 实现
├── oui.go            # OUI 查询
└── progress.go       # 新增：扫描进度跟踪器
models/
└── scan_types.go     # 新增：扫描相关类型定义
pkg/
└── netutil/
    └── interface.go
```

**依赖**：无（独立模块）

**可并行开发**：✅ 是（可与模块 A 并行）

---

## 功能需求 B1：Scanner 接口定义（增强版）

**文件**：`scanner.go`

### B1.1 进度回调函数类型

**类型定义**：
```go
// ProgressCallback 进度回调函数类型
// 参数：
//   - current: 当前已扫描的 IP 数量
//   - total: 总 IP 数量
//   - found: 已发现的设备数量
//   - currentIP: 当前正在扫描的 IP
//   - latency: 当前 IP 的延迟（毫秒），失败时为 0
type ProgressCallback func(current, total, found int, currentIP string, latency int)
```

### B1.2 Scanner 接口

**接口定义**：
```go
type Scanner interface {
    // 单个 IP Ping 检测
    // 返回：是否在线、延迟（毫秒）、错误
    Ping(ctx context.Context, ip string, timeout time.Duration) (bool, int, error)
    
    // 批量 Ping 检测（并发控制，支持进度回调）
    // 参数：
    //   - ips: IP 列表
    //   - workers: 并发数
    //   - callback: 进度回调函数（可选）
    // 返回：在线 IP 列表
    PingBatch(ctx context.Context, ips []string, workers int, callback ProgressCallback) map[string]int
    
    // 获取 MAC 地址
    GetMAC(ctx context.Context, ip string) (string, error)
    
    // 获取本机网络信息
    GetLocalNetwork() (string, error)
    
    // 解析 CIDR 网段为 IP 列表
    ParseCIDR(cidr string) ([]string, error)
}
```

### B1.3 ScanResult 结构体

**结构体定义**：
```go
// ScanResult 单个 IP 的扫描结果
type ScanResult struct {
    IP        string    `json:"ip"`         // IP 地址
    Online    bool      `json:"online"`     // 是否在线
    LatencyMs int       `json:"latency_ms"` // 延迟（毫秒），失败时为 0
    MAC       string    `json:"mac"`        // MAC 地址
    Vendor    string    `json:"vendor"`     // MAC 厂商
    Hostname  string    `json:"hostname"`   // 主机名
    ScannedAt time.Time `json:"scanned_at"` // 扫描时间
}

// ScanSummary 扫描汇总信息
type ScanSummary struct {
    TotalIPs     int           `json:"total_ips"`     // 总 IP 数
    ScannedIPs   int           `json:"scanned_ips"`   // 已扫描 IP 数
    FoundDevices int           `json:"found_devices"` // 发现设备数
    Progress     float64       `json:"progress"`      // 进度 0.0-1.0
    CurrentIP    string        `json:"current_ip"`    // 当前扫描 IP
    ElapsedTime  time.Duration `json:"elapsed_time"`  // 已用时间
    StartTime    time.Time     `json:"start_time"`    // 开始时间
}
```

---

## 功能需求 B2：Ping 实现（增强版）

**文件**：`ping.go`

### B2.1 PingScanner 结构体

**结构体定义**：
```go
type PingScanner struct {
    timeout  time.Duration
    workers  int
    mu       sync.RWMutex
    stats    ScanSummary
}
```

### B2.2 Ping 方法

**功能需求**：
1. 使用 go-ping 库实现 Ping 检测
2. 默认使用 UDP 模式（无需管理员权限）
3. 可配置超时时间
4. 返回是否在线和延迟时间（毫秒）
5. 支持上下文取消

**实现示例**：
```go
func (s *PingScanner) Ping(ctx context.Context, ip string, timeout time.Duration) (bool, int, error) {
    pinger, err := ping.NewPinger(ip)
    if err != nil {
        return false, 0, err
    }
    
    pinger.SetPrivileged(false)  // UDP 模式
    pinger.Count = 1
    pinger.Timeout = timeout
    
    done := make(chan struct{}, 1)
    go func() {
        pinger.Run()
        done <- struct{}{}
    }()
    
    select {
    case <-ctx.Done():
        return false, 0, ctx.Err()
    case <-done:
        stats := pinger.Statistics()
        if stats.PacketsRecv > 0 {
            // 返回毫秒整数
            latencyMs := int(stats.AvgRtt.Milliseconds())
            return true, latencyMs, nil
        }
        return false, 0, nil
    case <-time.After(timeout):
        return false, 0, fmt.Errorf("ping timeout")
    }
}
```

### B2.3 PingBatch 方法（支持进度回调）

**功能需求**：
1. 支持并发 Ping（可配置 workers 数量）
2. 使用 goroutine 池控制并发
3. 使用 channel 收集结果
4. 支持上下文取消
5. **新增**：实时调用进度回调函数
6. **新增**：记录每个 IP 的延迟

**实现示例**：
```go
func (s *PingScanner) PingBatch(ctx context.Context, ips []string, workers int, callback ProgressCallback) map[string]int {
    results := make(map[string]int)  // ip -> latency
    var mu sync.Mutex
    var foundCount int
    var scannedCount int
    
    // 创建工作池
    ipChan := make(chan string, len(ips))
    doneChan := make(chan struct{}, workers)
    
    // 启动 worker
    for i := 0; i < workers; i++ {
        go func() {
            for ip := range ipChan {
                online, latency, _ := s.Ping(ctx, ip, s.timeout)
                
                mu.Lock()
                if online {
                    results[ip] = latency
                    foundCount++
                } else {
                    results[ip] = 0
                }
                scannedCount++
                
                // 调用进度回调
                if callback != nil {
                    currentIP := ip
                    callback(scannedCount, len(ips), foundCount, currentIP, latency)
                }
                mu.Unlock()
            }
            doneChan <- struct{}{}
        }()
    }
    
    // 发送所有 IP
    for _, ip := range ips {
        select {
        case <-ctx.Done():
            close(ipChan)
            return results
        case ipChan <- ip:
        }
    }
    
    close(ipChan)
    
    // 等待所有 worker 完成
    for i := 0; i < workers; i++ {
        <-doneChan
    }
    
    return results
}
```

### B2.4 错误处理

**错误类型**：
```go
var (
    ErrNetworkUnreachable = errors.New("network unreachable")
    ErrPermissionDenied   = errors.New("permission denied, try UDP mode")
    ErrTimeout            = errors.New("ping timeout")
    ErrContextCancelled   = errors.New("context cancelled")
)
```

---

## 功能需求 B3：ARP 实现

**文件**：`arp.go`

**功能需求**：
1. **GetMAC 方法**
   - 发送 ARP 请求获取 MAC 地址
   - 使用 mdlayher/arp 库
   - 返回标准格式 MAC（aa:bb:cc:dd:ee:ff）

2. **错误处理**
   - 目标不可达：返回空字符串 + 错误
   - 超时：返回错误
   - 权限不足：返回错误（提示用户）

3. **ARP 缓存优化**
   - 实现本地 ARP 缓存（减少重复查询）
   - 缓存过期时间：5 分钟
   - 线程安全（使用 sync.Map）

**实现示例**：
```go
type ARPScanner struct {
    cache sync.Map  // map[string]macEntry
}

type macEntry struct {
    mac       string
    timestamp time.Time
    ttl       time.Duration
}

func (s *ARPScanner) GetMAC(ctx context.Context, ip string) (string, error) {
    // 1. 检查缓存
    if entry, ok := s.cache.Load(ip); ok {
        if time.Since(entry.timestamp) < entry.ttl {
            return entry.mac, nil
        }
    }
    
    // 2. 发送 ARP 请求
    // ... 使用 mdlayher/arp
    
    // 3. 更新缓存
    s.cache.Store(ip, macEntry{
        mac:       mac,
        timestamp: time.Now(),
        ttl:       5 * time.Minute,
    })
    
    return mac, nil
}
```

---

## 功能需求 B4：OUI 查询

**文件**：`oui.go`

**功能需求**：
1. **数据源**
   - 使用 IEEE OUI 数据库
   - 文件格式：`data/oui.txt`
   - 格式：`AA:BB:CC<TAB>Vendor Name`

2. **加载机制**
   - 应用启动时加载到内存
   - 使用 Trie 树或 map 存储
   - 支持模糊匹配（前 3 字节）

3. **Lookup 方法**
   - 输入：完整 MAC 地址
   - 输出：厂商名称
   - 未找到：返回 "Unknown"

---

## 功能需求 B5：扫描进度跟踪器（新增）

**文件**：`progress.go`

### B5.1 ScanProgressTracker 结构体

**需求描述**：
实现扫描进度的实时跟踪和状态管理

**结构体定义**：
```go
// ScanProgressTracker 扫描进度跟踪器
type ScanProgressTracker struct {
    mu            sync.RWMutex
    totalIPs      int           // 总 IP 数
    scannedIPs    int           // 已扫描 IP 数
    foundDevices  int           // 发现设备数
    currentIP     string        // 当前扫描 IP
    startTime     time.Time     // 开始时间
    elapsedTime   time.Duration // 已用时间
    isRunning     bool          // 是否在扫描中
    listeners     []chan ScanProgress // 进度监听器
    cancelFunc    context.CancelFunc  // 取消函数
}

// ScanProgress 扫描进度快照
type ScanProgress struct {
    TotalIPs     int           `json:"total_ips"`     // 总 IP 数
    ScannedIPs   int           `json:"scanned_ips"`   // 已扫描 IP 数
    FoundDevices int           `json:"found_devices"` // 发现设备数
    Progress     float64       `json:"progress"`      // 进度 0.0-1.0
    CurrentIP    string        `json:"current_ip"`    // 当前扫描 IP
    ElapsedTime  time.Duration `json:"elapsed_time"`  // 已用时间
    IsRunning    bool          `json:"is_running"`    // 是否在扫描中
    StartTime    time.Time     `json:"start_time"`    // 开始时间
}
```

### B5.2 进度跟踪器方法

**接口定义**：
```go
// NewScanProgressTracker 创建进度跟踪器
func NewScanProgressTracker(totalIPs int) *ScanProgressTracker

// Start 开始跟踪
func (t *ScanProgressTracker) Start()

// Update 更新进度
func (t *ScanProgressTracker) Update(currentIP string, found bool)

// GetProgress 获取当前进度
func (t *ScanProgressTracker) GetProgress() ScanProgress

// AddListener 添加进度监听器
func (t *ScanProgressTracker) AddListener() chan ScanProgress

// RemoveListener 移除进度监听器
func (t *ScanProgressTracker) RemoveListener(ch chan ScanProgress)

// NotifyListeners 通知所有监听器
func (t *ScanProgressTracker) NotifyListeners()

// Stop 停止跟踪
func (t *ScanProgressTracker) Stop()

// Reset 重置跟踪器
func (t *ScanProgressTracker) Reset()
```

### B5.3 实现示例

**实现代码**：
```go
func NewScanProgressTracker(totalIPs int) *ScanProgressTracker {
    return &ScanProgressTracker{
        totalIPs:  totalIPs,
        startTime: time.Now(),
        listeners: make([]chan ScanProgress, 0),
    }
}

func (t *ScanProgressTracker) Start() {
    t.mu.Lock()
    defer t.mu.Unlock()
    
    t.startTime = time.Now()
    t.isRunning = true
    t.scannedIPs = 0
    t.foundDevices = 0
}

func (t *ScanProgressTracker) Update(currentIP string, found bool) {
    t.mu.Lock()
    defer t.mu.Unlock()
    
    t.scannedIPs++
    t.currentIP = currentIP
    t.elapsedTime = time.Since(t.startTime)
    
    if found {
        t.foundDevices++
    }
    
    // 通知所有监听器
    t.NotifyListeners()
}

func (t *ScanProgressTracker) GetProgress() ScanProgress {
    t.mu.RLock()
    defer t.mu.RUnlock()
    
    progress := 0.0
    if t.totalIPs > 0 {
        progress = float64(t.scannedIPs) / float64(t.totalIPs)
    }
    
    return ScanProgress{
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

func (t *ScanProgressTracker) AddListener() chan ScanProgress {
    t.mu.Lock()
    defer t.mu.Unlock()
    
    ch := make(chan ScanProgress, 10)  // 缓冲通道
    t.listeners = append(t.listeners, ch)
    return ch
}

func (t *ScanProgressTracker) RemoveListener(ch chan ScanProgress) {
    t.mu.Lock()
    defer t.mu.Unlock()
    
    for i, listener := range t.listeners {
        if listener == ch {
            close(ch)
            t.listeners = append(t.listeners[:i], t.listeners[i+1:]...)
            break
        }
    }
}

func (t *ScanProgressTracker) NotifyListeners() {
    progress := t.GetProgress()
    for _, listener := range t.listeners {
        select {
        case listener <- progress:
        default:
            // 通道已满，跳过
        }
    }
}

func (t *ScanProgressTracker) Stop() {
    t.mu.Lock()
    defer t.mu.Unlock()
    
    t.isRunning = false
    t.NotifyListeners()
    
    // 关闭所有监听器
    for _, listener := range t.listeners {
        close(listener)
    }
    t.listeners = make([]chan ScanProgress, 0)
}

func (t *ScanProgressTracker) Reset() {
    t.mu.Lock()
    defer t.mu.Unlock()
    
    t.scannedIPs = 0
    t.foundDevices = 0
    t.currentIP = ""
    t.elapsedTime = 0
    t.isRunning = false
}
```

---

## 功能需求 B6：网段解析优化

**文件**：`pkg/netutil/interface.go`

### B6.1 ParseCIDR 函数

**功能需求**：
1. 解析 CIDR 格式（如 "192.168.1.0/24"）
2. 返回 IP 范围（起始 IP、结束 IP）
3. 计算 IP 总数
4. 生成 IP 列表

**实现示例**：
```go
// ParseCIDR 解析 CIDR 网段
// 返回：IP 列表、总 IP 数、错误
func ParseCIDR(cidr string) ([]string, int, error) {
    _, ipnet, err := net.ParseCIDR(cidr)
    if err != nil {
        return nil, 0, err
    }
    
    // 计算网络地址和广播地址
    mask := ipnet.Mask
    ip := ipnet.IP
    
    // 转换为 IPv4
    ip = ip.To4()
    if ip == nil {
        return nil, 0, fmt.Errorf("not an IPv4 address")
    }
    
    // 计算 IP 范围
    startIP := make(net.IP, len(ip))
    endIP := make(net.IP, len(ip))
    
    copy(startIP, ip)
    copy(endIP, ip)
    
    // 网络地址（起始 IP）
    for i := range mask {
        startIP[i] = ip[i] & mask[i]
        endIP[i] = ip[i] | ^mask[i]
    }
    
    // 排除网络地址和广播地址
    // 192.168.1.0 -> 192.168.1.1
    startIP[3]++
    // 192.168.1.255 -> 192.168.1.254
    endIP[3]--
    
    // 生成 IP 列表
    var ips []string
    for ip := startIP; ip[3] <= endIP[3]; ip[3]++ {
        ips = append(ips, ip.String())
    }
    
    return ips, len(ips), nil
}
```

---

## 验收标准

- [ ] Scanner 接口支持进度回调函数
- [ ] Ping 方法返回延迟时间（毫秒）
- [ ] PingBatch 支持并发控制和实时进度通知
- [ ] 扫描进度跟踪器支持多监听器
- [ ] 进度更新延迟 < 100ms
- [ ] ARP 缓存命中率 > 80%
- [ ] OUI 查询响应时间 < 1ms
- [ ] 支持上下文取消
- [ ] 所有方法有单元测试
- [ ] 网段解析支持所有 CIDR 格式（/8 - /30）

---

## 开发任务清单

### 任务 B1：Scanner 接口增强
- [ ] 更新 `scanner/scanner.go`
- [ ] 定义 ProgressCallback 类型
- [ ] 更新 Scanner 接口（添加 callback 参数）
- [ ] 定义 ScanResult 结构体
- [ ] 定义 ScanSummary 结构体

### 任务 B2：Ping 实现增强
- [ ] 更新 `scanner/ping.go`
- [ ] 更新 Ping 方法返回延迟（int）
- [ ] 更新 PingBatch 方法（支持进度回调）
- [ ] 添加延迟记录逻辑
- [ ] 添加 Ping 单元测试

### 任务 B3：ARP 实现
- [ ] 更新 `scanner/arp.go`
- [ ] 实现 ARPScanner 结构体
- [ ] 实现 GetMAC 方法
- [ ] 实现 ARP 缓存
- [ ] 添加 ARP 单元测试

### 任务 B4：OUI 查询
- [ ] 更新 `scanner/oui.go`
- [ ] 实现 OUILookup 结构体
- [ ] 实现 LoadOUIDatabase 函数
- [ ] 实现 Lookup 方法
- [ ] 准备 OUI 数据文件

### 任务 B5：扫描进度跟踪器（新增）
- [ ] 创建 `scanner/progress.go`
- [ ] 定义 ScanProgressTracker 结构体
- [ ] 定义 ScanProgress 结构体
- [ ] 实现 NewScanProgressTracker 函数
- [ ] 实现 Start 方法
- [ ] 实现 Update 方法
- [ ] 实现 GetProgress 方法
- [ ] 实现 AddListener/RemoveListener 方法
- [ ] 实现 NotifyListeners 方法
- [ ] 实现 Stop/Reset 方法
- [ ] 添加进度跟踪器单元测试

### 任务 B6：网段解析优化
- [ ] 更新 `pkg/netutil/interface.go`
- [ ] 实现 ParseCIDR 函数
- [ ] 支持 IPv4 地址解析
- [ ] 排除网络地址和广播地址
- [ ] 添加网段解析测试

---

## 外部依赖

| 依赖库 | 用途 | 版本 |
|--------|------|------|
| github.com/go-ping/ping | ICMP/UDP Ping | v1.1.0 |
| github.com/mdlayher/arp | ARP 协议 | v1.0.0 |
| github.com/google/gopacket | 网络包处理 | v1.1.34 |
| github.com/libp2p/go-netroute | 路由表 | v0.1.5 |
| github.com/jackpal/gateway | 默认网关 | v1.0.2 |

---

## 相关文档

- [架构设计文档](../../../.trae/documents/wifi-device-scanner-architecture.md)
- [并行开发计划](../../../.trae/documents/parallel-development-plan.md)
- [功能补充计划](../../../.trae/documents/feature-enhancement-plan.md)
- [模块 A：数据层](./module-a-data-layer.md)
- [模块 C：业务层](./module-c-service.md)
