import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:uuid/uuid.dart';

import '../network/api_client.dart';

/// One frame the server sends over the realtime gateway
/// (openapi `WebSocketEvent`). Delivery only: the payload carries
/// identifiers, never message bodies or secrets. Consumers fetch
/// authorized details through REST (ADR-006).
class WebSocketEvent {
  const WebSocketEvent({
    required this.eventId,
    required this.type,
    required this.tenantId,
    required this.occurredAt,
    required this.correlationId,
    required this.data,
    this.conversationId,
  });

  factory WebSocketEvent.fromJson(Map<String, dynamic> json) {
    final data = json['data'];
    return WebSocketEvent(
      eventId: json['event_id'] is String ? json['event_id'] as String : '',
      type: json['type'] is String ? json['type'] as String : '',
      tenantId: json['tenant_id'] is String ? json['tenant_id'] as String : '',
      occurredAt: json['occurred_at'] is String
          ? DateTime.tryParse(json['occurred_at'] as String) ??
                DateTime.fromMillisecondsSinceEpoch(0)
          : DateTime.fromMillisecondsSinceEpoch(0),
      correlationId: json['correlation_id'] is String
          ? json['correlation_id'] as String
          : '',
      data: data is Map<String, dynamic> ? data : const {},
      conversationId: json['conversation_id'] is String
          ? json['conversation_id'] as String
          : null,
    );
  }

  final String eventId;
  final String type;
  final String tenantId;
  final DateTime occurredAt;
  final String correlationId;
  final Map<String, dynamic> data;
  final String? conversationId;

  bool get isMessageCreated => type == 'communication.message.created';
  bool get isMessageEdited => type == 'communication.message.edited';
  bool get isMessageDeleted => type == 'communication.message.deleted';
  bool get isMessageRead => type == 'communication.message.read';
  bool get isConversationCreated =>
      type == 'communication.conversation.created';
  bool get isNotificationCreated =>
      type == 'notifications.notification.created';
  bool get isTyping => type == 'presence.typing';
  bool get isPresence =>
      type == 'presence.online' || type == 'presence.offline';

  /// Message id carried by message events, when present.
  String? get messageId {
    final value = data['message_id'];
    return value is String ? value : null;
  }

  /// Notification id carried by notification events, when present.
  String? get notificationId {
    final value = data['notification_id'];
    return value is String ? value : null;
  }

  /// User id carried by typing/presence events, when present.
  String? get userId {
    final value = data['user_id'];
    return value is String ? value : null;
  }

  /// Sender of a message event (`sender_user_id` in the payload),
  /// when present. Delivery confirmation is the recipient's job:
  /// the gateway ignores an ack from the sender.
  String? get senderUserId {
    final value = data['sender_user_id'] ?? data['user_id'];
    return value is String ? value : null;
  }
}

/// An error frame from the gateway. The contract has no
/// `WebSocketEvent` error type, so the server sends
/// `{"type":"error","code","message","conversation_id?"}` instead
/// (gateway extension, pending a contract revision). The
/// connection stays open unless the error is terminal (revoked
/// session, frame flood).
class SocketErrorFrame {
  const SocketErrorFrame({
    required this.code,
    required this.message,
    this.conversationId,
  });

  factory SocketErrorFrame.fromJson(Map<String, dynamic> json) {
    return SocketErrorFrame(
      code: json['code'] is String
          ? json['code'] as String
          : 'platform.unknown',
      message: json['message'] is String ? json['message'] as String : '',
      conversationId: json['conversation_id'] is String
          ? json['conversation_id'] as String
          : null,
    );
  }

  final String code;
  final String message;
  final String? conversationId;

  bool get isTerminal =>
      code == 'identity.unauthenticated' ||
      code == 'identity.refresh_revoked' ||
      code == 'identity.forbidden';
}

/// Connection state of the realtime gateway.
enum ChatSocketState { disconnected, connecting, connected, reconnecting }

/// Realtime gateway client (`GET /api/v1/ws`, gateway README).
///
/// Contract frames: `subscribe` / `unsubscribe` / `typing` /
/// `ack` (openapi `WebSocketClientMessage`), plus the gateway
/// extensions `send` and `error` frames and `after_message_id`
/// replay on subscribe. Sends go through REST in this app
/// (persist-then-deliver, ADR-006); the socket is for live
/// delivery, typing, presence, and reconnect recovery.
///
/// Reconnect recovery: the client remembers the last delivered
/// `event_id` and reconnects with `?last_event_id=` so the server
/// replays missed outbox events (capped at 100, membership
/// filtered); the caller then reconciles history over REST. A
/// `subscribe` may also carry `after_message_id` for
/// per-conversation message replay from the database.
///
/// Typing is ephemeral and rate-limited: at most one frame per 2s
/// per conversation (the server drops faster frames silently).
/// Typing is never stored and never replayed.
abstract class ChatSocket {
  Stream<WebSocketEvent> get events;
  Stream<SocketErrorFrame> get errors;
  Stream<ChatSocketState> get state;
  ChatSocketState get currentState;

  /// Last delivered event id, for `?last_event_id=` resume. Null
  /// on a fresh connection.
  String? get lastEventId;

  Future<void> connect({String? lastEventId});
  Future<void> disconnect();
  Future<void> subscribe(String conversationId, {String? afterMessageId});
  Future<void> unsubscribe(String conversationId);
  Future<void> sendTyping(String conversationId);
  Future<void> ack(String eventId);
  void dispose();
}

/// Production socket over `dart:io` WebSocket. Authenticates with
/// the session cookie, same as REST. Reconnects with backoff after
/// an unexpected close, resuming from [lastEventId] and
/// re-subscribing to every conversation that was subscribed.
class RealChatSocket implements ChatSocket {
  RealChatSocket({
    required ApiClient apiClient,
    WebSocketConnector connector = WebSocket.connect,
    this.maxReconnectDelay = const Duration(seconds: 30),
  }) : _api = apiClient,
       _connector = connector;

  final ApiClient _api;
  final WebSocketConnector _connector;
  final Duration maxReconnectDelay;

  final _eventsController = StreamController<WebSocketEvent>.broadcast();
  final _errorsController = StreamController<SocketErrorFrame>.broadcast();
  final _stateController = StreamController<ChatSocketState>.broadcast();

  WebSocket? _socket;
  StreamSubscription<dynamic>? _subscription;
  ChatSocketState _state = ChatSocketState.disconnected;
  String? _lastEventId;
  final Set<String> _subscriptions = {};
  final Map<String, DateTime> _lastTypingAt = {};
  Timer? _reconnectTimer;
  int _reconnectAttempt = 0;
  bool _disposed = false;
  bool _intentionalClose = false;

  @override
  Stream<WebSocketEvent> get events => _eventsController.stream;

  @override
  Stream<SocketErrorFrame> get errors => _errorsController.stream;

  @override
  Stream<ChatSocketState> get state => _stateController.stream;

  @override
  ChatSocketState get currentState => _state;

  @override
  String? get lastEventId => _lastEventId;

  Set<String> get subscriptionsForTest => Set.unmodifiable(_subscriptions);

  void _setState(ChatSocketState next) {
    _state = next;
    if (!_stateController.isClosed) _stateController.add(next);
  }

  @override
  Future<void> connect({String? lastEventId}) async {
    if (_disposed) return;
    if (_state == ChatSocketState.connected ||
        _state == ChatSocketState.connecting) {
      return;
    }
    _intentionalClose = false;
    if (lastEventId != null) _lastEventId = lastEventId;
    await _connectOnce();
  }

  Future<void> _connectOnce() async {
    _setState(
      _reconnectAttempt == 0
          ? ChatSocketState.connecting
          : ChatSocketState.reconnecting,
    );
    final query = <String, String>{'last_event_id': ?_lastEventId};
    final uri = _api.wsUri('/api/v1/ws', query.isEmpty ? null : query);
    try {
      final socket = await _connector(
        uri.toString(),
        headers: {
          'X-Correlation-ID': const Uuid().v4(),
          if (_api.cookieHeader != null) 'Cookie': _api.cookieHeader!,
        },
      );
      if (_disposed || _intentionalClose) {
        await socket.close();
        return;
      }
      _socket = socket;
      _reconnectAttempt = 0;
      _setState(ChatSocketState.connected);
      // Re-subscribe after a reconnect so delivery resumes for
      // every conversation the caller was watching.
      for (final conversationId in _subscriptions.toList()) {
        await _sendFrame({
          'type': 'subscribe',
          'conversation_id': conversationId,
        });
      }
      _subscription = socket.listen(
        _onRawMessage,
        onError: (_) => _scheduleReconnect(),
        onDone: () {
          if (!_intentionalClose) _scheduleReconnect();
        },
      );
    } on Exception {
      _scheduleReconnect();
    }
  }

  void _onRawMessage(dynamic raw) {
    if (raw is! String) return;
    Object? decoded;
    try {
      decoded = jsonDecode(raw);
    } on FormatException {
      return;
    }
    if (decoded is! Map<String, dynamic>) return;
    if (decoded['type'] == 'error') {
      final frame = SocketErrorFrame.fromJson(decoded);
      if (!_errorsController.isClosed) _errorsController.add(frame);
      if (frame.isTerminal) {
        // Revoked session: reconnecting would fail the same way.
        // Stop and let the auth layer re-authenticate.
        _intentionalClose = true;
        unawaited(_socket?.close());
      }
      return;
    }
    final event = WebSocketEvent.fromJson(decoded);
    if (event.eventId.isEmpty) return;
    _lastEventId = event.eventId;
    if (!_eventsController.isClosed) _eventsController.add(event);
  }

  void _scheduleReconnect() {
    if (_disposed || _intentionalClose) {
      _setState(ChatSocketState.disconnected);
      return;
    }
    _socket = null;
    _setState(ChatSocketState.reconnecting);
    _reconnectAttempt++;
    var seconds = 1 << (_reconnectAttempt - 1);
    if (seconds > maxReconnectDelay.inSeconds) {
      seconds = maxReconnectDelay.inSeconds;
    }
    _reconnectTimer?.cancel();
    _reconnectTimer = Timer(Duration(seconds: seconds), () {
      if (!_disposed && !_intentionalClose) _connectOnce();
    });
  }

  Future<void> _sendFrame(Map<String, dynamic> frame) async {
    final socket = _socket;
    if (socket == null || _state != ChatSocketState.connected) return;
    socket.add(jsonEncode(frame));
  }

  @override
  Future<void> subscribe(
    String conversationId, {
    String? afterMessageId,
  }) async {
    _subscriptions.add(conversationId);
    await _sendFrame({
      'type': 'subscribe',
      'conversation_id': conversationId,
      'after_message_id': ?afterMessageId,
    });
  }

  @override
  Future<void> unsubscribe(String conversationId) async {
    _subscriptions.remove(conversationId);
    await _sendFrame({
      'type': 'unsubscribe',
      'conversation_id': conversationId,
    });
  }

  @override
  Future<void> sendTyping(String conversationId) async {
    final now = DateTime.now();
    final last = _lastTypingAt[conversationId];
    if (last != null && now.difference(last) < const Duration(seconds: 2)) {
      return;
    }
    _lastTypingAt[conversationId] = now;
    await _sendFrame({'type': 'typing', 'conversation_id': conversationId});
  }

  @override
  Future<void> ack(String eventId) async {
    await _sendFrame({'type': 'ack', 'event_id': eventId});
  }

  @override
  Future<void> disconnect() async {
    _intentionalClose = true;
    _reconnectTimer?.cancel();
    await _subscription?.cancel();
    _subscription = null;
    await _socket?.close();
    _socket = null;
    _setState(ChatSocketState.disconnected);
  }

  @override
  void dispose() {
    _disposed = true;
    _intentionalClose = true;
    _reconnectTimer?.cancel();
    unawaited(_subscription?.cancel());
    unawaited(_socket?.close());
    unawaited(_eventsController.close());
    unawaited(_errorsController.close());
    unawaited(_stateController.close());
  }
}

/// Signature of `WebSocket.connect`, injectable so tests can drive
/// [RealChatSocket] against a fake transport.
typedef WebSocketConnector =
    Future<WebSocket> Function(
      String url, {
      Map<String, dynamic>? headers,
      Iterable<String>? protocols,
    });

/// Fake socket for tests and previews. Records every frame the code
/// under test sends; tests drive inbound events with
/// [simulateEvent] and connection drops with [simulateDrop].
/// [simulateDrop] triggers the same reconnect path the real socket
/// takes: the test then calls [reconnected] to complete it, which
/// replays the resume query the real socket would send.
class FakeChatSocket implements ChatSocket {
  final _eventsController = StreamController<WebSocketEvent>.broadcast();
  final _errorsController = StreamController<SocketErrorFrame>.broadcast();
  final _stateController = StreamController<ChatSocketState>.broadcast();

  /// Frames sent by the code under test, in order.
  final List<Map<String, dynamic>> sentFrames = [];

  /// `last_event_id` values the socket connected (or reconnected)
  /// with, in order. Empty string means a fresh connection.
  final List<String?> connectResumeIds = [];

  final Set<String> subscriptions = {};
  ChatSocketState _state = ChatSocketState.disconnected;
  String? _lastEventId;
  bool _dropSimulated = false;

  @override
  Stream<WebSocketEvent> get events => _eventsController.stream;

  @override
  Stream<SocketErrorFrame> get errors => _errorsController.stream;

  @override
  Stream<ChatSocketState> get state => _stateController.stream;

  @override
  ChatSocketState get currentState => _state;

  @override
  String? get lastEventId => _lastEventId;

  void _setState(ChatSocketState next) {
    _state = next;
    _stateController.add(next);
  }

  @override
  Future<void> connect({String? lastEventId}) async {
    if (lastEventId != null) _lastEventId = lastEventId;
    connectResumeIds.add(_lastEventId);
    _setState(ChatSocketState.connected);
  }

  /// Simulates an unexpected drop. The next [reconnected] call
  /// resumes from the last delivered event id, like the real
  /// socket's backoff reconnect.
  void simulateDrop() {
    _dropSimulated = true;
    _setState(ChatSocketState.reconnecting);
  }

  Future<void> reconnected() async {
    if (!_dropSimulated) return;
    _dropSimulated = false;
    connectResumeIds.add(_lastEventId);
    _setState(ChatSocketState.connected);
    for (final conversationId in subscriptions) {
      sentFrames.add({'type': 'subscribe', 'conversation_id': conversationId});
    }
  }

  void simulateEvent(WebSocketEvent event) {
    if (event.eventId.isNotEmpty) _lastEventId = event.eventId;
    _eventsController.add(event);
  }

  void simulateError(SocketErrorFrame frame) => _errorsController.add(frame);

  @override
  Future<void> disconnect() async {
    _setState(ChatSocketState.disconnected);
  }

  @override
  Future<void> subscribe(
    String conversationId, {
    String? afterMessageId,
  }) async {
    subscriptions.add(conversationId);
    sentFrames.add({
      'type': 'subscribe',
      'conversation_id': conversationId,
      'after_message_id': ?afterMessageId,
    });
  }

  @override
  Future<void> unsubscribe(String conversationId) async {
    subscriptions.remove(conversationId);
    sentFrames.add({'type': 'unsubscribe', 'conversation_id': conversationId});
  }

  @override
  Future<void> sendTyping(String conversationId) async {
    sentFrames.add({'type': 'typing', 'conversation_id': conversationId});
  }

  @override
  Future<void> ack(String eventId) async {
    sentFrames.add({'type': 'ack', 'event_id': eventId});
  }

  @override
  void dispose() {
    unawaited(_eventsController.close());
    unawaited(_errorsController.close());
    unawaited(_stateController.close());
  }
}
