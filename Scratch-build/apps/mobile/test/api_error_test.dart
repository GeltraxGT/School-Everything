import 'package:flutter_test/flutter_test.dart';
import 'package:school_platform/core/errors/api_error.dart';

void main() {
  group('ApiError.tryParse', () {
    test('parses the standard error envelope', () {
      final error = ApiError.tryParse(
        {
          'error': {
            'code': 'identity.invalid_credentials',
            'module': 'identity',
            'message': 'Identifier or password is incorrect.',
          },
        },
        statusCode: 401,
        correlationId: 'corr-1',
      );

      expect(error, isNotNull);
      expect(error!.code, 'identity.invalid_credentials');
      expect(error.module, 'identity');
      expect(error.message, 'Identifier or password is incorrect.');
      expect(error.statusCode, 401);
      expect(error.correlationId, 'corr-1');
      expect(error.isInvalidCredentials, isTrue);
      expect(error.isUnauthenticated, isFalse);
    });

    test('returns null for a body that is not an envelope', () {
      expect(ApiError.tryParse({'ok': true}), isNull);
      expect(ApiError.tryParse({'error': 'plain string'}), isNull);
      expect(
        ApiError.tryParse({
          'error': {'code': 'x'},
        }),
        isNull,
      );
      expect(ApiError.tryParse(null), isNull);
      expect(ApiError.tryParse('not json'), isNull);
    });

    test('exposes field_errors from details', () {
      final error = ApiError.tryParse({
        'error': {
          'code': 'identity.validation_failed',
          'module': 'identity',
          'message': 'Request failed validation.',
          'details': {
            'field_errors': [
              {
                'field': 'identifier',
                'code': 'required',
                'message': 'Required.',
              },
              {
                'field': 'password',
                'code': 'too_short',
                'message': 'Too short.',
              },
              {'field': 'broken'},
            ],
          },
        },
      });

      expect(error, isNotNull);
      expect(error!.fieldErrors, hasLength(2));
      expect(error.fieldErrors.first.field, 'identifier');
      expect(error.fieldErrors.last.code, 'too_short');
    });

    test('recognises the not-implemented code', () {
      final error = ApiError.tryParse({
        'error': {
          'code': 'platform.not_implemented',
          'module': 'platform',
          'message': 'This endpoint is planned for a later phase.',
        },
      });
      expect(error!.isNotImplemented, isTrue);
    });

    test('recognises refresh-revoked and rate-limited codes', () {
      final revoked = ApiError.tryParse({
        'error': {
          'code': 'identity.refresh_revoked',
          'module': 'identity',
          'message': 'Refresh token is invalid.',
        },
      });
      expect(revoked!.isRefreshRevoked, isTrue);

      final limited = ApiError.tryParse({
        'error': {
          'code': 'identity.rate_limited',
          'module': 'identity',
          'message': 'Too many login attempts.',
        },
      });
      expect(limited!.isRateLimited, isTrue);
    });
  });

  test('a message naming a field becomes a plain sentence', () {
    final error = ApiError.tryParse({
      'error': {
        'code': 'platform.validation_failed',
        'module': 'platform',
        'message': 'academic_year_id is required',
      },
    });
    expect(
      error!.message,
      'Something went wrong on our side. Please try again.',
    );
    expect(error.code, 'platform.validation_failed');
  });

  group('TransportException', () {
    test('is distinct from ApiError', () {
      const e = TransportException('Could not reach the server.');
      expect(e, isNot(isA<ApiError>()));
      expect(e.toString(), contains('Could not reach the server.'));
    });
  });
}
