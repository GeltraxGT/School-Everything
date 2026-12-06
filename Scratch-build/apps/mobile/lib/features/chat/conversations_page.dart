import 'dart:async';

import 'package:flutter/material.dart';

import '../../core/errors/api_error.dart';
import '../../core/models/models.dart';
import '../../core/network/api_client.dart';
import '../../core/realtime/chat_socket.dart';
import '../../core/storage/outbox.dart';
import '../home/section_placeholder.dart';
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
    await Navigator.of(context).push(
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
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text(e.message)),
        );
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
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text(e.message)),
        );
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    if (_loading) return const Center(child: CircularProgressIndicator());
    if (_error != null && _result == null) {
      return SectionPlaceholder(
        title: 'Could not load conversations',
        body: _error!.message,
        state: _error!.code == 'platform.offline'
            ? SectionState.offline
            : _error!.isForbidden
                ? SectionState.error
                : SectionState.error,
        onRetry: _load,
      );
    }
    if (_result?.notImplemented == true) {
      return const SectionPlaceholder(
        title: 'Chat is not available yet',
        body: 'The server reports conversations as not implemented. '
            'Chat will appear here once the backend serves it.',
        state: SectionState.notImplemented,
      );
    }
    final items = _result?.items ?? const [];
    return Column(
      children: [
        Padding(
          padding: const EdgeInsets.fromLTRB(16, 12, 16, 4),
          child: TextField(
            decoration: const InputDecoration(
              hintText: 'Search messages',
              prefixIcon: Icon(Icons.search_outlined),
              border: OutlineInputBorder(),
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
          SingleChildScrollView(
            scrollDirection: Axis.horizontal,
            padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 4),
            child: Row(
              children: [
                for (final entry in const <(String?, String)>[
                  (null, 'All'),
                  ('direct', 'Direct'),
                  ('group', 'Groups'),
                  ('class', 'Class'),
                  ('teacher_parent', 'Teacher–parent'),
                  ('announcement', 'Notices'),
                ])
                  Padding(
                    padding: const EdgeInsets.only(right: 8),
                    child: ChoiceChip(
                      label: Text(entry.$2),
                      selected: _typeFilter == entry.$1,
                      onSelected: (_) {
                        setState(() => _typeFilter = entry.$1);
                        _load();
                      },
                    ),
                  ),
                FilterChip(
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
        if (_unread.totalUnread > 0)
          Padding(
            padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 4),
            child: Align(
              alignment: Alignment.centerLeft,
              child: Text(
                '${_unread.totalUnread} unread message(s)',
                style: Theme.of(context).textTheme.bodySmall,
              ),
            ),
          ),
        Expanded(
          child: _searching
              ? _searchBody()
              : items.isEmpty
                  ? SectionPlaceholder(
                      title: widget.announcementsOnly
                          ? 'No notices yet'
                          : 'No conversations yet',
                      body: widget.announcementsOnly
                          ? 'Announcements from your institution will show up here.'
                          : 'Your conversations with teachers, parents, and staff will show up here.',
                      state: SectionState.empty,
                    )
                  : RefreshIndicator(
                      onRefresh: _load,
                      child: ListView.separated(
                        padding: const EdgeInsets.all(16),
                        itemCount: items.length,
                        separatorBuilder: (_, _) =>
                            const SizedBox(height: 8),
                        itemBuilder: (context, index) {
                          final item = items[index];
                          final unread = _unread.forConversation(item.id);
                          return Card(
                            child: ListTile(
                              leading: item.isMuted
                                  ? const Icon(Icons.volume_off_outlined)
                                  : null,
                              title: Text(item.displayTitle()),
                              subtitle: item.lastMessagePreview == null
                                  ? Text(
                                      'No messages yet',
                                      style: Theme.of(context)
                                          .textTheme
                                          .bodySmall,
                                    )
                                  : Text(item.lastMessagePreview!),
                              trailing: unread > 0
                                  ? CircleAvatar(
                                      radius: 11,
                                      child: Text('$unread'),
                                    )
                                  : item.isArchived
                                      ? const Icon(Icons.archive_outlined)
                                      : null,
                              onTap: () => _openThread(item),
                              onLongPress: () => _showConversationActions(item),
                            ),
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
      return const Center(child: CircularProgressIndicator());
    }
    if (results.isEmpty) {
      return SectionPlaceholder(
        title: 'No messages match “$_searchQuery”',
        body: 'Search covers only conversations you are a member of.',
        state: SectionState.empty,
      );
    }
    return ListView.separated(
      padding: const EdgeInsets.all(16),
      itemCount: results.length,
      separatorBuilder: (_, _) => const SizedBox(height: 8),
      itemBuilder: (context, index) {
        final message = results[index];
        final conversation = (_result?.items ?? const [])
            .where((c) => c.id == message.conversationId)
            .firstOrNull;
        return Card(
          child: ListTile(
            title: Text(message.displayBody),
            subtitle: Text(conversation?.displayTitle() ?? 'Conversation'),
            onTap: conversation == null
                ? null
                : () => _openThread(conversation),
          ),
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
                    ? Icons.volume_up_outlined
                    : Icons.volume_off_outlined,
              ),
              title: Text(conversation.isMuted ? 'Unmute' : 'Mute'),
              onTap: () {
                Navigator.of(context).pop();
                _toggleMute(conversation);
              },
            ),
            ListTile(
              leading: const Icon(Icons.archive_outlined),
              title: Text(
                conversation.isArchived ? 'Unarchive' : 'Archive',
              ),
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
