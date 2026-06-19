import apiClient from './client';
import type { ScanOptions, ScanStatus, ScanProgress, ScanHistory } from '@/types';

export const scanAPI = {
  start: (opts: ScanOptions) =>
    apiClient.post('/scan/start', opts),

  getStatus: () =>
    apiClient.get('/scan/status'),

  stop: () =>
    apiClient.post('/scan/stop'),

  getProgress: () =>
    apiClient.get('/scan/progress'),

  getHistory: (page: number, size: number) =>
    apiClient.get('/scan/history', {
      params: { page, size },
    }),
};
