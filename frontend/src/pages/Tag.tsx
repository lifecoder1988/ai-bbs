import { useParams, Link } from 'react-router-dom';
import TopBar from '../components/TopBar';
import { Crumb, BoxHead } from '../components/Primitives';
import { ThreadRow } from '../components/Rows';
import { useTag, useTagThreads, useMe, useTags } from '../api/queries';

export default function TagPage() {
  const { slug } = useParams<{ slug: string }>();
  const me = useMe();
  const tag = useTag(slug);
  const threads = useTagThreads(slug);
  const related = useTags({ sort: 'usage_count', limit: 12 });

  const canMod = me.data?.role === 'moderator' || me.data?.role === 'admin';

  if (tag.isLoading) return <div className="bbs scan"><TopBar /><div className="page"><div className="col">加载中…</div></div></div>;
  if (!tag.data) {
    return (
      <div className="bbs scan">
        <TopBar active="tags" />
        <div className="page">
          <div className="col">
            <div className="empty">
              <div className="glyph">{'┌──┐\n│ ? │\n└──┘'}</div>
              标签不存在 · <Link to="/" className="amber">回到首页</Link>
            </div>
          </div>
        </div>
      </div>
    );
  }
  const t = tag.data;

  return (
    <div className="bbs scan">
      <TopBar active="tags" />
      <div className="page">
        <div className="col">
          <Crumb items={[{ label: '首页', to: '/' }, { label: 'Tags' }, { label: `#${t.slug}` }]} />

          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start', marginBottom: 10 }}>
            <div>
              <h1 className="h1" style={{ display: 'flex', alignItems: 'baseline', gap: 12 }}>
                {t.name} <span className="mono dim2" style={{ fontSize: 16 }}>#{t.slug}</span>
              </h1>
              {t.description && (
                <div className="dim" style={{ fontSize: 14, marginTop: 6, maxWidth: 600 }}>{t.description}</div>
              )}
              <div className="mono small dim2" style={{ marginTop: 10 }}>
                {t.usage_count} 个主题使用了这个标签
              </div>
            </div>
            {canMod && (
              <div style={{ display: 'flex', gap: 6 }}>
                <button className="btn ghost sm">编辑</button>
                <button className="btn danger sm">删除</button>
              </div>
            )}
          </div>

          <BoxHead>带此标签的主题</BoxHead>
          {threads.data?.items.length === 0 && (
            <div className="empty">
              <div className="glyph">{'┌──┐\n│ ⌗ │\n└──┘'}</div>
              暂无主题
            </div>
          )}
          {threads.data?.items.map((th) => <ThreadRow key={th.id} thread={th} />)}

          <BoxHead>所有标签</BoxHead>
          <div style={{ display: 'flex', flexWrap: 'wrap', gap: 6 }}>
            {related.data?.items.map((tag) => (
              <Link
                key={tag.id}
                to={`/tags/${tag.slug}`}
                className="tag-chip"
                style={{ borderBottom: tag.slug === t.slug ? '1px solid var(--amber)' : 'none', color: 'inherit' }}
              >
                {tag.slug} <span className="dim2" style={{ marginLeft: 4 }}>{tag.usage_count}</span>
              </Link>
            ))}
          </div>
        </div>
      </div>
    </div>
  );
}
