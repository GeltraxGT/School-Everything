import { useEffect, useState, type ReactNode } from 'react';
import { Campus } from './Campus';

// The page outside the app: signing in and joining. An isometric school
// (Campus.tsx) fills one side: windows light up as you type, the clock and
// the daylight are real, and the door opens while the server answers.

export function AuthScene({ lit, open, children }: { lit: number; open: boolean; children: ReactNode }) {
  // Outside the app Shell, so the theme is set on the document here
  // and put back on the way out.
  useEffect(() => {
    const root = document.documentElement;
    const previous = root.getAttribute('data-theme');
    root.setAttribute('data-theme', 'lavender');
    return () => {
      if (previous === null) root.removeAttribute('data-theme');
      else root.setAttribute('data-theme', previous);
    };
  }, []);
  return (
    <main className="auth">
      <div className="auth-scene">
        <p className="auth-brand">EduConnect</p>
        <Campus lit={lit} open={open} />
      </div>
      <div className="auth-side">{children}</div>
    </main>
  );
}

/** A password box whose contents can be checked before sending. */
export function PasswordField({ label, value, onChange, testId, autoComplete, minLength }: { label: string; value: string; onChange: (v: string) => void; testId: string; autoComplete: string; minLength?: number }) {
  const [shown, setShown] = useState(false);
  return (
    <div className="form-field">
      <label htmlFor={testId}>{label}</label>
      <span className="auth-password">
        <input id={testId} className="field" type={shown ? 'text' : 'password'} autoComplete={autoComplete} minLength={minLength} required value={value} onChange={(e) => onChange(e.target.value)} data-testid={testId} />
        <button type="button" className="text-btn" aria-pressed={shown} aria-label={shown ? 'Hide password' : 'Show password'} onClick={() => setShown(!shown)}>{shown ? 'Hide' : 'Show'}</button>
      </span>
    </div>
  );
}
