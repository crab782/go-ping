# Checklist

## 代码实现检查

- [x] DeviceService 接口定义完整（6 个方法）
- [x] ListDevices 支持过滤、分页、排序
- [x] GetDeviceDetail 返回完整设备信息和 Ping 历史
- [x] GetDeviceHistory 按 LastSeen 倒序
- [x] UpdateDevice 只允许更新特定字段（备注、收藏）
- [x] DeleteDevice 实现软删除（标记 deleted_at）
- [x] SearchDevices 支持 IP/MAC/厂商模糊匹配
- [x] ScanService 结构体包含进度跟踪器
- [x] ScanOptions 结构体定义正确（IPRange、Timeout、Workers）
- [x] ScanStatus 结构体定义正确（Running、Progress、Found、Total 等）
- [x] StartScan 支持进度回调和实时更新
- [x] GetScanStatus 返回当前扫描状态
- [x] StopScan 取消扫描并清理资源
- [x] GetScanHistory 支持分页
- [x] SettingsService 接口定义完整（3 个方法）
- [x] UpdateSettings 验证参数范围
- [x] UpdateSettings 在 EnableAutoScan 变更时重启定时任务
- [x] AuthService 接口定义完整（7 个方法）
- [x] Session 结构体包含所有字段（UserID、Username、Role、CreatedAt、ExpiresAt）
- [x] Login 使用 bcrypt 验证密码
- [x] Login 生成 UUID 作为 SessionID
- [x] Session 存储在内存中（sync.Map）
- [x] Session 过期时间为 24 小时
- [x] GetSession 检查 Session 是否过期
- [x] ScanScheduler 接口定义完整（7 个方法）
- [x] ScanScheduler 支持 Cron 表达式模式
- [x] ScanScheduler 支持间隔模式（@every Ns）
- [x] AddSchedule 保存到数据库并添加到调度器
- [x] createJob 创建扫描任务
- [x] ExportService 接口定义完整（2 个方法）
- [x] ExportToCSV 支持过滤条件
- [x] CSV 包含所有字段（ID, IP, MAC, Hostname, Vendor, IsOnline, FirstSeen, LastSeen, Notes, IsFavorite, LastLatency, AvgLatency）
- [x] CSV 导出支持中文字符
- [x] SessionAuth 中间件从 Cookie 读取 session_id
- [x] SessionAuth 中间件验证 Session
- [x] SessionAuth 中间件将用户信息注入上下文

## 单元测试检查

- [x] DeviceService 有单元测试（Mock Repository）
- [x] ScanService 有单元测试（Mock Scanner + Repository）
- [x] SettingsService 有单元测试
- [x] AuthService 有单元测试
- [x] ScanScheduler 有单元测试
- [x] ExportService 有单元测试
- [x] Session 中间件有单元测试
- [x] 所有测试通过

## 功能验收检查

- [x] DeviceService 支持所有 CRUD 操作
- [x] ScanService 支持并发控制和进度管理
- [x] 扫描进度实时更新，延迟 < 1s
- [x] 支持取消扫描
- [x] AuthService 支持登录、验证、Session 管理
- [x] Session 过期时间可配置（24 小时）
- [x] ScanScheduler 支持 Cron 表达式和间隔模式
- [x] 自动扫描按时执行
- [x] ExportService 支持 CSV 导出
- [x] CSV 导出支持中文字符
- [x] 配置修改立即生效
- [x] 依赖库正确安装（uuid、bcrypt、cron）

## 代码质量检查

- [x] 代码符合 Go 语言规范
- [x] 无编译错误
- [x] 无 lint 警告
- [x] 错误处理完整
- [x] 线程安全（使用适当的锁机制）
- [x] 资源正确释放（context、cancel 函数等）
- [x] 业务逻辑正确（符合需求文档）
- [ ] ScanScheduler 支持 Cron 表达式和间隔模式
- [ ] 自动扫描按时执行
- [ ] ExportService 支持 CSV 导出
- [ ] CSV 导出支持中文字符
- [ ] 配置修改立即生效
- [ ] 依赖库正确安装（uuid、bcrypt、cron）

## 代码质量检查

- [ ] 代码符合 Go 语言规范
- [ ] 无编译错误
- [ ] 无 lint 警告
- [ ] 错误处理完整
- [ ] 线程安全（使用适当的锁机制）
- [ ] 资源正确释放（context、cancel 函数等）
- [ ] 业务逻辑正确（符合需求文档）
