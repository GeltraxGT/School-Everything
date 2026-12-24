/// The stable error envelope from the backend contract.
///
/// Every API error body is `{"error": {"code", "module", "message",
/// "details"}}`. `code` is stable across releases and namespaced
/// `<module>.<reason>`, for example `identity.invalid_credentials`.
/// `message` is safe to show to the user. `details` carries
/// machine-readable context only and never contains secrets, tokens,
/// passwords, or message contents.
class ApiError implements Exception {
  const ApiError({
    required this.code,
    required this.module,
    required this.message,
    this.details,
    this.statusCode,
    this.correlationId,
  });

  /// Parses an error envelope body. Returns null when the body is not
  /// a recognisable envelope, so callers can fall back to a generic
  /// error instead of crashing on an unexpected shape.
  static ApiError? tryParse(
    Object? body, {
    int? statusCode,
    String? correlationId,
  }) {
    if (body is! Map<String, dynamic>) return null;
    final error = body['error'];
    if (error is! Map<String, dynamic>) return null;
    final code = error['code'];
    final message = error['message'];
    if (code is! String || message is! String) return null;
    return ApiError(
      code: code,
      module: error['module'] is String ? error['module'] as String : '',
      message: humanizeErrorMessage(message),
      details: error['details'] is Map<String, dynamic>
          ? error['details'] as Map<String, dynamic>
          : null,
      statusCode: statusCode,
      correlationId: correlationId,
    );
  }

  /// Field-level validation failures, when `details.field_errors` is
  /// present as a list of `{field, code, message}` objects.
  List<FieldError> get fieldErrors {
    final raw = details?['field_errors'];
    if (raw is! List) return const [];
    return raw
        .whereType<Map<String, dynamic>>()
        .map(FieldError.tryParse)
        .whereType<FieldError>()
        .toList(growable: false);
  }

  final String code;
  final String module;
  final String message;
  final Map<String, dynamic>? details;

  /// HTTP status of the response that carried this error, if known.
  final int? statusCode;

  /// Echoed `X-Correlation-ID` of the failed request, for support.
  final String? correlationId;

  bool get isUnauthenticated => code == 'identity.unauthenticated';
  bool get isInvalidCredentials => code == 'identity.invalid_credentials';
  bool get isRefreshRevoked => code == 'identity.refresh_revoked';
  bool get isRateLimited => code == 'identity.rate_limited';
  bool get isNotImplemented => code == 'platform.not_implemented';
  bool get isForbidden => code == 'identity.forbidden';

  @override
  String toString() => 'ApiError($code): $message';
}

final RegExp _permissionCode = RegExp(r'\b[a-z]+(\.[a-z_]+){1,3}\b');

/// Server messages such as `Permission academics.timetable.manage is
/// required.` name an internal permission code. Users never see the
/// code: the message becomes a plain sentence.
String humanizeErrorMessage(String message) {
  if (message.toLowerCase().contains('permission') &&
      _permissionCode.hasMatch(message)) {
    return "You don't have access to this yet. Ask your school admin.";
  }
  // Field names such as academic_year_id mean the app sent a bad
  // request. The user cannot fix that.
  if (RegExp(r'\b[a-z]+(_[a-z]+)+\b').hasMatch(message)) {
    return 'Something went wrong on our side. Please try again.';
  }
  return message;
}

class FieldError {
  const FieldError({
    required this.field,
    required this.code,
    required this.message,
  });

  static FieldError? tryParse(Map<String, dynamic> json) {
    final field = json['field'];
    final code = json['code'];
    final message = json['message'];
    if (field is! String || code is! String || message is! String) return null;
    return FieldError(field: field, code: code, message: message);
  }

  final String field;
  final String code;
  final String message;
}

/// A transport-level failure: no response arrived at all (offline,
/// DNS, TLS, timeout). Distinct from [ApiError], which means the
/// server answered with an error envelope.
class TransportException implements Exception {
  const TransportException(this.message, {this.cause});

  final String message;
  final Object? cause;

  @override
  String toString() => 'TransportException: $message';
}
