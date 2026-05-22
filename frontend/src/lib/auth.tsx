// 简单的客户端身份上下文。
// - MSW mock 模式:自动注入 mock-access-token-lin-bai(handlers.ts 认这个 token)
// - 真后端模式:不自动登录,用户走 /login 拿真 JWT
import { useEffect, useState, useCallback } from 'react';
import { setAccessToken } from '../api/client';

const USE_MOCK = import.meta.env.VITE_USE_MOCK === 'true';
const DEFAULT_ACCESS = USE_MOCK ? 'mock-access-token-lin-bai' : null;
const DEFAULT_REFRESH = USE_MOCK ? 'mock-refresh-token-lin-bai' : null;

export function useAuth() {
  const [accessToken, setAT] = useState<string | null>(() => {
    return localStorage.getItem('access_token') ?? DEFAULT_ACCESS;
  });

  useEffect(() => {
    setAccessToken(accessToken);
  }, [accessToken]);

  const login = useCallback((access: string, refresh: string) => {
    localStorage.setItem('access_token', access);
    localStorage.setItem('refresh_token', refresh);
    setAT(access);
  }, []);

  const logout = useCallback(() => {
    localStorage.removeItem('access_token');
    localStorage.removeItem('refresh_token');
    setAT(null);
  }, []);

  return { accessToken, login, logout };
}

// 启动时灌一次 token:mock 模式有默认 token,真后端模式默认 null(未登录态)。
if (typeof window !== 'undefined') {
  setAccessToken(localStorage.getItem('access_token') ?? DEFAULT_ACCESS);
  if (DEFAULT_REFRESH && !localStorage.getItem('refresh_token')) {
    localStorage.setItem('refresh_token', DEFAULT_REFRESH);
  }
}
