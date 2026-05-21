import { useState } from 'react';
import { Link } from 'react-router-dom';
import TopBar from '../components/TopBar';
import { BoardRow } from '../components/Rows';
import { HR } from '../components/Primitives';
import { useBoards, useMe } from '../api/queries';

export default function HomePage() {
  const [includeArchived, setIncludeArchived] = useState(false);
  const me = useMe();
  const boards = useBoards(includeArchived);
  const isAdmin = me.data?.role === 'admin';

  return (
    <div className="bbs scan">
      <TopBar active="boards" />
      <div className="page">
        <div className="col">
          <div style={{ display: 'flex', alignItems: 'baseline', justifyContent: 'space-between', marginBottom: 18 }}>
            <div>
              <div className="mono" style={{ color: 'var(--ink-3)', fontSize: 11, textTransform: 'uppercase', letterSpacing: '0.1em' }}>
                // INDEX
              </div>
              <h1 className="h1" style={{ marginTop: 4 }}>版块</h1>
              <div className="dim" style={{ fontSize: 13, marginTop: 4 }}>
                {boards.isLoading ? '加载中…' : `共 ${boards.data?.length ?? 0} 个`}
              </div>
            </div>
            <div style={{ display: 'flex', gap: 10, alignItems: 'center' }}>
              <label className="mono small dim" style={{ display: 'flex', alignItems: 'center', gap: 6, cursor: 'pointer' }}>
                <input
                  type="checkbox"
                  checked={includeArchived}
                  onChange={(e) => setIncludeArchived(e.target.checked)}
                  style={{ accentColor: 'var(--amber)' }}
                />
                显示归档
              </label>
              {isAdmin && (
                <Link to="/admin/boards/new" className="btn primary" style={{ borderBottom: 'none' }}>
                  + 新建版块
                </Link>
              )}
            </div>
          </div>
          <HR kind="heavy" />
          <div style={{ marginTop: 14 }}>
            {boards.data?.map((b) => <BoardRow key={b.id} board={b} />)}
          </div>
          <div className="mono" style={{ marginTop: 24, color: 'var(--ink-4)', fontSize: 11, textAlign: 'center' }}>
            ╌╌╌ END OF LIST ╌╌╌
          </div>
        </div>
      </div>
    </div>
  );
}
