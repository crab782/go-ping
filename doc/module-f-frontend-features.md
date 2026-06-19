# 模块 F：前端功能（Frontend Features）- 版本 2.0

## 模块概述

**版本**: 2.0  
**最后更新**: 2024-01-15  
**状态**: 待开发

**职责**：实现业务组件和数据交互，包括登录、扫描进度、设备筛选、导出等功能

**核心文件**：
```
apps/web/src/
├── components/
│   ├── layout/
│   │   ├── Header.tsx        # 增强：添加开始扫描按钮、用户菜单
│   │   └── Layout.tsx
│   ├── auth/
│   │   └── LoginPage.tsx     # 新增：登录页面
│   ├── device/
│   │   ├── DeviceCard.tsx    # 增强：添加点击事件
│   │   ├── DeviceTable.tsx   # 增强：添加点击事件
│   │   ├── DeviceDetailDialog.tsx # 新增：设备详情弹窗
│   │   ├── SearchBar.tsx     # 新增：搜索栏
│   │   └── FilterDropdown.tsx # 新增：筛选下拉框
│   ├── scan/
│   │   ├── ScanProgressBar.tsx # 新增：扫描进度条
│   │   └── ScanHistory.tsx   # 新增：扫描历史
│   ├── StatsCard.tsx         # 增强：添加进度条
│   ├── SettingsPanel.tsx     # 增强：添加自动扫描配置
│   └── ui/
│       └── ToastContainer.tsx # 新增：Toast 容器
├── hooks/
│   ├── useDevices.ts         # 增强：添加搜索、筛选参数
│   ├── useAuth.ts            # 新增：认证 Hook
│   ├── useScanProgress.ts    # 新增：扫描进度 Hook
│   ├── useToast.ts           # 新增：Toast Hook
│   └── useDeviceFilter.ts    # 新增：设备筛选 Hook
├── api/
│   └── client.ts             # 增强：添加 authAPI、Token 注入
├── App.tsx
└── main.tsx
```

**依赖**：
- 模块 E（基础组件）

**可并行开发**：✅ 是（可与后端模块 C、D 并行）

---

## 功能需求 F1：API 客户端（增强版）

**文件**：`src/api/client.ts`

### F1.1 Axios 实例配置

**功能需求**：
1. baseURL: http://localhost:8080/api
2. timeout: 10000
3. 拦截器：统一错误处理
4. **简化**：浏览器自动携带 Cookie（withCredentials）
5. **新增**：401 自动登出

**实现示例**：
```typescript
import axios, { AxiosError } from 'axios'
import { toast } from '@/hooks/use-toast'

const apiClient = axios.create({
  baseURL: 'http://localhost:8080/api',
  timeout: 10000,
  headers: {
    'Content-Type': 'application/json',
  },
  withCredentials: true, // 自动携带 Cookie
})

// 响应拦截器：统一错误处理
apiClient.interceptors.response.use(
  (response) => {
    return response.data
  },
  (error: AxiosError) => {
    // 401 未授权：自动登出
    if (error.response?.status === 401) {
      toast({
        variant: 'destructive',
        title: '登录已过期',
        description: '请重新登录',
      })
      window.location.href = '/login'
      return Promise.reject(error)
    }
    
    // 其他错误
    if (error.response) {
      const errorData = error.response.data as any
      toast({
        variant: 'destructive',
        title: '操作失败',
        description: errorData?.error?.message || '未知错误',
      })
    }
    
    return Promise.reject(error)
  }
)

export default apiClient
```

### F1.2 API 方法封装（增强版）

**实现代码**：
```typescript
import apiClient from './client'
import type {
  Device,
  DeviceFilters,
  DeviceListResponse,
  LoginRequest,
  LoginResponse,
  User,
  ScanOptions,
  ScanStatus,
  ScanProgress,
  ScanHistory,
  AutoScanSchedule,
  Settings,
  ApiResponse,
} from '@/types'

// 认证 API
export const authAPI = {
  login: (data: LoginRequest) =>
    apiClient.post<ApiResponse<LoginResponse>>('/auth/login', data),
  
  logout: () =>
    apiClient.post<ApiResponse>('/auth/logout'),
  
  getCurrentUser: () =>
    apiClient.get<ApiResponse<{ user: User }>>('/auth/me'),
}

// 注意：浏览器会自动在请求中携带 Cookie（session_id）
// 无需手动设置 Authorization Header

// 设备 API
export const deviceAPI = {
  list: (params: DeviceFilters) =>
    apiClient.get<ApiResponse<DeviceListResponse>>('/devices', { params }),
  
  getById: (id: number) =>
    apiClient.get<ApiResponse<{ device: Device }>>(`/devices/${id}`),
  
  update: (id: number, data: Partial<Device>) =>
    apiClient.put<ApiResponse<{ device: Device }>>(`/devices/${id}`, data),
  
  delete: (id: number) =>
    apiClient.delete<ApiResponse>(`/devices/${id}`),
  
  export: (params: DeviceFilters) =>
    apiClient.get('/devices/export', { 
      params,
      responseType: 'blob',
    }),
  
  getHistory: (limit: number) =>
    apiClient.get<ApiResponse<{ devices: Device[] }>>('/devices/history', { params: { limit } }),
}

// 扫描 API
export const scanAPI = {
  start: (opts: ScanOptions) =>
    apiClient.post<ApiResponse>('/scan/start', opts),
  
  getStatus: () =>
    apiClient.get<ApiResponse<ScanStatus>>('/scan/status'),
  
  stop: () =>
    apiClient.post<ApiResponse>('/scan/stop'),
  
  getProgress: () =>
    apiClient.get<ApiResponse<ScanProgress>>('/scan/progress'),
  
  getHistory: (page: number, size: number) =>
    apiClient.get<ApiResponse<{ histories: ScanHistory[]; total: number }>>('/scan/history', {
      params: { page, size },
    }),
}

// 配置 API
export const settingsAPI = {
  get: () =>
    apiClient.get<ApiResponse<Settings>>('/settings'),
  
  update: (data: Settings) =>
    apiClient.put<ApiResponse>('/settings', data),
}

// 自动扫描计划 API
export const scheduleAPI = {
  list: () =>
    apiClient.get<ApiResponse<{ schedules: AutoScanSchedule[] }>>('/schedules'),
  
  create: (data: Partial<AutoScanSchedule>) =>
    apiClient.post<ApiResponse>('/schedules', data),
  
  update: (id: number, data: Partial<AutoScanSchedule>) =>
    apiClient.put<ApiResponse>(`/schedules/${id}`, data),
  
  delete: (id: number) =>
    apiClient.delete<ApiResponse>(`/schedules/${id}`),
  
  toggle: (id: number, isActive: boolean) =>
    apiClient.post<ApiResponse>(`/schedules/${id}/toggle`, { is_active: isActive }),
}
```

---

## 功能需求 F2：自定义 Hooks（增强版）

### F2.1 useAuth（新增）

**文件**：`src/hooks/useAuth.ts`

**需求描述**：
提供认证管理的 Hook

**实现代码**：
```typescript
import { useState, useEffect, useCallback } from 'react'
import { useNavigate } from 'react-router-dom'
import { authAPI } from '@/api/client'
import type { User, LoginRequest } from '@/types'
import { toast } from './use-toast'

export function useAuth() {
  const [user, setUser] = useState<User | null>(null)
  const [loading, setLoading] = useState(true)
  const navigate = useNavigate()

  // 检查登录状态
  useEffect(() => {
    const checkAuth = async () => {
      try {
        const res = await authAPI.getCurrentUser()
        setUser(res.data.user)
      } catch {
        // 未登录，清除用户状态
        setUser(null)
      } finally {
        setLoading(false)
      }
    }

    checkAuth()
  }, [])

  // 登录
  const login = useCallback(async (data: LoginRequest) => {
    try {
      const res = await authAPI.login(data)
      // Cookie 由浏览器自动保存，无需手动处理
      setUser(res.data.user)
      toast({
        variant: 'success',
        title: '登录成功',
        description: `欢迎回来，${res.data.user.username}`,
      })
      navigate('/')
      return true
    } catch (error: any) {
      toast({
        variant: 'destructive',
        title: '登录失败',
        description: error.response?.data?.error?.message || '用户名或密码错误',
      })
      return false
    }
  }, [navigate])

  // 登出
  const logout = useCallback(async () => {
    try {
      await authAPI.logout()
    } finally {
      setUser(null)
      navigate('/login')
      toast({
        variant: 'success',
        title: '已登出',
      })
    }
  }, [navigate])

  return {
    user,
    loading,
    isAuthenticated: !!user,
    login,
    logout,
  }
}
```

### F2.2 useScanProgress（新增）

**文件**：`src/hooks/useScanProgress.ts`

**需求描述**：
提供扫描进度管理的 Hook

**实现代码**：
```typescript
import { useState, useEffect, useCallback } from 'react'
import { scanAPI } from '@/api/client'
import type { ScanProgress } from '@/types'

export function useScanProgress(refreshInterval: number = 1000) {
  const [progress, setProgress] = useState<ScanProgress | null>(null)
  const [loading, setLoading] = useState(false)

  const fetchProgress = useCallback(async () => {
    try {
      const res = await scanAPI.getProgress()
      setProgress(res.data)
    } catch {
      // 忽略错误
    }
  }, [])

  // 定时获取进度
  useEffect(() => {
    if (!progress?.is_running) return

    const timer = setInterval(fetchProgress, refreshInterval)
    return () => clearInterval(timer)
  }, [progress?.is_running, refreshInterval, fetchProgress])

  // 手动刷新
  const refresh = useCallback(async () => {
    setLoading(true)
    try {
      await fetchProgress()
    } finally {
      setLoading(false)
    }
  }, [fetchProgress])

  return {
    progress,
    loading,
    refresh,
    isScanning: progress?.is_running ?? false,
  }
}
```

### F2.3 useToast（新增）

**文件**：`src/hooks/use-toast.ts`

**需求描述**：
导出 Toast Hook（已在模块 E 中实现）

**实现代码**：
```typescript
// 重新导出模块 E 的 useToast
export { useToast, toast } from '@/components/ui/toast'
```

### F2.4 useDeviceFilter（新增）

**文件**：`src/hooks/useDeviceFilter.ts`

**需求描述**：
提供设备筛选的 Hook

**实现代码**：
```typescript
import { useState, useMemo } from 'react'
import type { Device, DeviceFilters } from '@/types'

export function useDeviceFilter(devices: Device[]) {
  const [filters, setFilters] = useState<DeviceFilters>({
    online: undefined,
    search: '',
    is_favorite: undefined,
  })

  // 筛选设备
  const filteredDevices = useMemo(() => {
    return devices.filter((device) => {
      // 在线状态筛选
      if (filters.online !== undefined) {
        if (filters.online && !device.is_online) return false
        if (!filters.online && device.is_online) return false
      }

      // 搜索关键词
      if (filters.search) {
        const keyword = filters.search.toLowerCase()
        const matchIP = device.ip.toLowerCase().includes(keyword)
        const matchMAC = device.mac.toLowerCase().includes(keyword)
        const matchVendor = device.vendor.toLowerCase().includes(keyword)
        const matchHostname = device.hostname?.toLowerCase().includes(keyword)
        const matchNotes = device.notes?.toLowerCase().includes(keyword)
        
        if (!matchIP && !matchMAC && !matchVendor && !matchHostname && !matchNotes) {
          return false
        }
      }

      // 收藏筛选
      if (filters.is_favorite !== undefined) {
        if (filters.is_favorite && !device.is_favorite) return false
        if (!filters.is_favorite && device.is_favorite) return false
      }

      return true
    })
  }, [devices, filters])

  // 更新筛选条件
  const updateFilters = useCallback((newFilters: Partial<DeviceFilters>) => {
    setFilters((prev) => ({ ...prev, ...newFilters }))
  }, [])

  // 清除筛选
  const clearFilters = useCallback(() => {
    setFilters({
      online: undefined,
      search: '',
      is_favorite: undefined,
    })
  }, [])

  return {
    filters,
    filteredDevices,
    updateFilters,
    clearFilters,
  }
}
```

### F2.5 useDevices（增强版）

**文件**：`src/hooks/useDevices.ts`

**增强内容**：
- 添加搜索参数支持
- 添加筛选参数支持

**实现代码**：
```typescript
import { useQuery } from '@tanstack/react-query'
import { deviceAPI } from '@/api/client'
import type { DeviceFilters, DeviceListResponse } from '@/types'

export function useDevices(filters: DeviceFilters = {}) {
  const query = useQuery<DeviceListResponse>({
    queryKey: ['devices', filters],
    queryFn: () => deviceAPI.list(filters),
    refetchInterval: 30000, // 30 秒自动刷新
    refetchIntervalInBackground: true,
  })

  return {
    devices: query.data?.data?.devices ?? [],
    total: query.data?.data?.total ?? 0,
    page: filters.page ?? 1,
    size: filters.size ?? 20,
    loading: query.isLoading,
    error: query.error,
    refresh: query.refetch,
    isFetching: query.isFetching,
  }
}
```

---

## 功能需求 F3：新增组件

### F3.1 LoginPage（新增）

**文件**：`src/components/auth/LoginPage.tsx`

**需求描述**：
用户登录页面

**实现代码**：
```typescript
import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { useAuth } from '@/hooks/useAuth'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Wifi } from 'lucide-react'

export function LoginPage() {
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [submitting, setSubmitting] = useState(false)
  const { login } = useAuth()
  const navigate = useNavigate()

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    setSubmitting(true)

    try {
      const success = await login({ username, password })
      if (success) {
        navigate('/')
      }
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <div className="min-h-screen flex items-center justify-center bg-gradient-to-br from-blue-50 to-indigo-100">
      <Card className="w-full max-w-md">
        <CardHeader className="text-center">
          <div className="flex justify-center mb-4">
            <Wifi className="h-12 w-12 text-primary" />
          </div>
          <CardTitle className="text-2xl">WiFi 设备检测</CardTitle>
          <CardDescription>请输入账号密码登录</CardDescription>
        </CardHeader>
        <CardContent>
          <form onSubmit={handleSubmit} className="space-y-4">
            <div className="space-y-2">
              <Label htmlFor="username">用户名</Label>
              <Input
                id="username"
                type="text"
                value={username}
                onChange={(e) => setUsername(e.target.value)}
                placeholder="请输入用户名"
                disabled={submitting}
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="password">密码</Label>
              <Input
                id="password"
                type="password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                placeholder="请输入密码"
                disabled={submitting}
              />
            </div>
            <Button type="submit" className="w-full" disabled={submitting}>
              {submitting ? '登录中...' : '登录'}
            </Button>
          </form>
        </CardContent>
      </Card>
    </div>
  )
}
```

### F3.2 SearchBar（新增）

**文件**：`src/components/device/SearchBar.tsx`

**需求描述**：
设备搜索栏

**实现代码**：
```typescript
import { SearchInput } from '@/components/ui/search-input'

interface SearchBarProps {
  value: string
  onChange: (value: string) => void
  onClear: () => void
}

export function SearchBar({ value, onChange, onClear }: SearchBarProps) {
  return (
    <div className="w-full max-w-sm">
      <SearchInput
        placeholder="搜索 IP、MAC、厂商..."
        value={value}
        onChange={(e) => onChange(e.target.value)}
        onClear={onClear}
      />
    </div>
  )
}
```

### F3.3 FilterDropdown（新增）

**文件**：`src/components/device/FilterDropdown.tsx`

**需求描述**：
设备筛选下拉框

**实现代码**：
```typescript
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'

interface FilterDropdownProps {
  value?: boolean
  onChange: (value?: boolean) => void
}

export function FilterDropdown({ value, onChange }: FilterDropdownProps) {
  return (
    <Select
      value={value === undefined ? 'all' : value ? 'online' : 'offline'}
      onValueChange={(val) => {
        if (val === 'all') onChange(undefined)
        else onChange(val === 'online')
      }}
    >
      <SelectTrigger className="w-[150px]">
        <SelectValue placeholder="状态筛选" />
      </SelectTrigger>
      <SelectContent>
        <SelectItem value="all">全部</SelectItem>
        <SelectItem value="online">在线</SelectItem>
        <SelectItem value="offline">离线</SelectItem>
      </SelectContent>
    </Select>
  )
}
```

### F3.4 DeviceDetailDialog（新增）

**文件**：`src/components/device/DeviceDetailDialog.tsx`

**需求描述**：
设备详情弹窗

**实现代码**：
```typescript
import { Dialog, DialogContent, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Button } from '@/components/ui/button'
import { Label } from '@/components/ui/label'
import { Input } from '@/components/ui/input'
import { Switch } from '@/components/ui/switch'
import type { Device } from '@/types'
import { formatDate } from '@/lib/utils'
import { Wifi, WifiOff } from 'lucide-react'

interface DeviceDetailDialogProps {
  device: Device | null
  open: boolean
  onOpenChange: (open: boolean) => void
  onSave: (device: Partial<Device>) => void
}

export function DeviceDetailDialog({ device, open, onOpenChange, onSave }: DeviceDetailDialogProps) {
  if (!device) return null

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-w-2xl">
        <DialogHeader>
          <DialogTitle>设备详情</DialogTitle>
        </DialogHeader>
        <div className="grid gap-4 py-4">
          <div className="grid grid-cols-2 gap-4">
            <div>
              <Label>IP 地址</Label>
              <div className="flex items-center gap-2 mt-1">
                {device.is_online ? (
                  <Wifi className="h-4 w-4 text-green-500" />
                ) : (
                  <WifiOff className="h-4 w-4 text-gray-400" />
                )}
                <span className="font-mono">{device.ip}</span>
              </div>
            </div>
            <div>
              <Label>MAC 地址</Label>
              <div className="font-mono mt-1">{device.mac}</div>
            </div>
            <div>
              <Label>厂商</Label>
              <div className="mt-1">{device.vendor}</div>
            </div>
            <div>
              <Label>主机名</Label>
              <div className="mt-1">{device.hostname || '-'}</div>
            </div>
            <div>
              <Label>首次发现</Label>
              <div className="mt-1">{formatDate(device.first_seen)}</div>
            </div>
            <div>
              <Label>最近在线</Label>
              <div className="mt-1">{formatDate(device.last_seen)}</div>
            </div>
            <div>
              <Label>备注</Label>
              <Input
                defaultValue={device.notes}
                placeholder="添加备注..."
                onBlur={(e) => onSave({ notes: e.target.value })}
              />
            </div>
            <div className="flex items-center justify-between">
              <Label>收藏</Label>
              <Switch
                checked={device.is_favorite}
                onCheckedChange={(checked) => onSave({ is_favorite: checked })}
              />
            </div>
          </div>
        </div>
        <div className="flex justify-end">
          <Button onClick={() => onOpenChange(false)}>关闭</Button>
        </div>
      </DialogContent>
    </Dialog>
  )
}
```

### F3.5 ScanProgressBar（新增）

**文件**：`src/components/scan/ScanProgressBar.tsx`

**需求描述**：
扫描进度条组件

**实现代码**：
```typescript
import { Progress } from '@/components/ui/progress'
import { Loader2 } from 'lucide-react'
import type { ScanProgress } from '@/types'

interface ScanProgressBarProps {
  progress: ScanProgress | null
}

export function ScanProgressBar({ progress }: ScanProgressBarProps) {
  if (!progress?.is_running) return null

  return (
    <div className="space-y-2">
      <div className="flex items-center justify-between text-sm">
        <div className="flex items-center gap-2">
          <Loader2 className="h-4 w-4 animate-spin" />
          <span>扫描中...</span>
        </div>
        <span className="text-muted-foreground">
          {progress.scanned_ips} / {progress.total_ips}
        </span>
      </div>
      <Progress value={progress.progress * 100} className="w-full" />
      <div className="flex items-center justify-between text-xs text-muted-foreground">
        <span>当前 IP: {progress.current_ip}</span>
        <span>已发现：{progress.found_devices}</span>
      </div>
    </div>
  )
}
```

### F3.6 ToastContainer（新增）

**文件**：`src/components/ui/ToastContainer.tsx`

**需求描述**：
Toast 容器组件

**实现代码**：
```typescript
import {
  Toast,
  ToastClose,
  ToastDescription,
  ToastProvider,
  ToastTitle,
  ToastViewport,
} from '@/components/ui/toast'
import { useToast } from '@/hooks/use-toast'

export function ToastContainer() {
  const { toasts } = useToast()

  return (
    <ToastProvider>
      {toasts.map(function ({ id, title, description, action, ...props }) {
        return (
          <Toast key={id} {...props}>
            <div className="grid gap-1">
              {title && <ToastTitle>{title}</ToastTitle>}
              {description && (
                <ToastDescription>{description}</ToastDescription>
              )}
            </div>
            {action}
            <ToastClose />
          </Toast>
        )
      })}
      <ToastViewport />
    </ToastProvider>
  )
}
```

---

## 功能需求 F4：更新组件

### F4.1 Header（增强）

**更新内容**：
- 添加"开始扫描"按钮
- 添加用户菜单（显示用户名、登出按钮）

**实现代码**：
```typescript
import { Button } from '@/components/ui/button'
import { RefreshCw, Settings, Wifi, Play, User } from 'lucide-react'
import { useAuth } from '@/hooks/useAuth'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'

interface HeaderProps {
  onRefresh: () => void
  onSettings: () => void
  onStartScan: () => void
  isScanning?: boolean
}

export function Header({ onRefresh, onSettings, onStartScan, isScanning }: HeaderProps) {
  const { user, logout } = useAuth()

  return (
    <header className="sticky top-0 z-50 w-full border-b bg-background/95 backdrop-blur">
      <div className="flex h-14 items-center justify-between px-4">
        <div className="flex items-center gap-2">
          <Wifi className="h-6 w-6" />
          <h1 className="text-lg font-semibold">WiFi 设备检测</h1>
        </div>
        
        <div className="flex items-center gap-2">
          {isScanning && (
            <span className="text-sm text-muted-foreground">
              扫描中...
            </span>
          )}
          
          <Button variant="outline" size="sm" onClick={onStartScan} disabled={isScanning}>
            <Play className="h-4 w-4 mr-2" />
            开始扫描
          </Button>
          
          <Button variant="outline" size="icon" onClick={onRefresh}>
            <RefreshCw className="h-4 w-4" />
          </Button>
          
          <Button variant="outline" size="icon" onClick={onSettings}>
            <Settings className="h-4 w-4" />
          </Button>
          
          <DropdownMenu>
            <DropdownMenuTrigger asChild>
              <Button variant="ghost" size="icon">
                <User className="h-5 w-5" />
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end">
              <DropdownMenuLabel>
                <div className="flex flex-col space-y-1">
                  <p className="text-sm font-medium">{user?.username}</p>
                  <p className="text-xs text-muted-foreground">{user?.role}</p>
                </div>
              </DropdownMenuLabel>
              <DropdownMenuSeparator />
              <DropdownMenuItem onClick={logout}>登出</DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        </div>
      </div>
    </header>
  )
}
```

### F4.2 StatsCard（增强）

**更新内容**：
- 添加进度条显示

**实现代码**：
```typescript
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Wifi, WifiOff, History, Loader2 } from 'lucide-react'
import { Progress } from '@/components/ui/progress'

interface StatsCardProps {
  online: number
  offline: number
  total: number
  isScanning?: boolean
  progress?: number
}

export function StatsCard({ online, offline, total, isScanning, progress }: StatsCardProps) {
  return (
    <Card>
      <CardHeader>
        <CardTitle>实时统计</CardTitle>
      </CardHeader>
      <CardContent>
        <div className="grid grid-cols-3 gap-4">
          <div className="flex flex-col items-center p-4 bg-green-50 rounded-lg">
            <Wifi className="h-6 w-6 text-green-500 mb-2" />
            <span className="text-2xl font-bold text-green-600">{online}</span>
            <span className="text-sm text-muted-foreground">在线</span>
          </div>
          
          <div className="flex flex-col items-center p-4 bg-gray-50 rounded-lg">
            <WifiOff className="h-6 w-6 text-gray-400 mb-2" />
            <span className="text-2xl font-bold text-gray-600">{offline}</span>
            <span className="text-sm text-muted-foreground">离线</span>
          </div>
          
          <div className="flex flex-col items-center p-4 bg-blue-50 rounded-lg">
            <History className="h-6 w-6 text-blue-500 mb-2" />
            <span className="text-2xl font-bold text-blue-600">{total}</span>
            <span className="text-sm text-muted-foreground">历史</span>
          </div>
        </div>
        
        {isScanning && progress !== undefined && (
          <div className="mt-4 space-y-2">
            <div className="flex items-center gap-2">
              <Loader2 className="h-4 w-4 animate-spin" />
              <span className="text-sm text-muted-foreground">
                扫描进度：{(progress * 100).toFixed(0)}%
              </span>
            </div>
            <Progress value={progress * 100} className="w-full" />
          </div>
        )}
      </CardContent>
    </Card>
  )
}
```

### F4.3 DeviceCard（增强）

**更新内容**：
- 添加点击事件查看详情

**实现代码**：
```typescript
import { Card, CardContent } from '@/components/ui/card'
import { Device } from '@/types'
import { formatDate } from '@/lib/utils'
import { Wifi, WifiOff } from 'lucide-react'

interface DeviceCardProps {
  device: Device
  onClick?: () => void
}

export function DeviceCard({ device, onClick }: DeviceCardProps) {
  return (
    <Card className="mb-3 cursor-pointer hover:shadow-md transition-shadow" onClick={onClick}>
      <CardContent className="p-4">
        <div className="flex items-start justify-between mb-3">
          <div className="flex items-center gap-2">
            {device.is_online ? (
              <Wifi className="h-5 w-5 text-green-500" />
            ) : (
              <WifiOff className="h-5 w-5 text-gray-400" />
            )}
            <h3 className="font-semibold">{device.ip}</h3>
          </div>
          <span className={`text-xs px-2 py-1 rounded ${
            device.is_online ? 'bg-green-100 text-green-800' : 'bg-gray-100 text-gray-600'
          }`}>
            {device.is_online ? '在线' : '离线'}
          </span>
        </div>
        
        <div className="space-y-1 text-sm">
          <div className="flex justify-between">
            <span className="text-muted-foreground">MAC:</span>
            <span className="font-mono">{device.mac}</span>
          </div>
          <div className="flex justify-between">
            <span className="text-muted-foreground">厂商:</span>
            <span>{device.vendor}</span>
          </div>
          {device.hostname && (
            <div className="flex justify-between">
              <span className="text-muted-foreground">主机:</span>
              <span>{device.hostname}</span>
            </div>
          )}
          <div className="flex justify-between">
            <span className="text-muted-foreground">最近:</span>
            <span>{formatDate(device.last_seen)}</span>
          </div>
        </div>
      </CardContent>
    </Card>
  )
}
```

### F4.4 DeviceTable（增强）

**更新内容**：
- 添加点击事件查看详情

**实现代码**：
```typescript
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { Device } from '@/types'
import { formatDate } from '@/lib/utils'
import { Wifi, WifiOff } from 'lucide-react'

interface DeviceTableProps {
  devices: Device[]
  onDeviceClick?: (device: Device) => void
}

export function DeviceTable({ devices, onDeviceClick }: DeviceTableProps) {
  return (
    <Table>
      <TableHeader>
        <TableRow>
          <TableHead>状态</TableHead>
          <TableHead>IP 地址</TableHead>
          <TableHead>MAC 地址</TableHead>
          <TableHead>厂商</TableHead>
          <TableHead>主机名</TableHead>
          <TableHead>首次发现</TableHead>
          <TableHead>最近在线</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        {devices.map((device) => (
          <TableRow
            key={device.id}
            className={`${device.is_online ? 'bg-green-50' : 'bg-gray-50'} cursor-pointer hover:bg-blue-50`}
            onClick={() => onDeviceClick?.(device)}
          >
            <TableCell>
              {device.is_online ? (
                <Wifi className="h-4 w-4 text-green-500" />
              ) : (
                <WifiOff className="h-4 w-4 text-gray-400" />
              )}
            </TableCell>
            <TableCell className="font-medium">{device.ip}</TableCell>
            <TableCell className="font-mono">{device.mac}</TableCell>
            <TableCell>{device.vendor}</TableCell>
            <TableCell>{device.hostname || '-'}</TableCell>
            <TableCell>{formatDate(device.first_seen)}</TableCell>
            <TableCell>{formatDate(device.last_seen)}</TableCell>
          </TableRow>
        ))}
      </TableBody>
    </Table>
  )
}
```

### F4.5 SettingsPanel（增强）

**更新内容**：
- 添加自动扫描配置（Cron 表达式、启用开关）
- 添加保存成功反馈

**实现代码**：
```typescript
import { useState } from 'react'
import { Dialog, DialogContent, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Switch } from '@/components/ui/switch'
import { Settings } from '@/types'
import { toast } from '@/hooks/use-toast'

interface SettingsPanelProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  settings: Settings
  onSave: (settings: Settings) => void
}

export function SettingsPanel({ open, onOpenChange, settings, onSave }: SettingsPanelProps) {
  const [form, setForm] = useState<Settings>(settings)

  const handleSave = () => {
    onSave(form)
    onOpenChange(false)
    toast({
      variant: 'success',
      title: '保存成功',
      description: '设置已更新',
    })
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-w-md">
        <DialogHeader>
          <DialogTitle>扫描设置</DialogTitle>
        </DialogHeader>
        
        <div className="space-y-4 py-4">
          <div className="flex items-center justify-between">
            <Label>自动扫描</Label>
            <Switch
              checked={form.enable_auto_scan}
              onCheckedChange={(checked) => setForm({ ...form, enable_auto_scan: checked })}
            />
          </div>
          
          {form.enable_auto_scan && (
            <div className="space-y-2">
              <Label>Cron 表达式</Label>
              <Input
                value={form.auto_scan_cron || ''}
                onChange={(e) => setForm({ ...form, auto_scan_cron: e.target.value })}
                placeholder="0 */30 * * * *"
              />
              <p className="text-xs text-muted-foreground">
                示例：0 */30 * * * * 表示每 30 分钟
              </p>
            </div>
          )}
          
          <div className="space-y-2">
            <Label>扫描间隔（秒）</Label>
            <Input
              type="number"
              value={form.scan_interval}
              onChange={(e) => setForm({ ...form, scan_interval: parseInt(e.target.value) })}
            />
          </div>
          
          <div className="space-y-2">
            <Label>IP 范围</Label>
            <Input
              value={form.ip_range}
              onChange={(e) => setForm({ ...form, ip_range: e.target.value })}
              placeholder="192.168.1.0/24"
            />
          </div>
          
          <div className="space-y-2">
            <Label>Ping 超时（毫秒）</Label>
            <Input
              type="number"
              value={form.ping_timeout}
              onChange={(e) => setForm({ ...form, ping_timeout: parseInt(e.target.value) })}
            />
          </div>
          
          <div className="space-y-2">
            <Label>并发数</Label>
            <Input
              type="number"
              value={form.workers}
              onChange={(e) => setForm({ ...form, workers: parseInt(e.target.value) })}
            />
          </div>
        </div>
        
        <div className="flex justify-end gap-2">
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            取消
          </Button>
          <Button onClick={handleSave}>
            保存
          </Button>
        </div>
      </DialogContent>
    </Dialog>
  )
}
```

---

## 验收标准

- [ ] 所有新增组件实现
- [ ] 登录功能正常
- [ ] Token 自动注入和刷新
- [ ] 401 自动登出
- [ ] 扫描进度实时显示
- [ ] 设备搜索和筛选正常
- [ ] 设备详情查看正常
- [ ] 导出 CSV 功能正常
- [ ] Toast 提示正常工作
- [ ] 响应式布局正常
- [ ] 自动刷新工作
- [ ] API 交互正常
- [ ] 表单验证正确
- [ ] 错误提示友好
- [ ] 移动端适配良好

---

## 开发任务清单

### 任务 F1：API 客户端增强
- [ ] 更新 src/api/client.ts
- [ ] 配置 withCredentials: true（自动携带 Cookie）
- [ ] 添加 401 自动登出
- [ ] 封装 authAPI
- [ ] 封装 scanAPI（添加 getProgress、getHistory）
- [ ] 封装 scheduleAPI
- [ ] 添加导出 API
- [ ] 移除 Token 注入拦截器

### 任务 F2：新增 Hooks
- [ ] 创建 src/hooks/useAuth.ts
- [ ] 实现 useAuth Hook（移除 Token 检查）
- [ ] 创建 src/hooks/useScanProgress.ts
- [ ] 实现 useScanProgress Hook
- [ ] 创建 src/hooks/useDeviceFilter.ts
- [ ] 实现 useDeviceFilter Hook
- [ ] 更新 useDevices Hook（添加搜索、筛选支持）

### 任务 F3：新增组件
- [ ] 创建 src/components/auth/LoginPage.tsx
- [ ] 实现 LoginPage 组件
- [ ] 创建 src/components/device/SearchBar.tsx
- [ ] 实现 SearchBar 组件
- [ ] 创建 src/components/device/FilterDropdown.tsx
- [ ] 实现 FilterDropdown 组件
- [ ] 创建 src/components/device/DeviceDetailDialog.tsx
- [ ] 实现 DeviceDetailDialog 组件
- [ ] 创建 src/components/scan/ScanProgressBar.tsx
- [ ] 实现 ScanProgressBar 组件
- [ ] 创建 src/components/ui/ToastContainer.tsx
- [ ] 实现 ToastContainer 组件

### 任务 F4：更新组件
- [ ] 更新 src/components/layout/Header.tsx
- [ ] 添加"开始扫描"按钮
- [ ] 添加用户菜单
- [ ] 更新 src/components/StatsCard.tsx
- [ ] 添加进度条显示
- [ ] 更新 src/components/DeviceCard.tsx
- [ ] 添加点击事件
- [ ] 更新 src/components/DeviceTable.tsx
- [ ] 添加点击事件
- [ ] 更新 src/components/SettingsPanel.tsx
- [ ] 添加自动扫描配置
- [ ] 添加保存反馈

---

## 依赖模块

| 模块 | 依赖内容 |
|------|----------|
| 模块 E | UI 组件、类型定义、工具函数 |

---

## 相关文档

- [架构设计文档](../../../.trae/documents/wifi-device-scanner-architecture.md)
- [并行开发计划](../../../.trae/documents/parallel-development-plan.md)
- [功能补充计划](../../../.trae/documents/feature-enhancement-plan.md)
- [模块 E：前端基础](./module-e-frontend-base.md)
- [模块 D：API 层](./module-d-api.md)
