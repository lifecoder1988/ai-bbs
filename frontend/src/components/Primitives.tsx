// Mono / Badge / Role / Avatar / Tag / HR / BoxHead / Crumb / Pager / ASCIIHead — 端口自 components.jsx
import { Link } from 'react-router-dom';
import type { ReactNode, HTMLAttributes } from 'react';

export function Mono({ children, className = '', ...rest }: HTMLAttributes<HTMLSpanElement>) {
  return (
    <span className={'mono ' + className} {...rest}>
      {children}
    </span>
  );
}

export function Badge({ children, tone = '' }: { children: ReactNode; tone?: string }) {
  return <span className={'badge ' + tone}>{children}</span>;
}

const ROLE_MAP: Record<string, string> = {
  admin: 'ADMIN',
  moderator: 'MOD',
  mod: 'MOD',
  user: '',
  op: 'OP',
  suspended: 'SUSPENDED',
  banned: 'BANNED',
};
const ROLE_CLASS: Record<string, string> = {
  admin: 'admin',
  moderator: 'mod',
  mod: 'mod',
  user: 'user',
  op: 'op',
};

export function Role({ r }: { r: string | undefined | null }) {
  if (!r || !ROLE_MAP[r]) return null;
  return <span className={'role ' + (ROLE_CLASS[r] ?? '')}>{ROLE_MAP[r]}</span>;
}

export function Avatar({ name = '?', size = '' }: { name?: string; size?: 'lg' | 'md' | '' }) {
  const initials = (name || '?').trim().slice(0, 2).toUpperCase();
  return <span className={'avatar ' + size}>{initials}</span>;
}

export function TagChip({ name, active = false }: { name: string; active?: boolean }) {
  return <span className={'tag-chip' + (active ? ' amber' : '')}>{name}</span>;
}

export function HR({ kind = '' }: { kind?: 'heavy' | 'dash' | '' }) {
  return <div className={'hr ' + kind}></div>;
}

export function BoxHead({ children }: { children: ReactNode }) {
  return <div className="boxhead">{children}</div>;
}

export function Crumb({ items }: { items: Array<{ label: string; to?: string }> }) {
  return (
    <div className="crumb">
      {items.map((it, i) => (
        <span key={i}>
          {i > 0 && <span className="sep">/</span>}
          {it.to ? <Link to={it.to}>{it.label}</Link> : <span>{it.label}</span>}
        </span>
      ))}
    </div>
  );
}

export function Pager({ cur = 1, total = 1 }: { cur?: number; total?: number }) {
  const pages = [];
  for (let i = 1; i <= total; i++) pages.push(i);
  return (
    <div className="pager">
      <a href="#" onClick={(e) => e.preventDefault()}>
        ‹
      </a>
      {pages.map((p) =>
        p === cur ? (
          <span key={p} className="cur">
            {p}
          </span>
        ) : (
          <a key={p} href="#" onClick={(e) => e.preventDefault()}>
            {p}
          </a>
        )
      )}
      <a href="#" onClick={(e) => e.preventDefault()}>
        ›
      </a>
    </div>
  );
}

export function ASCIIHead({ children }: { children: string }) {
  return (
    <div className="mono" style={{ color: 'var(--ink-3)', fontSize: 12, marginBottom: 14, whiteSpace: 'pre' }}>
      ┌─ {children} {'─'.repeat(Math.max(2, 60 - String(children).length))}┐
    </div>
  );
}
