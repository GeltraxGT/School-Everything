import '../errors/api_error.dart';
import '../models/models.dart';
import '../network/api_client.dart';
import '../storage/secure_credential_store.dart';

/// Identity API, exactly as contracted in openapi v0.2.0-phase2.
///
/// Endpoints:
/// - POST /api/v1/identity/auth/login
/// - POST /api/v1/identity/auth/refresh (the only refresh-bearer endpoint)
/// - GET  /api/v1/identity/auth/me
/// - GET  /api/v1/identity/auth/memberships
/// - POST /api/v1/identity/auth/tenant/select
/// - GET  /api/v1/identity/auth/sessions
/// - POST /api/v1/identity/auth/sessions/{sessionId}/revoke
/// - POST /api/v1/identity/auth/logout
///
/// The repository owns the credential lifecycle: after login it
/// holds the CSRF token on the client; after refresh it rotates the
/// stored refresh token (the presented token is revoked server-side
/// and must never be reused). A revoked or reused refresh token
/// returns 401 `identity.refresh_revoked` and revokes the whole
/// token family: the repository treats that as a full sign-out, not
/// a retryable error.
class AuthRepository {
  AuthRepository({
    required ApiClient apiClient,
    required SecureCredentialStore credentialStore,
    this.deviceLabel,
  })  : _api = apiClient,
        _store = credentialStore;

  final ApiClient _api;
  final SecureCredentialStore _store;

  /// Recorded at login so the session list shows which device this
  /// session is. The server treats it as a display label only.
  final String? deviceLabel;

  Future<LoginResponse> login({
    required String identifier,
    required String password,
  }) async {
    final response = await _api.post(
      '/api/v1/identity/auth/login',
      jsonBody: {
        'identifier': identifier,
        'password': password,
        if (deviceLabel != null) 'device_label': deviceLabel,
      },
      // A login 401 means the credentials are wrong. Refreshing
      // here would loop: there is no session to refresh yet.
      allowAuthRetry: false,
    );
    final login = LoginResponse.fromJson(_bodyMap(response.body));
    _api.csrfToken = login.csrfToken;
    return login;
  }

  /// Refreshes the session with the stored refresh token.
  ///
  /// Sends the token as `Authorization: Bearer <token>` (the
  /// contract's RefreshBearer scheme). The HttpOnly refresh cookie
  /// the login set is the server-side fallback per ADR-015, so a
  /// missing stored token still refreshes while the cookie lives.
  /// On success the rotated token replaces the stored one. On
  /// `identity.refresh_revoked` the stored credential is deleted
  /// and the caller must sign the user out: the family is revoked.
  Future<RefreshResponse> refresh() async {
    final stored = await _store.readRefreshToken();
    final response = stored == null || stored.isEmpty
        // No stored token: the HttpOnly refresh cookie is the
        // server-side fallback per ADR-015. The call itself never
        // triggers the 401 refresh hook (postWithBearer and the
        // allowAuthRetry flag below both disable it): refreshing
        // the refresh would loop.
        ? await _api.post('/api/v1/identity/auth/refresh', allowAuthRetry: false)
        : await _api.postWithBearer('/api/v1/identity/auth/refresh', stored);
    final refreshed = RefreshResponse.fromJson(_bodyMap(response.body));
    await _store.writeRefreshToken(refreshed.refreshToken);
    _api.csrfToken = refreshed.csrfToken;
    return refreshed;
  }

  /// Best-effort refresh for the 401 hook. Returns false when there
  /// is no stored credential or the refresh is rejected, so the
  /// caller surfaces the 401 instead of looping.
  Future<bool> tryRefresh() async {
    // No credential anywhere (no stored token, no refresh cookie):
    // there is nothing to refresh. Skip the network call entirely
    // instead of asking the server to reject an empty refresh.
    final stored = await _store.readRefreshToken();
    if ((stored == null || stored.isEmpty) && !_api.hasRefreshCookie) {
      return false;
    }
    try {
      await refresh();
      return true;
    } on ApiError catch (e) {
      if (e.isRefreshRevoked || e.isUnauthenticated) {
        await _store.deleteRefreshToken();
        _api.clearSession();
      }
      return false;
    } on TransportException {
      return false;
    }
  }

  Future<MeResponse> me() async {
    final response = await _api.get('/api/v1/identity/auth/me');
    return MeResponse.fromJson(_bodyMap(response.body));
  }

  Future<List<Membership>> memberships({int page = 1, int pageSize = 20}) async {
    final response = await _api.get(
      '/api/v1/identity/auth/memberships',
      query: {'page': '$page', 'page_size': '$pageSize'},
    );
    final body = _bodyMap(response.body);
    final data = body['data'];
    if (data is! List) return const [];
    return data
        .whereType<Map<String, dynamic>>()
        .map(Membership.fromJson)
        .toList(growable: false);
  }

  Future<MeResponse> selectTenant({required String membershipId}) async {
    final response = await _api.post(
      '/api/v1/identity/auth/tenant/select',
      jsonBody: {'membership_id': membershipId},
    );
    return MeResponse.fromJson(_bodyMap(response.body));
  }

  Future<List<SessionInfo>> sessions({int page = 1, int pageSize = 20}) async {
    final response = await _api.get(
      '/api/v1/identity/auth/sessions',
      query: {'page': '$page', 'page_size': '$pageSize'},
    );
    final body = _bodyMap(response.body);
    final data = body['data'];
    if (data is! List) return const [];
    return data
        .whereType<Map<String, dynamic>>()
        .map(SessionInfo.fromJson)
        .toList(growable: false);
  }

  Future<bool> revokeSession(String sessionId, {String? reason}) async {
    final response = await _api.post(
      '/api/v1/identity/auth/sessions/$sessionId/revoke',
      jsonBody: reason == null ? null : {'reason': reason},
    );
    final body = _bodyMap(response.body);
    return body['revoked'] == true;
  }

  /// Revokes the current session server-side, then clears every
  /// local credential. The local clear happens even when the server
  /// call fails: a logout the user asked for must not leave a
  /// usable refresh token on the device.
  Future<void> logout() async {
    try {
      await _api.post('/api/v1/identity/auth/logout');
    } catch (_) {
      // Logout is local-first: the server session expires on its
      // own, but the device must not keep the credential.
    }
    await _store.deleteRefreshToken();
    await _store.writeBiometricEnabled(false);
    _api.clearSession();
  }

  Map<String, dynamic> _bodyMap(Object? body) {
    if (body is Map<String, dynamic>) return body;
    throw const FormatException('Expected a JSON object response body');
  }
}
