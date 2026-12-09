import { Link } from 'react-router-dom';

// One KPI tile (D12 bento tile, D09 number). A KPI is always a link
// to its filtered destination: the drill-down rule. The value is a
// tabular numeral; the label names what it counts; the sub-label
// names the destination in words so the link target is predictable.
// Soft Lavender Campus restyle: flat white card, 22 radius, no
// shadow (only floating elements get a shadow).
export interface Kpi {
  testId: string;
  label: string;
  value: string;
  sub: string;
  to: string;
  tone?: 'default' | 'success' | 'warning' | 'danger' | 'info';
}

const toneColor: Record<NonNullable<Kpi['tone']>, string> = {
  default: 'var(--color-textTextPrimary)',
  success: 'var(--color-statusSuccess)',
  warning: 'var(--color-statusWarning)',
  danger: 'var(--color-statusDanger)',
  info: 'var(--color-statusInfo)',
};

export function KpiCard({ kpi }: { kpi: Kpi }) {
  return (
    <Link
      to={kpi.to}
      data-testid={kpi.testId}
      aria-label={`${kpi.label}: ${kpi.value}. ${kpi.sub}`}
      style={{
        background: 'var(--color-surfaceSurface)',
        border: '1px solid var(--color-surfaceBorder)',
        borderRadius: 'var(--radius-card)',
        padding: 'var(--spacing-lg)',
        textDecoration: 'none',
        color: 'inherit',
        display: 'block',
      }}
    >
      <div style={{ fontSize: 'var(--text-label-size)', fontWeight: 600, color: 'var(--color-textSecondary)' }}>{kpi.label}</div>
      <div
        className="tnum"
        style={{ fontFamily: 'var(--font-display)', fontSize: 'var(--text-display-size)', lineHeight: 1.15, color: toneColor[kpi.tone ?? 'default'], textAlign: 'left' }}
      >
        {kpi.value}
      </div>
      <div style={{ fontSize: 'var(--text-caption-size)', color: 'var(--color-textMuted)' }}>{kpi.sub} ›</div>
    </Link>
  );
}

export function KpiRow({ kpis }: { kpis: Kpi[] }) {
  return (
    <div
      data-testid="kpi-row"
      style={{
        display: 'grid',
        gridTemplateColumns: 'repeat(auto-fit, minmax(200px, 1fr))',
        gap: 'var(--spacing-lg)',
        marginBottom: 'var(--spacing-lg)',
      }}
    >
      {kpis.map((k) => (
        <KpiCard key={k.testId} kpi={k} />
      ))}
    </div>
  );
}
