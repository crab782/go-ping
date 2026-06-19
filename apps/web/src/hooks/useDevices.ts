import { useQuery } from '@tanstack/react-query';
import { deviceAPI } from '@/api/device';
import type { DeviceFilters, DeviceListResponse } from '@/types';

export function useDevices(filters: DeviceFilters = {}) {
  const query = useQuery<DeviceListResponse>({
    queryKey: ['devices', filters],
    queryFn: () => deviceAPI.list(filters),
    refetchInterval: 30000, // 30 秒自动刷新
    refetchIntervalInBackground: true,
  });

  return {
    devices: query.data?.devices ?? [],
    total: query.data?.total ?? 0,
    page: filters.page ?? 1,
    size: filters.size ?? 20,
    loading: query.isLoading,
    error: query.error,
    refresh: query.refetch,
    isFetching: query.isFetching,
  };
}
