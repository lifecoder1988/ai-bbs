import { useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import AuthCard from '../components/AuthCard';
import { useRegister } from '../api/queries';
import { ApiError, setAccessToken } from '../api/client';

export default function RegisterPage() {
  const nav = useNavigate();
  const [username, setUsername] = useState('');
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [displayName, setDisplayName] = useState('');
  const [errMsg, setErr] = useState<string | null>(null);
  const reg = useRegister();

  const onSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    setErr(null);
    reg.mutate(
      { username, email, password, display_name: displayName || undefined },
      {
        onSuccess: (data) => {
          localStorage.setItem('access_token', data.tokens.access_token);
          localStorage.setItem('refresh_token', data.tokens.refresh_token);
          setAccessToken(data.tokens.access_token);
          nav('/');
        },
        onError: (e) => setErr(e instanceof ApiError ? e.payload.message : '注册失败'),
      }
    );
  };

  return (
    <div className="bbs scan">
      <AuthCard footer={'// 注册即同意社区准则'}>
        <form onSubmit={onSubmit}>
          <label className="label">
            用户名 <span style={{ color: 'var(--ink-4)' }}>(3–32, 字母数字下划线)</span>
          </label>
          <input
            className="input mono"
            value={username}
            onChange={(e) => setUsername(e.target.value)}
            autoFocus
          />
          <div style={{ height: 14 }} />
          <label className="label">邮箱</label>
          <input className="input mono" value={email} onChange={(e) => setEmail(e.target.value)} />
          <div style={{ height: 14 }} />
          <label className="label">
            密码 <span style={{ color: 'var(--ink-4)' }}>(≥ 8)</span>
          </label>
          <input
            className="input mono"
            type="password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
          />
          <div style={{ height: 14 }} />
          <label className="label">
            显示名 <span style={{ color: 'var(--ink-4)' }}>(1–50,可空,默认用 username)</span>
          </label>
          <input className="input" value={displayName} onChange={(e) => setDisplayName(e.target.value)} />
          {errMsg && (
            <div className="mono" style={{ fontSize: 11, color: 'var(--crimson)', marginTop: 6 }}>
              ! {errMsg}
            </div>
          )}
          <div style={{ height: 22 }} />
          <button
            type="submit"
            className="btn primary"
            style={{ width: '100%', justifyContent: 'center', padding: 12 }}
            disabled={reg.isPending}
          >
            {reg.isPending ? '注册中…' : '注 册 ⏎'}
          </button>
          <div className="mono" style={{ fontSize: 11, color: 'var(--ink-3)', marginTop: 16, textAlign: 'center' }}>
            已有账号? <Link to="/login" className="amber">去登录 →</Link>
          </div>
        </form>
      </AuthCard>
    </div>
  );
}
