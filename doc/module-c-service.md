# 模块 C：业务层（Service Layer）- 版本 2.0

## 模块概述

**版本**: 2.0  
**最后更新**: 2024-01-15  
**状态**: 待开发

**职责**：编排业务逻辑，协调 Scanner 和 Repository，提供认证、扫描调度、导出等服务

**核心文件**：
```
service/
├── device.go         # 设备服务
├── scan.go           # 扫描服务（含进度管理）
├── settings.go       # 配置服务
├── auth.go           # 新增：认证服务
├── scan_scheduler.go # 新增：自动扫描调度器
└── export.go         # 新增：导出服务
middleware/
└── jwt.go            # 新增：JWT 中间件
config/
└── config.go         # 配置管理
```

**依赖**：
- 模块 A（Repository）
- 模块 B（Scanner）

**可并行开发**：⚠️ 需等待模块 A、B 完成后

---

## 功能需求 C1：DeviceService

**文件**：`device.go`

### C1.1 DeviceService 接口

**接口定义**：
```go
type DeviceService interface {
    // ListDevices 获取设备列表
    // 参数：filter - 过滤条件（在线状态、搜索关键词、分页）
    // 返回：设备列表、总数、错误
    ListDevices(ctx context.Context, filter models.DeviceFilter) ([]models.Device, int64, error)
    
    // GetDeviceDetail 获取设备详情
    GetDeviceDetail(ctx context.Context, id uint) (*models.Device, error)
    
    // GetDeviceHistory 获取设备历史
    GetDeviceHistory(ctx context.Context, limit int) ([]models.Device, error)
    
    // UpdateDevice 更新设备信息（备注、收藏等）
    UpdateDevice(ctx context.Context, device *models.Device) error
    
    // DeleteDevice 删除设备
    DeleteDevice(ctx context.Context, id uint) error
    
    // SearchDevices 搜索设备（IP/MAC/厂商）
    SearchDevices(ctx context.Context, keyword string) ([]models.Device, error)
}
```

### C1.2 业务规则

**功能需求**：
1. **ListDevices**
   - 调用 Repository.List()
   - 支持过滤、分页
   - 返回设备列表 + 总数
   - 支持按延迟排序

2. **GetDeviceDetail**
   - 根据 ID 查询设备
   - 返回完整设备信息
   - 包含最近的 Ping 历史记录
   - 不存在返回错误

3. **GetDeviceHistory**
   - 查询最近 N 条历史记录
   - 按 LastSeen 倒序
   - 限制返回数量

4. **UpdateDevice**
   - 更新设备备注、收藏状态
   - 验证设备存在
   - 只允许更新特定字段

5. **DeleteDevice**
   - 根据 ID 删除设备
   - 软删除（标记 deleted_at）
   - 同时删除关联的 PingResult 记录

6. **SearchDevices**
   - 支持 IP、MAC、厂商模糊匹配
   - 返回匹配的设备列表

---

## 功能需求 C2：ScanService（增强版）

**文件**：`scan.go`

### C2.1 ScanService 结构体

**结构体定义**：
```go
type ScanService struct {
    scanner           scanner.Scanner
    deviceRepo        repository.DeviceRepository
    pingResultRepo    repository.PingResultRepository
    scanHistoryRepo   repository.ScanHistoryRepository
    progressTracker   *scanner.ScanProgressTracker
    mu                sync.Mutex
    currentScan       *models.ScanHistory
    cancel            context.CancelFunc
}
```

### C2.2 StartScan 方法

**功能需求**：
1. 解析扫描参数（IP 范围、超时、并发数）
2. 创建扫描历史记录
3. 调用 Scanner.PingBatch() 批量扫描
4. 对在线设备调用 Scanner.GetMAC()
5. 调用 OUILookup 查询厂商
6. 调用 Repository 保存结果
7. 实时更新扫描进度状态
8. 记录每个设备的 Ping 延迟

**方法签名**：
```go
func (s *ScanService) StartScan(ctx context.Context, opts ScanOptions) (*models.ScanHistory, error)
```

**实现示例**：
```go
func (s *ScanService) StartScan(ctx context.Context, opts ScanOptions) (*models.ScanHistory, error) {
    s.mu.Lock()
    if s.currentScan != nil && s.currentScan.Status == "running" {
        s.mu.Unlock()
        return nil, errors.New("scan already running")
    }
    
    // 解析 CIDR
    ips, total, err := netutil.ParseCIDR(opts.IPRange)
    if err != nil {
        s.mu.Unlock()
        return nil, err
    }
    
    // 创建扫描历史
    history := &models.ScanHistory{
        StartedAt:   time.Now(),
        Status:      "running",
        IPRange:     opts.IPRange,
        TotalIPs:    total,
        ScannedIPs:  0,
        FoundDevices: 0,
        Progress:    0.0,
        TriggeredBy: "manual",
    }
    
    if err := s.scanHistoryRepo.Create(ctx, history); err != nil {
        s.mu.Unlock()
        return nil, err
    }
    
    s.currentScan = history
    
    // 创建进度跟踪器
    s.progressTracker = scanner.NewScanProgressTracker(total)
    s.progressTracker.Start()
    
    // 创建进度回调
    callback := func(current, total, found int, currentIP string, latency int) {
        s.mu.Lock()
        defer s.mu.Unlock()
        
        s.currentScan.ScannedIPs = current
        s.currentScan.FoundDevices = found
        s.currentScan.Progress = float64(current) / float64(total)
        
        // 更新进度跟踪器
        s.progressTracker.Update(currentIP, latency > 0)
        
        // 保存在线设备
        if latency > 0 {
            // 保存设备和 PingResult
            // ...
        }
    }
    
    s.mu.Unlock()
    
    // 启动扫描协程
    go func() {
        ctx, s.cancel = context.WithCancel(ctx)
        
        results := s.scanner.PingBatch(ctx, ips, opts.Workers, callback)
        
        s.mu.Lock()
        defer s.mu.Unlock()
        
        // 完成扫描
        completedAt := time.Now()
        s.currentScan.CompletedAt = &completedAt
        s.currentScan.Status = "completed"
        s.scanHistoryRepo.Update(ctx, s.currentScan)
        
        s.progressTracker.Stop()
    }()
    
    return history, nil
}
```

### C2.3 GetScanStatus 方法

**功能需求**：
- 返回当前扫描状态
- 包括：运行中、进度、已发现设备数、当前 IP

**方法签名**：
```go
func (s *ScanService) GetScanStatus() ScanStatus
```

**数据结构**：
```go
type ScanStatus struct {
    Running      bool      `json:"running"`
    Progress     float64   `json:"progress"`
    Found        int       `json:"found"`
    Total        int       `json:"total"`
    CurrentIP    string    `json:"current_ip"`
    ElapsedTime  string    `json:"elapsed_time"`
    StartedAt    time.Time `json:"started_at"`
}
```

### C2.4 StopScan 方法

**功能需求**：
- 取消正在进行的扫描
- 清理资源
- 保存已扫描结果
- 更新扫描历史状态为 "failed"

### C2.5 GetScanHistory 方法（新增）

**功能需求**：
- 获取扫描历史记录列表
- 支持分页
- 按开始时间倒序

**方法签名**：
```go
func (s *ScanService) GetScanHistory(ctx context.Context, page, size int) ([]models.ScanHistory, int64, error)
```

---

## 功能需求 C3：SettingsService

**文件**：`settings.go`

**功能需求**：
1. **GetSettings**
   - 获取当前配置

2. **UpdateSettings**
   - 更新配置
   - 验证参数范围
   - 如果 EnableAutoScan 变更，重启定时任务

3. **ResetToDefault**
   - 恢复默认配置

**业务规则**：
- 配置修改后立即生效
- EnableAutoScan 开启时，立即执行一次扫描

---

## 功能需求 C4：AuthService（新增）

**文件**：`auth.go`

### C4.1 AuthService 接口

**需求描述**：
实现用户认证功能，使用 Session + Cookie 方案（Session 存储在内存中）

**接口定义**：
```go
type AuthService interface {
    // Login 用户登录
    // 参数：username - 用户名，password - 密码
    // 返回：SessionID、用户信息、错误
    Login(ctx context.Context, username, password string) (string, *models.User, error)
    
    // Logout 用户登出
    Logout(ctx context.Context, sessionID string) error
    
    // GetSession 获取 Session
    GetSession(ctx context.Context, sessionID string) (*models.User, error)
    
    // DeleteSession 删除 Session
    DeleteSession(ctx context.Context, sessionID string) error
    
    // ValidateSession 验证 Session
    ValidateSession(ctx context.Context, sessionID string) bool
    
    // GetUserByID 根据 ID 获取用户
    GetUserByID(ctx context.Context, userID uint) (*models.User, error)
    
    // ChangePassword 修改密码
    ChangePassword(ctx context.Context, userID uint, oldPassword, newPassword string) error
}
```

### C4.2 AuthService 实现

**结构体定义**：
```go
type AuthServiceImpl struct {
    userRepo repository.UserRepository
    // Session 存储在内存中
    sessions sync.Map // map[sessionID]*Session
}

// Session 结构
type Session struct {
    UserID    uint
    Username  string
    Role      string
    CreatedAt time.Time
    ExpiresAt time.Time
}
```

**Session 配置**：
- 存储方式：内存（sync.Map）
- 过期时间：24 小时
- SessionID 生成：UUID

### C4.3 Login 方法

**功能需求**：
1. 根据用户名查询用户
2. 验证密码（bcrypt）
3. 检查用户状态（是否激活）
4. 生成 SessionID（UUID）
5. 创建 Session 并存储到内存
6. 返回 SessionID 和用户信息

**实现示例**：
```go
func (s *AuthServiceImpl) Login(ctx context.Context, username, password string) (string, *models.User, error) {
    // 1. 查询用户
    user, err := s.userRepo.GetByUsername(ctx, username)
    if err != nil {
        return "", nil, errors.New("invalid username or password")
    }
    
    // 2. 验证密码
    if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
        return "", nil, errors.New("invalid username or password")
    }
    
    // 3. 检查用户状态
    if !user.IsActive {
        return "", nil, errors.New("user is disabled")
    }
    
    // 4. 生成 SessionID（UUID）
    sessionID := uuid.New().String()
    
    // 5. 创建 Session
    now := time.Now()
    session := &Session{
        UserID:    user.ID,
        Username:  user.Username,
        Role:      user.Role,
        CreatedAt: now,
        ExpiresAt: now.Add(24 * time.Hour),
    }
    
    // 6. 存储 Session 到内存
    s.sessions.Store(sessionID, session)
    
    return sessionID, user, nil
}
```

### C4.4 GetSession 方法

**功能需求**：
1. 从内存中查询 Session
2. 检查 Session 是否过期
3. 返回用户信息

**实现示例**：
```go
func (s *AuthServiceImpl) GetSession(ctx context.Context, sessionID string) (*models.User, error) {
    // 1. 查询 Session
    val, ok := s.sessions.Load(sessionID)
    if !ok {
        return nil, errors.New("session not found")
    }
    
    session := val.(*Session)
    
    // 2. 检查过期
    if time.Now().After(session.ExpiresAt) {
        s.sessions.Delete(sessionID)
        return nil, errors.New("session expired")
    }
    
    // 3. 查询用户详细信息
    user, err := s.userRepo.GetByID(ctx, session.UserID)
    if err != nil {
        return nil, errors.New("user not found")
    }
    
    return user, nil
}
```

### C4.5 DeleteSession 方法

**功能需求**：
1. 从内存中删除 Session
2. 用于登出功能

**实现示例**：
```go
func (s *AuthServiceImpl) DeleteSession(ctx context.Context, sessionID string) error {
    s.sessions.Delete(sessionID)
    return nil
}
```

### C4.6 ValidateSession 方法

**功能需求**：
1. 验证 Session 是否存在且未过期
2. 返回布尔值

**实现示例**：
```go
func (s *AuthServiceImpl) ValidateSession(ctx context.Context, sessionID string) bool {
    val, ok := s.sessions.Load(sessionID)
    if !ok {
        return false
    }
    
    session := val.(*Session)
    return time.Now().Before(session.ExpiresAt)
}
```

### C4.7 配置要求

**Session 配置**：
```yaml
auth:
  session_expire_hours: 24
  # Session 存储在内存中，无需额外配置
```

---

## 功能需求 C5：ScanScheduler（新增）

**文件**：`scan_scheduler.go`

### C5.1 ScanScheduler 接口

**需求描述**：
实现自动扫描调度器，支持定时任务和 Cron 表达式

**接口定义**：
```go
type ScanScheduler interface {
    // Start 启动调度器
    Start()
    
    // Stop 停止调度器
    Stop()
    
    // AddSchedule 添加扫描计划
    AddSchedule(ctx context.Context, schedule *models.AutoScanSchedule) error
    
    // UpdateSchedule 更新扫描计划
    UpdateSchedule(ctx context.Context, schedule *models.AutoScanSchedule) error
    
    // RemoveSchedule 移除扫描计划
    RemoveSchedule(ctx context.Context, id uint) error
    
    // ToggleSchedule 启用/禁用计划
    ToggleSchedule(ctx context.Context, id uint, active bool) error
    
    // ListSchedules 获取所有计划
    ListSchedules(ctx context.Context) ([]models.AutoScanSchedule, error)
}
```

### C5.2 ScanScheduler 实现

**结构体定义**：
```go
type ScanSchedulerImpl struct {
    scanService     *ScanService
    scheduleRepo    repository.AutoScanScheduleRepository
    mu              sync.Mutex
    schedulers      map[uint]*scheduledTask  // id -> task
    cron            *cron.Cron
}

type scheduledTask struct {
    schedule   *models.AutoScanSchedule
    jobID      cron.EntryID
    nextRun    time.Time
}
```

### C5.3 AddSchedule 方法

**功能需求**：
1. 保存扫描计划到数据库
2. 如果计划启用，添加到调度器
3. 计算下次运行时间
4. 支持 Cron 表达式或间隔模式

**实现示例**：
```go
func (s *ScanSchedulerImpl) AddSchedule(ctx context.Context, schedule *models.AutoScanSchedule) error {
    // 1. 保存到数据库
    if err := s.scheduleRepo.Create(ctx, schedule); err != nil {
        return err
    }
    
    // 2. 如果启用，添加到调度器
    if schedule.IsActive {
        return s.addJob(schedule)
    }
    
    return nil
}

func (s *ScanSchedulerImpl) addJob(schedule *models.AutoScanSchedule) error {
    s.mu.Lock()
    defer s.mu.Unlock()
    
    // 创建任务
    task := &scheduledTask{
        schedule: schedule,
    }
    
    // 添加 Cron 任务
    var jobID cron.EntryID
    var err error
    
    if schedule.CronExpression != nil {
        // Cron 表达式模式
        jobID, err = s.cron.AddJob(*schedule.CronExpression, s.createJob(schedule))
    } else {
        // 间隔模式
        interval := time.Duration(schedule.IntervalSeconds) * time.Second
        jobID, err = s.cron.AddJob(fmt.Sprintf("@every %ds", schedule.IntervalSeconds), s.createJob(schedule))
    }
    
    if err != nil {
        return err
    }
    
    task.jobID = jobID
    task.nextRun = s.cron.Entry(jobID).Next
    s.schedulers[schedule.ID] = task
    
    // 更新下次运行时间
    schedule.NextRunAt = &task.nextRun
    s.scheduleRepo.Update(ctx, schedule)
    
    return nil
}
```

### C5.4 创建扫描任务

**实现示例**：
```go
func (s *ScanSchedulerImpl) createJob(schedule *models.AutoScanSchedule) cron.Job {
    return cron.FuncJob(func() {
        ctx := context.Background()
        
        // 执行扫描
        _, err := s.scanService.StartScan(ctx, ScanOptions{
            IPRange: schedule.IPRange,
            Timeout: 1000,
            Workers: 50,
        })
        
        if err != nil {
            log.Printf("Scheduled scan failed: %v", err)
            return
        }
        
        // 更新最后运行时间
        now := time.Now()
        schedule.LastRunAt = &now
        s.scheduleRepo.Update(ctx, schedule)
        
        log.Printf("Scheduled scan completed for %s", schedule.Name)
    })
}
```

---

## 功能需求 C6：ExportService（新增）

**文件**：`export.go`

### C6.1 ExportService 接口

**需求描述**：
实现设备列表导出功能，支持 CSV 格式

**接口定义**：
```go
type ExportService interface {
    // ExportToCSV 导出设备列表为 CSV
    // 参数：filter - 过滤条件，writer - 输出流
    // 返回：错误
    ExportToCSV(ctx context.Context, filter models.DeviceFilter, writer io.Writer) error
    
    // ExportSelectedToCSV 导出选中设备为 CSV
    ExportSelectedToCSV(ctx context.Context, deviceIDs []uint, writer io.Writer) error
}
```

### C6.2 CSV 导出实现

**结构体定义**：
```go
type ExportServiceImpl struct {
    deviceRepo repository.DeviceRepository
}
```

### C6.3 ExportToCSV 方法

**功能需求**：
1. 查询设备列表（支持过滤）
2. 写入 CSV 表头
3. 写入设备数据
4. 支持中文字符编码

**CSV 字段**：
```
ID,IP,MAC,Hostname,Vendor,IsOnline,FirstSeen,LastSeen,Notes,IsFavorite,LastLatency,AvgLatency
```

**实现示例**：
```go
func (s *ExportServiceImpl) ExportToCSV(ctx context.Context, filter models.DeviceFilter, writer io.Writer) error {
    // 1. 查询设备列表
    devices, _, err := s.deviceRepo.List(ctx, filter)
    if err != nil {
        return err
    }
    
    // 2. 创建 CSV Writer
    csvWriter := csv.NewWriter(writer)
    defer csvWriter.Flush()
    
    // 3. 写入表头
    headers := []string{
        "ID", "IP", "MAC", "Hostname", "Vendor",
        "IsOnline", "FirstSeen", "LastSeen",
        "Notes", "IsFavorite", "LastLatency", "AvgLatency",
    }
    if err := csvWriter.Write(headers); err != nil {
        return err
    }
    
    // 4. 写入数据
    for _, device := range devices {
        row := []string{
            strconv.FormatUint(uint64(device.ID), 10),
            device.IP,
            device.MAC,
            device.Hostname,
            device.Vendor,
            strconv.FormatBool(device.IsOnline),
            device.FirstSeen.Format(time.RFC3339),
            device.LastSeen.Format(time.RFC3339),
            device.Notes,
            strconv.FormatBool(device.IsFavorite),
            strconv.Itoa(device.LastLatency),
            strconv.Itoa(device.AvgLatency),
        }
        if err := csvWriter.Write(row); err != nil {
            return err
        }
    }
    
    return nil
}
```

---

## 验收标准

- [ ] DeviceService 支持所有 CRUD 操作
- [ ] ScanService 支持并发控制和进度管理
- [ ] 扫描进度实时更新，延迟 < 1s
- [ ] 支持取消扫描
- [ ] AuthService 支持登录、验证、JWT 生成
- [ ] JWT Token 过期时间可配置
- [ ] ScanScheduler 支持 Cron 表达式和间隔模式
- [ ] 自动扫描按时执行
- [ ] ExportService 支持 CSV 导出
- [ ] CSV 导出支持中文字符
- [ ] 所有服务有单元测试
- [ ] 配置修改立即生效

---

## 开发任务清单

### 任务 C1：DeviceService
- [ ] 创建 `service/device.go`
- [ ] 定义 DeviceService 接口
- [ ] 实现 ListDevices 方法（支持搜索、筛选）
- [ ] 实现 GetDeviceDetail 方法
- [ ] 实现 GetDeviceHistory 方法
- [ ] 实现 UpdateDevice 方法
- [ ] 实现 DeleteDevice 方法
- [ ] 实现 SearchDevices 方法
- [ ] 添加单元测试（Mock Repository）

### 任务 C2：ScanService 增强
- [ ] 更新 `service/scan.go`
- [ ] 定义 ScanService 结构体（添加进度跟踪器）
- [ ] 定义 ScanStatus 结构体
- [ ] 实现 StartScan 方法（支持进度回调）
- [ ] 实现 GetScanStatus 方法
- [ ] 实现 StopScan 方法
- [ ] 实现 GetScanHistory 方法（新增）
- [ ] 实现扫描进度跟踪
- [ ] 添加单元测试（Mock Scanner + Repository）

### 任务 C3：SettingsService
- [ ] 更新 `service/settings.go`
- [ ] 定义 SettingsService 接口
- [ ] 实现 GetSettings 方法
- [ ] 实现 UpdateSettings 方法
- [ ] 实现 ResetToDefault 方法
- [ ] 添加单元测试

### 任务 C4：AuthService（新增）
- [ ] 创建 `service/auth.go`
- [ ] 定义 AuthService 接口
- [ ] 定义 AuthServiceImpl 结构体
- [ ] 定义 Session 结构体
- [ ] 实现 Login 方法（生成 SessionID）
- [ ] 实现 Logout 方法（删除 Session）
- [ ] 实现 GetSession 方法
- [ ] 实现 DeleteSession 方法
- [ ] 实现 ValidateSession 方法
- [ ] 实现 GetUserByID 方法
- [ ] 实现 ChangePassword 方法
- [ ] 实现 Session 管理（sync.Map）
- [ ] 添加单元测试

### 任务 C5：ScanScheduler（新增）
- [ ] 创建 `service/scan_scheduler.go`
- [ ] 定义 ScanScheduler 接口
- [ ] 定义 ScanSchedulerImpl 结构体
- [ ] 实现 Start 方法
- [ ] 实现 Stop 方法
- [ ] 实现 AddSchedule 方法
- [ ] 实现 UpdateSchedule 方法
- [ ] 实现 RemoveSchedule 方法
- [ ] 实现 ToggleSchedule 方法
- [ ] 实现 ListSchedules 方法
- [ ] 实现 Cron 任务创建
- [ ] 添加单元测试

### 任务 C6：ExportService（新增）
- [ ] 创建 `service/export.go`
- [ ] 定义 ExportService 接口
- [ ] 定义 ExportServiceImpl 结构体
- [ ] 实现 ExportToCSV 方法
- [ ] 实现 ExportSelectedToCSV 方法
- [ ] 添加 CSV 导出测试

### 任务 C7：Session 中间件（新增）
- [ ] 创建 `middleware/session.go`
- [ ] 实现 SessionAuth 中间件
- [ ] 实现从 Cookie 读取 session_id
- [ ] 实现 Session 验证
- [ ] 实现用户信息注入上下文
- [ ] 添加中间件测试

---

## 外部依赖

| 依赖库 | 用途 | 版本 |
|--------|------|------|
| github.com/google/uuid | SessionID 生成 | v1.5.0 |
| golang.org/x/crypto/bcrypt | 密码加密 | v0.14.0 |
| github.com/robfig/cron/v3 | Cron 调度器 | v3.0.1 |

---

## 依赖模块

| 模块 | 依赖内容 |
|------|----------|
| 模块 A | DeviceRepository, UserRepository, ScanHistoryRepository, AutoScanScheduleRepository |
| 模块 B | Scanner, ScanProgressTracker |

---

## 相关文档

- [架构设计文档](../../../.trae/documents/wifi-device-scanner-architecture.md)
- [并行开发计划](../../../.trae/documents/parallel-development-plan.md)
- [功能补充计划](../../../.trae/documents/feature-enhancement-plan.md)
- [模块 A：数据层](./module-a-data-layer.md)
- [模块 B：扫描层](./module-b-scanner.md)
- [模块 D：API 层](./module-d-api.md)
