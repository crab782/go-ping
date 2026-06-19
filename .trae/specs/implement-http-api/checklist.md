# Checklist

## 代码实现检查

- [x] config/config.go 已创建并实现配置加载
- [x] api/middleware/cors.go 已创建并实现 CORS 中间件
- [x] api/handler/auth.go 已创建并实现认证 Handler
- [x] api/handler/device.go 已创建并实现设备 Handler
- [x] api/handler/scan.go 已创建并实现扫描 Handler
- [x] api/handler/settings.go 已创建并实现配置 Handler
- [x] api/handler/schedule.go 已创建并实现定时任务 Handler
- [x] api/router.go 已创建并配置所有路由
- [x] main.go 已更新为 HTTP 服务入口

## 编译检查

- [x] `go build` 编译成功无错误
- [x] 无未使用的导入
- [x] 无类型错误

## 运行检查

- [ ] 服务器可在 8080 端口启动（需要 CGO/GCC 环境）
- [ ] CORS 配置正确响应预检请求
- [ ] 认证 API 端点可访问
- [ ] 设备 API 端点可访问
- [ ] 扫描 API 端点可访问
- [ ] 配置 API 端点可访问
- [ ] 定时任务 API 端点可访问

## API 规范检查

- [x] API 路径与 FRONTEND_API_REFERENCE.md 一致
- [x] 请求参数处理正确
- [x] 响应格式符合规范
- [x] 错误处理返回正确的 HTTP 状态码

## 环境说明

**CGO 依赖**: 项目使用 `gorm.io/driver/sqlite` (基于 go-sqlite3)，需要 CGO 支持。
- Windows 环境需要安装 MinGW 或 TDM-GCC
- 编译命令: `$env:CGO_ENABLED='1'; go build -o wifi-scanner.exe .`
