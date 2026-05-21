import type { ReactNode } from 'react';

export default function StateBox({ code, label }: { code: string; label: ReactNode }) {
  return (
    <div
      style={{
        background: 'var(--bg-card)',
        border: '1px solid var(--rule)',
        padding: '20px 22px',
        textAlign: 'center',
      }}
    >
      <div
        className="mono"
        style={{ fontSize: 28, color: 'var(--crimson)', fontWeight: 700, letterSpacing: '0.04em' }}
      >
        {code}
      </div>
      <div className="dim" style={{ marginTop: 6, fontSize: 13 }}>
        {label}
      </div>
    </div>
  );
}
