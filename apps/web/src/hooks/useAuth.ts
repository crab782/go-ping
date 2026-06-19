import { useState, useEffect, useCallback } from 'react';
import { useNavigate } from 'react-router-dom';
import { authAPI } from '@/api/auth';
import type { User, LoginRequest } from '@/types';
import { toast } from './use-toast';

export function useAuth() {
  const [user, setUser] = useState<User | null>(null);
  const [loading, setLoading] = useState(true);
  const navigate = useNavigate();

  // 检查登录状态
  useEffect(() => {
    const checkAuth = async () => {
      try {
        const res: any = await authAPI.getCurrentUser();
        setUser(res.user);
      } catch {
        // 未登录，清除用户状态
        setUser(null);
      } finally {
        setLoading(false);
      }
    };

    checkAuth();
  }, []);

  // 登录
  const login = useCallback(async (data: LoginRequest) => {
    try {
      const res: any = await authAPI.login(data);
      setUser(res.user);
      toast({
        variant: 'success' as any,
        title: '登录成功',
        description: `欢迎回来，${res.user.username}`,
      });
      navigate('/');
      return true;
    } catch (error: any) {
      toast({
        variant: 'destructive',
        title: '登录失败',
        description: error.response?.data?.error?.message || '用户名或密码错误',
      });
      return false;
    }
  }, [navigate]);

  // 登出
  const logout = useCallback(async () => {
    try {
      await authAPI.logout();
    } finally {
      setUser(null);
      navigate('/login');
      toast({
        variant: 'success' as any,
        title: '已登出',
      });
    }
  }, [navigate]);

  return {
    user,
    loading,
    isAuthenticated: !!user,
    login,
    logout,
  };
}
