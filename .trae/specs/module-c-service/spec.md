# 模块 C：业务层（Service Layer）Spec

## Why
编排业务逻辑，协调 Scanner 和 Repository，提供认证、扫描调度、导出等服务，作为连接数据层和 API 层的桥梁。

## What Changes
- 实现 DeviceService（设备管理业务逻辑）
- 实现 ScanService（扫描调度，含进度管理）
- 实现 SettingsService（配置管理）
- 实现 AuthService（用户认证，Session 方案）
- 实现 ScanScheduler（自动扫描调度器，支持 Cron）
- 实现 ExportService（CSV 导出）
- 实现 Session 中间件（认证验证）

## Impact
- 影响文件：
  - `service/device.go` - 设备服务
  - `service/scan.go` - 扫描服务
  - `service/settings.go` - 配置服务
  - `service/auth.go` - 认证服务（新增）
  - `service/scan_scheduler.go` - 扫描调度器（新增）
  - `service/export.go` - 导出服务（新增）
  - `middleware/session.go` - Session 中间件（新增）
- 依赖模块：
  - 模块 A（Repository 层）
  - 模块 B（Scanner 层）
- 外部依赖：
  - github.com/google/uuid v1.5.0
  - golang.org/x/crypto/bcrypt v0.14.0
  - github.com/robfig/cron/v3 v3.0.1

## ADDED Requirements

### Requirement: DeviceService
系统应提供 DeviceService 接口，包含以下方法：
- ListDevices(ctx, filter) - 获取设备列表（支持过滤、分页、排序）
- GetDeviceDetail(ctx, id) - 获取设备详情（含 Ping 历史）
- GetDeviceHistory(ctx, limit) - 获取设备历史
- UpdateDevice(ctx, device) - 更新设备信息
- DeleteDevice(ctx, id) - 删除设备（软删除）
- SearchDevices(ctx, keyword) - 搜索设备（IP/MAC/厂商）

#### Scenario: 设备列表查询
**WHEN** 用户查询设备列表时
**THEN** 支持按在线状态、搜索关键词、分页筛选，返回设备列表和总数

### Requirement: ScanService
系统应提供 ScanService，包含以下功能：
- StartScan(ctx, opts) - 开始扫描（支持进度回调）
- GetScanStatus() - 获取扫描状态
- StopScan() - 停止扫描
- GetScanHistory(ctx, page, size) - 获取扫描历史

#### Scenario: 开始扫描
**WHEN** 用户启动扫描时
**THEN** 解析 CIDR、创建扫描历史、调用 Scanner.PingBatch、获取 MAC、查询 OUI、保存结果、实时更新进度

### Requirement: SettingsService
系统应提供 SettingsService，包含以下方法：
- GetSettings(ctx) - 获取配置
- UpdateSettings(ctx, settings) - 更新配置
- ResetToDefault(ctx) - 恢复默认配置

#### Scenario: 更新配置
**WHEN** 修改 EnableAutoScan 配置时
**THEN** 配置立即生效，如开启则重启定时任务并执行一次扫描

### Requirement: AuthService
系统应提供 AuthService 接口（Session + Cookie 方案），包含以下方法：
- Login(ctx, username, password) - 用户登录（生成 SessionID）
- Logout(ctx, sessionID) - 用户登出（删除 Session）
- GetSession(ctx, sessionID) - 获取 Session
- DeleteSession(ctx, sessionID) - 删除 Session
- ValidateSession(ctx, sessionID) - 验证 Session
- GetUserByID(ctx, userID) - 根据 ID 获取用户
- ChangePassword(ctx, userID, oldPassword, newPassword) - 修改密码

#### Session 配置
- 存储方式：内存（sync.Map）
- 过期时间：24 小时
- SessionID 生成：UUID

#### Scenario: 用户登录
**WHEN** 用户提供用户名和密码时
**THEN** 验证密码（bcrypt）、检查用户状态、生成 SessionID、创建 Session、返回 SessionID 和用户信息

### Requirement: ScanScheduler
系统应提供 ScanScheduler 接口，包含以下方法：
- Start() - 启动调度器
- Stop() - 停止调度器
- AddSchedule(ctx, schedule) - 添加扫描计划
- UpdateSchedule(ctx, schedule) - 更新扫描计划
- RemoveSchedule(ctx, id) - 移除扫描计划
- ToggleSchedule(ctx, id, active) - 启用/禁用计划
- ListSchedules(ctx) - 获取所有计划

#### 调度模式
- Cron 表达式模式
- 间隔模式（@every Ns）

#### Scenario: 添加扫描计划
**WHEN** 用户创建自动扫描计划时
**THEN** 保存到数据库、添加到调度器、计算下次运行时间、按时执行扫描

### Requirement: ExportService
系统应提供 ExportService 接口，包含以下方法：
- ExportToCSV(ctx, filter, writer) - 导出设备列表为 CSV
- ExportSelectedToCSV(ctx, deviceIDs, writer) - 导出选中设备为 CSV

#### CSV 格式
- 字段：ID, IP, MAC, Hostname, Vendor, IsOnline, FirstSeen, LastSeen, Notes, IsFavorite, LastLatency, AvgLatency
- 支持中文字符编码

### Requirement: Session 中间件
系统应提供 Session 认证中间件，包含以下功能：
- 从 Cookie 读取 session_id
- 验证 Session 是否存在且未过期
- 将用户信息注入上下文
- 未认证返回 401

## MODIFIED Requirements
无（新增模块）

## REMOVED Requirements
无（新增模块）

## 验收标准
- [ ] DeviceService 支持所有 CRUD 操作
- [ ] ScanService 支持并发控制和进度管理
- [ ] 扫描进度实时更新，延迟 < 1s
- [ ] 支持取消扫描
- [ ] AuthService 支持登录、验证、Session 管理
- [ ] Session 过期时间可配置（24 小时）
- [ ] ScanScheduler 支持 Cron 表达式和间隔模式
- [ ] 自动扫描按时执行
- [ ] ExportService 支持 CSV 导出
- [ ] CSV 导出支持中文字符
- [ ] 所有服务有单元测试
- [ ] 配置修改立即生效
