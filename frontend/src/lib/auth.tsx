// 简单的客户端身份上下文。dev 默认以 mock 中的 lin_bai 登录。
import { useEffect, useState, useCallback } from 'react';
import { setAccessToken } from '../api/client';

const DEFAULT_ACCESS = 'mock-access-token-lin-bai';
const DEFAULT_REFRESH = 'mock-refresh-token-lin-bai';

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

// 启动时一次性把默认 token 灌进 client(供匿名直接访问 useMe 等),
// 真实部署应替换为登录后存的 token。
if (typeof window !== 'undefined') {
  setAccessToken(localStorage.getItem('access_token') ?? DEFAULT_ACCESS);
  if (!localStorage.getItem('refresh_token')) localStorage.setItem('refresh_token', DEFAULT_REFRESH);
}
