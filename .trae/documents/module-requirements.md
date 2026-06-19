# WiFi 设备检测工具 - 模块需求规格说明书

## 文档索引

| 文档名称 | 路径 | 说明 |
|----------|------|------|
| 架构设计文档 | `.trae/documents/wifi-device-scanner-architecture.md` | 整体架构、技术栈 |
| 并行开发计划 | `.trae/documents/parallel-development-plan.md` | 开发阶段、分工 |
| **模块需求规格** | `.trae/documents/module-requirements.md` | 模块详细功能需求 |

---

## 模块 A：数据层（Data Layer）

### 模块概述

**职责**：定义数据模型，实现数据持久化操作

**核心文件**：
```
internal/
├── models/
│   ├── device.go
│   └── settings.go
├── repository/
│   ├── repository.go
│   ├── device.go
│   └── settings.go
└── database/
    └── sqlite.go
```

---

### 功能需求 A1：数据模型定义

#### A1.1 Device 模型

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
| CreatedAt | datetime | 自动 | 记录创建时间 |
| UpdatedAt | datetime | 自动 | 记录更新时间 |

**业务规则**：
- IP + MAC 组合唯一（同一设备不同 IP 算不同记录）
- IsOnline 字段需要频繁更新，需要索引优化
- LastSeen 在每次扫描到时更新

**示例数据**：
```go
Device{
    ID:        1,
    IP:        "192.168.1.100",
    MAC:       "a4:83:e7:xx:xx:xx",
    Hostname:  "iPhone-13",
    Vendor:    "Apple, Inc.",
    IsOnline:  true,
    FirstSeen: "2024-01-10 08:00:00",
    LastSeen:  "2024-01-15 10:30:00",
}
```

#### A1.2 Settings 模型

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
| CreatedAt | datetime | 自动 | - |
| UpdatedAt | datetime | 自动 | - |

**业务规则**：
- 数据库中只允许存在一条记录（ID=1）
- 修改配置后立即生效（无需重启）

---

### 功能需求 A2：Repository 接口

#### A2.1 通用接口定义

**文件**：`repository.go`

**接口定义**：
```go
type DeviceRepository interface {
    // 创建设备记录
    Create(ctx context.Context, device *models.Device) error
    
    // 根据 ID 查询
    GetByID(ctx context.Context, id uint) (*models.Device, error)
    
    // 根据 IP 查询
    GetByIP(ctx context.Context, ip string) (*models.Device, error)
    
    // 根据 MAC 查询
    GetByMAC(ctx context.Context, mac string) (*models.Device, error)
    
    // 分页列表查询
    List(ctx context.Context, filter DeviceFilter) ([]models.Device, int64, error)
    
    // 历史记录（按最后在线时间倒序）
    ListHistory(ctx context.Context, limit int) ([]models.Device, error)
    
    // 更新在线状态
    UpdateOnlineStatus(ctx context.Context, ip string, online bool) error
    
    // 更新设备信息
    Update(ctx context.Context, device *models.Device) error
    
    // 批量更新在线状态（扫描后调用）
    BatchUpdateOnline(ctx context.Context, onlineIPs []string) error
}

type SettingsRepository interface {
    // 获取配置（单例）
    Get(ctx context.Context) (*models.Settings, error)
    
    // 更新配置
    Update(ctx context.Context, settings *models.Settings) error
    
    // 初始化默认配置
    InitDefault(ctx context.Context) error
}
```

#### A2.2 DeviceRepository 实现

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

#### A2.3 SettingsRepository 实现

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

### 功能需求 A3：数据库初始化

**文件**：`sqlite.go`

**功能需求**：
1. **连接 SQLite**
   - 数据库文件路径：`data/app.db`
   - 如果不存在则自动创建
   - 启用外键约束

2. **自动迁移**
   - 自动创建表结构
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

**配置示例**：
```go
db, err := gorm.Open(sqlite.Open("data/app.db"), &gorm.Config{
    Logger: logger.Default.LogMode(logger.Info),
})

db.Set("gorm:table_options", "CHARSET=utf8mb4")

sqlDB, _ := db.DB()
sqlDB.SetMaxOpenConns(10)
sqlDB.SetMaxIdleConns(5)
sqlDB.SetConnMaxLifetime(time.Hour)
```

---

### 验收标准

- [ ] Device 模型包含所有必需字段
- [ ] Settings 模型支持单例模式
- [ ] Repository 接口定义完整
- [ ] 所有 CRUD 操作有单元测试
- [ ] 数据库自动迁移正常工作
- [ ] 支持上下文取消
- [ ] 批量操作使用事务

---

## 模块 B：扫描层（Scanner Layer）

### 模块概述

**职责**：实现网络探测功能，包括 Ping、ARP、MAC 厂商查询

**核心文件**：
```
internal/
└── scanner/
    ├── scanner.go
    ├── ping.go
    ├── arp.go
    └── oui.go
pkg/
└── netutil/
    └── interface.go
```

---

### 功能需求 B1：Scanner 接口定义

**文件**：`scanner.go`

**接口定义**：
```go
type Scanner interface {
    // 单个 IP Ping 检测
    Ping(ctx context.Context, ip string, timeout time.Duration) (bool, time.Duration, error)
    
    // 批量 Ping 检测（并发控制）
    PingBatch(ctx context.Context, ips []string, workers int) map[string]bool
    
    // 获取 MAC 地址
    GetMAC(ctx context.Context, ip string) (string, error)
    
    // 获取本机网络信息
    GetLocalNetwork() (string, error)
}

type OUILookup interface {
    // 根据 MAC 前缀查询厂商
    Lookup(mac string) (string, error)
}
```

---

### 功能需求 B2：Ping 实现

**文件**：`ping.go`

**功能需求**：
1. **Ping 方法**
   - 使用 go-ping 库
   - UDP 模式（无需管理员权限）
   - 可配置超时时间
   - 返回是否在线 + 延迟时间

2. **PingBatch 方法**
   - 支持并发 Ping（可配置 workers 数量）
   - 使用 goroutine 池控制并发
   - 使用 channel 收集结果
   - 支持上下文取消
   - 返回 map[ip]online

3. **错误处理**
   - 网络不可达：返回错误
   - 超时：返回 false, nil
   - 权限不足：降级到 UDP 模式

**实现示例**：
```go
func (s *PingScanner) Ping(ctx context.Context, ip string, timeout time.Duration) (bool, time.Duration, error) {
    pinger, err := ping.NewPinger(ip)
    if err != nil {
        return false, 0, err
    }
    
    pinger.SetPrivileged(false)  // UDP 模式
    pinger.Count = 1
    pinger.Timeout = timeout
    
    done := make(chan struct{})
    go func() {
        pinger.Run()
        close(done)
    }()
    
    select {
    case <-ctx.Done():
        return false, 0, ctx.Err()
    case <-done:
        stats := pinger.Statistics()
        if stats.PacketsRecv > 0 {
            return true, stats.AvgRtt, nil
        }
        return false, 0, nil
    }
}
```

---

### 功能需求 B3：ARP 实现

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
    cache sync.Map  // map[ip]macEntry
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
        mac: mac,
        timestamp: time.Now(),
        ttl: 5 * time.Minute,
    })
    
    return mac, nil
}
```

---

### 功能需求 B4：OUI 查询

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

**数据示例**：
```
00:00:00    IEEE 802 Committee
00:00:01    Xerox Corporation
00:00:02    Xerox Corporation
a4:83:e7    Apple, Inc.
```

**实现示例**：
```go
type OUILookup struct {
    vendors map[string]string  // 前 8 位 -> 厂商
}

func (o *OUILookup) Lookup(mac string) string {
    // 标准化 MAC 格式
    mac = strings.ToUpper(strings.ReplaceAll(mac, ":", ""))
    
    // 取前 6 位（OUI 部分）
    oui := mac[:6]
    
    if vendor, ok := o.vendors[oui]; ok {
        return vendor
    }
    return "Unknown"
}
```

---

### 功能需求 B5：网络接口工具

**文件**：`pkg/netutil/interface.go`

**功能需求**：
1. **GetLocalNetwork**
   - 获取本机默认网关
   - 获取本机 IP 地址
   - 推断网段（如 192.168.1.0/24）

2. **GetAllInterfaces**
   - 获取所有网络接口
   - 过滤掉虚拟接口（VMware、VirtualBox）
   - 返回接口列表（名称、IP、掩码）

3. **ParseCIDR**
   - 解析 CIDR 格式（如 "192.168.1.0/24"）
   - 返回 IP 范围（起始 IP、结束 IP）
   - 计算 IP 总数

**实现示例**：
```go
func GetLocalNetwork() (string, error) {
    // 1. 获取默认网关
    gateway, err := gateway.DiscoverGateway()
    if err != nil {
        return "", err
    }
    
    // 2. 获取本机 IP
    ip, err := getLocalIP(gateway)
    if err != nil {
        return "", err
    }
    
    // 3. 推断网段（假设 /24）
    // 192.168.1.100 -> 192.168.1.0/24
    network := inferNetwork(ip)
    
    return network, nil
}
```

---

### 验收标准

- [ ] Ping 支持 UDP 模式（无需管理员）
- [ ] PingBatch 支持并发控制
- [ ] ARP 获取 MAC 准确
- [ ] OUI 查询响应时间 < 1ms
- [ ] 支持上下文取消
- [ ] 所有方法有单元测试
- [ ] 网络接口检测跨平台

---

## 模块 C：业务层（Service Layer）

### 模块概述

**职责**：编排业务逻辑，协调 Scanner 和 Repository

**核心文件**：
```
internal/
└── service/
    ├── device.go
    ├── scan.go
    └── settings.go
```

---

### 功能需求 C1：DeviceService

**文件**：`device.go`

**功能需求**：
1. **ListDevices**
   - 调用 Repository.List()
   - 支持过滤、分页
   - 返回设备列表 + 总数

2. **GetDeviceDetail**
   - 根据 ID 查询设备
   - 返回完整设备信息
   - 不存在返回错误

3. **GetDeviceHistory**
   - 查询最近 N 条历史记录
   - 按 LastSeen 倒序

4. **DeleteDevice**
   - 根据 ID 删除设备
   - 软删除（标记 deleted_at）

**业务规则**：
- 列表查询需要高性能（添加索引）
- 支持按在线状态筛选

---

### 功能需求 C2：ScanService

**文件**：`scan.go`

**功能需求**：
1. **StartScan**
   - 解析扫描参数（IP 范围、超时、并发数）
   - 调用 Scanner.PingBatch() 批量扫描
   - 对在线设备调用 Scanner.GetMAC()
   - 调用 OUILookup 查询厂商
   - 调用 Repository 保存结果
   - 更新扫描进度状态

2. **GetScanStatus**
   - 返回当前扫描状态
   - 包括：运行中、进度、已发现设备数

3. **StopScan**
   - 取消正在进行的扫描
   - 清理资源
   - 保存已扫描结果

4. **StartAutoScan**
   - 根据配置定时扫描
   - 使用 goroutine + ticker
   - 支持动态停止

**并发控制**：
```go
type ScanService struct {
    scanner    Scanner
    repository DeviceRepository
    mu         sync.Mutex
    status     ScanStatus
    cancel     context.CancelFunc
}

func (s *ScanService) StartScan(ctx context.Context, opts ScanOptions) error {
    s.mu.Lock()
    if s.status.Running {
        s.mu.Unlock()
        return errors.New("scan already running")
    }
    
    ctx, s.cancel = context.WithCancel(ctx)
    s.status = ScanStatus{Running: true, Start: time.Now()}
    s.mu.Unlock()
    
    defer func() {
        s.mu.Lock()
        s.status.Running = false
        s.mu.Unlock()
    }()
    
    // 执行扫描...
}
```

---

### 功能需求 C3：SettingsService

**文件**：`settings.go`

**功能需求**：
1. **GetSettings**
   - 获取当前配置

2. **UpdateSettings**
   - 更新配置
   - 验证参数范围
   - 如果 AutoScan 变更，重启定时任务

3. **ResetToDefault**
   - 恢复默认配置

**业务规则**：
- 配置修改后立即生效
- AutoScan 开启时，立即执行一次扫描

---

### 验收标准

- [ ] ScanService 支持并发控制
- [ ] 扫描进度实时更新
- [ ] 支持取消扫描
- [ ] 自动扫描定时执行
- [ ] 配置修改立即生效
- [ ] 所有服务有单元测试

---

## 模块 D：API 层（Handler Layer）

### 模块概述

**职责**：实现 HTTP API，处理请求和响应

**核心文件**：
```
internal/
└── api/
    ├── router.go
    ├── middleware/
    │   └── cors.go
    └── handler/
        ├── device.go
        ├── scan.go
        └── settings.go
```

---

### 功能需求 D1：路由配置

**文件**：`router.go`

**路由表**：
```go
func SetupRouter() *gin.Engine {
    r := gin.Default()
    
    // CORS 中间件
    r.Use(CORSMiddleware())
    
    // API 路由组
    api := r.Group("/api")
    {
        // 设备相关
        api.GET("/devices", handler.ListDevices)
        api.GET("/devices/:id", handler.GetDevice)
        api.GET("/devices/history", handler.GetHistory)
        
        // 扫描相关
        api.POST("/scan/start", handler.StartScan)
        api.GET("/scan/status", handler.GetStatus)
        api.POST("/scan/stop", handler.StopScan)
        
        // 设置相关
        api.GET("/settings", handler.GetSettings)
        api.PUT("/settings", handler.UpdateSettings)
    }
    
    // 静态文件（前端）
    r.Static("/static", "./web/dist")
    
    return r
}
```

---

### 功能需求 D2：CORS 中间件

**文件**：`middleware/cors.go`

**配置要求**：
- 允许所有来源（开发环境）
- 允许方法：GET, POST, PUT, DELETE
- 允许头部：Content-Type, Authorization
- 允许凭证：true
- 预检请求缓存：24 小时

---

### 功能需求 D3：Handler 实现

#### D3.1 DeviceHandler

**文件**：`handler/device.go`

**API 端点**：

1. **GET /api/devices**
   - 查询参数：page, size, online
   - 响应：
   ```json
   {
     "devices": [...],
     "total": 100,
     "page": 1,
     "size": 20
   }
   ```

2. **GET /api/devices/:id**
   - 路径参数：id
   - 响应：
   ```json
   {
     "device": {...}
   }
   ```

3. **GET /api/devices/history**
   - 查询参数：limit
   - 响应：
   ```json
   {
     "devices": [...]
   }
   ```

#### D3.2 ScanHandler

**文件**：`handler/scan.go`

**API 端点**：

1. **POST /api/scan/start**
   - 请求体：
   ```json
   {
     "ipRange": "192.168.1.0/24",
     "timeout": 1000,
     "workers": 50
   }
   ```
   - 响应：
   ```json
   {
     "success": true,
     "message": "scan started"
   }
   ```

2. **GET /api/scan/status**
   - 响应：
   ```json
   {
     "running": true,
     "progress": 0.65,
     "found": 12,
     "total": 254,
     "current": "192.168.1.128",
     "startedAt": "2024-01-15T10:30:00Z"
   }
   ```

3. **POST /api/scan/stop**
   - 响应：
   ```json
   {
     "success": true
   }
   ```

#### D3.3 SettingsHandler

**文件**：`handler/settings.go`

**API 端点**：

1. **GET /api/settings**
   - 响应：
   ```json
   {
     "autoScan": true,
     "scanInterval": 30,
     "ipRange": "192.168.1.0/24",
     "pingTimeout": 1000,
     "workers": 50
   }
   ```

2. **PUT /api/settings**
   - 请求体：同上
   - 响应：
   ```json
   {
     "success": true
   }
   ```

---

### 功能需求 D4：错误处理

**统一错误响应格式**：
```json
{
  "error": {
    "code": "SCAN_RUNNING",
    "message": "A scan is already running",
    "details": {}
  }
}
```

**错误码定义**：
| 错误码 | HTTP 状态 | 说明 |
|--------|-----------|------|
| SUCCESS | 200 | 成功 |
| BAD_REQUEST | 400 | 请求参数错误 |
| NOT_FOUND | 404 | 资源不存在 |
| CONFLICT | 409 | 资源冲突（如扫描已在运行） |
| INTERNAL_ERROR | 500 | 服务器内部错误 |

---

### 验收标准

- [ ] 所有 API 端点实现
- [ ] CORS 配置正确
- [ ] 错误处理统一
- [ ] 参数验证完善
- [ ] API 文档完整
- [ ] 支持 Swagger（可选）

---

## 模块 E：前端基础（Frontend Base）

### 模块概述

**职责**：搭建前端项目框架，配置基础组件

**核心文件**：
```
web/
├── src/
│   ├── lib/
│   │   └── utils.ts
│   ├── types/
│   │   └── index.ts
│   └── components/ui/
├── components.json
├── package.json
├── vite.config.ts
├── tailwind.config.js
└── tsconfig.json
```

---

### 功能需求 E1：项目初始化

**需求描述**：
使用 Vite 创建 React + TypeScript 项目

**配置要求**：
- Node.js >= 18
- TypeScript >= 5.0
- React 18
- Vite 5

**命令**：
```bash
npm create vite@latest web -- --template react-ts
cd web
npm install
```

---

### 功能需求 E2：依赖安装

**核心依赖**：
```json
{
  "dependencies": {
    "react": "^18.2.0",
    "react-dom": "^18.2.0",
    "@tanstack/react-query": "^5.0.0",
    "axios": "^1.6.0",
    "lucide-react": "^0.300.0"
  },
  "devDependencies": {
    "typescript": "^5.3.0",
    "vite": "^5.0.0",
    "tailwindcss": "^3.4.0",
    "autoprefixer": "^10.4.0",
    "postcss": "^8.4.0"
  }
}
```

---

### 功能需求 E3：shadcn/ui 配置

**文件**：`components.json`

**配置内容**：
```json
{
  "$schema": "https://ui.shadcn.com/schema.json",
  "style": "default",
  "rsc": false,
  "tsx": true,
  "tailwind": {
    "config": "tailwind.config.js",
    "css": "src/index.css",
    "baseColor": "slate",
    "cssVariables": true
  },
  "aliases": {
    "components": "@/components",
    "utils": "@/lib/utils"
  }
}
```

**安装组件**：
```bash
npx shadcn-ui@latest init
npx shadcn-ui@latest add button card dialog table
```

---

### 功能需求 E4：类型定义

**文件**：`src/types/index.ts`

**类型定义**：
```typescript
export interface Device {
  id: number
  ip: string
  mac: string
  hostname: string
  vendor: string
  is_online: boolean
  first_seen: string
  last_seen: string
}

export interface Settings {
  auto_scan: boolean
  scan_interval: number
  ip_range: string
  ping_timeout: number
  workers: number
}

export interface ScanStatus {
  running: boolean
  progress: number
  found: number
  total: number
  current: string
  started_at: string
}

export interface DeviceListResponse {
  devices: Device[]
  total: number
  page: number
  size: number
}
```

---

### 功能需求 E5：工具函数

**文件**：`src/lib/utils.ts`

**功能需求**：
1. **cn** - 合并 Tailwind 类名
2. **formatMAC** - 格式化 MAC 地址
3. **formatIP** - 格式化 IP 地址
4. **formatDate** - 格式化日期
5. **calculateNetwork** - 计算网段 IP 范围

---

### 验收标准

- [ ] Vite 项目正常运行
- [ ] shadcn/ui 组件可用
- [ ] TypeScript 类型定义完整
- [ ] Tailwind CSS 配置正确
- [ ] 开发服务器启动正常

---

## 模块 F：前端功能（Frontend Features）

### 模块概述

**职责**：实现业务组件和数据交互

**核心文件**：
```
web/src/
├── components/
│   ├── layout/
│   │   ├── Header.tsx
│   │   └── Layout.tsx
│   ├── DeviceCard.tsx
│   ├── DeviceTable.tsx
│   ├── StatsCard.tsx
│   └── SettingsPanel.tsx
├── hooks/
│   ├── useDevices.ts
│   └── useAutoRefresh.ts
├── api/
│   └── client.ts
├── App.tsx
└── main.tsx
```

---

### 功能需求 F1：API 客户端

**文件**：`src/api/client.ts`

**功能需求**：
1. **Axios 实例配置**
   - baseURL: http://localhost:8080/api
   - timeout: 10000
   - 拦截器：统一错误处理

2. **API 方法封装**
   ```typescript
   export const deviceAPI = {
     list: (params) => axios.get('/devices', { params }),
     getById: (id) => axios.get(`/devices/${id}`),
     getHistory: (limit) => axios.get('/devices/history', { params: { limit } }),
   }
   
   export const scanAPI = {
     start: (opts) => axios.post('/scan/start', opts),
     getStatus: () => axios.get('/scan/status'),
     stop: () => axios.post('/scan/stop'),
   }
   
   export const settingsAPI = {
     get: () => axios.get('/settings'),
     update: (opts) => axios.put('/settings', opts),
   }
   ```

---

### 功能需求 F2：自定义 Hooks

#### F2.1 useDevices

**文件**：`src/hooks/useDevices.ts`

**功能需求**：
- 使用 TanStack Query 管理设备数据
- 支持分页查询
- 支持自动刷新
- 支持手动刷新

**实现示例**：
```typescript
export function useDevices(filters: DeviceFilters) {
  const query = useQuery({
    queryKey: ['devices', filters],
    queryFn: () => deviceAPI.list(filters),
    refetchInterval: 30000, // 30 秒自动刷新
  })
  
  return {
    devices: query.data?.devices ?? [],
    total: query.data?.total ?? 0,
    loading: query.isLoading,
    error: query.error,
    refresh: query.refetch,
  }
}
```

#### F2.2 useAutoRefresh

**文件**：`src/hooks/useAutoRefresh.ts`

**功能需求**：
- 可配置的刷新间隔
- 页面可见时刷新
- 页面隐藏时暂停
- 手动开始/停止

---

### 功能需求 F3：布局组件

#### F3.1 Header

**文件**：`src/components/layout/Header.tsx`

**UI 元素**：
- 应用标题（Logo + 文字）
- 刷新按钮
- 设置按钮
- 扫描状态指示器

**响应式**：
- 移动端：简化布局
- 桌面端：完整布局

#### F3.2 Layout

**文件**：`src/components/layout/Layout.tsx`

**功能需求**：
- 包含 Header
- 响应式容器
- 深色模式支持

---

### 功能需求 F4：功能组件

#### F4.1 DeviceCard（移动端）

**文件**：`src/components/DeviceCard.tsx`

**UI 元素**：
- 设备状态指示器（在线/离线）
- IP 地址
- MAC 地址
- 厂商名称
- 主机名（如果有）
- 首次/最后在线时间

**交互**：
- 点击展开详情（可选）

#### F4.2 DeviceTable（桌面端）

**文件**：`src/components/DeviceTable.tsx`

**UI 元素**：
- 表格列：IP、MAC、厂商、主机名、状态、首次发现、最近在线
- 表头排序
- 行高亮（在线/离线不同颜色）

#### F4.3 StatsCard

**文件**：`src/components/StatsCard.tsx`

**UI 元素**：
- 在线设备数
- 离线设备数
- 历史总设备数
- 当前扫描进度（如果正在扫描）

#### F4.4 SettingsPanel

**文件**：`src/components/SettingsPanel.tsx`

**UI 元素**：
- 自动扫描开关
- 扫描间隔输入（秒）
- IP 范围输入
- Ping 超时输入
- 并发数输入
- 保存/取消按钮

**交互**：
- 弹窗形式（Dialog）
- 表单验证
- 保存后提示

---

### 功能需求 F5：主应用

**文件**：`src/App.tsx`

**功能需求**：
1. **页面布局**
   - Header + 主内容区
   - 响应式网格布局

2. **状态管理**
   - 使用 TanStack Query
   - 全局状态（可选：Zustand）

3. **主题支持**
   - 深色模式切换（可选）

---

### 验收标准

- [ ] 所有组件实现
- [ ] 响应式布局正常
- [ ] 自动刷新工作
- [ ] API 交互正常
- [ ] 表单验证正确
- [ ] 错误提示友好

---

## 文档维护

### 版本历史

| 版本 | 日期 | 修改内容 | 作者 |
|------|------|----------|------|
| 1.0 | 2024-01-15 | 初始版本 | - |

### 变更流程

1. 提出变更需求
2. 更新本文档
3. 通知相关开发人员
4. 同步更新代码注释
