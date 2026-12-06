import 'package:flutter/material.dart';

import '../../core/errors/api_error.dart';
import '../../core/models/models.dart';
import '../../core/network/api_client.dart';
import '../../core/realtime/chat_socket.dart';
import '../../core/storage/outbox.dart';
import '../home/section_placeholder.dart';
import 'chat_controller.dart';
import 'conversations_repository.dart';

/// Reaction choices offered on long-press. The server accepts one
/// emoji reaction per user per emoji per message.
const threadReactionEmojis = ['👍', '❤️', '😂', '😮', '😢', '🙏'];

/// One conversation thread: history over REST, live delivery over
/// the gateway, sends over REST with an offline outbox.
///
/// The socket is delivery only: every incoming event carries
/// identifiers, and the controller fetches the message over REST
/// before showing it. A thread never renders a message body from
/// an event payload, because events carry none.
class MessageThreadPage extends StatefulWidget {
  const MessageThreadPage({
    super.key,
    required this.apiClient,
    required this.outbox,
    required this.currentUserId,
    required this.conversation,
    this.socket,
  });

  final ApiClient apiClient;
  final Outbox outbox;
  final String currentUserId;
  final ConversationSummary conversation;
  final ChatSocket? socket;

  @override
  State<MessageThreadPage> createState() => _MessageThreadPageState();
}

class _MessageThreadPageState extends State<MessageThreadPage> {
  late final ChatController _controller;
  final _composer = TextEditingController();
  ChatMessage? _replyTo;
  bool _sending = false;

  @override
  void initState() {
    super.initState();
    _controller = ChatController(
      repository: ConversationsRepository(apiClient: widget.apiClient),
      outbox: widget.outbox,
      conversationId: widget.conversation.id,
      currentUserId: widget.currentUserId,
      socket: widget.socket,
    );
    _controller.start();
  }

  @override
  void dispose() {
    _composer.dispose();
    _controller.dispose();
    super.dispose();
  }

  Future<void> _send() async {
    final text = _composer.text;
    if (text.trim().isEmpty || _sending) return;
    setState(() => _sending = true);
    try {
      await _controller.send(text, replyToMessageId: _replyTo?.id);
      _composer.clear();
      setState(() => _replyTo = null);
    } on ApiError catch (e) {
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text(e.message)),
        );
      }
    } finally {
      if (mounted) setState(() => _sending = false);
    }
  }

  void _showMessageActions(ChatMessage message) {
    final mine = message.senderUserId == widget.currentUserId;
    showModalBottomSheet<void>(
      context: context,
      builder: (context) => SafeArea(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Padding(
              padding: const EdgeInsets.symmetric(vertical: 8),
              child: Row(
                mainAxisAlignment: MainAxisAlignment.spaceEvenly,
                children: [
                  for (final emoji in threadReactionEmojis)
                    IconButton(
                      onPressed: () async {
                        Navigator.of(context).pop();
                        try {
                          await _controller.toggleReaction(message, emoji);
                        } on ApiError catch (e) {
                          if (context.mounted) {
                            ScaffoldMessenger.of(context).showSnackBar(
                              SnackBar(content: Text(e.message)),
                            );
                          }
                        }
                      },
                      icon: Text(emoji, style: const TextStyle(fontSize: 24)),
                    ),
                ],
              ),
            ),
            ListTile(
              leading: const Icon(Icons.reply_outlined),
              title: const Text('Reply'),
              onTap: () {
                Navigator.of(context).pop();
                setState(() => _replyTo = message);
              },
            ),
            ListTile(
              leading: Icon(
                message.isPinned
                    ? Icons.push_pin_outlined
                    : Icons.push_pin_outlined,
              ),
              title: Text(message.isPinned ? 'Unpin' : 'Pin'),
              onTap: () async {
                Navigator.of(context).pop();
                try {
                  await _controller.togglePin(message);
                } on ApiError catch (e) {
                  if (context.mounted) {
                    ScaffoldMessenger.of(context).showSnackBar(
                      SnackBar(content: Text(e.message)),
                    );
                  }
                }
              },
            ),
            if (mine && !message.isDeleted)
              ListTile(
                leading: const Icon(Icons.edit_outlined),
                title: const Text('Edit'),
                onTap: () {
                  Navigator.of(context).pop();
                  _editMessage(message);
                },
              ),
            if (mine && !message.isDeleted)
              ListTile(
                leading: const Icon(Icons.delete_outlined),
                title: const Text('Delete'),
                onTap: () async {
                  Navigator.of(context).pop();
                  try {
                    await _controller.deleteMessage(message);
                  } on ApiError catch (e) {
                    if (context.mounted) {
                      ScaffoldMessenger.of(context).showSnackBar(
                        SnackBar(content: Text(e.message)),
                      );
                    }
                  }
                },
              ),
            if (!mine)
              ListTile(
                leading: const Icon(Icons.flag_outlined),
                title: const Text('Report'),
                onTap: () async {
                  Navigator.of(context).pop();
                  try {
                    await _controller.reportMessage(message, 'other');
                    if (context.mounted) {
                      ScaffoldMessenger.of(context).showSnackBar(
                        const SnackBar(
                          content: Text('Reported. A moderator will review it.'),
                        ),
                      );
                    }
                  } on ApiError catch (e) {
                    if (context.mounted) {
                      ScaffoldMessenger.of(context).showSnackBar(
                        SnackBar(content: Text(e.message)),
                      );
                    }
                  }
                },
              ),
          ],
        ),
      ),
    );
  }

  Future<void> _editMessage(ChatMessage message) async {
    final editor = TextEditingController(text: message.body);
    final next = await showDialog<String>(
      context: context,
      builder: (context) => AlertDialog(
        title: const Text('Edit message'),
        content: TextField(
          controller: editor,
          autofocus: true,
          maxLines: 4,
          decoration: const InputDecoration(
            hintText: 'Message text',
          ),
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(context).pop(),
            child: const Text('Cancel'),
          ),
          FilledButton(
            onPressed: () => Navigator.of(context).pop(editor.text),
            child: const Text('Save'),
          ),
        ],
      ),
    );
    if (next == null || next.trim().isEmpty || next == message.body) return;
    try {
      await _controller.editMessage(message, next.trim());
    } on ApiError catch (e) {
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text(e.message)),
        );
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: Text(widget.conversation.displayTitle()),
        actions: [
          ListenableBuilder(
            listenable: _controller,
            builder: (context, _) => Padding(
              padding: const EdgeInsets.only(right: 12),
              child: Chip(
                label: Text(
                  _controller.socketLive ? 'Live' : 'Reconnecting',
                ),
                visualDensity: VisualDensity.compact,
              ),
            ),
          ),
        ],
      ),
      body: ListenableBuilder(
        listenable: _controller,
        builder: (context, _) {
          if (_controller.loading) {
            return const Center(child: CircularProgressIndicator());
          }
          if (_controller.error != null && _controller.messages.isEmpty) {
            return SectionPlaceholder(
              title: 'Could not load messages',
              body: _controller.error!.message,
              state: _controller.error!.code == 'platform.offline'
                  ? SectionState.offline
                  : SectionState.error,
              onRetry: _controller.load,
            );
          }
          return Column(
            children: [
              if (_controller.pending.isNotEmpty)
                Container(
                  width: double.infinity,
                  padding: const EdgeInsets.symmetric(
                    vertical: 6,
                    horizontal: 16,
                  ),
                  color: Theme.of(context).colorScheme.surfaceContainerHighest,
                  child: Text(
                    '${_controller.pending.length} message(s) waiting to send — they will send when you reconnect.',
                    textAlign: TextAlign.center,
                  ),
                ),
              Expanded(
                child: _controller.messages.isEmpty &&
                        _controller.pending.isEmpty
                    ? const SectionPlaceholder(
                        title: 'No messages yet',
                        body: 'Say hello — the first message starts the conversation.',
                        state: SectionState.empty,
                      )
                    : ListView.builder(
                        padding: const EdgeInsets.all(16),
                        itemCount: _controller.messages.length +
                            _controller.pending.length,
                        itemBuilder: (context, index) {
                          if (index < _controller.messages.length) {
                            return _messageRow(_controller.messages[index]);
                          }
                          final pending = _controller
                              .pending[index - _controller.messages.length];
                          return _pendingRow(pending);
                        },
                      ),
              ),
              if (_controller.typingUserIds.isNotEmpty)
                Padding(
                  padding: const EdgeInsets.symmetric(
                    horizontal: 16,
                    vertical: 4,
                  ),
                  child: Align(
                    alignment: Alignment.centerLeft,
                    child: Text(
                      _controller.typingUserIds.length == 1
                          ? 'Someone is typing…'
                          : '${_controller.typingUserIds.length} people are typing…',
                      style: Theme.of(context).textTheme.bodySmall,
                    ),
                  ),
                ),
              if (_replyTo != null)
                Container(
                  width: double.infinity,
                  padding: const EdgeInsets.symmetric(
                    horizontal: 16,
                    vertical: 8,
                  ),
                  color: Theme.of(context).colorScheme.surfaceContainerHighest,
                  child: Row(
                    children: [
                      Expanded(
                        child: Text(
                          'Replying to: ${_replyTo!.displayBody}',
                          maxLines: 1,
                          overflow: TextOverflow.ellipsis,
                        ),
                      ),
                      IconButton(
                        icon: const Icon(Icons.close),
                        onPressed: () => setState(() => _replyTo = null),
                      ),
                    ],
                  ),
                ),
              SafeArea(
                child: Padding(
                  padding: const EdgeInsets.fromLTRB(12, 4, 12, 12),
                  child: Row(
                    children: [
                      Expanded(
                        child: TextField(
                          controller: _composer,
                          decoration: const InputDecoration(
                            hintText: 'Message',
                            border: OutlineInputBorder(),
                          ),
                          maxLines: 4,
                          minLines: 1,
                          onChanged: (_) => _controller.sendTyping(),
                          onSubmitted: (_) => _send(),
                        ),
                      ),
                      const SizedBox(width: 8),
                      IconButton.filled(
                        icon: _sending
                            ? const SizedBox(
                                width: 18,
                                height: 18,
                                child: CircularProgressIndicator(
                                  strokeWidth: 2,
                                ),
                              )
                            : const Icon(Icons.send_outlined),
                        onPressed: _send,
                        tooltip: 'Send',
                      ),
                    ],
                  ),
                ),
              ),
            ],
          );
        },
      ),
    );
  }

  Widget _messageRow(ChatMessage message) {
    final mine = message.senderUserId == widget.currentUserId;
    final reply = message.replyToMessageId == null
        ? null
        : _controller.messages
            .where((m) => m.id == message.replyToMessageId)
            .firstOrNull;
    return GestureDetector(
      onLongPress: () => _showMessageActions(message),
      child: Align(
        alignment: mine ? Alignment.centerRight : Alignment.centerLeft,
        child: Container(
          constraints: BoxConstraints(
            maxWidth: MediaQuery.of(context).size.width * 0.75,
          ),
          margin: const EdgeInsets.symmetric(vertical: 4),
          padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
          decoration: BoxDecoration(
            color: mine
                ? Theme.of(context).colorScheme.primaryContainer
                : Theme.of(context).colorScheme.surfaceContainerHighest,
            borderRadius: BorderRadius.circular(12),
          ),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            mainAxisSize: MainAxisSize.min,
            children: [
              if (message.isPinned)
                const Row(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Icon(Icons.push_pin, size: 12),
                    SizedBox(width: 4),
                    Text('Pinned', style: TextStyle(fontSize: 11)),
                  ],
                ),
              if (reply != null)
                Padding(
                  padding: const EdgeInsets.only(bottom: 4),
                  child: Text(
                    '↩ ${reply.displayBody}',
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: Theme.of(context).textTheme.bodySmall,
                  ),
                ),
              Text(message.displayBody),
              if (message.distinctEmojis.isNotEmpty)
                Padding(
                  padding: const EdgeInsets.only(top: 4),
                  child: Wrap(
                    spacing: 4,
                    children: [
                      for (final emoji in message.distinctEmojis)
                        Chip(
                          label: Text(
                            '$emoji ${message.reactionCount(emoji)}',
                          ),
                          visualDensity: VisualDensity.compact,
                        ),
                    ],
                  ),
                ),
              const SizedBox(height: 2),
              Text(
                [
                  _formatTime(message.createdAt),
                  if (message.isEdited) 'edited',
                  if (message.status != null) message.status!,
                ].join(' · '),
                style: Theme.of(context).textTheme.bodySmall,
              ),
            ],
          ),
        ),
      ),
    );
  }

  Widget _pendingRow(PendingChatMessage pending) {
    return Align(
      alignment: Alignment.centerRight,
      child: Container(
        constraints: BoxConstraints(
          maxWidth: MediaQuery.of(context).size.width * 0.75,
        ),
        margin: const EdgeInsets.symmetric(vertical: 4),
        padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
        decoration: BoxDecoration(
          color: Theme.of(context).colorScheme.surfaceContainerHighest,
          borderRadius: BorderRadius.circular(12),
        ),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          mainAxisSize: MainAxisSize.min,
          children: [
            Text(pending.body),
            const SizedBox(height: 2),
            Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                Text(
                  pending.failed ? 'Send failed' : 'Waiting to send…',
                  style: Theme.of(context).textTheme.bodySmall,
                ),
                if (pending.failed) ...[
                  const SizedBox(width: 8),
                  TextButton(
                    onPressed: () => _controller.retryPending(pending),
                    child: const Text('Retry'),
                  ),
                ],
              ],
            ),
          ],
        ),
      ),
    );
  }

  String _formatTime(DateTime time) {
    final local = time.toLocal();
    final hour = local.hour.toString().padLeft(2, '0');
    final minute = local.minute.toString().padLeft(2, '0');
    return '$hour:$minute';
  }
}
