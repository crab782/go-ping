# 前端功能实现任务列表

## 任务 1: 增强 API 客户端
- [x] 更新 src/api/client.ts
- [x] 配置 withCredentials: true（自动携带 Cookie）
- [x] 添加响应拦截器处理 401 自动登出
- [x] 封装 authAPI（login, logout, getCurrentUser）
- [x] 封装 deviceAPI（list, getById, update, delete, export, getHistory）
- [x] 封装 scanAPI（start, getStatus, stop, getProgress, getHistory）
- [x] 封装 settingsAPI（get, update）
- [x] 封装 scheduleAPI（list, create, update, delete, toggle）

## 任务 2: 新增 Hooks
- [x] 创建 src/hooks/useAuth.ts
- [x] 实现 useAuth Hook（用户状态、登录、登出）
- [x] 创建 src/hooks/useScanProgress.ts
- [x] 实现 useScanProgress Hook（定时获取进度）
- [x] 创建 src/hooks/useDeviceFilter.ts
- [x] 实现 useDeviceFilter Hook（筛选逻辑）
- [x] 更新 useDevices Hook（添加筛选参数支持）

## 任务 3: 新增业务组件
- [x] 创建 src/components/auth/LoginPage.tsx
- [x] 实现 LoginPage 组件（登录表单）
- [x] 创建 src/components/device/SearchBar.tsx
- [x] 实现 SearchBar 组件（搜索框）
- [x] 创建 src/components/device/FilterDropdown.tsx
- [x] 实现 FilterDropdown 组件（状态筛选）
- [x] 创建 src/components/device/DeviceDetailDialog.tsx
- [x] 实现 DeviceDetailDialog 组件（设备详情）
- [x] 创建 src/components/scan/ScanProgressBar.tsx
- [x] 实现 ScanProgressBar 组件（进度条）
- [x] 创建 src/components/ui/ToastContainer.tsx
- [x] 实现 ToastContainer 组件（Toast 容器）

## 任务 4: 更新现有组件
- [x] 更新 src/components/layout/Header.tsx
- [x] 添加"开始扫描"按钮
- [x] 添加用户菜单（用户名、角色、登出）
- [x] 添加扫描状态指示器
- [x] 更新 src/components/StatsCard.tsx
- [x] 添加进度条显示（扫描中时）
- [x] 更新 src/components/DeviceCard.tsx
- [x] 添加点击事件（打开详情）
- [x] 更新 src/components/DeviceTable.tsx
- [x] 添加点击事件（打开详情）
- [x] 更新 src/components/SettingsPanel.tsx
- [x] 添加自动扫描配置（Cron、开关）
- [x] 添加保存成功反馈

## 任务 5: 集成和验证
- [x] 验证所有组件导入路径正确
- [x] 验证 Hooks 正常工作
- [x] 验证 API 调用正常
- [x] 验证 Toast 提示显示
- [x] 验证登录流程
- [x] 验证扫描进度显示
- [x] 验证设备筛选功能
- [x] 验证设备详情弹窗
- [x] 验证设置保存
- [x] 检查 TypeScript 编译无错误

# 任务依赖
- 任务 2 依赖 任务 1
- 任务 3 依赖 任务 1 和 任务 2
- 任务 4 依赖 任务 2 和 任务 3
- 任务 5 依赖 所有任务
