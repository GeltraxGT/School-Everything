import 'package:flutter_secure_storage/flutter_secure_storage.dart';

/// Secure storage for credentials.
///
/// The refresh token is a credential. It lives only here, backed by
/// the iOS Keychain / Android Keystore through
/// `flutter_secure_storage`. It never goes into ordinary preferences,
/// plain files, logs, or analytics. The session cookie is separate
/// and lives in memory in [ApiClient]; this store holds the durable
/// refresh credential that survives an app restart.
///
/// Only the refresh token and small non-secret flags belong here.
/// Biometric enrollment state is a flag, not biometric data: the OS
/// performs matching and the app only receives a boolean result.
/// No biometric samples, templates, or face data are ever stored.
abstract class SecureCredentialStore {
  Future<void> writeRefreshToken(String token);
  Future<String?> readRefreshToken();
  Future<void> deleteRefreshToken();

  Future<void> writeBiometricEnabled(bool enabled);
  Future<bool> readBiometricEnabled();
  Future<void> deleteAll();
}

/// Production implementation over `flutter_secure_storage`.
class FlutterSecureCredentialStore implements SecureCredentialStore {
  FlutterSecureCredentialStore({FlutterSecureStorage? storage})
      : _storage = storage ??
            const FlutterSecureStorage(
              // v11 defaults: AES-GCM storage with RSA-OAEP KeyStore
              // key wrapping on Android. No extra flag needed.
              aOptions: AndroidOptions(),
              iOptions: IOSOptions(accessibility: KeychainAccessibility.first_unlock),
            );

  static const _refreshTokenKey = 'refresh_token';
  static const _biometricEnabledKey = 'biometric_enabled';

  final FlutterSecureStorage _storage;

  @override
  Future<void> writeRefreshToken(String token) =>
      _storage.write(key: _refreshTokenKey, value: token);

  @override
  Future<String?> readRefreshToken() => _storage.read(key: _refreshTokenKey);

  @override
  Future<void> deleteRefreshToken() => _storage.delete(key: _refreshTokenKey);

  @override
  Future<void> writeBiometricEnabled(bool enabled) => _storage.write(
        key: _biometricEnabledKey,
        value: enabled ? '1' : '0',
      );

  @override
  Future<bool> readBiometricEnabled() async {
    final value = await _storage.read(key: _biometricEnabledKey);
    return value == '1';
  }

  @override
  Future<void> deleteAll() => _storage.deleteAll();
}

/// In-memory store for tests and previews. Never used in production.
/// Lets tests assert credential rotation without platform channels.
class InMemoryCredentialStore implements SecureCredentialStore {
  final Map<String, String> _values = {};

  @override
  Future<void> writeRefreshToken(String token) async {
    _values['refresh_token'] = token;
  }

  @override
  Future<String?> readRefreshToken() async => _values['refresh_token'];

  @override
  Future<void> deleteRefreshToken() async {
    _values.remove('refresh_token');
  }

  @override
  Future<void> writeBiometricEnabled(bool enabled) async {
    _values['biometric_enabled'] = enabled ? '1' : '0';
  }

  @override
  Future<bool> readBiometricEnabled() async => _values['biometric_enabled'] == '1';

  @override
  Future<void> deleteAll() async {
    _values.clear();
  }
}
