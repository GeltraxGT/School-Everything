// D09 numbers: money is right-aligned, tabular numerals, INR by
// default (the tenant currency from the dashboard response wins
// when one is known). Amounts are plain numbers in the tenant
// currency, per the OpenAPI contract.

export function formatMoney(amount: number | null | undefined, currency = 'INR'): string {
  if (amount === null || amount === undefined || Number.isNaN(amount)) return '—';
  return new Intl.NumberFormat('en-IN', { style: 'currency', currency, maximumFractionDigits: 0 }).format(amount);
}

export function formatPercent(rate: number | null | undefined): string {
  if (rate === null || rate === undefined || Number.isNaN(rate)) return '—';
  return `${(rate * 100).toFixed(1)}%`;
}

export function formatCount(n: number | null | undefined): string {
  if (n === null || n === undefined) return '—';
  return new Intl.NumberFormat('en-IN').format(n);
}

export function formatDate(iso: string | null | undefined): string {
  if (!iso) return '—';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return d.toLocaleDateString('en-IN', { day: 'numeric', month: 'short', year: 'numeric' });
}

/** The calendar day here, not in UTC: the two differ until 5:30 in
 *  the morning in India. en-CA writes a date as YYYY-MM-DD. */
export const isoDay = (d: Date): string => d.toLocaleDateString('en-CA');
export const todayIso = (): string => isoDay(new Date());

/** Whole days from an ISO date to today; negative when it is ahead. */
export function daysSince(iso: string): number {
  return Math.floor((Date.parse(todayIso()) - Date.parse(iso.slice(0, 10))) / 86_400_000);
}

/** "42 days late", "Due today", "Due in 3 days": the reading people act on. */
export function dueLabel(iso: string): string {
  const late = daysSince(iso);
  const days = (n: number) => `${n} ${n === 1 ? 'day' : 'days'}`;
  if (Number.isNaN(late)) return '—';
  if (late > 0) return `${days(late)} late`;
  return late === 0 ? 'Due today' : `Due in ${days(-late)}`;
}

/** "finance.payment.recorded" reads "Payment recorded". */
export function eventName(action: string): string {
  const parts = action.split('.');
  const words = (parts.length > 2 ? parts.slice(1) : parts).join(' ').replace(/_/g, ' ');
  return words.charAt(0).toUpperCase() + words.slice(1);
}

export function formatDateTime(iso: string | null | undefined): string {
  if (!iso) return '—';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return d.toLocaleString('en-IN', { day: 'numeric', month: 'short', hour: 'numeric', minute: '2-digit' });
}
