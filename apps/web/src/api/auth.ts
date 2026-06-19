import apiClient from './client';
import type { LoginRequest, LoginResponse, User } from '@/types';

export const authAPI = {
  login: (data: LoginRequest) =>
    apiClient.post<LoginResponse>('/auth/login', data),

  logout: () =>
    apiClient.post('/auth/logout'),

  getCurrentUser: () =>
    apiClient.get<{ user: User }>('/auth/me'),
};
