import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:school_platform/core/network/api_client.dart';
import 'package:school_platform/core/storage/outbox.dart';
import 'package:school_platform/core/storage/outbox_store.dart';

void main() {
  test(
    'unchanged GET is revalidated with If-None-Match and served from cache on 304',
    () async {
      final seen = <String?>[];
      final body = utf8.encode(
        jsonEncode({
          'data': [
            {'name': 'आर्यन Śarma'},
          ],
        }),
      );
      final client = ApiClient(
        baseUrl: Uri.parse('http://api.test'),
        httpClient: MockClient((req) async {
          seen.add(req.headers['If-None-Match']);
          if (req.headers['If-None-Match'] == 'W/"abc"')
            return http.Response('', 304);
          return http.Response.bytes(
            body,
            200,
            headers: {'etag': 'W/"abc"', 'content-type': 'application/json'},
          );
        }),
      );
      final first = await client.get('/api/v1/students');
      final second = await client.get('/api/v1/students');
      expect(seen, [null, 'W/"abc"']);
      expect(second.statusCode, 200);
      expect(jsonEncode(second.body), jsonEncode(first.body));
      expect(
        ((second.body as Map)['data'] as List).first['name'],
        'आर्यन Śarma',
      );
      client.clearSession();
      expect(client.etagCache.length, 0);
    },
  );

  test(
    'queued writes survive a restart with the same idempotency key',
    () async {
      final store = MemoryOutboxStore();
      final before = Outbox(store: store)
        ..enqueue(
          PendingWrite.enqueue(
            kind: 'hostel.gate.record',
            path: '/api/v1/hostel/gate',
            payload: {'direction': 'in'},
          ),
        );
      final key = before.pending.single.idempotencyKey;
      await Future<void>.delayed(Duration.zero);

      final after = Outbox(store: store);
      await after.restore();
      expect(after.pending.single.idempotencyKey, key);

      final result = await after.replay((_) async => true);
      expect(result.succeeded, hasLength(1));
      expect(await store.load(), isEmpty);
    },
  );
}
