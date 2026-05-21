import { useState } from 'react';
import { useNavigate, Link } from 'react-router-dom';
import AuthCard from '../components/AuthCard';
import { useLogin } from '../api/queries';
import { setAccessToken } from '../api/client';
import { ApiError } from '../api/client';

export default function LoginPage() {
  const nav = useNavigate();
  const [identifier, setIdentifier] = useState('lin_bai');
  const [password, setPassword] = useState('demo-password');
  const [errMsg, setErr] = useState<string | null>(null);
  const login = useLogin();

  const onSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    setErr(null);
    login.mutate(
      { identifier, password },
      {
        onSuccess: (data) => {
          localStorage.setItem('access_token', data.tokens.access_token);
          localStorage.setItem('refresh_token', data.tokens.refresh_token);
          setAccessToken(data.tokens.access_token);
          nav('/');
        },
        onError: (e) => setErr(e instanceof ApiError ? e.payload.message : '登录失败'),
      }
    );
  };

  return (
    <div className="bbs scan">
      <AuthCard footer={'// © 2026  ·  自有主机  ·  无追踪'}>
        <form onSubmit={onSubmit}>
          <label className="label">用户名 或 邮箱</label>
          <input
            className="input mono"
            value={identifier}
            onChange={(e) => setIdentifier(e.target.value)}
            autoFocus
          />
          <div style={{ height: 14 }} />
          <label className="label">密码</label>
          <input
            className="input mono"
            type="password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
          />
          {errMsg && (
            <div className="mono" style={{ fontSize: 11, color: 'var(--crimson)', marginTop: 6 }}>
              ! {errMsg}
            </div>
          )}
          <div style={{ height: 20 }} />
          <button
            type="submit"
            className="btn primary"
            style={{ width: '100%', justifyContent: 'center', padding: 12 }}
            disabled={login.isPending}
          >
            {login.isPending ? '登录中…' : '登 录 ⏎'}
          </button>
          <div className="mono" style={{ fontSize: 11, color: 'var(--ink-3)', marginTop: 16, textAlign: 'center' }}>
            没账号? <Link to="/register" className="amber">去注册 →</Link>
          </div>
        </form>
      </AuthCard>
    </div>
  );
}
