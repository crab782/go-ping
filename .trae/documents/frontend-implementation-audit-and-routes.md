# 前端项目实现审计与路由文档

## 审计目标
1. 检查前端项目是否完整实现模块 E（前端基础）的所有功能
2. 检查前端项目是否完整实现模块 F（前端功能）的所有功能
3. 整理当前前端项目的页面列表和对应路由
4. 识别缺失的功能和组件

## 审计范围

### 模块 E：前端基础（Frontend Base）
参考文档：`d:\go\ping\doc\module-e-frontend-base.md`

**检查项**：
1. 项目初始化
   - [ ] Vite + React + TypeScript 项目
   - [ ] Node.js >= 18, TypeScript >= 5.0, React 18, Vite 5

2. 依赖安装
   - [ ] react, react-dom, react-router-dom
   - [ ] @tanstack/react-query, axios
   - [ ] lucide-react, class-variance-authority, clsx, tailwind-merge
   - [ ] date-fns, zod
   - [ ] tailwindcss, autoprefixer, postcss

3. shadcn/ui 配置
   - [ ] components.json 配置
   - [ ] 基础组件：button, card, dialog, table, input, label, select, switch
   - [ ] 新增组件：progress, toast, sonner

4. 类型定义（src/types/index.ts）
   - [ ] Device（含 notes, is_favorite, last_latency, avg_latency）
   - [ ] User, LoginRequest, LoginResponse
   - [ ] Settings（含 enable_auto_scan, auto_scan_cron, retention_days, notify_offline）
   - [ ] ScanProgress, ScanHistory
   - [ ] AutoScanSchedule
   - [ ] DeviceFilters, ScanOptions

5. 工具函数（src/lib/utils.ts）
   - [ ] cn()
   - [ ] formatMAC()
   - [ ] formatDate()
   - [ ] formatRelativeTime()
   - [ ] calculateNetworkRange()
   - [ ] getLatencyColor()
   - [ ] formatLatency()

6. UI 组件
   - [ ] Progress 组件
   - [ ] Toast 组件
   - [ ] SearchInput 组件

7. Toast Hook（src/hooks/use-toast.ts）
   - [ ] useToast Hook
   - [ ] toast 函数

### 模块 F：前端功能（Frontend Features）
参考文档：`d:\go\ping\doc\module-f-frontend-features.md`

**检查项**：
1. API 客户端（src/api/client.ts）
   - [ ] withCredentials: true
   - [ ] 401 自动登出拦截器
   - [ ] authAPI（login, logout, getCurrentUser）
   - [ ] deviceAPI（list, getById, update, delete, export, getHistory）
   - [ ] scanAPI（start, getStatus, stop, getProgress, getHistory）
   - [ ] settingsAPI（get, update）
   - [ ] scheduleAPI（list, create, update, delete, toggle）

2. Hooks
   - [ ] useAuth（user, loading, isAuthenticated, login, logout）
   - [ ] useScanProgress（progress, loading, refresh, isScanning）
   - [ ] useDeviceFilter（filters, filteredDevices, updateFilters, clearFilters）
   - [ ] useDevices（支持 DeviceFilters 参数）

3. 新增组件
   - [ ] LoginPage（登录页面）
   - [ ] SearchBar（搜索栏）
   - [ ] FilterDropdown（筛选下拉框）
   - [ ] DeviceDetailDialog（设备详情弹窗）
   - [ ] ScanProgressBar（扫描进度条）
   - [ ] ToastContainer（Toast 容器）

4. 更新组件
   - [ ] Header（开始扫描按钮、用户菜单、扫描状态指示器）
   - [ ] StatsCard（进度条显示）
   - [ ] DeviceCard（点击事件）
   - [ ] DeviceTable（点击事件）
   - [ ] SettingsPanel（自动扫描配置、保存反馈）

## 页面和路由审计

### 检查方法
1. 查看 App.tsx 的路由配置
2. 检查 pages/ 或 components/ 目录下的页面组件
3. 识别所有可访问的页面和对应 URL

### 需要整理的信息
对于每个页面：
- 页面名称
- 路由路径（URL）
- 组件文件位置
- 主要功能
- 依赖的 API
- 使用的 Hooks

## 实施步骤

### 步骤 1: 读取模块 E 和模块 F 文档
- 详细阅读两个模块的需求规格
- 提取所有功能清单

### 步骤 2: 检查项目结构
- 查看 apps/web/src/ 目录结构
- 识别所有组件、Hooks、API 文件

### 步骤 3: 逐项核对模块 E 功能
- 检查项目配置
- 检查依赖安装
- 检查类型定义
- 检查工具函数
- 检查 UI 组件
- 检查 Hooks

### 步骤 4: 逐项核对模块 F 功能
- 检查 API 客户端
- 检查 Hooks 实现
- 检查新增组件
- 检查更新组件

### 步骤 5: 分析路由配置
- 读取 App.tsx 的路由配置
- 识别所有页面路由
- 分析页面组件的功能

### 步骤 6: 整理页面文档
创建表格包含：
- 页面名称
- 路由路径
- 组件文件
- 功能描述
- 状态（已实现/部分实现/未实现）

### 步骤 7: 生成审计报告
- 模块 E 实现率统计
- 模块 F 实现率统计
- 缺失功能列表
- 页面和路由完整清单

## 交付物

1. **前端实现审计报告**
   - 模块 E 功能实现检查清单（含完成状态）
   - 模块 F 功能实现检查清单（含完成状态）
   - 实现率统计
   - 缺失功能说明

2. **页面和路由文档**
   - 页面列表（名称、路由、组件位置）
   - 路由配置说明
   - 页面功能描述
   - 页面依赖关系

3. **改进建议**（可选）
   - 缺失功能的实现优先级
   - 代码优化建议

## 时间安排

- 步骤 1-2: 文档和结构分析（15 分钟）
- 步骤 3-4: 功能核对（30 分钟）
- 步骤 5-6: 路由分析和文档整理（20 分钟）
- 步骤 7: 报告生成（10 分钟）

**总计**: 约 75 分钟
