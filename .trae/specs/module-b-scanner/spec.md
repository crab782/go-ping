# 模块 B：扫描层（Scanner Layer）Spec

## Why
实现网络探测功能，包括 Ping、ARP、MAC 厂商查询，支持进度回调和实时通知，为 WiFi 设备检测工具提供核心扫描能力。

## What Changes
- 创建 Scanner 接口定义（含进度回调）
- 实现 PingScanner（支持单个 Ping 和批量 Ping）
- 实现 ARPScanner（获取 MAC 地址）
- 实现 OUILookup（MAC 厂商查询）
- 实现 ScanProgressTracker（扫描进度跟踪器）
- 实现网段解析工具函数
- 添加扫描相关类型定义

## Impact
- 影响文件：
  - `scanner/scanner.go` - Scanner 接口定义
  - `scanner/ping.go` - Ping 实现
  - `scanner/arp.go` - ARP 实现
  - `scanner/oui.go` - OUI 查询
  - `scanner/progress.go` - 进度跟踪器（新增）
  - `models/scan_types.go` - 扫描类型定义（新增）
  - `pkg/netutil/interface.go` - 网段解析工具
- 依赖库：
  - github.com/go-ping/ping v1.1.0
  - github.com/mdlayher/arp v1.0.0

## ADDED Requirements

### Requirement: Scanner 接口
系统应提供 Scanner 接口，包含以下方法：
- Ping(ctx, ip, timeout) - 单个 IP Ping 检测
- PingBatch(ctx, ips, workers, callback) - 批量 Ping 检测（支持进度回调）
- GetMAC(ctx, ip) - 获取 MAC 地址
- GetLocalNetwork() - 获取本机网络信息
- ParseCIDR(cidr) - 解析 CIDR 网段

#### Scenario: 进度回调
**WHEN** 执行批量 Ping 扫描时
**THEN** 实时更新扫描进度（当前 IP、已扫描数、发现设备数、延迟）

### Requirement: 扫描进度跟踪器
系统应提供 ScanProgressTracker，支持：
- 多监听器订阅进度更新
- 实时进度通知（延迟 < 100ms）
- 开始/停止/重置操作
- 进度快照获取

### Requirement: ScanResult 和 ScanSummary
系统应定义扫描结果结构体：
- ScanResult - 单个 IP 的扫描结果（IP、在线状态、延迟、MAC、厂商、主机名、扫描时间）
- ScanSummary - 扫描汇总信息（总数、已扫描数、发现数、进度、当前 IP、耗时）

### Requirement: ARP 缓存
系统应实现 ARP 缓存机制：
- 缓存过期时间：5 分钟
- 线程安全（使用 sync.Map）
- 缓存命中率 > 80%

### Requirement: OUI 查询
系统应实现 MAC 厂商查询：
- 使用 IEEE OUI 数据库
- 查询响应时间 < 1ms
- 支持模糊匹配（前 3 字节）

### Requirement: 网段解析
系统应支持 CIDR 格式解析：
- 支持所有 CIDR 格式（/8 - /30）
- 排除网络地址和广播地址
- 生成 IP 列表

## MODIFIED Requirements
无（新增模块）

## REMOVED Requirements
无（新增模块）

## 验收标准
- [ ] Scanner 接口支持进度回调函数
- [ ] Ping 方法返回延迟时间（毫秒）
- [ ] PingBatch 支持并发控制和实时进度通知
- [ ] 扫描进度跟踪器支持多监听器
- [ ] 进度更新延迟 < 100ms
- [ ] ARP 缓存命中率 > 80%
- [ ] OUI 查询响应时间 < 1ms
- [ ] 支持上下文取消
- [ ] 所有方法有单元测试
- [ ] 网段解析支持所有 CIDR 格式（/8 - /30）
