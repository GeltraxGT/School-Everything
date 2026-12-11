import 'dart:async';
import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:school_platform/core/auth/auth_repository.dart';
import 'package:school_platform/core/network/api_client.dart';
import 'package:school_platform/core/realtime/chat_socket.dart';
import 'package:school_platform/core/storage/outbox.dart';
import 'package:school_platform/core/storage/secure_credential_store.dart';
import 'package:school_platform/features/chat/conversations_repository.dart';
import 'package:school_platform/features/notifications/inbox_repository.dart';

/// Live check against a locally built Go server.
///
/// Skipped unless the environment asks for it, so the normal
/// `flutter test` run stays hermetic:
///
/// ```sh
/// LIVE_CHECK=1 LIVE_BASE_URL=http://localhost:18092 \
///   LIVE_EMAIL=<redacted> LIVE_PASSWORD=<redacted> \
///   flutter test test/live_server_check_test.dart
/// ```
///
/// The user is provisioned outside the app (test database only):
/// a tenant, a user with explicit `communication.conversation.read`,
/// `communication.message.send`, `notifications.inbox.read`,
/// `notifications.preferences.manage`, and
/// `notifications.device.manage` permissions, and a conversation
/// with a second member. Role presets alone do not grant the chat
/// or inbox read permissions, so a preset-only user gets 403 here
/// by design — that is the server telling the truth, not a client
/// bug. Credentials come from the environment only; they are never
/// committed, logged, or written to a file.
///
/// The gateway test logs the second member in too, with the same
/// password: the recipient's ack is what flips a message
/// `sent` -> `delivered` (the gateway ignores a sender's ack of
/// its own message), so the second member needs
/// `communication.conversation.read` + `communication.message.send`
/// as well. It uses the literal address `teacher-smoke@example.test`,
/// which is the pre-provisioned smoke user in the test database;
/// if that user does not exist, provision it the same way.
void main() {
  final enabled = Platform.environment['LIVE_CHECK'] == '1';
  final baseUrl = Platform.environment['LIVE_BASE_URL'] ?? '';
  final email = Platform.environment['LIVE_EMAIL'] ?? '';
  final password = Platform.environment['LIVE_PASSWORD'] ?? '';

  test('live server: login, conversations, inbox, send, read back', () async {
    if (!enabled) {
      markTestSkipped('LIVE_CHECK is not 1; live check skipped.');
      return;
    }
    expect(baseUrl, isNotEmpty, reason: 'LIVE_BASE_URL is required.');
    expect(email, isNotEmpty, reason: 'LIVE_EMAIL is required.');
    expect(password, isNotEmpty, reason: 'LIVE_PASSWORD is required.');

    final api = ApiClient(baseUrl: Uri.parse(baseUrl));
    final auth = AuthRepository(
      apiClient: api,
      credentialStore: InMemoryCredentialStore(),
    );
    final login = await auth.login(identifier: email, password: password);
    expect(login.user.email, email);

    final conversations = ConversationsRepository(apiClient: api);
    final list = await conversations.fetchConversations();
    expect(
      list.notImplemented,
      isFalse,
      reason: 'Conversations endpoint must be implemented on the live server.',
    );
    expect(
      list.items,
      isNotEmpty,
      reason: 'The live-check user needs at least one conversation.',
    );

    final unread = await conversations.fetchUnreadCounts();
    expect(unread.totalUnread, greaterThanOrEqualTo(0));

    final inbox = InboxRepository(apiClient: api);
    final inboxResult = await inbox.fetchInbox();
    expect(
      inboxResult.notImplemented,
      isFalse,
      reason: 'Inbox endpoint must be implemented on the live server.',
    );

    final first = list.items.first;
    final sent = await conversations.sendMessage(
      conversationId: first.id,
      body: 'Live check from the Flutter repository layer.',
    );
    expect(sent.body, 'Live check from the Flutter repository layer.');
    expect(sent.conversationId, first.id);

    final messages = await conversations.fetchMessages(first.id);
    expect(
      messages.any((m) => m.id == sent.id),
      isTrue,
      reason: 'The sent message must read back over REST.',
    );

    final read = await conversations.markRead(
      conversationId: first.id,
      lastReadMessageId: sent.id,
    );
    expect(read.unreadCount, 0);

    // The outbox path replays with the same key: a second send
    // with the original key must return the original message.
    final outbox = Outbox();
    final write = conversations.queueMessageSend(
      outbox: outbox,
      conversationId: first.id,
      text: 'Live check idempotent replay.',
    );
    final replayed = await conversations.replayQueuedSend(write);
    final replayedAgain = await conversations.replayQueuedSend(write);
    expect(
      replayedAgain.id,
      replayed.id,
      reason: 'Replaying the same idempotency key must not duplicate.',
    );

    await auth.logout();
  }, timeout: const Timeout(Duration(minutes: 2)));

  test(
    'live gateway: connect, subscribe, REST send arrives live, ack delivers',
    () async {
      if (!enabled) {
        markTestSkipped('LIVE_CHECK is not 1; live check skipped.');
        return;
      }
      expect(baseUrl, isNotEmpty, reason: 'LIVE_BASE_URL is required.');
      expect(email, isNotEmpty, reason: 'LIVE_EMAIL is required.');
      expect(password, isNotEmpty, reason: 'LIVE_PASSWORD is required.');

      final api = ApiClient(baseUrl: Uri.parse(baseUrl));
      final auth = AuthRepository(
        apiClient: api,
        credentialStore: InMemoryCredentialStore(),
      );
      await auth.login(identifier: email, password: password);

      final conversations = ConversationsRepository(apiClient: api);
      final list = await conversations.fetchConversations();
      expect(list.items, isNotEmpty);
      final conversationId = list.items.first.id;

      // The second member connects as the recipient: delivery
      // confirmation is the recipient's job — the gateway ignores
      // an ack from the sender, so the sender acking its own echo
      // can never flip sent -> delivered.
      final recipientApi = ApiClient(baseUrl: Uri.parse(baseUrl));
      final recipientAuth = AuthRepository(
        apiClient: recipientApi,
        credentialStore: InMemoryCredentialStore(),
      );
      await recipientAuth.login(
        identifier: 'teacher-smoke@example.test',
        password: password,
      );

      final socket = RealChatSocket(apiClient: recipientApi);
      final connected = Completer<void>();
      final stateSub = socket.state.listen((state) {
        if (state == ChatSocketState.connected && !connected.isCompleted) {
          connected.complete();
        }
      });
      await socket.connect();
      await connected.future.timeout(
        const Duration(seconds: 15),
        onTimeout: () => throw TimeoutException('Gateway did not connect.'),
      );

      // A fresh connection can also surface recent missed events
      // (the gateway replays the outbox), so wait for the event
      // naming THIS send and ignore stale message.created events
      // — the app's controller dedupes the same way.
      String? targetId;
      final received = Completer<WebSocketEvent>();
      final eventSub = socket.events.listen((event) {
        if (event.isMessageCreated &&
            targetId != null &&
            event.messageId == targetId &&
            !received.isCompleted) {
          received.complete(event);
        }
      });
      await socket.subscribe(conversationId);

      final sent = await conversations.sendMessage(
        conversationId: conversationId,
        body: 'Live gateway check from the Flutter socket client.',
      );
      targetId = sent.id;
      final event = await received.future.timeout(
        const Duration(seconds: 15),
        onTimeout: () => throw TimeoutException(
          'No message.created event arrived for the REST send.',
        ),
      );
      expect(
        event.messageId,
        sent.id,
        reason: 'The live event must name the message the REST send created.',
      );
      expect(event.conversationId, conversationId);
      expect(socket.lastEventId, event.eventId);

      // Delivery confirmation: the recipient acking flips sent -> delivered.
      await socket.ack(event.eventId);
      var delivered = false;
      for (var i = 0; i < 10 && !delivered; i++) {
        await Future<void>.delayed(const Duration(milliseconds: 300));
        final fetched = await conversations.fetchMessage(
          conversationId,
          sent.id,
        );
        delivered = fetched.status == 'delivered';
      }
      expect(
        delivered,
        isTrue,
        reason:
            'The recipient acking the event must flip the message to delivered.',
      );

      // Reconnect resumes from the last delivered event id.
      await socket.disconnect();
      expect(socket.currentState, ChatSocketState.disconnected);
      final reconnected = Completer<void>();
      final stateSub2 = socket.state.listen((state) {
        if (state == ChatSocketState.connected && !reconnected.isCompleted) {
          reconnected.complete();
        }
      });
      await socket.connect(lastEventId: socket.lastEventId);
      await reconnected.future.timeout(
        const Duration(seconds: 15),
        onTimeout: () => throw TimeoutException('Gateway did not reconnect.'),
      );

      await eventSub.cancel();
      await stateSub.cancel();
      await stateSub2.cancel();
      socket.dispose();
      await recipientAuth.logout();
      await auth.logout();
    },
    timeout: const Timeout(Duration(minutes: 2)),
  );
}
