import { useEffect, useState, type FormEvent } from 'react';
import { useNavigate } from 'react-router-dom';
import { AuthScene, PasswordField } from '../components/AuthScene';
import { useAuth } from '../lib/auth';

export function LoginPage() {
  const { login, loginError } = useAuth();
  const navigate = useNavigate();
  const [identifier, setIdentifier] = useState('');
  const [password, setPassword] = useState('');
  const [busy, setBusy] = useState(false);

  // Fetch the next screen while they type, so signing in feels instant.
  useEffect(() => {
    void Promise.all([import('../components/Shell'), import('./Dashboard')]).catch(() => undefined);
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
    <AuthScene lit={identifier.length + password.length} open={busy}>
      <form onSubmit={submit} data-testid="login-form" className="form-stack auth-form">
        <div>
          <h1>Come on in</h1>
          <p>Sign in with your school account.</p>
        </div>
        <label className="form-field">Email
          <input className="field" data-testid="login-email" type="email" autoComplete="username" value={identifier} onChange={(e) => setIdentifier(e.target.value)} required />
        </label>
        <PasswordField label="Password" value={password} onChange={setPassword} testId="login-password" autoComplete="current-password" />
        {loginError ? <p data-testid="login-error" role="alert" className="auth-error">{loginError}</p> : null}
        <button type="submit" className="btn btn-ink" data-testid="login-submit" disabled={busy}>{busy ? 'Signing in…' : 'Sign in'}</button>
        <p className="auth-help">No account, or cannot sign in? Ask your school office.</p>
      </form>
    </AuthScene>
  );
}
