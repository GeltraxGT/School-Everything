import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:school_platform/core/network/api_client.dart';
import 'package:school_platform/core/realtime/chat_socket.dart';
import 'package:school_platform/core/storage/outbox.dart';
import 'package:school_platform/features/chat/chat_controller.dart';
import 'package:school_platform/features/chat/conversations_repository.dart';

import 'chat_repository_test.dart' show messageJson, pageOf;
import 'test_client.dart';

/// An HTTP client that always fails at the transport: the
/// offline simulation for send/flush tests.
class OfflineHttpClient extends http.BaseClient {
  @override
  Future<http.StreamedResponse> send(http.BaseRequest request) async {
    throw const SocketException('No route to host');
  }
}

ApiClient offlineApi() {
  final api = ApiClient(
    baseUrl: Uri.parse('http://localhost:8080'),
    httpClient: OfflineHttpClient(),
    maxAttempts: 1,
  );
  api.csrfToken = 'csrf-1';
  return api;
}

WebSocketEvent messageCreatedEvent({
  String eventId = 'evt-1',
  String messageId = 'msg-9',
  String conversationId = 'conv-1',
}) => WebSocketEvent(
  eventId: eventId,
  type: 'communication.message.created',
  tenantId: 'tenant-1',
  occurredAt: DateTime.utc(2026, 12, 6, 9, 0),
  correlationId: 'corr-1',
  data: {
    'conversation_id': conversationId,
    'message_id': messageId,
    'sender_user_id': 'user-2',
  },
  conversationId: conversationId,
);

ChatController controllerWith({
  required ApiClient api,
  required FakeChatSocket socket,
  Outbox? outbox,
}) {
  return ChatController(
    repository: ConversationsRepository(apiClient: api),
    outbox: outbox ?? Outbox(),
    conversationId: 'conv-1',
    currentUserId: 'user-1',
    socket: socket,
  );
}

void main() {
  group('ChatSocket event parsing', () {
    test('WebSocketEvent parses identifiers, never bodies', () {
      final event = WebSocketEvent.fromJson({
        'event_id': 'evt-1',
        'type': 'communication.message.created',
        'tenant_id': 'tenant-1',
        'conversation_id': 'conv-1',
        'occurred_at': '2026-12-06T09:00:00Z',
        'correlation_id': 'corr-1',
        'data': {
          'conversation_id': 'conv-1',
          'message_id': 'msg-9',
          'sender_user_id': 'user-2',
        },
      });
      expect(event.isMessageCreated, isTrue);
      expect(event.messageId, 'msg-9');
      expect(event.data.containsKey('body'), isFalse);
    });

    test('typing events carry the typing user id', () {
      final event = WebSocketEvent.fromJson({
        'event_id': 'evt-2',
        'type': 'presence.typing',
        'tenant_id': 'tenant-1',
        'conversation_id': 'conv-1',
        'occurred_at': '2026-12-06T09:00:00Z',
        'correlation_id': 'corr-1',
        'data': {'user_id': 'user-2'},
      });
      expect(event.isTyping, isTrue);
      expect(event.userId, 'user-2');
    });

    test('error frames name terminal errors', () {
      final terminal = SocketErrorFrame.fromJson({
        'type': 'error',
        'code': 'identity.unauthenticated',
        'message': 'Session revoked.',
      });
      expect(terminal.isTerminal, isTrue);
      final soft = SocketErrorFrame.fromJson({
        'type': 'error',
        'code': 'communication.not_found',
        'message': 'No such conversation.',
      });
      expect(soft.isTerminal, isFalse);
    });
  });

  group('FakeChatSocket reconnect', () {
    test('reconnect resumes from the last delivered event id', () async {
      final socket = FakeChatSocket();
      await socket.connect();
      await socket.subscribe('conv-1');
      socket.simulateEvent(messageCreatedEvent(eventId: 'evt-7'));
      expect(socket.lastEventId, 'evt-7');
      socket.simulateDrop();
      expect(socket.currentState, ChatSocketState.reconnecting);
      await socket.reconnected();
      expect(socket.currentState, ChatSocketState.connected);
      expect(socket.connectResumeIds.last, 'evt-7');
      // Re-subscription happens on reconnect so delivery resumes.
      expect(
        socket.sentFrames.any(
          (f) => f['type'] == 'subscribe' && f['conversation_id'] == 'conv-1',
        ),
        isTrue,
      );
    });

    test('subscribe carries after_message_id for replay', () async {
      final socket = FakeChatSocket();
      await socket.connect();
      await socket.subscribe('conv-1', afterMessageId: 'msg-5');
      expect(socket.sentFrames.first['after_message_id'], 'msg-5');
    });
  });

  group('ChatController', () {
    test('load shows oldest first and marks the newest read', () async {
      final fake = FakeHttpClient([
        jsonResponse(
          pageOf([messageJson(id: 'msg-2'), messageJson(id: 'msg-1')]),
          200,
        ),
        jsonResponse({
          'conversation_id': 'conv-1',
          'user_id': 'user-1',
          'last_read_message_id': 'msg-2',
          'last_read_at': '2026-12-06T09:05:00Z',
          'unread_count': 0,
        }, 200),
      ]);
      final api = ApiClient(
        baseUrl: Uri.parse('http://localhost:8080'),
        httpClient: fake,
        maxAttempts: 1,
      );
      final socket = FakeChatSocket();
      await socket.connect();
      final controller = controllerWith(api: api, socket: socket);
      await controller.start();
      expect(controller.loading, isFalse);
      expect(controller.messages.map((m) => m.id), ['msg-1', 'msg-2']);
      // markRead was called with the newest message id.
      expect(fake.requests.length, 2);
      expect(fake.requests[1].url.path.endsWith('/read'), isTrue);
      controller.dispose();
    });

    test('send online appends the confirmed message', () async {
      final fake = FakeHttpClient([
        jsonResponse(pageOf([]), 200),
        jsonResponse(messageJson(id: 'msg-1', body: 'Hi there'), 201),
      ]);
      final api = ApiClient(
        baseUrl: Uri.parse('http://localhost:8080'),
        httpClient: fake,
        maxAttempts: 1,
      );
      api.csrfToken = 'csrf-1';
      final socket = FakeChatSocket();
      await socket.connect();
      final controller = controllerWith(api: api, socket: socket);
      await controller.start();
      final ok = await controller.send('Hi there');
      expect(ok, isTrue);
      expect(controller.messages.map((m) => m.id), ['msg-1']);
      expect(controller.pending, isEmpty);
      controller.dispose();
    });

    test('send offline queues one pending row with a stable key', () async {
      // The load and the send both run over the offline client.
      final offline = offlineApi();
      final socket = FakeChatSocket();
      await socket.connect();
      final outbox = Outbox();
      final controller = ChatController(
        repository: ConversationsRepository(apiClient: offline),
        outbox: outbox,
        conversationId: 'conv-1',
        currentUserId: 'user-1',
        socket: socket,
      );
      // Load over the offline client: history fails offline, but
      // the controller must stay usable for queueing.
      await controller.start();
      expect(controller.error, isNotNull);
      final ok = await controller.send('Queued while offline');
      expect(ok, isFalse);
      expect(controller.pending, hasLength(1));
      expect(controller.pending.first.body, 'Queued while offline');
      expect(outbox.length, 1);
      expect(
        outbox.pending.first.idempotencyKey,
        controller.pending.first.idempotencyKey,
      );
      controller.dispose();
    });

    test(
      'flushOutbox replays with the original key and clears pending',
      () async {
        final outbox = Outbox();
        final online = FakeHttpClient([
          jsonResponse(pageOf([]), 200),
          jsonResponse(messageJson(id: 'msg-7', body: 'Queued hello'), 201),
        ]);
        final onlineApi = ApiClient(
          baseUrl: Uri.parse('http://localhost:8080'),
          httpClient: online,
          maxAttempts: 1,
        );
        onlineApi.csrfToken = 'csrf-1';
        final repo = ConversationsRepository(apiClient: onlineApi);
        final write = repo.queueMessageSend(
          outbox: outbox,
          conversationId: 'conv-1',
          text: 'Queued hello',
        );
        final socket = FakeChatSocket();
        await socket.connect();
        final controller = ChatController(
          repository: repo,
          outbox: outbox,
          conversationId: 'conv-1',
          currentUserId: 'user-1',
          socket: socket,
        );
        // Mirror the pending row the UI would show.
        await controller.start();
        await controller.flushOutbox();
        expect(outbox.isEmpty, isTrue);
        expect(controller.messages.map((m) => m.id), ['msg-7']);
        expect(
          online.requests
              .firstWhere((r) => r.method == 'POST')
              .headers['Idempotency-Key'],
          write.idempotencyKey,
        );
        controller.dispose();
      },
    );

    test(
      'a socket message.created fetches the message once, deduped',
      () async {
        final fake = FakeHttpClient([
          jsonResponse(pageOf([messageJson(id: 'msg-1')]), 200),
          jsonResponse({
            'conversation_id': 'conv-1',
            'user_id': 'user-1',
            'last_read_message_id': 'msg-1',
            'last_read_at': '2026-12-06T09:05:00Z',
            'unread_count': 0,
          }, 200),
          jsonResponse(messageJson(id: 'msg-9', body: 'Live hello'), 200),
          jsonResponse({
            'conversation_id': 'conv-1',
            'user_id': 'user-1',
            'last_read_message_id': 'msg-9',
            'last_read_at': '2026-12-06T09:05:00Z',
            'unread_count': 0,
          }, 200),
        ]);
        final api = ApiClient(
          baseUrl: Uri.parse('http://localhost:8080'),
          httpClient: fake,
          maxAttempts: 1,
        );
        final socket = FakeChatSocket();
        await socket.connect();
        final controller = controllerWith(api: api, socket: socket);
        await controller.start();
        socket.simulateEvent(messageCreatedEvent());
        socket.simulateEvent(
          messageCreatedEvent(eventId: 'evt-2', messageId: 'msg-9'),
        );
        await Future<void>.delayed(const Duration(milliseconds: 100));
        expect(controller.messages.map((m) => m.id), ['msg-1', 'msg-9']);
        // Only one fetch for the same message id: the duplicate
        // delivery was ignored.
        expect(
          fake.requests
              .where((r) => r.url.path.endsWith('/messages/msg-9'))
              .length,
          1,
        );
        // The controller acked the delivered event.
        expect(
          socket.sentFrames.any(
            (f) => f['type'] == 'ack' && f['event_id'] == 'evt-1',
          ),
          isTrue,
        );
        controller.dispose();
      },
    );

    test('typing events show the typing user, never the sender', () async {
      final fake = FakeHttpClient([jsonResponse(pageOf([]), 200)]);
      final api = ApiClient(
        baseUrl: Uri.parse('http://localhost:8080'),
        httpClient: fake,
        maxAttempts: 1,
      );
      final socket = FakeChatSocket();
      await socket.connect();
      final controller = controllerWith(api: api, socket: socket);
      await controller.start();
      socket.simulateEvent(
        WebSocketEvent(
          eventId: 'evt-3',
          type: 'presence.typing',
          tenantId: 'tenant-1',
          occurredAt: DateTime.utc(2026, 12, 6, 9, 0),
          correlationId: 'corr-1',
          data: {'user_id': 'user-2'},
          conversationId: 'conv-1',
        ),
      );
      await Future<void>.delayed(const Duration(milliseconds: 50));
      expect(controller.typingUserIds, ['user-2']);
      socket.simulateEvent(
        WebSocketEvent(
          eventId: 'evt-4',
          type: 'presence.typing',
          tenantId: 'tenant-1',
          occurredAt: DateTime.utc(2026, 12, 6, 9, 0),
          correlationId: 'corr-1',
          data: {'user_id': 'user-1'},
          conversationId: 'conv-1',
        ),
      );
      await Future<void>.delayed(const Duration(milliseconds: 50));
      expect(controller.typingUserIds, ['user-2']);
      controller.dispose();
    });
  });
}
