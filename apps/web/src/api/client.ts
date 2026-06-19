import axios, { AxiosError } from 'axios';
import { toast } from '@/hooks/use-toast';

const API_BASE_URL = 'http://localhost:8080/api';

export const apiClient = axios.create({
  baseURL: API_BASE_URL,
  timeout: 10000,
  withCredentials: true,
  headers: {
    'Content-Type': 'application/json',
  },
});

// 响应拦截器：统一错误处理
apiClient.interceptors.response.use(
  (response) => {
    return response.data;
  },
  (error: AxiosError) => {
    // 401 未授权：自动登出
    if (error.response?.status === 401) {
      toast({
        variant: 'destructive',
        title: '登录已过期',
        description: '请重新登录',
      });
      window.location.href = '/login';
      return Promise.reject(error);
    }

    // 其他错误
    if (error.response) {
      const errorData = error.response.data as any;
      toast({
        variant: 'destructive',
        title: '操作失败',
        description: errorData?.error?.message || '未知错误',
      });
    }

    return Promise.reject(error);
  }
);

export default apiClient;
