# 模块 A：数据层（Data Layer）规格说明

## Why
需要实现数据持久化层，定义所有数据模型和 Repository 接口，为上层业务提供数据存储和访问能力。这是整个应用的最底层依赖。

## What Changes
- 创建 6 个数据模型：Device, User, Settings, PingResult, ScanHistory, AutoScanSchedule
- 创建对应的 Repository 接口和实现
- 实现 SQLite 数据库连接和自动迁移
- 创建默认 admin 用户和默认配置

## Impact
- 受影响模块：所有上层模块（Service, API, Scanner）
- 数据库文件：data/app.db
- 依赖：GORM, SQLite

## ADDED Requirements

### Requirement: Device 模型
系统 SHALL 定义设备数据结构，包含以下字段：
- ID, IP, MAC, Hostname, Vendor, IsOnline, FirstSeen, LastSeen
- Notes（用户备注）, IsFavorite（是否收藏）
- LastLatency（最后延迟）, AvgLatency（平均延迟）
- CreatedAt, UpdatedAt

**业务规则**:
- IP + MAC 组合唯一
- IsOnline 需要索引优化
- LastSeen 在每次扫描到时更新

### Requirement: User 模型
系统 SHALL 定义用户认证数据结构：
- ID, Username, Password, Email, Role, IsActive
- CreatedAt, UpdatedAt

**业务规则**:
- 用户名唯一，长度 3-20 字符
- 密码使用 bcrypt 加密存储
- 默认创建 admin 用户

### Requirement: PingResult 模型
系统 SHALL 记录每次 Ping 扫描结果：
- ID, DeviceID, IP, Success, LatencyMs, ErrorMessage, ScannedAt
- CreatedAt

**业务规则**:
- 每次 Ping 扫描都记录一条
- 用于统计历史延迟和成功率

### Requirement: ScanHistory 模型
系统 SHALL 记录每次扫描任务执行情况：
- ID, StartedAt, CompletedAt, Status, IPRange
- TotalIPs, ScannedIPs, FoundDevices, Progress
- TriggeredBy, CreatedAt

### Requirement: AutoScanSchedule 模型
系统 SHALL 定义自动扫描计划：
- ID, Name, IsActive, IPRange
- CronExpression, IntervalSeconds
- LastRunAt, NextRunAt
- CreatedAt, UpdatedAt

### Requirement: Settings 模型
系统 SHALL 存储应用配置信息（单例模式）：
- ID（固定为 1）
- AutoScan, ScanInterval, IPRange, PingTimeout, Workers
- EnableAutoScan, AutoScanCron, RetentionDays, NotifyOffline
- CreatedAt, UpdatedAt

### Requirement: Repository 接口
系统 SHALL 定义以下 Repository 接口：
- DeviceRepository: CRUD, 搜索，筛选，批量更新
- UserRepository: CRUD, 按用户名查询
- PingResultRepository: 创建，查询，清理旧数据
- ScanHistoryRepository: CRUD, 查询最新记录
- AutoScanScheduleRepository: CRUD, 查询活跃计划
- SettingsRepository: 获取，更新，初始化

### Requirement: 数据库初始化
系统 SHALL:
- 连接 SQLite 数据库（data/app.db）
- 自动迁移所有模型
- 配置连接池（最大 10 连接，最大空闲 5）
- 创建默认 admin 用户
- 创建默认 Settings 记录

## MODIFIED Requirements
无（这是新增模块）

## REMOVED Requirements
无
