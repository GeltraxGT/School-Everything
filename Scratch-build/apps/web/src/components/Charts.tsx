import { Bar, BarChart, CartesianGrid, Legend, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts';
import { panelStyle } from './ui';

// Charts use token colours through CSS variables (the SVG fill is
// set via style so var() resolves against the themed root). There
// is no time-series endpoint in the contract, so charts show the
// current-period totals the dashboard endpoints return, labelled
// as such; a trend line needs a new endpoint (see README gaps).
export function TotalsBarChart({
  title,
  testId,
  data,
}: {
  title: string;
  testId: string;
  data: { name: string; value: number }[];
}) {
  return (
    <section data-testid={testId} style={{ ...panelStyle, marginBottom: 'var(--spacing-lg)' }} aria-label={title}>
      <h2 style={{ fontSize: 'var(--text-headline-size)', marginTop: 0 }}>{title}</h2>
      <div style={{ height: 240 }}>
        <ResponsiveContainer width="100%" height="100%">
          <BarChart data={data}>
            <CartesianGrid stroke="var(--color-surfaceDivider)" />
            <XAxis dataKey="name" tick={{ fill: 'var(--color-textSecondary)', fontSize: 12 }} />
            <YAxis tick={{ fill: 'var(--color-textSecondary)', fontSize: 12 }} />
            <Tooltip />
            <Legend />
            <Bar dataKey="value" fill="var(--color-brandPrimary)" name="Amount / count" />
          </BarChart>
        </ResponsiveContainer>
      </div>
    </section>
  );
}
