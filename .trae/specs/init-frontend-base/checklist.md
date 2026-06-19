# 前端基础初始化检查清单

## 项目结构
- [x] apps/web/ 目录创建成功
- [x] src/ 目录结构完整（components, hooks, api, types, lib, pages）
- [x] 配置文件齐全（vite.config.ts, tailwind.config.js, tsconfig.json, components.json）

## 依赖安装
- [x] package.json 包含所有必需依赖
- [x] node_modules 安装完整无错误
- [x] react-router-dom 可用
- [x] @tanstack/react-query 可用
- [x] axios 可用

## Tailwind CSS 配置
- [x] tailwind.config.js 配置正确
- [x] src/index.css 包含 @tailwind 指令
- [x] Tailwind 样式类可以正常使用

## shadcn/ui 组件
- [x] components.json 配置正确
- [x] Button 组件可用
- [x] Card 组件可用
- [x] Dialog 组件可用
- [x] Table 组件可用
- [x] Input 组件可用
- [x] Label 组件可用
- [x] Select 组件可用
- [x] Switch 组件可用
- [x] Progress 组件可用
- [x] Toast 组件可用

## TypeScript 类型定义
- [x] src/types/index.ts 文件存在
- [x] Device 类型定义完整（包含 notes, is_favorite, last_latency, avg_latency）
- [x] User 类型定义完整
- [x] LoginRequest/LoginResponse 类型定义
- [x] Settings 类型定义完整（包含 enable_auto_scan, auto_scan_cron, retention_days, notify_offline）
- [x] ScanProgress 类型定义
- [x] ScanHistory 类型定义
- [x] AutoScanSchedule 类型定义
- [x] DeviceFilters/ScanOptions 类型定义

## 工具函数
- [x] src/lib/utils.ts 文件存在
- [x] cn() 函数实现正确
- [x] formatMAC() 函数实现正确
- [x] formatDate() 函数实现正确
- [x] formatRelativeTime() 函数实现正确
- [x] calculateNetworkRange() 函数实现正确
- [x] getLatencyColor() 函数实现正确
- [x] formatLatency() 函数实现正确

## 自定义组件
- [x] SearchInput 组件实现
- [x] SearchInput 带清除按钮功能
- [x] SearchInput 可以正常搜索

## Toast Hook
- [x] use-toast.ts 文件存在
- [x] useToast Hook 可用
- [x] toast 函数可以显示提示
- [x] 支持 success/destroy 变体
- [x] 自动 5 秒后关闭

## 项目运行
- [x] 开发服务器可以启动（npm run dev）
- [x] 访问 http://localhost:5173 页面正常显示
- [x] TypeScript 编译无错误
- [x] 控制台无报错
