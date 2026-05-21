import { useParams, Link } from 'react-router-dom';
import TopBar from '../components/TopBar';
import { Crumb, Avatar, Role, HR } from '../components/Primitives';
import { ThreadRow } from '../components/Rows';
import { useUserByUsername, useUserThreads, useMe } from '../api/queries';
import { shortDate } from '../lib/time';

export default function UserPage() {
  const { username } = useParams<{ username: string }>();
  const me = useMe();
  const user = useUserByUsername(username);
  const userThreads = useUserThreads(username);

  const isSelf = me.data?.username === username;
  const isMod = me.data?.role === 'moderator' || me.data?.role === 'admin';

  if (user.isLoading)
    return (
      <div className="bbs scan">
        <TopBar />
        <div className="page">
          <div className="col">加载中…</div>
        </div>
      </div>
    );
  if (!user.data) {
    return (
      <div className="bbs scan">
        <TopBar />
        <div className="page">
          <div className="col">
            <div className="empty">
              <div className="glyph">{'┌──┐\n│ ? │\n└──┘'}</div>
              用户不存在 · <Link to="/" className="amber">回到首页</Link>
            </div>
          </div>
        </div>
      </div>
    );
  }

  const u = user.data;
  const threadCount = userThreads.data?.items.length ?? 0;

  return (
    <div className="bbs scan">
      <TopBar active="boards" />
      <div className="page">
        <div className="col">
          <Crumb items={[{ label: '首页', to: '/' }, { label: `/u/${u.username}` }]} />

          <div
            style={{
              display: 'grid',
              gridTemplateColumns: 'auto 1fr auto',
              gap: 22,
              alignItems: 'start',
              padding: '8px 0 22px',
            }}
          >
            <Avatar name={u.username} size="lg" />
            <div>
              <h1 className="h1" style={{ marginBottom: 4, display: 'flex', alignItems: 'center', gap: 10 }}>
                {u.display_name} <Role r={u.role} />
              </h1>
              <div className="mono" style={{ color: 'var(--ink-3)' }}>@{u.username}</div>
              {u.bio && (
                <div style={{ marginTop: 10, fontSize: 14, color: 'var(--ink-2)', maxWidth: 540 }}>{u.bio}</div>
              )}
              <div className="mono small dim2" style={{ marginTop: 12, display: 'flex', gap: 16 }}>
                <span>加入于 {shortDate(u.created_at)}</span>
                <span>·</span>
                <span>{threadCount} 主题</span>
              </div>
            </div>
            <div style={{ display: 'flex', gap: 6, flexDirection: 'column', alignItems: 'flex-end' }}>
              {isSelf && (
                <Link to="/me" className="btn ghost sm" style={{ borderBottom: 'none' }}>
                  编辑资料
                </Link>
              )}
              {isMod && !isSelf && (
                <Link to={`/admin/users/${u.username}`} className="btn ghost sm" style={{ borderBottom: 'none' }}>
                  管理 →
                </Link>
              )}
            </div>
          </div>

          <HR />

          <div className="tabs" style={{ marginTop: 18 }}>
            <span className="tab active">
              TA 的主题 <span className="n">{threadCount}</span>
            </span>
          </div>

          <div style={{ marginTop: 16 }}>
            {userThreads.data?.items.length === 0 && (
              <div className="empty">
                <div className="glyph">{'┌──┐\n│ ⌗ │\n└──┘'}</div>
                {u.username} 还没有公开发布的主题
              </div>
            )}
            {userThreads.data?.items.map((t) => (
              <ThreadRow key={t.id} thread={t} />
            ))}
          </div>
        </div>
      </div>
    </div>
  );
}
