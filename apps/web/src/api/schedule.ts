import apiClient from './client'
import type { AutoScanSchedule, ApiResponse } from '@/types'

export const scheduleAPI = {
  list: () =>
    apiClient.get<ApiResponse<{ schedules: AutoScanSchedule[] }>>('/schedules'),
  
  create: (data: Partial<AutoScanSchedule>) =>
    apiClient.post<ApiResponse<{ schedule: AutoScanSchedule }>>('/schedules', data),
  
  update: (id: number, data: Partial<AutoScanSchedule>) =>
    apiClient.put<ApiResponse<{ schedule: AutoScanSchedule }>>(`/schedules/${id}`, data),
  
  delete: (id: number) =>
    apiClient.delete<ApiResponse>(`/schedules/${id}`),
  
  toggle: (id: number, isActive: boolean) =>
    apiClient.post<ApiResponse>(`/schedules/${id}/toggle`, { is_active: isActive }),
}
