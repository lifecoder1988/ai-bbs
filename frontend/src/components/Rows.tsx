import { Link } from 'react-router-dom';
import type { Board, ThreadSummary } from '../api/types';
import { Badge, Mono, Role, TagChip } from './Primitives';
import { relativeTime } from '../lib/time';

export function BoardRow({ board }: { board: Board }) {
  return (
    <Link to={`/b/${board.slug}`} className="board-row" style={{ display: 'grid', borderBottom: 'none', color: 'inherit' }}>
      <div className="slug">/b/{board.slug}</div>
      <div className="body">
        <h3 className="h2" style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
          <span className="plain">{board.name}</span>
          {board.is_archived && <Badge tone="ghost">ARCHIVED</Badge>}
        </h3>
        <div className="dim" style={{ fontSize: 14, marginTop: 4 }}>
          {board.description}
        </div>
      </div>
      <div className="meta">
        <div style={{ fontSize: 16, color: 'var(--ink)' }}>{board.thread_count.toLocaleString()}</div>
        <div>主题</div>
      </div>
    </Link>
  );
}

export function ThreadRow({ thread }: { thread: ThreadSummary }) {
  const author = thread.author;
  const aRole = author?.role === 'admin' ? 'admin' : author?.role === 'moderator' ? 'mod' : '';
  return (
    <div className="thread-row">
      <div className="pin">{thread.is_pinned ? '✦' : ''}</div>
      <div>
        <div className="title">
          {thread.status === 'locked' && (
            <Mono className="dim2" style={{ marginRight: 6 }}>
              [LOCKED]
            </Mono>
          )}
          {thread.status === 'hidden' && (
            <Mono className="dim2" style={{ marginRight: 6 }}>
              [HIDDEN]
            </Mono>
          )}
          {thread.status === 'draft' && (
            <Mono className="amber" style={{ marginRight: 6 }}>
              [DRAFT]
            </Mono>
          )}
          <Link to={`/t/${thread.id}`} className="plain">
            {thread.title}
          </Link>
        </div>
        <div className="sub">
          <span>
            <span style={{ color: 'var(--ink-2)', fontWeight: 600 }}>{author?.username ?? '[已注销]'}</span>
            {aRole && (
              <>
                {' '}
                <Role r={aRole} />
              </>
            )}
          </span>
          <span>·</span>
          <span>{relativeTime(thread.created_at)}</span>
          {thread.tags && thread.tags.length > 0 && (
            <>
              <span>·</span>
              <span style={{ display: 'inline-flex', gap: 4 }}>
                {thread.tags.map((t) => (
                  <TagChip key={t.id} name={t.slug} />
                ))}
              </span>
            </>
          )}
        </div>
      </div>
      <div className="stats">
        <span className="n">{thread.post_count}</span>
        <span>
          回复 / {thread.view_count} 阅
        </span>
        {thread.last_post_at && (
          <div style={{ marginTop: 4 }} className="dim2">
            ↳ {relativeTime(thread.last_post_at)}
          </div>
        )}
      </div>
    </div>
  );
}
