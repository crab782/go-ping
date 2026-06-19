# 前端页面和路由文档

**文档版本**: 1.0  
**最后更新**: 2026-05-26  
**项目**: WiFi 设备检测工具

---

## 🗺️ 路由配置总览

**路由配置文件**: [`apps/web/src/App.tsx`](file://d:\go\ping\apps\web\src\App.tsx)

### 路由结构

```
├── /login              → LoginPage (公开路由)
└── /                   → MainPage (保护路由 - 需登录)
    ├── 设备列表
    ├── 设备统计
    ├── 扫描功能
    └── 设置面板
```

### 路由配置代码

```typescript
function App() {
  return (
    <QueryClientProvider client={queryClient}>
      <Routes>
        <Route path="/login" element={<LoginPage />} />
        <Route
          path="/"
          element={
            <ProtectedRoute>
              <MainPage />
            </ProtectedRoute>
          }
        />
      </Routes>
    </QueryClientProvider>
  );
}
```

---

## 📄 页面列表

| 页面名称 | 路由路径 | 组件文件 | 功能描述 | 认证要求 | 状态 |
|---------|---------|---------|---------|---------|------|
| **登录页** | `/login` | [`src/components/auth/LoginPage.tsx`](file://d:\go\ping\apps\web\src\components\auth\LoginPage.tsx) | 用户登录 | ❌ 无需登录 | ✅ 已实现 |
| **主页** | `/` | [`src/App.tsx`](file://d:\go\ping\apps\web\src\App.tsx#L26-L151) (MainPage) | 设备管理、扫描、统计 | ✅ 需要登录 | ✅ 已实现 |

---

## 🔐 认证路由说明

### ProtectedRoute 组件

**位置**: [`src/App.tsx`](file://d:\go\ping\apps\web\src\App.tsx#L153-L165)

```typescript
function ProtectedRoute({ children }: { children: React.ReactNode }) {
  const { isAuthenticated, loading } = useAuth();

  if (loading) {
    return <div>加载中...</div>;
  }

  if (!isAuthenticated) {
    return <Navigate to="/login" />;
  }

  return <>{children}</>;
}
```

### 路由权限表

| 路由 | 是否需要登录 | 未登录行为 |
|------|-------------|-----------|
| `/login` | ❌ 否 | 可访问 |
| `/` | ✅ 是 | 重定向到 `/login` |

---

## 📊 页面详细功能

### 1. 登录页（LoginPage）

**路由**: `/login`  
**组件**: [`LoginPage.tsx`](file://d:\go\ping\apps\web\src\components\auth\LoginPage.tsx)

#### 功能描述
- 用户名/密码输入表单
- 登录验证
- 登录成功跳转主页
- 错误提示

#### 使用的 Hooks
- `useAuth` - 认证管理

#### 调用的 API
- `authAPI.login()` - 用户登录

#### UI 组件
- Card, CardHeader, CardContent
- Input, Label, Button
- Wifi 图标

---

### 2. 主页（MainPage）

**路由**: `/`  
**组件**: [`App.tsx`](file://d:\go\ping\apps\web\src\App.tsx#L26-L151) (MainPage 函数)

#### 功能描述
主页是一个复合页面，包含以下功能模块：

1. **顶部导航栏（Header）**
   - 应用标题
   - 开始扫描按钮
   - 刷新按钮
   - 设置按钮
   - 用户菜单（显示用户名、登出）

2. **扫描进度条（ScanProgressBar）**
   - 显示当前扫描进度
   - 已扫描 IP 数 / 总 IP 数
   - 当前扫描的 IP
   - 已发现设备数

3. **统计卡片（StatsCard）**
   - 在线设备数
   - 离线设备数
   - 历史设备总数
   - 扫描进度条（扫描中时显示）

4. **搜索和筛选（SearchBar + FilterDropdown）**
   - 搜索框：支持 IP、MAC、厂商搜索
   - 筛选下拉：全部/在线/离线

5. **设备列表**
   - **桌面端**: DeviceTable（表格视图）
   - **移动端**: DeviceCard（卡片视图）
   - 点击设备查看详情

6. **设备详情弹窗（DeviceDetailDialog）**
   - 显示设备详细信息
   - 编辑备注
   - 收藏/取消收藏

7. **设置面板（SettingsPanel）**
   - 自动扫描开关
   - Cron 表达式配置
   - 扫描间隔
   - IP 范围
   - Ping 超时
   - 并发数

#### 使用的 Hooks

| Hook | 用途 | 文件位置 |
|------|------|---------|
| `useAuth` | 认证状态管理 | [`src/hooks/useAuth.ts`](file://d:\go\ping\apps\web\src\hooks\useAuth.ts) |
| `useDevices` | 设备数据获取 | [`src/hooks/useDevices.ts`](file://d:\go\ping\apps\web\src\hooks\useDevices.ts) |
| `useDeviceFilter` | 设备筛选逻辑 | [`src/hooks/useDeviceFilter.ts`](file://d:\go\ping\apps\web\src\hooks\useDeviceFilter.ts) |
| `useScanProgress` | 扫描进度轮询 | [`src/hooks/useScanProgress.ts`](file://d:\go\ping\apps\web\src\hooks\useScanProgress.ts) |

#### 调用的 API

| API | 用途 | 调用时机 |
|-----|------|---------|
| `deviceAPI.list()` | 获取设备列表 | 页面加载、定时刷新 |
| `deviceAPI.update()` | 更新设备信息 | 保存备注/收藏 |
| `scanAPI.start()` | 开始扫描 | 点击开始扫描按钮 |
| `scanAPI.getProgress()` | 获取扫描进度 | 定时轮询（1 秒间隔） |
| `settingsAPI.update()` | 保存设置 | 保存设置面板 |

#### 响应式设计

```typescript
// 桌面端显示表格
<div className="hidden md:block">
  <DeviceTable ... />
</div>

// 移动端显示卡片
<div className="md:hidden">
  {filteredDevices.map((device) => (
    <DeviceCard ... />
  ))}
</div>
```

---

## 🔄 主要功能流程

### 1. 登录流程

```
用户输入账号密码
    ↓
LoginPage 提交表单
    ↓
useAuth.login() 调用
    ↓
authAPI.login() 请求
    ↓
后端验证（设置 HttpOnly Cookie）
    ↓
登录成功 → 跳转到 /
    ↓
显示 Toast 提示
```

### 2. 设备加载流程

```
页面加载
    ↓
useDevices Hook 初始化
    ↓
useQuery 自动执行
    ↓
deviceAPI.list() 请求
    ↓
后端返回设备列表（Cookie 验证）
    ↓
数据缓存到 TanStack Query
    ↓
渲染设备列表
    ↓
每 30 秒自动刷新
```

### 3. 扫描流程

```
用户点击"开始扫描"
    ↓
handleStartScan 调用
    ↓
scanAPI.start() 请求
    ↓
后端启动扫描任务
    ↓
useScanProgress 开始轮询（1 秒间隔）
    ↓
scanAPI.getProgress() 定时请求
    ↓
ScanProgressBar 显示进度
    ↓
扫描完成 → 停止轮询
    ↓
设备列表自动刷新
```

### 4. 设备筛选流程

```
用户输入搜索关键词
    ↓
SearchBar onChange 触发
    ↓
updateFilters({ search: value })
    ↓
useDeviceFilter 重新计算
    ↓
filteredDevices 更新
    ↓
设备列表重新渲染
```

### 5. 认证检查流程

```
应用启动
    ↓
useAuth useEffect 执行
    ↓
authAPI.getCurrentUser() 请求
    ↓
成功 → 设置 user 状态
    ↓
失败 → user = null
    ↓
ProtectedRoute 检查 isAuthenticated
    ↓
未登录 → 重定向到 /login
```

---

## 📁 组件依赖关系

### 页面级组件

```
App.tsx (根组件)
├── QueryClientProvider
│   └── Routes
│       ├── /login → LoginPage
│       └── / → MainPage (ProtectedRoute)
│
MainPage
├── Header
│   ├── DropdownMenu (用户菜单)
│   └── Button (扫描/刷新/设置)
├── ScanProgressBar
│   └── Progress
├── StatsCard
│   └── Progress (扫描中时显示)
├── SearchBar
│   └── SearchInput
├── FilterDropdown
│   └── Select
├── DeviceTable (桌面端)
│   └── Table 组件
├── DeviceCard (移动端)
│   └── Card 组件
├── DeviceDetailDialog
│   ├── Dialog
│   ├── Input (备注)
│   └── Switch (收藏)
├── SettingsPanel
│   ├── Dialog
│   ├── Switch (自动扫描)
│   ├── Input (配置项)
│   └── Button (保存/取消)
└── ToastContainer
    └── Toast Provider
```

---

## 🎣 Hooks 依赖关系

```
useAuth
├── authAPI (login, logout, getCurrentUser)
├── useNavigate (路由跳转)
└── toast (提示)

useDevices
├── useQuery (TanStack Query)
└── deviceAPI.list()

useDeviceFilter
├── useState (筛选条件)
├── useMemo (筛选计算)
└── useCallback (更新函数)

useScanProgress
├── useState (进度状态)
├── useEffect (定时轮询)
├── useCallback (刷新函数)
└── scanAPI.getProgress()
```

---

## 🌐 API 调用汇总

| API 模块 | 端点 | 方法 | 用途 | 调用位置 |
|---------|------|------|------|---------|
| **auth** | `/auth/login` | POST | 用户登录 | `useAuth.login()` |
| | `/auth/logout` | POST | 用户登出 | `useAuth.logout()` |
| | `/auth/me` | GET | 获取当前用户 | `useAuth` 初始化 |
| **devices** | `/devices` | GET | 设备列表 | `useDevices` |
| | `/devices/:id` | PUT | 更新设备 | `handleDeviceSave()` |
| | `/devices/export` | GET | 导出 CSV | 未实现 UI |
| **scan** | `/scan/start` | POST | 开始扫描 | `handleStartScan()` |
| | `/scan/progress` | GET | 获取进度 | `useScanProgress` 轮询 |
| | `/scan/status` | GET | 扫描状态 | 未使用 |
| **settings** | `/settings` | GET | 获取配置 | 未使用 |
| | `/settings` | PUT | 更新配置 | `handleSettingsSave()` |

---

## 🎨 UI 组件库

### shadcn/ui 组件

所有 UI 组件基于 [shadcn/ui](https://ui.shadcn.com) 实现：

| 组件 | 文件位置 | 用途 |
|------|---------|------|
| Button | `@/components/ui/button` | 按钮 |
| Card | `@/components/ui/card` | 卡片容器 |
| Dialog | `@/components/ui/dialog` | 对话框/弹窗 |
| Table | `@/components/ui/table` | 表格 |
| Input | `@/components/ui/input` | 输入框 |
| Label | `@/components/ui/label` | 标签 |
| Select | `@/components/ui/select` | 选择框 |
| Switch | `@/components/ui/switch` | 开关 |
| Progress | `@/components/ui/progress` | 进度条 |
| Toast | `@/components/ui/toast` | Toast 提示 |
| DropdownMenu | `@/components/ui/dropdown-menu` | 下拉菜单 |

---

## 📱 响应式断点

| 断点 | 宽度范围 | 布局 |
|------|---------|------|
| 移动端 | < 768px | 卡片视图 |
| 桌面端 | ≥ 768px | 表格视图 |

---

## 🔧 配置说明

### TanStack Query 配置

**位置**: [`src/main.tsx`](file://d:\go\ping\apps\web\src\main.tsx)

```typescript
const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      retry: 1,
      refetchOnWindowFocus: false,
    },
  },
})
```

### API 客户端配置

**位置**: [`src/api/client.ts`](file://d:\go\ping\apps\web\src\api\client.ts)

```typescript
const apiClient = axios.create({
  baseURL: 'http://localhost:8080/api',
  timeout: 10000,
  withCredentials: true, // 自动携带 Cookie
  headers: {
    'Content-Type': 'application/json',
  },
})
```

---

## 📋 检查清单

### 路由配置
- [x] React Router DOM 配置正确
- [x] 保护路由实现（ProtectedRoute）
- [x] 登录页公开访问
- [x] 主页需要认证
- [x] 未登录自动重定向

### 页面组件
- [x] LoginPage 实现
- [x] MainPage 实现
- [x] 所有子组件实现

### Hooks
- [x] useAuth 认证管理
- [x] useDevices 数据获取
- [x] useDeviceFilter 筛选逻辑
- [x] useScanProgress 进度轮询

### API 调用
- [x] 认证 API 封装
- [x] 设备 API 封装
- [x] 扫描 API 封装
- [x] 配置 API 封装
- [ ] 计划 API 封装（缺失）

---

**文档结束**
