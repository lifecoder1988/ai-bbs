import { useState } from 'react';
import { useParams, Link } from 'react-router-dom';
import TopBar from '../components/TopBar';
import { Crumb } from '../components/Primitives';
import { PostMain, ReplyCard } from '../components/PostBlocks';
import {
  useThread, useThreadPosts, useMe, useCreatePost,
  useLockThread, useUnlockThread, useHideThread, usePinThread, useUnpinThread, useDeleteThread,
} from '../api/queries';

export default function ThreadPage() {
  const { id } = useParams<{ id: string }>();
  const me = useMe();
  const thread = useThread(id);
  const posts = useThreadPosts(id);
  const [body, setBody] = useState('');
  const [parentPostId, setParentPostId] = useState<string | null>(null);
  const createPost = useCreatePost();

  const lock = useLockThread();
  const unlock = useUnlockThread();
  const hide = useHideThread();
  const pin = usePinThread();
  const unpin = useUnpinThread();
  const del = useDeleteThread();

  if (thread.isLoading) {
    return <div className="bbs scan"><TopBar /><div className="page"><div className="col thread">加载中…</div></div></div>;
  }
  if (!thread.data) {
    return (
      <div className="bbs scan">
        <TopBar />
        <div className="page">
          <div className="col thread">
            <div className="empty">
              <div className="glyph">{'┌──┐\n│ ? │\n└──┘'}</div>
              主题不存在或不可访问。
            </div>
          </div>
        </div>
      </div>
    );
  }

  const t = thread.data;
  const isOp = me.data?.id === t.created_by;
  const canMod = me.data?.role === 'moderator' || me.data?.role === 'admin';
  const canPost = me.data && me.data.status === 'active' && t.status === 'open';

  const submitReply = (e: React.FormEvent) => {
    e.preventDefault();
    if (!body.trim() || !id) return;
    createPost.mutate(
      { threadId: id, body: { body, parent_post_id: parentPostId } },
      {
        onSuccess: () => {
          setBody('');
          setParentPostId(null);
          posts.refetch();
          thread.refetch();
        },
      }
    );
  };

  return (
    <div className="bbs scan">
      <TopBar active="boards" />
      <div className="page">
        <div className="col thread">
          <Crumb
            items={[
              { label: '版块', to: '/' },
              { label: t.title.length > 36 ? t.title.slice(0, 36) + '…' : t.title },
            ]}
          />

          <PostMain
            thread={t}
            author={t.author}
            actions={
              <>
                {isOp && (
                  <>
                    <Link to={`/t/${t.id}/edit`} className="btn ghost sm" style={{ borderBottom: 'none' }}>
                      编辑
                    </Link>
                    <button className="btn ghost sm" onClick={() => hide.mutate(t.id, { onSuccess: () => thread.refetch() })}>
                      隐藏
                    </button>
                    <button className="btn danger sm" onClick={() => del.mutate(t.id, { onSuccess: () => thread.refetch() })}>
                      删除
                    </button>
                  </>
                )}
                {canMod && (
                  <>
                    <button
                      className="btn ghost sm"
                      onClick={() => (t.is_pinned ? unpin.mutate(t.id, { onSuccess: () => thread.refetch() }) : pin.mutate(t.id, { onSuccess: () => thread.refetch() }))}
                    >
                      {t.is_pinned ? '取消置顶' : '置顶'}
                    </button>
                    <button
                      className="btn ghost sm"
                      onClick={() => (t.status === 'locked' ? unlock.mutate(t.id, { onSuccess: () => thread.refetch() }) : lock.mutate({ id: t.id }, { onSuccess: () => thread.refetch() }))}
                    >
                      {t.status === 'locked' ? '解锁' : '锁定'}
                    </button>
                  </>
                )}
                <span style={{ flex: 1 }} />
              </>
            }
          />

          <div className="boxhead" style={{ marginTop: 28 }}>
            回帖 · {t.post_count} 条 · 按时间
          </div>

          {posts.data?.items.map((p, i) => (
            <ReplyCard
              key={p.id}
              floor={i + 1}
              post={p}
              threadAuthorId={t.created_by}
              actions={
                canPost ? (
                  <>
                    <button className="btn ghost sm" onClick={() => setParentPostId(p.id)}>
                      引用
                    </button>
                    <button className="btn ghost sm">@ 提到</button>
                  </>
                ) : undefined
              }
            />
          ))}

          {canPost && (
            <form className="composer" onSubmit={submitReply}>
              <div className="toolbar">
                <button type="button">
                  <strong>B</strong>
                </button>
                <button type="button">
                  <em>I</em>
                </button>
                <button type="button">{'</>'}</button>
                <button type="button">{'❝'}</button>
                <button type="button">link</button>
                <span style={{ flex: 1 }} />
                <button type="button">预览</button>
              </div>
              {parentPostId && (
                <div className="quote-strip" style={{ margin: '8px 12px 0' }}>
                  引用回复中 · <button type="button" onClick={() => setParentPostId(null)} className="amber" style={{ background: 'none', border: 'none', cursor: 'pointer' }}>取消</button>
                </div>
              )}
              <textarea
                placeholder="写下你的回复…  支持 Markdown · @用户名 自动补全"
                value={body}
                onChange={(e) => setBody(e.target.value)}
              />
              <div className="footer">
                <span>@ 提示: 输入 @ 后会下拉建议</span>
                <button type="submit" className="btn primary sm" disabled={createPost.isPending || !body.trim()}>
                  {createPost.isPending ? '发布中…' : '发布回复 ⏎'}
                </button>
              </div>
            </form>
          )}
          {!canPost && t.status === 'locked' && (
            <div className="empty" style={{ marginTop: 18 }}>
              <span className="mono dim">[ LOCKED ]</span> 此帖已锁定,不可继续回复。
            </div>
          )}
          {!me.data && t.status === 'open' && (
            <div className="empty" style={{ marginTop: 18 }}>
              <Link to="/login" className="amber">登录</Link>后参与讨论。
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
