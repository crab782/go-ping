# WiFi 设备检测工具 - 项目结构

## 简化后的项目结构

**更新时间**: 2024-01-15  
**版本**: 2.0

---

## 完整目录结构

```
ping/
│
├── cmd/                           # 程序入口
│   └── main.go
│
├── models/                        # 数据模型
│   ├── device.go                  # 设备模型
│   ├── user.go                    # 用户认证模型
│   ├── settings.go                # 系统配置模型
│   ├── ping_result.go             # Ping 结果模型
│   ├── scan_history.go            # 扫描历史模型
│   └── auto_scan_schedule.go      # 自动扫描计划模型
│
├── repository/                    # 数据访问层
│   ├── repository.go              # Repository 接口定义
│   ├── device.go                  # 设备数据访问
│   ├── user.go                    # 用户数据访问
│   ├── settings.go                # 配置数据访问
│   ├── ping_result.go             # Ping 结果数据访问
│   ├── scan_history.go            # 扫描历史数据访问
│   └── auto_scan_schedule.go      # 自动扫描计划数据访问
│
├── scanner/                       # 网络扫描器
│   ├── scanner.go                 # Scanner 接口定义
│   ├── ping.go                    # Ping 实现（go-ping）
│   ├── arp.go                     # ARP 实现（mdlayher/arp）
│   └── oui.go                     # MAC 厂商查询
│
├── service/                       # 业务逻辑层
│   ├── device.go                  # 设备管理服务
│   ├── scan.go                    # 扫描调度服务
│   ├── auth.go                    # 认证服务（JWT）
│   ├── schedule.go                # 定时扫描调度器
│   └── export.go                  # CSV 导出服务
│
├── api/                           # HTTP API 层
│   ├── router.go                  # 路由配置
│   ├── middleware/                # 中间件
│   │   ├── jwt.go                 # JWT 认证中间件
│   │   └── cors.go                # CORS 中间件
│   └── handler/                   # API 处理器
│       ├── device.go              # 设备 API
│       ├── auth.go                # 认证 API
│       ├── scan.go                # 扫描 API
│       ├── schedule.go            # 自动扫描 API
│       └── export.go              # 导出 API
│
├── database/                      # 数据库
│   └── sqlite.go                  # SQLite 初始化和配置
│
├── config/                        # 配置管理
│   └── config.go                  # 配置文件加载和解析
│
├── pkg/                           # 公共工具包（可选）
│   └── netutil/
│       └── interface.go           # 网络接口工具
│
├── data/                          # 数据文件
│   ├── oui.txt                    # MAC 厂商数据库
│   └── app.db                     # SQLite 数据库文件
│
├── apps/                          # 前端项目目录
│   └── web/                       # React 前端应用
│       ├── public/
│       ├── src/
│       │   ├── components/
│       │   │   ├── ui/            # shadcn/ui 组件
│       │   │   ├── layout/        # 布局组件
│       │   │   ├── DeviceCard.tsx
│       │   │   ├── DeviceTable.tsx
│       │   │   ├── StatsCard.tsx
│       │   │   ├── SettingsPanel.tsx
│       │   │   ├── LoginPage.tsx
│       │   │   └── ...
│       │   ├── hooks/
│       │   │   ├── useAuth.ts
│       │   │   ├── useDevices.ts
│       │   │   ├── useScanProgress.ts
│       │   │   └── ...
│       │   ├── api/
│       │   │   └── client.ts
│       │   ├── types/
│       │   │   └── index.ts
│       │   ├── lib/
│       │   │   └── utils.ts
│       │   ├── App.tsx
│       │   ├── main.tsx
│       │   └── index.css
│       ├── package.json
│       ├── vite.config.ts
│       ├── tailwind.config.js
│       ├── tsconfig.json
│       └── components.json
│
├── go.mod                         # Go 模块定义
├── go.sum                         # Go 依赖校验
├── Makefile                       # 构建脚本
├── README.md                      # 项目说明
└── config.yaml                    # 配置文件（可选）
```

---

## 目录说明

### 后端目录（Go）

| 目录 | 用途 | 说明 |
|------|------|------|
| `cmd/` | 程序入口 | main.go，应用启动 |
| `models/` | 数据模型 | GORM 模型定义 |
| `repository/` | 数据访问 | 数据库 CRUD 操作 |
| `scanner/` | 网络扫描 | Ping、ARP、OUI 实现 |
| `service/` | 业务逻辑 | 业务逻辑编排 |
| `api/` | HTTP API | 路由、中间件、处理器 |
| `database/` | 数据库 | SQLite 初始化和配置 |
| `config/` | 配置管理 | 配置文件加载 |
| `pkg/` | 公共包 | 可复用的工具包 |
| `data/` | 数据文件 | OUI 数据库、SQLite 文件 |

### 前端目录（React）

| 目录 | 用途 | 说明 |
|------|------|------|
| `apps/web/` | 前端项目 | 完整的 React 应用 |
| `src/components/` | 组件 | UI 组件和业务组件 |
| `src/hooks/` | Hooks | 自定义 React Hooks |
| `src/api/` | API 客户端 | Axios 封装和 API 调用 |
| `src/types/` | 类型定义 | TypeScript 类型 |
| `src/lib/` | 工具函数 | 通用工具函数 |

---

## 设计原则

### 1. 简化结构
- ❌ 不使用 `internal/` 层级
- ✅ 所有 Go 代码直接在根目录
- ✅ 减少目录嵌套，提高可读性

### 2. 清晰分离
- ✅ 后端（Go）代码在根目录
- ✅ 前端（React）代码在 `apps/web/`
- ✅ 数据文件在 `data/`

### 3. 模块化
- ✅ 按功能分层（models, repository, scanner, service, api）
- ✅ 每层职责单一
- ✅ 模块间依赖清晰

### 4. 易于扩展
- ✅ 新增功能只需添加对应文件
- ✅ 不影响现有结构
- ✅ 支持代码复用
- ✅ 未来可扩展 `apps/desktop/`, `apps/cli/` 等多端应用

---

## 项目启动流程

### 后端启动

```bash
# 1. 安装依赖
go mod download

# 2. 运行程序
go run cmd/main.go

# 或使用 Makefile
make run
```

### 前端启动

```bash
# 1. 进入前端目录
cd apps/web

# 2. 安装依赖
npm install

# 3. 启动开发服务器
npm run dev
```

---

## 代码组织示例

### 数据流示例

```
用户请求 → API Handler → Service → Repository → Database
                                    ↓
                              Scanner (网络探测)
                                    ↓
                              Models (数据模型)
```

### 典型功能实现路径

**用户登录功能**：
```
apps/web/src/components/LoginPage.tsx
    ↓ API 调用
apps/web/src/api/client.ts
    ↓ HTTP 请求
api/handler/auth.go
    ↓ 业务逻辑
service/auth.go
    ↓ 数据访问
repository/user.go
    ↓ 数据库
models/user.go
```

**设备扫描功能**：
```
apps/web/src/components/Header.tsx
    ↓ API 调用
api/handler/scan.go
    ↓ 业务逻辑
service/scan.go
    ↓ 网络探测
scanner/ping.go
scanner/arp.go
    ↓ 数据保存
repository/device.go
    ↓ 数据库
models/device.go
```

---

## 文件命名规范

### Go 文件

- **数据模型**: `model.go` (如 `device.go`, `user.go`)
- **Repository**: `model.go` (如 `device.go`, `user.go`)
- **Service**: `功能.go` (如 `scan.go`, `auth.go`)
- **Handler**: `功能.go` (如 `device.go`, `auth.go`)

### React 文件

- **组件**: PascalCase (如 `DeviceCard.tsx`, `LoginPage.tsx`)
- **Hooks**: camelCase (如 `useAuth.ts`, `useDevices.ts`)
- **工具函数**: camelCase (如 `utils.ts`, `client.ts`)
- **类型定义**: PascalCase (如 `index.ts` 或 `types.ts`)

---

## 依赖关系图

```
┌─────────────────────────────────────────────────────────┐
│                    Frontend (React)                     │
│              apps/web/                                  │
└────────────────────┬────────────────────────────────────┘
                     │ HTTP/REST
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

---

## 相关文档

- [架构设计文档](../.trae/documents/wifi-device-scanner-architecture.md)
- [并行开发计划](../.trae/documents/parallel-development-plan.md)
- [功能补充计划](../.trae/documents/feature-enhancement-plan.md)
- [模块需求规格文档](./README.md)

---

## 版本历史

| 版本 | 日期 | 修改内容 |
|------|------|----------|
| 1.0 | 2024-01-15 | 初始版本（使用 internal/） |
| 2.0 | 2024-01-15 | 简化结构（去掉 internal/，前端重命名） |
