# 后端 HTTP API 实现规范

## Why
项目已有完整的业务层（models、repository、service、scanner、middleware），但缺少 HTTP API 入口，无法作为后端服务器运行。需要创建 Gin 路由和 Handler，将业务服务暴露为 REST API，供前端调用。

## What Changes
- 创建 `api/` 目录结构
- 创建 `api/router.go` - Gin 路由配置
- 创建 `api/handler/auth.go` - 认证 Handler
- 创建 `api/handler/device.go` - 设备 Handler
- 创建 `api/handler/scan.go` - 扫描 Handler
- 创建 `api/handler/settings.go` - 配置 Handler
- 创建 `api/handler/schedule.go` - 定时任务 Handler
- 更新 `main.go` - HTTP 服务入口（初始化数据库、服务、路由）
- 创建 `config/config.go` - 配置管理

## Impact
- **新增目录**: `api/`, `api/handler/`, `config/`
- **修改文件**: `main.go`
- **依赖框架**: Gin (github.com/gin-gonic/gin)
- **API 规范**: 参考 `doc/FRONTEND_API_REFERENCE.md`

## ADDED Requirements

### Requirement: HTTP 服务入口
The system SHALL provide an HTTP server entry point that:
- 初始化 SQLite 数据库连接
- 创建所有 Repository 实例
- 创建所有 Service 实例
- 配置 Gin 路由和中间件
- 启动 HTTP 服务器监听请求

#### Scenario: 启动服务器
- **WHEN** 执行 `go run main.go`
- **THEN** 服务器在 8080 端口启动
- **AND** 所有 API 端点可用

### Requirement: 认证 API
The system SHALL provide authentication endpoints:
- `POST /api/auth/login` - 用户登录
- `POST /api/auth/logout` - 用户登出
- `GET /api/auth/me` - 获取当前用户

#### Scenario: 用户登录
- **WHEN** 用户提交正确的用户名和密码
- **THEN** 返回用户信息和成功消息
- **AND** 设置 Session Cookie

### Requirement: 设备 API
The system SHALL provide device management endpoints:
- `GET /api/devices` - 获取设备列表（支持分页、搜索、筛选）
- `GET /api/devices/:id` - 获取设备详情
- `PUT /api/devices/:id` - 更新设备信息
- `DELETE /api/devices/:id` - 删除设备
- `GET /api/devices/export` - 导出设备 CSV

#### Scenario: 获取设备列表
- **WHEN** 请求 `/api/devices?page=1&size=20&status=online`
- **THEN** 返回设备列表和总数

### Requirement: 扫描 API
The system SHALL provide scan endpoints:
- `POST /api/scan/start` - 开始扫描
- `GET /api/scan/status` - 获取扫描状态
- `POST /api/scan/stop` - 停止扫描
- `GET /api/scan/progress` - 获取扫描进度
- `GET /api/scan/history` - 获取扫描历史

#### Scenario: 开始扫描
- **WHEN** 请求 `POST /api/scan/start` with IP range
- **THEN** 启动后台扫描任务
- **AND** 返回扫描历史记录

### Requirement: 配置 API
The system SHALL provide settings endpoints:
- `GET /api/settings` - 获取系统配置
- `PUT /api/settings` - 更新系统配置

### Requirement: 定时任务 API
The system SHALL provide schedule endpoints:
- `GET /api/schedules` - 获取计划列表
- `POST /api/schedules` - 创建计划
- `PUT /api/schedules/:id` - 更新计划
- `DELETE /api/schedules/:id` - 删除计划
- `POST /api/schedules/:id/toggle` - 启用/禁用计划

### Requirement: CORS 支持
The system SHALL support CORS for frontend development:
- 允许来自 `http://localhost:5173` 的请求
- 允许携带 Cookie
- 允许常用 HTTP 方法

## 技术实现

### 目录结构
```
api/
├── router.go           # 路由配置
├── handler/
│   ├── auth.go         # 认证 Handler
│   ├── device.go       # 设备 Handler
│   ├── scan.go         # 扫描 Handler
│   ├── settings.go     # 配置 Handler
│   └── schedule.go     # 定时任务 Handler
└── middleware/
    └── cors.go         # CORS 中间件（新增）

config/
└── config.go           # 配置管理
```

### 依赖注入
- 使用构造函数注入 Repository 和 Service
- 在 main.go 中组装依赖链

### 错误处理
- 统一使用 JSON 响应错误
- HTTP 状态码遵循 REST 规范

## 验收标准
- ✅ 服务器可正常启动
- ✅ 所有 API 端点可访问
- ✅ 认证流程正常工作
- ✅ 设备 CRUD 正常工作
- ✅ 扫描功能正常工作
- ✅ CORS 配置正确
