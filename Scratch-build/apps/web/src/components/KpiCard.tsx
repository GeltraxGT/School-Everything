import { Link } from 'react-router-dom';
import { StatusChip } from './Data';
import type { Tone } from './Data';

// KPI strip: one card, one figure per cell. A KPI is always a link
// to its filtered destination: the drill-down rule. The label names
// what it counts, the chip says whether it needs action, and the
// sub-label adds the one detail that explains the figure.
export interface Kpi {
  testId: string;
  label: string;
  value: string;
  sub: string;
  to: string;
  chip?: { text: string; tone: Tone };
}

function KpiCell({ kpi }: { kpi: Kpi }) {
  return (
    <Link to={kpi.to} data-testid={kpi.testId} aria-label={`${kpi.label}: ${kpi.value}. ${kpi.chip ? `${kpi.chip.text}. ` : ''}${kpi.sub}`}>
      <div className="kpi-label">{kpi.label}</div>
      <div className="kpi-line">
        {/* Words in place of a number sit a size smaller. */}
        <span className="kpi-value tabular" data-long={/^[A-Za-z]/.test(kpi.value) || undefined}>{kpi.value}</span>
        {kpi.chip ? <StatusChip tone={kpi.chip.tone}>{kpi.chip.text}</StatusChip> : null}
      </div>
      <div className="kpi-sub">{kpi.sub.replace(/\s*›$/, '')} ›</div>
    </Link>
  );
}

export function KpiRow({ kpis }: { kpis: Kpi[] }) {
  return (
    <div data-testid="kpi-row" className="kpi-strip">
      {kpis.map((k) => (
        <KpiCell key={k.testId} kpi={k} />
      ))}
    </div>
  );
}
