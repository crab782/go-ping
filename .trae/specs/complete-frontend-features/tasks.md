# 前端补充功能任务列表

## 任务 1: 添加 scheduleAPI 封装
- [ ] 创建 src/api/schedule.ts 文件
- [ ] 实现 list() 方法 - 获取所有自动扫描计划
- [ ] 实现 create(data) 方法 - 创建自动扫描计划
- [ ] 实现 update(id, data) 方法 - 更新自动扫描计划
- [ ] 实现 delete(id) 方法 - 删除自动扫描计划
- [ ] 实现 toggle(id, isActive) 方法 - 启用/禁用计划
- [ ] 导出 scheduleAPI 对象

## 任务 2: 创建扫描历史组件
- [ ] 创建 src/components/scan/ScanHistory.tsx 文件
- [ ] 实现 ScanHistory 组件结构
- [ ] 添加扫描历史列表展示
- [ ] 显示扫描时间、状态、进度、发现设备数
- [ ] 添加分页功能
- [ ] 使用 Table 组件展示数据
- [ ] 添加样式和响应式设计

## 任务 3: 补充 User 类型字段
- [ ] 更新 src/types/index.ts 中的 User 类型
- [ ] 添加 email?: string 字段
- [ ] 添加 is_active: boolean 字段
- [ ] 添加 last_login_at?: string 字段
- [ ] 添加 created_at: string 字段
- [ ] 添加 updated_at: string 字段

## 任务 4: 添加 formatIP 工具函数
- [ ] 更新 src/lib/utils.ts 文件
- [ ] 实现 formatIP(ip: string): string 函数
- [ ] 添加函数注释说明
- [ ] 导出函数

## 任务 5: 验证和测试
- [ ] 检查 TypeScript 编译无错误
- [ ] 验证 scheduleAPI 导入正常
- [ ] 验证 ScanHistory 组件渲染正常
- [ ] 验证 User 类型完整
- [ ] 验证 formatIP 函数可用

# 任务依赖
- 任务 5 依赖 任务 1, 2, 3, 4
