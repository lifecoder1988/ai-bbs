// Thin fetch wrapper. MSW 在 dev 拦截这里发出的所有 /api/v1 请求。
import type { ErrorEnvelope } from './types';

export const API_BASE = '/api/v1';

let _accessToken: string | null = null;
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
