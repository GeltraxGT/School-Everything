import { useEffect, useId, useLayoutEffect, useRef, useState, type CSSProperties, type KeyboardEvent } from 'react';
import { createPortal } from 'react-dom';

// The one dropdown. It replaces the browser's own menu, which cannot
// be themed, and keeps what that menu did: arrows, Home, End, Enter,
// Escape, Tab and type-to-find. Focus stays on the button; the list
// follows the ARIA select-only combobox pattern. The list lives on
// <body>, so no card can clip it and no <label> can re-click it.

export interface SelectOption {
  value: string;
  label: string;
}

const GAP = 6;

export function Select({
  label,
  value,
  options,
  onChange,
  disabled,
  placeholder = 'Choose…',
  testId,
  pill,
}: {
  /** Accessible name; visible text beside it is up to the caller. */
  label: string;
  value: string;
  options: SelectOption[];
  onChange: (value: string) => void;
  disabled?: boolean;
  placeholder?: string;
  testId?: string;
  /** Compact filled pill, for use inside another control. */
  pill?: boolean;
}) {
  const id = useId();
  const button = useRef<HTMLButtonElement>(null);
  const list = useRef<HTMLUListElement>(null);
  const typed = useRef({ text: '', at: 0 });
  // 'closing' keeps the list mounted until its exit animation ends.
  const [phase, setPhase] = useState<'closed' | 'open' | 'closing'>('closed');
  const [active, setActive] = useState(0);
  const [place, setPlace] = useState<CSSProperties>({});
  const open = phase === 'open';
  const selected = options.findIndex((o) => o.value === value);

  const show = () => {
    const r = button.current!.getBoundingClientRect();
    const below = window.innerHeight - r.bottom;
    const up = below < 260 && r.top > below;
    const minWidth = Math.max(r.width, 176);
    setPlace({
      minWidth,
      left: Math.max(8, Math.min(r.left, window.innerWidth - minWidth - 8)),
      maxHeight: Math.min(320, (up ? r.top : below) - GAP - 8),
      ...(up ? { bottom: window.innerHeight - r.top + GAP, transformOrigin: 'bottom left' } : { top: r.bottom + GAP, transformOrigin: 'top left' }),
    });
    setActive(Math.max(selected, 0));
    setPhase('open');
  };
  const hide = () => setPhase((p) => (p === 'open' ? 'closing' : p));
  const pick = (i: number) => {
    hide();
    if (options[i] && options[i].value !== value) onChange(options[i].value);
  };

  // A fixed list would drift from its button, so close it once the
  // button moves. Buttons in the sticky header stay put and stay open.
  useEffect(() => {
    if (!open) return;
    const top = button.current!.getBoundingClientRect().top;
    const onScroll = () => {
      if (Math.abs((button.current?.getBoundingClientRect().top ?? 0) - top) > 4) hide();
    };
    // Capture: Escape closes this list, not the dialog or menu around it.
    const onEscape = (e: globalThis.KeyboardEvent) => {
      if (e.key !== 'Escape') return;
      e.stopPropagation();
      hide();
    };
    window.addEventListener('keydown', onEscape, true);
    window.addEventListener('scroll', onScroll, true);
    window.addEventListener('resize', hide);
    return () => {
      window.removeEventListener('keydown', onEscape, true);
      window.removeEventListener('scroll', onScroll, true);
      window.removeEventListener('resize', hide);
    };
  }, [open]);

  useLayoutEffect(() => {
    const ul = list.current;
    const li = ul?.children[active] as HTMLElement | undefined;
    if (!open || !ul || !li) return;
    // Not scrollIntoView: that can move the page behind the list too.
    if (li.offsetTop < ul.scrollTop) ul.scrollTop = li.offsetTop;
    else if (li.offsetTop + li.offsetHeight > ul.scrollTop + ul.clientHeight) ul.scrollTop = li.offsetTop + li.offsetHeight - ul.clientHeight;
  }, [open, active]);

  const onKeyDown = (e: KeyboardEvent) => {
    const last = options.length - 1;
    if (e.key === 'Tab') return hide();
    const letter = e.key.length === 1 && !e.metaKey && !e.ctrlKey && !e.altKey;
    const typing = Date.now() - typed.current.at < 600 && typed.current.text !== '';
    if (e.key === 'Enter' || (e.key === ' ' && !typing)) {
      e.preventDefault();
      return open ? pick(active) : show();
    }
    if (letter) {
      e.preventDefault();
      typed.current = { text: (typing ? typed.current.text : '') + e.key.toLowerCase(), at: Date.now() };
      if (!open) show();
      const found = options.findIndex((o) => o.label.toLowerCase().startsWith(typed.current.text));
      if (found >= 0) setActive(found);
      return;
    }
    const next = { ArrowDown: Math.min(active + 1, last), ArrowUp: Math.max(active - 1, 0), Home: 0, End: last }[e.key];
    if (next === undefined) return;
    e.preventDefault();
    if (open) setActive(next);
    else show();
  };

  return (
    <>
      <button
        ref={button}
        type="button"
        role="combobox"
        aria-label={label}
        aria-haspopup="listbox"
        aria-expanded={open}
        aria-controls={open ? id : undefined}
        aria-activedescendant={open ? `${id}-${active}` : undefined}
        disabled={disabled}
        data-testid={testId}
        data-value={value}
        className={`select${pill ? ' select-pill' : ''}`}
        onClick={() => {
          // Safari does not focus a clicked button; blur closes the list.
          button.current?.focus({ preventScroll: true });
          if (open) hide();
          else show();
        }}
        onBlur={hide}
        onKeyDown={onKeyDown}
      >
        <span className="select-value">{options[selected]?.label ?? placeholder}</span>
        <Chevron open={open} />
      </button>
      {phase === 'closed'
        ? null
        : createPortal(
            <ul
              ref={list}
              id={id}
              role="listbox"
              aria-label={label}
              className="select-list"
              data-state={phase}
              style={place}
              // Keep focus on the button while the list is used.
              onPointerDown={(e) => e.preventDefault()}
              onMouseDown={(e) => e.preventDefault()}
              onAnimationEnd={() => setPhase((p) => (p === 'closing' ? 'closed' : p))}
            >
              {options.map((o, i) => (
                <li key={o.value} id={`${id}-${i}`} role="option" aria-selected={i === selected} data-active={i === active || undefined} onPointerMove={() => setActive(i)} onClick={() => pick(i)}>
                  <span>{o.label}</span>
                  {i === selected ? (
                    <svg width="16" height="16" viewBox="0 0 16 16" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
                      <path d="m3.5 8.5 3 3 6-7" />
                    </svg>
                  ) : null}
                </li>
              ))}
            </ul>,
            document.body,
          )}
    </>
  );
}

export function Chevron({ open }: { open: boolean }) {
  return (
    <svg className="chevron" data-open={open || undefined} width="12" height="12" viewBox="0 0 12 12" fill="none" stroke="currentColor" strokeWidth="1.75" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <path d="m2.5 4.5 3.5 3.5 3.5-3.5" />
    </svg>
  );
}
