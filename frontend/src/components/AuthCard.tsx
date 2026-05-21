import type { ReactNode } from 'react';

export default function AuthCard({ children, footer }: { children: ReactNode; footer?: ReactNode }) {
  return (
    <div
      style={{
        flex: 1,
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
        padding: '40px 20px',
        background: 'var(--bg)',
      }}
    >
      <div style={{ width: 400, maxWidth: '100%' }}>
        <div style={{ textAlign: 'center', marginBottom: 28 }}>
          <div className="mono" style={{ fontSize: 12, color: 'var(--ink-3)', letterSpacing: '0.2em' }}>
            BULLETIN BOARD SYSTEM
          </div>
          <div
            className="mono"
            style={{ fontSize: 32, fontWeight: 700, color: 'var(--ink)', marginTop: 6, letterSpacing: '0.04em' }}
          >
            ▣ B B S
          </div>
          <div className="mono" style={{ fontSize: 11, color: 'var(--ink-4)', marginTop: 8, letterSpacing: '0.08em' }}>
            EST. 1998 · v1.0.0
          </div>
        </div>
        <div
          className="card"
          style={{
            padding: '28px 28px 24px',
            border: '1px solid var(--ink)',
            background: 'var(--bg-card)',
            boxShadow: '4px 4px 0 var(--ink)',
          }}
        >
          {children}
        </div>
        {footer && (
          <div className="mono" style={{ textAlign: 'center', fontSize: 11, color: 'var(--ink-3)', marginTop: 16 }}>
            {footer}
          </div>
        )}
      </div>
    </div>
  );
}
