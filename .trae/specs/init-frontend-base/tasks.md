# 前端基础初始化任务列表

## 任务 1: 创建 Vite + React + TypeScript 项目
- [x] 使用 Vite 创建 React + TypeScript 项目到 apps/web 目录
- [x] 安装基础依赖（react, react-dom, typescript, vite）
- [x] 验证项目可以启动

## 任务 2: 安装项目依赖
- [x] 安装核心依赖：react-router-dom, @tanstack/react-query, axios
- [x] 安装 UI 依赖：lucide-react, class-variance-authority, clsx, tailwind-merge
- [x] 安装工具库：date-fns, zod
- [x] 安装开发依赖：tailwindcss, autoprefixer, postcss

## 任务 3: 配置 Tailwind CSS
- [x] 初始化 Tailwind 配置（tailwind.config.js, postcss.config.js）
- [x] 配置 tailwind.config.js 内容路径
- [x] 更新 src/index.css 添加 Tailwind 指令
- [x] 验证 Tailwind 样式正常工作

## 任务 4: 初始化 shadcn/ui
- [x] 创建 components.json 配置文件
- [x] 运行 shadcn-ui init 完成初始化
- [x] 安装基础组件：button, card, dialog, table, input, label, select, switch
- [x] 安装新增组件：progress, toast, sonner
- [x] 验证组件可以正常导入使用

## 任务 5: 创建类型定义
- [x] 创建 src/types/index.ts
- [x] 实现 Device 类型（含备注、收藏、延迟字段）
- [x] 实现 User、LoginRequest、LoginResponse 类型
- [x] 实现 Settings 类型（含自动扫描字段）
- [x] 实现 ScanProgress、ScanHistory 类型
- [x] 实现 AutoScanSchedule 类型
- [x] 实现 DeviceFilters、ScanOptions 等响应类型

## 任务 6: 实现工具函数
- [x] 创建 src/lib/utils.ts
- [x] 实现 cn() 函数
- [x] 实现 formatMAC() 函数
- [x] 实现 formatDate() 和 formatRelativeTime() 函数
- [x] 实现 calculateNetworkRange() 函数
- [x] 实现 getLatencyColor() 和 formatLatency() 函数

## 任务 7: 创建自定义 UI 组件
- [x] 创建 src/components/ui/search-input.tsx
- [x] 实现 SearchInput 组件（带清除按钮）
- [x] 验证 SearchInput 组件正常工作

## 任务 8: 实现 Toast Hook
- [x] 创建 src/hooks/use-toast.ts
- [x] 实现 useToast Hook
- [x] 实现 toast 函数及状态管理
- [x] 添加 Toast Provider 和 Viewport
- [x] 验证 Toast 提示功能

## 任务 9: 配置项目别名和清理
- [x] 配置 TypeScript 路径别名 @/
- [x] 配置 Vite 路径解析
- [x] 清理默认模板文件
- [x] 创建基础目录结构（hooks, api, lib, pages, components/layout）

## 任务 10: 验证项目
- [x] 启动开发服务器
- [x] 访问 http://localhost:5173 确认页面正常
- [x] 检查 TypeScript 编译无错误
- [x] 验证所有组件和工具函数可用

# 任务依赖
- 任务 2 依赖 任务 1
- 任务 3 依赖 任务 2
- 任务 4 依赖 任务 3
- 任务 5 依赖 任务 4
- 任务 6 依赖 任务 5
- 任务 7 依赖 任务 4
- 任务 8 依赖 任务 4
- 任务 9 依赖 任务 1
- 任务 10 依赖 所有任务
