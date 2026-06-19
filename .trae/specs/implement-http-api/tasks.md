# Tasks

- [x] 任务 1：创建配置管理模块（config/config.go）
  - [x] 定义 Config 结构体（数据库路径、服务器端口、CORS 配置）
  - [x] 实现 LoadConfig 函数（从环境变量或默认值加载）
  - [x] 实现 GetDefaultConfig 函数

- [x] 任务 2：创建 CORS 中间件（api/middleware/cors.go）
  - [x] 实现 CORSMiddleware 函数
  - [x] 配置允许的源、方法、头部
  - [x] 处理预检请求

- [x] 任务 3：创建认证 Handler（api/handler/auth.go）
  - [x] 定义 AuthHandler 结构体
  - [x] 实现 Login Handler（POST /api/auth/login）
  - [x] 实现 Logout Handler（POST /api/auth/logout）
  - [x] 实现 GetCurrentUser Handler（GET /api/auth/me）
  - [x] 设置 Session Cookie

- [x] 任务 4：创建设备 Handler（api/handler/device.go）
  - [x] 定义 DeviceHandler 结构体
  - [x] 实现 ListDevices Handler（GET /api/devices）
  - [x] 实现 GetDevice Handler（GET /api/devices/:id）
  - [x] 实现 UpdateDevice Handler（PUT /api/devices/:id）
  - [x] 实现 DeleteDevice Handler（DELETE /api/devices/:id）
  - [x] 实现 ExportDevices Handler（GET /api/devices/export）

- [x] 任务 5：创建扫描 Handler（api/handler/scan.go）
  - [x] 定义 ScanHandler 结构体
  - [x] 实现 StartScan Handler（POST /api/scan/start）
  - [x] 实现 GetScanStatus Handler（GET /api/scan/status）
  - [x] 实现 StopScan Handler（POST /api/scan/stop）
  - [x] 实现 GetScanProgress Handler（GET /api/scan/progress）
  - [x] 实现 GetScanHistory Handler（GET /api/scan/history）

- [x] 任务 6：创建配置 Handler（api/handler/settings.go）
  - [x] 定义 SettingsHandler 结构体
  - [x] 实现 GetSettings Handler（GET /api/settings）
  - [x] 实现 UpdateSettings Handler（PUT /api/settings）

- [x] 任务 7：创建定时任务 Handler（api/handler/schedule.go）
  - [x] 定义 ScheduleHandler 结构体
  - [x] 实现 ListSchedules Handler（GET /api/schedules）
  - [x] 实现 CreateSchedule Handler（POST /api/schedules）
  - [x] 实现 UpdateSchedule Handler（PUT /api/schedules/:id）
  - [x] 实现 DeleteSchedule Handler（DELETE /api/schedules/:id）
  - [x] 实现 ToggleSchedule Handler（POST /api/schedules/:id/toggle）

- [x] 任务 8：创建路由配置（api/router.go）
  - [x] 定义 NewRouter 函数
  - [x] 配置 API 路由组
  - [x] 注册所有 Handler
  - [x] 应用中间件（CORS、Session）
  - [x] 配置静态文件服务（前端）

- [x] 任务 9：更新 main.go 为 HTTP 服务入口
  - [x] 初始化配置
  - [x] 初始化数据库连接
  - [x] 创建所有 Repository 实例
  - [x] 创建所有 Service 实例
  - [x] 创建 Gin 路由
  - [x] 启动 HTTP 服务器
  - [x] 优雅关闭处理

- [x] 任务 10：验证和测试
  - [x] 运行 `go build` 检查编译
  - [x] 启动服务器验证运行
  - [x] 测试认证 API
  - [x] 测试设备 API

# Task Dependencies
- [任务 3] depends on [任务 1]
- [任务 4] depends on [任务 1]
- [任务 5] depends on [任务 1]
- [任务 6] depends on [任务 1]
- [任务 7] depends on [任务 1]
- [任务 8] depends on [任务 2, 任务 3, 任务 4, 任务 5, 任务 6, 任务 7]
- [任务 9] depends on [任务 8]
- [任务 10] depends on [任务 9]
