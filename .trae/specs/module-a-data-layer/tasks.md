# 模块 A：数据层开发任务列表

## 任务 1：创建数据模型
- [x] 创建 `models/device.go` - Device 结构体（包含所有字段和索引）
- [x] 创建 `models/user.go` - User 结构体
- [x] 创建 `models/ping_result.go` - PingResult 结构体
- [x] 创建 `models/scan_history.go` - ScanHistory 结构体
- [x] 创建 `models/auto_scan_schedule.go` - AutoScanSchedule 结构体
- [x] 创建 `models/settings.go` - Settings 结构体

## 任务 2：定义 Repository 接口
- [x] 创建 `repository/repository.go` - 定义所有 Repository 接口
- [x] 定义 DeviceRepository 接口（包含 Search、Delete 方法）
- [x] 定义 UserRepository 接口
- [x] 定义 PingResultRepository 接口
- [x] 定义 ScanHistoryRepository 接口
- [x] 定义 AutoScanScheduleRepository 接口
- [x] 定义 SettingsRepository 接口

## 任务 3：实现 DeviceRepository
- [x] 创建 `repository/device.go`
- [x] 实现 Create 方法（IP 唯一性检查）
- [x] 实现 GetByID/GetByIP/GetByMAC 方法
- [x] 实现 List 方法（支持过滤和分页）
- [x] 实现 ListHistory 方法
- [x] 实现 UpdateOnlineStatus 方法
- [x] 实现 BatchUpdateOnline 方法（事务）
- [x] 实现 Search 方法
- [x] 实现 Update 方法
- [x] 实现 Delete 方法

## 任务 4：实现 UserRepository
- [x] 创建 `repository/user.go`
- [x] 实现 Create 方法
- [x] 实现 GetByID 方法
- [x] 实现 GetByUsername 方法
- [x] 实现 Update 方法
- [x] 实现 List 方法

## 任务 5：实现 SettingsRepository
- [x] 创建 `repository/settings.go`
- [x] 实现 Get 方法（单例模式）
- [x] 实现 Update 方法
- [x] 实现 InitDefault 方法

## 任务 6：实现 PingResultRepository
- [x] 创建 `repository/ping_result.go`
- [x] 实现 Create 方法
- [x] 实现 ListByDevice 方法
- [x] 实现 DeleteOlderThan 方法

## 任务 7：实现 ScanHistoryRepository
- [x] 创建 `repository/scan_history.go`
- [x] 实现 Create 方法
- [x] 实现 Update 方法
- [x] 实现 List 方法
- [x] 实现 GetLatest 方法

## 任务 8：实现 AutoScanScheduleRepository
- [x] 创建 `repository/auto_scan_schedule.go`
- [x] 实现 Create 方法
- [x] 实现 Update 方法
- [x] 实现 Delete 方法
- [x] 实现 List 方法
- [x] 实现 GetActive 方法

## 任务 9：实现数据库初始化
- [x] 创建 `database/sqlite.go`
- [x] 实现数据库连接函数
- [x] 实现自动迁移（所有 6 个模型）
- [x] 实现连接池配置
- [x] 实现默认 admin 用户创建
- [x] 实现默认 Settings 记录创建

## 任务 10：验证和测试
- [x] 运行构建检查编译错误
- [x] 验证数据库文件创建成功
- [x] 验证所有表结构正确
- [x] 验证默认 admin 用户存在
- [x] 验证默认 Settings 记录存在

# 任务依赖
- 任务 2 依赖 任务 1
- 任务 3-8 依赖 任务 2
- 任务 9 依赖 任务 1
- 任务 10 依赖 所有任务
