import { Fragment, type CSSProperties, type ReactNode } from 'react';

export const WEEKDAYS = ['', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday', 'Sunday'];

export interface GridLesson {
  id: string;
  day: number;
  startsAt: string;
  endsAt: string;
  title: string;
  sub: string;
  cancelled?: boolean;
}

/** One class's week: days across, lesson times down, so the same
 *  period lines up on every day and a free one shows as a gap. */
export function WeekGrid({ lessons, days, periods = [], onPick, onAdd, testId }: {
  lessons: GridLesson[];
  days: number[];
  /** Times to show even when no lesson uses them. */
  periods?: { starts_at: string; ends_at: string }[];
  onPick?: (id: string) => void;
  onAdd?: (day: number, startsAt: string, endsAt: string) => void;
  testId?: string;
}) {
  const times = [...new Set([...periods.map((p) => `${p.starts_at}-${p.ends_at}`), ...lessons.map((l) => `${l.startsAt}-${l.endsAt}`)])].sort();
  const today = new Date().getDay() || 7;
  return (
    <div className="table-scroll">
      <div data-testid={testId} className="week" role="table" aria-label="Week" style={{ '--days': days.length } as CSSProperties}>
        <div role="row" className="week-row">
          <span role="columnheader" className="week-time">Time</span>
          {days.map((d) => <span key={d} role="columnheader" className="week-day" data-today={d === today || undefined}>{WEEKDAYS[d]}</span>)}
        </div>
        {times.map((t) => {
          const [startsAt, endsAt] = t.split('-');
          return (
            <div key={t} role="row" className="week-row">
              <span role="rowheader" className="week-time tabular">{startsAt}<br />{endsAt}</span>
              {days.map((d) => {
                const here = lessons.filter((l) => l.day === d && l.startsAt === startsAt && l.endsAt === endsAt);
                return (
                  <div key={d} role="cell" className="week-cell">
                    {here.map((l) => {
                      const body: ReactNode = <><span className="row-title">{l.title}</span><span className="row-sub">{l.cancelled ? 'Cancelled' : l.sub}</span></>;
                      return (
                        <Fragment key={l.id}>
                          {onPick ? <button type="button" className="week-slot" aria-label={`Edit ${l.title}, ${WEEKDAYS[d]} ${startsAt}`} onClick={() => onPick(l.id)}>{body}</button> : <div className="week-slot">{body}</div>}
                        </Fragment>
                      );
                    })}
                    {here.length === 0 ? (
                      onAdd ? <button type="button" className="week-add" aria-label={`Add a lesson, ${WEEKDAYS[d]} ${startsAt}`} onClick={() => onAdd(d, startsAt, endsAt)}><span aria-hidden="true">+ Add</span></button> : <span className="week-free">Free</span>
                    ) : null}
                  </div>
                );
              })}
            </div>
          );
        })}
      </div>
    </div>
  );
}
