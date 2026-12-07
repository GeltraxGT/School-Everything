import { useState, type FormEvent } from 'react';
import { useNavigate } from 'react-router-dom';
import { useAuth } from '../lib/auth';
import { buttonStyle, panelStyle } from '../components/ui';

export function LoginPage() {
  const { login, loginError } = useAuth();
  const navigate = useNavigate();
  const [identifier, setIdentifier] = useState('');
  const [password, setPassword] = useState('');
  const [busy, setBusy] = useState(false);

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
    <div style={{ minHeight: '100vh', display: 'flex', alignItems: 'center', justifyContent: 'center', padding: 'var(--spacing-lg)' }}>
      <form onSubmit={submit} data-testid="login-form" style={{ ...panelStyle, width: '100%', maxWidth: '420px' }}>
        <h1 style={{ fontSize: 'var(--text-title-size)', marginTop: 0 }}>School Platform</h1>
        <p style={{ color: 'var(--color-textSecondary)' }}>Sign in with your school account.</p>
        <label style={{ display: 'block', marginTop: 'var(--spacing-lg)', fontSize: 'var(--text-label-size)' }}>
          Email
          <input
            data-testid="login-email"
            type="email"
            autoComplete="username"
            value={identifier}
            onChange={(e) => setIdentifier(e.target.value)}
            required
            style={{ display: 'block', width: '100%', marginTop: 'var(--spacing-xs)', padding: 'var(--spacing-sm)', borderRadius: 'var(--radius-control)', border: '1px solid var(--color-surfaceBorder)', background: 'var(--color-surfaceBg)', color: 'inherit', boxSizing: 'border-box' }}
          />
        </label>
        <label style={{ display: 'block', marginTop: 'var(--spacing-md)', fontSize: 'var(--text-label-size)' }}>
          Password
          <input
            data-testid="login-password"
            type="password"
            autoComplete="current-password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            required
            style={{ display: 'block', width: '100%', marginTop: 'var(--spacing-xs)', padding: 'var(--spacing-sm)', borderRadius: 'var(--radius-control)', border: '1px solid var(--color-surfaceBorder)', background: 'var(--color-surfaceBg)', color: 'inherit', boxSizing: 'border-box' }}
          />
        </label>
        {loginError ? (
          <p data-testid="login-error" role="alert" style={{ color: 'var(--color-statusDanger)' }}>
            {loginError}
          </p>
        ) : null}
        <button type="submit" data-testid="login-submit" disabled={busy} style={{ ...buttonStyle, width: '100%', marginTop: 'var(--spacing-lg)' }}>
          {busy ? 'Signing in…' : 'Sign in'}
        </button>
      </form>
    </div>
  );
}
