# WiFi 设备检测工具 - 并行开发计划

## 架构分层与模块拆分

### 核心分层原则

```
┌─────────────────────────────────────────────────────────────────┐
│  分层原则                                                       │
├─────────────────────────────────────────────────────────────────┤
│  1. 接口先行：先定义接口，后实现具体逻辑                         │
│  2. 依赖倒置：高层模块不依赖低层模块，都依赖抽象接口             │
│  3. 单一职责：每个模块只负责一个功能领域                         │
│  4. 可测试性：每个模块可独立测试                                 │
│  5. 可并行：模块间依赖最小化，支持多人并行开发                   │
└─────────────────────────────────────────────────────────────────┘
```

---

## 模块拆分方案

### 方案总览

```
┌─────────────────────────────────────────────────────────────────┐
│                     可并行开发的 6 个独立模块                      │
└─────────────────────────────────────────────────────────────────┘
        │              │              │              │
   ┌────┴────┐    ┌────┴────┐    ┌────┴────┐    ┌────┴────┐
   │ 模块 A  │    │ 模块 B  │    │ 模块 C  │    │ 模块 D  │
   │ 数据层 │    │ 扫描层 │    │ 业务层 │    │ API 层  │
   └─────────┘    └─────────┘    └─────────┘    └─────────┘
                                        
   ┌───────────────┐    ┌───────────────┐
   │ 模块 E        │    │ 模块 F        │
   │ 前端基础      │    │ 前端功能      │
   └───────────────┘    └───────────────┘
```

---

## 详细模块划分

### 模块 A：数据层（Data Layer）

**职责**：数据模型定义 + 数据库操作

**子模块**：
```
A1. models/           - 数据模型定义
    ├── device.go     - Device 模型
    └── settings.go   - Settings 模型

A2. repository/       - 数据访问层
    ├── repository.go - 通用接口定义
    ├── device.go     - Device CRUD
    └── settings.go   - Settings CRUD

A3. database/         - 数据库初始化
    └── sqlite.go     - GORM 连接配置
```

**依赖**：无（最底层）

**开发顺序**：1st

**可并行**：✅ 可独立开发和测试

**接口定义**：
```go
// repository.go
type DeviceRepository interface {
    Create(device *Device) error
    GetByID(id uint) (*Device, error)
    List(filter DeviceFilter) ([]Device, int64, error)
    UpdateOnlineStatus(ip string, online bool) error
}
```

---

### 模块 B：扫描层（Scanner Layer）

**职责**：网络探测实现

**子模块**：
```
B1. scanner/
    ├── scanner.go    - Scanner 接口定义
    ├── ping.go       - Ping 实现（go-ping）
    ├── arp.go        - ARP 实现（mdlayher/arp）
    └── oui.go        - MAC 厂商查询

B2. pkg/netutil/
    └── interface.go  - 网络接口工具（获取本机 IP、网段）
```

**依赖**：无（独立于其他层）

**开发顺序**：1st（可与模块 A 并行）

**可并行**：✅ 完全独立，可单独测试

**接口定义**：
```go
// scanner.go
type Scanner interface {
    Ping(ctx context.Context, ip string, timeout time.Duration) (bool, time.Duration, error)
    GetMAC(ip string) (string, error)
    GetLocalNetwork() (string, error)
}
```

---

### 模块 C：业务层（Service Layer）

**职责**：业务逻辑编排

**子模块**：
```
C1. service/
    ├── device.go     - 设备管理服务
    ├── scan.go       - 扫描调度服务
    └── settings.go   - 配置管理服务

C2. config/
    └── config.go     - 配置管理（viper）
```

**依赖**：
- 依赖模块 A（Repository）
- 依赖模块 B（Scanner）

**开发顺序**：2nd（需等待 A、B 完成后）

**可并行**：⚠️ 需等待接口定义完成

**关键代码**：
```go
// service/scan.go
type ScanService struct {
    scanner    Scanner
    repository DeviceRepository
    status     ScanStatus
}

func (s *ScanService) StartScan(ctx context.Context, opts ScanOptions) error {
    // 1. 调用 Scanner.PingBatch 扫描
    // 2. 调用 Scanner.GetMAC 获取 MAC
    // 3. 调用 Repository 保存结果
}
```

---

### 模块 D：API 层（Handler Layer）

**职责**：HTTP API 实现

**子模块**：
```
D1. api/
    ├── router.go          - 路由配置（Gin）
    ├── middleware/
    │   └── cors.go        - CORS 中间件
    └── handler/
        ├── device.go      - 设备 API
        ├── scan.go        - 扫描 API
        └── settings.go    - 设置 API
```

**依赖**：
- 依赖模块 C（Service）

**开发顺序**：3rd（需等待 C 完成后）

**可并行**：⚠️ 需等待 Service 接口完成

**接口定义**：
```go
// handler/device.go
type DeviceHandler struct {
    service DeviceService
}

func (h *DeviceHandler) ListDevices(c *gin.Context) {
    // 1. 解析查询参数
    // 2. 调用 h.service.List()
    // 3. 返回 JSON 响应
}
```

---

### 模块 E：前端基础（Frontend Base）

**职责**：前端项目搭建 + 基础组件

**子模块**：
```
E1. 项目初始化
    ├── package.json
    ├── vite.config.ts
    ├── tailwind.config.js
    └── tsconfig.json

E2. 基础配置
    ├── components.json    - shadcn/ui 配置
    └── src/lib/utils.ts   - 工具函数

E3. UI 组件库
    └── src/components/ui/ - shadcn/ui 组件
        ├── button.tsx
        ├── card.tsx
        ├── dialog.tsx
        └── ...

E4. 类型定义
    └── src/types/index.ts
```

**依赖**：无

**开发顺序**：1st（可与后端 A、B 并行）

**可并行**：✅ 完全独立

---

### 模块 F：前端功能（Frontend Features）

**职责**：业务组件 + 数据交互

**子模块**：
```
F1. API 客户端
    └── src/api/client.ts  - Axios 封装

F2. Hooks
    ├── src/hooks/useDevices.ts      - 设备数据
    └── src/hooks/useAutoRefresh.ts  - 自动刷新

F3. 布局组件
    ├── src/components/layout/Header.tsx
    └── src/components/layout/Layout.tsx

F4. 功能组件
    ├── src/components/DeviceCard.tsx    - 设备卡片
    ├── src/components/DeviceTable.tsx   - 设备表格
    ├── src/components/StatsCard.tsx     - 统计卡片
    └── src/components/SettingsPanel.tsx - 设置面板

F5. 主应用
    ├── src/App.tsx
    └── src/main.tsx
```

**依赖**：
- 依赖模块 E（基础组件）
- 依赖后端 API（需约定接口）

**开发顺序**：2nd（可与后端 C、D 并行）

**可并行**：✅ 可与后端并行（需先约定 API 接口）

---

## 并行开发时间线

```
时间轴 ─────────────────────────────────────────────────────────►

阶段 1：基础搭建
┌─────────────────────────────────────────────────────────────┐
│  模块 A（数据层）    ████████████                            │
│  模块 B（扫描层）    ████████████                            │
│  模块 E（前端基础）  ████████████                            │
└─────────────────────────────────────────────────────────────┘
         │
         ▼ 阶段 1 完成：接口定义完成，可独立测试

阶段 2：业务实现
┌─────────────────────────────────────────────────────────────┐
│  模块 C（业务层）          ████████████                      │
│  模块 F（前端功能）        ████████████                      │
└─────────────────────────────────────────────────────────────┘
         │
         ▼ 阶段 2 完成：业务逻辑完成，Mock 测试

阶段 3：API 集成
┌─────────────────────────────────────────────────────────────┐
│  模块 D（API 层）                ████████████                │
│  模块 F（前端联调）              ████████████                │
└─────────────────────────────────────────────────────────────┘
         │
         ▼ 阶段 3 完成：前后端联调

阶段 4：测试优化
┌─────────────────────────────────────────────────────────────┐
│  集成测试                      ████████                      │
│  性能优化                      ████████                      │
└─────────────────────────────────────────────────────────────┘
```

---

## 模块依赖关系图

```
┌─────────────────────────────────────────────────────────────────┐
│                        模块依赖矩阵                              │
└─────────────────────────────────────────────────────────────────┘

         │  A   B   C   D   E   F   │  可开始时间
    ─────┼─────────────────────────┼─────────────
     A   │  -   -   -   -   -   -   │  立即
    ─────┼─────────────────────────┼─────────────
     B   │  -   -   -   -   -   -   │  立即
    ─────┼─────────────────────────┼─────────────
     C   │  ✓   ✓   -   -   -   -   │  A、B 完成后
    ─────┼─────────────────────────┼─────────────
     D   │  -   -   ✓   -   -   -   │  C 完成后
    ─────┼─────────────────────────┼─────────────
     E   │  -   -   -   -   -   -   │  立即
    ─────┼─────────────────────────┼─────────────
     F   │  -   -   -   -   ✓   -   │  E 完成后
    ─────┴─────────────────────────┴─────────────

图例：
  ✓ = 依赖该模块
  - = 不依赖
```

---

## 接口契约（API Contract）

### 后端 API 接口定义（需提前约定）

```typescript
// 前端可基于此定义 Mock 数据
interface API {
  // 设备相关
  GET  /api/devices?page=1&size=20&online=true
       → { devices: Device[], total: number }
  
  GET  /api/devices/:id
       → { device: Device }
  
  // 扫描相关
  POST /api/scan/start
       → { success: boolean, taskId: string }
  
  GET  /api/scan/status
       → { running: boolean, progress: number, found: number }
  
  // 设置相关
  GET  /api/settings
       → Settings
  
  PUT  /api/settings
       → { success: boolean }
}
```

### 数据模型定义（需提前约定）

```typescript
interface Device {
  id: number
  ip: string
  mac: string
  hostname: string
  vendor: string
  is_online: boolean
  first_seen: string
  last_seen: string
}

interface Settings {
  auto_scan: boolean
  scan_interval: number
  ip_range: string
  ping_timeout: number
  workers: number
}
```

---

## 开发团队分工建议

### 3 人团队

| 成员 | 负责模块 | 时间阶段 |
|------|----------|----------|
| **后端 A** | 模块 A（数据层）+ 模块 C（业务层） | 阶段 1 → 阶段 2 |
| **后端 B** | 模块 B（扫描层）+ 模块 D（API 层） | 阶段 1 → 阶段 3 |
| **前端**   | 模块 E（基础）+ 模块 F（功能） | 阶段 1 → 阶段 2 |

### 2 人团队

| 成员 | 负责模块 | 时间阶段 |
|------|----------|----------|
| **后端** | 模块 A → B → C → D | 顺序开发 |
| **前端** | 模块 E → F | 与后端并行 |

### 1 人开发

```
阶段 1：模块 A + B + E（基础框架）
阶段 2：模块 C + F（业务逻辑）
阶段 3：模块 D（API 集成）
阶段 4：联调测试
```

---

## 模块开发检查清单

### 模块 A：数据层

- [ ] 定义 Device 模型
- [ ] 定义 Settings 模型
- [ ] 实现 DeviceRepository 接口
- [ ] 实现 SettingsRepository 接口
- [ ] 编写单元测试
- [ ] 编写集成测试（SQLite）

### 模块 B：扫描层

- [ ] 定义 Scanner 接口
- [ ] 实现 PingScanner（go-ping）
- [ ] 实现 ARPScanner（mdlayher/arp）
- [ ] 实现 OUILookup（MAC 厂商查询）
- [ ] 实现网段自动检测
- [ ] 编写单元测试（Mock 网络）

### 模块 C：业务层

- [ ] 实现 DeviceService
- [ ] 实现 ScanService（并发控制）
- [ ] 实现 SettingsService
- [ ] 编写单元测试（Mock Repository + Scanner）

### 模块 D：API 层

- [ ] 配置 Gin 路由
- [ ] 实现 CORS 中间件
- [ ] 实现 DeviceHandler
- [ ] 实现 ScanHandler
- [ ] 实现 SettingsHandler
- [ ] 编写 API 测试

### 模块 E：前端基础

- [ ] 初始化 Vite + React + TS
- [ ] 配置 Tailwind CSS
- [ ] 安装 shadcn/ui 组件
- [ ] 定义 TypeScript 类型
- [ ] 配置 Axios 客户端

### 模块 F：前端功能

- [ ] 实现 useDevices Hook
- [ ] 实现 useAutoRefresh Hook
- [ ] 实现 Header 组件
- [ ] 实现 DeviceCard 组件
- [ ] 实现 DeviceTable 组件
- [ ] 实现 StatsCard 组件
- [ ] 实现 SettingsPanel 组件
- [ ] 联调后端 API

---

## 风险与应对

| 风险 | 影响模块 | 应对措施 |
|------|----------|----------|
| Go 环境未安装 | A、B、C、D | 优先解决环境问题 |
| Scanner 接口变更 | C、D | 提前定义接口，减少变更 |
| API 接口变更 | F | 使用 TypeScript 类型约束 |
| 网络扫描性能问题 | B | 实现并发控制，可配置 workers |
| 前端组件库学习曲线 | E、F | 参考 shadcn/ui 文档和示例 |

---

## 下一步行动

1. **确认模块拆分方案**
2. **定义接口契约（API Contract）**
3. **创建 TODO 清单**
4. **开始实现（按阶段顺序）**
