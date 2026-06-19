import apiClient from './client';
import type { Settings } from '@/types';

export const settingsAPI = {
  get: () =>
    apiClient.get('/settings'),

  update: (data: Settings) =>
    apiClient.put('/settings', data),
};
