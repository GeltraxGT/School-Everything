import 'package:uuid/uuid.dart';

import '../../core/errors/api_error.dart';
import '../../core/models/models.dart';
import '../../core/network/api_client.dart';
import '../../core/storage/outbox.dart';

/// Conversations and messages, backed by the Phase 3 communication
/// API (openapi v0.3.0-phase3).
///
/// Rules the repository enforces:
/// - REST is the source of truth (ADR-006). WebSocket events carry
///   identifiers only; the caller fetches the message through REST.
/// - Sends are idempotent: every send carries a
///   `client_idempotency_key` (UUID, generated once) both in the
///   body and as the `Idempotency-Key` header. Replaying the same
///   key returns the original message instead of a duplicate.
/// - Offline sends are queued in the [Outbox] with kind
///   `communication.message.send` and the same key, and replayed on
///   reconnect. The queue never holds a write with no endpoint.
/// - 501 `platform.not_implemented` is surfaced as
///   [ConversationsResult.notImplemented] / rethrown for writes,
///   never faked as success (ADR-013).
class ConversationsRepository {
  ConversationsRepository({required ApiClient apiClient}) : _api = apiClient;

  final ApiClient _api;

  Future<ConversationsResult> fetchConversations({
    String? type,
    bool includeArchived = false,
    int page = 1,
    int pageSize = 20,
  }) async {
    try {
      final response = await _api.get(
        '/api/v1/communication/conversations',
        query: {
          'type': ?type,
          if (includeArchived) 'include_archived': 'true',
          'page': '$page',
          'page_size': '$pageSize',
        },
      );
      final body = response.body;
      if (body is! Map<String, dynamic>) {
        return const ConversationsResult(items: []);
      }
      final data = body['data'];
      if (data is! List) return const ConversationsResult(items: []);
      return ConversationsResult(
        items: data
            .whereType<Map<String, dynamic>>()
            .map(ConversationSummary.fromJson)
            .toList(growable: false),
      );
    } on ApiError catch (e) {
      if (e.isNotImplemented) return const ConversationsResult.notImplemented();
      rethrow;
    }
  }

  Future<ConversationSummary> fetchConversation(String conversationId) async {
    final response = await _api.get(
      '/api/v1/communication/conversations/$conversationId',
    );
    final body = response.body;
    if (body is! Map<String, dynamic>) {
      throw const FormatException('Unexpected conversation response');
    }
    return ConversationSummary.fromJson(body);
  }

  Future<ConversationSummary> createConversation({
    required String type,
    required List<String> memberUserIds,
    String? title,
    String? structureId,
    String? audienceType,
  }) async {
    final response = await _api.post(
      '/api/v1/communication/conversations',
      jsonBody: {
        'type': type,
        'member_user_ids': memberUserIds,
        'title': ?title,
        'structure_id': ?structureId,
        'audience_type': ?audienceType,
      },
      idempotencyKey: const Uuid().v4(),
    );
    final body = response.body;
    if (body is! Map<String, dynamic>) {
      throw const FormatException('Unexpected conversation response');
    }
    return ConversationSummary.fromJson(body);
  }

  /// Mute / archive / rename. Mute and archive change only the
  /// requesting user's own view, never the conversation for other
  /// members.
  Future<ConversationSummary> updateConversation(
    String conversationId, {
    bool? isMuted,
    String? muteUntil,
    bool? isArchived,
    String? title,
  }) async {
    final response = await _api.patch(
      '/api/v1/communication/conversations/$conversationId',
      jsonBody: {
        'is_muted': ?isMuted,
        'mute_until': ?muteUntil,
        'is_archived': ?isArchived,
        'title': ?title,
      },
    );
    final body = response.body;
    if (body is! Map<String, dynamic>) {
      throw const FormatException('Unexpected conversation response');
    }
    return ConversationSummary.fromJson(body);
  }

  Future<List<ConversationMember>> fetchMembers(String conversationId) async {
    final response = await _api.get(
      '/api/v1/communication/conversations/$conversationId/members',
    );
    final body = response.body;
    if (body is! Map<String, dynamic>) return const [];
    final data = body['data'];
    if (data is! List) return const [];
    return data
        .whereType<Map<String, dynamic>>()
        .map(ConversationMember.fromJson)
        .toList(growable: false);
  }

  /// Messages newest first unless `before` pages backwards.
  /// Pass `after` for missed-message recovery after a reconnect.
  Future<List<ChatMessage>> fetchMessages(
    String conversationId, {
    String? before,
    String? after,
    int pageSize = 50,
  }) async {
    final response = await _api.get(
      '/api/v1/communication/conversations/$conversationId/messages',
      query: {
        'before': ?before,
        'after': ?after,
        'page': '1',
        'page_size': '$pageSize',
      },
    );
    final body = response.body;
    if (body is! Map<String, dynamic>) return const [];
    final data = body['data'];
    if (data is! List) return const [];
    return data
        .whereType<Map<String, dynamic>>()
        .map(ChatMessage.fromJson)
        .toList(growable: false);
  }

  Future<ChatMessage> fetchMessage(
    String conversationId,
    String messageId,
  ) async {
    final response = await _api.get(
      '/api/v1/communication/conversations/$conversationId/messages/$messageId',
    );
    final body = response.body;
    if (body is! Map<String, dynamic>) {
      throw const FormatException('Unexpected message response');
    }
    return ChatMessage.fromJson(body);
  }

  /// Sends one message. The idempotency key is generated once by
  /// the caller (or here) and reused on every retry of this send,
  /// so a retry after a dropped response cannot create a
  /// duplicate. Returns the persisted message.
  Future<ChatMessage> sendMessage({
    required String conversationId,
    required String body,
    String? replyToMessageId,
    List<String> attachmentIds = const [],
    String? idempotencyKey,
  }) async {
    final key = idempotencyKey ?? const Uuid().v4();
    final response = await _api.post(
      '/api/v1/communication/conversations/$conversationId/messages',
      jsonBody: {
        'body': body,
        'client_idempotency_key': key,
        'reply_to_message_id': ?replyToMessageId,
        if (attachmentIds.isNotEmpty) 'attachment_ids': attachmentIds,
      },
      idempotencyKey: key,
    );
    final responseBody = response.body;
    if (responseBody is! Map<String, dynamic>) {
      throw const FormatException('Unexpected message response');
    }
    return ChatMessage.fromJson(responseBody);
  }

  /// Queues a message send for replay on reconnect. The
  /// [PendingWrite] carries the idempotency key in its payload so
  /// the replay sends exactly the same key; the outbox never
  /// regenerates it. Returns the queued write so the UI can show
  /// the message as pending.
  PendingWrite queueMessageSend({
    required Outbox outbox,
    required String conversationId,
    required String text,
    String? replyToMessageId,
  }) {
    final write = PendingWrite.enqueue(
      kind: 'communication.message.send',
      path: '/api/v1/communication/conversations/$conversationId/messages',
      payload: {
        'body': text,
        'client_idempotency_key': '',
        'reply_to_message_id': ?replyToMessageId,
      },
    );
    // The payload must carry the same key the outbox generated,
    // so a replay is the same send, not a new one.
    final payload = Map<String, dynamic>.of(write.payload)
      ..['client_idempotency_key'] = write.idempotencyKey;
    final keyed = PendingWrite(
      id: write.id,
      kind: write.kind,
      path: write.path,
      payload: Map.unmodifiable(payload),
      idempotencyKey: write.idempotencyKey,
      enqueuedAt: write.enqueuedAt,
    );
    outbox.enqueue(keyed);
    return keyed;
  }

  /// Replays one queued message send through REST, with its
  /// original idempotency key. Returns the persisted message.
  Future<ChatMessage> replayQueuedSend(PendingWrite write) {
    final conversationId = _conversationIdFromPath(write.path);
    return sendMessage(
      conversationId: conversationId,
      body: write.payload['body'] is String
          ? write.payload['body'] as String
          : '',
      replyToMessageId: write.payload['reply_to_message_id'] is String
          ? write.payload['reply_to_message_id'] as String
          : null,
      idempotencyKey: write.idempotencyKey,
    );
  }

  static String _conversationIdFromPath(String path) {
    final segments = path.split('/');
    final index = segments.indexOf('conversations');
    if (index >= 0 && index + 1 < segments.length) {
      return segments[index + 1];
    }
    throw FormatException('Cannot derive conversation id from path: $path');
  }

  Future<ChatMessage> editMessage({
    required String conversationId,
    required String messageId,
    required String body,
  }) async {
    final response = await _api.patch(
      '/api/v1/communication/conversations/$conversationId/messages/$messageId',
      jsonBody: {'body': body},
    );
    final responseBody = response.body;
    if (responseBody is! Map<String, dynamic>) {
      throw const FormatException('Unexpected message response');
    }
    return ChatMessage.fromJson(responseBody);
  }

  Future<void> deleteMessage({
    required String conversationId,
    required String messageId,
  }) async {
    await _api.delete(
      '/api/v1/communication/conversations/$conversationId/messages/$messageId',
    );
  }

  Future<ChatMessage> addReaction({
    required String conversationId,
    required String messageId,
    required String emoji,
  }) async {
    final response = await _api.post(
      '/api/v1/communication/conversations/$conversationId/messages/$messageId/reactions',
      jsonBody: {'emoji': emoji},
    );
    final body = response.body;
    if (body is! Map<String, dynamic>) {
      throw const FormatException('Unexpected message response');
    }
    return ChatMessage.fromJson(body);
  }

  /// Removes the caller's reaction. The emoji travels as the
  /// `emoji` query parameter, per the contract.
  Future<void> removeReaction({
    required String conversationId,
    required String messageId,
    required String emoji,
  }) async {
    await _api.delete(
      '/api/v1/communication/conversations/$conversationId/messages/$messageId/reactions',
      query: {'emoji': emoji},
    );
  }

  Future<ChatMessage> pinMessage({
    required String conversationId,
    required String messageId,
  }) async {
    final response = await _api.post(
      '/api/v1/communication/conversations/$conversationId/messages/$messageId/pin',
    );
    final body = response.body;
    if (body is! Map<String, dynamic>) {
      throw const FormatException('Unexpected message response');
    }
    return ChatMessage.fromJson(body);
  }

  Future<ChatMessage> unpinMessage({
    required String conversationId,
    required String messageId,
  }) async {
    final response = await _api.post(
      '/api/v1/communication/conversations/$conversationId/messages/$messageId/unpin',
    );
    final body = response.body;
    if (body is! Map<String, dynamic>) {
      throw const FormatException('Unexpected message response');
    }
    return ChatMessage.fromJson(body);
  }

  Future<List<ChatMessage>> fetchReplies({
    required String conversationId,
    required String messageId,
  }) async {
    final response = await _api.get(
      '/api/v1/communication/conversations/$conversationId/messages/$messageId/replies',
    );
    final body = response.body;
    if (body is! Map<String, dynamic>) return const [];
    final data = body['data'];
    if (data is! List) return const [];
    return data
        .whereType<Map<String, dynamic>>()
        .map(ChatMessage.fromJson)
        .toList(growable: false);
  }

  Future<void> reportMessage({
    required String conversationId,
    required String messageId,
    required String reason,
  }) async {
    await _api.post(
      '/api/v1/communication/conversations/$conversationId/messages/$messageId/report',
      jsonBody: {'reason': reason},
    );
  }

  /// Marks messages read up to [lastReadMessageId]. Read receipts
  /// flow through this REST path; the gateway has no read frame.
  Future<ConversationReadState> markRead({
    required String conversationId,
    required String lastReadMessageId,
  }) async {
    final response = await _api.post(
      '/api/v1/communication/conversations/$conversationId/read',
      jsonBody: {'last_read_message_id': lastReadMessageId},
    );
    final body = response.body;
    if (body is! Map<String, dynamic>) {
      throw const FormatException('Unexpected read-state response');
    }
    return ConversationReadState.fromJson(body);
  }

  Future<UnreadCounts> fetchUnreadCounts() async {
    final response = await _api.get('/api/v1/communication/unread');
    final body = response.body;
    if (body is! Map<String, dynamic>) {
      return const UnreadCounts(totalUnread: 0, byConversation: {});
    }
    return UnreadCounts.fromJson(body);
  }

  /// Searches message text across conversations the user is a
  /// member of. Search never returns messages from conversations
  /// the caller is not a member of.
  Future<List<ChatMessage>> searchMessages(
    String query, {
    String? conversationId,
  }) async {
    final response = await _api.get(
      '/api/v1/communication/search',
      query: {
        'q': query,
        'conversation_id': ?conversationId,
      },
    );
    final body = response.body;
    if (body is! Map<String, dynamic>) return const [];
    final data = body['data'];
    if (data is! List) return const [];
    return data
        .whereType<Map<String, dynamic>>()
        .map(ChatMessage.fromJson)
        .toList(growable: false);
  }
}

class ConversationsResult {
  const ConversationsResult({required this.items}) : notImplemented = false;
  const ConversationsResult.notImplemented()
      : items = const [],
        notImplemented = true;

  final List<ConversationSummary> items;

  /// True when the backend reports the endpoint as planned but not
  /// implemented. The UI renders that state, not an empty list.
  final bool notImplemented;
}
