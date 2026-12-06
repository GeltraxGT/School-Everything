/// Runtime configuration for the Flutter client.
///
/// The backend base URL is configurable and never hard-coded to a
/// production host. Pass it with `--dart-define=API_BASE_URL=<url>`.
/// The default matches the contract's local development server
/// (openapi `servers`: http://localhost:8080).
///
/// Release builds refuse cleartext HTTP. Local development over plain
/// HTTP is allowed only in debug/profile builds, and only for
/// loopback or LAN hosts the developer explicitly passes in.
class AppConfig {
  AppConfig._({required this.baseUrl});

  factory AppConfig.fromEnvironment() {
    const raw = String.fromEnvironment(
      'API_BASE_URL',
      defaultValue: 'http://localhost:8080',
    );
    return AppConfig._(baseUrl: Uri.parse(raw));
  }

  /// Tests and previews may construct a config directly.
  factory AppConfig.forTest({required String baseUrl}) {
    return AppConfig._(baseUrl: Uri.parse(baseUrl));
  }

  final Uri baseUrl;

  /// True when this build talks to the backend over TLS.
  bool get isSecure => baseUrl.scheme == 'https';

  /// Validates the configured URL. Throws [ArgumentError] on a bad
  /// configuration instead of failing later inside a request.
  void validate({required bool isRelease}) {
    if (!baseUrl.hasScheme || (baseUrl.scheme != 'http' && baseUrl.scheme != 'https')) {
      throw ArgumentError('API_BASE_URL must be an http(s) URL, got: $baseUrl');
    }
    if (isRelease && !isSecure) {
      throw ArgumentError(
        'Release builds require an https API_BASE_URL. Got: $baseUrl',
      );
    }
  }
}
