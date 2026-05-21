import { useState } from 'react';
import TopBar from '../components/TopBar';
import NotifRow from '../components/NotifRow';
import {
  useNotifications, useUnreadNotificationCount, useMarkAllNotificationsRead,
} from '../api/queries';

export default function NotificationsPage() {
  const [tab, setTab] = useState<'all' | 'unread'>('all');
  const data = useNotifications({ only_unread: tab === 'unread' });
  const unread = useUnreadNotificationCount();
  const markAll = useMarkAllNotificationsRead();

  return (
    <div className="bbs scan">
      <TopBar />
      <div className="page">
        <div className="col notif">
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'baseline', marginBottom: 14 }}>
            <h1 className="h1">通知</h1>
            <div style={{ display: 'flex', gap: 8, alignItems: 'center' }}>
              <span className="mono small dim">{unread.data?.unread_count ?? 0} 条未读</span>
              <button
                className="btn ghost sm"
                onClick={() =>
                  markAll.mutate(undefined, {
                    onSuccess: () => {
                      data.refetch();
                      unread.refetch();
                    },
                  })
                }
                disabled={markAll.isPending || (unread.data?.unread_count ?? 0) === 0}
              >
                全部已读
              </button>
            </div>
          </div>

          <div className="tabs">
            <span className={'tab ' + (tab === 'all' ? 'active' : '')} onClick={() => setTab('all')} style={{ cursor: 'pointer' }}>
              全部
            </span>
            <span className={'tab ' + (tab === 'unread' ? 'active' : '')} onClick={() => setTab('unread')} style={{ cursor: 'pointer' }}>
              未读 <span className="n">{unread.data?.unread_count ?? 0}</span>
            </span>
          </div>

          <div style={{ marginTop: 16 }}>
            {data.data?.items.length === 0 && (
              <div className="empty">
                <div className="glyph">{'┌──┐\n│ ✓ │\n└──┘'}</div>
                没有通知
              </div>
            )}
            {data.data?.items.map((n) => <NotifRow key={n.id} n={n} />)}
          </div>
        </div>
      </div>
    </div>
  );
}
