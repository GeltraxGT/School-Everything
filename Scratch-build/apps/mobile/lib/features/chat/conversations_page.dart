import 'dart:async';

import 'package:flutter/cupertino.dart' show CupertinoIcons;
import 'package:flutter/material.dart';

import '../../core/errors/api_error.dart';
import '../../core/models/models.dart';
import '../../core/network/api_client.dart';
import '../../core/realtime/chat_socket.dart';
import '../../core/ui/ui.dart';
import '../../core/storage/outbox.dart';
import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import '../home/section_placeholder.dart';
import '../home/screen_states.dart';
import 'conversations_repository.dart';
import 'message_thread_page.dart';

/// Conversation list page.
///
/// - Lists conversations over REST with a type filter (direct,
///   group, class, teacher–parent, announcement) and an archived
///   toggle. Mute and archive change only the caller's own view.
/// - Unread badges come from `GET /api/v1/communication/unread`,
///   reconciled on every load because push delivery is not
///   guaranteed.
/// - Search runs `GET /api/v1/communication/search` across the
///   caller's conversations; it never returns messages from
///   conversations the caller is not a member of.
/// - Live updates: when a socket is provided, the page subscribes
///   to every listed conversation and refreshes the list when a
///   message event arrives. History still comes from REST.
/// - Announcements (`type=announcement`) are the notices surface:
///   the same list filtered to announcements, read-only in the
///   sense that members cannot reply unless the server allows it.
class ConversationsPage extends StatefulWidget {
  const ConversationsPage({
    super.key,
    required this.apiClient,
    required this.outbox,
    required this.currentUserId,
    this.socket,
    this.initialConversationId,
    this.announcementsOnly = false,
  });

  final ApiClient apiClient;
  final Outbox outbox;
  final String currentUserId;
  final ChatSocket? socket;

  /// Deep link target: open this conversation once the list loads.
  final String? initialConversationId;

  /// When true the page shows only announcement conversations
  /// (the notices surface) and hides the type filter.
  final bool announcementsOnly;

  @override
  State<ConversationsPage> createState() => _ConversationsPageState();
}

class _ConversationsPageState extends State<ConversationsPage> {
  late final ConversationsRepository _repo;
  ConversationsResult? _result;
  UnreadCounts _unread = const UnreadCounts(totalUnread: 0, byConversation: {});
  ApiError? _error;
  bool _loading = true;
  String? _typeFilter;

  /// Editorial tabs map to the server's conversation type filter.
  static const List<String?> _tabFilters = [
    null,
    'teacher_parent',
    'announcement',
  ];

  int get _tabIndex {
    final index = _tabFilters.indexOf(_typeFilter);
    return index < 0 ? 0 : index;
  }

  bool _showArchived = false;
  String _searchQuery = '';
  List<ChatMessage>? _searchResults;
  bool _searching = false;
  StreamSubscription<WebSocketEvent>? _eventSub;
  Timer? _refreshDebounce;
  bool _openedInitial = false;

  @override
  void initState() {
    super.initState();
    _repo = ConversationsRepository(apiClient: widget.apiClient);
    if (widget.announcementsOnly) _typeFilter = 'announcement';
    _load();
    final socket = widget.socket;
    if (socket != null) {
      _eventSub = socket.events.listen((event) {
        if (event.isMessageCreated || event.isConversationCreated) {
          _refreshDebounce?.cancel();
          _refreshDebounce = Timer(
            const Duration(milliseconds: 500),
            _loadSilently,
          );
        }
      });
    }
  }

  @override
  void dispose() {
    _eventSub?.cancel();
    _refreshDebounce?.cancel();
    super.dispose();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    await _fetch();
    if (!mounted) return;
    setState(() => _loading = false);
    _maybeOpenInitial();
  }

  Future<void> _loadSilently() async {
    await _fetch();
    if (mounted) setState(() {});
  }

  Future<void> _fetch() async {
    try {
      final result = await _repo.fetchConversations(
        type: _typeFilter,
        includeArchived: _showArchived,
      );
      final unread = await _repo.fetchUnreadCounts();
      _result = result;
      _unread = unread;
      _error = null;
      // Subscribe the live socket to every listed conversation so
      // new messages refresh this list.
      final socket = widget.socket;
      if (socket != null) {
        for (final conversation in result.items) {
          await socket.subscribe(conversation.id);
        }
      }
    } on ApiError catch (e) {
      _error = e;
    } on TransportException catch (e) {
      _error = ApiError(
        code: 'platform.offline',
        module: 'platform',
        message: e.message,
      );
    }
  }

  void _maybeOpenInitial() {
    final target = widget.initialConversationId;
    if (target == null || _openedInitial) return;
    final match = (_result?.items ?? const [])
        .where((c) => c.id == target)
        .firstOrNull;
    if (match == null) return;
    _openedInitial = true;
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted) _openThread(match);
    });
  }

  Future<void> _search(String query) async {
    final trimmed = query.trim();
    setState(() {
      _searchQuery = trimmed;
      _searching = trimmed.isNotEmpty;
      if (trimmed.isEmpty) _searchResults = null;
    });
    if (trimmed.isEmpty) return;
    try {
      final results = await _repo.searchMessages(trimmed);
      if (!mounted) return;
      setState(() => _searchResults = results);
    } on ApiError catch (e) {
      if (!mounted) return;
      setState(() {
        _searchResults = const [];
        _error = e;
      });
    } on TransportException catch (e) {
      if (!mounted) return;
      setState(() {
        _searchResults = const [];
        _error = ApiError(
          code: 'platform.offline',
          module: 'platform',
          message: e.message,
        );
      });
    }
  }

  Future<void> _openThread(ConversationSummary conversation) async {
    await Navigator.of(context, rootNavigator: true).push(
      MaterialPageRoute<void>(
        builder: (context) => MessageThreadPage(
          apiClient: widget.apiClient,
          outbox: widget.outbox,
          currentUserId: widget.currentUserId,
          conversation: conversation,
          socket: widget.socket,
        ),
      ),
    );
    // Read state changed inside the thread; reconcile counts.
    _loadSilently();
  }

  Future<void> _toggleMute(ConversationSummary conversation) async {
    try {
      await _repo.updateConversation(
        conversation.id,
        isMuted: !conversation.isMuted,
      );
      await _loadSilently();
    } on ApiError catch (e) {
      if (mounted) {
        ScaffoldMessenger.of(
          context,
        ).showSnackBar(SnackBar(content: Text(e.message)));
      }
    }
  }

  Future<void> _toggleArchive(ConversationSummary conversation) async {
    try {
      await _repo.updateConversation(
        conversation.id,
        isArchived: !conversation.isArchived,
      );
      await _loadSilently();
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
    if (_loading) return ScreenStates.loading();
    if (_error != null && _result == null) {
      return ScreenStates.error(
        _error!,
        title: 'Could not load conversations',
        onRetry: _load,
      );
    }
    if (_result?.notImplemented == true) {
      return const SectionPlaceholder(
        title: 'Chat is not available yet',
        body:
            'The server reports conversations as not implemented. '
            'Chat will appear here once the backend serves it.',
        state: SectionState.notImplemented,
      );
    }
    final items = _result?.items ?? const [];
    return Column(
      children: [
        PageLargeTitle(widget.announcementsOnly ? 'Notices' : 'Messages'),
        Padding(
          padding: const EdgeInsets.fromLTRB(16, 16, 16, 0),
          child: TextField(
            decoration: const InputDecoration(
              hintText: 'Search messages',
              prefixIcon: Icon(CupertinoIcons.search),
            ),
            onSubmitted: _search,
            onChanged: (value) {
              if (value.isEmpty) {
                setState(() {
                  _searchQuery = '';
                  _searchResults = null;
                  _searching = false;
                });
              }
            },
          ),
        ),
        if (!widget.announcementsOnly)
          Padding(
            padding: const EdgeInsets.fromLTRB(16, 8, 16, 0),
            child: EditorialTabs(
              tabs: const ['All', 'Teachers', 'School'],
              selectedIndex: _tabIndex,
              onSelected: (index) {
                setState(() => _typeFilter = _tabFilters[index]);
                _load();
              },
            ),
          ),
        Padding(
          padding: const EdgeInsets.fromLTRB(16, 8, 16, 0),
          child: Row(
            children: [
              Expanded(
                child: Text(
                  _unread.totalUnread > 0
                      ? '${_unread.totalUnread} unread'
                      : 'All caught up',
                  style: SchoolType.caption.copyWith(
                    color: schoolColorsOf(context).textTextSecondary,
                    fontWeight: FontWeight.w500,
                  ),
                ),
              ),
              if (!widget.announcementsOnly)
                FilterChip(
                  avatar: Icon(
                    CupertinoIcons.archivebox,
                    size: 15,
                    color: _showArchived
                        ? schoolColorsOf(context).brandOnPrimary
                        : schoolColorsOf(context).textTextSecondary,
                  ),
                  label: const Text('Archived'),
                  selected: _showArchived,
                  onSelected: (value) {
                    setState(() => _showArchived = value);
                    _load();
                  },
                ),
            ],
          ),
        ),
        Expanded(
          child: _searching
              ? _searchBody()
              : items.isEmpty
              ? ScreenStates.empty(
                  title: widget.announcementsOnly
                      ? 'No notices yet'
                      : 'No conversations yet',
                  body: widget.announcementsOnly
                      ? 'Announcements from your institution will show up here.'
                      : 'Your conversations with teachers, parents, and staff will show up here.',
                )
              : RefreshIndicator(
                  onRefresh: _load,
                  child: ListView.separated(
                    padding: const EdgeInsets.fromLTRB(
                      SchoolSpacing.lg,
                      SchoolSpacing.sm,
                      SchoolSpacing.lg,
                      120,
                    ),
                    itemCount: items.length,
                    separatorBuilder: (_, _) =>
                        const SizedBox(height: SchoolSpacing.sm),
                    itemBuilder: (context, index) {
                      final item = items[index];
                      final unread = _unread.forConversation(item.id);
                      return _ConversationRow(
                        item: item,
                        unread: unread,
                        onTap: () => _openThread(item),
                        onLongPress: () => _showConversationActions(item),
                      );
                    },
                  ),
                ),
        ),
      ],
    );
  }

  Widget _searchBody() {
    final results = _searchResults;
    if (results == null) {
      return ScreenStates.loading();
    }
    if (results.isEmpty) {
      return ScreenStates.empty(
        title: 'No messages match “$_searchQuery”',
        body: 'Search covers only conversations you are a member of.',
      );
    }
    return ListView.separated(
      padding: const EdgeInsets.fromLTRB(
        SchoolSpacing.lg,
        SchoolSpacing.sm,
        SchoolSpacing.lg,
        120,
      ),
      itemCount: results.length,
      separatorBuilder: (_, _) => const SizedBox(height: SchoolSpacing.sm),
      itemBuilder: (context, index) {
        final message = results[index];
        final conversation = (_result?.items ?? const [])
            .where((c) => c.id == message.conversationId)
            .firstOrNull;
        return FeedCard(
          title: message.displayBody,
          subtitle: conversation?.displayTitle() ?? 'Conversation',
          onTap: conversation == null ? null : () => _openThread(conversation),
        );
      },
    );
  }

  void _showConversationActions(ConversationSummary conversation) {
    showModalBottomSheet<void>(
      context: context,
      builder: (context) => SafeArea(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            ListTile(
              leading: Icon(
                conversation.isMuted
                    ? CupertinoIcons.bell
                    : CupertinoIcons.bell_slash,
              ),
              title: Text(conversation.isMuted ? 'Unmute' : 'Mute'),
              onTap: () {
                Navigator.of(context).pop();
                _toggleMute(conversation);
              },
            ),
            ListTile(
              leading: const Icon(CupertinoIcons.archivebox),
              title: Text(conversation.isArchived ? 'Unarchive' : 'Archive'),
              onTap: () {
                Navigator.of(context).pop();
                _toggleArchive(conversation);
              },
            ),
          ],
        ),
      ),
    );
  }
}

const List<String> _monthNames = [
  'Jan',
  'Feb',
  'Mar',
  'Apr',
  'May',
  'Jun',
  'Jul',
  'Aug',
  'Sep',
  'Oct',
  'Nov',
  'Dec',
];

String _timeLabel(DateTime? at) {
  if (at == null) return '';
  final local = at.toLocal();
  final now = DateTime.now();
  final sameDay =
      local.year == now.year &&
      local.month == now.month &&
      local.day == now.day;
  if (sameDay) {
    final hh = local.hour.toString().padLeft(2, '0');
    final mm = local.minute.toString().padLeft(2, '0');
    return '$hh:$mm';
  }
  return '${local.day} ${_monthNames[local.month - 1]}';
}

/// One conversation: a 44pt avatar, the name and a muted preview, and
/// the time with the unread count on the right.
class _ConversationRow extends StatelessWidget {
  const _ConversationRow({
    required this.item,
    required this.unread,
    required this.onTap,
    required this.onLongPress,
  });

  final ConversationSummary item;
  final int unread;
  final VoidCallback onTap;
  final VoidCallback onLongPress;

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    final name = item.displayTitle();
    final preview = item.lastMessagePreview;
    return Pressable(
      onTap: onTap,
      onLongPress: onLongPress,
      semanticsLabel: unread > 0 ? '$name, $unread unread' : name,
      child: Container(
        padding: EdgeInsets.all(SchoolSpacing.lg),
        decoration: BoxDecoration(
          color: colors.surfaceSurface,
          borderRadius: BorderRadius.circular(SchoolRadius.card),
          border: skyEdge(context),
        ),
        child: Row(
          children: [
            InitialsAvatar(
              name: name,
              size: SchoolTouch.minTarget,
              semanticsLabel: name,
            ),
            SizedBox(width: SchoolSpacing.md),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    name,
                    style: SchoolType.body.copyWith(
                      color: colors.textTextPrimary,
                      fontWeight: FontWeight.w600,
                    ),
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                  ),
                  SizedBox(height: SchoolSpacing.xs),
                  Text(
                    preview ?? 'No messages yet',
                    style: SchoolType.caption.copyWith(
                      color: colors.textTextSecondary,
                    ),
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                  ),
                ],
              ),
            ),
            SizedBox(width: SchoolSpacing.sm),
            Column(
              crossAxisAlignment: CrossAxisAlignment.end,
              children: [
                Text(
                  _timeLabel(item.lastMessageAt),
                  style: SchoolType.caption.copyWith(
                    color: colors.textTextMuted,
                  ),
                ),
                SizedBox(height: SchoolSpacing.xs),
                if (unread > 0)
                  Container(
                    constraints: const BoxConstraints(
                      minWidth: SchoolSpacing.lg + SchoolSpacing.xs,
                      minHeight: SchoolSpacing.lg + SchoolSpacing.xs,
                    ),
                    padding: EdgeInsets.symmetric(horizontal: SchoolSpacing.sm),
                    decoration: BoxDecoration(
                      color: colors.brandPrimary,
                      borderRadius: BorderRadius.circular(SchoolRadius.pill),
                    ),
                    child: Center(
                      widthFactor: 1,
                      heightFactor: 1,
                      child: Text(
                        '$unread',
                        style: SchoolType.caption.copyWith(
                          color: colors.brandOnPrimary,
                          fontWeight: FontWeight.w600,
                        ),
                      ),
                    ),
                  )
                else if (item.isMuted)
                  Icon(
                    CupertinoIcons.bell_slash,
                    size: SchoolSpacing.lg,
                    color: colors.textTextMuted,
                  )
                else if (item.isArchived)
                  Icon(
                    CupertinoIcons.archivebox,
                    size: SchoolSpacing.lg,
                    color: colors.textTextMuted,
                  ),
              ],
            ),
          ],
        ),
      ),
    );
  }
}
