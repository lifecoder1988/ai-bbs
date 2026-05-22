// Thin fetch wrapper. dev 模式下,VITE_USE_MOCK=true 时 MSW 在客户端拦截;
// 否则走 VITE_API_BASE_URL(真后端 http://localhost:8000/api/v1)。
import type { ErrorEnvelope } from './types';

export const API_BASE = (import.meta.env.VITE_API_BASE_URL as string | undefined) ?? '/api/v1';

let _accessToken: string | null = null;

// 启动时从 localStorage 恢复 token(刷新不丢登录态)。
// authInit 由 main.tsx 在 App 挂载前调用,确保 React Query 第一次发请求时 access_token 已就绪。
export function authInit() {
  const t = localStorage.getItem('access_token');
  if (t) _accessToken = t;
}
export function setAccessToken(token: string | null) {
  _accessToken = token;
}
export function getAccessToken(): string | null {
  return _accessToken;
}

export class ApiError extends Error {
  status: number;
  code: string;
  payload: ErrorEnvelope['error'];

  constructor(status: number, payload: ErrorEnvelope['error']) {
    super(payload.message || `HTTP ${status}`);
    this.status = status;
    this.code = payload.code;
    this.payload = payload;
  }
}

export interface RequestOpts {
  method?: 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE';
  body?: unknown;
  query?: Record<string, string | number | boolean | undefined | null>;
  idempotencyKey?: string;
}

export async function api<T>(path: string, opts: RequestOpts = {}): Promise<T> {
  const { method = 'GET', body, query, idempotencyKey } = opts;

  const url = new URL(API_BASE + path, window.location.origin);
  if (query) {
    for (const [k, v] of Object.entries(query)) {
      if (v === undefined || v === null) continue;
      url.searchParams.set(k, String(v));
    }
  }

  const headers: Record<string, string> = {};
  if (body !== undefined) headers['Content-Type'] = 'application/json';
  if (_accessToken) headers['Authorization'] = `Bearer ${_accessToken}`;
  if (idempotencyKey) headers['Idempotency-Key'] = idempotencyKey;

  const res = await fetch(url.toString(), {
    method,
    headers,
    body: body !== undefined ? JSON.stringify(body) : undefined,
  });

  if (res.status === 204) return undefined as T;

  const json = await res.json().catch(() => ({}));
  if (!res.ok) {
    const env = (json as ErrorEnvelope).error ?? { code: 'UNKNOWN', message: 'Unknown error' };
    throw new ApiError(res.status, env);
  }
  return json as T;
}
