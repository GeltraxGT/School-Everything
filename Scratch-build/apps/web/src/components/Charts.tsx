import { useEffect, useId, useRef, useState, type CSSProperties } from 'react';
import { Link } from 'react-router-dom';
import { DataCard, toneFill, type Tone } from './Data';
import { formatCount, formatMoney } from '../lib/format';
import type { AttendanceClass, AttendanceDay } from '../lib/types';

// Dashboard charts, drawn as plain SVG: striped step-down columns,
// striped share bars, a stepped line over vertical stripes, and
// weekday dot columns. Colours come from tokens, so every theme
// works. Each chart carries its numbers as text or an aria-label:
// colour and shape are never the only cue.

const BLUE = 'var(--tone-money)';
const ALERT = 'var(--tone-alert)';
const SURFACE = 'var(--color-surfaceSurface)';
const mix = (color: string, pct: number) => `color-mix(in srgb, ${color} ${pct}%, ${SURFACE})`;

function useSize() {
  const ref = useRef<HTMLDivElement>(null);
  const [{ width, height }, setSize] = useState({ width: 0, height: 0 });
  useEffect(() => {
    if (!ref.current) return;
    const ro = new ResizeObserver(([entry]) => setSize({ width: entry.contentRect.width, height: entry.contentRect.height }));
    ro.observe(ref.current);
    return () => ro.disconnect();
  }, []);
  return [ref, width, height] as const;
}

// ---------------------------------------------------------------------------
// Step-down columns. Bars start at zero, tallest first; the slanted
// pieces join one column to the next.
// ---------------------------------------------------------------------------

export interface FunnelStep {
  name: string;
  value: number;
  to: string;
  /** Needs attention: drawn in the alert tone. */
  alert?: boolean;
}

const PLOT_TOP = 104;
const FUNNEL_HEIGHT = 340;

function niceStep(max: number): number {
  const raw = max / 4;
  const pow = 10 ** Math.floor(Math.log10(raw));
  return ([1, 2, 2.5, 5, 10].find((m) => m * pow >= raw) ?? 10) * pow;
}

export function StepDownChart({ title, testId, area, total, currency, steps }: { title: string; testId: string; area?: string; total: number; currency: string; steps: FunnelStep[] }) {
  const id = useId();
  const [ref, width] = useSize();
  const [hover, setHover] = useState<number | null>(null);
  const sorted = [...steps].sort((a, b) => b.value - a.value);
  const max = Math.max(...sorted.map((s) => s.value), 1);
  const active = hover ?? Math.max(sorted.findIndex((s) => s.name === 'Collected'), 0);
  const axis = width > 560 ? 64 : 0;
  const col = Math.max((width - axis) / sorted.length, 0);
  const bar = col * 0.88;
  const y = (v: number) => FUNNEL_HEIGHT - (v / max) * (FUNNEL_HEIGHT - PLOT_TOP - 16);
  const step = niceStep(max);
  const ticks = Array.from({ length: Math.floor(max / step) + 1 }, (_, i) => i * step);
  const short = (v: number) => new Intl.NumberFormat('en-IN', { notation: 'compact', maximumFractionDigits: 1 }).format(v);
  const tip = hover === null ? null : sorted[hover];
  return (
    <DataCard title={title} testId={testId} area={area} to="/finance/invoices" linkLabel="Open invoices">
      <div ref={ref} style={{ position: 'relative', height: FUNNEL_HEIGHT, marginTop: 'auto' }}>
        <svg width={width} height={FUNNEL_HEIGHT} aria-hidden="true" style={{ display: 'block' }}>
          <defs>
            <linearGradient id={`${id}f`} x1="0" y1="0" x2="0" y2="1">
              <stop offset="0" style={{ stopColor: BLUE }} />
              <stop offset="1" style={{ stopColor: mix(BLUE, 25) }} />
            </linearGradient>
            <linearGradient id={`${id}a`} x1="0" y1="0" x2="0" y2="1">
              <stop offset="0" style={{ stopColor: ALERT }} />
              <stop offset="1" style={{ stopColor: mix(ALERT, 25) }} />
            </linearGradient>
            <linearGradient id={`${id}c`} x1="0" y1="0" x2="0" y2="1">
              <stop offset="0" style={{ stopColor: mix(BLUE, 55) }} />
              <stop offset="1" style={{ stopColor: mix(BLUE, 8) }} />
            </linearGradient>
            <linearGradient id={`${id}h`} x1="0" y1="0" x2="0" y2="1">
              <stop offset="0" style={{ stopColor: BLUE, stopOpacity: 0 }} />
              <stop offset="1" style={{ stopColor: BLUE, stopOpacity: 0.28 }} />
            </linearGradient>
            <pattern id={`${id}s`} width="9" height="9" patternUnits="userSpaceOnUse" patternTransform="rotate(45)">
              <rect width="2.5" height="9" style={{ fill: SURFACE }} />
            </pattern>
          </defs>
          {axis > 0
            ? ticks.map((t) => (
                <text key={t} x={0} y={Math.min(y(t) + 4, FUNNEL_HEIGHT - 2)} fontSize="12" style={{ fill: 'var(--color-textTextMuted)' }}>
                  {short(t)}
                </text>
              ))
            : null}
          {col > 0 &&
            sorted.map((s, i) => {
              const x = axis + i * col;
              const top = y(s.value);
              const next = sorted[i + 1];
              const on = i === active;
              const tone = s.alert ? ALERT : BLUE;
              const w = next ? bar : col;
              const r = Math.min(10, w / 2, FUNNEL_HEIGHT - top);
              const shape = `M${x},${FUNNEL_HEIGHT} V${top + r} Q${x},${top} ${x + r},${top} H${x + w - r} Q${x + w},${top} ${x + w},${top + r} V${FUNNEL_HEIGHT} Z`;
              return (
                <g key={s.name}>
                  {on ? <rect x={x} y={0} width={col} height={FUNNEL_HEIGHT} fill={`url(#${id}h)`} /> : null}
                  <line x1={x + 0.5} x2={x + 0.5} y1={0} y2={FUNNEL_HEIGHT} style={{ stroke: 'var(--color-surfaceDivider)' }} />
                  {next ? <polygon className="chart-fade" points={`${x + bar},${top + r} ${x + col},${y(next.value)} ${x + col},${FUNNEL_HEIGHT} ${x + bar},${FUNNEL_HEIGHT}`} fill={`url(#${id}c)`} /> : null}
                  <path d={shape} className="chart-grow" style={{ fill: on ? tone : `url(#${id}${s.alert ? 'a' : 'f'})`, '--i': i } as CSSProperties} />
                  {on ? null : <path d={shape} className="chart-grow" fill={`url(#${id}s)`} style={{ '--i': i } as CSSProperties} />}
                  {on ? null : <rect x={x + bar / 2 - 15} y={top - 13} width={30} height={6} rx={3} style={{ fill: mix(tone, 65) }} />}
                </g>
              );
            })}
        </svg>
        <div style={{ position: 'absolute', inset: `0 0 0 ${axis}px`, display: 'grid', gridTemplateColumns: `repeat(${sorted.length}, minmax(0, 1fr))` }}>
          {sorted.map((s, i) => (
            <Link
              key={s.name}
              to={s.to}
              onPointerEnter={() => setHover(i)}
              onPointerLeave={() => setHover(null)}
              onFocus={() => setHover(i)}
              onBlur={() => setHover(null)}
              aria-label={`${s.name}: ${formatMoney(s.value, currency)}`}
              style={{ padding: `var(--spacing-xs) ${axis > 0 ? 'var(--spacing-lg)' : 'var(--spacing-xs)'}`, textDecoration: 'none', color: i === active ? 'var(--color-textTextPrimary)' : 'var(--color-textTextMuted)', overflow: 'hidden' }}
            >
              <span style={{ display: 'block', fontSize: 'var(--text-caption-size)' }}>{s.name}</span>
              <span className="tnum" style={{ display: 'block', textAlign: 'left', fontSize: axis > 0 ? 'var(--text-display-size)' : 'var(--text-body-size)', lineHeight: 1.3, fontWeight: 500, letterSpacing: '-0.02em' }}>
                {axis > 0 ? formatMoney(s.value, currency) : short(s.value)}
              </span>
            </Link>
          ))}
        </div>
        {tip && hover !== null && axis > 0 ? (
          <div className="chart-badge" style={{ top: Math.max(y(tip.value) - 48, PLOT_TOP - 16), left: Math.min(Math.max(axis + hover * col + bar / 2, 120), width - 120) }}>
            <strong>{formatMoney(tip.value, currency)}</strong> {tip.name.toLowerCase()}
            {total > 0 && tip.value !== total ? <> · <strong>{Math.round((tip.value / total) * 100)}%</strong> of invoiced</> : null}
          </div>
        ) : null}
      </div>
    </DataCard>
  );
}

// ---------------------------------------------------------------------------
// Total with striped share bars.
// ---------------------------------------------------------------------------

export function ShareBarsCard({ title, testId, area, total, chip, currency, to, linkLabel, parts, emptyText }: { title: string; testId: string; area?: string; total: number; chip: string; currency: string; to: string; linkLabel: string; parts: { label: string; value: number }[]; emptyText: string }) {
  // One hue: methods are parts of the same money, not statuses.
  const colors = [100, 72, 50, 34].map((pct) => mix(BLUE, pct));
  // Four rows fit the card; anything past the third method is summed.
  const rows = parts.length > 4 ? [...parts.slice(0, 3), { label: 'Other', value: parts.slice(3).reduce((n, p) => n + p.value, 0) }] : parts;
  return (
    <DataCard title={title} testId={testId} area={area} to={to} linkLabel={linkLabel}>
      <div style={{ display: 'flex', alignItems: 'center', flexWrap: 'wrap', gap: 'var(--spacing-md)', paddingBottom: 'var(--spacing-xl)', borderBottom: '1px solid var(--color-surfaceBorder)' }}>
        <span className="chart-figure">{formatMoney(total, currency)}</span>
        <span className="chart-chip">{chip}</span>
      </div>
      <div style={{ display: 'grid', gap: 'var(--spacing-xl)', marginTop: 'auto', paddingTop: 'var(--spacing-xl)' }}>
        {rows.length === 0 ? <p style={{ color: 'var(--color-textTextSecondary)' }}>{emptyText}</p> : null}
        {rows.map((p, i) => (
          <div key={p.label}>
            <div style={{ display: 'flex', justifyContent: 'space-between', gap: 'var(--spacing-md)', marginBottom: 'var(--spacing-sm)' }}>
              <span style={{ color: 'var(--color-textTextSecondary)' }}>{p.label}</span>
              <span className="tnum" style={{ fontWeight: 500 }}>{formatMoney(p.value, currency)}</span>
            </div>
            <div className="chart-track" aria-hidden="true">
              <div className="chart-track-fill" style={{ width: `${total > 0 ? Math.min((p.value / total) * 100, 100) : 0}%`, '--bar': colors[i] } as React.CSSProperties} />
            </div>
          </div>
        ))}
      </div>
    </DataCard>
  );
}

// ---------------------------------------------------------------------------
// Attendance trend: present and absent share per marked day, stepped,
// on one honest 0 to 100% axis.
// ---------------------------------------------------------------------------

const shortDay = (iso: string) => new Date(`${iso}T00:00:00`).toLocaleDateString('en-IN', { day: 'numeric', month: 'short' });
const pct = (r: number) => `${Math.round(r * 100)}%`;
const TREND_MIN_HEIGHT = 200;

export function AttendanceTrend({ title, testId, area, days }: { title: string; testId: string; area?: string; days: AttendanceDay[] }) {
  const id = useId();
  const [ref, width, height] = useSize();
  const [hover, setHover] = useState<number | null>(null);
  const last = days.length - 1;
  const at = Math.min(hover ?? last, last);
  const dx = days.length > 0 ? width / days.length : 0;
  const share = (d: AttendanceDay, key: 'present' | 'absent') => (d.marked > 0 ? d[key] / d.marked : 0);
  const y = (r: number) => height - 1 - r * (height - 8);
  const line = (key: 'present' | 'absent') => days.map((d, i) => `${i === 0 ? 'M' : 'L'}${i * dx},${y(share(d, key))} H${(i + 1) * dx}`).join(' ');
  const series = [
    { key: 'present', label: 'Present', tone: 'good' },
    { key: 'absent', label: 'Absent', tone: 'alert' },
  ] as const;
  const labels = days.length > 0 ? [...new Set([0, Math.floor(last / 2), last])] : [];
  return (
    <DataCard title={title} testId={testId} area={area} to="/academics/attendance" linkLabel="Open attendance">
      {days.length === 0 ? (
        <p style={{ color: 'var(--color-textTextSecondary)' }}>No attendance marked yet. The daily rate appears here after the first register closes.</p>
      ) : (
        <>
          <dl className="tick-key" style={{ marginTop: 0, marginBottom: 'var(--spacing-lg)' }}>
            {series.map((s) => (
              <div key={s.key}>
                <dt><span className="dot" style={{ background: toneFill(s.tone) }} aria-hidden="true" />{s.label}</dt>
                <dd className="tabular">{pct(share(days[at], s.key))}</dd>
              </div>
            ))}
            <div>
              <dt>Day</dt>
              <dd className="tabular">{shortDay(days[at].date)}</dd>
            </div>
          </dl>
          <div
            ref={ref}
            role="img"
            aria-label={`Daily attendance from ${shortDay(days[0].date)} to ${shortDay(days[last].date)}. Latest: ${pct(share(days[last], 'present'))} present, ${pct(share(days[last], 'absent'))} absent.`}
            style={{ position: 'relative', flex: '1 1 auto', minHeight: TREND_MIN_HEIGHT }}
            onPointerMove={(e) => {
              const box = e.currentTarget.getBoundingClientRect();
              setHover(Math.min(Math.max(Math.floor(((e.clientX - box.left) / box.width) * days.length), 0), last));
            }}
            onPointerLeave={() => setHover(null)}
          >
            {width > 0 ? (
              <svg width={width} height={height} aria-hidden="true" style={{ position: 'absolute', inset: 0, overflow: 'visible' }}>
                <defs>
                  {series.map((s) => (
                    <linearGradient key={s.key} id={`${id}${s.key}`} x1="0" y1="0" x2="0" y2="1">
                      <stop offset="0" style={{ stopColor: toneFill(s.tone), stopOpacity: 0.2 }} />
                      <stop offset="1" style={{ stopColor: toneFill(s.tone), stopOpacity: 0.02 }} />
                    </linearGradient>
                  ))}
                </defs>
                {[0.5, 1].map((r) => (
                  <g key={r}>
                    <line x1={0} x2={width} y1={y(r)} y2={y(r)} style={{ stroke: 'var(--color-surfaceDivider)' }} />
                  </g>
                ))}
                <rect x={at * dx} y={0} width={dx} height={height} style={{ fill: 'var(--color-surfaceChip)', opacity: 0.7 }} />
                {series.map((s) => (
                  <g key={s.key} className="chart-draw">
                    <path d={`${line(s.key)} V${height} H0 Z`} fill={`url(#${id}${s.key})`} />
                    <path d={line(s.key)} fill="none" strokeWidth="2.5" strokeLinejoin="round" style={{ stroke: toneFill(s.tone) }} />
                  </g>
                ))}
                {[0.5, 1].map((r) => (
                  <text key={r} x={0} y={y(r) + 14} fontSize="12" style={{ fill: 'var(--color-textTextSecondary)' }}>{pct(r)}</text>
                ))}
                <line x1={0} x2={width} y1={height - 0.5} y2={height - 0.5} style={{ stroke: 'var(--color-surfaceBorder)' }} />
              </svg>
            ) : null}
          </div>
          <div style={{ display: 'flex', justifyContent: 'space-between', marginTop: 'var(--spacing-sm)', fontSize: 'var(--text-caption-size)', color: 'var(--color-textTextSecondary)' }}>
            {labels.map((i) => <span key={i}>{shortDay(days[i].date)}</span>)}
          </div>
        </>
      )}
    </DataCard>
  );
}

// ---------------------------------------------------------------------------
// Attendance by class: one split bar per class.
// ---------------------------------------------------------------------------

export function ClassBars({ testId, area, classes }: { testId: string; area?: string; classes: AttendanceClass[] }) {
  // Lowest attendance first: the class to look at is at the top.
  const rows = classes.filter((c) => c.marked > 0).sort((a, b) => a.present / a.marked - b.present / b.marked).slice(0, 6);
  return (
    <DataCard title="Attendance by class" testId={testId} area={area} to="/academics/classes" linkLabel="Open classes">
      {rows.length === 0 ? <p style={{ color: 'var(--color-textTextSecondary)' }}>No attendance marked yet.</p> : null}
      <div style={{ display: 'grid', gap: 'var(--spacing-xl)' }}>
        {rows.map((c) => {
          const parts: { label: string; value: number; tone: Tone }[] = [
            { label: 'present', value: c.present, tone: 'good' },
            { label: 'late', value: c.late, tone: 'wait' },
            { label: 'absent', value: c.absent, tone: 'alert' },
          ];
          return (
            <div key={c.structure_id}>
              <div style={{ display: 'flex', justifyContent: 'space-between', gap: 'var(--spacing-md)', marginBottom: 'var(--spacing-sm)' }}>
                <span>{c.name}</span>
                <span className="tabular" style={{ fontWeight: 500 }}>{pct(c.present / c.marked)} present</span>
              </div>
              <div className="split-bar" aria-hidden="true">
                {parts.filter((p) => p.value > 0).map((p) => (
                  <span key={p.label} style={{ flexGrow: p.value, background: toneFill(p.tone) }} />
                ))}
              </div>
              <div className="tabular" style={{ marginTop: 'var(--spacing-xs)', fontSize: 'var(--text-caption-size)', color: 'var(--color-textTextSecondary)' }}>
                {pct(c.late / c.marked)} late, {pct(c.absent / c.marked)} absent
              </div>
            </div>
          );
        })}
      </div>
    </DataCard>
  );
}

// ---------------------------------------------------------------------------
// Gauge card: how much of the billed money is in, on solid ink, with
// the one action that moves it.
// ---------------------------------------------------------------------------

export function CollectionGauge({ collected, overdue, invoiced, currency, overdueCount }: { collected: number; overdue: number; invoiced: number; currency: string; overdueCount?: number }) {
  const notDue = Math.max(invoiced - collected - overdue, 0);
  const total = Math.max(invoiced, 1);
  // Half circle, radius 120: each part is a dash of the arc length.
  const ARC = Math.PI * 120;
  const GAP = 5;
  let offset = 0;
  const parts = [
    { label: 'Collected', value: collected, tone: 'money' as Tone, width: 14 },
    { label: 'Overdue', value: overdue, tone: 'alert' as Tone, width: 14 },
    { label: 'Not due yet', value: notDue, tone: null, width: 5 },
  ].map((p) => {
    const len = (p.value / total) * ARC;
    const part = { ...p, len: Math.max(len - GAP, 0), start: offset };
    offset += len;
    return part;
  });
  const stroke = (tone: Tone | null) => (tone ? toneFill(tone) : 'currentColor');
  return (
    <section data-testid="dashboard-hero" className="bento-side ink-card" aria-label={`${pct(collected / total)} of fees collected, ${formatMoney(overdue, currency)} overdue`}>
      <h2 style={{ fontSize: 'var(--text-headline-size)', fontWeight: 500, margin: 0 }}>Fees collected</h2>
      <div className="gauge">
        <svg viewBox="0 0 280 150" aria-hidden="true">
          {parts.filter((p) => p.value > 0).map((p) => (
            <path key={p.label} d="M20 140 A120 120 0 0 1 260 140" fill="none" strokeWidth={p.width} strokeDasharray={`${p.len} ${ARC * 2}`} strokeDashoffset={-p.start} strokeOpacity={p.tone ? 1 : 0.35} style={{ stroke: stroke(p.tone) }} />
          ))}
        </svg>
        <span className="chart-figure">{pct(collected / total)}</span>
      </div>
      <dl className="ink-key">
        {parts.map((p) => (
          <div key={p.label}>
            <dt><span className="dot" style={{ background: stroke(p.tone), opacity: p.tone ? 1 : 0.5 }} aria-hidden="true" />{p.label}</dt>
            <dd className="tabular">{formatMoney(p.value, currency)}</dd>
          </div>
        ))}
      </dl>
      {overdue > 0 ? (
        <Link to="/finance/invoices?status=overdue" data-testid="hero-promo-cta" className="ink-cta">
          {overdueCount ? `Review ${formatCount(overdueCount)} overdue ${overdueCount === 1 ? 'invoice' : 'invoices'}` : 'Review overdue invoices'}
        </Link>
      ) : null}
    </section>
  );
}
