import { useState, useEffect, useCallback } from 'react';
import { scanAPI } from '@/api/scan';
import type { ScanProgress } from '@/types';

export function useScanProgress(refreshInterval: number = 1000) {
  const [progress, setProgress] = useState<ScanProgress | null>(null);
  const [loading, setLoading] = useState(false);

  const fetchProgress = useCallback(async () => {
    try {
      const res: any = await scanAPI.getProgress();
      setProgress(res);
    } catch {
      // 忽略错误
    }
  }, []);

  // 定时获取进度
  useEffect(() => {
    if (!progress?.is_running) return;

    const timer = setInterval(fetchProgress, refreshInterval);
    return () => clearInterval(timer);
  }, [progress?.is_running, refreshInterval, fetchProgress]);

  // 手动刷新
  const refresh = useCallback(async () => {
    setLoading(true);
    try {
      await fetchProgress();
    } finally {
      setLoading(false);
    }
  }, [fetchProgress]);

  return {
    progress,
    loading,
    refresh,
    isScanning: progress?.is_running ?? false,
  };
}
