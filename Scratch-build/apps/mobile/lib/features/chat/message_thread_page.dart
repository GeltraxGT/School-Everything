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
    this.conversation,
    this.conversationId,
    this.socket,
  }) : assert(
         conversation != null || conversationId != null,
         'MessageThreadPage needs a conversation or a conversationId',
       );

  final ApiClient apiClient;
  final Outbox outbox;
  final String currentUserId;

  /// The conversation when the caller already has it (for
  /// example from the conversations list).
  final ConversationSummary? conversation;

  /// The conversation to fetch (`GET /communication/conversations/{id}`)
  /// when the route only carries the id. The title then names the
  /// conversation instead of the id.
  final String? conversationId;
  final ChatSocket? socket;

  @override
  State<MessageThreadPage> createState() => _MessageThreadPageState();
}

class _MessageThreadPageState extends State<MessageThreadPage> {
  ChatController? _controller;
  final _composer = TextEditingController();
  ChatMessage? _replyTo;
  bool _sending = false;
  ConversationSummary? _conversation;
  ApiError? _conversationError;
  bool _conversationLoading = false;

  ChatController get _chat => _controller!;

  @override
  void initState() {
    super.initState();
    if (widget.conversation != null) {
      _conversation = widget.conversation;
      _startController(_conversation!);
    } else {
      _fetchConversation();
    }
  }

  Future<void> _fetchConversation() async {
    setState(() => _conversationLoading = true);
    try {
      final conversation = await ConversationsRepository(
        apiClient: widget.apiClient,
      ).fetchConversation(widget.conversationId!);
      if (!mounted) return;
      setState(() {
        _conversation = conversation;
        _conversationLoading = false;
      });
      _startController(conversation);
    } catch (e) {
      if (!mounted) return;
      setState(() {
        _conversationError = e is ApiError
            ? e
            : e is TransportException
                ? ApiError(
                    code: 'platform.offline',
                    module: 'platform',
                    message: e.message,
                  )
                : ApiError(
                    code: 'platform.error',
                    module: 'platform',
                    message: '$e',
                  );
        _conversationLoading = false;
      });
    }
  }

  void _startController(ConversationSummary conversation) {
    _controller = ChatController(
      repository: ConversationsRepository(apiClient: widget.apiClient),
      outbox: widget.outbox,
      conversationId: conversation.id,
      currentUserId: widget.currentUserId,
      socket: widget.socket,
    );
    _controller!.start();
    if (mounted) setState(() {});
  }

  @override
  void dispose() {
    _composer.dispose();
    _controller?.dispose();
    super.dispose();
  }

  Future<void> _send() async {
    final text = _composer.text;
    if (text.trim().isEmpty || _sending) return;
    setState(() => _sending = true);
    try {
      await _chat.send(text, replyToMessageId: _replyTo?.id);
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
                          await _chat.toggleReaction(message, emoji);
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
                  await _chat.togglePin(message);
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
                    await _chat.deleteMessage(message);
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
                    await _chat.reportMessage(message, 'other');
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
      await _chat.editMessage(message, next.trim());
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
    if (_conversationLoading) {
      return Scaffold(
        appBar: AppBar(title: const Text('Conversation')),
        body: const _ThreadSkeleton(),
      );
    }
    if (_conversationError != null) {
      return Scaffold(
        appBar: AppBar(title: const Text('Conversation')),
        body: SectionPlaceholder(
          title: 'Could not load conversation',
          body: _conversationError!.message,
          state: _conversationError!.code == 'platform.offline'
              ? SectionState.offline
              : SectionState.error,
          onRetry: _fetchConversation,
        ),
      );
    }
    if (_controller == null) {
      return Scaffold(
        appBar: AppBar(title: const Text('Conversation')),
        body: const _ThreadSkeleton(),
      );
    }
    return Scaffold(
      appBar: AppBar(
        title: Text(_conversation?.displayTitle() ?? 'Conversation'),
        actions: [
          ListenableBuilder(
            listenable: _chat,
            builder: (context, _) => Padding(
              padding: const EdgeInsets.only(right: 12),
              child: Chip(
                label: Text(
                  _chat.socketLive ? 'Live' : 'Reconnecting',
                ),
                visualDensity: VisualDensity.compact,
              ),
            ),
          ),
        ],
      ),
      body: ListenableBuilder(
        listenable: _chat,
        builder: (context, _) {
          if (_chat.loading) {
            return const _ThreadSkeleton();
          }
          if (_chat.error != null && _chat.messages.isEmpty) {
            return SectionPlaceholder(
              title: 'Could not load messages',
              body: _chat.error!.message,
              state: _chat.error!.code == 'platform.offline'
                  ? SectionState.offline
                  : SectionState.error,
              onRetry: _chat.load,
            );
          }
          return Column(
            children: [
              if (_chat.pending.isNotEmpty)
                Container(
                  width: double.infinity,
                  padding: const EdgeInsets.symmetric(
                    vertical: 6,
                    horizontal: 16,
                  ),
                  color: Theme.of(context).colorScheme.surfaceContainerHighest,
                  child: Text(
                    '${_chat.pending.length} message(s) waiting to send — they will send when you reconnect.',
                    textAlign: TextAlign.center,
                  ),
                ),
              Expanded(
                child: _chat.messages.isEmpty &&
                        _chat.pending.isEmpty
                    ? const SectionPlaceholder(
                        title: 'No messages yet',
                        body: 'Say hello — the first message starts the conversation.',
                        state: SectionState.empty,
                      )
                    : ListView.builder(
                        padding: const EdgeInsets.all(16),
                        itemCount: _chat.messages.length +
                            _chat.pending.length,
                        itemBuilder: (context, index) {
                          if (index < _chat.messages.length) {
                            return _messageRow(_chat.messages[index]);
                          }
                          final pending = _chat
                              .pending[index - _chat.messages.length];
                          return _pendingRow(pending);
                        },
                      ),
              ),
              if (_chat.typingUserIds.isNotEmpty)
                Padding(
                  padding: const EdgeInsets.symmetric(
                    horizontal: 16,
                    vertical: 4,
                  ),
                  child: Align(
                    alignment: Alignment.centerLeft,
                    child: Text(
                      _chat.typingUserIds.length == 1
                          ? 'Someone is typing…'
                          : '${_chat.typingUserIds.length} people are typing…',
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
                          onChanged: (_) => _chat.sendTyping(),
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
        : _chat.messages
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
                    onPressed: () => _chat.retryPending(pending),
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


/// Skeleton for a thread while the conversation itself loads:
/// blocks shaped like message rows, never a bare spinner.
class _ThreadSkeleton extends StatelessWidget {
  const _ThreadSkeleton();

  @override
  Widget build(BuildContext context) {
    return ListView(
      padding: const EdgeInsets.all(16),
      children: const [
        _SkeletonBubble(right: false),
        _SkeletonBubble(right: true),
        _SkeletonBubble(right: false),
      ],
    );
  }
}

class _SkeletonBubble extends StatelessWidget {
  const _SkeletonBubble({required this.right});

  final bool right;

  @override
  Widget build(BuildContext context) {
    return Align(
      alignment: right ? Alignment.centerRight : Alignment.centerLeft,
      child: Container(
        width: 220,
        height: 48,
        margin: const EdgeInsets.symmetric(vertical: 6),
        decoration: BoxDecoration(
          color: Theme.of(context).colorScheme.surfaceContainerHighest,
          borderRadius: BorderRadius.circular(12),
        ),
      ),
    );
  }
}
