import '../../core/errors/api_error.dart';
import '../../core/models/models.dart';
import '../../core/network/api_client.dart';
import '../../core/storage/outbox.dart';

/// Conversations, backed by GET /api/v1/communication/conversations.
///
/// Contract status: the endpoint is a planned-only stub in openapi
/// v0.2.0-phase2 and returns 501 `platform.not_implemented`
/// (ADR-013). This repository surfaces that state as
/// [ConversationsResult.notImplemented] instead of fabricating
/// conversations.
///
/// The send path is NOT implemented here on purpose. No send
/// endpoint, WebSocket event schema, or message schema exists in
/// the contract yet, and ADR-013 forbids a placeholder success.
/// The outbox is wired for the future send: when the contract
/// lands, the chat unit enqueues a [PendingWrite] with kind
/// `communication.message.send` and the idempotency key the outbox
/// generated, and replays it on reconnect. Until then, sending is
/// absent from the UI rather than faked.
class ConversationsRepository {
  ConversationsRepository({required ApiClient apiClient}) : _api = apiClient;

  final ApiClient _api;

  Future<ConversationsResult> fetchConversations({
    int page = 1,
    int pageSize = 20,
  }) async {
    try {
      final response = await _api.get(
        '/api/v1/communication/conversations',
        query: {'page': '$page', 'page_size': '$pageSize'},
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

  /// Queues a message send for replay on reconnect. Throws
  /// [UnsupportedError] until the send contract exists: the queue
  /// must never hold a write with no endpoint to replay it to.
  void queueMessageSend({
    required Outbox outbox,
    required String conversationId,
    required String text,
  }) {
    throw UnsupportedError(
      'Message send is not contracted yet (openapi v0.2.0-phase2 has '
      'no send endpoint). Queuing a send with no replay target would '
      'lose the message. Conversation: $conversationId, '
      'text length: ${text.length}.',
    );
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
