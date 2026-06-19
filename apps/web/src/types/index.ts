// 设备信息
export interface Device {
  id: string;
  ip: string;
  mac: string;
  hostname: string;
  vendor: string;
  is_online: boolean;
  notes: string;
  is_favorite: boolean;
  first_seen: string;
  last_seen: string;
  created_at: string;
  updated_at: string;
}

// 用户信息
export interface User {
  id: number;
  username: string;
  email?: string;
  role: 'admin' | 'user';
  is_active: boolean;
  last_login_at?: string;
  created_at: string;
  updated_at: string;
}

// 登录请求
export interface LoginRequest {
  username: string;
  password: string;
}

// 登录响应
export interface LoginResponse {
  user: User;
  success: boolean;
  message?: string;
}

// 系统配置
export interface Settings {
  id: string;
  enable_auto_scan?: boolean;
  auto_scan_cron?: string;
  auto_scan?: boolean;
  scan_interval: number;
  ip_range: string;
  ping_timeout?: number;
  workers?: number;
  created_at: string;
  updated_at: string;
}

// 扫描进度
export interface ScanProgress {
  is_running: boolean;
  status?: 'idle' | 'scanning' | 'completed' | 'error';
  total_ips?: number;
  scanned_ips?: number;
  current_ip?: string;
  found_devices?: number;
  progress: number;
  message?: string;
}

// 扫描状态
export interface ScanStatus {
  status: 'idle' | 'scanning' | 'completed' | 'error';
  progress: number;
  message?: string;
}

// 扫描历史
export interface ScanHistory {
  id: string;
  started_at: string;
  completed_at?: string;
  progress: number;
  status: 'running' | 'completed' | 'failed';
  devices_found: number;
}

// 自动扫描计划
export interface AutoScanSchedule {
  id: string;
  name: string;
  ip_range: string;
  cron_expression: string;
  enabled: boolean;
  is_active?: boolean;
  last_run?: string;
  next_run?: string;
  created_at: string;
  updated_at: string;
}

// 设备筛选条件
export interface DeviceFilters {
  page?: number;
  size?: number;
  search?: string;
  online?: boolean;
  status?: 'all' | 'online' | 'offline';
  vendor?: string;
  is_favorite?: boolean;
}

// 扫描选项
export interface ScanOptions {
  ip_range?: string;
  timeout?: number;
  workers?: number;
}

// API 响应
export interface ApiResponse<T = any> {
  success: boolean;
  data?: T;
  error?: {
    message: string;
    code?: string;
  };
}

// 设备列表响应
export interface DeviceListResponse {
  devices: Device[];
  total: number;
}

// Ping 结果
export interface PingResult {
  id: string;
  device_id: string;
  success: boolean;
  latency_ms?: number;
  error?: string;
  created_at: string;
}
