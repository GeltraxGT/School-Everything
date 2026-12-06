import 'package:flutter_test/flutter_test.dart';
import 'package:school_platform/core/config/app_config.dart';
import 'package:school_platform/core/storage/secure_credential_store.dart';

void main() {
  group('AppConfig', () {
    test('defaults to the contract local server', () {
      final config = AppConfig.fromEnvironment();
      expect(config.baseUrl.toString(), 'http://localhost:8080');
      expect(config.isSecure, isFalse);
    });

    test('release builds refuse cleartext HTTP', () {
      final config = AppConfig.forTest(baseUrl: 'http://192.168.1.10:8080');
      expect(() => config.validate(isRelease: true), throwsArgumentError);
      expect(() => config.validate(isRelease: false), returnsNormally);
    });

    test('release builds accept https', () {
      final config = AppConfig.forTest(baseUrl: 'https://api.school.example');
      expect(() => config.validate(isRelease: true), returnsNormally);
      expect(config.isSecure, isTrue);
    });

    test('rejects a non-http scheme', () {
      final config = AppConfig.forTest(baseUrl: 'ftp://example.com');
      expect(() => config.validate(isRelease: false), throwsArgumentError);
    });
  });

  group('InMemoryCredentialStore', () {
    test('round-trips the refresh token and the biometric flag', () async {
      final store = InMemoryCredentialStore();
      expect(await store.readRefreshToken(), isNull);
      expect(await store.readBiometricEnabled(), isFalse);

      await store.writeRefreshToken('token-1');
      await store.writeBiometricEnabled(true);
      expect(await store.readRefreshToken(), 'token-1');
      expect(await store.readBiometricEnabled(), isTrue);

      await store.deleteRefreshToken();
      expect(await store.readRefreshToken(), isNull);

      await store.deleteAll();
      expect(await store.readBiometricEnabled(), isFalse);
    });
  });
}
