# WiFi 设备检测工具 - 开发文档索引

这是 WiFi 设备检测工具项目的完整开发文档集合。

---

## 📁 文档目录

### 核心架构文档

| 文档 | 路径 | 说明 |
|------|------|------|
| 架构设计文档 | `../../.trae/documents/wifi-device-scanner-architecture.md` | 整体架构、技术栈选型、API 设计 |
| 并行开发计划 | `../../.trae/documents/parallel-development-plan.md` | 开发阶段、时间线、团队分工 |

---

### 模块需求规格（6 个独立模块）

#### 后端模块

| 模块 | 文档 | 职责 | 依赖 | 可并行 |
|------|------|------|------|--------|
| **模块 A** | [module-a-data-layer.md](./module-a-data-layer.md) | 数据层<br>数据模型 + Repository | 无 | ✅ |
| **模块 B** | [module-b-scanner.md](./module-b-scanner.md) | 扫描层<br>Ping + ARP + OUI | 无 | ✅ |
| **模块 C** | [module-c-service.md](./module-c-service.md) | 业务层<br>Service 业务逻辑 | A, B | ⚠️ |
| **模块 D** | [module-d-api.md](./module-d-api.md) | API 层<br>HTTP Handler | C | ⚠️ |

#### 前端模块

| 模块 | 文档 | 职责 | 依赖 | 可并行 |
|------|------|------|------|--------|
| **模块 E** | [module-e-frontend-base.md](./module-e-frontend-base.md) | 前端基础<br>项目搭建 + UI 组件 | 无 | ✅ |
| **模块 F** | [module-f-frontend-features.md](./module-f-frontend-features.md) | 前端功能<br>业务组件 + Hooks | E | ✅ |

---

## 🏗️ 开发阶段

### 阶段 1：基础框架（可并行）

**时间**：第 1-2 周

**模块**：
- ✅ 模块 A：数据层
- ✅ 模块 B：扫描层
- ✅ 模块 E：前端基础

**交付物**：
- 数据模型和 Repository 接口
- Scanner 接口和实现
- 前端项目框架和 UI 组件

---

### 阶段 2：业务逻辑（可并行）

**时间**：第 3 周

**模块**：
- ⚠️ 模块 C：业务层（需等待 A、B 完成）
- ⚠️ 模块 F：前端功能（需等待 E 完成）

**交付物**：
- Service 层业务逻辑
- 前端业务组件
- Mock 数据测试

---

### 阶段 3：API 集成

**时间**：第 4 周

**模块**：
- ⚠️ 模块 D：API 层（需等待 C 完成）
- 前后端联调

**交付物**：
- 完整的 REST API
- 前后端集成
- 功能测试

---

## 📊 模块依赖关系

```
模块 A (数据层) ─────┐
                    ├──→ 模块 C (业务层) ──→ 模块 D (API 层)
模块 B (扫描层) ─────┘                          ↑
                                                │
模块 E (前端基础) ──→ 模块 F (前端功能) ─────────┘
                                              (联调)
```

---

## 🎯 快速导航

### 开始开发

1. **阅读架构文档** - 了解整体设计
   - [架构设计文档](../../.trae/documents/wifi-device-scanner-architecture.md)
   - [并行开发计划](../../.trae/documents/parallel-development-plan.md)

2. **选择模块** - 根据分工选择模块
   - 后端开发：模块 A → B → C → D
   - 前端开发：模块 E → F

3. **查看验收标准** - 每个模块都有详细的验收清单

---

### 技术栈参考

#### 后端技术栈

| 组件 | 技术 | 版本 |
|------|------|------|
| Web 框架 | Gin | v1.9.1 |
| ORM | GORM | v1.25.5 |
| 数据库 | SQLite | - |
| Ping | go-ping/ping | v1.1.0 |
| ARP | mdlayher/arp | v1.0.0 |

#### 前端技术栈

| 组件 | 技术 | 版本 |
|------|------|------|
| 框架 | React | 18.2.0 |
| 构建工具 | Vite | 5.0.0 |
| 语言 | TypeScript | 5.3.0 |
| UI 组件 | shadcn/ui | latest |
| 样式 | Tailwind CSS | 3.4.0 |

---

## 📝 文档维护

### 版本历史

| 版本 | 日期 | 修改内容 |
|------|------|----------|
| 1.0 | 2024-01-15 | 初始版本，包含 6 个模块详细需求 |
| 2.0 | 2024-01-15 | 功能增强版：<br>- 新增用户认证（JWT）<br>- 新增扫描进度显示<br>- 新增设备搜索和筛选<br>- 新增自动扫描调度<br>- 新增 CSV 导出<br>- 新增 Toast 提示<br>- 完善数据库设计（6 个表） |

### 文档更新流程

1. 修改对应模块文档
2. 更新版本历史
3. 通知相关开发人员

---

## 🔗 相关链接

- [Gin 文档](https://gin-gonic.com/docs/)
- [GORM 文档](https://gorm.io/docs/)
- [React 文档](https://react.dev/)
- [shadcn/ui 文档](https://ui.shadcn.com/)
- [TanStack Query 文档](https://tanstack.com/query)

---

## 📞 联系方式

如有问题，请参考对应模块文档或联系开发团队。
