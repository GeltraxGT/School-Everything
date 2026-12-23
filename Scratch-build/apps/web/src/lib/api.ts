// HTTP boundary for the Go backend. Same behaviour as the Flutter
// ApiClient (apps/mobile/lib/core/network/api_client.dart):
// - X-Correlation-ID on every request (fresh UUID; the server echoes
//   it; error screens show it so support can trace the call).
// - X-CSRF-Token on unsafe requests, from the token login/refresh
//   returned. The browser carries the HttpOnly session_id and
//   refresh_token cookies automatically (fetch credentials:include);
//   JS never reads or stores them.
// - No tenant header, query parameter, or tenant field is ever sent
//   (ADR-011): the tenant comes from the session, server-side.
// - 401 triggers one refresh attempt, then surfaces the 401.
// - 429 / 5xx / transport failures retry with backoff, at most 3
//   attempts. A write without an idempotency key is only retried on
//   429: if the reply was lost, the server may already have saved it.
// - A request with no answer in 30 seconds is given up, not left hanging.
// - The stable error envelope {error:{code,message}} is parsed into
//   ApiError; anything else becomes a plain transport error.

export class ApiError extends Error {
  readonly code: string;
  readonly status: number;
  readonly correlationId: string;
  constructor(code: string, message: string, status: number, correlationId: string) {
    super(message);
    this.code = code;
    this.status = status;
    this.correlationId = correlationId;
  }
}

const API_BASE = import.meta.env.VITE_API_BASE ?? '';

const TIMEOUT_MS = 30_000;

let csrfToken: string | null = null;
export function setCsrfToken(token: string | null): void {
  csrfToken = token;
}

let refreshFn: (() => Promise<boolean>) | null = null;
export function setRefreshHandler(fn: (() => Promise<boolean>) | null): void {
  refreshFn = fn;
}

function sleep(ms: number): Promise<void> {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

interface SendOptions {
  jsonBody?: unknown;
  idempotencyKey?: string;
  allowAuthRetry?: boolean;
  retriedAfterAuth?: boolean;
}

async function send<T>(
  method: string,
  path: string,
  query: Record<string, string | undefined> = {},
  options: SendOptions = {},
): Promise<{ data: T; correlationId: string }> {
  const { jsonBody, idempotencyKey, allowAuthRetry = true, retriedAfterAuth = false } = options;
  const params = new URLSearchParams();
  for (const [k, v] of Object.entries(query)) if (v !== undefined && v !== '') params.set(k, v);
  const url = `${API_BASE}${path}${params.toString() ? `?${params}` : ''}`;
  let attempt = 0;
  for (;;) {
    attempt += 1;
    const correlationId = crypto.randomUUID();
    const headers: Record<string, string> = {
      'X-Correlation-ID': correlationId,
      Accept: 'application/json',
    };
    if (method !== 'GET') {
      headers['Content-Type'] = 'application/json';
      if (csrfToken) headers['X-CSRF-Token'] = csrfToken;
      if (idempotencyKey) headers['Idempotency-Key'] = idempotencyKey;
    }
    const repeatable = method === 'GET' || idempotencyKey !== undefined;
    let response: Response;
    let text: string;
    try {
      response = await fetch(url, {
        method,
        headers,
        credentials: 'include',
        body: jsonBody !== undefined ? JSON.stringify(jsonBody) : undefined,
        signal: AbortSignal.timeout(TIMEOUT_MS),
      });
      // Read here too: a weak signal can drop halfway through a reply.
      text = await response.text();
    } catch (err) {
      const timedOut = err instanceof DOMException && err.name === 'TimeoutError';
      if (attempt < 3 && repeatable && navigator.onLine && !timedOut) {
        await sleep(1000 * 2 ** (attempt - 1));
        continue;
      }
      throw new ApiError('platform.transport', repeatable || !navigator.onLine
        ? 'Could not reach the server. Check your connection.'
        : 'The connection dropped before the server answered. Check if it was saved before you try again.', 0, correlationId);
    }
    const echoed = response.headers.get('x-correlation-id') ?? correlationId;
    if (response.status === 401 && allowAuthRetry && !retriedAfterAuth && refreshFn) {
      if (await refreshFn()) {
        return send<T>(method, path, query, { ...options, retriedAfterAuth: true });
      }
    }
    // The CSRF token lives only in memory, so a page reload drops it while
    // the session cookie stays valid: refresh once to get a fresh token.
    if (response.status === 403 && method !== 'GET' && allowAuthRetry && !retriedAfterAuth && refreshFn) {
      if (text.includes('identity.csrf_invalid') && (await refreshFn())) {
        return send<T>(method, path, query, { ...options, retriedAfterAuth: true });
      }
    }
    if ((response.status === 429 || (response.status >= 500 && repeatable)) && attempt < 3) {
      const retryAfter = Number(response.headers.get('retry-after') ?? NaN);
      await sleep(Number.isFinite(retryAfter) ? Math.min(retryAfter, 60) * 1000 : 1000 * 2 ** (attempt - 1));
      continue;
    }
    let body: unknown = null;
    if (text) {
      try {
        body = JSON.parse(text);
      } catch {
        body = null;
      }
    }
    if (response.ok) return { data: body as T, correlationId: echoed };
    const envelope = body as { error?: { code?: string; message?: string } } | null;
    throw new ApiError(
      envelope?.error?.code ?? `platform.http_${response.status}`,
      envelope?.error?.message ?? `Request failed with status ${response.status}.`,
      response.status,
      echoed,
    );
  }
}

export const api = {
  get<T>(path: string, query: Record<string, string | undefined> = {}): Promise<{ data: T; correlationId: string }> {
    return send<T>('GET', path, query);
  },
  post<T>(path: string, jsonBody?: unknown, idempotencyKey?: string): Promise<{ data: T; correlationId: string }> {
    return send<T>('POST', path, {}, { jsonBody, idempotencyKey });
  },
  // Refresh with no bearer: the HttpOnly refresh cookie is the
  // fallback per ADR-015 (the Flutter client sends a stored bearer
  // when it has one; the web has no secure storage for it, so the
  // cookie is the credential and JS never sees the token).
  postRefresh<T>(path: string): Promise<{ data: T; correlationId: string }> {
    return send<T>('POST', path, {}, { allowAuthRetry: false });
  },
  patch<T>(path: string, jsonBody?: unknown): Promise<{ data: T; correlationId: string }> {
    return send<T>('PATCH', path, {}, { jsonBody });
  },
  put<T>(path: string, jsonBody?: unknown): Promise<{ data: T; correlationId: string }> {
    return send<T>('PUT', path, {}, { jsonBody });
  },
  delete<T>(path: string): Promise<{ data: T; correlationId: string }> {
    return send<T>('DELETE', path);
  },
};
