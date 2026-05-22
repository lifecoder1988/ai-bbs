import { useState, useEffect } from 'react';
import { useParams, Link } from 'react-router-dom';
import TopBar from '../components/TopBar';
import { Crumb, Avatar, Role, Badge, BoxHead } from '../components/Primitives';
import {
  useMe, useUserByUsername, useSetUserStatus, useSetUserRole,
} from '../api/queries';
import { shortDate } from '../lib/time';
import { ApiError } from '../api/client';
import type { UserRole, UserStatus } from '../api/types';

export default function AdminUserManagePage() {
  const { username } = useParams<{ username: string }>();
  const me = useMe();
  const target = useUserByUsername(username);
  const setStatus = useSetUserStatus();
  const setRole = useSetUserRole();
  const [role, setRoleVal] = useState<UserRole>('user');
  const [reason, setReason] = useState('');
  const [toast, setToast] = useState<string | null>(null);

  useEffect(() => {
    if (target.data) setRoleVal(target.data.role);
  }, [target.data]);

  if (me.isLoading || target.isLoading) return <div className="bbs scan"><TopBar /><div className="page"><div className="col">加载中…</div></div></div>;
  if (!me.data) {
    return (
      <div className="bbs scan">
        <TopBar />
        <div className="page">
          <div className="col">
            <div className="empty">
              <div className="glyph">{'┌──┐\n│ 401│\n└──┘'}</div>
              需要<Link to="/login" className="amber">登录</Link>后访问此页
            </div>
          </div>
        </div>
      </div>
    );
  }
  if (me.data.role !== 'moderator' && me.data.role !== 'admin') {
    return (
      <div className="bbs scan">
        <TopBar />
        <div className="page">
          <div className="col">
            <div className="empty">
              <div className="glyph">{'┌──┐\n│ 403│\n└──┘'}</div>
              仅 moderator 或 admin 可访问
            </div>
          </div>
        </div>
      </div>
    );
  }
  if (!target.data) {
    return (
      <div className="bbs scan">
        <TopBar />
        <div className="page">
          <div className="col">
            <div className="empty">
              <div className="glyph">{'┌──┐\n│ ? │\n└──┘'}</div>
              用户不存在
            </div>
          </div>
        </div>
      </div>
    );
  }

  const u = target.data;
  const isAdmin = me.data.role === 'admin';

  const doStatus = (s: UserStatus) => {
    setStatus.mutate(
      { id: u.id, status: s, reason: reason || undefined },
      {
        onSuccess: () => {
          setToast(`✓ 已设为 ${s}`);
          target.refetch();
        },
        onError: (e) => setToast('! ' + (e instanceof ApiError ? e.payload.message : '操作失败')),
      }
    );
  };
  const doRole = () => {
    setRole.mutate(
      { id: u.id, role },
      {
        onSuccess: () => {
          setToast(`✓ 角色已改为 ${role}`);
          target.refetch();
        },
        onError: (e) => setToast('! ' + (e instanceof ApiError ? e.payload.message : '操作失败')),
      }
    );
  };

  // 当前状态(UserPublic 没有 status,这里只能从 me 视角看 target 时不知 — UI/API 不匹配 #5)
  // 见 README 末尾。

  return (
    <div className="bbs scan">
      <TopBar />
      <div className="page">
        <div className="col">
          <Crumb items={[{ label: '首页', to: '/' }, { label: `/u/${u.username}` }, { label: '管理' }]} />

          <div style={{ display: 'grid', gridTemplateColumns: 'auto 1fr', gap: 22, alignItems: 'start', padding: '8px 0 22px' }}>
            <Avatar name={u.username} size="lg" />
            <div>
              <h1 className="h1" style={{ marginBottom: 4, display: 'flex', alignItems: 'center', gap: 10 }}>
                {u.display_name} <Role r={u.role} />
              </h1>
              <div className="mono" style={{ color: 'var(--ink-3)' }}>@{u.username}</div>
              <div className="mono small dim2" style={{ marginTop: 10 }}>
                加入 {shortDate(u.created_at)}
              </div>
            </div>
          </div>

          <div style={{ background: 'var(--bg-card)', border: '1px solid var(--ink)', padding: '20px 22px' }}>
            <BoxHead>账号状态</BoxHead>
            {/* ⚠ UI/API 不匹配 #5:UserPublic 没有 status,管理面板看不到当前状态。
                workaround:用按钮反向触发,失败时返回 422 = 已是该状态 */}
            <div className="mono small dim2" style={{ marginBottom: 10 }}>
              ⚠ UserPublic 不含 status;当前态需 admin 接口扩展。下方操作直接发送。
            </div>
            <div style={{ display: 'flex', gap: 10, alignItems: 'center', flexWrap: 'wrap' }}>
              <button className="btn" onClick={() => doStatus('active')}>设为 Active</button>
              <button className="btn" onClick={() => doStatus('suspended')}>Suspend</button>
              {isAdmin && (
                <button className="btn danger" onClick={() => doStatus('banned')}>Ban</button>
              )}
            </div>

            {isAdmin && (
              <>
                <div style={{ height: 22 }} />
                <BoxHead>角色</BoxHead>
                <div style={{ display: 'flex', gap: 10, alignItems: 'center' }}>
                  <select
                    className="select mono"
                    style={{ width: 200 }}
                    value={role}
                    onChange={(e) => setRoleVal(e.target.value as UserRole)}
                  >
                    <option value="user">user</option>
                    <option value="moderator">moderator</option>
                    <option value="admin">admin</option>
                  </select>
                  <button className="btn" onClick={doRole}>保存角色</button>
                </div>
                <div className="mono small dim2" style={{ marginTop: 6 }}>
                  ↳ 最后一个未软删的 admin 不可被降级(后端 422 LAST_ADMIN_PROTECTED)
                </div>
              </>
            )}
          </div>

          <div className="danger-zone" style={{ marginTop: 22 }}>
            <div className="h">⚠ 即将执行 · BAN</div>
            <div style={{ fontSize: 14, marginBottom: 10 }}>
              被 ban 后该用户的全部内容会被自动隐藏,无法登录;此操作可由 admin 撤销。
            </div>
            <label className="label">操作原因(可选,会写入审计日志)</label>
            <textarea
              className="textarea"
              style={{ minHeight: 60 }}
              value={reason}
              onChange={(e) => setReason(e.target.value)}
              placeholder="例如:多次发布违规内容,经警告后未改"
            />
            {toast && (
              <div style={{ marginTop: 12 }}>
                <Badge tone={toast.startsWith('!') ? 'crim' : 'moss'}>{toast}</Badge>
              </div>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}
