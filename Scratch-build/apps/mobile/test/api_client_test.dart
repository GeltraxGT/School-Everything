import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:school_platform/core/errors/api_error.dart';
import 'package:school_platform/core/network/api_client.dart';

import 'test_client.dart';

void main() {
  group('ApiClient', () {
    test('sends X-Correlation-ID on every request', () async {
      final http = FakeHttpClient([
        jsonResponse({'ok': true}, 200),
      ]);
      final client = ApiClient(
        baseUrl: Uri.parse('http://localhost:8080'),
        httpClient: http,
      );

      final response = await client.get('/api/v1/identity/auth/me');

      expect(response.statusCode, 200);
      expect(http.requests, hasLength(1));
      final correlationId = http.requests.single.headers['X-Correlation-ID'];
      expect(correlationId, isNotNull);
      expect(correlationId, isNotEmpty);
      expect(response.correlationId, correlationId);
    });

    test('sends X-CSRF-Token on unsafe requests only', () async {
      final http = FakeHttpClient([
        jsonResponse({'ok': true}, 200),
        jsonResponse({'ok': true}, 200),
      ]);
      final client = ApiClient(
        baseUrl: Uri.parse('http://localhost:8080'),
        httpClient: http,
      );
      client.csrfToken = 'csrf-123';

      await client.get('/api/v1/identity/auth/me');
      await client.post('/api/v1/identity/auth/logout');

      expect(http.requests[0].headers['X-CSRF-Token'], isNull);
      expect(http.requests[1].headers['X-CSRF-Token'], 'csrf-123');
    });

    test('parses the error envelope into ApiError', () async {
      final http = FakeHttpClient([
        jsonResponse(
          errorBody(
            'identity.invalid_credentials',
            'Identifier or password is incorrect.',
          ),
          401,
        ),
      ]);
      final client = ApiClient(
        baseUrl: Uri.parse('http://localhost:8080'),
        httpClient: http,
      );

      await expectLater(
        client.post(
          '/api/v1/identity/auth/login',
          jsonBody: {'identifier': 'a@b.c', 'password': 'wrong'},
        ),
        throwsA(
          isA<ApiError>()
              .having((e) => e.code, 'code', 'identity.invalid_credentials')
              .having((e) => e.statusCode, 'statusCode', 401),
        ),
      );
    });

    test(
      'retries a 429 once when Retry-After is zero, then succeeds',
      () async {
        final http = FakeHttpClient([
          jsonResponse(
            errorBody('identity.rate_limited', 'Too many login attempts.'),
            429,
            headers: {'retry-after': '0'},
          ),
          jsonResponse({'ok': true}, 200),
        ]);
        final client = ApiClient(
          baseUrl: Uri.parse('http://localhost:8080'),
          httpClient: http,
        );

        final response = await client.get('/api/v1/identity/auth/me');

        expect(response.statusCode, 200);
        expect(http.requests, hasLength(2));
      },
    );

    test('retries a 401 once after the refresh hook succeeds', () async {
      final http = FakeHttpClient([
        jsonResponse(
          errorBody(
            'identity.unauthenticated',
            'No valid session was presented.',
          ),
          401,
        ),
        jsonResponse({'ok': true}, 200),
      ]);
      var refreshCalls = 0;
      final client = ApiClient(
        baseUrl: Uri.parse('http://localhost:8080'),
        httpClient: http,
        onUnauthorized: () async {
          refreshCalls++;
          return true;
        },
      );

      final response = await client.get('/api/v1/identity/auth/me');

      expect(response.statusCode, 200);
      expect(refreshCalls, 1);
      expect(http.requests, hasLength(2));
    });

    test('surfaces the 401 when the refresh hook declines', () async {
      final http = FakeHttpClient([
        jsonResponse(
          errorBody(
            'identity.unauthenticated',
            'No valid session was presented.',
          ),
          401,
        ),
      ]);
      final client = ApiClient(
        baseUrl: Uri.parse('http://localhost:8080'),
        httpClient: http,
        onUnauthorized: () async => false,
      );

      await expectLater(
        client.get('/api/v1/identity/auth/me'),
        throwsA(
          isA<ApiError>().having(
            (e) => e.code,
            'code',
            'identity.unauthenticated',
          ),
        ),
      );
      expect(http.requests, hasLength(1));
    });

    test('sends the Idempotency-Key header on a retried write', () async {
      final http = FakeHttpClient([
        jsonResponse({'ok': true}, 200),
      ]);
      final client = ApiClient(
        baseUrl: Uri.parse('http://localhost:8080'),
        httpClient: http,
      );

      await client.post(
        '/api/v1/identity/auth/tenant/select',
        jsonBody: {'membership_id': 'm-1'},
        idempotencyKey: 'key-123',
      );

      expect(http.requests.single.headers['Idempotency-Key'], 'key-123');
      expect(jsonDecode(http.requestBodies.single!)['membership_id'], 'm-1');
    });

    test('stores session cookies from Set-Cookie and replays them', () async {
      final http = FakeHttpClient([
        jsonResponse(
          {'ok': true},
          200,
          headers: {'set-cookie': 'session_id=abc123; Path=/; HttpOnly'},
        ),
        jsonResponse({'ok': true}, 200),
      ]);
      final client = ApiClient(
        baseUrl: Uri.parse('http://localhost:8080'),
        httpClient: http,
      );

      await client.get('/api/v1/identity/auth/me');
      await client.get('/api/v1/identity/auth/me');

      expect(http.requests[1].headers['Cookie'], contains('session_id=abc123'));
    });

    test('gives up after maxAttempts on persistent 500s', () async {
      final http = FakeHttpClient([
        jsonResponse(
          errorBody('platform.internal', 'Boom.', module: 'platform'),
          500,
          headers: {'retry-after': '0'},
        ),
        jsonResponse(
          errorBody('platform.internal', 'Boom.', module: 'platform'),
          500,
          headers: {'retry-after': '0'},
        ),
        jsonResponse(
          errorBody('platform.internal', 'Boom.', module: 'platform'),
          500,
          headers: {'retry-after': '0'},
        ),
      ]);
      final client = ApiClient(
        baseUrl: Uri.parse('http://localhost:8080'),
        httpClient: http,
        maxAttempts: 3,
      );

      await expectLater(
        client.get('/api/v1/identity/auth/me'),
        throwsA(isA<ApiError>().having((e) => e.statusCode, 'statusCode', 500)),
      );
      expect(http.requests, hasLength(3));
    });
  });
}
