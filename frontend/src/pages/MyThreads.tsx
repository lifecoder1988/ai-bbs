import { useState } from 'react';
import { Link } from 'react-router-dom';
import TopBar from '../components/TopBar';
import { Crumb, Mono } from '../components/Primitives';
import { useMyThreads, usePublishThread, useDeleteThread, useBoards } from '../api/queries';
import { relativeTime } from '../lib/time';
import type { ThreadStatus } from '../api/types';

const TABS: { label: string; value: ThreadStatus | 'all' }[] = [
  { label: '全部', value: 'all' },
  { label: '草稿', value: 'draft' },
  { label: '已发布', value: 'open' },
  { label: '已锁定', value: 'locked' },
  { label: '已隐藏', value: 'hidden' },
];

export default function MyThreadsPage() {
  const [tab, setTab] = useState<'all' | ThreadStatus>('all');
  const data = useMyThreads({ status: tab === 'all' ? undefined : tab });
  const boards = useBoards();
  const publish = usePublishThread();
  const del = useDeleteThread();

  const boardSlug = (board_id: string) => boards.data?.find((b) => b.id === board_id)?.slug ?? '?';

  return (
    <div className="bbs scan">
      <TopBar />
      <div className="page">
        <div className="col">
          <Crumb items={[{ label: '首页', to: '/' }, { label: '我的主题' }]} />
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-end', marginBottom: 14 }}>
            <h1 className="h1">我的主题帖</h1>
            <Link to={`/b/${boards.data?.[0]?.slug ?? 'lounge'}/new`} className="btn primary sm" style={{ borderBottom: 'none' }}>
              + 新建主题
            </Link>
          </div>

          <div className="tabs">
            {TABS.map((t) => (
              <span
                key={t.value}
                className={'tab ' + (tab === t.value ? 'active' : '')}
                onClick={() => setTab(t.value)}
                style={{ cursor: 'pointer' }}
              >
                {t.label}
              </span>
            ))}
          </div>

          <div style={{ marginTop: 16 }}>
            {data.data?.items.map((t) => {
              const isDraft = t.status === 'draft';
              return (
                <div
                  key={t.id}
                  className="thread-row"
                  style={
                    isDraft
                      ? { background: 'repeating-linear-gradient(45deg, transparent 0 8px, var(--bg-sunk) 8px 9px)' }
                      : undefined
                  }
                >
                  <div className="pin" />
                  <div>
                    <div className="title">
                      {t.status === 'draft' && <Mono className="amber" style={{ marginRight: 6 }}>[DRAFT]</Mono>}
                      {t.status === 'locked' && <Mono className="dim2" style={{ marginRight: 6 }}>[LOCKED]</Mono>}
                      {t.status === 'hidden' && <Mono className="dim2" style={{ marginRight: 6 }}>[HIDDEN]</Mono>}
                      {isDraft ? (
                        <span>{t.title}</span>
                      ) : (
                        <Link to={`/t/${t.id}`} className="plain">
                          {t.title}
                        </Link>
                      )}
                    </div>
                    <div className="sub">
                      <span>
                        {isDraft ? '最后编辑于' : '已发布'} {relativeTime(t.created_at)}
                      </span>
                      <span>·</span>
                      <span>/b/{boardSlug(t.board_id)}</span>
                      {!isDraft && (
                        <>
                          <span>·</span>
                          <span>{t.post_count} 回复</span>
                        </>
                      )}
                    </div>
                  </div>
                  <div style={{ display: 'flex', gap: 4 }}>
                    {isDraft ? (
                      <>
                        <Link to={`/t/${t.id}/edit`} className="btn ghost sm" style={{ borderBottom: 'none' }}>
                          继续编辑
                        </Link>
                        <button
                          className="btn primary sm"
                          onClick={() => publish.mutate(t.id, { onSuccess: () => data.refetch() })}
                          disabled={publish.isPending}
                        >
                          发布
                        </button>
                      </>
                    ) : (
                      <>
                        <Link to={`/t/${t.id}/edit`} className="btn ghost sm" style={{ borderBottom: 'none' }}>
                          编辑
                        </Link>
                        <button className="btn ghost sm" onClick={() => del.mutate(t.id, { onSuccess: () => data.refetch() })}>
                          删除
                        </button>
                      </>
                    )}
                  </div>
                </div>
              );
            })}
            {data.data?.items.length === 0 && (
              <div className="empty">
                <div className="glyph">{'┌──┐\n│ ⌗ │\n└──┘'}</div>
                还没有主题
              </div>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}
