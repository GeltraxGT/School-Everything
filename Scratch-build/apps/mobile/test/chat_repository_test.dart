import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:school_platform/core/models/models.dart';
import 'package:school_platform/core/network/api_client.dart';
import 'package:school_platform/core/storage/outbox.dart';
import 'package:school_platform/features/chat/conversations_repository.dart';

import 'test_client.dart';

Map<String, dynamic> conversationJson({
  String id = 'conv-1',
  String type = 'direct',
  String? title,
  bool isMuted = false,
  bool isArchived = false,
}) =>
    {
      'id': id,
      'type': type,
      'title': title,
      'audience_type': null,
      'structure_id': null,
      'created_by_user_id': 'user-2',
      'created_at': '2026-12-06T08:00:00Z',
      'last_message_at': '2026-12-06T09:00:00Z',
      'last_message_preview': 'See you in class',
      'member_count': 2,
      'is_muted': isMuted,
      'mute_until': null,
      'is_archived': isArchived,
    };

Map<String, dynamic> messageJson({
  String id = 'msg-1',
  String conversationId = 'conv-1',
  String body = 'Hello',
  String sender = 'user-2',
  String? replyTo,
  bool isPinned = false,
  List<Map<String, dynamic>> reactions = const [],
}) =>
    {
      'id': id,
      'conversation_id': conversationId,
      'sender_user_id': sender,
      'body': body,
      'status': 'delivered',
      'reply_to_message_id': replyTo,
      'client_idempotency_key': 'key-1',
      'attachment_ids': [],
      'reactions': reactions,
      'is_edited': false,
      'edited_at': null,
      'is_deleted': false,
      'deleted_at': null,
      'is_pinned': isPinned,
      'created_at': '2026-12-06T09:00:00Z',
    };

Map<String, dynamic> pageOf(List<Map<String, dynamic>> data) => {
      'data': data,
      'pagination': {
        'page': 1,
        'page_size': 20,
        'total_items': data.length,
        'total_pages': 1,
      },
    };

ApiClient clientWith(List<http.Response> responses, {int maxAttempts = 1}) {
  final client = ApiClient(
    baseUrl: Uri.parse('http://localhost:8080'),
    httpClient: FakeHttpClient(responses),
    maxAttempts: maxAttempts,
  );
  client.csrfToken = 'csrf-1';
  return client;
}

void main() {
  group('ConversationsRepository.fetchConversations', () {
    test('parses the contract conversation shape', () async {
      final fake = FakeHttpClient([
        jsonResponse(pageOf([conversationJson()]), 200),
      ]);
      final api = ApiClient(
        baseUrl: Uri.parse('http://localhost:8080'),
        httpClient: fake,
        maxAttempts: 1,
      );
      final repo = ConversationsRepository(apiClient: api);
      final result = await repo.fetchConversations();
      expect(result.notImplemented, isFalse);
      expect(result.items, hasLength(1));
      final item = result.items.first;
      expect(item.id, 'conv-1');
      expect(item.type, 'direct');
      expect(item.memberCount, 2);
      expect(item.lastMessagePreview, 'See you in class');
      expect(item.isMuted, isFalse);
      expect(item.displayTitle(), 'Direct message');
      expect(
        fake.requests.first.url.queryParameters['page'],
        '1',
      );
    });

    test('type filter and archived flag reach the query string', () async {
      final fake = FakeHttpClient([jsonResponse(pageOf([]), 200)]);
      final api = ApiClient(
        baseUrl: Uri.parse('http://localhost:8080'),
        httpClient: fake,
        maxAttempts: 1,
      );
      await ConversationsRepository(apiClient: api).fetchConversations(
        type: 'announcement',
        includeArchived: true,
      );
      final query = fake.requests.first.url.queryParameters;
      expect(query['type'], 'announcement');
      expect(query['include_archived'], 'true');
    });

    test('501 surfaces as notImplemented, never as an empty list', () async {
      final api = clientWith([
        jsonResponse(
          errorBody('platform.not_implemented', 'Not implemented yet'),
          501,
        ),
      ]);
      final result =
          await ConversationsRepository(apiClient: api).fetchConversations();
      expect(result.notImplemented, isTrue);
      expect(result.items, isEmpty);
    });
  });

  group('ConversationsRepository.sendMessage', () {
    test('sends the idempotency key in the body and the header', () async {
      final fake = FakeHttpClient([jsonResponse(messageJson(), 201)]);
      final api = ApiClient(
        baseUrl: Uri.parse('http://localhost:8080'),
        httpClient: fake,
        maxAttempts: 1,
      );
      api.csrfToken = 'csrf-1';
      final repo = ConversationsRepository(apiClient: api);
      final sent = await repo.sendMessage(
        conversationId: 'conv-1',
        body: 'Hello',
        idempotencyKey: 'key-abc',
      );
      expect(sent.id, 'msg-1');
      final request = fake.requests.first;
      expect(request.headers['Idempotency-Key'], 'key-abc');
      expect(request.headers['X-CSRF-Token'], 'csrf-1');
      final sentBody = jsonDecode(fake.requestBodies.first!)
          as Map<String, dynamic>;
      expect(sentBody['body'], 'Hello');
      expect(sentBody['client_idempotency_key'], 'key-abc');
    });

    test('a reply carries reply_to_message_id', () async {
      final fake = FakeHttpClient([
        jsonResponse(messageJson(replyTo: 'msg-0'), 201),
      ]);
      final api = ApiClient(
        baseUrl: Uri.parse('http://localhost:8080'),
        httpClient: fake,
        maxAttempts: 1,
      );
      await ConversationsRepository(apiClient: api).sendMessage(
        conversationId: 'conv-1',
        body: 'Agreed',
        replyToMessageId: 'msg-0',
      );
      final sentBody = jsonDecode(fake.requestBodies.first!)
          as Map<String, dynamic>;
      expect(sentBody['reply_to_message_id'], 'msg-0');
    });

    test('queueMessageSend keeps one stable key for the replay', () {
      final outbox = Outbox();
      final api = clientWith([]);
      final repo = ConversationsRepository(apiClient: api);
      final write = repo.queueMessageSend(
        outbox: outbox,
        conversationId: 'conv-1',
        text: 'Queued hello',
      );
      expect(outbox.length, 1);
      expect(write.kind, 'communication.message.send');
      expect(write.path, '/api/v1/communication/conversations/conv-1/messages');
      // The payload carries the same key the outbox generated:
      // a replay is the same send, not a new one.
      expect(
        write.payload['client_idempotency_key'],
        write.idempotencyKey,
      );
      expect(write.payload['body'], 'Queued hello');
    });

    test('replayQueuedSend reuses the original key', () async {
      final fake = FakeHttpClient([jsonResponse(messageJson(), 201)]);
      final api = ApiClient(
        baseUrl: Uri.parse('http://localhost:8080'),
        httpClient: fake,
        maxAttempts: 1,
      );
      final repo = ConversationsRepository(apiClient: api);
      final outbox = Outbox();
      final write = repo.queueMessageSend(
        outbox: outbox,
        conversationId: 'conv-1',
        text: 'Queued hello',
      );
      final sent = await repo.replayQueuedSend(write);
      expect(sent.id, 'msg-1');
      expect(fake.requests.first.headers['Idempotency-Key'],
          write.idempotencyKey);
    });
  });

  group('ConversationsRepository reads and actions', () {
    test('fetchMessages returns newest first as the server sends them',
        () async {
      final api = clientWith([
        jsonResponse(
          pageOf([messageJson(id: 'msg-2'), messageJson(id: 'msg-1')]),
          200,
        ),
      ]);
      final messages = await ConversationsRepository(apiClient: api)
          .fetchMessages('conv-1');
      expect(messages.map((m) => m.id), ['msg-2', 'msg-1']);
    });

    test('fetchUnreadCounts parses per-conversation counts', () async {
      final api = clientWith([
        jsonResponse({
          'data': [
            {'conversation_id': 'conv-1', 'unread_count': 3},
            {'conversation_id': 'conv-2', 'unread_count': 0},
          ],
          'total_unread': 3,
        }, 200),
      ]);
      final counts = await ConversationsRepository(apiClient: api)
          .fetchUnreadCounts();
      expect(counts.totalUnread, 3);
      expect(counts.forConversation('conv-1'), 3);
      expect(counts.forConversation('conv-9'), 0);
    });

    test('searchMessages passes q and the conversation filter', () async {
      final fake = FakeHttpClient([
        jsonResponse(pageOf([messageJson()]), 200),
      ]);
      final api = ApiClient(
        baseUrl: Uri.parse('http://localhost:8080'),
        httpClient: fake,
        maxAttempts: 1,
      );
      final results = await ConversationsRepository(apiClient: api)
          .searchMessages('homework', conversationId: 'conv-1');
      expect(results, hasLength(1));
      final query = fake.requests.first.url.queryParameters;
      expect(query['q'], 'homework');
      expect(query['conversation_id'], 'conv-1');
    });

    test('mute and archive PATCH only the caller view', () async {
      final fake = FakeHttpClient([
        jsonResponse(conversationJson(isMuted: true), 200),
        jsonResponse(conversationJson(isArchived: true), 200),
      ]);
      final api = ApiClient(
        baseUrl: Uri.parse('http://localhost:8080'),
        httpClient: fake,
        maxAttempts: 1,
      );
      final repo = ConversationsRepository(apiClient: api);
      final muted = await repo.updateConversation('conv-1', isMuted: true);
      expect(muted.isMuted, isTrue);
      expect(
        jsonDecode(fake.requestBodies[0]!) as Map<String, dynamic>,
        {'is_muted': true},
      );
      final archived =
          await repo.updateConversation('conv-1', isArchived: true);
      expect(archived.isArchived, isTrue);
    });

    test('markRead posts the last read message id', () async {
      final fake = FakeHttpClient([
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
      final state = await ConversationsRepository(apiClient: api).markRead(
        conversationId: 'conv-1',
        lastReadMessageId: 'msg-2',
      );
      expect(state.unreadCount, 0);
      expect(state.lastReadMessageId, 'msg-2');
      final sentBody = jsonDecode(fake.requestBodies.first!)
          as Map<String, dynamic>;
      expect(sentBody['last_read_message_id'], 'msg-2');
    });

    test('removeReaction passes the emoji as a query parameter', () async {
      final fake = FakeHttpClient([
        jsonResponse({
          'emoji': '👍',
          'user_id': 'user-1',
          'created_at': '2026-12-06T09:00:00Z',
        }, 200),
      ]);
      final api = ApiClient(
        baseUrl: Uri.parse('http://localhost:8080'),
        httpClient: fake,
        maxAttempts: 1,
      );
      await ConversationsRepository(apiClient: api).removeReaction(
        conversationId: 'conv-1',
        messageId: 'msg-1',
        emoji: '👍',
      );
      expect(
        fake.requests.first.url.queryParameters['emoji'],
        '👍',
      );
    });

    test('pin returns the pinned message', () async {
      final api = clientWith([
        jsonResponse(messageJson(isPinned: true), 200),
      ]);
      final pinned = await ConversationsRepository(apiClient: api).pinMessage(
        conversationId: 'conv-1',
        messageId: 'msg-1',
      );
      expect(pinned.isPinned, isTrue);
    });

    test('deleted messages parse as tombstones', () {
      final deleted = ChatMessage.fromJson({
        ...messageJson(),
        'body': '',
        'is_deleted': true,
        'deleted_at': '2026-12-06T09:10:00Z',
      });
      expect(deleted.isDeleted, isTrue);
      expect(deleted.displayBody, 'This message was deleted.');
    });
  });
}
