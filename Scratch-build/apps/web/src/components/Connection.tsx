import { Component, Suspense, useEffect, useState, useSyncExternalStore, type ReactNode } from 'react';
import { useAuth } from '../lib/auth';
import { Skeleton, buttonStyle, panelStyle } from './ui';

// What people see when the internet is slow, drops, or is not there.

function subscribe(changed: () => void) {
  window.addEventListener('online', changed);
  window.addEventListener('offline', changed);
  return () => {
    window.removeEventListener('online', changed);
    window.removeEventListener('offline', changed);
  };
}

export function OfflineNote() {
  const online = useSyncExternalStore(subscribe, () => navigator.onLine);
  return <div role="status">{online ? null : <p className="offline-note" data-testid="offline-note">No internet. This page updates by itself when it is back.</p>}</div>;
}

/** On load the server gave no answer: keep trying, never sign them out. */
export function Unreachable() {
  const { refreshMe } = useAuth();
  const [busy, setBusy] = useState(false);
  const retry = () => {
    setBusy(true);
    refreshMe().catch(() => undefined).finally(() => setBusy(false));
  };
  useEffect(() => {
    const again = () => void refreshMe().catch(() => undefined);
    window.addEventListener('online', again);
    // Wi-Fi can be connected while the internet behind it is not.
    const t = setInterval(again, 15_000);
    return () => {
      window.removeEventListener('online', again);
      clearInterval(t);
    };
  }, [refreshMe]);
  return (
    <main style={{ padding: 'var(--spacing-lg)' }}>
      <div style={{ ...panelStyle, maxWidth: 480, margin: '20vh auto 0', display: 'grid', justifyItems: 'start', gap: 'var(--spacing-md)' }} data-testid="unreachable">
        <h1 style={{ margin: 0, fontSize: 'var(--text-title-size)' }}>Cannot reach your school</h1>
        <p style={{ margin: 0, color: 'var(--color-textTextSecondary)' }}>The internet is slow or not working. This page opens by itself when the connection is back.</p>
        <button type="button" style={buttonStyle} disabled={busy} onClick={retry}>{busy ? 'Trying…' : 'Try now'}</button>
      </div>
    </main>
  );
}

/** Waits for a page's file, and offers a reload if it never arrives. */
export class PageLoad extends Component<{ children: ReactNode }, { failed: boolean }> {
  override state = { failed: false };
  static getDerivedStateFromError() {
    return { failed: true };
  }
  override render() {
    if (this.state.failed) {
      return (
        <div role="alert" style={{ ...panelStyle, margin: 'var(--spacing-lg)' }} data-testid="page-load-error">
          <p style={{ margin: 0, fontWeight: 600 }}>This page did not open</p>
          <p style={{ color: 'var(--color-textTextSecondary)' }}>The connection may have dropped. Check your internet and try again.</p>
          <button type="button" style={buttonStyle} onClick={() => window.location.reload()}>Try again</button>
        </div>
      );
    }
    return <Suspense fallback={<div style={{ padding: 'var(--spacing-lg)' }}><Skeleton lines={4} /></div>}>{this.props.children}</Suspense>;
  }
}
