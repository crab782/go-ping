import apiClient from './client';
import type { Device, DeviceFilters, DeviceListResponse } from '@/types';

export const deviceAPI = {
  list: (params: DeviceFilters) =>
    apiClient.get<DeviceListResponse>('/devices', { params }),

  getById: (id: string) =>
    apiClient.get(`/devices/${id}`),

  update: (id: string, data: Partial<Device>) =>
    apiClient.put(`/devices/${id}`, data),

  delete: (id: string) =>
    apiClient.delete(`/devices/${id}`),

  export: (params: DeviceFilters) =>
    apiClient.get('/devices/export', {
      params,
      responseType: 'blob',
    }),

  getHistory: (limit: number) =>
    apiClient.get('/devices/history', { params: { limit } }),
};
