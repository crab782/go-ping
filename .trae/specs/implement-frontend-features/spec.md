# 前端功能实现规范

## Why
根据模块 F 需求规格，需要在模块 E 前端基础之上实现业务组件和数据交互功能，包括登录认证、扫描进度显示、设备筛选、导出功能等，为用户提供完整的前端界面。

## What Changes
- 增强 API 客户端（添加认证、扫描、设备、配置 API 封装）
- 新增自定义 Hooks（useAuth, useScanProgress, useDeviceFilter）
- 新增业务组件（LoginPage, SearchBar, FilterDropdown, DeviceDetailDialog, ScanProgressBar, ToastContainer）
- 更新现有组件（Header, StatsCard, DeviceCard, DeviceTable, SettingsPanel）
- 实现完整的用户交互流程

## Impact
- **修改文件**: `src/api/client.ts`, `src/hooks/useDevices.ts`
- **新增文件**: `src/hooks/useAuth.ts`, `src/hooks/useScanProgress.ts`, `src/hooks/useDeviceFilter.ts`
- **新增组件**: `src/components/auth/`, `src/components/device/`, `src/components/scan/`
- **更新组件**: Header, StatsCard, DeviceCard, DeviceTable, SettingsPanel

## ADDED Requirements

### Requirement: API 客户端增强
The system SHALL provide comprehensive API methods:
- **authAPI**: login, logout, getCurrentUser
- **deviceAPI**: list, getById, update, delete, export, getHistory
- **scanAPI**: start, getStatus, stop, getProgress, getHistory
- **settingsAPI**: get, update
- **scheduleAPI**: list, create, update, delete, toggle

#### Scenario: API 调用
- **WHEN** 调用 API 方法
- **THEN** 自动携带 Cookie（withCredentials: true）
- **WHEN** 收到 401 响应
- **THEN** 自动登出并跳转到登录页

### Requirement: useAuth Hook
The system SHALL provide authentication management:
- 用户状态管理（user, loading, isAuthenticated）
- 登录方法（login）
- 登出方法（logout）
- 自动检查登录状态

#### Scenario: 登录
- **WHEN** 用户提交登录表单
- **THEN** 调用 login 方法，成功后跳转到首页

#### Scenario: 登出
- **WHEN** 用户点击登出按钮
- **THEN** 调用 logout 方法，清除用户状态并跳转到登录页

### Requirement: useScanProgress Hook
The system SHALL provide scan progress management:
- 定时获取扫描进度（默认 1 秒间隔）
- 手动刷新方法
- 扫描状态判断（isScanning）

#### Scenario: 扫描中
- **WHEN** 扫描正在进行
- **THEN** 每秒自动获取最新进度

### Requirement: useDeviceFilter Hook
The system SHALL provide device filtering:
- 在线状态筛选（online/offline/all）
- 搜索关键词（IP/MAC/厂商/主机名/备注）
- 收藏筛选（favorite）
- 清除筛选方法

#### Scenario: 筛选设备
- **WHEN** 用户选择筛选条件
- **THEN** 实时过滤设备列表

### Requirement: 登录页面
The system SHALL provide LoginPage component:
- 用户名和密码输入框
- 登录按钮和提交状态
- 表单验证
- 成功/失败反馈

#### Scenario: 登录成功
- **WHEN** 用户输入正确凭据
- **THEN** 跳转到首页，显示欢迎提示

#### Scenario: 登录失败
- **WHEN** 用户输入错误凭据
- **THEN** 显示错误提示，允许重试

### Requirement: 搜索和筛选组件
The system SHALL provide SearchBar and FilterDropdown:
- SearchBar: 带清除按钮的搜索框
- FilterDropdown: 在线状态筛选下拉框

#### Scenario: 搜索设备
- **WHEN** 用户输入搜索关键词
- **THEN** 实时过滤设备列表

### Requirement: 设备详情弹窗
The system SHALL provide DeviceDetailDialog:
- 显示设备完整信息
- 支持编辑备注
- 支持切换收藏状态
- 在线状态图标显示

#### Scenario: 查看详情
- **WHEN** 用户点击设备卡片/行
- **THEN** 打开详情弹窗

### Requirement: 扫描进度条
The system SHALL provide ScanProgressBar:
- 显示扫描进度百分比
- 显示已扫描/总 IP 数
- 显示当前 IP 和已发现设备数
- 扫描中动画指示器

#### Scenario: 扫描进度
- **WHEN** 扫描正在进行
- **THEN** 实时显示进度条和详细信息

### Requirement: Toast 容器
The system SHALL provide ToastContainer:
- 统一管理所有 Toast 提示
- 支持 success/destructive 变体
- 自动 5 秒后关闭

#### Scenario: 显示提示
- **WHEN** 调用 toast() 方法
- **THEN** 显示对应类型的提示

### Requirement: 更新 Header 组件
The system SHALL update Header with:
- "开始扫描"按钮
- 用户菜单（显示用户名、角色、登出）
- 扫描状态指示器
- 刷新和设置按钮

#### Scenario: 开始扫描
- **WHEN** 用户点击"开始扫描"按钮
- **THEN** 调用扫描 API

#### Scenario: 用户菜单
- **WHEN** 用户点击用户头像
- **THEN** 显示用户菜单，可点击登出

### Requirement: 更新 StatsCard 组件
The system SHALL update StatsCard with:
- 在线/离线/历史设备统计
- 扫描进度条显示（扫描中时）
- 实时刷新指示器

#### Scenario: 显示统计
- **WHEN** 设备列表加载
- **THEN** 显示在线/离线/总数

### Requirement: 更新设备组件
The system SHALL update DeviceCard and DeviceTable:
- 添加点击事件（打开详情）
- 在线状态图标和颜色
- 悬停效果

#### Scenario: 查看设备详情
- **WHEN** 用户点击设备
- **THEN** 打开详情弹窗

### Requirement: 更新 SettingsPanel 组件
The system SHALL update SettingsPanel with:
- 自动扫描开关
- Cron 表达式输入
- 扫描间隔、IP 范围、超时、并发数配置
- 保存成功反馈

#### Scenario: 保存设置
- **WHEN** 用户修改设置并保存
- **THEN** 调用 API 保存，显示成功提示

## 验收标准
- ✅ 所有新增组件实现
- ✅ 登录功能正常
- ✅ Cookie 自动携带和 401 自动登出
- ✅ 扫描进度实时显示
- ✅ 设备搜索和筛选正常
- ✅ 设备详情查看正常
- ✅ Toast 提示正常工作
- ✅ 响应式布局正常
- ✅ API 交互正常
- ✅ 错误提示友好
