import 'package:flutter/cupertino.dart' show CupertinoIcons;
import 'package:flutter/material.dart';

import '../../core/errors/api_error.dart';
import '../../core/models/models.dart';
import '../../core/network/api_client.dart';
import '../../core/realtime/chat_socket.dart';
import '../../core/storage/outbox.dart';
import '../../core/components/states.dart';
import '../../core/ui/sky.dart';
import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import '../home/screen_states.dart';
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
        ScaffoldMessenger.of(
          context,
        ).showSnackBar(SnackBar(content: Text(e.message)));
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
                            ScaffoldMessenger.of(
                              context,
                            ).showSnackBar(SnackBar(content: Text(e.message)));
                          }
                        }
                      },
                      icon: Text(emoji, style: const TextStyle(fontSize: 24)),
                    ),
                ],
              ),
            ),
            ListTile(
              leading: const Icon(CupertinoIcons.reply),
              title: const Text('Reply'),
              onTap: () {
                Navigator.of(context).pop();
                setState(() => _replyTo = message);
              },
            ),
            ListTile(
              leading: Icon(
                message.isPinned ? CupertinoIcons.pin : CupertinoIcons.pin,
              ),
              title: Text(message.isPinned ? 'Unpin' : 'Pin'),
              onTap: () async {
                Navigator.of(context).pop();
                try {
                  await _chat.togglePin(message);
                } on ApiError catch (e) {
                  if (context.mounted) {
                    ScaffoldMessenger.of(
                      context,
                    ).showSnackBar(SnackBar(content: Text(e.message)));
                  }
                }
              },
            ),
            if (mine && !message.isDeleted)
              ListTile(
                leading: const Icon(CupertinoIcons.pencil),
                title: const Text('Edit'),
                onTap: () {
                  Navigator.of(context).pop();
                  _editMessage(message);
                },
              ),
            if (mine && !message.isDeleted)
              ListTile(
                leading: const Icon(CupertinoIcons.trash),
                title: const Text('Delete'),
                onTap: () async {
                  Navigator.of(context).pop();
                  try {
                    await _chat.deleteMessage(message);
                  } on ApiError catch (e) {
                    if (context.mounted) {
                      ScaffoldMessenger.of(
                        context,
                      ).showSnackBar(SnackBar(content: Text(e.message)));
                    }
                  }
                },
              ),
            if (!mine)
              ListTile(
                leading: const Icon(CupertinoIcons.flag),
                title: const Text('Report'),
                onTap: () async {
                  Navigator.of(context).pop();
                  try {
                    await _chat.reportMessage(message, 'other');
                    if (context.mounted) {
                      ScaffoldMessenger.of(context).showSnackBar(
                        const SnackBar(
                          content: Text(
                            'Reported. A moderator will review it.',
                          ),
                        ),
                      );
                    }
                  } on ApiError catch (e) {
                    if (context.mounted) {
                      ScaffoldMessenger.of(
                        context,
                      ).showSnackBar(SnackBar(content: Text(e.message)));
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
          decoration: const InputDecoration(hintText: 'Message text'),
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
        ScaffoldMessenger.of(
          context,
        ).showSnackBar(SnackBar(content: Text(e.message)));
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
        body: ScreenStates.error(
          _conversationError!,
          title: 'Could not load conversation',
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
        // The connection note sits under the title, so it never
        // takes width from it, and shows only while reconnecting.
        title: ListenableBuilder(
          listenable: _chat,
          builder: (context, _) => Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              Text(
                _conversation?.displayTitle() ?? 'Conversation',
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
              ),
              if (widget.socket != null && !_chat.socketLive)
                Text('Reconnecting', style: _meta),
            ],
          ),
        ),
      ),
      body: ListenableBuilder(
        listenable: _chat,
        builder: (context, _) {
          if (_chat.loading) {
            return const _ThreadSkeleton();
          }
          if (_chat.error != null && _chat.messages.isEmpty) {
            return ScreenStates.error(
              _chat.error!,
              title: 'Could not load messages',
              onRetry: _chat.load,
            );
          }
          return Column(
            children: [
              if (_chat.pending.isNotEmpty)
                Container(
                  width: double.infinity,
                  padding: const EdgeInsets.symmetric(
                    vertical: SchoolSpacing.sm,
                    horizontal: SchoolSpacing.lg,
                  ),
                  color: schoolColorsOf(context).skyRow,
                  child: Text(
                    '${_chat.pending.length} message(s) waiting to send — they will send when you reconnect.',
                    textAlign: TextAlign.center,
                  ),
                ),
              Expanded(
                child: _chat.messages.isEmpty && _chat.pending.isEmpty
                    ? ScreenStates.empty(
                        title: 'No messages yet',
                        body:
                            'Say hello — the first message starts the conversation.',
                      )
                    : ListView.builder(
                        // Each bubble adds 4 above and below.
                        padding: const EdgeInsets.fromLTRB(16, 12, 16, 12),
                        itemCount: _chat.messages.length + _chat.pending.length,
                        itemBuilder: (context, index) {
                          if (index < _chat.messages.length) {
                            return _messageRow(_chat.messages[index]);
                          }
                          final pending =
                              _chat.pending[index - _chat.messages.length];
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
                    horizontal: SchoolSpacing.lg,
                    vertical: SchoolSpacing.sm,
                  ),
                  color: schoolColorsOf(context).skyRow,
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
                        icon: const Icon(CupertinoIcons.xmark),
                        onPressed: () => setState(() => _replyTo = null),
                      ),
                    ],
                  ),
                ),
              _composerBar(),
            ],
          );
        },
      ),
    );
  }

  /// White bar, pill field, round black send button.
  Widget _composerBar() {
    final colors = schoolColorsOf(context);
    final highContrast = schoolModeOf(context) == SchoolThemeMode.highContrast;
    final field = OutlineInputBorder(
      borderRadius: BorderRadius.circular(SchoolSpacing.xl),
      borderSide: highContrast
          ? BorderSide(color: colors.surfaceBorder)
          : BorderSide.none,
    );
    return Material(
      color: colors.surfaceSurface,
      shape: highContrast
          ? Border(top: BorderSide(color: colors.surfaceBorder))
          : null,
      child: SafeArea(
        top: false,
        child: Padding(
          padding: const EdgeInsets.fromLTRB(
            SchoolSpacing.lg,
            SchoolSpacing.sm,
            SchoolSpacing.lg,
            SchoolSpacing.sm,
          ),
          child: Row(
            children: [
              Expanded(
                child: TextField(
                  controller: _composer,
                  decoration: InputDecoration(
                    hintText: 'Message',
                    filled: true,
                    fillColor: colors.skyRow,
                    border: field,
                    enabledBorder: field,
                    focusedBorder: field.copyWith(
                      borderSide: BorderSide(
                        color: colors.brandPrimary,
                        width: 2,
                      ),
                    ),
                  ),
                  maxLines: 4,
                  minLines: 1,
                  onChanged: (_) => _chat.sendTyping(),
                  onSubmitted: (_) => _send(),
                ),
              ),
              const SizedBox(width: SchoolSpacing.sm),
              IconButton.filled(
                style: IconButton.styleFrom(
                  fixedSize: const Size.square(44),
                  backgroundColor: colors.brandPrimary,
                  foregroundColor: colors.brandOnPrimary,
                ),
                icon: _sending
                    ? SizedBox(
                        width: SchoolSpacing.lg,
                        height: SchoolSpacing.lg,
                        child: CircularProgressIndicator(
                          strokeWidth: 2,
                          color: colors.brandOnPrimary,
                        ),
                      )
                    : const Icon(CupertinoIcons.paperplane),
                onPressed: _send,
                tooltip: 'Send',
              ),
            ],
          ),
        ),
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
          margin: const EdgeInsets.symmetric(vertical: SchoolSpacing.xs),
          padding: _bubblePadding,
          decoration: _bubble(mine),
          child: _ink(
            Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              mainAxisSize: MainAxisSize.min,
              children: [
                if (message.isPinned)
                  const Row(
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      Icon(CupertinoIcons.pin_fill, size: 12),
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
                      style: _meta,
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
                            backgroundColor: schoolColorsOf(context).skyRow,
                            visualDensity: VisualDensity.compact,
                          ),
                      ],
                    ),
                  ),
                const SizedBox(height: SchoolSpacing.xs),
                Text(
                  [
                    _formatTime(message.createdAt),
                    if (message.isEdited) 'edited',
                    if (mine && message.status != null) message.status!,
                  ].join(' · '),
                  style: _meta,
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }

  static const _bubblePadding = EdgeInsets.symmetric(
    horizontal: SchoolSpacing.lg,
    vertical: SchoolSpacing.md,
  );

  /// Mine is tinted, theirs is a plain card; both carry ink text.
  BoxDecoration _bubble(bool mine) {
    final colors = schoolColorsOf(context);
    return BoxDecoration(
      color: mine ? colors.skyPressed : colors.surfaceSurface,
      borderRadius: BorderRadius.circular(SchoolRadius.card),
      border: skyEdge(context),
    );
  }

  Widget _ink(Widget child) => DefaultTextStyle.merge(
    style: SchoolType.body.copyWith(
      color: schoolColorsOf(context).textTextPrimary,
    ),
    child: child,
  );

  TextStyle get _meta => SchoolType.caption.copyWith(
    color: schoolColorsOf(context).textTextSecondary,
  );

  Widget _pendingRow(PendingChatMessage pending) {
    return Align(
      alignment: Alignment.centerRight,
      child: Container(
        constraints: BoxConstraints(
          maxWidth: MediaQuery.of(context).size.width * 0.75,
        ),
        margin: const EdgeInsets.symmetric(vertical: SchoolSpacing.xs),
        padding: _bubblePadding,
        decoration: _bubble(true),
        child: _ink(
          Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            mainAxisSize: MainAxisSize.min,
            children: [
              Text(pending.body),
              const SizedBox(height: SchoolSpacing.xs),
              Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  Text(
                    pending.failed ? 'Send failed' : 'Waiting to send…',
                    style: _meta,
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
      child: const Padding(
        padding: EdgeInsets.symmetric(vertical: SchoolSpacing.xs),
        child: Skeleton(
          width: 220,
          height: 48,
          borderRadius: SchoolRadius.card,
        ),
      ),
    );
  }
}
