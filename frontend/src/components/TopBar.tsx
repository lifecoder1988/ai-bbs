import { Link, NavLink } from 'react-router-dom';
import { Avatar, Role } from './Primitives';
import { useMe, useUnreadNotificationCount } from '../api/queries';

export default function TopBar({ active = 'boards' }: { active?: 'boards' | 'tags' }) {
  const me = useMe();
  const user = me.data;
  const unread = useUnreadNotificationCount({ enabled: !!user });
  const isGuest = !user;
  const unreadCount = unread.data?.unread_count ?? 0;

  return (
    <div className="topbar">
      <Link to="/" className="logo" style={{ borderBottom: 'none' }}>
        ▣ BBS
      </Link>
      <nav className="nav">
        <NavLink to="/" className={active === 'boards' ? 'active' : ''}>
          版块
        </NavLink>
        <NavLink to="/tags/self-hosting" className={active === 'tags' ? 'active' : ''}>
          Tags
        </NavLink>
      </nav>
      <div className="search">
        <span style={{ opacity: 0.5 }}>⌕</span>
        <span style={{ opacity: 0.6 }}>搜索 / 提到的人…</span>
      </div>
      <div className="right">
        {isGuest ? (
          <>
            <Link to="/login" className="btn ghost sm" style={{ borderBottom: 'none' }}>
              登录
            </Link>
            <Link to="/register" className="btn primary sm" style={{ borderBottom: 'none' }}>
              注册
            </Link>
          </>
        ) : (
          <>
            <Link to="/notifications" className="bell" style={{ borderBottom: 'none' }}>
              ✦
              {unreadCount > 0 && <span className="dot">{unreadCount > 99 ? '99+' : unreadCount}</span>}
            </Link>
            <Link
              to={`/u/${user.username}`}
              style={{ display: 'flex', alignItems: 'center', gap: 8, borderBottom: 'none' }}
            >
              <Avatar name={user.username} />
              <span className="mono small" style={{ color: 'var(--ink-2)' }}>
                {user.username}
              </span>
              <Role r={user.role} />
              <span className="mono" style={{ color: 'var(--ink-4)', fontSize: 10 }}>
                ▾
              </span>
            </Link>
          </>
        )}
      </div>
    </div>
  );
}
