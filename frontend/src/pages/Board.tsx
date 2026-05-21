import { useParams, Link } from 'react-router-dom';
import TopBar from '../components/TopBar';
import { Crumb } from '../components/Primitives';
import { ThreadRow } from '../components/Rows';
import { useBoard, useBoardThreads, useMe } from '../api/queries';
import { shortDate } from '../lib/time';

export default function BoardPage() {
  const { slug } = useParams<{ slug: string }>();
  const me = useMe();
  const board = useBoard(slug);
  const threads = useBoardThreads(slug);

  const canMod = me.data?.role === 'moderator' || me.data?.role === 'admin';
  const isAdmin = me.data?.role === 'admin';
  const isGuest = !me.data;

  if (board.isLoading) return <div className="bbs scan"><TopBar /><div className="page"><div className="col">加载中…</div></div></div>;
  if (!board.data)
    return (
      <div className="bbs scan">
        <TopBar />
        <div className="page">
          <div className="col">
            <div className="empty">
              <div className="glyph">{'┌──┐\n│ ? │\n└──┘'}</div>
              版块不存在 · <Link to="/" className="amber">回到首页</Link>
            </div>
          </div>
        </div>
      </div>
    );

  const b = board.data;

  return (
    <div className="bbs scan">
      <TopBar active="boards" />
      <div className="page">
        <div className="col">
          <Crumb items={[{ label: '版块', to: '/' }, { label: `/b/${b.slug}` }]} />
          <div style={{ marginBottom: 14 }}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start', gap: 16 }}>
              <div>
                <div className="mono" style={{ color: 'var(--ink-3)', fontSize: 11, letterSpacing: '0.1em' }}>
                  /b/{b.slug}
                </div>
                <h1 className="h1" style={{ marginTop: 2 }}>{b.name}</h1>
                {b.description && (
                  <div className="dim" style={{ fontSize: 14, marginTop: 6, maxWidth: 640 }}>
                    {b.description}
                  </div>
                )}
                <div className="mono small dim2" style={{ marginTop: 10, display: 'flex', gap: 14 }}>
                  <span>{b.thread_count.toLocaleString()} 主题</span>
                  <span>·</span>
                  <span>建立于 {shortDate(b.created_at)}</span>
                  {b.is_archived && (
                    <>
                      <span>·</span>
                      <span className="crim">ARCHIVED</span>
                    </>
                  )}
                </div>
              </div>
              {canMod && (
                <div style={{ display: 'flex', gap: 6 }}>
                  <button className="btn ghost sm">编辑</button>
                  <button className="btn ghost sm">{b.is_archived ? '取消归档' : '归档'}</button>
                  {isAdmin && <button className="btn danger sm">删除</button>}
                </div>
              )}
            </div>
          </div>

          <div
            style={{
              display: 'flex',
              justifyContent: 'space-between',
              alignItems: 'center',
              borderTop: '1px solid var(--ink)',
              borderBottom: '1px solid var(--rule)',
              padding: '10px 0',
              margin: '10px 0 4px',
            }}
          >
            <div className="mono small dim" style={{ display: 'flex', gap: 14 }}>
              <span style={{ color: 'var(--ink)' }}>最新</span>
              <span>热门</span>
              <span>未读</span>
            </div>
            {!isGuest && !b.is_archived && (
              <Link to={`/b/${b.slug}/new`} className="btn primary sm" style={{ borderBottom: 'none' }}>
                + 发帖
              </Link>
            )}
          </div>

          <div style={{ marginTop: 4 }}>
            {threads.isLoading && (
              <div className="thread-row">
                <div className="pin" />
                <div>
                  <div className="title"><span className="skel">&nbsp;</span></div>
                  <div className="sub"><span className="skel mono" style={{ width: 160 }}>&nbsp;</span></div>
                </div>
                <div className="stats"><span className="skel" style={{ width: 30 }}>&nbsp;</span></div>
              </div>
            )}
            {threads.data?.items.length === 0 && (
              <div className="empty">
                <div className="glyph">{'┌──┐\n│ ? │\n└──┘'}</div>
                还没有人发帖,<Link to={`/b/${b.slug}/new`} className="amber">来当第一个</Link>。
              </div>
            )}
            {threads.data?.items.map((t) => <ThreadRow key={t.id} thread={t} />)}
          </div>
        </div>
      </div>
    </div>
  );
}
