# Tasks

- [x] 任务 1：安装外部依赖
  - [x] 安装 github.com/google/uuid v1.5.0
  - [x] 安装 golang.org/x/crypto/bcrypt v0.14.0
  - [x] 安装 github.com/robfig/cron/v3 v3.0.1
  - [x] 更新 go.mod 和 go.sum

- [x] 任务 2：实现 DeviceService（service/device.go）
  - [x] 定义 DeviceService 接口
  - [x] 定义 DeviceServiceImpl 结构体
  - [x] 实现 ListDevices 方法（支持过滤、分页、排序）
  - [x] 实现 GetDeviceDetail 方法（含 Ping 历史）
  - [x] 实现 GetDeviceHistory 方法
  - [x] 实现 UpdateDevice 方法
  - [x] 实现 DeleteDevice 方法（软删除）
  - [x] 实现 SearchDevices 方法（IP/MAC/厂商模糊匹配）
  - [x] 添加单元测试（Mock Repository）

- [x] 任务 3：实现 ScanService（service/scan.go）
  - [x] 定义 ScanService 结构体（含进度跟踪器）
  - [x] 定义 ScanOptions 结构体
  - [x] 定义 ScanStatus 结构体
  - [x] 实现 StartScan 方法（支持进度回调）
  - [x] 实现 GetScanStatus 方法
  - [x] 实现 StopScan 方法
  - [x] 实现 GetScanHistory 方法（分页）
  - [x] 实现扫描进度跟踪
  - [x] 添加单元测试（Mock Scanner + Repository）

- [x] 任务 4：实现 SettingsService（service/settings.go）
  - [x] 定义 SettingsService 接口
  - [x] 定义 SettingsServiceImpl 结构体
  - [x] 实现 GetSettings 方法
  - [x] 实现 UpdateSettings 方法（验证参数、重启定时任务）
  - [x] 实现 ResetToDefault 方法
  - [x] 添加单元测试

- [x] 任务 5：实现 AuthService（service/auth.go）
  - [x] 定义 AuthService 接口
  - [x] 定义 AuthServiceImpl 结构体
  - [x] 定义 Session 结构体（UserID、Username、Role、CreatedAt、ExpiresAt）
  - [x] 实现 Login 方法（生成 SessionID、bcrypt 验证密码）
  - [x] 实现 Logout 方法（删除 Session）
  - [x] 实现 GetSession 方法
  - [x] 实现 DeleteSession 方法
  - [x] 实现 ValidateSession 方法
  - [x] 实现 GetUserByID 方法
  - [x] 实现 ChangePassword 方法
  - [x] 实现 Session 管理（sync.Map）
  - [x] 添加单元测试

- [x] 任务 6：实现 ScanScheduler（service/scan_scheduler.go）
  - [x] 定义 ScanScheduler 接口
  - [x] 定义 ScanSchedulerImpl 结构体
  - [x] 定义 scheduledTask 结构体
  - [x] 实现 Start 方法
  - [x] 实现 Stop 方法
  - [x] 实现 AddSchedule 方法（支持 Cron 和间隔模式）
  - [x] 实现 UpdateSchedule 方法
  - [x] 实现 RemoveSchedule 方法
  - [x] 实现 ToggleSchedule 方法
  - [x] 实现 ListSchedules 方法
  - [x] 实现 createJob 方法（创建扫描任务）
  - [x] 添加单元测试

- [x] 任务 7：实现 ExportService（service/export.go）
  - [x] 定义 ExportService 接口
  - [x] 定义 ExportServiceImpl 结构体
  - [x] 实现 ExportToCSV 方法（支持过滤）
  - [x] 实现 ExportSelectedToCSV 方法
  - [x] 添加 CSV 导出测试

- [x] 任务 8：实现 Session 中间件（middleware/session.go）
  - [x] 定义 SessionAuth 中间件
  - [x] 实现从 Cookie 读取 session_id
  - [x] 实现 Session 验证
  - [x] 实现用户信息注入上下文
  - [x] 添加中间件测试

# Task Dependencies
- [任务 2] depends on [任务 1]
- [任务 3] depends on [任务 1]
- [任务 4] depends on [任务 1]
- [任务 5] depends on [任务 1]
- [任务 6] depends on [任务 1, 任务 3]
- [任务 7] depends on [任务 2]
- [任务 8] depends on [任务 5]
