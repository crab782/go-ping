import { useState, useMemo, useCallback } from 'react';
import type { Device, DeviceFilters } from '@/types';

export function useDeviceFilter(devices: Device[]) {
  const [filters, setFilters] = useState<DeviceFilters>({
    online: undefined,
    search: '',
    is_favorite: undefined,
  });

  // 筛选设备
  const filteredDevices = useMemo(() => {
    return devices.filter((device) => {
      // 在线状态筛选
      if (filters.online !== undefined) {
        if (filters.online && !device.is_online) return false;
        if (!filters.online && device.is_online) return false;
      }

      // 搜索关键词
      if (filters.search) {
        const keyword = filters.search.toLowerCase();
        const matchIP = device.ip.toLowerCase().includes(keyword);
        const matchMAC = device.mac.toLowerCase().includes(keyword);
        const matchVendor = device.vendor.toLowerCase().includes(keyword);
        const matchHostname = device.hostname?.toLowerCase().includes(keyword);
        const matchNotes = device.notes?.toLowerCase().includes(keyword);

        if (!matchIP && !matchMAC && !matchVendor && !matchHostname && !matchNotes) {
          return false;
        }
      }

      // 收藏筛选
      if (filters.is_favorite !== undefined) {
        if (filters.is_favorite && !device.is_favorite) return false;
        if (!filters.is_favorite && device.is_favorite) return false;
      }

      return true;
    });
  }, [devices, filters]);

  // 更新筛选条件
  const updateFilters = useCallback((newFilters: Partial<DeviceFilters>) => {
    setFilters((prev) => ({ ...prev, ...newFilters }));
  }, []);

  // 清除筛选
  const clearFilters = useCallback(() => {
    setFilters({
      online: undefined,
      search: '',
      is_favorite: undefined,
    });
  }, []);

  return {
    filters,
    filteredDevices,
    updateFilters,
    clearFilters,
  };
}
