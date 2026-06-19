# 前端补充功能规范

## Why
根据前端审计报告，前端项目缺失 5 项功能，需要补充完善以达到 100% 完成率。这些功能包括自动扫描计划 API 封装、扫描历史页面、User 类型完整字段和 formatIP 工具函数。

## What Changes
- 新增 scheduleAPI 封装（自动扫描计划的 CRUD 操作）
- 新增 ScanHistory 组件（扫描历史页面）
- 补充 User 类型缺失字段（email, is_active, last_login_at, created_at, updated_at）
- 新增 formatIP 工具函数

## Impact
- **新增文件**: `src/api/schedule.ts`, `src/components/scan/ScanHistory.tsx`
- **修改文件**: `src/types/index.ts`, `src/lib/utils.ts`
- **影响模块**: 前端 API 层、类型定义、工具函数

## ADDED Requirements

### Requirement: scheduleAPI 封装
The system SHALL provide scheduleAPI with the following methods:
- `list()` - 获取所有自动扫描计划
- `create(data)` - 创建新的自动扫描计划
- `update(id, data)` - 更新自动扫描计划
- `delete(id)` - 删除自动扫描计划
- `toggle(id, isActive)` - 启用/禁用自动扫描计划

#### Scenario: 管理自动扫描计划
- **WHEN** 用户创建/更新/删除自动扫描计划
- **THEN** 调用对应 API 方法并返回结果

### Requirement: ScanHistory 组件
The system SHALL provide ScanHistory component:
- 显示扫描历史列表
- 包含扫描时间、状态、进度、发现设备数
- 支持分页
- 支持查看扫描详情

#### Scenario: 查看扫描历史
- **WHEN** 用户访问扫描历史页面
- **THEN** 显示历史扫描记录列表

### Requirement: User 类型完整字段
The system SHALL provide complete User type with:
- id: number
- username: string
- email?: string
- role: 'admin' | 'user'
- is_active: boolean
- last_login_at?: string
- created_at: string
- updated_at: string

#### Scenario: 使用 User 类型
- **WHEN** 获取用户信息
- **THEN** 所有字段都有类型定义

### Requirement: formatIP 工具函数
The system SHALL provide formatIP function:
- 输入: IP 地址字符串
- 输出: 格式化后的 IP 地址字符串
- 当前实现为简单返回（可扩展）

#### Scenario: 格式化 IP
- **WHEN** 调用 formatIP(ip)
- **THEN** 返回格式化后的 IP 地址

## 验收标准
- ✅ scheduleAPI 包含所有方法
- ✅ ScanHistory 组件可正常渲染
- ✅ User 类型包含所有字段
- ✅ formatIP 函数可正常调用
- ✅ TypeScript 编译无错误
