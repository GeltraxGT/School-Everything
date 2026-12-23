import type { CSSProperties, ReactNode } from 'react';
import { Link, useLocation } from 'react-router-dom';
import { InitialsAvatar } from './ui-lavender';

// Shared data display. One colour, one meaning, on every screen:
//   money  blue    amounts, information, anything in progress
//   good   green   done: paid, present, enrolled, approved
//   wait   amber   waiting or partial: late, requested, submitted
//   alert  orange  needs attention: overdue, absent, failed
//   rest   grey    the remainder, or nothing to act on
// The tones are aliases of theme tokens (index.css), so every theme
// follows. A tone never stands alone: a word or number is beside it.

export type Tone = 'money' | 'good' | 'wait' | 'alert' | 'rest';

export const toneFill = (tone: Tone) => `var(--tone-${tone})`;
const toneText: Record<Tone, string> = {
  money: 'var(--color-statusInfo)',
  good: 'var(--color-statusSuccess)',
  wait: 'var(--color-statusWarning)',
  alert: 'var(--color-statusDanger)',
  rest: 'var(--color-textTextSecondary)',
};

const TONES: Record<Tone, string[]> = {
  money: ['issued', 'open', 'running', 'scheduled', 'published', 'info', 'reconciled', 'renewed'],
  good: ['paid', 'enrolled', 'approved', 'accepted', 'converted', 'succeeded', 'active', 'present', 'recorded', 'marked', 'returned', 'on', 'promoted', 'available', 'allotted'],
  wait: ['partially_paid', 'requested', 'submitted', 'under_review', 'queued', 'pending', 'late', 'warning', 'warn', 'marks_open', 'not marked', 'maintenance'],
  alert: ['overdue', 'rejected', 'withdrawn', 'failed', 'absent', 'error', 'reversed', 'lost'],
  rest: ['closed', 'draft', 'archived', 'void', 'transferred', 'alumni', 'inactive', 'off'],
};
const TONE_BY_STATUS = new Map((Object.keys(TONES) as Tone[]).flatMap((t) => TONES[t].map((s) => [s, t] as const)));

export const statusTone = (status: string): Tone => TONE_BY_STATUS.get(status.toLowerCase()) ?? 'rest';

export function StatusChip({ tone, testId, children }: { tone: Tone; testId?: string; children: string }) {
  return (
    <span data-testid={testId} className="status-pill" style={{ '--tone': toneFill(tone), color: toneText[tone] } as CSSProperties}>
      <span>{children}</span>
    </span>
  );
}

/** A record's status, coloured by the shared map above. */
export const StatusPill = ({ status, testId }: { status: string; testId?: string }) => (
  <StatusChip tone={statusTone(status)} testId={testId}>{status.replace(/_/g, ' ')}</StatusChip>
);

/** A person in a table row: initials, then the name. */
export const Person = ({ name }: { name: string }) => (
  <span className="person" style={{ display: 'inline-flex', alignItems: 'center', gap: 'var(--spacing-md)' }}>
    <span aria-hidden="true" style={{ flexShrink: 0 }}><InitialsAvatar name={name} size="sm" /></span>
    {name}
  </span>
);

/** Round arrow link: the one way a card opens its full list. */
export function CardLink({ to, label }: { to: string; label: string }) {
  return (
    <Link to={to} aria-label={label} title={label} className="chart-link">
      <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.75" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
        <path d="M7 17 17 7M9 7h8v8" />
      </svg>
    </Link>
  );
}

/** Card with a title and, when there is a list behind it, a link. */
export function DataCard({ title, to, linkLabel, testId, area, children }: { title: string; to?: string; linkLabel?: string; testId?: string; area?: string; children: ReactNode }) {
  // On its own page a card needs no link to itself.
  const here = useLocation().pathname;
  return (
    <section data-testid={testId} aria-label={title} className={`card${area ? ` ${area}` : ''}`} style={{ minWidth: 0, display: 'flex', flexDirection: 'column' }}>
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 'var(--spacing-md)', minHeight: 'var(--touch-min-target)', marginBottom: 'var(--spacing-md)' }}>
        <h2 style={{ fontSize: 'var(--text-headline-size)', fontWeight: 500, margin: 0 }}>{title}</h2>
        {to && to.split('?')[0] !== here ? <CardLink to={to} label={linkLabel ?? `Open ${title.toLowerCase()}`} /> : null}
      </div>
      {children}
    </section>
  );
}

export interface Segment {
  label: string;
  value: number;
  tone: Tone;
  /** Shown instead of the raw value, e.g. formatted money. */
  text?: string;
}

/** A total drawn as ticks: each part fills its share, the rest stays
 *  short and grey. The key carries the numbers. */
export function TickBar({ segments, total, legend = true }: { segments: Segment[]; total?: number; legend?: boolean }) {
  const sum = segments.reduce((n, s) => n + s.value, 0);
  const all = Math.max(total ?? sum, sum, 0);
  return (
    <div>
      <div className="ticks" aria-hidden="true">
        {segments.filter((s) => s.value > 0).map((s) => (
          <span key={s.label} style={{ width: `${(s.value / all) * 100}%`, '--tone': toneFill(s.tone) } as CSSProperties} />
        ))}
        <span className="ticks-rest" />
      </div>
      {legend ? (
        <dl className="tick-key">
          {segments.map((s) => (
            <div key={s.label}>
              <dt><span className="dot" style={{ background: toneFill(s.tone) }} aria-hidden="true" />{s.label}</dt>
              <dd className="tabular">{s.text ?? s.value.toLocaleString('en-IN')}</dd>
            </div>
          ))}
        </dl>
      ) : null}
    </div>
  );
}

export const attendanceParts = (a: { present: number; late: number; absent: number }): Segment[] => [
  { label: 'Present', value: a.present, tone: 'good' },
  { label: 'Late', value: a.late, tone: 'wait' },
  { label: 'Absent', value: a.absent, tone: 'alert' },
];

/** One tick row inside a table or list, with its own number. */
export function MiniTicks({ value, tone, text }: { value: number; tone: Tone; text: string }) {
  return (
    <span className="mini-ticks">
      <span className="ticks" aria-hidden="true">
        <span style={{ width: `${Math.min(Math.max(value, 0), 1) * 100}%`, '--tone': toneFill(tone) } as CSSProperties} />
        <span className="ticks-rest" />
      </span>
      <span className="tabular">{text}</span>
    </span>
  );
}

export interface Folder {
  label: string;
  value: string;
  sub: string;
  tone: Tone;
  to: string;
  active?: boolean;
}

/** Folder tabs: each one is a filter, not decoration. */
export function FolderRow({ folders, testId }: { folders: Folder[]; testId?: string }) {
  return (
    <nav data-testid={testId} aria-label="Quick filters" className="folders">
      {folders.map((f) => (
        <Link key={f.label} to={f.to} className="folder" aria-current={f.active ? 'true' : undefined} style={{ '--tone': toneFill(f.tone), '--tone-text': toneText[f.tone] } as CSSProperties}>
          <span className="folder-tab" aria-hidden="true" />
          <span className="folder-paper" aria-hidden="true" />
          <span className="folder-front">
            <span className="folder-label">{f.label}</span>
            <span className="folder-value tabular">{f.value}</span>
            <span className="folder-sub">{f.sub}</span>
          </span>
        </Link>
      ))}
    </nav>
  );
}

/** Secondary line: empty states and notes. */
export function Quiet({ children }: { children: ReactNode }) {
  return <p style={{ color: 'var(--color-textTextSecondary)' }}>{children}</p>;
}

export interface Row {
  id: string;
  title: string;
  sub: string;
  to?: string;
  trailing?: ReactNode;
}

/** Short ranked list: who or what needs a look, one tap from detail. */
export function RowList({ rows, empty }: { rows: Row[]; empty: string }) {
  if (rows.length === 0) return <Quiet>{empty}</Quiet>;
  return (
    <ul className="row-list">
      {rows.map((r) => {
        const body = (
          <>
            <span style={{ minWidth: 0 }}>
              <span className="row-title">{r.title}</span>
              <span className="row-sub">{r.sub}</span>
            </span>
            {r.trailing ? <span className="row-trailing">{r.trailing}</span> : null}
          </>
        );
        return <li key={r.id}>{r.to ? <Link to={r.to}>{body}</Link> : <div className="row">{body}</div>}</li>;
      })}
    </ul>
  );
}

export interface Fact {
  label: string;
  value: ReactNode;
}

/** Label and value pairs for detail and settings cards. */
export function Facts({ items }: { items: Fact[] }) {
  return (
    <dl className="facts">
      {items.map((i) => (
        <div key={i.label}>
          <dt>{i.label}</dt>
          <dd className="tabular">{i.value}</dd>
        </div>
      ))}
    </dl>
  );
}
