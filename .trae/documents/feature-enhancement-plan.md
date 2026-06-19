# WiFi 设备检测工具 - 功能补充与数据库设计计划

## 计划概述

**创建时间**: 2024-01-15  
**目标**: 补充 6 个模块的需求规格文档，添加新功能，完善数据库设计

---

## 一、新增功能清单

### 1.1 模块 F（前端功能）新增需求

| 编号 | 功能 | 优先级 | 工作量 | 描述 |
|------|------|--------|--------|------|
| F-New-1 | 手动扫描触发 | P0 | 低 | Header 添加"开始扫描"按钮 |
| F-New-2 | 扫描进度显示 | P0 | 中 | 进度条、百分比、当前扫描 IP |
| F-New-3 | 设备详情查看 | P1 | 中 | 弹窗显示设备完整信息 |
| F-New-4 | 设备搜索功能 | P1 | 低 | 按 IP/MAC/厂商搜索 |
| F-New-5 | 设备筛选功能 | P1 | 低 | 在线/离线/全部筛选 |
| F-New-6 | 导出 CSV 功能 | P2 | 低 | 导出设备列表为 CSV |
| F-New-7 | Toast 错误提示 | P1 | 中 | 统一错误提示系统 |
| F-New-8 | 设置保存反馈 | P1 | 低 | 保存成功后提示 |
| F-New-9 | 登录功能 | P0 | 中 | 用户认证，防止未授权访问 |
| F-New-10 | 自动扫描配置 | P0 | 中 | 定时扫描配置界面 |

### 1.2 模块 E（前端基础）新增需求

| 编号 | 功能 | 优先级 | 工作量 | 描述 |
|------|------|--------|--------|------|
| E-New-1 | 登录页面 | P0 | 中 | 用户名密码输入 |
| E-New-2 | Toast 组件 | P1 | 低 | shadcn/ui Toast 组件 |
| E-New-3 | 进度条组件 | P0 | 低 | shadcn/ui Progress 组件 |
| E-New-4 | 搜索框组件 | P1 | 低 | 带清除的搜索输入框 |
| E-New-5 | 筛选下拉框 | P1 | 低 | 状态筛选 Select 组件 |

### 1.3 模块 D（API 层）新增需求

| 编号 | 功能 | 优先级 | 工作量 | 描述 |
|------|------|--------|--------|------|
| D-New-1 | 登录 API | P0 | 中 | POST /api/auth/login |
| D-New-2 | 登出 API | P0 | 低 | POST /api/auth/logout |
| D-New-3 | 当前用户 API | P0 | 低 | GET /api/auth/me |
| D-New-4 | 手动扫描 API | P0 | 低 | 已存在，需完善 |
| D-New-5 | 扫描进度 API | P0 | 低 | 已存在，需完善 |
| D-New-6 | 导出 API | P2 | 低 | GET /api/devices/export |

### 1.4 模块 C（业务层）新增需求

| 编号 | 功能 | 优先级 | 工作量 | 描述 |
|------|------|--------|--------|------|
| C-New-1 | 认证服务 | P0 | 中 | 用户认证逻辑 |
| C-New-2 | 自动扫描调度器 | P0 | 中 | 定时任务调度 |
| C-New-3 | 导出服务 | P2 | 低 | CSV 导出逻辑 |
| C-New-4 | 扫描进度管理 | P0 | 低 | 进度状态管理 |

### 1.5 模块 B（扫描层）新增需求

| 编号 | 功能 | 优先级 | 工作量 | 描述 |
|------|------|--------|--------|------|
| B-New-1 | 扫描进度回调 | P0 | 中 | 实时进度通知 |
| B-New-2 | 网段解析优化 | P1 | 低 | CIDR 解析增强 |

### 1.6 模块 A（数据层）新增需求

| 编号 | 功能 | 优先级 | 工作量 | 描述 |
|------|------|--------|--------|------|
| A-New-1 | User 模型 | P0 | 低 | 用户认证表 |
| A-New-2 | ScanHistory 模型 | P1 | 低 | 扫描历史记录 |
| A-New-3 | PingResult 模型 | P0 | 低 | Ping 结果记录 |

---

## 二、数据库设计

### 2.1 新增数据表

#### 2.1.1 users 表（用户认证）

```sql
CREATE TABLE users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    email TEXT,
    role TEXT DEFAULT 'admin',  -- admin, user
    is_active BOOLEAN DEFAULT TRUE,
    last_login_at DATETIME,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- 索引
CREATE INDEX idx_users_username ON users(username);
CREATE INDEX idx_users_role ON users(role);
```

**Go 模型**：
```go
type User struct {
    ID        uint      `gorm:"primaryKey" json:"id"`
    Username  string    `gorm:"uniqueIndex;not null" json:"username"`
    Password  string    `gorm:"column:password_hash;not null" json:"-"`
    Email     string    `gorm:"" json:"email"`
    Role      string    `gorm:"default:'admin'" json:"role"`
    IsActive  bool      `gorm:"default:true" json:"is_active"`
    LastLogin *time.Time `json:"last_login_at"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}
```

---

#### 2.1.2 ping_results 表（Ping 结果记录）

```sql
CREATE TABLE ping_results (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    device_id INTEGER NOT NULL,
    ip TEXT NOT NULL,
    success BOOLEAN NOT NULL,
    latency_ms INTEGER,  -- 延迟（毫秒）
    error_message TEXT,
    scanned_at DATETIME NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (device_id) REFERENCES devices(id)
);

-- 索引
CREATE INDEX idx_ping_results_device_id ON ping_results(device_id);
CREATE INDEX idx_ping_results_scanned_at ON ping_results(scanned_at);
CREATE INDEX idx_ping_results_success ON ping_results(success);
```

**Go 模型**：
```go
type PingResult struct {
    ID         uint      `gorm:"primaryKey" json:"id"`
    DeviceID   uint      `gorm:"index;not null" json:"device_id"`
    Device     *Device   `gorm:"foreignKey:DeviceID" json:"device,omitempty"`
    IP         string    `gorm:"not null" json:"ip"`
    Success    bool      `gorm:"not null;index" json:"success"`
    LatencyMs  *int      `gorm:"" json:"latency_ms,omitempty"`
    ErrorMessage *string `gorm:"" json:"error_message,omitempty"`
    ScannedAt  time.Time `gorm:"index;not null" json:"scanned_at"`
    CreatedAt  time.Time `json:"created_at"`
}
```

---

#### 2.1.3 scan_histories 表（扫描历史记录）

```sql
CREATE TABLE scan_histories (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    started_at DATETIME NOT NULL,
    completed_at DATETIME,
    status TEXT DEFAULT 'running',  -- running, completed, failed
    ip_range TEXT NOT NULL,
    total_ips INTEGER DEFAULT 0,
    scanned_ips INTEGER DEFAULT 0,
    found_devices INTEGER DEFAULT 0,
    progress REAL DEFAULT 0.0,  -- 0.0 - 1.0
    triggered_by TEXT DEFAULT 'manual',  -- manual, auto, schedule
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- 索引
CREATE INDEX idx_scan_histories_started_at ON scan_histories(started_at);
CREATE INDEX idx_scan_histories_status ON scan_histories(status);
```

**Go 模型**：
```go
type ScanHistory struct {
    ID           uint      `gorm:"primaryKey" json:"id"`
    StartedAt    time.Time `gorm:"not null;index" json:"started_at"`
    CompletedAt  *time.Time `gorm:"" json:"completed_at"`
    Status       string    `gorm:"default:'running';index" json:"status"`
    IPRnage      string    `gorm:"not null" json:"ip_range"`
    TotalIPs     int       `gorm:"default:0" json:"total_ips"`
    ScannedIPs   int       `gorm:"default:0" json:"scanned_ips"`
    FoundDevices int       `gorm:"default:0" json:"found_devices"`
    Progress     float64   `gorm:"default:0.0" json:"progress"`
    TriggeredBy  string    `gorm:"default:'manual'" json:"triggered_by"`
    CreatedAt    time.Time `json:"created_at"`
}
```

---

#### 2.1.4 auto_scan_schedules 表（自动扫描计划）

```sql
CREATE TABLE auto_scan_schedules (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    is_active BOOLEAN DEFAULT TRUE,
    ip_range TEXT NOT NULL,
    cron_expression TEXT,  -- Cron 表达式，如 "0 */30 * * * *" 表示每 30 分钟
    interval_seconds INTEGER,  -- 间隔秒数（简单模式）
    last_run_at DATETIME,
    next_run_at DATETIME,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- 索引
CREATE INDEX idx_auto_scan_schedules_active ON auto_scan_schedules(is_active);
CREATE INDEX idx_auto_scan_schedules_next_run ON auto_scan_schedules(next_run_at);
```

**Go 模型**：
```go
type AutoScanSchedule struct {
    ID             uint       `gorm:"primaryKey" json:"id"`
    Name           string     `gorm:"not null" json:"name"`
    IsActive       bool       `gorm:"default:true;index" json:"is_active"`
    IPRange        string     `gorm:"not null" json:"ip_range"`
    CronExpression *string    `gorm:"" json:"cron_expression,omitempty"`
    IntervalSeconds int       `gorm:"" json:"interval_seconds"`
    LastRunAt      *time.Time `gorm:"" json:"last_run_at"`
    NextRunAt      *time.Time `gorm:"index" json:"next_run_at"`
    CreatedAt      time.Time  `json:"created_at"`
    UpdatedAt      time.Time  `json:"updated_at"`
}
```

---

### 2.2 修改现有表

#### 2.2.1 devices 表增强

**原字段**：
```go
type Device struct {
    ID        uint
    IP        string
    MAC       string
    Hostname  string
    Vendor    string
    IsOnline  bool
    FirstSeen time.Time
    LastSeen  time.Time
}
```

**新增字段**：
```go
type Device struct {
    // ... 原有字段
    Notes       string  `gorm:"" json:"notes"`         // 用户备注
    IsFavorite  bool    `gorm:"default:false" json:"is_favorite"` // 是否收藏
    LastLatency *int    `gorm:"" json:"last_latency"`  // 最后延迟
    AvgLatency  *int    `gorm:"" json:"avg_latency"`   // 平均延迟
}
```

**SQL**：
```sql
ALTER TABLE devices ADD COLUMN notes TEXT;
ALTER TABLE devices ADD COLUMN is_favorite BOOLEAN DEFAULT FALSE;
ALTER TABLE devices ADD COLUMN last_latency INTEGER;
ALTER TABLE devices ADD COLUMN avg_latency INTEGER;

-- 索引
CREATE INDEX idx_devices_favorite ON devices(is_favorite);
```

---

#### 2.2.2 settings 表增强

**原字段**：
```go
type Settings struct {
    AutoScan     bool
    ScanInterval int
    IPRange      string
    PingTimeout  int
    Workers      int
}
```

**新增字段**：
```go
type Settings struct {
    // ... 原有字段
    EnableAutoScan    bool   `gorm:"default:false" json:"enable_auto_scan"`
    AutoScanCron      string `gorm:"" json:"auto_scan_cron"`  // Cron 表达式
    RetentionDays     int    `gorm:"default:30" json:"retention_days"`  // 数据保留天数
    NotifyOffline     bool   `gorm:"default:false" json:"notify_offline"`  // 离线通知
}
```

---

### 2.3 数据库 ER 图

```
┌─────────────────┐       ┌──────────────────────┐
│     users       │       │   auto_scan_schedules│
├─────────────────┤       ├──────────────────────┤
│ id (PK)         │       │ id (PK)              │
│ username        │       │ name                 │
│ password_hash   │       │ is_active            │
│ email           │       │ ip_range             │
│ role            │       │ cron_expression      │
│ is_active       │       │ interval_seconds     │
│ last_login_at   │       │ last_run_at          │
│ created_at      │       │ next_run_at          │
│ updated_at      │       │ created_at           │
└─────────────────┘       │ updated_at           │
                          └──────────────────────┘
┌─────────────────┐
│ scan_histories  │
├─────────────────┤
│ id (PK)         │
│ started_at      │
│ completed_at    │
│ status          │
│ ip_range        │
│ total_ips       │
│ scanned_ips     │
│ found_devices   │
│ progress        │
│ triggered_by    │
│ created_at      │
└─────────────────┘
                          ┌──────────────────────┐
                          │   ping_results       │
                          ├──────────────────────┤
                          │ id (PK)              │
                          │ device_id (FK)       │──────┐
                          │ ip                   │      │
                          │ success              │      │
                          │ latency_ms           │      │
                          │ error_message        │      │
                          │ scanned_at           │      │
                          │ created_at           │      │
                          └──────────────────────┘      │
                                                        │
┌─────────────────┐       ┌──────────────────────┐      │
│    settings     │       │      devices         │      │
├─────────────────┤       ├──────────────────────┤      │
│ id (PK)         │       │ id (PK)              │◄─────┘
│ auto_scan       │       │ ip                   │
│ scan_interval   │       │ mac                  │
│ ip_range        │       │ hostname             │
│ ping_timeout    │       │ vendor               │
│ workers         │       │ is_online            │
│ enable_auto_scan│       │ first_seen           │
│ auto_scan_cron  │       │ last_seen            │
│ retention_days  │       │ notes                │
│ notify_offline  │       │ is_favorite          │
│ created_at      │       │ last_latency          │
│ updated_at      │       │ avg_latency          │
└─────────────────┘       │ created_at           │
                          │ updated_at           │
                          └──────────────────────┘
```

---

## 三、模块文档更新计划

### 3.1 模块 A（数据层）更新内容

**文件**: `doc/module-a-data-layer.md`

**更新内容**：
1. 新增 User 模型定义
2. 新增 PingResult 模型定义
3. 新增 ScanHistory 模型定义
4. 新增 AutoScanSchedule 模型定义
5. 修改 Device 模型（添加备注、收藏、延迟字段）
6. 修改 Settings 模型（添加自动扫描配置）
7. 更新 Repository 接口（添加新用户、Ping 结果等接口）

---

### 3.2 模块 B（扫描层）更新内容

**文件**: `doc/module-b-scanner.md`

**更新内容**：
1. 更新 Scanner 接口（添加进度回调）
2. 更新 Ping 实现（记录延迟、支持进度通知）
3. 新增扫描进度跟踪器

---

### 3.3 模块 C（业务层）更新内容

**文件**: `doc/module-c-service.md`

**更新内容**：
1. 新增 AuthService（用户认证服务）
2. 新增 ScanScheduler（自动扫描调度器）
3. 更新 ScanService（添加进度管理、历史记录）
4. 新增 ExportService（导出服务）

---

### 3.4 模块 D（API 层）更新内容

**文件**: `doc/module-d-api.md`

**更新内容**：
1. 新增 AuthHandler（登录、登出、当前用户）
2. 更新 DeviceHandler（添加导出接口）
3. 新增中间件：JWT 认证中间件
4. 更新错误处理（添加 401 未授权）

---

### 3.5 模块 E（前端基础）更新内容

**文件**: `doc/module-e-frontend-base.md`

**更新内容**：
1. 新增类型定义：User、LoginRequest、ScanProgress 等
2. 新增 shadcn/ui 组件：Progress、Toast、SearchInput
3. 新增工具函数：密码哈希、Token 管理

---

### 3.6 模块 F（前端功能）更新内容

**文件**: `doc/module-f-frontend-features.md`

**更新内容**：
1. **新增组件**：
   - F4.5: LoginPage（登录页面）
   - F4.6: SearchBar（搜索框）
   - F4.7: FilterDropdown（筛选下拉框）
   - F4.8: DeviceDetailDialog（设备详情弹窗）
   - F4.9: ScanProgressBar（扫描进度条）
   - F4.10: ToastContainer（Toast 容器）

2. **更新组件**：
   - Header: 添加"开始扫描"按钮、用户菜单
   - StatsCard: 添加进度条显示
   - DeviceCard/DeviceTable: 添加点击查看详情
   - SettingsPanel: 添加自动扫描配置、保存反馈

3. **新增 Hooks**：
   - useAuth: 认证管理
   - useScanProgress: 扫描进度管理
   - useToast: Toast 提示
   - useDeviceFilter: 设备筛选

4. **更新 Hooks**：
   - useDevices: 添加搜索、筛选参数

5. **更新 API 客户端**：
   - authAPI: 登录、登出、获取当前用户
   - 添加 Token 自动注入

---

## 四、API 设计补充

### 4.1 认证相关 API

```
POST   /api/auth/login          # 登录
       Body: { "username": "admin", "password": "password" }
       Response: { "token": "xxx", "user": {...} }

POST   /api/auth/logout         # 登出
       Headers: { "Authorization": "Bearer xxx" }
       Response: { "success": true }

GET    /api/auth/me             # 获取当前用户
       Headers: { "Authorization": "Bearer xxx" }
       Response: { "user": {...} }
```

### 4.2 扫描相关 API 增强

```
POST   /api/scan/start          # 开始扫描（已存在）
       Response: { "success": true, "taskId": "xxx" }

GET    /api/scan/status         # 获取扫描状态（已存在）
       Response: {
         "running": true,
         "progress": 0.65,
         "found": 12,
         "total": 254,
         "current": "192.168.1.128",
         "startedAt": "2024-01-15T10:30:00Z"
       }

POST   /api/scan/stop           # 停止扫描（已存在）

GET    /api/scan/history        # 获取扫描历史
       Query: ?page=1&size=20
       Response: { "histories": [...], "total": 100 }
```

### 4.3 设备相关 API 增强

```
GET    /api/devices             # 获取设备列表（已存在）
       Query: ?page=1&size=20&online=true&search=apple
       Response: { "devices": [...], "total": 100 }

GET    /api/devices/:id         # 获取设备详情（已存在）

GET    /api/devices/export      # 导出设备列表（新增）
       Query: ?format=csv&online=true
       Response: CSV 文件

PUT    /api/devices/:id         # 更新设备（新增）
       Body: { "notes": "客厅路由器", "is_favorite": true }

DELETE /api/devices/:id         # 删除设备（新增）
```

### 4.4 自动扫描配置 API

```
GET    /api/schedules           # 获取自动扫描计划
       Response: { "schedules": [...] }

POST   /api/schedules           # 创建自动扫描计划
       Body: {
         "name": "每 30 分钟扫描",
         "ip_range": "192.168.1.0/24",
         "interval_seconds": 1800
       }

PUT    /api/schedules/:id       # 更新自动扫描计划

DELETE /api/schedules/:id       # 删除自动扫描计划

POST   /api/schedules/:id/toggle # 启用/禁用计划
```

---

## 五、前端页面流程

### 5.1 登录流程

```
┌─────────────┐
│  访问首页    │
└──────┬──────┘
       │
       ▼
┌─────────────┐
│ 检查 Token  │
└──────┬──────┘
       │
   ┌───┴───┐
   │       │
 有效     无效
   │       │
   │       ▼
   │  ┌─────────────┐
   │  │  登录页面   │
   │  └──────┬──────┘
   │         │
   │         ▼
   │  ┌─────────────┐
   │  │ 输入账号密码 │
   │  └──────┬──────┘
   │         │
   │         ▼
   │  ┌─────────────┐
   │  │  调用登录 API│
   │  └──────┬──────┘
   │         │
   │    ┌────┴────┐
   │    │         │
   │  成功      失败
   │    │         │
   │    │         ▼
   │    │    显示错误
   │    │
   │    ▼
   │  保存 Token
   │    │
   │    ▼
   │  跳转到首页
   │
   ▼
┌─────────────┐
│  主页面     │
└─────────────┘
```

### 5.2 扫描流程

```
┌─────────────┐
│ 点击开始扫描 │
└──────┬──────┘
       │
       ▼
┌─────────────┐
│ 调用扫描 API │
└──────┬──────┘
       │
       ▼
┌─────────────┐
│ 显示进度条  │
│ 实时更新进度 │
└──────┬──────┘
       │
       ▼
┌─────────────┐
│ 扫描完成    │
│ 显示 Toast  │
└──────┬──────┘
       │
       ▼
┌─────────────┐
│ 刷新设备列表 │
└─────────────┘
```

---

## 六、安全设计

### 6.1 认证机制

**方案**：JWT Token

**实现**：
```typescript
// 登录成功后保存 Token
localStorage.setItem('token', response.token)

// API 请求自动注入 Token
axios.interceptors.request.use(config => {
  const token = localStorage.getItem('token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

// Token 过期处理
axios.interceptors.response.use(
  response => response,
  error => {
    if (error.response?.status === 401) {
      localStorage.removeItem('token')
      window.location.href = '/login'
    }
    return Promise.reject(error)
  }
)
```

### 6.2 密码安全

**要求**：
- 密码使用 bcrypt 加密存储
- 密码长度 >= 8 位
- 支持密码强度验证

**Go 实现**：
```go
import "golang.org/x/crypto/bcrypt"

// 加密密码
hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

// 验证密码
err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
```

---

## 七、实施步骤

### Phase 1: 数据库与认证（优先级 P0）

1. 创建数据库表（users, ping_results, scan_histories, auto_scan_schedules）
2. 实现 User Repository
3. 实现 AuthService
4. 实现 AuthHandler
5. 实现登录页面
6. 实现 JWT 中间件

**验收**：用户可以登录系统

---

### Phase 2: 扫描功能增强（优先级 P0）

1. 更新 Scanner 接口（添加进度回调）
2. 实现扫描进度管理
3. 更新 ScanStatus API
4. 实现扫描进度条组件
5. 实现手动扫描按钮

**验收**：用户可以手动触发扫描，看到实时进度

---

### Phase 3: 设备功能增强（优先级 P1）

1. 更新 Device 模型（添加备注、收藏字段）
2. 实现设备搜索功能
3. 实现设备筛选功能
4. 实现设备详情弹窗
5. 实现设备更新 API

**验收**：用户可以搜索、筛选、查看详情

---

### Phase 4: 自动扫描（优先级 P0）

1. 实现 AutoScanSchedule 模型
2. 实现定时任务调度器
3. 实现自动扫描配置 API
4. 实现自动扫描配置页面

**验收**：用户可以配置定时自动扫描

---

### Phase 5: 导出与提示（优先级 P2）

1. 实现导出服务
2. 实现导出 API
3. 实现导出按钮
4. 实现 Toast 提示系统
5. 实现设置保存反馈

**验收**：用户可以导出 CSV，看到操作反馈

---

## 八、验收标准

### 功能验收

| 功能 | 验收标准 |
|------|----------|
| 登录 | 未登录无法访问主页，登录后正常访问 |
| 手动扫描 | 点击按钮触发扫描，显示进度条 |
| 进度显示 | 实时更新进度百分比和当前 IP |
| 设备详情 | 点击设备查看完整信息 |
| 搜索 | 输入关键词快速过滤设备 |
| 筛选 | 按在线状态筛选设备 |
| 导出 | 导出 CSV 文件，包含所有字段 |
| 错误提示 | 操作失败显示友好错误 |
| 自动扫描 | 配置后按时自动执行扫描 |

### 性能验收

| 指标 | 要求 |
|------|------|
| 登录响应时间 | < 500ms |
| 设备列表加载 | < 1s |
| 扫描 254 个 IP | < 30 秒（50 并发） |
| 进度更新延迟 | < 1s |
| 导出 1000 条记录 | < 3s |

---

## 九、风险评估

| 风险 | 影响 | 应对措施 |
|------|------|----------|
| JWT Token 泄露 | 高 | HTTPS、Token 过期时间、刷新机制 |
| 扫描性能问题 | 中 | 并发控制、进度分批更新 |
| 数据库锁表 | 中 | 事务优化、批量操作 |
| 前端状态管理复杂 | 低 | 使用 TanStack Query 简化 |

---

## 十、文档更新清单

需要更新的文档：

1. ✅ `doc/module-a-data-layer.md` - 添加新模型
2. ✅ `doc/module-b-scanner.md` - 添加进度回调
3. ✅ `doc/module-c-service.md` - 添加认证、调度服务
4. ✅ `doc/module-d-api.md` - 添加认证 API
5. ✅ `doc/module-e-frontend-base.md` - 添加新组件类型
6. ✅ `doc/module-f-frontend-features.md` - 添加新功能组件

---

## 十一、下一步

文档更新完成后：
1. 创建 TODO 任务清单
2. 按 Phase 顺序开始实施
3. 每个 Phase 完成后进行验收
