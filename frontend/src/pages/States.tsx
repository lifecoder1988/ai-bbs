// 静态展示页:全局状态规范(loading / empty / 4xx / 5xx / toast)。
// 设计稿原样移植,无 API 调用。
import TopBar from '../components/TopBar';
import { BoxHead, Mono } from '../components/Primitives';
import StateBox from '../components/StateBox';

export default function StatesPage() {
  return (
    <div className="bbs scan" style={{ background: 'var(--bg)' }}>
      <TopBar />
      <div className="page">
        <div className="col">
          <div className="mono" style={{ color: 'var(--ink-3)', fontSize: 11, letterSpacing: '0.1em' }}>
            // APPENDIX A
          </div>
          <h1 className="h1" style={{ marginTop: 4, marginBottom: 18 }}>
            全局状态规范
          </h1>

          <BoxHead>列表 LOADING · skeleton</BoxHead>
          <div>
            {[1, 2, 3].map((i) => (
              <div className="thread-row" key={i}>
                <div className="pin" />
                <div>
                  <div className="title">
                    <span className="skel" style={{ width: 280 + i * 40 }}>
                      &nbsp;
                    </span>
                  </div>
                  <div className="sub">
                    <span className="skel mono" style={{ width: 160 }}>
                      &nbsp;
                    </span>
                  </div>
                </div>
                <div className="stats">
                  <span className="skel" style={{ width: 30 }}>
                    &nbsp;
                  </span>
                </div>
              </div>
            ))}
          </div>

          <BoxHead>EMPTY · 空状态</BoxHead>
          <div style={{ background: 'var(--bg-card)', border: '1px solid var(--rule)' }}>
            <div className="empty">
              <div className="glyph">{'┌──┐\n│ ? │\n└──┘'}</div>
              还没有人发帖,<a href="#" className="amber">来当第一个</a>。
            </div>
          </div>

          <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 16, marginTop: 24 }}>
            <StateBox code="403" label="无权访问此内容" />
            <StateBox code="404" label="内容不存在 · 已被删除或从未存在" />
            <StateBox
              code="5xx"
              label={
                <>
                  服务出错 · trace_id: <Mono className="amber">a8f3-1c4e-902b-66dd</Mono>
                </>
              }
            />
            <StateBox code="429" label="操作太频繁,稍后再试" />
          </div>

          <BoxHead>TOAST</BoxHead>
          <div style={{ position: 'relative', height: 80, border: '1px dashed var(--rule)', background: 'var(--bg-card)' }}>
            <div className="toast" style={{ position: 'absolute', right: 16, bottom: 16 }}>
              ✓ 已保存草稿
            </div>
          </div>
          <div
            style={{
              position: 'relative',
              height: 80,
              border: '1px dashed var(--rule)',
              background: 'var(--bg-card)',
              marginTop: 10,
            }}
          >
            <div className="toast err" style={{ position: 'absolute', right: 16, bottom: 16 }}>
              ! 操作太频繁,稍后再试
            </div>
          </div>

          <BoxHead>BUTTON · LOADING</BoxHead>
          <div style={{ display: 'flex', gap: 10 }}>
            <button className="btn primary" disabled>
              <span className="mono">◐</span> 登录中…
            </button>
            <button className="btn" disabled>
              保存中…
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}
