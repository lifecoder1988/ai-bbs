import { useState } from 'react';
import { useNavigate, Link } from 'react-router-dom';
import TopBar from '../components/TopBar';
import { Crumb } from '../components/Primitives';
import Modal from '../components/Modal';
import { useCreateBoard, useMe } from '../api/queries';
import { ApiError } from '../api/client';

export default function AdminBoardCreatePage() {
  const nav = useNavigate();
  const me = useMe();
  const create = useCreateBoard();
  const [slug, setSlug] = useState('');
  const [name, setName] = useState('');
  const [description, setDescription] = useState('');
  const [sortOrder, setSortOrder] = useState('0');
  const [errMsg, setErr] = useState<string | null>(null);

  if (me.isLoading) {
    return <div className="bbs scan"><TopBar /><div className="page"><div className="col">加载中…</div></div></div>;
  }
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
  if (me.data.role !== 'admin') {
    return (
      <div className="bbs scan">
        <TopBar />
        <div className="page">
          <div className="col">
            <div className="empty">
              <div className="glyph">{'┌──┐\n│ 403│\n└──┘'}</div>
              仅 admin 可访问此页
            </div>
          </div>
        </div>
      </div>
    );
  }

  const submit = () => {
    setErr(null);
    create.mutate(
      { slug, name, description: description || undefined, sort_order: parseInt(sortOrder, 10) || 0 },
      {
        onSuccess: (b) => nav(`/b/${b.slug}`),
        onError: (e) => setErr(e instanceof ApiError ? e.payload.message : '创建失败'),
      }
    );
  };

  return (
    <div className="bbs scan">
      <TopBar />
      <div className="page">
        <div className="col">
          <Crumb items={[{ label: '首页', to: '/' }, { label: 'Admin' }, { label: '新建版块' }]} />
          <div
            className="mono"
            style={{ color: 'var(--ink-3)', fontSize: 11, letterSpacing: '0.1em' }}
          >
            // ADMIN · BOARDS
          </div>
          <h1 className="h1" style={{ marginTop: 4, marginBottom: 6 }}>
            Board 管理
          </h1>
          <div className="dim" style={{ marginBottom: 24, fontSize: 14 }}>
            创建新版块。slug 全局唯一(含已软删),永久冻结。
          </div>
        </div>
      </div>

      <Modal
        title="┌─ 新建版块 ─────────"
        onClose={() => nav('/')}
        footer={
          <>
            <button className="btn ghost" onClick={() => nav('/')}>取消</button>
            <button className="btn primary" onClick={submit} disabled={create.isPending}>
              {create.isPending ? '创建中…' : '创建'}
            </button>
          </>
        }
      >
        <label className="label">
          SLUG <span className="counter dim">^[a-z0-9-]+$ · 3–32</span>
        </label>
        <input
          className="input mono"
          value={slug}
          onChange={(e) => setSlug(e.target.value)}
          placeholder="photography"
        />
        <div className="mono small dim2" style={{ marginTop: 4 }}>
          ↳ /b/{slug || '<slug>'} · 已删除的 slug 不可复用
        </div>

        <div style={{ height: 14 }} />
        <label className="label">显示名</label>
        <input className="input" value={name} onChange={(e) => setName(e.target.value)} placeholder="摄影与影像" />

        <div style={{ height: 14 }} />
        <label className="label">描述</label>
        <textarea
          className="textarea"
          style={{ minHeight: 64 }}
          value={description}
          onChange={(e) => setDescription(e.target.value)}
          placeholder="拍照、暗房、相机机身;胶片和数码都欢迎。"
        />

        <div style={{ height: 14 }} />
        <label className="label">排序</label>
        <input className="input mono" value={sortOrder} onChange={(e) => setSortOrder(e.target.value)} style={{ width: 100 }} />

        {errMsg && (
          <div className="mono" style={{ fontSize: 11, color: 'var(--crimson)', marginTop: 8 }}>
            ! {errMsg}
          </div>
        )}
      </Modal>
    </div>
  );
}
