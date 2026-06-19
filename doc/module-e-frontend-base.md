# 模块 E：前端基础（Frontend Base）- 版本 2.0

## 模块概述

**版本**: 2.0  
**最后更新**: 2024-01-15  
**状态**: 待开发

**职责**：搭建前端项目框架，配置基础组件，提供类型定义、工具函数和 UI 组件库

**核心文件**：
```
apps/web/
├── src/
│   ├── lib/
│   │   ├── utils.ts        # 工具函数
│   │   └── auth.ts         # 新增：认证工具
│   ├── types/
│   │   └── index.ts        # 类型定义（含 User、LoginRequest 等）
│   ├── components/
│   │   └── ui/
│   │       ├── button.tsx
│   │       ├── card.tsx
│   │       ├── dialog.tsx
│   │       ├── table.tsx
│   │       ├── input.tsx
│   │       ├── label.tsx
│   │       ├── select.tsx
│   │       ├── switch.tsx
│   │       ├── progress.tsx    # 新增：进度条
│   │       ├── toast.tsx       # 新增：Toast 提示
│   │       └── search-input.tsx # 新增：搜索输入框
│   └── hooks/
│       └── use-toast.ts    # 新增：Toast Hook
├── components.json
├── package.json
├── vite.config.ts
├── tailwind.config.js
└── tsconfig.json
```

**依赖**：无

**可并行开发**：✅ 是（可与后端模块 A、B 并行）

---

## 功能需求 E1：项目初始化

**需求描述**：
使用 Vite 创建 React + TypeScript 项目

**配置要求**：
- Node.js >= 18
- TypeScript >= 5.0
- React 18
- Vite 5

**命令**：
```bash
npm create vite@latest apps/web -- --template react-ts
cd apps/web
npm install
```

---

## 功能需求 E2：依赖安装（增强版）

**核心依赖**：
```json
{
  "dependencies": {
    "react": "^18.2.0",
    "react-dom": "^18.2.0",
    "react-router-dom": "^6.20.0",
    "@tanstack/react-query": "^5.0.0",
    "axios": "^1.6.0",
    "lucide-react": "^0.300.0",
    "class-variance-authority": "^0.7.0",
    "clsx": "^2.0.0",
    "tailwind-merge": "^2.0.0",
    "date-fns": "^3.0.0",
    "zod": "^3.22.0"
  },
  "devDependencies": {
    "typescript": "^5.3.0",
    "vite": "^5.0.0",
    "@types/react": "^18.2.0",
    "@types/react-dom": "^18.2.0",
    "tailwindcss": "^3.4.0",
    "autoprefixer": "^10.4.0",
    "postcss": "^8.4.0"
  }
}
```

**新增依赖说明**：
- `react-router-dom`: 路由管理
- `date-fns`: 日期格式化
- `zod`: 表单验证

---

## 功能需求 E3：shadcn/ui 配置（增强版）

**文件**：`components.json`

**配置内容**：
```json
{
  "$schema": "https://ui.shadcn.com/schema.json",
  "style": "default",
  "rsc": false,
  "tsx": true,
  "tailwind": {
    "config": "tailwind.config.js",
    "css": "src/index.css",
    "baseColor": "slate",
    "cssVariables": true
  },
  "aliases": {
    "components": "@/components",
    "utils": "@/lib/utils"
  }
}
```

**安装组件命令**：
```bash
# 基础组件
npx shadcn-ui@latest add button card dialog table input label select switch

# 新增组件
npx shadcn-ui@latest add progress toast sonner
```

**组件列表**：
- Button - 按钮
- Card - 卡片容器
- Dialog - 对话框/弹窗
- Table - 表格
- Input - 输入框
- Label - 标签
- Select - 选择框
- Switch - 开关
- **Progress** - 进度条（新增）
- **Toast/Sonner** - Toast 提示（新增）

---

## 功能需求 E4：类型定义（增强版）

**文件**：`src/types/index.ts`

### E4.1 基础类型

**类型定义**：
```typescript
// 设备接口
export interface Device {
  id: number
  ip: string
  mac: string
  hostname: string
  vendor: string
  is_online: boolean
  first_seen: string
  last_seen: string
  notes?: string          // 新增：备注
  is_favorite?: boolean   // 新增：是否收藏
  last_latency?: number   // 新增：最后延迟
  avg_latency?: number    // 新增：平均延迟
}

// 配置接口
export interface Settings {
  auto_scan: boolean
  scan_interval: number
  ip_range: string
  ping_timeout: number
  workers: number
  enable_auto_scan?: boolean    // 新增：启用自动扫描
  auto_scan_cron?: string       // 新增：Cron 表达式
  retention_days?: number       // 新增：保留天数
  notify_offline?: boolean      // 新增：离线通知
}

// 扫描状态接口
export interface ScanStatus {
  running: boolean
  progress: number
  found: number
  total: number
  current_ip: string      // 新增：当前 IP
  elapsed_time: string    // 新增：已用时间
  started_at: string
}
```

### E4.2 用户认证类型（新增）

**类型定义**：
```typescript
// 用户接口
export interface User {
  id: number
  username: string
  email?: string
  role: 'admin' | 'user'
  is_active: boolean
  last_login_at?: string
  created_at: string
  updated_at: string
}

// 登录请求
export interface LoginRequest {
  username: string
  password: string
}

// 登录响应
export interface LoginResponse {
  success: boolean
  data: {
    user: User
  }
}

// API 响应通用结构
export interface ApiResponse<T = any> {
  success: boolean
  data?: T
  error?: {
    code: string
    message: string
    details?: any
  }
}
```

### E4.3 扫描进度类型（新增）

**类型定义**：
```typescript
// 扫描进度
export interface ScanProgress {
  total_ips: number
  scanned_ips: number
  found_devices: number
  progress: number        // 0.0 - 1.0
  current_ip: string
  elapsed_time: number    // 毫秒
  is_running: boolean
  start_time: string
}

// 扫描历史
export interface ScanHistory {
  id: number
  started_at: string
  completed_at?: string
  status: 'running' | 'completed' | 'failed'
  ip_range: string
  total_ips: number
  scanned_ips: number
  found_devices: number
  progress: number
  triggered_by: 'manual' | 'auto' | 'schedule'
}

// 自动扫描计划
export interface AutoScanSchedule {
  id: number
  name: string
  is_active: boolean
  ip_range: string
  cron_expression?: string
  interval_seconds?: number
  last_run_at?: string
  next_run_at?: string
  created_at: string
  updated_at: string
}
```

### E4.4 响应类型

**类型定义**：
```typescript
// 设备历史响应
export interface DeviceHistoryResponse {
  success: boolean
  data: {
    devices: Device[]
    total: number
  }
}

// 扫描历史响应
export interface ScanHistoryResponse {
  success: boolean
  data: {
    histories: ScanHistory[]
    total: number
    page: number
    size: number
  }
}

// 自动扫描计划列表响应
export interface ScheduleListResponse {
  success: boolean
  data: {
    schedules: AutoScanSchedule[]
  }
}

// 设备列表响应
export interface DeviceListResponse {
  success: boolean
  data: {
    devices: Device[]
    total: number
    page: number
    size: number
  }
}

// 设备筛选条件
export interface DeviceFilters {
  page?: number
  size?: number
  online?: boolean      // true=在线，false=离线，undefined=全部
  search?: string       // 搜索关键词（IP/MAC/厂商）
  vendor?: string
  is_favorite?: boolean
}

// 扫描选项
export interface ScanOptions {
  ip_range: string
  timeout: number
  workers: number
}
```

---

## 功能需求 E5：工具函数（增强版）

**文件**：`src/lib/utils.ts`

### E5.1 基础工具函数

**实现代码**：
```typescript
import { type ClassValue, clsx } from "clsx"
import { twMerge } from "tailwind-merge"
import { format } from "date-fns"

// 合并 Tailwind 类名
export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs))
}

// 格式化 MAC 地址
export function formatMAC(mac: string): string {
  if (!mac) return ""
  return mac.toLowerCase().replace(/(..)(?=.)/g, "$1:")
}

// 格式化 IP 地址
export function formatIP(ip: string): string {
  return ip
}

// 格式化日期
export function formatDate(date: string | Date): string {
  const d = typeof date === "string" ? new Date(date) : date
  return format(d, "yyyy-MM-dd HH:mm:ss")
}

// 格式化相对时间
export function formatRelativeTime(date: string | Date): string {
  const d = typeof date === "string" ? new Date(date) : date
  const now = new Date()
  const diffMs = now.getTime() - d.getTime()
  const diffSecs = Math.floor(diffMs / 1000)
  const diffMins = Math.floor(diffSecs / 60)
  const diffHours = Math.floor(diffMins / 60)
  const diffDays = Math.floor(diffHours / 24)
  
  if (diffDays > 0) return `${diffDays}天前`
  if (diffHours > 0) return `${diffHours}小时前`
  if (diffMins > 0) return `${diffMins}分钟前`
  return "刚刚"
}

// 计算网段 IP 范围
export function calculateNetworkRange(cidr: string): { start: string; end: string; total: number } {
  const [ip, prefix] = cidr.split("/")
  const prefixNum = parseInt(prefix, 10)
  
  const ipParts = ip.split(".").map(Number)
  const ipNum = ipParts.reduce((acc, part) => (acc << 8) + part, 0)
  
  const mask = ~((1 << (32 - prefixNum)) - 1)
  const networkNum = ipNum & mask
  const broadcastNum = networkNum | ~mask
  
  const numToIP = (num: number) => {
    return [
      (num >>> 24) & 255,
      (num >>> 16) & 255,
      (num >>> 8) & 255,
      num & 255,
    ].join(".")
  }
  
  return {
    start: numToIP(networkNum),
    end: numToIP(broadcastNum),
    total: Math.pow(2, 32 - prefixNum),
  }
}

// 格式化延迟（颜色）
export function getLatencyColor(latency: number): string {
  if (latency <= 10) return "text-green-600"
  if (latency <= 50) return "text-yellow-600"
  return "text-red-600"
}

// 格式化延迟（文本）
export function formatLatency(latency?: number): string {
  if (latency === undefined || latency === 0) return "-"
  return `${latency}ms`
}
```

### E5.2 Cookie 工具函数（可选）

**文件**：`src/lib/cookie.ts`

**功能需求**：
1. Cookie 读取（如果需要）
2. 注意：session_id 是 HttpOnly，JavaScript 无法读取

**实现代码**：
```typescript
// 读取 Cookie（仅用于非 HttpOnly Cookie）
export function getCookie(name: string): string | null {
  const value = `; ${document.cookie}`
  const parts = value.split(`; ${name}=`)
  if (parts.length === 2) {
    return parts.pop()?.split(';').shift() || null
  }
  return null
}

// 注意：session_id 是 HttpOnly Cookie，无法通过 JavaScript 读取
// 浏览器会自动在请求中携带，无需手动处理
```

---

## 功能需求 E6：新增 UI 组件（新增）

### E6.1 Progress 组件

**文件**：`src/components/ui/progress.tsx`

**需求描述**：
显示扫描进度条

**实现代码**：
```typescript
import * as React from "react"
import * as ProgressPrimitive from "@radix-ui/react-progress"
import { cn } from "@/lib/utils"

const Progress = React.forwardRef<
  React.ElementRef<typeof ProgressPrimitive.Root>,
  React.ComponentPropsWithoutRef<typeof ProgressPrimitive.Root>
>(({ className, value, ...props }, ref) => (
  <ProgressPrimitive.Root
    ref={ref}
    className={cn(
      "relative h-4 w-full overflow-hidden rounded-full bg-secondary",
      className
    )}
    {...props}
  >
    <ProgressPrimitive.Indicator
      className="h-full w-full flex-1 bg-primary transition-all"
      style={{ transform: `translateX(-${100 - (value || 0)}%)` }}
    />
  </ProgressPrimitive.Root>
))
Progress.displayName = ProgressPrimitive.Root.displayName

export { Progress }
```

**使用示例**：
```tsx
<Progress value={65} className="w-full" />
// 显示 65% 进度
```

### E6.2 Toast 组件

**文件**：`src/components/ui/toast.tsx`

**需求描述**：
显示操作反馈（成功/错误提示）

**实现代码**：
```typescript
import * as React from "react"
import * as ToastPrimitives from "@radix-ui/react-toast"
import { cva, type VariantProps } from "class-variance-authority"
import { X } from "lucide-react"
import { cn } from "@/lib/utils"

const ToastProvider = ToastPrimitives.Provider

const ToastViewport = React.forwardRef<
  React.ElementRef<typeof ToastPrimitives.Viewport>,
  React.ComponentPropsWithoutRef<typeof ToastPrimitives.Viewport>
>(({ className, ...props }, ref) => (
  <ToastPrimitives.Viewport
    ref={ref}
    className={cn(
      "fixed top-0 z-[100] flex max-h-screen w-full flex-col-reverse p-4 sm:bottom-0 sm:right-0 sm:top-auto sm:flex-col md:max-w-[420px]",
      className
    )}
    {...props}
  />
))
ToastViewport.displayName = ToastPrimitives.Viewport.displayName

const toastVariants = cva(
  "group pointer-events-auto relative flex w-full items-center justify-between space-x-4 overflow-hidden rounded-md border p-6 pr-8 shadow-lg transition-all data-[swipe=cancel]:translate-x-0 data-[swipe=end]:translate-x-[var(--radix-toast-swipe-end-x)] data-[swipe=move]:translate-x-[var(--radix-toast-swipe-move-x)] data-[swipe=move]:transition-none data-[state=open]:animate-in data-[state=closed]:animate-out data-[swipe=end]:animate-out data-[state=closed]:fade-out-80 data-[state=closed]:slide-out-to-right-full data-[state=open]:slide-in-from-top-full data-[state=open]:sm:slide-in-from-bottom-full",
  {
    variants: {
      variant: {
        default: "border bg-background text-foreground",
        destructive:
          "destructive group border-destructive bg-destructive text-destructive-foreground",
        success:
          "border-green-500 bg-green-50 text-green-900",
      },
    },
    defaultVariants: {
      variant: "default",
    },
  }
)

const Toast = React.forwardRef<
  React.ElementRef<typeof ToastPrimitives.Root>,
  React.ComponentPropsWithoutRef<typeof ToastPrimitives.Root> &
    VariantProps<typeof toastVariants>
>(({ className, variant, ...props }, ref) => {
  return (
    <ToastPrimitives.Root
      ref={ref}
      className={cn(toastVariants({ variant }), className)}
      {...props}
    />
  )
})
Toast.displayName = ToastPrimitives.Root.displayName

const ToastAction = React.forwardRef<
  React.ElementRef<typeof ToastPrimitives.Action>,
  React.ComponentPropsWithoutRef<typeof ToastPrimitives.Action>
>(({ className, ...props }, ref) => (
  <ToastPrimitives.Action
    ref={ref}
    className={cn(
      "inline-flex h-8 shrink-0 items-center justify-center rounded-md border bg-transparent px-3 text-sm font-medium ring-offset-background transition-colors hover:bg-secondary focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2 disabled:pointer-events-none disabled:opacity-50 group-[.destructive]:border-muted/40 group-[.destructive]:hover:border-destructive/30 group-[.destructive]:hover:bg-destructive group-[.destructive]:hover:text-destructive-foreground group-[.destructive]:focus:ring-destructive",
      className
    )}
    {...props}
  />
))
ToastAction.displayName = ToastPrimitives.Action.displayName

const ToastClose = React.forwardRef<
  React.ElementRef<typeof ToastPrimitives.Close>,
  React.ComponentPropsWithoutRef<typeof ToastPrimitives.Close>
>(({ className, ...props }, ref) => (
  <ToastPrimitives.Close
    ref={ref}
    className={cn(
      "absolute right-2 top-2 rounded-md p-1 text-foreground/50 opacity-0 transition-opacity hover:text-foreground focus:opacity-100 focus:outline-none focus:ring-2 group-hover:opacity-100 group-[.destructive]:text-red-300 group-[.destructive]:hover:text-red-50 group-[.destructive]:focus:ring-red-400 group-[.destructive]:focus:ring-offset-red-600",
      className
    )}
    toast-close=""
    {...props}
  >
    <X className="h-4 w-4" />
  </ToastPrimitives.Close>
))
ToastClose.displayName = ToastPrimitives.Close.displayName

const ToastTitle = React.forwardRef<
  React.ElementRef<typeof ToastPrimitives.Title>,
  React.ComponentPropsWithoutRef<typeof ToastPrimitives.Title>
>(({ className, ...props }, ref) => (
  <ToastPrimitives.Title
    ref={ref}
    className={cn("text-sm font-semibold", className)}
    {...props}
  />
))
ToastTitle.displayName = ToastPrimitives.Title.displayName

const ToastDescription = React.forwardRef<
  React.ElementRef<typeof ToastPrimitives.Description>,
  React.ComponentPropsWithoutRef<typeof ToastPrimitives.Description>
>(({ className, ...props }, ref) => (
  <ToastPrimitives.Description
    ref={ref}
    className={cn("text-sm opacity-90", className)}
    {...props}
  />
))
ToastDescription.displayName = ToastPrimitives.Description.displayName

type ToastProps = React.ComponentPropsWithoutRef<typeof Toast>

type ToastActionElement = React.ReactElement<typeof ToastAction>

export {
  type ToastProps,
  type ToastActionElement,
  ToastProvider,
  ToastViewport,
  Toast,
  ToastTitle,
  ToastDescription,
  ToastClose,
  ToastAction,
}
```

### E6.3 SearchInput 组件（新增）

**文件**：`src/components/ui/search-input.tsx`

**需求描述**：
带清除按钮的搜索输入框

**实现代码**：
```typescript
import * as React from "react"
import { Search, X } from "lucide-react"
import { cn } from "@/lib/utils"

export interface SearchInputProps
  extends React.InputHTMLAttributes<HTMLInputElement> {
  onClear?: () => void
}

const SearchInput = React.forwardRef<HTMLInputElement, SearchInputProps>(
  ({ className, type, onClear, ...props }, ref) => {
    const [hasValue, setHasValue] = React.useState(false)

    React.useEffect(() => {
      setHasValue(!!props.value)
    }, [props.value])

    const handleClear = () => {
      if (onClear) {
        onClear()
      }
    }

    return (
      <div className="relative">
        <Search className="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
        <input
          type={type}
          className={cn(
            "flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 pl-10 pr-10 text-sm ring-offset-background file:border-0 file:bg-transparent file:text-sm file:font-medium placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50",
            className
          )}
          ref={ref}
          {...props}
        />
        {hasValue && (
          <button
            type="button"
            onClick={handleClear}
            className="absolute right-3 top-1/2 -translate-y-1/2 text-muted-foreground hover:text-foreground"
          >
            <X className="h-4 w-4" />
          </button>
        )}
      </div>
    )
  }
)
SearchInput.displayName = "SearchInput"

export { SearchInput }
```

---

## 功能需求 E7：Toast Hook（新增）

**文件**：`src/hooks/use-toast.ts`

**需求描述**：
提供 Toast 提示的 Hook

**实现代码**：
```typescript
import * as React from "react"

import type { ToastActionElement, ToastProps } from "@/components/ui/toast"

const TOAST_LIMIT = 5
const TOAST_REMOVE_DELAY = 5000

type ToasterToast = ToastProps & {
  id: string
  title?: React.ReactNode
  description?: React.ReactNode
  action?: ToastActionElement
}

const actionTypes = {
  ADD_TOAST: "ADD_TOAST",
  UPDATE_TOAST: "UPDATE_TOAST",
  DISMISS_TOAST: "DISMISS_TOAST",
  REMOVE_TOAST: "REMOVE_TOAST",
} as const

let count = 0

function genId() {
  count = (count + 1) % Number.MAX_VALUE
  return count.toString()
}

type ActionType = typeof actionTypes

type Action =
  | {
      type: ActionType["ADD_TOAST"]
      toast: ToasterToast
    }
  | {
      type: ActionType["UPDATE_TOAST"]
      toast: Partial<ToasterToast>
    }
  | {
      type: ActionType["DISMISS_TOAST"]
      toastId?: ToasterToast["id"]
    }
  | {
      type: ActionType["REMOVE_TOAST"]
      toastId?: ToasterToast["id"]
    }

interface State {
  toasts: ToasterToast[]
}

const toastTimeouts = new Map<string, ReturnType<typeof setTimeout>>()

const addToRemoveQueue = (toastId: string) => {
  if (toastTimeouts.has(toastId)) {
    return
  }

  const timeout = setTimeout(() => {
    toastTimeouts.delete(toastId)
    dispatch({
      type: "REMOVE_TOAST",
      toastId: toastId,
    })
  }, TOAST_REMOVE_DELAY)

  toastTimeouts.set(toastId, timeout)
}

export const reducer = (state: State, action: Action): State => {
  switch (action.type) {
    case "ADD_TOAST":
      return {
        ...state,
        toasts: [action.toast, ...state.toasts].slice(0, TOAST_LIMIT),
      }

    case "UPDATE_TOAST":
      return {
        ...state,
        toasts: state.toasts.map((t) =>
          t.id === action.toast.id ? { ...t, ...action.toast } : t
        ),
      }

    case "DISMISS_TOAST": {
      const { toastId } = action

      if (toastId) {
        addToRemoveQueue(toastId)
      } else {
        state.toasts.forEach((toast) => {
          addToRemoveQueue(toast.id)
        })
      }

      return {
        ...state,
        toasts: state.toasts.map((t) =>
          t.id === toastId || toastId === undefined
            ? {
                ...t,
                open: false,
              }
            : t
        ),
      }
    }
    case "REMOVE_TOAST":
      if (action.toastId === undefined) {
        return {
          ...state,
          toasts: [],
        }
      }
      return {
        ...state,
        toasts: state.toasts.filter((t) => t.id !== action.toastId),
      }
  }
}

const listeners: Array<(state: State) => void> = []

let memoryState: State = { toasts: [] }

function dispatch(action: Action) {
  memoryState = reducer(memoryState, action)
  listeners.forEach((listener) => {
    listener(memoryState)
  })
}

type Toast = Omit<ToasterToast, "id">

function toast({ ...props }: Toast) {
  const id = genId()

  const update = (props: ToasterToast) =>
    dispatch({
      type: "UPDATE_TOAST",
      toast: { ...props, id },
    })
  const dismiss = () => dispatch({ type: "DISMISS_TOAST", toastId: id })

  dispatch({
    type: "ADD_TOAST",
    toast: {
      ...props,
      id,
      open: true,
      onOpenChange: (open) => {
        if (!open) dismiss()
      },
    },
  })

  return {
    id: id,
    dismiss,
    update,
  }
}

function useToast() {
  const [state, setState] = React.useState<State>(memoryState)

  React.useEffect(() => {
    listeners.push(setState)
    return () => {
      const index = listeners.indexOf(setState)
      if (index > -1) {
        listeners.splice(index, 1)
      }
    }
  }, [state])

  return {
    ...state,
    toast,
    dismiss: (toastId?: string) => dispatch({ type: "DISMISS_TOAST", toastId }),
  }
}

export { useToast, toast }
```

---

## 验收标准

- [ ] Vite 项目正常运行
- [ ] shadcn/ui 所有组件可用（包括 Progress、Toast）
- [ ] TypeScript 类型定义完整（包括 User、LoginRequest、ScanProgress）
- [ ] Tailwind CSS 配置正确
- [ ] 开发服务器启动正常
- [ ] 工具函数测试通过（包括认证工具）
- [ ] Toast 组件正常工作
- [ ] Progress 组件正常工作
- [ ] SearchInput 组件正常工作

---

## 开发任务清单

### 任务 E1：项目初始化
- [ ] 创建 Vite + React + TS 项目
- [ ] 配置 package.json
- [ ] 配置 vite.config.ts
- [ ] 配置 tsconfig.json

### 任务 E2：依赖安装
- [ ] 安装 React 相关依赖
- [ ] 安装 TanStack Query
- [ ] 安装 Axios
- [ ] 安装 Tailwind CSS
- [ ] 安装 shadcn/ui
- [ ] 安装 react-router-dom
- [ ] 安装 date-fns
- [ ] 安装 zod

### 任务 E3：shadcn/ui 配置
- [ ] 创建 components.json
- [ ] 运行 shadcn-ui init
- [ ] 安装基础组件（Button, Card, Dialog, Table 等）
- [ ] 安装 Progress 组件
- [ ] 安装 Toast 组件
- [ ] 配置路径别名

### 任务 E4：类型定义增强
- [ ] 更新 src/types/index.ts
- [ ] 添加 User 类型
- [ ] 添加 LoginRequest 类型
- [ ] 添加 LoginResponse 类型
- [ ] 添加 ScanProgress 类型
- [ ] 添加 ScanHistory 类型
- [ ] 添加 AutoScanSchedule 类型
- [ ] 更新 Device 类型（添加新字段）
- [ ] 更新 Settings 类型（添加新字段）

### 任务 E5：工具函数增强
- [ ] 更新 src/lib/utils.ts
- [ ] 实现 cn 函数
- [ ] 实现 formatMAC 函数
- [ ] 实现 formatDate 函数
- [ ] 实现 formatRelativeTime 函数
- [ ] 实现 calculateNetworkRange 函数
- [ ] 实现 getLatencyColor 函数
- [ ] 实现 formatLatency 函数

### 任务 E6：Cookie 工具（可选）
- [ ] 创建 src/lib/cookie.ts
- [ ] 实现 getCookie 函数
- [ ] 添加 HttpOnly Cookie 说明

### 任务 E7：新增 UI 组件
- [ ] 创建 src/components/ui/progress.tsx
- [ ] 实现 Progress 组件
- [ ] 创建 src/components/ui/toast.tsx
- [ ] 实现 Toast 组件
- [ ] 创建 src/components/ui/search-input.tsx
- [ ] 实现 SearchInput 组件

### 任务 E8：Toast Hook（新增）
- [ ] 创建 src/hooks/use-toast.ts
- [ ] 实现 useToast Hook
- [ ] 实现 toast 函数
- [ ] 添加 Toast Provider

---

## 相关文档

- [架构设计文档](../../../.trae/documents/wifi-device-scanner-architecture.md)
- [并行开发计划](../../../.trae/documents/parallel-development-plan.md)
- [功能补充计划](../../../.trae/documents/feature-enhancement-plan.md)
- [模块 F：前端功能](./module-f-frontend-features.md)
- [模块 D：API 层](./module-d-api.md)
