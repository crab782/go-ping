# WiFi 设备检测工具 - 架构设计文档

## 项目概述

一个 WiFi 上网设备检测工具，用于扫描局域网内的在线设备，获取 IP、MAC 地址、设备厂商等信息，并提供历史记录查询功能。

---

## 技术栈

### 后端

| 组件 | 技术选型 | 说明 |
|------|----------|------|
| Web 框架 | Gin | 高性能 HTTP 框架，API 友好 |
| ORM | GORM | SQLite 操作，自动迁移 |
| 数据库 | SQLite | 轻量嵌入式数据库 |
| Ping | go-ping/ping | ICMP/UDP Ping，无需管理员权限 |
| ARP | mdlayher/arp | 纯 Go ARP 协议实现 |
| 网络包 | google/gopacket | 网络包处理 |
| 配置管理 | spf13/viper | 配置文件解析 |

### 前端

| 组件 | 技术选型 | 说明 |
|------|----------|------|
| 框架 | React 18 | 声明式 UI |
| 构建工具 | Vite | 快速开发构建 |
| 语言 | TypeScript | 类型安全 |
| UI 组件 | shadcn/ui | 基于 Radix UI 的组件库 |
| 样式 | Tailwind CSS | 原子化 CSS |
| 状态管理 | TanStack Query | 服务端状态管理 |
| HTTP | Axios | HTTP 客户端 |

---

## 架构分层

### 整体架构

```
┌─────────────────────────────────────────────────────────────────┐
│                     Frontend (React + Vite)                     │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐        │
│  │ Device   │  │ Stats    │  │ Settings │  │ History  │        │
│  │ List     │  │ Card     │  │ Panel    │  │ View     │        │
│  └──────────┘  └──────────┘  └──────────┘  └──────────┘        │
└─────────────────────────────┬───────────────────────────────────┘
                              │ HTTP/REST
                    ┌─────────▼─────────┐
                    │   Gin Router      │
                    └─────────┬─────────┘
                              │
┌─────────────────────────────┼───────────────────────────────────┐
│                        Backend (Go)                              │
│                                                                  │
│  ┌─────────────────────────────────────────────────────────────┐│
│  │                    Handler Layer (API)                       ││
│  │  - HTTP 请求处理                                             ││
│  │  - 参数验证、响应格式化                                       ││
│  └─────────────────────────────┬───────────────────────────────┘│
│                                │                                 │
│  ┌─────────────────────────────▼───────────────────────────────┐│
│  │                    Service Layer                             ││
│  │  - DeviceService: 设备管理业务逻辑                           ││
│  │  - ScanService: 扫描调度、并发控制                           ││
│  │  - SettingsService: 配置管理                                 ││
│  └─────────────────────────────┬───────────────────────────────┘│
│                                │                                 │
│  ┌─────────────────────────────▼───────────────────────────────┐│
│  │                    Scanner Layer                             ││
│  │  - PingScanner: ICMP/UDP Ping 检测                          ││
│  │  - ARPScanner: ARP 表查询获取 MAC                           ││
│  │  - OUILookup: MAC 地址厂商查询                               ││
│  └─────────────────────────────┬───────────────────────────────┘│
│                                │                                 │
│  ┌─────────────────────────────▼───────────────────────────────┐│
│  │                    Repository Layer                          ││
│  │  - DeviceRepository: 设备数据 CRUD                          ││
│  │  - SettingsRepository: 配置数据 CRUD                        ││
│  └─────────────────────────────┬───────────────────────────────┘│
│                                │                                 │
│                    ┌───────────▼───────────┐                    │
│                    │       SQLite         │                    │
│                    └─────────────────────┘                    │
└──────────────────────────────────────────────────────────────────┘
```

### 分层职责

| 层级 | 职责 | 依赖方向 |
|------|------|----------|
| Handler | 处理 HTTP 请求，调用 Service | → Service |
| Service | 业务逻辑，协调 Scanner 和 Repository | → Scanner, Repository |
| Scanner | 网络探测实现（Ping、ARP） | 无外部依赖 |
| Repository | 数据持久化操作 | → Database |

---

## 目录结构

```
ping/
├── cmd/
│   └── main.go                    # 应用入口
│
├── internal/
│   ├── config/
│   │   └── config.go              # 配置管理
│   │
│   ├── models/
│   │   ├── device.go              # 设备模型
│   │   └── settings.go            # 设置模型
│   │
│   ├── repository/
│   │   ├── repository.go          # 接口定义
│   │   ├── device.go              # 设备数据访问
│   │   └── settings.go            # 设置数据访问
│   │
│   ├── scanner/
│   │   ├── scanner.go             # 扫描器接口
│   │   ├── ping.go                # Ping 实现
│   │   ├── arp.go                 # ARP 实现
│   │   └── oui.go                 # MAC 厂商查询
│   │
│   ├── service/
│   │   ├── device.go              # 设备服务
│   │   ├── scan.go                # 扫描服务
│   │   └── settings.go            # 设置服务
│   │
│   ├── api/
│   │   ├── router.go              # 路由定义
│   │   ├── middleware/
│   │   │   └── cors.go            # CORS 中间件
│   │   └── handler/
│   │       ├── device.go          # 设备 API
│   │       ├── scan.go            # 扫描 API
│   │       └── settings.go        # 设置 API
│   │
│   └── database/
│       └── sqlite.go              # 数据库初始化
│
├── pkg/
│   └── netutil/
│       └── interface.go           # 网络接口工具
│
├── data/
│   ├── oui.txt                    # MAC 厂商数据库
│   └── app.db                     # SQLite 数据库
│
├── web/                           # React 前端
│   ├── src/
│   │   ├── components/
│   │   │   ├── ui/               # shadcn/ui 组件
│   │   │   ├── layout/
│   │   │   │   ├── Header.tsx
│   │   │   │   └── Layout.tsx
│   │   │   ├── DeviceCard.tsx
│   │   │   ├── DeviceTable.tsx
│   │   │   ├── StatsCard.tsx
│   │   │   └── SettingsPanel.tsx
│   │   ├── hooks/
│   │   │   ├── useDevices.ts
│   │   │   └── useAutoRefresh.ts
│   │   ├── api/
│   │   │   └── client.ts
│   │   ├── types/
│   │   │   └── index.ts
│   │   ├── lib/
│   │   │   └── utils.ts
│   │   ├── App.tsx
│   │   ├── main.tsx
│   │   └── index.css
│   ├── components.json           # shadcn/ui 配置
│   ├── package.json
│   ├── vite.config.ts
│   ├── tailwind.config.js
│   └── tsconfig.json
│
├── go.mod
├── go.sum
└── Makefile
```

---

## 数据模型

### Device（设备）

```go
type Device struct {
    ID        uint      `gorm:"primaryKey" json:"id"`
    IP        string    `gorm:"index" json:"ip"`
    MAC       string    `gorm:"index" json:"mac"`
    Hostname  string    `json:"hostname"`
    Vendor    string    `json:"vendor"`
    IsOnline  bool      `gorm:"index" json:"is_online"`
    FirstSeen time.Time `json:"first_seen"`
    LastSeen  time.Time `json:"last_seen"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}
```

### Settings（设置）

```go
type Settings struct {
    ID           uint   `gorm:"primaryKey" json:"id"`
    AutoScan     bool   `json:"auto_scan"`
    ScanInterval int    `json:"scan_interval"` // 秒
    IPRange      string `json:"ip_range"`      // "192.168.1.0/24"
    PingTimeout  int    `json:"ping_timeout"`  // 毫秒
    Workers      int    `json:"workers"`       // 并发数
}
```

---

## API 设计

### 设备相关

```
GET    /api/devices              # 获取设备列表
       Query: ?online=true&page=1&size=20

GET    /api/devices/:id          # 获取设备详情

GET    /api/devices/history      # 获取历史记录
       Query: ?limit=100
```

### 扫描相关

```
POST   /api/scan/start           # 开始扫描
       Body: {
         "ipRange": "192.168.1.0/24",
         "timeout": 1000,
         "workers": 50
       }

GET    /api/scan/status          # 获取扫描状态
       Response: {
         "running": true,
         "progress": 0.65,
         "found": 12,
         "total": 254,
         "current": "192.168.1.128"
       }

POST   /api/scan/stop            # 停止扫描
```

### 设置相关

```
GET    /api/settings             # 获取设置

PUT    /api/settings             # 更新设置
       Body: {
         "autoScan": true,
         "scanInterval": 30,
         "ipRange": "192.168.1.0/24"
       }
```

---

## 核心接口定义

### Scanner 接口

```go
type Scanner interface {
    Ping(ctx context.Context, ip string, timeout time.Duration) (bool, time.Duration, error)
    PingBatch(ctx context.Context, ips []string, workers int) map[string]bool
    GetMAC(ip string) (string, error)
    GetLocalNetwork() (string, error)
}
```

### Repository 接口

```go
type DeviceRepository interface {
    Create(device *models.Device) error
    Update(device *models.Device) error
    GetByID(id uint) (*models.Device, error)
    GetByIP(ip string) (*models.Device, error)
    GetByMAC(mac string) (*models.Device, error)
    List(filter DeviceFilter) ([]models.Device, int64, error)
    ListHistory(limit int) ([]models.Device, error)
    UpdateOnlineStatus(ip string, online bool) error
}
```

---

## 前端页面设计

### 响应式布局

```
移动端 (< 640px):
┌─────────────────────────────┐
│ Header: 标题 + 刷新 + 设置  │
├─────────────────────────────┤
│ Stats: 在线数 / 历史数      │
├─────────────────────────────┤
│ DeviceCard (卡片列表)       │
│ - IP / MAC / 厂商 / 状态    │
└─────────────────────────────┘

桌面端 (≥ 1024px):
┌─────────────────────────────────────────────┐
│ Header: 标题 + 刷新 + 设置 + 导出           │
├──────────────┬──────────────────────────────┤
│ Stats Panel  │ DeviceTable (表格)           │
│ - 在线数     │ - IP / MAC / 厂商 / 主机名   │
│ - 历史数     │ - 状态 / 首次发现 / 最近在线 │
│ - 扫描状态   │                              │
└──────────────┴──────────────────────────────┘
```

### 组件结构

| 组件 | 功能 | 响应式 |
|------|------|--------|
| Header | 导航、刷新按钮、设置入口 | 全平台 |
| StatsCard | 统计数据展示 | 全平台 |
| DeviceCard | 设备信息卡片 | 移动端 |
| DeviceTable | 设备信息表格 | 桌面端 |
| SettingsPanel | 设置面板（弹窗） | 全平台 |

---

## 关键技术决策

### 1. Ping 模式选择

| 模式 | 权限 | 准确性 | 选择 |
|------|------|--------|------|
| UDP Ping | 无需管理员 | 较好 | ✅ 默认 |
| ICMP Ping | 需要管理员 | 最好 | 可选 |

### 2. MAC 厂商查询

使用本地 OUI 数据库（约 3MB），离线查询，无网络依赖。

### 3. 自动刷新

前端使用 `setInterval` 轮询 `/api/devices`，默认 30 秒间隔。

### 4. 跨平台支持

- Windows: 使用 go-ping UDP 模式 + mdlayher/arp
- Linux: 同上（预留接口）
- macOS: 同上（预留接口）

---

## Go 依赖清单

```go
module ping

go 1.21

require (
    github.com/gin-gonic/gin v1.9.1
    gorm.io/gorm v1.25.5
    gorm.io/driver/sqlite v1.4.4
    github.com/go-ping/ping v1.1.0
    github.com/mdlayher/arp v1.0.0
    github.com/google/gopacket v1.1.34
    github.com/spf13/viper v1.18.2
)
```

---

## 前端依赖清单

```json
{
  "dependencies": {
    "react": "^18.2.0",
    "react-dom": "^18.2.0",
    "@tanstack/react-query": "^5.0.0",
    "axios": "^1.6.0",
    "lucide-react": "^0.300.0",
    "class-variance-authority": "^0.7.0",
    "clsx": "^2.0.0",
    "tailwind-merge": "^2.0.0",
    "@radix-ui/react-dialog": "^1.0.0",
    "@radix-ui/react-slot": "^1.0.0"
  },
  "devDependencies": {
    "typescript": "^5.3.0",
    "vite": "^5.0.0",
    "@types/react": "^18.2.0",
    "tailwindcss": "^3.4.0",
    "autoprefixer": "^10.4.0",
    "postcss": "^8.4.0"
  }
}
```

---

## 实现步骤

### Phase 1: 后端基础

1. 初始化 Go 项目，配置依赖
2. 实现配置管理（viper）
3. 实现数据库初始化（GORM + SQLite）
4. 实现数据模型定义

### Phase 2: Scanner 层

5. 实现 PingScanner（go-ping）
6. 实现 ARPScanner（mdlayher/arp）
7. 实现 OUILookup（本地数据库）
8. 实现网段自动检测

### Phase 3: Service + Repository

9. 实现 Repository 层
10. 实现 Service 层
11. 实现扫描调度（并发控制）

### Phase 4: API 层

12. 实现 Handler 层
13. 实现路由配置
14. 实现 CORS 中间件

### Phase 5: 前端

15. 初始化 React + Vite 项目
16. 配置 Tailwind CSS + shadcn/ui
17. 实现页面布局
18. 实现设备列表组件
19. 实现自动刷新逻辑
20. 实现设置面板

### Phase 6: 集成测试

21. 前后端联调
22. 功能测试
23. 构建部署脚本

---

## 扩展计划（未来）

| 功能 | 优先级 | 说明 |
|------|--------|------|
| Nmap 支持 | P2 | 可选扩展，需用户安装 nmap |
| Linux 跨平台 | P2 | 预留接口，后续实现 |
| 端口扫描 | P3 | 需要 nmap 或其他库 |
| 设备分组 | P3 | 设备分类管理 |
| 导出功能 | P3 | 导出 CSV/JSON |
| WebSocket | P3 | 实时推送替代轮询 |
