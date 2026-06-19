# WiFi 设备检测工具 - AI Agent 开发指南

## 📁 文档位置

**完整开发文档位于**: `d:\go\ping\doc`

### 核心文档列表

| 文档 | 路径 | 用途 |
|------|------|------|
| **文档索引** | [doc/README.md](file://d:\go\ping\doc\README.md) | 所有文档的导航入口 |
| **项目结构** | [doc/PROJECT_STRUCTURE.md](file://d:\go\ping\doc\PROJECT_STRUCTURE.md) | 完整目录结构和说明 |
| **架构设计** | `.trae/documents/wifi-device-scanner-architecture.md` | 整体架构和技术栈 |
| **功能补充** | `.trae/documents/feature-enhancement-plan.md` | 详细功能需求和数据库设计 |
| **认证方案** | [doc/AUTH_SCHEME.md](file://d:\go\ping\doc\AUTH_SCHEME.md) | Session + Cookie 认证说明 |
| **结构变更** | [doc/STRUCTURE_CHANGE.md](file://d:\go\ping\doc\STRUCTURE_CHANGE.md) | 项目结构重构说明 |

### 模块需求规格（6 个）

| 模块 | 文档 | 说明 |
|------|------|------|
| **A** | [doc/module-a-data-layer.md](file://d:\go\ping\doc\module-a-data-layer.md) | 数据层：数据模型 + Repository |
| **B** | [doc/module-b-scanner.md](file://d:\go\ping\doc\module-b-scanner.md) | 扫描层：Ping + ARP + OUI |
| **C** | [doc/module-c-service.md](file://d:\go\ping\doc\module-c-service.md) | 业务层：Service 业务逻辑 |
| **D** | [doc/module-d-api.md](file://d:\go\ping\doc\module-d-api.md) | API 层：HTTP Handler |
| **E** | [doc/module-e-frontend-base.md](file://d:\go\ping\doc\module-e-frontend-base.md) | 前端基础：React + Vite |
| **F** | [doc/module-f-frontend-features.md](file://d:\go\ping\doc\module-f-frontend-features.md) | 前端功能：业务组件 + Hooks |

---

## 🏗️ 架构分层

### 整体架构

```
┌─────────────────────────────────────────────────────────┐
│                    Frontend (React)                     │
│              apps/web/src/                              │
└────────────────────┬────────────────────────────────────┘
                     │ HTTP/REST + Cookie
                     │
┌────────────────────▼────────────────────────────────────┐
│                    Backend (Go)                         │
│                                                         │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐    │
│  │   api/      │→ │   service/  │→ │ repository/ │    │
│  │  (Handler)  │  │  (Business) │  │   (Data)    │    │
│  └─────────────┘  └─────────────┘  └──────┬──────┘    │
│                                           │            │
│  ┌─────────────┐                          │            │
│  │  scanner/   │←←←←←←←←←←←←←←←←←←←←←←←←←←┘            │
│  │  (Network)  │                                       │
│  └─────────────┘                                       │
│                                                         │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐    │
│  │  models/    │  │ database/   │  │  config/    │    │
│  │  (Models)   │  │   (SQLite)  │  │  (Config)   │    │
│  └─────────────┘  └─────────────┘  └─────────────┘    │
└─────────────────────────────────────────────────────────┘
```

### 分层说明

| 层级 | 目录 | 职责 | 技术 |
|------|------|------|------|
| **表现层** | `apps/web/` | React 前端界面 | React + TypeScript |
| **API 层** | `api/` | HTTP 路由 + Handler | Gin |
| **业务层** | `service/` | 业务逻辑编排 | Go |
| **数据层** | `repository/` | 数据持久化 | GORM + SQLite |
| **扫描层** | `scanner/` | 网络探测 | go-ping + mdlayher/arp |
| **模型层** | `models/` | 数据模型定义 | Go Struct |

---

## 📦 功能模块

### 后端模块

#### 1. 数据模型（models/）

| 模型 | 文件 | 说明 |
|------|------|------|
| **Device** | `device.go` | 设备信息（IP、MAC、厂商等） |
| **User** | `user.go` | 用户认证（用户名、密码） |
| **Settings** | `settings.go` | 系统配置 |
| **PingResult** | `ping_result.go` | Ping 结果记录 |
| **ScanHistory** | `scan_history.go` | 扫描历史 |
| **AutoScanSchedule** | `auto_scan_schedule.go` | 自动扫描计划 |

#### 2. 数据访问（repository/）

| Repository | 文件 | 功能 |
|------------|------|------|
| **DeviceRepository** | `device.go` | 设备 CRUD、搜索、筛选 |
| **UserRepository** | `user.go` | 用户认证 |
| **SettingsRepository** | `settings.go` | 配置管理 |
| **PingResultRepository** | `ping_result.go` | Ping 结果记录 |
| **ScanHistoryRepository** | `scan_history.go` | 扫描历史 |
| **AutoScanScheduleRepository** | `auto_scan_schedule.go` | 自动扫描计划 |

#### 3. 网络扫描（scanner/）

| 扫描器 | 文件 | 功能 |
|--------|------|------|
| **PingScanner** | `ping.go` | ICMP/UDP Ping |
| **ARPScanner** | `arp.go` | ARP 获取 MAC |
| **OUILookup** | `oui.go` | MAC 厂商查询 |
| **ProgressTracker** | `progress.go` | 扫描进度跟踪 |

#### 4. 业务逻辑（service/）

| Service | 文件 | 功能 |
|---------|------|------|
| **DeviceService** | `device.go` | 设备管理 |
| **ScanService** | `scan.go` | 扫描调度 |
| **AuthService** | `auth.go` | 用户认证（Session） |
| **ScheduleService** | `schedule.go` | 定时扫描 |
| **ExportService** | `export.go` | CSV 导出 |

#### 5. HTTP API（api/）

| Handler | 文件 | API 端点 |
|---------|------|----------|
| **DeviceHandler** | `device.go` | `/api/devices` |
| **AuthHandler** | `auth.go` | `/api/auth/*` |
| **ScanHandler** | `scan.go` | `/api/scan/*` |
| **ScheduleHandler** | `schedule.go` | `/api/schedules/*` |

| 中间件 | 文件 | 功能 |
|--------|------|------|
| **SessionMiddleware** | `session.go` | Session 验证 |
| **CORSMiddleware** | `cors.go` | CORS 处理 |

---

### 前端模块

#### 1. 组件（apps/web/src/components/）

| 组件 | 文件 | 功能 |
|------|------|------|
| **LoginPage** | `LoginPage.tsx` | 用户登录 |
| **Header** | `Header.tsx` | 顶部导航 |
| **DeviceCard** | `DeviceCard.tsx` | 设备卡片（移动端） |
| **DeviceTable** | `DeviceTable.tsx` | 设备表格（桌面端） |
| **StatsCard** | `StatsCard.tsx` | 统计卡片 |
| **SettingsPanel** | `SettingsPanel.tsx` | 设置面板 |
| **SearchBar** | `SearchBar.tsx` | 搜索框 |
| **FilterDropdown** | `FilterDropdown.tsx` | 筛选下拉框 |
| **DeviceDetailDialog** | `DeviceDetailDialog.tsx` | 设备详情弹窗 |
| **ScanProgressBar** | `ScanProgressBar.tsx` | 扫描进度条 |

#### 2. Hooks（apps/web/src/hooks/）

| Hook | 文件 | 功能 |
|------|------|------|
| **useAuth** | `useAuth.ts` | 认证管理 |
| **useDevices** | `useDevices.ts` | 设备数据 |
| **useScanProgress** | `useScanProgress.ts` | 扫描进度 |
| **useDeviceFilter** | `useDeviceFilter.ts` | 设备筛选 |
| **useToast** | `useToast.ts` | Toast 提示 |

#### 3. API 客户端（apps/web/src/api/）

| 模块 | 文件 | 功能 |
|------|------|------|
| **client.ts** | `client.ts` | Axios 实例配置 |
| **auth.ts** | `auth.ts` | 认证 API |
| **device.ts** | `device.ts` | 设备 API |
| **scan.ts** | `scan.ts` | 扫描 API |

#### 4. 类型定义（apps/web/src/types/）

| 类型 | 文件 | 说明 |
|------|------|------|
| **Device** | `index.ts` | 设备信息 |
| **User** | `index.ts` | 用户信息 |
| **Settings** | `index.ts` | 系统配置 |
| **ScanProgress** | `index.ts` | 扫描进度 |

---

## 📂 项目目录

### 完整目录结构

```
ping/
│
├── cmd/                           # Go 程序入口
│   └── main.go                    # 应用启动
│
├── apps/                          # ⭐ 前端应用集合
│   └── web/                       # Web 前端（React）
│       ├── public/                # 静态资源
│       ├── src/                   # 源码
│       │   ├── components/        # UI 组件
│       │   │   ├── ui/            # shadcn/ui 组件
│       │   │   ├── layout/        # 布局组件
│       │   │   ├── DeviceCard.tsx
│       │   │   ├── DeviceTable.tsx
│       │   │   ├── StatsCard.tsx
│       │   │   ├── SettingsPanel.tsx
│       │   │   ├── LoginPage.tsx
│       │   │   └── ...
│       │   ├── hooks/             # React Hooks
│       │   │   ├── useAuth.ts
│       │   │   ├── useDevices.ts
│       │   │   └── ...
│       │   ├── api/               # API 客户端
│       │   │   ├── client.ts
│       │   │   ├── auth.ts
│       │   │   └── ...
│       │   ├── types/             # TypeScript 类型
│       │   │   └── index.ts
│       │   ├── lib/               # 工具函数
│       │   │   └── utils.ts
│       │   ├── App.tsx            # 主应用
│       │   ├── main.tsx           # 入口
│       │   └── index.css          # 样式
│       ├── package.json           # 依赖配置
│       ├── vite.config.ts         # Vite 配置
│       ├── tailwind.config.js     # Tailwind 配置
│       ├── tsconfig.json          # TypeScript 配置
│       └── components.json        # shadcn/ui 配置
│
├── models/                        # 数据模型
│   ├── device.go
│   ├── user.go
│   ├── settings.go
│   ├── ping_result.go
│   ├── scan_history.go
│   └── auto_scan_schedule.go
│
├── repository/                    # 数据访问层
│   ├── repository.go              # 接口定义
│   ├── device.go
│   ├── user.go
│   ├── settings.go
│   ├── ping_result.go
│   ├── scan_history.go
│   └── auto_scan_schedule.go
│
├── scanner/                       # 网络扫描器
│   ├── scanner.go                 # Scanner 接口
│   ├── ping.go                    # Ping 实现
│   ├── arp.go                     # ARP 实现
│   ├── oui.go                     # OUI 查询
│   └── progress.go                # 进度跟踪
│
├── service/                       # 业务逻辑层
│   ├── device.go                  # 设备服务
│   ├── scan.go                    # 扫描服务
│   ├── auth.go                    # 认证服务
│   ├── schedule.go                # 定时调度
│   └── export.go                  # 导出服务
│
├── api/                           # HTTP API 层
│   ├── router.go                  # 路由配置
│   ├── middleware/                # 中间件
│   │   ├── session.go             # Session 中间件
│   │   └── cors.go                # CORS 中间件
│   └── handler/                   # API 处理器
│       ├── device.go
│       ├── auth.go
│       ├── scan.go
│       └── schedule.go
│
├── database/                      # 数据库
│   └── sqlite.go                  # SQLite 初始化
│
├── config/                        # 配置管理
│   └── config.go                  # 配置文件加载
│
├── pkg/                           # 公共工具包（可选）
│   └── netutil/
│       └── interface.go           # 网络接口工具
│
├── data/                          # 数据文件
│   ├── oui.txt                    # MAC 厂商数据库
│   └── app.db                     # SQLite 数据库
│
├── doc/                           # 开发文档
│   ├── README.md                  # 文档索引
│   ├── PROJECT_STRUCTURE.md       # 项目结构
│   ├── AUTH_SCHEME.md             # 认证方案
│   ├── STRUCTURE_CHANGE.md        # 结构变更
│   ├── module-a-data-layer.md     # 模块 A 需求
│   ├── module-b-scanner.md        # 模块 B 需求
│   ├── module-c-service.md        # 模块 C 需求
│   ├── module-d-api.md            # 模块 D 需求
│   ├── module-e-frontend-base.md  # 模块 E 需求
│   └── module-f-frontend-features.md # 模块 F 需求
│
├── go.mod                         # Go 模块定义
├── go.sum                         # Go 依赖校验
├── Makefile                       # 构建脚本
├── config.yaml                    # 配置文件（可选）
└── README.md                      # 项目说明
```

---

## 🔧 技术栈

### 后端技术

| 组件 | 技术 | 版本 | 用途 |
|------|------|------|------|
| **Web 框架** | Gin | v1.9.1 | HTTP API |
| **ORM** | GORM | v1.25.5 | 数据库操作 |
| **数据库** | SQLite | - | 数据存储 |
| **Ping** | go-ping/ping | v1.1.0 | ICMP/UDP Ping |
| **ARP** | mdlayher/arp | v1.0.0 | ARP 协议 |
| **UUID** | google/uuid | v1.5.0 | SessionID 生成 |

### 前端技术

| 组件 | 技术 | 版本 | 用途 |
|------|------|------|------|
| **框架** | React | 18.2.0 | UI 框架 |
| **语言** | TypeScript | 5.3.0 | 类型系统 |
| **构建工具** | Vite | 5.0.0 | 开发构建 |
| **UI 组件** | shadcn/ui | latest | 组件库 |
| **样式** | Tailwind CSS | 3.4.0 | CSS 框架 |
| **状态管理** | TanStack Query | 5.0.0 | 服务端状态 |
| **HTTP** | Axios | 1.6.0 | HTTP 客户端 |

---

## 🔐 认证方案

### Session + Cookie

**认证流程**：
1. 用户登录 → 服务端创建 Session
2. 服务端设置 HttpOnly Cookie
3. 浏览器自动携带 Cookie
4. 服务端验证 Session
5. 登出时删除 Session

**Cookie 配置**：
- `HttpOnly: true` - 防止 XSS
- `Path: /` - 所有路径可用
- `Max-Age: 86400` - 24 小时
- `SameSite: Lax` - 防止 CSRF

**Session 存储**：
- 位置：服务端内存（sync.Map）
- 过期时间：24 小时
- SessionID：UUID

---

## 📊 数据库设计

### 数据表（6 个）

| 表名 | 用途 | 主要字段 |
|------|------|----------|
| **devices** | 设备信息 | ip, mac, hostname, vendor, is_online, notes |
| **users** | 用户认证 | username, password_hash, role |
| **settings** | 系统配置 | auto_scan, scan_interval, ip_range |
| **ping_results** | Ping 结果 | device_id, success, latency_ms |
| **scan_histories** | 扫描历史 | started_at, progress, status |
| **auto_scan_schedules** | 自动扫描计划 | name, ip_range, cron_expression |

---

## 💻 终端环境

**终端类型**: PowerShell 7+ (pwsh)

**重要说明**:
- ⚠️ 所有命令必须使用 **PowerShell 语法**，避免使用 bash 语法
- ✅ 使用 `;` 分隔多条命令（而非 `&&`）
- ✅ 使用 `$env:VAR` 访问环境变量（而非 `$VAR`）
- ✅ 使用 `Select-Object`、`Where-Object` 等 PowerShell cmdlet
- ❌ 避免使用 `grep`、`sed`、`awk` 等 Unix 工具
- ❌ 避免使用 bash 特有的语法（如 `$(cmd)` 应改为 `` `cmd` `` 或 `@()`）

**示例对比**:

```powershell
# ✅ PowerShell
cd apps/web; npm install
$env:NODE_ENV = "development"
Get-ChildItem | Where-Object { $_.Extension -eq ".go" }

# ❌ Bash（避免使用）
cd apps/web && npm install
export NODE_ENV=development
ls | grep "\.go$"
```

---

## 🚀 开发指南

### 后端开发

```powershell
# 安装依赖
go mod download

# 运行后端
go run cmd/main.go

# 构建
go build -o bin/server cmd/main.go
```

### 前端开发

```powershell
# 进入前端目录
cd apps/web

# 安装依赖
npm install

# 启动开发服务器
npm run dev

# 构建
npm run build
```

### 项目启动

```powershell
# 方式 1：分别启动
# 终端 1
go run cmd/main.go

# 终端 2
cd apps/web; npm run dev

# 方式 2：使用 Makefile
make dev
```

---

## 📝 API 设计

### 认证相关

```
POST   /api/auth/login          # 登录
POST   /api/auth/logout         # 登出
GET    /api/auth/me             # 当前用户
```

### 设备相关

```
GET    /api/devices             # 设备列表
GET    /api/devices/:id         # 设备详情
PUT    /api/devices/:id         # 更新设备
DELETE /api/devices/:id         # 删除设备
GET    /api/devices/export      # 导出 CSV
```

### 扫描相关

```
POST   /api/scan/start          # 开始扫描
GET    /api/scan/status         # 扫描状态
POST   /api/scan/stop           # 停止扫描
GET    /api/scan/history        # 扫描历史
```

### 自动扫描相关

```
GET    /api/schedules           # 获取计划
POST   /api/schedules           # 创建计划
PUT    /api/schedules/:id       # 更新计划
DELETE /api/schedules/:id       # 删除计划
POST   /api/schedules/:id/toggle # 启用/禁用
```

---

## 🎯 核心功能

### 1. 用户认证
- 登录/登出
- Session 管理
- 权限控制

### 2. 设备扫描
- Ping 扫描
- ARP 获取 MAC
- OUI 厂商查询
- 实时进度显示

### 3. 设备管理
- 设备列表
- 搜索/筛选
- 设备详情
- 备注/收藏

### 4. 自动扫描
- 定时扫描
- Cron 表达式
- 自动保存结果

### 5. 数据导出
- CSV 导出
- 历史记录
- 统计分析

---

## 📋 开发任务清单

### Phase 1: 数据库与认证（P0）
- [ ] 创建数据库表
- [ ] 实现 UserRepository
- [ ] 实现 AuthService
- [ ] 实现 AuthHandler
- [ ] 实现登录页面

### Phase 2: 扫描功能增强（P0）
- [ ] 更新 Scanner 接口
- [ ] 实现扫描进度管理
- [ ] 实现扫描进度条组件
- [ ] 实现手动扫描按钮

### Phase 3: 设备功能增强（P1）
- [ ] 实现设备搜索
- [ ] 实现设备筛选
- [ ] 实现设备详情弹窗
- [ ] 实现设备更新 API

### Phase 4: 自动扫描（P0）
- [ ] 实现 AutoScanSchedule 模型
- [ ] 实现定时任务调度器
- [ ] 实现自动扫描配置页面

### Phase 5: 导出与提示（P2）
- [ ] 实现导出服务
- [ ] 实现导出 API
- [ ] 实现导出按钮
- [ ] 实现 Toast 提示系统

---

## 🔗 相关文档链接

### 架构设计
- [架构设计文档](.trae/documents/wifi-device-scanner-architecture.md)
- [并行开发计划](.trae/documents/parallel-development-plan.md)
- [功能补充计划](.trae/documents/feature-enhancement-plan.md)

### 项目结构
- [项目结构文档](doc/PROJECT_STRUCTURE.md)
- [结构变更说明](doc/STRUCTURE_CHANGE.md)

### 认证方案
- [认证方案说明](doc/AUTH_SCHEME.md)

### 模块需求
- [模块 A：数据层](doc/module-a-data-layer.md)
- [模块 B：扫描层](doc/module-b-scanner.md)
- [模块 C：业务层](doc/module-c-service.md)
- [模块 D：API 层](doc/module-d-api.md)
- [模块 E：前端基础](doc/module-e-frontend-base.md)
- [模块 F：前端功能](doc/module-f-frontend-features.md)

---

## 📞 开发支持

如有问题，请参考：
1. 对应模块的需求规格文档
2. 架构设计文档
3. 项目结构文档

所有文档均位于 `d:\go\ping\doc` 目录下。
