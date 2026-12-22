import { useEffect, useState, type ReactNode } from 'react';
import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Link, useNavigate, useSearchParams } from 'react-router-dom';
import { DetailDrawer, GroupCountTabs, ViewToggle, cardStyle, tableCellStyle, tableHeadStyle, useListView } from '../components/ListChrome';
import { DataCard, Quiet, StatusChip } from '../components/Data';
import { Select } from '../components/Select';
import { ChipRail } from '../components/ui-lavender';
import { useClassNames, useSubjectNames } from '../components/lookups';
import { EmptyState, ErrorState, NoPermission, PageHeader, Skeleton, useApiQuery } from '../components/ui';
import { WEEKDAYS, WeekGrid } from '../components/WeekGrid';
import { api } from '../lib/api';
import { useAuth } from '../lib/auth';
import { hasAnyPermission } from '../lib/permissions';
import type { ListResponse, TimetableSlot } from '../lib/types';

interface Lesson { structure_id: string; subject_id: string; staff_user_id: string; room?: string; per_week: number }
interface Period { starts_at: string; ends_at: string }
interface Setup { academic_year_id: string; teachers: { id: string; name: string }[]; lessons: Lesson[] }
type PlannedSlot = Pick<TimetableSlot, 'structure_id' | 'subject_id' | 'staff_user_id' | 'day_of_week' | 'starts_at' | 'ends_at' | 'room'>;
interface Plan { data: PlannedSlot[]; unplaced: Lesson[]; saved: boolean }

const MANAGE = ['academics.timetable.manage'];
const SCHOOL_WEEK = [1, 2, 3, 4, 5];
const DEFAULT_PERIODS: Period[] = [
  ['09:00', '09:45'], ['09:45', '10:30'], ['10:45', '11:30'], ['11:30', '12:15'], ['13:00', '13:45'], ['13:45', '14:30'],
].map(([starts_at, ends_at]) => ({ starts_at, ends_at }));

const useSetup = (enabled: boolean) => useApiQuery<Setup>(['timetable-setup'], '/api/v1/timetable/setup', {}, enabled);
// ponytail: 100 slots is the API page cap; past it the page asks per class.
const useSlots = (filter: Record<string, string | undefined>, enabled = true) =>
  useApiQuery<ListResponse<TimetableSlot>>(['timetable', filter.staff_user_id, filter.day_of_week, filter.structure_id], '/api/v1/timetable', { ...filter, page_size: '100' }, enabled);
const unique = <T,>(xs: T[]) => [...new Set(xs)];
const periodsOf = (slots: TimetableSlot[]): Period[] =>
  unique(slots.map((s) => `${s.starts_at}-${s.ends_at}`)).sort().map((t) => ({ starts_at: t.slice(0, 5), ends_at: t.slice(6) }));

export function TimetablePage() {
  const { me } = useAuth();
  const canManage = hasAnyPermission(me, MANAGE);
  const [params, setParams] = useSearchParams();
  const day = params.get('day_of_week') ?? '';
  const staff = params.get('staff_user_id') ?? undefined;
  const [view, setView] = useListView('/academics/timetable', 'grid');
  const [editing, setEditing] = useState<Draft | null>(null);
  const className = useClassNames();
  const subjectName = useSubjectNames();
  const setup = useSetup(canManage);
  const query = useSlots({ staff_user_id: staff, day_of_week: day || undefined });
  const all = query.data?.data ?? [];
  const classes = unique([...all.map((s) => s.structure_id), ...(staff ? [] : (setup.data?.lessons ?? []).map((l) => l.structure_id))])
    .sort((a, b) => className(a).localeCompare(className(b), undefined, { numeric: true }));
  const picked = params.get('class');
  const current = picked && classes.includes(picked) ? picked : (classes[0] ?? '');
  const partial = (query.data?.pagination.total_items ?? 0) > all.length;
  const one = useSlots({ staff_user_id: staff, day_of_week: day || undefined, structure_id: current }, partial && current !== '');
  const slots = (one.data?.data ?? all).filter((s) => s.structure_id === current).sort((a, b) => a.day_of_week - b.day_of_week || a.starts_at.localeCompare(b.starts_at));
  const days = day ? [Number(day)] : unique([...SCHOOL_WEEK, ...slots.map((s) => s.day_of_week)]).sort();
  const periods = all.length > 0 ? periodsOf(all) : DEFAULT_PERIODS;
  const teacherName = (id: string) => setup.data?.teachers.find((t) => t.id === id)?.name ?? '';
  const pickClass = (id: string) => {
    const next = new URLSearchParams(params);
    next.set('class', id);
    setParams(next, { replace: true });
  };
  const add = (dayOfWeek?: number, startsAt?: string, endsAt?: string) => {
    const busy = (d: number, p: Period) => slots.some((s) => s.day_of_week === d && s.starts_at < p.ends_at && s.ends_at > p.starts_at);
    const free = days.flatMap((d) => periods.filter((p) => !busy(d, p)).map((p) => ({ d, p })))[0];
    setEditing({
      structure_id: current, subject_id: '', staff_user_id: '', room: slots.find((s) => s.room)?.room ?? '',
      day_of_week: dayOfWeek ?? free?.d ?? days[0], starts_at: startsAt ?? free?.p.starts_at ?? '', ends_at: endsAt ?? free?.p.ends_at ?? '',
    });
  };
  const edit = (id: string) => setEditing(slots.find((s) => s.id === id) ?? null);

  return (
    <div>
      <PageHeader
        title="Timetable"
        breadcrumb="Academics › Timetable"
        action={canManage && classes.length > 0 ? (
          <div className="actions">
            <button type="button" className="btn" data-testid="timetable-add" onClick={() => add()}>Add a lesson</button>
            <Link to={`/academics/timetable/create?class=${current}`} className="btn btn-ink" data-testid="timetable-auto">Create automatically</Link>
          </div>
        ) : undefined}
      />
      <GroupCountTabs activeTo="/academics/timetable" />
      {day ? <p style={{ color: 'var(--color-textTextSecondary)', marginBottom: 'var(--spacing-lg)' }}>Filtered: {WEEKDAYS[Number(day)] ?? day}. <Link to="/academics/timetable">Show the whole week ›</Link></p> : null}
      {query.isPending || (canManage && setup.isPending) ? <Skeleton testId="loading-skeleton" lines={6} /> : query.isError ? (
        <ErrorState error={query.error} onRetry={() => query.refetch()} />
      ) : classes.length === 0 ? (
        <EmptyState title="No timetable slots" body={canManage ? 'Add subjects to a class first, then create its week here.' : 'Slots appear here once the timetable is published for the term.'} />
      ) : (
        <>
          <div style={{ display: 'flex', flexWrap: 'wrap', alignItems: 'center', justifyContent: 'space-between', gap: 'var(--spacing-md)', marginBottom: 'var(--spacing-lg)' }}>
            <ChipRail chips={classes.map((id) => ({ id, label: className(id) }))} selectedId={current} onSelect={pickClass} />
            <ViewToggle view={view} onChange={setView} />
          </div>
          {one.isError ? <ErrorState error={one.error} onRetry={() => one.refetch()} /> : view === 'grid' ? (
            <div style={cardStyle}>
              <WeekGrid
                testId="timetable-grid"
                days={days}
                periods={periods}
                lessons={slots.map((s) => ({
                  id: s.id, day: s.day_of_week, startsAt: s.starts_at, endsAt: s.ends_at, cancelled: s.status === 'cancelled',
                  title: subjectName(s.subject_id), sub: [teacherName(s.staff_user_id), s.room].filter(Boolean).join(', '),
                }))}
                onPick={canManage ? edit : undefined}
                onAdd={canManage ? add : undefined}
              />
            </div>
          ) : (
            <div className="table-scroll" style={{ ...cardStyle, padding: 0 }}>
              <table data-testid="timetable-table" style={{ width: '100%', borderCollapse: 'collapse' }}>
                <thead><tr>{['Day', 'Time', 'Subject', ...(canManage ? ['Teacher'] : []), 'Room'].map((h) => <th key={h} scope="col" style={tableHeadStyle}>{h}</th>)}</tr></thead>
                <tbody>
                  {slots.map((s) => (
                    <tr key={s.id} data-testid="table-row">
                      <td style={tableCellStyle}>{WEEKDAYS[s.day_of_week] ?? s.day_of_week}</td>
                      <td className="tabular" style={tableCellStyle}>{s.starts_at} to {s.ends_at}</td>
                      <td style={tableCellStyle}>{canManage ? <button type="button" className="text-btn" onClick={() => edit(s.id)}>{subjectName(s.subject_id)}</button> : subjectName(s.subject_id)}</td>
                      {canManage ? <td style={tableCellStyle}>{teacherName(s.staff_user_id) || '—'}</td> : null}
                      <td style={tableCellStyle}>{s.room || '—'}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </>
      )}
      {canManage && setup.data ? (
        <DetailDrawer open={editing !== null} onClose={() => setEditing(null)} title={editing?.id ? 'Edit lesson' : `Add a lesson to ${className(current)}`} testId="lesson-editor">
          {editing ? <LessonEditor key={editing.id ?? 'new'} draft={editing} setup={setup.data} known={all} onDone={() => setEditing(null)} /> : null}
        </DetailDrawer>
      ) : null}
    </div>
  );
}

type Draft = PlannedSlot & { id?: string };

function Field({ label, children }: { label: string; children: ReactNode }) {
  return <div className="form-field"><span aria-hidden="true">{label}</span>{children}</div>;
}

/** The manual way: one lesson, checked for clashes while you fill it in. */
function LessonEditor({ draft, setup, known, onDone }: { draft: Draft; setup: Setup; known: TimetableSlot[]; onDone: () => void }) {
  const qc = useQueryClient();
  const className = useClassNames();
  const subjectName = useSubjectNames();
  const [form, setForm] = useState(draft);
  const [removing, setRemoving] = useState(false);
  const set = (change: Partial<Draft>) => setForm((f) => ({ ...f, ...change }));
  const lessons = setup.lessons.filter((l) => l.structure_id === form.structure_id);
  const teacherName = (id: string) => setup.teachers.find((t) => t.id === id)?.name ?? 'This teacher';
  const timesOk = form.starts_at !== '' && form.starts_at < form.ends_at;
  const ready = form.subject_id !== '' && form.staff_user_id !== '' && timesOk;

  const check = { structure_id: form.structure_id, staff_user_id: form.staff_user_id, day_of_week: form.day_of_week, starts_at: form.starts_at, ends_at: form.ends_at, room: form.room, exclude_slot_id: form.id };
  const clashes = useQuery({
    queryKey: ['timetable', 'clash', check],
    queryFn: async () => (await api.post<{ data: { conflict_type: string; slot_id?: string }[] }>('/api/v1/timetable/conflicts', check)).data.data,
    enabled: ready,
  });
  const clashText = (c: { conflict_type: string; slot_id?: string }) => {
    const other = known.find((s) => s.id === c.slot_id);
    const what = other ? `${subjectName(other.subject_id)} with ${className(other.structure_id)}` : 'another lesson';
    if (c.conflict_type === 'teacher') return `${teacherName(form.staff_user_id)} already teaches ${what} then.`;
    if (c.conflict_type === 'room') return `${form.room} is already used for ${what} then.`;
    return `${className(form.structure_id)} already has ${other ? subjectName(other.subject_id) : 'a lesson'} then.`;
  };
  const done = async () => {
    await Promise.all([qc.invalidateQueries({ queryKey: ['timetable'] }), qc.invalidateQueries({ queryKey: ['timetable-setup'] })]);
    onDone();
  };
  const save = useMutation({
    mutationFn: () => {
      const { day_of_week, starts_at, ends_at, room, staff_user_id, subject_id } = form;
      const body = { day_of_week, starts_at, ends_at, room: room.trim(), staff_user_id, subject_id };
      return form.id
        ? api.patch(`/api/v1/timetable/slots/${form.id}`, body)
        : api.post('/api/v1/timetable/slots', { ...body, structure_id: form.structure_id, academic_year_id: setup.academic_year_id });
    },
    onSuccess: done,
  });
  const remove = useMutation({ mutationFn: () => api.delete(`/api/v1/timetable/slots/${form.id}`), onSuccess: done });
  const busy = save.isPending || remove.isPending;

  return (
    <form
      className="form-stack"
      onSubmit={(e) => {
        e.preventDefault();
        save.mutate();
      }}
    >
      <Field label="Subject">
        <Select
          label="Subject" testId="lesson-subject" value={form.subject_id}
          options={unique([...lessons.map((l) => l.subject_id), ...(draft.subject_id ? [draft.subject_id] : [])]).map((id) => ({ value: id, label: subjectName(id) }))}
          onChange={(subject_id) => {
            // The subject usually keeps its teacher and room.
            const usual = lessons.find((l) => l.subject_id === subject_id);
            set({ subject_id, staff_user_id: usual?.staff_user_id || form.staff_user_id, room: usual?.room || form.room });
          }}
        />
      </Field>
      <Field label="Teacher">
        <Select label="Teacher" testId="lesson-teacher" value={form.staff_user_id} options={setup.teachers.map((t) => ({ value: t.id, label: t.name }))} onChange={(staff_user_id) => set({ staff_user_id })} />
      </Field>
      <Field label="Day">
        <Select label="Day" testId="lesson-day" value={String(form.day_of_week)} options={WEEKDAYS.slice(1).map((label, i) => ({ value: String(i + 1), label }))} onChange={(d) => set({ day_of_week: Number(d) })} />
      </Field>
      <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 'var(--spacing-md)' }}>
        <Field label="Starts"><input aria-label="Starts" type="time" required className="field" value={form.starts_at} onChange={(e) => set({ starts_at: e.target.value })} /></Field>
        <Field label="Ends"><input aria-label="Ends" type="time" required className="field" value={form.ends_at} onChange={(e) => set({ ends_at: e.target.value })} /></Field>
      </div>
      <Field label="Room"><input aria-label="Room" className="field" maxLength={64} value={form.room} onChange={(e) => set({ room: e.target.value })} /></Field>
      <div aria-live="polite" data-testid="lesson-check">
        {!timesOk ? <StatusChip tone="wait">The lesson must start before it ends</StatusChip>
          : !ready ? <Quiet>Choose a subject and a teacher.</Quiet>
          : clashes.isError ? <ErrorState error={clashes.error} onRetry={() => clashes.refetch()} />
          : clashes.data === undefined ? <Quiet>Checking for clashes…</Quiet>
          : clashes.data.length === 0 ? <StatusChip tone="good">No clashes</StatusChip>
          : <ul className="clashes">{clashes.data.filter((c) => c.conflict_type === 'structure' || !clashes.data.some((o) => o.conflict_type === 'structure' && o.slot_id === c.slot_id)).map((c, i) => <li key={i}>{clashText(c)}</li>)}</ul>}
      </div>
      {save.isError ? <ErrorState error={save.error} /> : remove.isError ? <ErrorState error={remove.error} /> : null}
      <div className="actions">
        <button type="submit" className="btn btn-ink" data-testid="lesson-save" disabled={!ready || busy || clashes.data?.length !== 0}>{save.isPending ? 'Saving…' : form.id ? 'Save changes' : 'Add lesson'}</button>
        {form.id ? (
          <button type="button" className="btn btn-danger" data-testid="lesson-remove" disabled={busy} onClick={() => (removing ? remove.mutate() : setRemoving(true))}>
            {remove.isPending ? 'Removing…' : removing ? 'Yes, remove it' : 'Remove lesson'}
          </button>
        ) : null}
      </div>
    </form>
  );
}

/** The quick way: a full clash-free week is already planned when the
 *  page opens; change anything and it plans again. */
export function TimetablePlannerPage() {
  const { me } = useAuth();
  const canManage = hasAnyPermission(me, MANAGE);
  const setup = useSetup(canManage);
  const slots = useSlots({}, canManage);
  if (!canManage) return <NoPermission />;
  return (
    <div>
      <PageHeader title="Create a timetable" breadcrumb="Academics › Timetable › Create" action={<Link to="/academics/timetable" className="btn">Back to timetable</Link>} />
      {setup.isPending || slots.isPending ? <Skeleton testId="loading-skeleton" lines={8} />
        : setup.isError ? <ErrorState error={setup.error} onRetry={() => setup.refetch()} />
        : slots.isError ? <ErrorState error={slots.error} onRetry={() => slots.refetch()} />
        : setup.data.lessons.length === 0 || setup.data.academic_year_id === '' ? <EmptyState title="Nothing to plan yet" body="Add an academic year, classes and their subjects first." />
        : <Planner setup={setup.data} slots={slots.data.data} />}
    </div>
  );
}

/** Lessons a week for a class with none yet: share the week out evenly. */
function withCounts(lessons: Lesson[], capacity: number): Lesson[] {
  return lessons.map((l) => {
    const own = lessons.filter((o) => o.structure_id === l.structure_id);
    if (own.some((o) => o.per_week > 0)) return l;
    const i = own.indexOf(l);
    return { ...l, per_week: Math.floor(capacity / own.length) + (i < capacity % own.length ? 1 : 0) };
  });
}

function Planner({ setup, slots }: { setup: Setup; slots: TimetableSlot[] }) {
  const qc = useQueryClient();
  const navigate = useNavigate();
  const [params] = useSearchParams();
  const className = useClassNames();
  const subjectName = useSubjectNames();
  const classes = unique(setup.lessons.map((l) => l.structure_id));
  const [included, setIncluded] = useState(classes);
  const [shown, setShown] = useState(() => { const c = params.get('class'); return c && classes.includes(c) ? c : classes[0]; });
  const [days, setDays] = useState(() => (slots.length > 0 ? unique(slots.map((s) => s.day_of_week)).sort() : SCHOOL_WEEK));
  const [periods, setPeriods] = useState(() => (slots.length > 0 ? periodsOf(slots) : DEFAULT_PERIODS));
  const [lessons, setLessons] = useState(() => withCounts(setup.lessons, days.length * periods.length));
  const [arrangement, setArrangement] = useState(1);
  const [confirming, setConfirming] = useState(false);

  const capacity = days.length * periods.length;
  const wanted = lessons.filter((l) => included.includes(l.structure_id) && l.per_week > 0);
  const total = wanted.reduce((n, l) => n + l.per_week, 0);
  const noTeacher = wanted.filter((l) => !setup.teachers.some((t) => t.id === l.staff_user_id));
  const weekTotal = (id: string) => lessons.filter((l) => l.structure_id === id).reduce((n, l) => n + l.per_week, 0);
  const request = { academic_year_id: setup.academic_year_id, days, periods, arrangement, lessons: wanted.filter((l) => !noTeacher.includes(l)) };
  const body = useSettled(JSON.stringify(request));
  const timesOk = periods.every((p) => p.starts_at !== '' && p.starts_at < p.ends_at);
  const plan = useQuery({
    queryKey: ['timetable-plan', body],
    queryFn: async () => (await api.post<Plan>('/api/v1/timetable/generate', JSON.parse(body))).data,
    enabled: timesOk && days.length > 0 && periods.length > 0 && request.lessons.length > 0,
    placeholderData: keepPreviousData,
    retry: false,
  });
  const save = useMutation({
    mutationFn: () => api.post<Plan>('/api/v1/timetable/generate', { ...JSON.parse(body), save: true }),
    onSuccess: async () => {
      await Promise.all([qc.invalidateQueries({ queryKey: ['timetable'] }), qc.invalidateQueries({ queryKey: ['timetable-setup'] })]);
      navigate(`/academics/timetable?class=${shown}`);
    },
  });
  const change = (at: Lesson, next: Partial<Lesson>) => setLessons((ls) => ls.map((l) => (l === at ? { ...l, ...next } : l)));
  const toggle = <T,>(list: T[], x: T) => (list.includes(x) ? list.filter((y) => y !== x) : [...list, x].sort());
  const teacherName = (id: string) => setup.teachers.find((t) => t.id === id)?.name ?? '';

  const settled = body === JSON.stringify(request) && !plan.isFetching;
  const unplaced = plan.data?.unplaced ?? [];
  const left = unplaced.reduce((n, l) => n + l.per_week, 0);
  const placed = plan.data?.data.length ?? 0;
  const canSave = settled && plan.isSuccess && left === 0 && noTeacher.length === 0 && placed === total && total > 0;
  const replaces = included.filter((id) => setup.lessons.some((l) => l.structure_id === id && l.per_week > 0));

  return (
    <div className="planner">
      <div className="planner-side">
        <DataCard title="School week" testId="planner-week">
          <div className="form-stack">
            <div className="form-field" role="group" aria-label="Classes to plan"><span aria-hidden="true">Classes to plan</span>
              <div className="toggles">{classes.map((id) => <button key={id} type="button" className="toggle" aria-pressed={included.includes(id)} onClick={() => setIncluded(toggle(included, id))}>{className(id)}</button>)}</div>
            </div>
            <div className="form-field" role="group" aria-label="Days"><span aria-hidden="true">Days</span>
              <div className="toggles">{WEEKDAYS.slice(1).map((d, i) => <button key={d} type="button" className="toggle" aria-label={d} aria-pressed={days.includes(i + 1)} onClick={() => setDays(toggle(days, i + 1))}>{d.slice(0, 3)}</button>)}</div>
            </div>
            <details className="times">
              <summary>{periods.length} lessons a day{periods.length > 0 ? `, ${periods[0].starts_at} to ${periods[periods.length - 1].ends_at}` : ''}<span className="times-edit">Change times</span></summary>
              <ul>
                {periods.map((p, i) => (
                  <li key={i}>
                    <input aria-label={`Lesson ${i + 1} starts`} type="time" className="field" value={p.starts_at} onChange={(e) => setPeriods(periods.map((q, j) => (j === i ? { ...q, starts_at: e.target.value } : q)))} />
                    <span>to</span>
                    <input aria-label={`Lesson ${i + 1} ends`} type="time" className="field" value={p.ends_at} onChange={(e) => setPeriods(periods.map((q, j) => (j === i ? { ...q, ends_at: e.target.value } : q)))} />
                    <button type="button" className="step" aria-label={`Remove lesson ${i + 1}`} onClick={() => setPeriods(periods.filter((_, j) => j !== i))}>×</button>
                  </li>
                ))}
              </ul>
              <button type="button" className="btn" disabled={periods.length >= 16} onClick={() => setPeriods([...periods, nextPeriod(periods)])}>Add a lesson time</button>
            </details>
          </div>
        </DataCard>
        <DataCard title={`${className(shown)}: lessons a week`} testId="planner-lessons">
          <p className="row-sub tabular" style={{ marginBottom: 'var(--spacing-md)' }} data-over={weekTotal(shown) > capacity || undefined}>
            {weekTotal(shown)} of {capacity} lesson times used{weekTotal(shown) > capacity ? `, ${weekTotal(shown) - capacity} too many` : ''}
          </p>
          <ul className="lesson-list">
            {lessons.filter((l) => l.structure_id === shown).map((l) => (
              <li key={l.subject_id}>
                <span className="row-title">{subjectName(l.subject_id)}</span>
                <span className="stepper">
                  <button type="button" className="step" aria-label={`Fewer ${subjectName(l.subject_id)} lessons`} disabled={l.per_week === 0} onClick={() => change(l, { per_week: l.per_week - 1 })}>−</button>
                  <output className="tabular" aria-label={`${subjectName(l.subject_id)} lessons a week`}>{l.per_week}</output>
                  <button type="button" className="step" aria-label={`More ${subjectName(l.subject_id)} lessons`} disabled={l.per_week >= capacity} onClick={() => change(l, { per_week: l.per_week + 1 })}>+</button>
                </span>
                <Select label={`${subjectName(l.subject_id)} teacher`} placeholder="Choose a teacher" value={l.staff_user_id} options={setup.teachers.map((t) => ({ value: t.id, label: t.name }))} onChange={(staff_user_id) => change(l, { staff_user_id })} />
              </li>
            ))}
          </ul>
        </DataCard>
      </div>
      <div className="planner-main">
        <DataCard title="Preview" testId="planner-preview">
          <div style={{ display: 'flex', flexWrap: 'wrap', alignItems: 'center', justifyContent: 'space-between', gap: 'var(--spacing-md)', marginBottom: 'var(--spacing-lg)' }}>
            <ChipRail chips={classes.map((id) => ({ id, label: className(id) }))} selectedId={shown} onSelect={setShown} />
            <span aria-live="polite" data-testid="planner-status">
              {!timesOk ? <StatusChip tone="wait">Each lesson must start before it ends</StatusChip>
                : total === 0 || capacity === 0 ? <StatusChip tone="wait">Choose a class, a day and some lessons</StatusChip>
                : noTeacher.length > 0 ? <StatusChip tone="wait">{`${noTeacher.length} ${noTeacher.length === 1 ? 'subject needs' : 'subjects need'} a teacher`}</StatusChip>
                : !settled ? <StatusChip tone="rest">Planning…</StatusChip>
                : plan.isError ? <StatusChip tone="alert">Could not plan this week</StatusChip>
                : left > 0 ? <StatusChip tone="alert">{`${left} of ${total} lessons do not fit`}</StatusChip>
                : <StatusChip tone="good">{`All ${total} lessons placed, no clashes`}</StatusChip>}
            </span>
          </div>
          {plan.isError && settled ? <ErrorState error={plan.error} onRetry={() => plan.refetch()} /> : null}
          {left > 0 && settled ? (
            <ul className="clashes">
              {unplaced.map((l) => <li key={l.structure_id + l.subject_id}>{className(l.structure_id)}: {l.per_week} {subjectName(l.subject_id)} {l.per_week === 1 ? 'lesson has' : 'lessons have'} no free time. Lower the number, or give {teacherName(l.staff_user_id)}’s lessons to someone else.</li>)}
            </ul>
          ) : null}
          {!included.includes(shown) ? <Quiet>{`${className(shown)} is not in this plan. Its timetable stays as it is.`}</Quiet> : plan.isPending ? (total > 0 && timesOk ? <Skeleton lines={8} /> : null) : plan.data ? (
            <div className="plan-grid" data-busy={!settled || undefined}>
              <WeekGrid
                testId="planner-grid" days={days} periods={timesOk ? periods : []}
                lessons={plan.data.data.filter((s) => s.structure_id === shown).map((s) => ({
                  id: `${s.day_of_week}${s.starts_at}`, day: s.day_of_week, startsAt: s.starts_at, endsAt: s.ends_at,
                  title: subjectName(s.subject_id), sub: teacherName(s.staff_user_id),
                }))}
              />
            </div>
          ) : null}
          {save.isError ? <ErrorState error={save.error} /> : null}
          {confirming ? (
            <div className="confirm" role="group" aria-label="Replace the timetable">
              <p>This replaces the current week of {replaces.map(className).join(', ')}. Attendance already marked is kept. Substitutions planned for lessons that move are removed.</p>
              <div className="actions">
                <button type="button" className="btn btn-ink" data-testid="planner-confirm" disabled={!canSave || save.isPending} onClick={() => save.mutate()}>{save.isPending ? 'Saving…' : 'Replace timetable'}</button>
                <button type="button" className="btn" disabled={save.isPending} onClick={() => setConfirming(false)}>Keep the current one</button>
              </div>
            </div>
          ) : (
            <div className="actions" style={{ marginTop: 'var(--spacing-xl)' }}>
              <button type="button" className="btn btn-ink" data-testid="planner-save" disabled={!canSave || save.isPending} onClick={() => (replaces.length > 0 ? setConfirming(true) : save.mutate())}>{save.isPending ? 'Saving…' : 'Use this timetable'}</button>
              <button type="button" className="btn" data-testid="planner-shuffle" disabled={!settled} onClick={() => setArrangement(arrangement + 1)}>Try another arrangement</button>
            </div>
          )}
        </DataCard>
      </div>
    </div>
  );
}

/** The next lesson time: same length as the last, straight after it. */
function nextPeriod(periods: Period[]): Period {
  const last = periods[periods.length - 1];
  if (!last) return DEFAULT_PERIODS[0];
  const min = (t: string) => Number(t.slice(0, 2)) * 60 + Number(t.slice(3));
  const text = (m: number) => `${String(Math.floor(m / 60)).padStart(2, '0')}:${String(m % 60).padStart(2, '0')}`;
  const end = Math.min(min(last.ends_at) + Math.max(min(last.ends_at) - min(last.starts_at), 5), 23 * 60 + 59);
  return { starts_at: last.ends_at, ends_at: text(end) };
}

/** The value once it has stopped changing, so typing plans once. */
function useSettled(value: string): string {
  const [settled, setSettled] = useState(value);
  useEffect(() => {
    const t = setTimeout(() => setSettled(value), 300);
    return () => clearTimeout(t);
  }, [value]);
  return settled;
}
