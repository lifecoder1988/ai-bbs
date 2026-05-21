import { useState, useEffect } from 'react';
import { useNavigate } from 'react-router-dom';
import TopBar from '../components/TopBar';
import { Crumb, Avatar, Role, BoxHead } from '../components/Primitives';
import { useMe, useUpdateMe, useDeleteMe } from '../api/queries';
import { shortDate } from '../lib/time';
import { setAccessToken } from '../api/client';
import { ApiError } from '../api/client';

export default function MePage() {
  const nav = useNavigate();
  const me = useMe();
  const update = useUpdateMe();
  const del = useDeleteMe();

  const [display, setDisplay] = useState('');
  const [avatarUrl, setAvatarUrl] = useState('');
  const [bio, setBio] = useState('');
  const [confirmPw, setConfirmPw] = useState('');
  const [toast, setToast] = useState<string | null>(null);

  useEffect(() => {
    if (me.data) {
      setDisplay(me.data.display_name);
      setAvatarUrl(me.data.avatar_url ?? '');
      setBio(me.data.bio ?? '');
    }
  }, [me.data]);

  if (me.isLoading) return <div className="bbs scan"><TopBar /><div className="page"><div className="col narrow">加载中…</div></div></div>;
  if (!me.data) return <div className="bbs scan"><TopBar /><div className="page"><div className="col narrow">需要登录</div></div></div>;

  const u = me.data;

  const save = () => {
    setToast(null);
    update.mutate(
      { display_name: display, avatar_url: avatarUrl || null, bio: bio || null },
      {
        onSuccess: () => setToast('✓ 已保存'),
        onError: (e) => setToast('! ' + (e instanceof ApiError ? e.payload.message : '保存失败')),
      }
    );
  };

  const onDelete = () => {
    if (!confirm('确认注销账号?此操作不可撤销。')) return;
    del.mutate(
      { password: confirmPw || 'demo' },
      {
        onSuccess: () => {
          localStorage.clear();
          setAccessToken(null);
          nav('/');
        },
        onError: (e) => setToast('! ' + (e instanceof ApiError ? e.payload.message : '注销失败')),
      }
    );
  };

  return (
    <div className="bbs scan">
      <TopBar />
      <div className="page">
        <div className="col narrow">
          <Crumb items={[{ label: '首页', to: '/' }, { label: '编辑资料' }]} />
          <h1 className="h1" style={{ marginBottom: 18 }}>编辑资料</h1>

          <div style={{ background: 'var(--bg-card)', border: '1px solid var(--rule)', padding: '22px 24px' }}>
            <label className="label">头像 URL</label>
            <div style={{ display: 'flex', gap: 12, alignItems: 'center' }}>
              <Avatar name={u.username} size="lg" />
              <input className="input mono" value={avatarUrl} onChange={(e) => setAvatarUrl(e.target.value)} />
            </div>
            <div style={{ height: 18 }} />
            <label className="label">
              显示名 <span className="counter dim">{display.length} / 50</span>
            </label>
            <input className="input" value={display} onChange={(e) => setDisplay(e.target.value)} />
            <div style={{ height: 18 }} />
            <label className="label">
              个人简介 <span className="counter dim">{bio.length} / 500</span>
            </label>
            <textarea className="textarea" style={{ minHeight: 96 }} value={bio} onChange={(e) => setBio(e.target.value)} />

            <div style={{ marginTop: 22, display: 'flex', justifyContent: 'flex-end', gap: 8 }}>
              <button className="btn ghost" onClick={() => nav(-1)}>
                取消
              </button>
              <button className="btn primary" onClick={save} disabled={update.isPending}>
                {update.isPending ? '保存中…' : '保存'}
              </button>
            </div>
          </div>

          <BoxHead>不可改字段</BoxHead>
          <div
            style={{
              background: 'var(--bg-soft)',
              border: '1px solid var(--rule)',
              padding: '16px 18px',
              display: 'grid',
              gridTemplateColumns: '120px 1fr',
              gap: '10px 16px',
              fontFamily: 'var(--mono)',
              fontSize: 12,
            }}
          >
            <span className="dim">USERNAME</span>
            <span>{u.username}</span>
            <span className="dim">EMAIL</span>
            <span>{u.email}</span>
            <span className="dim">ROLE</span>
            <span>
              <Role r={u.role} />
            </span>
            <span className="dim">JOINED</span>
            <span>{shortDate(u.created_at)}</span>
          </div>

          <div className="danger-zone">
            <div className="h">⚠ 危险操作</div>
            <div style={{ fontSize: 14, marginBottom: 12 }}>
              注销账号会软删除你的资料,你的主题和回复会保留但作者显示为「[已注销]」。此操作不可撤销;
              <strong>username 与 email 永久冻结</strong>,不可被新用户复用。
            </div>
            <input
              className="input mono"
              placeholder="输入密码以确认"
              type="password"
              value={confirmPw}
              onChange={(e) => setConfirmPw(e.target.value)}
              style={{ marginBottom: 10 }}
            />
            <button className="btn danger sm" onClick={onDelete} disabled={del.isPending}>
              {del.isPending ? '注销中…' : '注销账号'}
            </button>
          </div>

          {toast && (
            <div className={'toast' + (toast.startsWith('!') ? ' err' : '')}>{toast}</div>
          )}
        </div>
      </div>
    </div>
  );
}
