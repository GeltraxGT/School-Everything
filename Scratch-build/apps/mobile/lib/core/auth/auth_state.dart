import 'package:flutter/foundation.dart';

import '../errors/api_error.dart';
import '../models/models.dart';
import 'auth_repository.dart';

/// The session lifecycle as a state machine, not scattered booleans.
///
/// States:
/// - [AuthStatus.unauthenticated]: no session. Login screen.
/// - [AuthStatus.authenticating]: a login or refresh is in flight.
/// - [AuthStatus.needsTenant]: logged in, but the session has no
///   active tenant. The tenant picker must run before the shell.
/// - [AuthStatus.authenticated]: a session with an active tenant.
/// - [AuthStatus.locked]: a session exists but the app was
///   backgrounded or idle. Biometric re-entry (or password) unlocks
///   it. The server session is still validated on unlock: a local
///   biometric success alone never proves the session is valid.
/// - [AuthStatus.failure]: the last attempt failed with [lastError].
///   The previous state is kept in [previousStatus] so the UI can
///   offer the right retry.
enum AuthStatus {
  unauthenticated,
  authenticating,
  needsTenant,
  authenticated,
  locked,
  failure,
}

/// Owns the session state for the whole app. The UI observes this
/// controller and renders one screen per state; it never re-derives
/// session state from tokens or flags of its own.
class AuthController extends ChangeNotifier {
  AuthController({required AuthRepository repository}) : _repo = repository;

  final AuthRepository _repo;

  AuthStatus _status = AuthStatus.unauthenticated;
  AuthStatus get status => _status;

  AuthStatus? _previousStatus;
  AuthStatus? get previousStatus => _previousStatus;

  MeResponse? _me;
  MeResponse? get me => _me;

  ApiError? _lastError;
  ApiError? get lastError => _lastError;

  bool get isAuthenticated => _status == AuthStatus.authenticated;
  bool get needsTenant => _status == AuthStatus.needsTenant;
  bool get isLocked => _status == AuthStatus.locked;

  /// Restores a session after an app restart. With a stored refresh
  /// credential, refreshes and then loads `/me`. Without one, the
  /// user stays unauthenticated. A refresh that fails because the
  /// family was revoked signs the user out: the credential is gone
  /// and there is nothing to retry.
  Future<void> restoreSession() async {
    _setStatus(AuthStatus.authenticating);
    final refreshed = await _repo.tryRefresh();
    if (!refreshed) {
      _me = null;
      _setStatus(AuthStatus.unauthenticated);
      return;
    }
    await _loadMe();
  }

  Future<void> login({required String identifier, required String password}) async {
    _setStatus(AuthStatus.authenticating);
    _lastError = null;
    try {
      final result = await _repo.login(identifier: identifier, password: password);
      if (result.hasActiveTenant) {
        await _loadMe();
      } else {
        _me = MeResponse(
          user: result.user,
          memberships: result.memberships,
          rolesInActiveTenant: const [],
          activeTenantId: null,
        );
        _setStatus(AuthStatus.needsTenant);
      }
    } on ApiError catch (e) {
      _lastError = e;
      _setStatus(AuthStatus.failure, previous: AuthStatus.unauthenticated);
    } on TransportException catch (e) {
      _lastError = ApiError(
        code: 'platform.offline',
        module: 'platform',
        message: e.message,
      );
      _setStatus(AuthStatus.failure, previous: AuthStatus.unauthenticated);
    }
  }

  /// Selects the active tenant, then loads `/me` to confirm the
  /// server accepted the switch. The tenant is never taken from a
  /// client value outside this sanctioned call (ADR-011).
  Future<void> selectTenant({required String membershipId}) async {
    _setStatus(AuthStatus.authenticating);
    try {
      await _repo.selectTenant(membershipId: membershipId);
      await _loadMe();
    } on ApiError catch (e) {
      _lastError = e;
      _setStatus(AuthStatus.failure, previous: AuthStatus.needsTenant);
    }
  }

  /// Locks the app without ending the server session. Used when the
  /// app is backgrounded or idle. Unlock re-validates the session
  /// with the server after the local check succeeds.
  void lock() {
    if (_status == AuthStatus.authenticated) {
      _setStatus(AuthStatus.locked);
    }
  }

  /// Unlocks after a local check (biometric or password) succeeded.
  /// The server session is re-validated with `/me`: a revoked
  /// session, a deactivated account, or a lost-device revocation
  /// signs the user out even though the local check passed.
  Future<void> unlockAfterLocalCheck() async {
    _setStatus(AuthStatus.authenticating);
    try {
      await _loadMe();
    } on ApiError catch (e) {
      _lastError = e;
      if (e.isUnauthenticated || e.isRefreshRevoked) {
        await _repo.logout();
        _me = null;
        _setStatus(AuthStatus.unauthenticated);
      } else {
        _setStatus(AuthStatus.failure, previous: AuthStatus.locked);
      }
    }
  }

  Future<void> logout() async {
    await _repo.logout();
    _me = null;
    _lastError = null;
    _setStatus(AuthStatus.unauthenticated);
  }

  Future<void> _loadMe() async {
    final loaded = await _repo.me();
    _me = loaded;
    if (loaded.activeTenantId == null) {
      _setStatus(AuthStatus.needsTenant);
    } else {
      _setStatus(AuthStatus.authenticated);
    }
  }

  void _setStatus(AuthStatus next, {AuthStatus? previous}) {
    _previousStatus = previous ?? _status;
    _status = next;
    notifyListeners();
  }
}

/// Which home shell the active membership gets.
///
/// The shell is navigation only. Server-side authorization decides
/// what the user may actually do; a family shell never grants
/// anything, and a staff shell never bypasses a permission check.
/// Classification is a hint from role preset names (spec §3: common
/// presets include Student, Parent/guardian, Teacher, Institution
/// administrator). A user holding both family and staff roles gets
/// the staff shell, which surfaces the family tabs as well.
enum HomeAudience { family, staff }

HomeAudience audienceFor(MeResponse me) {
  final roles = me.activeMembership?.roleNames ?? const <String>{};
  final lower = roles.map((r) => r.toLowerCase()).toSet();
  final isStaff = lower.any(
    (r) =>
        r.contains('teacher') ||
        r.contains('admin') ||
        r.contains('principal') ||
        r.contains('coordinator') ||
        r.contains('warden') ||
        r.contains('librarian') ||
        r.contains('accountant') ||
        r.contains('staff') ||
        r.contains('faculty') ||
        r.contains('hod') ||
        r.contains('dean') ||
        r.contains('driver') ||
        r.contains('auditor'),
  );
  if (isStaff) return HomeAudience.staff;
  return HomeAudience.family;
}
