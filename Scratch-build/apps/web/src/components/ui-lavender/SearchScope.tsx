// SearchScope: the search-first header (ref 7). One wide search
// with a scope dropdown ("Students"), the input, and a ⌘K hint.
// The ⌘K palette itself is a later unit's job; this component is
// the visible search box.
// States: default is the surface search box. Hover tints the box,
// focused shows the token outline on the input (and on the scope
// select). Disabled dims the whole control when `disabled`.
// Loading does not apply (search is instant client-side filtering;
// the results list owns its skeleton). Empty does not apply (an
// empty query is the default). Error does not apply; a failed
// search renders in the results list, not in the box.
export function SearchScope({
  scopes,
  scope,
  onScopeChange,
  value,
  onChange,
  placeholder,
  onSubmit,
  disabled,
  testId,
}: {
  scopes: string[];
  scope: string;
  onScopeChange?: (scope: string) => void;
  value: string;
  onChange?: (value: string) => void;
  placeholder?: string;
  onSubmit?: () => void;
  disabled?: boolean;
  testId?: string;
}) {
  return (
    <form
      data-testid={testId ?? 'search-scope'}
      role="search"
      onSubmit={(e) => {
        e.preventDefault();
        onSubmit?.();
      }}
      style={{
        display: 'flex',
        alignItems: 'center',
        gap: 'var(--spacing-sm)',
        background: 'var(--color-surfaceSurface)',
        border: '1px solid var(--color-surfaceBorder)',
        borderRadius: 'var(--radius-button)',
        padding: 'var(--spacing-xs) var(--spacing-sm) var(--spacing-xs) var(--spacing-md)',
        minHeight: 'var(--touch-min-target)',
        opacity: disabled ? 0.45 : undefined,
      }}
    >
      <label style={{ display: 'inline-flex', alignItems: 'center', flexShrink: 0 }}>
        <span style={{ position: 'absolute', width: 1, height: 1, overflow: 'hidden', clip: 'rect(0 0 0 0)' }}>Search scope</span>
        <select
          aria-label="Search scope"
          value={scope}
          disabled={disabled}
          onChange={(e) => onScopeChange?.(e.target.value)}
          data-testid="search-scope-select"
          className="lv-interactive"
          style={{
            border: 'none',
            background: 'transparent',
            color: 'var(--color-textTextPrimary)',
            fontFamily: 'var(--font-sans)',
            fontSize: 'var(--text-body-size)',
            fontWeight: 600,
            cursor: disabled ? 'not-allowed' : 'pointer',
            padding: 'var(--spacing-xs) 0',
          }}
        >
          {scopes.map((s) => (
            <option key={s} value={s}>
              {s}
            </option>
          ))}
        </select>
      </label>
      <span aria-hidden="true" style={{ color: 'var(--color-surfaceDivider)' }}>
        |
      </span>
      <input
        type="search"
        aria-label="Search"
        value={value}
        disabled={disabled}
        onChange={(e) => onChange?.(e.target.value)}
        placeholder={placeholder ?? 'Search students, invoices, staff…'}
        data-testid="search-scope-input"
        className="lv-interactive"
        style={{
          flex: 1,
          minWidth: 0,
          border: 'none',
          outline: 'none',
          background: 'transparent',
          color: 'var(--color-textTextPrimary)',
          fontFamily: 'var(--font-sans)',
          fontSize: 'var(--text-body-size)',
        }}
      />
      <kbd
        aria-hidden="true"
        style={{
          border: '1px solid var(--color-surfaceBorder)',
          borderRadius: 'var(--radius-control)',
          padding: 'var(--spacing-xs) var(--spacing-sm)',
          fontSize: 'var(--text-caption-size)',
          color: 'var(--color-textTextMuted)',
          fontFamily: 'var(--font-sans)',
          flexShrink: 0,
        }}
      >
        ⌘K
      </kbd>
      <button
        type="submit"
        aria-label="Search"
        disabled={disabled}
        data-testid="search-scope-submit"
        className="lv-interactive lv-hoverable"
        style={{
          border: 'none',
          background: 'var(--color-brandPrimary)',
          color: 'var(--color-brandOnPrimary)',
          borderRadius: 'var(--radius-pill)',
          width: 'var(--touch-min-target)',
          height: 'var(--touch-min-target)',
          display: 'inline-flex',
          alignItems: 'center',
          justifyContent: 'center',
          cursor: disabled ? 'not-allowed' : 'pointer',
          flexShrink: 0,
        }}
      >
        <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" aria-hidden="true">
          <circle cx="11" cy="11" r="7" />
          <line x1="16.5" y1="16.5" x2="21" y2="21" />
        </svg>
      </button>
    </form>
  );
}
