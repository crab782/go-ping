# 前端基础初始化规范

## Why
根据模块 E 需求规格，需要为 WiFi 设备检测项目搭建 React + TypeScript 前端项目框架，配置 shadcn/ui 组件库、类型定义和工具函数，为后续前端功能开发奠定基础。

## What Changes
- 创建基于 Vite 的 React + TypeScript 项目
- 安装和配置 Tailwind CSS、shadcn/ui
- 创建完整的 TypeScript 类型定义
- 实现工具函数和基础 UI 组件
- 配置项目结构和路径别名

## Impact
- **新增目录**: `apps/web/`
- **新增配置**: Vite、Tailwind、TypeScript、shadcn/ui 配置
- **新增类型**: Device、User、Settings、ScanProgress 等
- **新增组件**: Button、Card、Dialog、Progress、Toast 等

## ADDED Requirements

### Requirement: 项目初始化
The system SHALL create a React + TypeScript project using Vite with the following:
- Node.js >= 18
- TypeScript >= 5.0
- React 18
- Vite 5

#### Scenario: 创建项目
- **WHEN** 执行初始化命令
- **THEN** 创建 `apps/web/` 目录，包含完整的 React + TS 项目结构

### Requirement: 依赖安装
The system SHALL install all required dependencies:
- React 生态：react, react-dom, react-router-dom
- 状态管理：@tanstack/react-query
- HTTP 客户端：axios
- UI 组件：shadcn/ui, lucide-react
- 工具库：date-fns, zod, class-variance-authority, clsx, tailwind-merge

#### Scenario: 安装依赖
- **WHEN** 执行 npm install
- **THEN** 所有依赖安装成功，无版本冲突

### Requirement: shadcn/ui 配置
The system SHALL configure shadcn/ui with:
- components.json 配置文件
- Tailwind CSS 集成
- TypeScript 支持
- 路径别名 @/components, @/lib

#### Scenario: 安装组件
- **WHEN** 执行 shadcn-ui add 命令
- **THEN** 组件安装到 src/components/ui/ 目录

### Requirement: 类型定义
The system SHALL provide comprehensive TypeScript types:
- Device - 设备信息（含备注、收藏、延迟字段）
- User - 用户信息
- LoginRequest/LoginResponse - 认证相关
- Settings - 系统配置（含自动扫描字段）
- ScanProgress/ScanHistory - 扫描进度
- AutoScanSchedule - 自动扫描计划
- DeviceFilters - 设备筛选条件

#### Scenario: 使用类型
- **WHEN** 导入类型
- **THEN** 所有类型定义完整且准确

### Requirement: 工具函数
The system SHALL implement utility functions:
- cn() - Tailwind 类名合并
- formatMAC() - MAC 地址格式化
- formatIP() - IP 地址格式化
- formatDate() - 日期格式化
- formatRelativeTime() - 相对时间格式化
- calculateNetworkRange() - 网段计算
- getLatencyColor() - 延迟颜色
- formatLatency() - 延迟格式化

#### Scenario: 使用工具函数
- **WHEN** 调用工具函数
- **THEN** 返回正确格式化的结果

### Requirement: UI 组件
The system SHALL provide UI components:
- 基础组件：Button, Card, Dialog, Table, Input, Label, Select, Switch
- 新增组件：Progress（进度条）, Toast（提示）, SearchInput（搜索框）

#### Scenario: 使用 Progress 组件
- **WHEN** 渲染 `<Progress value={65} />`
- **THEN** 显示 65% 进度条

#### Scenario: 使用 Toast 组件
- **WHEN** 调用 toast({ title: "成功" })
- **THEN** 显示成功提示

### Requirement: Toast Hook
The system SHALL provide useToast hook:
- toast() - 显示提示
- dismiss() - 关闭提示
- 支持 success/destroy 变体
- 自动 5 秒后关闭

#### Scenario: 使用 Toast Hook
- **WHEN** 调用 toast({ title: "操作成功", variant: "success" })
- **THEN** 显示绿色成功提示，5 秒后自动关闭

## 验收标准
- ✅ Vite 项目正常运行
- ✅ shadcn/ui 所有组件可用
- ✅ TypeScript 类型定义完整
- ✅ Tailwind CSS 配置正确
- ✅ 开发服务器启动正常
- ✅ 工具函数测试通过
- ✅ Toast/Progress 组件正常工作
