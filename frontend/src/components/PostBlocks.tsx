import type { Post, Thread, UserPublic } from '../api/types';
import { Avatar, Role, TagChip, Mono } from './Primitives';
import { shortDateTime } from '../lib/time';
import type { ReactNode } from 'react';

function bodyToHtml(text: string): ReactNode {
  // 极简渲染:把 markdown ``` 代码块 / 段落分开。完整 markdown 留 v1.1。
  const blocks: ReactNode[] = [];
  const parts = text.split(/```([\s\S]*?)```/g);
  parts.forEach((seg, i) => {
    if (i % 2 === 1) {
      blocks.push(
        <pre key={'pre-' + i}>{seg.replace(/^\n+|\n+$/g, '')}</pre>
      );
    } else {
      seg.split(/\n{2,}/).forEach((para, j) => {
        if (!para.trim()) return;
        if (para.startsWith('> ')) blocks.push(<blockquote key={`bq-${i}-${j}`}>{para.replace(/^>\s?/gm, '')}</blockquote>);
        else blocks.push(<p key={`p-${i}-${j}`} dangerouslySetInnerHTML={{ __html: inlineMd(para) }} />);
      });
    }
  });
  return <>{blocks}</>;
}

function inlineMd(s: string): string {
  // 极简内联 markdown:**bold** / `code` / [text](url)
  return s
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/\*\*([^*]+)\*\*/g, '<strong>$1</strong>')
    .replace(/`([^`]+)`/g, '<code>$1</code>')
    .replace(/\[([^\]]+)\]\(([^)]+)\)/g, '<a href="$2">$1</a>');
}

export function PostMain({
  thread,
  author,
  actions,
}: {
  thread: Thread;
  author: UserPublic | undefined;
  actions?: ReactNode;
}) {
  const statusBadges: string[] = [];
  if (thread.status === 'locked') statusBadges.push('LOCKED');
  if (thread.status === 'hidden') statusBadges.push('HIDDEN');
  if (thread.status === 'draft') statusBadges.push('DRAFT');
  const aRole =
    author?.id === thread.created_by ? 'op' : author?.role === 'admin' ? 'admin' : author?.role === 'moderator' ? 'mod' : '';
  return (
    <article className="thread-main">
      <h1>
        {statusBadges.map((s) => (
          <Mono key={s} className="amber" style={{ fontSize: 14, marginRight: 8 }}>
            [{s}]
          </Mono>
        ))}
        {thread.title}
      </h1>
      <div className="post-meta">
        <Avatar name={author?.username ?? '?'} />
        <span className="who">{author?.username ?? '[已注销]'}</span>
        <Role r={aRole} />
        <span>·</span>
        <span>{shortDateTime(thread.created_at)}</span>
        <span>·</span>
        <span>{thread.view_count} 阅</span>
        {thread.tags && thread.tags.length > 0 && (
          <span style={{ display: 'inline-flex', gap: 4, marginLeft: 4 }}>
            {thread.tags.map((t) => (
              <TagChip key={t.id} name={t.slug} />
            ))}
          </span>
        )}
      </div>
      <div className="body-md">{bodyToHtml(thread.body)}</div>
      {actions && <div className="action-bar">{actions}</div>}
    </article>
  );
}

export function ReplyCard({
  floor,
  post,
  threadAuthorId,
  actions,
}: {
  floor: number;
  post: Post;
  threadAuthorId: string;
  actions?: ReactNode;
}) {
  const author = post.author;
  const aRole = post.created_by === threadAuthorId ? 'op' : author?.role === 'admin' ? 'admin' : author?.role === 'moderator' ? 'mod' : '';
  return (
    <article className="post-card" id={`post-${floor}`}>
      <div className="floor">
        <span className="n">#{floor}</span>
        <Avatar name={author?.username ?? '?'} />
      </div>
      <div>
        <div className="post-meta">
          <span className="who">{author?.username ?? '[已注销]'}</span>
          <Role r={aRole} />
          <span>·</span>
          <span>{shortDateTime(post.created_at)}</span>
        </div>
        {post.parent_preview && (
          <div className="quote-strip">
            <a href={`#post-${post.parent_preview.id}`}>↑ 引用</a>{' '}
            {post.parent_preview.author?.username ?? '[已注销]'}: {post.parent_preview.body.slice(0, 80)}
          </div>
        )}
        <div className="body-md">{bodyToHtml(post.body)}</div>
        {actions && <div className="action-bar">{actions}</div>}
      </div>
    </article>
  );
}
