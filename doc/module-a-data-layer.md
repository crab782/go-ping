# 模块 A：数据层（Data Layer）- 版本 2.0

## 模块概述

**版本**: 2.0  
**最后更新**: 2024-01-15  
**状态**: 待开发

**职责**：定义数据模型，实现数据持久化操作

**核心文件**：
```
models/
├── device.go
├── settings.go
├── user.go          # 新增：用户认证
├── ping_result.go   # 新增：Ping 结果
├── scan_history.go  # 新增：扫描历史
└── auto_scan_schedule.go # 新增：自动扫描计划
repository/
├── repository.go
├── device.go
├── settings.go
├── user.go          # 新增
├── ping_result.go   # 新增
├── scan_history.go  # 新增
└── auto_scan_schedule.go # 新增
database/
└── sqlite.go
```

**依赖**：无（最底层模块）

**可并行开发**：✅ 是

---

## 功能需求 A1：数据模型定义

### A1.1 Device 模型

**需求描述**：
定义设备数据结构，包含设备的所有属性信息

**字段要求**：
| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| ID | uint | 主键，自增 | 唯一标识 |
| IP | string | 索引，非空 | IPv4 地址（如 "192.168.1.1"） |
| MAC | string | 索引，非空 | MAC 地址（如 "aa:bb:cc:dd:ee:ff"） |
| Hostname | string | 可空 | 设备主机名（如 "iPhone"） |
| Vendor | string | 可空 | MAC 厂商（如 "Apple, Inc."） |
| IsOnline | bool | 索引，默认 false | 当前在线状态 |
| FirstSeen | datetime | 非空 | 首次发现时间 |
| LastSeen | datetime | 索引，非空 | 最后在线时间 |
| **Notes** | string | 默认 "" | **用户备注** |
| **IsFavorite** | bool | 默认 false | **是否收藏** |
| **LastLatency** | *int | 可空 | **最后延迟（毫秒）** |
| **AvgLatency** | *int | 可空 | **平均延迟（毫秒）** |
| CreatedAt | datetime | 自动 | 记录创建时间 |
| UpdatedAt | datetime | 自动 | 记录更新时间 |

**业务规则**：
- IP + MAC 组合唯一（同一设备不同 IP 算不同记录）
- IsOnline 字段需要频繁更新，需要索引优化
- LastSeen 在每次扫描到时更新
- Notes 和 IsFavorite 由用户手动设置

**示例数据**：
```go
Device{
    ID:        1,
    IP:        "192.168.1.100",
    MAC:       "a4:83:e7:xx:xx:xx",
    Hostname:  "iPhone-13",
    Vendor:    "Apple, Inc.",
    IsOnline:  true,
    Notes:     "客厅主路由器",
    IsFavorite: true,
    LastLatency: 5,
    AvgLatency:  8,
    FirstSeen: "2024-01-10 08:00:00",
    LastSeen:  "2024-01-15 10:30:00",
}
```

### A1.2 User 模型（新增）

**需求描述**：
定义用户认证数据结构

**字段要求**：
| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| ID | uint | 主键，自增 | 唯一标识 |
| Username | string | 唯一索引，非空 | 用户名 |
| Password | string | 非空 | 加密后的密码（bcrypt） |
| Email | string | 可空 | 邮箱地址 |
| Role | string | 默认 "user" | 角色：admin, user |
| IsActive | bool | 默认 true | 是否启用 |
| CreatedAt | datetime | 自动 | - |
| UpdatedAt | datetime | 自动 | - |

**业务规则**：
- 用户名唯一，长度 3-20 字符
- 密码使用 bcrypt 加密存储
- 默认创建一个 admin 用户（首次启动时）
- Session 存储在服务端内存中，User 模型不需要记录登录状态

**示例数据**：
```go
User{
    ID:        1,
    Username:  "admin",
    Password:  "$2a$10$...",  // bcrypt 加密
    Email:     "admin@example.com",
    Role:      "admin",
    IsActive:  true,
}
```

### A1.3 PingResult 模型（新增）

**需求描述**：
记录每次 Ping 扫描的结果

**字段要求**：
| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| ID | uint | 主键，自增 | 唯一标识 |
| DeviceID | uint | 索引，非空 | 关联设备 ID |
| IP | string | 非空 | IP 地址 |
| Success | bool | 索引，非空 | 是否成功 |
| LatencyMs | *int | 可空 | 延迟（毫秒） |
| ErrorMessage | *string | 可空 | 错误信息 |
| ScannedAt | datetime | 索引，非空 | 扫描时间 |
| CreatedAt | datetime | 自动 | - |

**业务规则**：
- 每次 Ping 扫描都记录一条
- 用于统计历史延迟和成功率
- 数据保留天数由配置控制

**示例数据**：
```go
PingResult{
    ID:         1,
    DeviceID:   1,
    IP:         "192.168.1.100",
    Success:    true,
    LatencyMs:  5,
    ScannedAt:  "2024-01-15 10:30:00",
}
```

### A1.4 ScanHistory 模型（新增）

**需求描述**：
记录每次扫描任务的执行情况

**字段要求**：
| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| ID | uint | 主键，自增 | 唯一标识 |
| StartedAt | datetime | 索引，非空 | 开始时间 |
| CompletedAt | *datetime | 可空 | 完成时间 |
| Status | string | 索引，默认 "running" | running, completed, failed |
| IPRange | string | 非空 | 扫描网段 |
| TotalIPs | int | 默认 0 | 总 IP 数 |
| ScannedIPs | int | 默认 0 | 已扫描 IP 数 |
| FoundDevices | int | 默认 0 | 发现设备数 |
| Progress | float64 | 默认 0.0 | 进度 0.0-1.0 |
| TriggeredBy | string | 默认 "manual" | manual, auto, schedule |
| CreatedAt | datetime | 自动 | - |

**业务规则**：
- 每次扫描开始创建记录
- 扫描完成后更新状态和进度
- 用于查看扫描历史

### A1.5 AutoScanSchedule 模型（新增）

**需求描述**：
定义自动扫描计划

**字段要求**：
| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| ID | uint | 主键，自增 | 唯一标识 |
| Name | string | 非空 | 计划名称 |
| IsActive | bool | 索引，默认 true | 是否启用 |
| IPRange | string | 非空 | 扫描网段 |
| CronExpression | *string | 可空 | Cron 表达式 |
| IntervalSeconds | int | 可空 | 间隔秒数 |
| LastRunAt | *datetime | 可空 | 最后执行时间 |
| NextRunAt | *datetime | 索引，可空 | 下次执行时间 |
| CreatedAt | datetime | 自动 | - |
| UpdatedAt | datetime | 自动 | - |

**业务规则**：
- 支持 Cron 表达式或简单间隔
- 启用后自动执行
- 可创建多个计划

### A1.6 Settings 模型

**需求描述**：
存储应用配置信息，单例模式（只有一条记录）

**字段要求**：
| 字段 | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| ID | uint | 固定为 1 | 单例标识 |
| AutoScan | bool | true | 是否自动扫描 |
| ScanInterval | int | 30 | 自动扫描间隔（秒） |
| IPRange | string | "192.168.1.0/24" | 扫描网段（CIDR 格式） |
| PingTimeout | int | 1000 | Ping 超时时间（毫秒） |
| Workers | int | 50 | 并发扫描数 |
| **EnableAutoScan** | bool | false | **启用自动扫描** |
| **AutoScanCron** | string | "" | **Cron 表达式** |
| **RetentionDays** | int | 30 | **数据保留天数** |
| **NotifyOffline** | bool | false | **离线通知** |
| CreatedAt | datetime | 自动 | - |
| UpdatedAt | datetime | 自动 | - |

**业务规则**：
- 数据库中只允许存在一条记录（ID=1）
- 修改配置后立即生效（无需重启）

---

## 功能需求 A2：Repository 接口

### A2.1 通用接口定义

**文件**：`repository.go`

**接口定义**：
```go
// DeviceRepository
type DeviceRepository interface {
    Create(ctx context.Context, device *models.Device) error
    GetByID(ctx context.Context, id uint) (*models.Device, error)
    GetByIP(ctx context.Context, ip string) (*models.Device, error)
    GetByMAC(ctx context.Context, mac string) (*models.Device, error)
    List(ctx context.Context, filter DeviceFilter) ([]models.Device, int64, error)
    ListHistory(ctx context.Context, limit int) ([]models.Device, error)
    UpdateOnlineStatus(ctx context.Context, ip string, online bool) error
    Update(ctx context.Context, device *models.Device) error
    BatchUpdateOnline(ctx context.Context, onlineIPs []string) error
    // 新增
    Search(ctx context.Context, keyword string) ([]models.Device, error)
    Delete(ctx context.Context, id uint) error
}

// UserRepository (新增)
type UserRepository interface {
    Create(ctx context.Context, user *models.User) error
    GetByID(ctx context.Context, id uint) (*models.User, error)
    GetByUsername(ctx context.Context, username string) (*models.User, error)
    Update(ctx context.Context, user *models.User) error
    List(ctx context.Context, page, size int) ([]models.User, int64, error)
}

// SessionRepository (新增，可选 - 如果 Session 存储在内存中则不需要持久化)
// Session 存储在内存中使用 sync.Map，不需要数据库支持
// 此接口仅用于文档说明，实际实现中不需要

// PingResultRepository (新增)
type PingResultRepository interface {
    Create(ctx context.Context, result *models.PingResult) error
    ListByDevice(ctx context.Context, deviceID uint, limit int) ([]models.PingResult, error)
    DeleteOlderThan(ctx context.Context, t time.Time) error
}

// ScanHistoryRepository (新增)
type ScanHistoryRepository interface {
    Create(ctx context.Context, history *models.ScanHistory) error
    Update(ctx context.Context, history *models.ScanHistory) error
    List(ctx context.Context, page, size int) ([]models.ScanHistory, int64, error)
    GetLatest(ctx context.Context) (*models.ScanHistory, error)
}

// AutoScanScheduleRepository (新增)
type AutoScanScheduleRepository interface {
    Create(ctx context.Context, schedule *models.AutoScanSchedule) error
    Update(ctx context.Context, schedule *models.AutoScanSchedule) error
    Delete(ctx context.Context, id uint) error
    List(ctx context.Context) ([]models.AutoScanSchedule, error)
    GetActive(ctx context.Context) ([]models.AutoScanSchedule, error)
}

// SettingsRepository
type SettingsRepository interface {
    Get(ctx context.Context) (*models.Settings, error)
    Update(ctx context.Context, settings *models.Settings) error
    InitDefault(ctx context.Context) error
}
```

### A2.2 DeviceRepository 实现

**文件**：`device.go`

**功能需求**：
1. **Create** - 插入新设备记录
   - 如果 IP 已存在，返回错误
   - 自动设置 FirstSeen 和 LastSeen

2. **GetByID/GetByIP/GetByMAC** - 查询设备
   - 不存在返回 nil, nil（不报错）
   - 支持上下文取消

3. **List** - 分页查询
   - 支持过滤条件：
     - OnlineOnly: 只查询在线设备
     - OfflineOnly: 只查询离线设备
     - Vendor: 按厂商过滤
     - Search: 搜索关键词（IP/MAC/厂商）
   - 支持分页：Page, PageSize
   - 返回总记录数（用于前端分页）

4. **ListHistory** - 历史记录
   - 按 LastSeen 倒序排序
   - 限制返回数量

5. **UpdateOnlineStatus** - 更新在线状态
   - 只更新 IsOnline 和 LastSeen 字段
   - 高性能（单条更新）

6. **BatchUpdateOnline** - 批量更新
   - 将指定 IP 列表设为在线
   - 其他 IP 设为离线
   - 事务操作，保证一致性

7. **Search** (新增) - 搜索设备
   - 支持 IP、MAC、厂商模糊匹配
   - 返回匹配的设备列表

8. **Delete** (新增) - 删除设备
   - 软删除或硬删除（由配置决定）

### A2.3 SettingsRepository 实现

**文件**：`settings.go`

**功能需求**：
1. **Get** - 获取配置
   - 查询 ID=1 的记录
   - 不存在则创建默认配置

2. **Update** - 更新配置
   - 只允许更新 ID=1 的记录
   - 验证参数范围（如 ScanInterval > 0）

3. **InitDefault** - 初始化默认配置
   - 应用启动时调用
   - 如果不存在则创建默认记录

---

## 功能需求 A3：数据库初始化

**文件**：`sqlite.go`

**功能需求**：
1. **连接 SQLite**
   - 数据库文件路径：`data/app.db`
   - 如果不存在则自动创建
   - 启用外键约束

2. **自动迁移**
   - 自动创建所有表结构（Device, User, PingResult, ScanHistory, AutoScanSchedule, Settings）
   - 自动添加缺失的索引
   - 不删除已有数据

3. **连接池配置**
   - 最大连接数：10
   - 最大空闲连接：5
   - 连接超时：30 秒

4. **日志配置**
   - 开发模式：打印所有 SQL
   - 生产模式：只打印错误 SQL
   - 慢查询日志：> 100ms

5. **初始化默认数据**
   - 创建默认 admin 用户（如果不存在）
   - 创建默认 Settings 记录

**配置示例**：
```go
db, err := gorm.Open(sqlite.Open("data/app.db"), &gorm.Config{
    Logger: logger.Default.LogMode(logger.Info),
})

// 自动迁移所有模型
db.AutoMigrate(
    &models.Device{},
    &models.User{},
    &models.PingResult{},
    &models.ScanHistory{},
    &models.AutoScanSchedule{},
    &models.Settings{},
)

sqlDB, _ := db.DB()
sqlDB.SetMaxOpenConns(10)
sqlDB.SetMaxIdleConns(5)
sqlDB.SetConnMaxLifetime(time.Hour)
```

---

## 验收标准

- [ ] Device 模型包含所有必需字段（包括新增字段）
- [ ] User 模型支持用户认证
- [ ] PingResult 模型记录 Ping 结果
- [ ] ScanHistory 模型记录扫描历史
- [ ] AutoScanSchedule 模型支持定时扫描
- [ ] Settings 模型支持单例模式
- [ ] Repository 接口定义完整
- [ ] 所有 CRUD 操作有单元测试
- [ ] 数据库自动迁移正常工作
- [ ] 支持上下文取消
- [ ] 批量操作使用事务
- [ ] 默认 admin 用户创建成功

---

## 开发任务清单

### 任务 A1：数据模型
- [ ] 创建 `models/device.go`
- [ ] 定义 Device 结构体（包含新增字段）
- [ ] 定义 DeviceFilter 结构体
- [ ] 创建 `models/user.go`
- [ ] 定义 User 结构体
- [ ] 创建 `models/ping_result.go`
- [ ] 定义 PingResult 结构体
- [ ] 创建 `models/scan_history.go`
- [ ] 定义 ScanHistory 结构体
- [ ] 创建 `models/auto_scan_schedule.go`
- [ ] 定义 AutoScanSchedule 结构体
- [ ] 创建 `models/settings.go`
- [ ] 定义 Settings 结构体（包含新增字段）

### 任务 A2：Repository 实现
- [ ] 创建 `repository/repository.go`
- [ ] 定义所有 Repository 接口
- [ ] 创建 `repository/device.go`
- [ ] 实现 DeviceRepository 所有方法（包括 Search、Delete）
- [ ] 创建 `repository/user.go`
- [ ] 实现 UserRepository 所有方法
- [ ] 创建 `repository/ping_result.go`
- [ ] 实现 PingResultRepository 所有方法
- [ ] 创建 `repository/scan_history.go`
- [ ] 实现 ScanHistoryRepository 所有方法
- [ ] 创建 `repository/auto_scan_schedule.go`
- [ ] 实现 AutoScanScheduleRepository 所有方法
- [ ] 创建 `repository/settings.go`
- [ ] 实现 SettingsRepository 所有方法

### 任务 A3：数据库
- [ ] 创建 `database/sqlite.go`
- [ ] 实现数据库连接函数
- [ ] 实现自动迁移（所有模型）
- [ ] 实现连接池配置
- [ ] 实现默认 admin 用户创建
- [ ] 实现默认 Settings 创建
- [ ] 添加数据库初始化测试

---

## 相关文档

- [架构设计文档](../../../.trae/documents/wifi-device-scanner-architecture.md)
- [并行开发计划](../../../.trae/documents/parallel-development-plan.md)
- [功能补充计划](../../../.trae/documents/feature-enhancement-plan.md)
- [模块 B：扫描层](./module-b-scanner.md)
- [模块 C：业务层](./module-c-service.md)
