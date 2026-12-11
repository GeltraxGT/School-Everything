import 'package:flutter_test/flutter_test.dart';
import 'package:school_platform/core/auth/auth_repository.dart';
import 'package:school_platform/core/auth/auth_state.dart';
import 'package:school_platform/core/network/api_client.dart';
import 'package:school_platform/core/storage/secure_credential_store.dart';

import 'models_test.dart' show loginJson, meJson, sessionJson;
import 'test_client.dart';

AuthRepository repositoryFor(
  List<dynamic> scripted,
  InMemoryCredentialStore store,
) {
  final client = ApiClient(
    baseUrl: Uri.parse('http://localhost:8080'),
    httpClient: FakeHttpClient(scripted.cast()),
  );
  final repo = AuthRepository(apiClient: client, credentialStore: store);
  client.onUnauthorized = () => repo.tryRefresh();
  return repo;
}

void main() {
  group('AuthController login', () {
    test('login with an active tenant reaches authenticated', () async {
      final store = InMemoryCredentialStore();
      final repo = repositoryFor([
        jsonResponse(loginJson(), 200),
        jsonResponse(meJson(), 200),
      ], store);
      final auth = AuthController(repository: repo);

      await auth.login(identifier: 'riya@example.school', password: 'secret');

      expect(auth.status, AuthStatus.authenticated);
      expect(auth.me?.user.email, 'riya@example.school');
      expect(auth.me?.activeTenantId, 't-1');
    });

    test('login without an active tenant needs the picker', () async {
      final store = InMemoryCredentialStore();
      final repo = repositoryFor([
        jsonResponse(loginJson(activeTenantId: null), 200),
      ], store);
      final auth = AuthController(repository: repo);

      await auth.login(identifier: 'riya@example.school', password: 'secret');

      expect(auth.status, AuthStatus.needsTenant);
      expect(auth.me?.memberships, hasLength(1));
    });

    test('wrong credentials report failure with the server message', () async {
      final store = InMemoryCredentialStore();
      final repo = repositoryFor([
        jsonResponse(
          errorBody(
            'identity.invalid_credentials',
            'Identifier or password is incorrect.',
          ),
          401,
        ),
      ], store);
      final auth = AuthController(repository: repo);

      await auth.login(identifier: 'riya@example.school', password: 'wrong');

      expect(auth.status, AuthStatus.failure);
      expect(auth.previousStatus, AuthStatus.unauthenticated);
      expect(auth.lastError?.code, 'identity.invalid_credentials');
    });

    test('tenant select switches to authenticated', () async {
      final store = InMemoryCredentialStore();
      final repo = repositoryFor([
        jsonResponse(loginJson(activeTenantId: null), 200),
        jsonResponse(meJson(), 200),
        jsonResponse(meJson(), 200),
      ], store);
      final auth = AuthController(repository: repo);

      await auth.login(identifier: 'riya@example.school', password: 'secret');
      expect(auth.status, AuthStatus.needsTenant);
      await auth.selectTenant(membershipId: 'm-1');

      expect(auth.status, AuthStatus.authenticated);
    });
  });

  group('AuthController restore', () {
    test('no stored credential stays unauthenticated', () async {
      final store = InMemoryCredentialStore();
      final repo = repositoryFor([], store);
      final auth = AuthController(repository: repo);

      await auth.restoreSession();

      expect(auth.status, AuthStatus.unauthenticated);
    });

    test('a stored refresh token restores the session', () async {
      final store = InMemoryCredentialStore();
      await store.writeRefreshToken('old-refresh-token');
      final repo = repositoryFor([
        jsonResponse({
          'session': sessionJson(),
          'refresh_token': 'new-refresh-token',
          'csrf_token': 'csrf-2',
        }, 200),
        jsonResponse(meJson(), 200),
      ], store);
      final auth = AuthController(repository: repo);

      await auth.restoreSession();

      expect(auth.status, AuthStatus.authenticated);
      expect(await store.readRefreshToken(), 'new-refresh-token');
    });

    test('a revoked refresh token signs out instead of retrying', () async {
      final store = InMemoryCredentialStore();
      await store.writeRefreshToken('revoked-token');
      final repo = repositoryFor([
        jsonResponse(
          errorBody(
            'identity.refresh_revoked',
            'Refresh token is invalid, expired, or already used.',
          ),
          401,
        ),
      ], store);
      final auth = AuthController(repository: repo);

      await auth.restoreSession();

      expect(auth.status, AuthStatus.unauthenticated);
      expect(await store.readRefreshToken(), isNull);
    });
  });

  group('AuthController lock and unlock', () {
    test('lock then unlock re-validates the session', () async {
      final store = InMemoryCredentialStore();
      final repo = repositoryFor([
        jsonResponse(loginJson(), 200),
        jsonResponse(meJson(), 200),
        jsonResponse(meJson(), 200),
      ], store);
      final auth = AuthController(repository: repo);

      await auth.login(identifier: 'riya@example.school', password: 'secret');
      expect(auth.status, AuthStatus.authenticated);
      auth.lock();
      expect(auth.status, AuthStatus.locked);
      await auth.unlockAfterLocalCheck();
      expect(auth.status, AuthStatus.authenticated);
    });

    test('unlock with a revoked session signs out', () async {
      final store = InMemoryCredentialStore();
      await store.writeRefreshToken('old-token');
      final repo = repositoryFor([
        jsonResponse(loginJson(), 200),
        jsonResponse(meJson(), 200),
        jsonResponse(
          errorBody(
            'identity.unauthenticated',
            'No valid session was presented.',
          ),
          401,
        ),
        jsonResponse(
          errorBody(
            'identity.refresh_revoked',
            'Refresh token is invalid, expired, or already used.',
          ),
          401,
        ),
      ], store);
      final auth = AuthController(repository: repo);

      await auth.login(identifier: 'riya@example.school', password: 'secret');
      auth.lock();
      await auth.unlockAfterLocalCheck();

      expect(auth.status, AuthStatus.unauthenticated);
    });

    test('logout clears the session and the stored credential', () async {
      final store = InMemoryCredentialStore();
      await store.writeRefreshToken('some-token');
      await store.writeBiometricEnabled(true);
      final repo = repositoryFor([
        jsonResponse(loginJson(), 200),
        jsonResponse(meJson(), 200),
        jsonResponse({'revoked': true}, 200),
      ], store);
      final auth = AuthController(repository: repo);

      await auth.login(identifier: 'riya@example.school', password: 'secret');
      await auth.logout();

      expect(auth.status, AuthStatus.unauthenticated);
      expect(await store.readRefreshToken(), isNull);
      expect(await store.readBiometricEnabled(), isFalse);
    });
  });
}
