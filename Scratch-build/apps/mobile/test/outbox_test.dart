import 'package:flutter_test/flutter_test.dart';
import 'package:school_platform/core/errors/api_error.dart';
import 'package:school_platform/core/storage/outbox.dart';

void main() {
  group('Outbox', () {
    test('a queued write keeps one stable idempotency key', () {
      final write = PendingWrite.enqueue(
        kind: 'communication.message.send',
        path: '/api/v1/communication/conversations/c-1/messages',
        payload: {'text': 'Hello'},
      );
      expect(write.idempotencyKey, isNotEmpty);
      expect(write.withAttempt().idempotencyKey, write.idempotencyKey);
      expect(write.attempts, 0);
      expect(write.withAttempt().attempts, 1);
    });

    test('enqueueing the same key twice keeps one entry', () {
      final outbox = Outbox();
      final write = PendingWrite.enqueue(
        kind: 'communication.message.send',
        path: '/api/v1/communication/conversations/c-1/messages',
        payload: {'text': 'Hello'},
      );
      outbox.enqueue(write);
      outbox.enqueue(write);
      expect(outbox.length, 1);
    });

    test('replay removes succeeded writes and reports them', () async {
      final outbox = Outbox();
      outbox.enqueue(
        PendingWrite.enqueue(
          kind: 'communication.message.send',
          path: '/api/v1/communication/conversations/c-1/messages',
          payload: {'text': 'First'},
        ),
      );
      outbox.enqueue(
        PendingWrite.enqueue(
          kind: 'communication.message.send',
          path: '/api/v1/communication/conversations/c-1/messages',
          payload: {'text': 'Second'},
        ),
      );

      final sentKeys = <String>[];
      final result = await outbox.replay((write) async {
        sentKeys.add(write.idempotencyKey);
        return true;
      });

      expect(result.allSucceeded, isTrue);
      expect(result.succeeded, hasLength(2));
      expect(outbox.isEmpty, isTrue);
      expect(sentKeys.toSet(), hasLength(2));
    });

    test(
      'a retryable failure stays queued, then drops after max attempts',
      () async {
        final outbox = Outbox(maxAttemptsPerWrite: 2);
        outbox.enqueue(
          PendingWrite.enqueue(
            kind: 'communication.message.send',
            path: '/api/v1/communication/conversations/c-1/messages',
            payload: {'text': 'Hello'},
          ),
        );

        final first = await outbox.replay((_) async => false);
        expect(first.succeeded, isEmpty);
        expect(first.failed, isEmpty);
        expect(outbox.length, 1);
        expect(outbox.pending.single.attempts, 1);

        final second = await outbox.replay((_) async => false);
        expect(second.failed, hasLength(1));
        expect(outbox.isEmpty, isTrue);
      },
    );

    test('a non-retryable failure drops the write immediately', () async {
      final outbox = Outbox();
      outbox.enqueue(
        PendingWrite.enqueue(
          kind: 'communication.message.send',
          path: '/api/v1/communication/conversations/c-1/messages',
          payload: {'text': 'Hello'},
        ),
      );

      final result = await outbox.replay(
        (_) async => throw const ApiError(
          code: 'identity.forbidden',
          module: 'identity',
          message: 'Not permitted.',
        ),
        isRetryable: (e) => e is! ApiError,
      );

      expect(result.failed, hasLength(1));
      expect(outbox.isEmpty, isTrue);
    });

    test('reconciler replays before refreshing the inbox and chats', () async {
      final outbox = Outbox();
      outbox.enqueue(
        PendingWrite.enqueue(
          kind: 'communication.message.send',
          path: '/api/v1/communication/conversations/c-1/messages',
          payload: {'text': 'Hello'},
        ),
      );
      final order = <String>[];
      final reconciler = Reconciler(outbox: outbox);

      final result = await reconciler.reconcile(
        replayWrite: (write) async {
          order.add('replay');
          return true;
        },
        refreshInbox: () async => order.add('inbox'),
        refreshConversations: () async => order.add('conversations'),
      );

      expect(result.allSucceeded, isTrue);
      expect(order, ['replay', 'inbox', 'conversations']);
    });
  });
}
