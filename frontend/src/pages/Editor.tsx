import { useState, useEffect } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import TopBar from '../components/TopBar';
import { Crumb, TagChip } from '../components/Primitives';
import {
  useThread, useBoard, useCreateThread, useUpdateThread, usePublishThread,
} from '../api/queries';
import { ApiError } from '../api/client';

export default function EditorPage({ mode }: { mode: 'new' | 'edit' }) {
  const nav = useNavigate();
  const params = useParams<{ slug?: string; id?: string }>();
  const isNew = mode === 'new';

  // 编辑模式:加载 thread + board
  const thread = useThread(isNew ? undefined : params.id);
  const boardForNew = useBoard(isNew ? params.slug : undefined);
  const boardForEdit = useBoard(undefined);
  const board = isNew ? boardForNew.data : boardForEdit.data ?? undefined;

  const [title, setTitle] = useState('');
  const [body, setBody] = useState('');
  const [status, setStatus] = useState<'open' | 'draft'>('open');
  const [tagSlugs] = useState<string[]>([]); // v1 mock 不做选择 UI;预留
  const [errMsg, setErr] = useState<string | null>(null);

  const createT = useCreateThread();
  const updateT = useUpdateThread();
  const publishT = usePublishThread();

  useEffect(() => {
    if (!isNew && thread.data) {
      setTitle(thread.data.title);
      setBody(thread.data.body);
    }
  }, [isNew, thread.data]);

  const isDraft = !isNew && thread.data?.status === 'draft';

  const submit = (e: React.FormEvent, asDraft = false) => {
    e.preventDefault();
    setErr(null);

    if (isNew && params.slug) {
      createT.mutate(
        { slug: params.slug, body: { title, body, status: asDraft ? 'draft' : status, tag_ids: undefined } },
        {
          onSuccess: (t) => nav(`/t/${t.id}`),
          onError: (e) => setErr(e instanceof ApiError ? e.payload.message : '保存失败'),
        }
      );
    } else if (params.id) {
      updateT.mutate(
        { id: params.id, body: { title, body } },
        {
          onSuccess: () => {
            // 若原 status=draft 且用户点了 "发布",则触发 publish
            if (!asDraft && isDraft) {
              publishT.mutate(params.id!, {
                onSuccess: () => nav(`/t/${params.id}`),
              });
            } else {
              nav(`/t/${params.id}`);
            }
          },
          onError: (e) => setErr(e instanceof ApiError ? e.payload.message : '保存失败'),
        }
      );
    }
  };

  const pending = createT.isPending || updateT.isPending || publishT.isPending;
  const showStatusStrip = isDraft;

  return (
    <div className="bbs scan">
      <TopBar />
      <div className="page">
        <div className="col thread">
          <Crumb
            items={[
              { label: '版块', to: '/' },
              board ? { label: `/b/${board.slug}`, to: `/b/${board.slug}` } : { label: '…' },
              { label: isNew ? '发新帖' : '编辑' },
            ]}
          />
          <h1 className="h1" style={{ marginBottom: 6 }}>
            {isNew && board ? `发新帖到 ${board.name}` : '编辑主题帖'}
          </h1>
          <div className="dim small" style={{ marginBottom: 18 }}>
            {showStatusStrip && <span className="status-strip draft" style={{ marginRight: 8 }}>DRAFT</span>}
            {!isNew && !isDraft && <span className="mono small">编辑已发布的主题。修改将立即可见。</span>}
            {isNew && <span className="mono small">支持 Markdown · 5 个标签上限</span>}
          </div>

          <div style={{ background: 'var(--bg-card)', border: '1px solid var(--rule)', padding: '22px 24px' }}>
            <label className="label">
              标题 <span className="counter">{title.length} / 200</span>
            </label>
            <input className="input" value={title} onChange={(e) => setTitle(e.target.value)} />
            <div style={{ height: 18 }} />

            <label className="label">
              正文 <span className="counter">{body.length} / 50,000</span>
            </label>
            <div style={{ border: '1px solid var(--rule)', background: 'var(--bg)' }}>
              <textarea
                className="textarea"
                style={{
                  border: 'none',
                  minHeight: 280,
                  fontFamily: 'var(--mono)',
                  fontSize: 13,
                  background: 'transparent',
                }}
                value={body}
                onChange={(e) => setBody(e.target.value)}
              />
            </div>

            <div style={{ height: 18 }} />
            <label className="label">标签</label>
            <div
              style={{
                border: '1px solid var(--rule)',
                padding: '8px 10px',
                background: 'var(--bg)',
                display: 'flex',
                flexWrap: 'wrap',
                gap: 6,
                alignItems: 'center',
              }}
            >
              {tagSlugs.map((s) => <TagChip key={s} name={s} />)}
              <input
                className="mono"
                style={{
                  border: 'none',
                  background: 'transparent',
                  outline: 'none',
                  fontSize: 12,
                  flex: 1,
                  minWidth: 120,
                  color: 'var(--ink-3)',
                }}
                placeholder="+ 添加标签…(v1 mock:UI 选择器待实现,attachThreadTag endpoint 已就绪)"
                disabled
              />
            </div>

            {isNew && (
              <>
                <div style={{ height: 22 }} />
                <label className="label">发布选项</label>
                <div style={{ display: 'flex', gap: 16, fontFamily: 'var(--mono)', fontSize: 13 }}>
                  <label style={{ display: 'flex', gap: 8, alignItems: 'center', cursor: 'pointer' }}>
                    <input
                      type="radio"
                      name="status"
                      checked={status === 'open'}
                      onChange={() => setStatus('open')}
                    />
                    立即发布 (open)
                  </label>
                  <label style={{ display: 'flex', gap: 8, alignItems: 'center', cursor: 'pointer', color: 'var(--ink-3)' }}>
                    <input
                      type="radio"
                      name="status"
                      checked={status === 'draft'}
                      onChange={() => setStatus('draft')}
                    />
                    存为草稿 (draft)
                  </label>
                </div>
              </>
            )}
            {errMsg && (
              <div className="mono" style={{ fontSize: 11, color: 'var(--crimson)', marginTop: 6 }}>
                ! {errMsg}
              </div>
            )}
          </div>

          <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 8, marginTop: 18 }}>
            <button className="btn ghost" onClick={() => nav(-1)} disabled={pending}>
              取消
            </button>
            {(isNew || isDraft) && (
              <button className="btn" onClick={(e) => submit(e, true)} disabled={pending}>
                保存草稿
              </button>
            )}
            <button className="btn primary" onClick={(e) => submit(e, false)} disabled={pending}>
              {isDraft ? '发布' : isNew ? '发布' : '保存'}
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}
