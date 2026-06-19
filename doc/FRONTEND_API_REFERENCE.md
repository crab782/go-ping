# 前端 API 接口参考文档

## 概述

### 基础配置

| 配置项 | 值 | 说明 |
|--------|-----|------|
| **基础 URL** | `http://localhost:8080/api` | 所有 API 请求的基础路径 |
| **超时时间** | `10000ms` (10秒) | 请求超时时间 |
| **认证方式** | Session + Cookie | 使用 HttpOnly Cookie 自动携带认证信息 |
| **内容类型** | `application/json` | 请求/响应数据格式 |

### 认证机制

```typescript
// Axios 实例配置
axios.create({
  baseURL: 'http://localhost:8080/api',
  timeout: 10000,
  withCredentials: true,  // 自动携带 Cookie
  headers: {
    'Content-Type': 'application/json',
  },
});
```

**Cookie 特性**：
- `HttpOnly: true` - 防止 XSS 攻击
- `Path: /` - 所有路径可用
- `Max-Age: 86400` - 24 小时有效期
- `SameSite: Lax` - 防止 CSRF 攻击

### 错误处理机制

| 状态码 | 处理方式 | 说明 |
|--------|----------|------|
| **401** | 自动登出 | 显示"登录已过期"提示，跳转登录页 |
| **其他错误** | Toast 提示 | 显示后端返回的错误信息 |

```typescript
// 响应拦截器处理逻辑
if (error.response?.status === 401) {
  toast({ title: '登录已过期', description: '请重新登录' });
  window.location.href = '/login';
}
```

---

## API 模块

### 1. 认证 API (authAPI)

**文件位置**: `apps/web/src/api/auth.ts`

| 方法 | 路径 | 说明 | 请求参数 | 响应格式 |
|------|------|------|---------|---------|
| POST | `/auth/login` | 用户登录 | `LoginRequest` | `LoginResponse` |
| POST | `/auth/logout` | 用户登出 | 无 | 无 |
| GET | `/auth/me` | 获取当前用户 | 无 | `{ user: User }` |

#### 1.1 用户登录

```http
POST /api/auth/login
Content-Type: application/json

{
  "username": "admin",
  "password": "password123"
}
```

**响应**：
```json
{
  "user": {
    "id": 1,
    "username": "admin",
    "role": "admin",
    "is_active": true
  },
  "success": true,
  "message": "登录成功"
}
```

#### 1.2 用户登出

```http
POST /api/auth/logout
```

**响应**：无数据返回，清除 Session Cookie

#### 1.3 获取当前用户

```http
GET /api/auth/me
```

**响应**：
```json
{
  "user": {
    "id": 1,
    "username": "admin",
    "email": "admin@example.com",
    "role": "admin",
    "is_active": true,
    "last_login_at": "2024-01-15T10:30:00Z",
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-15T10:30:00Z"
  }
}
```

---

### 2. 设备 API (deviceAPI)

**文件位置**: `apps/web/src/api/device.ts`

| 方法 | 路径 | 说明 | 请求参数 | 响应格式 |
|------|------|------|---------|---------|
| GET | `/devices` | 获取设备列表 | `DeviceFilters` | `DeviceListResponse` |
| GET | `/devices/:id` | 获取设备详情 | `id: string` | `Device` |
| PUT | `/devices/:id` | 更新设备信息 | `id, Partial<Device>` | `Device` |
| DELETE | `/devices/:id` | 删除设备 | `id: string` | 无 |
| GET | `/devices/export` | 导出设备 CSV | `DeviceFilters` | `Blob` |
| GET | `/devices/history` | 获取设备历史 | `limit: number` | `Device[]` |

#### 2.1 获取设备列表

```http
GET /api/devices?page=1&size=20&search=192.168&status=online&vendor=Apple
```

**查询参数**：

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `page` | number | 否 | 页码，默认 1 |
| `size` | number | 否 | 每页数量，默认 20 |
| `search` | string | 否 | 搜索关键词（IP/主机名/MAC） |
| `status` | string | 否 | 状态筛选：`all`/`online`/`offline` |
| `online` | boolean | 否 | 是否在线 |
| `vendor` | string | 否 | 厂商筛选 |
| `is_favorite` | boolean | 否 | 是否收藏 |

**响应**：
```json
{
  "devices": [
    {
      "id": "uuid-1",
      "ip": "192.168.1.1",
      "mac": "00:11:22:33:44:55",
      "hostname": "router",
      "vendor": "Cisco",
      "is_online": true,
      "notes": "主路由器",
      "is_favorite": true,
      "first_seen": "2024-01-01T00:00:00Z",
      "last_seen": "2024-01-15T10:30:00Z",
      "created_at": "2024-01-01T00:00:00Z",
      "updated_at": "2024-01-15T10:30:00Z"
    }
  ],
  "total": 100
}
```

#### 2.2 获取设备详情

```http
GET /api/devices/:id
```

**路径参数**：
- `id`: 设备 UUID

**响应**：返回完整的 `Device` 对象

#### 2.3 更新设备信息

```http
PUT /api/devices/:id
Content-Type: application/json

{
  "notes": "这是我的电脑",
  "is_favorite": true
}
```

**可更新字段**：
- `notes` - 备注信息
- `is_favorite` - 是否收藏
- `hostname` - 主机名（可选）

#### 2.4 删除设备

```http
DELETE /api/devices/:id
```

#### 2.5 导出设备 CSV

```http
GET /api/devices/export?status=online
```

**响应**：`Content-Type: text/csv`，返回 CSV 文件 Blob

#### 2.6 获取设备历史

```http
GET /api/devices/history?limit=50
```

**查询参数**：
- `limit`: 返回数量限制

---

### 3. 扫描 API (scanAPI)

**文件位置**: `apps/web/src/api/scan.ts`

| 方法 | 路径 | 说明 | 请求参数 | 响应格式 |
|------|------|------|---------|---------|
| POST | `/scan/start` | 开始扫描 | `ScanOptions` | 无 |
| GET | `/scan/status` | 获取扫描状态 | 无 | `ScanStatus` |
| POST | `/scan/stop` | 停止扫描 | 无 | 无 |
| GET | `/scan/progress` | 获取扫描进度 | 无 | `ScanProgress` |
| GET | `/scan/history` | 获取扫描历史 | `page, size` | `ScanHistory[]` |

#### 3.1 开始扫描

```http
POST /api/scan/start
Content-Type: application/json

{
  "ip_range": "192.168.1.0/24",
  "timeout": 1000,
  "workers": 50
}
```

**请求参数**：

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `ip_range` | string | 否 | 扫描 IP 范围，默认使用系统配置 |
| `timeout` | number | 否 | Ping 超时时间（毫秒） |
| `workers` | number | 否 | 并发工作线程数 |

#### 3.2 获取扫描状态

```http
GET /api/scan/status
```

**响应**：
```json
{
  "status": "scanning",
  "progress": 45.5,
  "message": "正在扫描 192.168.1.100..."
}
```

**状态值**：
- `idle` - 空闲
- `scanning` - 扫描中
- `completed` - 已完成
- `error` - 出错

#### 3.3 停止扫描

```http
POST /api/scan/stop
```

#### 3.4 获取扫描进度

```http
GET /api/scan/progress
```

**响应**：
```json
{
  "is_running": true,
  "status": "scanning",
  "total_ips": 254,
  "scanned_ips": 115,
  "current_ip": "192.168.1.115",
  "found_devices": 12,
  "progress": 45.5,
  "message": "正在扫描 192.168.1.115..."
}
```

#### 3.5 获取扫描历史

```http
GET /api/scan/history?page=1&size=10
```

**查询参数**：
- `page`: 页码
- `size`: 每页数量

**响应**：
```json
[
  {
    "id": "scan-uuid-1",
    "started_at": "2024-01-15T10:00:00Z",
    "completed_at": "2024-01-15T10:05:00Z",
    "progress": 100,
    "status": "completed",
    "devices_found": 25
  }
]
```

---

### 4. 配置 API (settingsAPI)

**文件位置**: `apps/web/src/api/settings.ts`

| 方法 | 路径 | 说明 | 请求参数 | 响应格式 |
|------|------|------|---------|---------|
| GET | `/settings` | 获取系统配置 | 无 | `Settings` |
| PUT | `/settings` | 更新系统配置 | `Settings` | `Settings` |

#### 4.1 获取系统配置

```http
GET /api/settings
```

**响应**：
```json
{
  "id": "settings-1",
  "enable_auto_scan": true,
  "auto_scan_cron": "0 */6 * * *",
  "scan_interval": 300,
  "ip_range": "192.168.1.0/24",
  "ping_timeout": 1000,
  "workers": 50,
  "created_at": "2024-01-01T00:00:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

#### 4.2 更新系统配置

```http
PUT /api/settings
Content-Type: application/json

{
  "enable_auto_scan": true,
  "auto_scan_cron": "0 */4 * * *",
  "ip_range": "192.168.1.0/24",
  "ping_timeout": 2000,
  "workers": 100
}
```

**可配置字段**：

| 字段 | 类型 | 说明 |
|------|------|------|
| `enable_auto_scan` | boolean | 启用自动扫描 |
| `auto_scan_cron` | string | Cron 表达式 |
| `scan_interval` | number | 扫描间隔（秒） |
| `ip_range` | string | 默认扫描 IP 范围 |
| `ping_timeout` | number | Ping 超时时间（毫秒） |
| `workers` | number | 并发工作线程数 |

---

### 5. 计划 API (scheduleAPI)

**文件位置**: `apps/web/src/api/schedule.ts`

| 方法 | 路径 | 说明 | 请求参数 | 响应格式 |
|------|------|------|---------|---------|
| GET | `/schedules` | 获取计划列表 | 无 | `{ schedules: AutoScanSchedule[] }` |
| POST | `/schedules` | 创建计划 | `Partial<AutoScanSchedule>` | `{ schedule: AutoScanSchedule }` |
| PUT | `/schedules/:id` | 更新计划 | `id, Partial<AutoScanSchedule>` | `{ schedule: AutoScanSchedule }` |
| DELETE | `/schedules/:id` | 删除计划 | `id: number` | `ApiResponse` |
| POST | `/schedules/:id/toggle` | 启用/禁用计划 | `id, is_active` | `ApiResponse` |

#### 5.1 获取计划列表

```http
GET /api/schedules
```

**响应**：
```json
{
  "success": true,
  "data": {
    "schedules": [
      {
        "id": "schedule-1",
        "name": "每日凌晨扫描",
        "ip_range": "192.168.1.0/24",
        "cron_expression": "0 2 * * *",
        "enabled": true,
        "is_active": true,
        "last_run": "2024-01-15T02:00:00Z",
        "next_run": "2024-01-16T02:00:00Z",
        "created_at": "2024-01-01T00:00:00Z",
        "updated_at": "2024-01-15T02:00:00Z"
      }
    ]
  }
}
```

#### 5.2 创建计划

```http
POST /api/schedules
Content-Type: application/json

{
  "name": "工作时间扫描",
  "ip_range": "192.168.1.0/24",
  "cron_expression": "0 9,12,18 * * 1-5",
  "enabled": true
}
```

**请求参数**：

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `name` | string | 是 | 计划名称 |
| `ip_range` | string | 是 | 扫描 IP 范围 |
| `cron_expression` | string | 是 | Cron 表达式 |
| `enabled` | boolean | 否 | 是否启用，默认 false |

#### 5.3 更新计划

```http
PUT /api/schedules/:id
Content-Type: application/json

{
  "name": "更新后的计划名",
  "cron_expression": "0 */2 * * *"
}
```

#### 5.4 删除计划

```http
DELETE /api/schedules/:id
```

#### 5.5 启用/禁用计划

```http
POST /api/schedules/:id/toggle
Content-Type: application/json

{
  "is_active": true
}
```

---

## 数据类型

### Device（设备信息）

```typescript
interface Device {
  id: string;           // 设备 UUID
  ip: string;           // IP 地址
  mac: string;          // MAC 地址
  hostname: string;     // 主机名
  vendor: string;       // 设备厂商
  is_online: boolean;   // 是否在线
  notes: string;        // 备注信息
  is_favorite: boolean; // 是否收藏
  first_seen: string;   // 首次发现时间 (ISO 8601)
  last_seen: string;    // 最后发现时间 (ISO 8601)
  created_at: string;   // 创建时间 (ISO 8601)
  updated_at: string;   // 更新时间 (ISO 8601)
}
```

### User（用户信息）

```typescript
interface User {
  id: number;               // 用户 ID
  username: string;         // 用户名
  email?: string;           // 邮箱（可选）
  role: 'admin' | 'user';   // 角色
  is_active: boolean;       // 是否激活
  last_login_at?: string;   // 最后登录时间
  created_at: string;       // 创建时间
  updated_at: string;       // 更新时间
}
```

### Settings（系统配置）

```typescript
interface Settings {
  id: string;                   // 配置 ID
  enable_auto_scan?: boolean;   // 启用自动扫描
  auto_scan_cron?: string;      // 自动扫描 Cron 表达式
  auto_scan?: boolean;          // 自动扫描（旧字段）
  scan_interval: number;        // 扫描间隔（秒）
  ip_range: string;             // 默认 IP 范围
  ping_timeout?: number;        // Ping 超时（毫秒）
  workers?: number;             // 并发工作线程数
  created_at: string;           // 创建时间
  updated_at: string;           // 更新时间
}
```

### ScanProgress（扫描进度）

```typescript
interface ScanProgress {
  is_running: boolean;                          // 是否正在运行
  status?: 'idle' | 'scanning' | 'completed' | 'error';  // 状态
  total_ips?: number;                           // 总 IP 数
  scanned_ips?: number;                         // 已扫描 IP 数
  current_ip?: string;                          // 当前扫描 IP
  found_devices?: number;                       // 已发现设备数
  progress: number;                             // 进度百分比 (0-100)
  message?: string;                             // 状态消息
}
```

### ScanStatus（扫描状态）

```typescript
interface ScanStatus {
  status: 'idle' | 'scanning' | 'completed' | 'error';  // 状态
  progress: number;                                     // 进度百分比
  message?: string;                                     // 状态消息
}
```

### ScanHistory（扫描历史）

```typescript
interface ScanHistory {
  id: string;                               // 历史 ID
  started_at: string;                       // 开始时间
  completed_at?: string;                    // 完成时间
  progress: number;                         // 进度
  status: 'running' | 'completed' | 'failed';  // 状态
  devices_found: number;                    // 发现设备数
}
```

### AutoScanSchedule（自动扫描计划）

```typescript
interface AutoScanSchedule {
  id: string;               // 计划 ID
  name: string;             // 计划名称
  ip_range: string;         // IP 范围
  cron_expression: string;  // Cron 表达式
  enabled: boolean;         // 是否启用
  is_active?: boolean;      // 是否激活
  last_run?: string;        // 最后运行时间
  next_run?: string;        // 下次运行时间
  created_at: string;       // 创建时间
  updated_at: string;       // 更新时间
}
```

### DeviceFilters（设备筛选条件）

```typescript
interface DeviceFilters {
  page?: number;                          // 页码
  size?: number;                          // 每页数量
  search?: string;                        // 搜索关键词
  online?: boolean;                       // 是否在线
  status?: 'all' | 'online' | 'offline';  // 状态筛选
  vendor?: string;                        // 厂商筛选
  is_favorite?: boolean;                  // 是否收藏
}
```

### ScanOptions（扫描选项）

```typescript
interface ScanOptions {
  ip_range?: string;   // IP 范围
  timeout?: number;    // 超时时间（毫秒）
  workers?: number;    // 并发工作线程数
}
```

### ApiResponse（通用 API 响应）

```typescript
interface ApiResponse<T = any> {
  success: boolean;       // 是否成功
  data?: T;               // 响应数据
  error?: {               // 错误信息
    message: string;      // 错误消息
    code?: string;        // 错误代码
  };
}
```

### DeviceListResponse（设备列表响应）

```typescript
interface DeviceListResponse {
  devices: Device[];  // 设备列表
  total: number;      // 总数量
}
```

### PingResult（Ping 结果）

```typescript
interface PingResult {
  id: string;          // 结果 ID
  device_id: string;   // 设备 ID
  success: boolean;    // 是否成功
  latency_ms?: number; // 延迟（毫秒）
  error?: string;      // 错误信息
  created_at: string;  // 创建时间
}
```

---

## 错误处理

### 统一错误响应格式

```json
{
  "success": false,
  "error": {
    "message": "设备不存在",
    "code": "DEVICE_NOT_FOUND"
  }
}
```

### 常见错误码

| HTTP 状态码 | 错误场景 | 处理方式 |
|-------------|----------|----------|
| **400** | 请求参数错误 | Toast 提示错误信息 |
| **401** | 未授权/Session 过期 | 自动跳转登录页 |
| **403** | 权限不足 | Toast 提示 |
| **404** | 资源不存在 | Toast 提示 |
| **500** | 服务器内部错误 | Toast 提示"未知错误" |

### 前端错误处理流程

```
请求发送
    ↓
收到响应
    ↓
┌─ 200 OK → 返回 response.data
│
├─ 401 Unauthorized → Toast 提示 → 跳转登录页
│
└─ 其他错误 → Toast 提示错误信息 → Promise.reject
```

---

## 使用示例

### 在组件中使用 API

```typescript
import { authAPI } from '@/api/auth';
import { deviceAPI } from '@/api/device';
import { scanAPI } from '@/api/scan';

// 登录
const handleLogin = async () => {
  const response = await authAPI.login({
    username: 'admin',
    password: 'password'
  });
  console.log(response.user);
};

// 获取设备列表
const fetchDevices = async () => {
  const response = await deviceAPI.list({
    page: 1,
    size: 20,
    status: 'online'
  });
  console.log(response.devices, response.total);
};

// 开始扫描
const startScan = async () => {
  await scanAPI.start({
    ip_range: '192.168.1.0/24',
    timeout: 1000
  });
};

// 获取扫描进度（轮询）
const pollProgress = setInterval(async () => {
  const progress = await scanAPI.getProgress();
  if (!progress.is_running) {
    clearInterval(pollProgress);
  }
}, 1000);
```

### 配合 TanStack Query 使用

```typescript
import { useQuery, useMutation } from '@tanstack/react-query';
import { deviceAPI } from '@/api/device';

// 查询设备列表
const { data, isLoading } = useQuery({
  queryKey: ['devices', filters],
  queryFn: () => deviceAPI.list(filters),
});

// 更新设备
const updateMutation = useMutation({
  mutationFn: ({ id, data }) => deviceAPI.update(id, data),
  onSuccess: () => {
    queryClient.invalidateQueries({ queryKey: ['devices'] });
  },
});
```

---

## 相关文档

- [认证方案说明](./AUTH_SCHEME.md) - Session + Cookie 认证详细说明
- [项目结构](./PROJECT_STRUCTURE.md) - 项目目录结构
- [模块 D：API 层](./module-d-api.md) - 后端 API 设计

---

*文档生成时间：2024-01-15*
*基于前端 API 文件自动生成*
