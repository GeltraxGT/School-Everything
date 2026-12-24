import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:http/http.dart' as http;

import 'etag_cache.dart';
import 'package:uuid/uuid.dart';

import '../errors/api_error.dart';

/// A decoded successful response, with the correlation ID the server
/// echoed (or the one the client sent) for support and tracing.
class ApiResponse {
  const ApiResponse({
    required this.statusCode,
    required this.body,
    required this.correlationId,
  });

  final int statusCode;

  /// Decoded JSON body. `null` for empty bodies.
  final Object? body;
  final String correlationId;
}

/// HTTP boundary for the Go backend.
///
/// Owns, in one place:
/// - the `X-Correlation-ID` header on every request (a fresh UUID
///   per request; the server echoes it and propagates it to logs,
///   jobs, events, and WebSocket messages),
/// - the `X-CSRF-Token` header on unsafe requests, from the token
///   login/refresh returned (contract: required on unsafe requests
///   authenticated by the session cookie),
/// - the minimal cookie jar for the HttpOnly `session_id` and
///   `refresh_token` cookies (ADR-015: refresh accepts the cookie
///   as a fallback when no bearer token is presented),
/// - parsing the stable error envelope into [ApiError],
/// - bounded retry with backoff for 429 (honouring `Retry-After`)
///   and 5xx / transport failures, with a caller-supplied
///   idempotency key so a retried write is not performed twice.
///
/// The client never invents a tenant: no tenant header, query
/// parameter, or tenant field is ever sent (ADR-011). The tenant
/// comes from the session, server-side.
class ApiClient {
  ApiClient({
    required Uri baseUrl,
    http.Client? httpClient,
    this.maxAttempts = 3,
    this.onUnauthorized,
  }) : _baseUrl = baseUrl,
       _http = httpClient ?? http.Client();

  final Uri _baseUrl;
  final http.Client _http;
  final Uuid _uuid = const Uuid();

  /// Conditional-GET cache: unchanged lists come back as a body-less 304
  /// (gzip is negotiated by the platform HTTP stack). Cleared on logout.
  final EtagCache etagCache = EtagCache();

  /// Maximum attempts per request, including the first. Retries only
  /// happen for retryable failures (429, 5xx, transport errors).
  final int maxAttempts;

  /// Called once when a request gets 401. The auth layer refreshes
  /// the session here and returns true when the original request
  /// should be retried once with the new session. Returning false
  /// (or null) surfaces the 401 to the caller.
  ///
  /// Mutable on purpose: the client is created before the auth
  /// repository, and the hook closes over the repository. The app
  /// installs it once at startup in main().
  Future<bool> Function()? onUnauthorized;

  /// CSRF token from the latest login or refresh. Set by the auth
  /// repository; cleared on logout.
  String? csrfToken;

  /// Cookies the server set. Kept in memory only: the durable
  /// credential is the refresh token in secure storage, and a fresh
  /// login or refresh re-establishes the cookies.
  final Map<String, String> _cookies = {};

  Map<String, String> get cookiesForTest => Map.unmodifiable(_cookies);

  /// Cookie header for the WebSocket handshake (`GET /api/v1/ws`
  /// authenticates with the session cookie, same as REST). Null
  /// when no session cookie is held. The refresh token is never
  /// exposed here: it travels only in its own cookie jar entry if
  /// the server set one, and the socket handshake needs only the
  /// session cookie.
  String? get cookieHeader {
    if (_cookies.isEmpty) return null;
    return _cookies.entries.map((e) => '${e.key}=${e.value}').join('; ');
  }

  /// WebSocket URI for a path: http -> ws, https -> wss, same host
  /// and port as the REST base URL. Used by the realtime gateway
  /// client; the gateway requires wss in production, same as the
  /// release https gate on the REST base URL.
  Uri wsUri(String path, [Map<String, String>? query]) {
    final rest = uri(path, query);
    return rest.replace(scheme: rest.scheme == 'https' ? 'wss' : 'ws');
  }

  Uri uri(String path, [Map<String, String>? query]) {
    final clean = path.startsWith('/') ? path.substring(1) : path;
    return _baseUrl
        .resolve(clean)
        .replace(
          queryParameters: query == null || query.isEmpty ? null : query,
        );
  }

  Future<ApiResponse> get(
    String path, {
    Map<String, String>? query,
    bool allowAuthRetry = true,
  }) => _send('GET', path, query: query, allowAuthRetry: allowAuthRetry);

  Future<ApiResponse> post(
    String path, {
    Object? jsonBody,
    String? idempotencyKey,
    bool allowAuthRetry = true,
  }) => _send(
    'POST',
    path,
    jsonBody: jsonBody,
    idempotencyKey: idempotencyKey,
    allowAuthRetry: allowAuthRetry,
  );

  Future<ApiResponse> patch(
    String path, {
    Object? jsonBody,
    String? idempotencyKey,
    bool allowAuthRetry = true,
  }) => _send(
    'PATCH',
    path,
    jsonBody: jsonBody,
    idempotencyKey: idempotencyKey,
    allowAuthRetry: allowAuthRetry,
  );

  Future<ApiResponse> delete(
    String path, {
    Map<String, String>? query,
    bool allowAuthRetry = true,
  }) => _send('DELETE', path, query: query, allowAuthRetry: allowAuthRetry);

  /// Sends a request with an explicit `Authorization` header, used
  /// only by POST /api/v1/identity/auth/refresh, the one endpoint
  /// that accepts the refresh bearer token.
  Future<ApiResponse> postWithBearer(String path, String bearerToken) {
    return _send(
      'POST',
      path,
      bearerOverride: 'Bearer $bearerToken',
      allowAuthRetry: false,
    );
  }

  /// True when the server set a refresh cookie this run. Used by
  /// the auth repository to skip a refresh attempt when there is
  /// no credential at all (no stored token, no cookie).
  bool get hasRefreshCookie => _cookies.containsKey('refresh_token');

  Future<ApiResponse> _send(
    String method,
    String path, {
    Map<String, String>? query,
    Object? jsonBody,
    String? idempotencyKey,
    String? bearerOverride,
    bool allowAuthRetry = true,
    bool retriedAfterAuth = false,
  }) async {
    var attempt = 0;
    while (true) {
      attempt++;
      final correlationId = _uuid.v4();
      final headers = <String, String>{
        'X-Correlation-ID': correlationId,
        'Accept': 'application/json',
      };
      if (_cookies.isNotEmpty) {
        headers['Cookie'] = _cookies.entries
            .map((e) => '${e.key}=${e.value}')
            .join('; ');
      }
      if (bearerOverride != null) {
        headers['Authorization'] = bearerOverride;
      }
      final cacheKey = method == 'GET' && bearerOverride == null
          ? uri(path, query).toString()
          : null;
      final cached = cacheKey == null ? null : etagCache.get(cacheKey);
      if (cached != null) headers['If-None-Match'] = cached.etag;
      if (method != 'GET') {
        headers['Content-Type'] = 'application/json';
        if (csrfToken != null &&
            csrfToken!.isNotEmpty &&
            bearerOverride == null) {
          headers['X-CSRF-Token'] = csrfToken!;
        }
        if (idempotencyKey != null) {
          headers['Idempotency-Key'] = idempotencyKey;
        }
      }

      http.Response response;
      try {
        final request = http.Request(method, uri(path, query))
          ..headers.addAll(headers);
        if (jsonBody != null) {
          request.body = jsonEncode(jsonBody);
        }
        final streamed = await _http
            .send(request)
            .timeout(const Duration(seconds: 30));
        response = await http.Response.fromStream(streamed);
      } on TimeoutException catch (e) {
        if (attempt < maxAttempts) {
          await Future<void>.delayed(_backoff(attempt));
          continue;
        }
        throw TransportException(
          'Request timed out after $maxAttempts attempts',
          cause: e,
        );
      } on SocketException catch (e) {
        if (attempt < maxAttempts) {
          await Future<void>.delayed(_backoff(attempt));
          continue;
        }
        throw TransportException(
          'Could not reach the server. Check your connection.',
          cause: e,
        );
      } on http.ClientException catch (e) {
        if (attempt < maxAttempts) {
          await Future<void>.delayed(_backoff(attempt));
          continue;
        }
        throw TransportException('Network error: ${e.message}', cause: e);
      }

      _storeCookies(response);
      final echoed = response.headers['x-correlation-id'] ?? correlationId;

      if (response.statusCode == 401 &&
          allowAuthRetry &&
          !retriedAfterAuth &&
          onUnauthorized != null) {
        final refreshed = await onUnauthorized!();
        if (refreshed) {
          return _send(
            method,
            path,
            query: query,
            jsonBody: jsonBody,
            idempotencyKey: idempotencyKey,
            bearerOverride: bearerOverride,
            allowAuthRetry: allowAuthRetry,
            retriedAfterAuth: true,
          );
        }
      }

      if (_isRetryable(response.statusCode) && attempt < maxAttempts) {
        await Future<void>.delayed(_retryAfter(response) ?? _backoff(attempt));
        continue;
      }

      if (cacheKey != null) {
        if (response.statusCode == 304 && cached != null) {
          response = http.Response.bytes(
            utf8.encode(cached.body),
            200,
            headers: response.headers,
          );
        } else if (response.statusCode == 200) {
          final etag = response.headers['etag'];
          if (etag != null)
            etagCache.put(
              cacheKey,
              etag,
              utf8.decode(response.bodyBytes, allowMalformed: true),
            );
        }
      }
      return _decode(response, echoed);
    }
  }

  ApiResponse _decode(http.Response response, String correlationId) {
    Object? body;
    // JSON is UTF-8 (RFC 8259); response.body would assume latin-1 when
    // the server omits a charset, garbling non-ASCII names.
    if (response.bodyBytes.isNotEmpty) {
      try {
        body = jsonDecode(
          utf8.decode(response.bodyBytes, allowMalformed: true),
        );
      } on FormatException {
        body = null;
      }
    }
    if (response.statusCode >= 200 && response.statusCode < 300) {
      return ApiResponse(
        statusCode: response.statusCode,
        body: body,
        correlationId: correlationId,
      );
    }
    final parsed = ApiError.tryParse(
      body,
      statusCode: response.statusCode,
      correlationId: correlationId,
    );
    throw parsed ??
        ApiError(
          code: 'platform.http_${response.statusCode}',
          module: 'platform',
          message: 'Request failed with status ${response.statusCode}.',
          statusCode: response.statusCode,
          correlationId: correlationId,
        );
  }

  bool _isRetryable(int status) => status == 429 || status >= 500;

  Duration? _retryAfter(http.Response response) {
    final raw = response.headers['retry-after'];
    if (raw == null) return null;
    final seconds = int.tryParse(raw);
    if (seconds == null) return null;
    return Duration(seconds: seconds.clamp(0, 60));
  }

  Duration _backoff(int attempt) {
    // 1s, 2s, 4s, capped. Jitter is intentionally absent: the
    // client is one device, not a fleet retrying in lockstep.
    final seconds = 1 << (attempt - 1);
    return Duration(seconds: seconds > 8 ? 8 : seconds);
  }

  void _storeCookies(http.Response response) {
    final setCookie = response.headers['set-cookie'];
    if (setCookie == null) return;
    for (final part in setCookie.split(',')) {
      final pair = part.split(';').first.trim().split('=');
      if (pair.length == 2 && pair[0].isNotEmpty) {
        _cookies[pair[0]] = pair[1];
      }
    }
  }

  void clearSession() {
    etagCache.clear();
    csrfToken = null;
    _cookies.clear();
  }

  void close() => _http.close();
}
