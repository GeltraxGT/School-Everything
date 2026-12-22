import { useEffect, useState, type CSSProperties, type FormEvent } from 'react';
import { useNavigate } from 'react-router-dom';
import { useAuth } from '../lib/auth';
import { buttonStyle } from '../components/ui';

// Login sits outside the app Shell, so it sets the lavender theme on
// the document itself (html and body then take the lavender canvas
// instead of the root cream) and restores the previous value on exit.
const fieldStyle: CSSProperties = {
  display: 'block',
  width: '100%',
  marginTop: 'var(--spacing-xs)',
  padding: 'var(--spacing-sm) var(--spacing-lg)',
  minHeight: 'var(--touch-min-target)',
  borderRadius: 'var(--radius-control)',
  border: '1px solid var(--color-surfaceBorder)',
  background: 'var(--color-surfaceSurface)',
  color: 'var(--color-textTextPrimary)',
  font: 'inherit',
  boxSizing: 'border-box',
};

export function LoginPage() {
  const { login, loginError } = useAuth();
  const navigate = useNavigate();
  const [identifier, setIdentifier] = useState('');
  const [password, setPassword] = useState('');
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    const root = document.documentElement;
    const previous = root.getAttribute('data-theme');
    root.setAttribute('data-theme', 'lavender');
    return () => {
      if (previous === null) root.removeAttribute('data-theme');
      else root.setAttribute('data-theme', previous);
    };
  }, []);

  const submit = async (e: FormEvent) => {
    e.preventDefault();
    setBusy(true);
    try {
      await login(identifier, password);
      navigate('/home');
    } catch {
      // loginError in context already holds the plain message.
    } finally {
      setBusy(false);
    }
  };

  return (
    <div
      style={{
        minHeight: '100vh',
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
        padding: 'var(--spacing-lg)',
        background: 'var(--color-surfaceBg)',
        color: 'var(--color-textTextPrimary)',
        fontFamily: 'var(--font-sans)',
        boxSizing: 'border-box',
      }}
    >
      <form
        onSubmit={submit}
        data-testid="login-form"
        style={{
          width: '100%',
          maxWidth: '420px',
          background: 'var(--color-surfaceSurface)',
          borderRadius: 'var(--radius-card)',
          padding: 'var(--spacing-xxl)',
          boxSizing: 'border-box',
        }}
      >
        <h1
          style={{
            fontFamily: 'var(--font-display)',
            fontSize: 'var(--text-display-size)',
            lineHeight: 'var(--text-display-line-height)',
            fontWeight: 'var(--text-display-weight)',
            margin: 0,
          }}
        >
          School Platform
        </h1>
        <p style={{ color: 'var(--color-textTextSecondary)', margin: 'var(--spacing-sm) 0 0' }}>Sign in with your school account.</p>
        <label style={{ display: 'block', marginTop: 'var(--spacing-xl)', fontSize: 'var(--text-label-size)', fontWeight: 'var(--text-label-weight)' }}>
          Email
          <input
            data-testid="login-email"
            type="email"
            autoComplete="username"
            value={identifier}
            onChange={(e) => setIdentifier(e.target.value)}
            required
            style={fieldStyle}
          />
        </label>
        <label style={{ display: 'block', marginTop: 'var(--spacing-lg)', fontSize: 'var(--text-label-size)', fontWeight: 'var(--text-label-weight)' }}>
          Password
          <input
            data-testid="login-password"
            type="password"
            autoComplete="current-password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            required
            style={fieldStyle}
          />
        </label>
        {loginError ? (
          <p data-testid="login-error" role="alert" style={{ color: 'var(--color-statusDanger)', marginBottom: 0 }}>
            {loginError}
          </p>
        ) : null}
        <button
          type="submit"
          data-testid="login-submit"
          disabled={busy}
          style={{ ...buttonStyle, width: '100%', marginTop: 'var(--spacing-xl)', borderRadius: 'var(--radius-button)' }}
        >
          {busy ? 'Signing in…' : 'Sign in'}
        </button>
      </form>
    </div>
  );
}
