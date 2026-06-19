# 前端 API 接口文档生成规范

## Why
前端项目已实现多个 API 模块（auth, device, scan, settings, schedule），需要生成一份完整的 API 接口文档作为开发参考，方便前后端联调和接口维护。

## What Changes
- 新增 API 接口文档（包含所有 API 模块的详细说明）
- 包含请求方法、路径、参数、响应格式等信息

## Impact
- **新增文件**: `doc/FRONTEND_API_REFERENCE.md`
- **参考文件**: `apps/web/src/api/*.ts`

## ADDED Requirements

### Requirement: API 接口文档
The system SHALL provide comprehensive API documentation including:
- 所有 API 模块列表
- 每个接口的请求方法、路径、参数
- 请求和响应的数据结构
- 认证方式说明
- 错误处理说明

#### Scenario: 查看接口文档
- **WHEN** 开发者需要了解 API 接口
- **THEN** 可查看文档获取完整的接口信息

## 验收标准
- ✅ 文档包含所有 API 模块
- ✅ 每个接口有详细说明
- ✅ 请求和响应格式清晰
- ✅ 文档格式规范易读
