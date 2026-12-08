import 'dart:async';

import 'package:school_platform/core/auth/auth_repository.dart';
import 'package:school_platform/core/models/models.dart';
import 'package:school_platform/core/network/api_client.dart';
import 'package:school_platform/core/storage/secure_credential_store.dart';

import 'test_client.dart';

/// Scriptable stand-in for [AuthRepository] for pages that take the
/// repository directly (SessionsPage). The real repository is a
/// concrete class over HTTP, so a test that needs a hung, failing,
/// or offline sessions call scripts this fake instead of scripting
/// HTTP: the page under test cannot tell the difference, and the
/// test asserts the exact state the user sees.
class FakeAuthRepository extends AuthRepository {
  FakeAuthRepository({
    Future<List<SessionInfo>> Function()? onSessions,
    Future<bool> Function(String sessionId)? onRevokeSession,
  }) : _onSessions = onSessions,
       _onRevokeSession = onRevokeSession,
       super(
         apiClient: ApiClient(
           baseUrl: Uri.parse('http://localhost:8080'),
           httpClient: FakeHttpClient([]),
         ),
         credentialStore: InMemoryCredentialStore(),
       );

  final Future<List<SessionInfo>> Function()? _onSessions;
  final Future<bool> Function(String sessionId)? _onRevokeSession;

  @override
  Future<List<SessionInfo>> sessions({int page = 1, int pageSize = 20}) =>
      _onSessions?.call() ?? Future.value(const []);

  @override
  Future<bool> revokeSession(String sessionId, {String? reason}) =>
      _onRevokeSession?.call(sessionId) ?? Future.value(true);
}
