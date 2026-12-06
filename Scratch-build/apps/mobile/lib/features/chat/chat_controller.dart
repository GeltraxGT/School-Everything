import 'dart:async';

import 'package:flutter/foundation.dart';

import '../../core/errors/api_error.dart';
import '../../core/models/models.dart';
import '../../core/realtime/chat_socket.dart';
import '../../core/storage/outbox.dart';
import 'conversations_repository.dart';

/// A message shown in the thread that has not been confirmed by
/// the server yet: queued offline, or sent and awaiting the
/// response. It carries the outbox idempotency key so a flush can
/// match the confirmed message and replace the pending row instead
/// of duplicating it.
class PendingChatMessage {
  const PendingChatMessage({
    required this.idempotencyKey,
    required this.body,
    required this.senderUserId,
    required this.enqueuedAt,
    this.replyToMessageId,
    this.failed = false,
  });

  final String idempotencyKey;
  final String body;
  final String senderUserId;
  final DateTime enqueuedAt;
  final String? replyToMessageId;
  final bool failed;
}

/// Thread state for one conversation.
///
/// Flow:
/// - `load()` fetches history over REST (newest first from the
///   server, shown oldest first).
/// - `send()` posts over REST with a fresh idempotency key. A
///   transport failure queues the send in the [Outbox] instead of
///   losing it; [flushOutbox] replays queued sends with their
///   original keys on reconnect.
/// - Socket events are identifiers only: a `message.created`
///   event fetches the message over REST and inserts it once
///   (dedupe by message id and by idempotency key, so the echo of
///   the user's own send never duplicates the row).
/// - `message.edited` / `message.deleted` refetch the single
///   message; `message.read` is informational for the thread.
/// - Typing is ephemeral: a typing user is shown for 5s after
///   their last typing frame, then dropped. Typing is never
///   stored and never replayed.
/// - Opening the thread marks messages read up to the newest
///   message, over REST (`POST .../read`).
class ChatController extends ChangeNotifier {
  ChatController({
    required ConversationsRepository repository,
    required Outbox outbox,
    required String conversationId,
    required String currentUserId,
    ChatSocket? socket,
  })  : _repo = repository,
        _outbox = outbox,
        _conversationId = conversationId,
        _currentUserId = currentUserId,
        _socket = socket;

  final ConversationsRepository _repo;
  final Outbox _outbox;
  final String _conversationId;
  final String _currentUserId;
  final ChatSocket? _socket;

  List<ChatMessage> _messages = [];
  List<ChatMessage> get messages => List.unmodifiable(_messages);

  List<PendingChatMessage> _pending = [];
  List<PendingChatMessage> get pending => List.unmodifiable(_pending);

  /// User ids currently typing, with the time of their last frame.
  final Map<String, DateTime> _typingSince = {};
  List<String> get typingUserIds {
    final now = DateTime.now();
    _typingSince.removeWhere(
      (id, since) => now.difference(since) > const Duration(seconds: 5),
    );
    return _typingSince.keys.toList(growable: false);
  }

  bool _loading = true;
  bool get loading => _loading;

  ApiError? _error;
  ApiError? get error => _error;

  bool _socketLive = false;
  bool get socketLive => _socketLive;

  StreamSubscription<WebSocketEvent>? _eventSub;
  StreamSubscription<SocketErrorFrame>? _errorSub;
  StreamSubscription<ChatSocketState>? _stateSub;

  /// Message ids with a REST fetch in flight, so two identical
  /// `message.created` deliveries cannot both fetch and both
  /// insert.
  final Set<String> _fetchingMessageIds = {};
  Timer? _typingTimer;
  bool _started = false;

  /// Loads history, subscribes to the conversation on the socket
  /// (with `after_message_id` replay when resuming), and marks
  /// the newest message read.
  Future<void> start() async {
    if (_started) return;
    _started = true;
    await load();
    final socket = _socket;
    if (socket != null) {
      _eventSub = socket.events.listen(_onSocketEvent);
      _errorSub = socket.errors.listen(_onSocketError);
      _stateSub = socket.state.listen((state) {
        _socketLive = state == ChatSocketState.connected;
        notifyListeners();
      });
      _socketLive = socket.currentState == ChatSocketState.connected;
      final lastId = _messages.isEmpty ? null : _messages.last.id;
      await socket.subscribe(_conversationId, afterMessageId: lastId);
      _typingTimer = Timer.periodic(
        const Duration(seconds: 5),
        (_) => notifyListeners(),
      );
    }
  }

  Future<void> load() async {
    _loading = true;
    _error = null;
    notifyListeners();
    try {
      final fetched = await _repo.fetchMessages(_conversationId);
      // Server returns newest first; the thread shows oldest first.
      _messages = fetched.reversed.toList(growable: false);
      _loading = false;
      notifyListeners();
      await _markNewestRead();
    } on ApiError catch (e) {
      _loading = false;
      _error = e;
      notifyListeners();
    } on TransportException catch (e) {
      _loading = false;
      _error = ApiError(
        code: 'platform.offline',
        module: 'platform',
        message: e.message,
      );
      notifyListeners();
    }
  }

  Future<void> _markNewestRead() async {
    if (_messages.isEmpty) return;
    try {
      await _repo.markRead(
        conversationId: _conversationId,
        lastReadMessageId: _messages.last.id,
      );
    } on ApiError {
      // Read receipts are best-effort: a failure here must not
      // break the thread. The unread count reconciles on the
      // next list fetch.
    } on TransportException {
      // Offline: the read is lost, not queued. The server is the
      // authority; the count reconciles on reconnect.
    }
  }

  /// Sends [text] over REST. A transport failure queues the send
  /// in the outbox and shows it as pending instead of losing it.
  /// Returns true when the server confirmed the send.
  Future<bool> send(String text, {String? replyToMessageId}) async {
    final trimmed = text.trim();
    if (trimmed.isEmpty) return false;
    try {
      final sent = await _repo.sendMessage(
        conversationId: _conversationId,
        body: trimmed,
        replyToMessageId: replyToMessageId,
      );
      _insert(sent);
      notifyListeners();
      return true;
    } on TransportException {
      final write = _repo.queueMessageSend(
        outbox: _outbox,
        conversationId: _conversationId,
        text: trimmed,
        replyToMessageId: replyToMessageId,
      );
      _pending = [
        ..._pending,
        PendingChatMessage(
          idempotencyKey: write.idempotencyKey,
          body: trimmed,
          senderUserId: _currentUserId,
          enqueuedAt: write.enqueuedAt,
          replyToMessageId: replyToMessageId,
        ),
      ];
      notifyListeners();
      return false;
    } on ApiError {
      rethrow;
    }
  }

  /// Replays queued sends for this conversation with their
  /// original idempotency keys. A replay that returns the original
  /// message replaces the pending row; a retryable failure keeps
  /// it pending; a non-retryable failure marks it failed so the
  /// UI can surface it instead of silently losing the message.
  Future<void> flushOutbox() async {
    final queued = _outbox.pending
        .where((w) => w.kind == 'communication.message.send')
        .toList(growable: false);
    for (final write in queued) {
      try {
        final sent = await _repo.replayQueuedSend(write);
        _outbox.remove(write.id);
        _pending = _pending
            .where((p) => p.idempotencyKey != write.idempotencyKey)
            .toList(growable: false);
        _insert(sent);
      } on TransportException {
        // Still offline: keep it pending, keep the key.
      } on ApiError catch (e) {
        if (e.statusCode != null && e.statusCode! >= 500) {
          // Retryable server error: keep it pending.
          continue;
        }
        _outbox.remove(write.id);
        _pending = _pending.map((p) {
          if (p.idempotencyKey != write.idempotencyKey) return p;
          return PendingChatMessage(
            idempotencyKey: p.idempotencyKey,
            body: p.body,
            senderUserId: p.senderUserId,
            enqueuedAt: p.enqueuedAt,
            replyToMessageId: p.replyToMessageId,
            failed: true,
          );
        }).toList(growable: false);
      }
    }
    notifyListeners();
  }

  /// Retries a failed pending send now, with the same key.
  Future<void> retryPending(PendingChatMessage pendingMessage) async {
    _pending = _pending
        .where((p) => p.idempotencyKey != pendingMessage.idempotencyKey)
        .toList(growable: false);
    notifyListeners();
    await send(pendingMessage.body,
        replyToMessageId: pendingMessage.replyToMessageId);
  }

  /// Sends a typing frame, rate-limited to one per 2s by the
  /// socket. Ephemeral: never stored, never replayed.
  Future<void> sendTyping() async {
    await _socket?.sendTyping(_conversationId);
  }

  Future<void> toggleReaction(ChatMessage message, String emoji) async {
    final mine = message.reactions.any(
      (r) => r.emoji == emoji && r.userId == _currentUserId,
    );
    ChatMessage updated;
    if (mine) {
      await _repo.removeReaction(
        conversationId: _conversationId,
        messageId: message.id,
        emoji: emoji,
      );
      updated = await _repo.fetchMessage(_conversationId, message.id);
    } else {
      updated = await _repo.addReaction(
        conversationId: _conversationId,
        messageId: message.id,
        emoji: emoji,
      );
    }
    _replace(updated);
    notifyListeners();
  }

  Future<void> togglePin(ChatMessage message) async {
    final updated = message.isPinned
        ? await _repo.unpinMessage(
            conversationId: _conversationId,
            messageId: message.id,
          )
        : await _repo.pinMessage(
            conversationId: _conversationId,
            messageId: message.id,
          );
    _replace(updated);
    notifyListeners();
  }

  Future<void> editMessage(ChatMessage message, String body) async {
    final updated = await _repo.editMessage(
      conversationId: _conversationId,
      messageId: message.id,
      body: body,
    );
    _replace(updated);
    notifyListeners();
  }

  Future<void> deleteMessage(ChatMessage message) async {
    await _repo.deleteMessage(
      conversationId: _conversationId,
      messageId: message.id,
    );
    final updated = await _repo.fetchMessage(_conversationId, message.id);
    _replace(updated);
    notifyListeners();
  }

  Future<void> reportMessage(ChatMessage message, String reason) async {
    await _repo.reportMessage(
      conversationId: _conversationId,
      messageId: message.id,
      reason: reason,
    );
  }

  void _onSocketEvent(WebSocketEvent event) {
    if (event.conversationId != null &&
        event.conversationId != _conversationId) {
      return;
    }
    if (event.isTyping) {
      final userId = event.userId;
      if (userId != null && userId != _currentUserId) {
        _typingSince[userId] = DateTime.now();
        notifyListeners();
      }
      return;
    }
    if (event.isMessageCreated) {
      final messageId = event.messageId;
      if (messageId == null) return;
      // Delivery confirmation is the recipient's job: the
      // gateway ignores an ack from the sender, so the sender's
      // own client does not ack the echo of its own send.
      final shouldAck = event.senderUserId != _currentUserId;
      unawaited(_fetchAndInsert(messageId, event.eventId, shouldAck: shouldAck));
      return;
    }
    if (event.isMessageEdited || event.isMessageDeleted) {
      final messageId = event.messageId;
      if (messageId == null) return;
      unawaited(_fetchAndReplace(messageId));
      return;
    }
    if (event.isMessageRead) {
      // Read receipts change the other side's state, not this
      // thread's messages. No refetch needed.
      return;
    }
    if (event.isConversationCreated) {
      // A new conversation belongs to the list page, not this
      // thread. Ignore.
      return;
    }
  }

  void _onSocketError(SocketErrorFrame frame) {
    _error = ApiError(
      code: frame.code,
      module: 'communication',
      message: frame.message.isEmpty
          ? 'Realtime updates reported an error.'
          : frame.message,
    );
    notifyListeners();
  }

  Future<void> _fetchAndInsert(
    String messageId,
    String eventId, {
    bool shouldAck = true,
  }) async {
    if (_messages.any((m) => m.id == messageId)) {
      // Duplicate delivery (replay + live): ignore.
      if (shouldAck) await _socket?.ack(eventId);
      return;
    }
    if (!_fetchingMessageIds.add(messageId)) {
      // The same message is already being fetched (two identical
      // events arriving together): the in-flight fetch inserts it.
      if (shouldAck) await _socket?.ack(eventId);
      return;
    }
    try {
      final message = await _repo.fetchMessage(_conversationId, messageId);
      _insert(message);
      notifyListeners();
      if (shouldAck) await _socket?.ack(eventId);
      await _markNewestRead();
    } on ApiError {
      // The message fetch failed; history reconciles on the next
      // load. Never invent the message from the event: events
      // carry identifiers only.
    } on TransportException {
      // Offline mid-stream: the message reconciles on reconnect.
    } finally {
      _fetchingMessageIds.remove(messageId);
    }
  }

  Future<void> _fetchAndReplace(String messageId) async {
    try {
      final message = await _repo.fetchMessage(_conversationId, messageId);
      _replace(message);
      notifyListeners();
    } on ApiError {
      // Gone (moderated away) or forbidden: leave the row; the
      // next full load reconciles.
    } on TransportException {
      // Reconciles on reconnect.
    }
  }

  /// Inserts a message once, in time order. A send whose
  /// idempotency key matches a pending row replaces that row.
  void _insert(ChatMessage message) {
    if (_messages.any((m) => m.id == message.id)) return;
    if (message.clientIdempotencyKey != null) {
      _pending = _pending
          .where((p) => p.idempotencyKey != message.clientIdempotencyKey)
          .toList(growable: false);
    }
    _messages = [..._messages, message]
      ..sort((a, b) => a.createdAt.compareTo(b.createdAt));
  }

  void _replace(ChatMessage message) {
    _messages = _messages
        .map((m) => m.id == message.id ? message : m)
        .toList(growable: false);
  }

  @override
  void dispose() {
    _typingTimer?.cancel();
    unawaited(_eventSub?.cancel());
    unawaited(_errorSub?.cancel());
    unawaited(_stateSub?.cancel());
    if (_socket != null) {
      unawaited(_socket.unsubscribe(_conversationId));
    }
    super.dispose();
  }
}
