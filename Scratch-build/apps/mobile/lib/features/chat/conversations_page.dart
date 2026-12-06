import 'package:flutter/material.dart';

import '../../core/errors/api_error.dart';
import '../../core/network/api_client.dart';
import '../home/section_placeholder.dart';
import 'conversations_repository.dart';

/// Conversation list page.
///
/// Chat history comes from the server, never from the socket alone:
/// on reconnect the app re-fetches this list and the missed
/// messages behind it. While the endpoint is a 501 stub in the
/// contract, the page shows the not-implemented state. There is no
/// composer here yet: the send endpoint does not exist, and a
/// composer that pretended to send would violate ADR-013.
class ConversationsPage extends StatefulWidget {
  const ConversationsPage({super.key, required this.apiClient});

  final ApiClient apiClient;

  @override
  State<ConversationsPage> createState() => _ConversationsPageState();
}

class _ConversationsPageState extends State<ConversationsPage> {
  late final ConversationsRepository _repo;
  ConversationsResult? _result;
  ApiError? _error;
  bool _loading = true;

  @override
  void initState() {
    super.initState();
    _repo = ConversationsRepository(apiClient: widget.apiClient);
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final result = await _repo.fetchConversations();
      if (!mounted) return;
      setState(() {
        _result = result;
        _loading = false;
      });
    } on ApiError catch (e) {
      if (!mounted) return;
      setState(() {
        _error = e;
        _loading = false;
      });
    } on TransportException catch (e) {
      if (!mounted) return;
      setState(() {
        _error = ApiError(code: 'platform.offline', module: 'platform', message: e.message);
        _loading = false;
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    if (_loading) return const Center(child: CircularProgressIndicator());
    if (_error != null) {
      return SectionPlaceholder(
        title: 'Could not load conversations',
        body: _error!.message,
        state: _error!.code == 'platform.offline'
            ? SectionState.offline
            : SectionState.error,
        onRetry: _load,
      );
    }
    if (_result?.notImplemented == true) {
      return const SectionPlaceholder(
        title: 'Chat is coming',
        body: 'Conversations are planned for Phase 3 and the server '
            'does not serve them yet. Chat will appear here once the '
            'backend lands it, with history from the server.',
        state: SectionState.notImplemented,
      );
    }
    final items = _result?.items ?? const [];
    if (items.isEmpty) {
      return const SectionPlaceholder(
        title: 'No conversations yet',
        body: 'Your conversations with teachers, parents, and staff will show up here.',
        state: SectionState.empty,
      );
    }
    return RefreshIndicator(
      onRefresh: _load,
      child: ListView.separated(
        padding: const EdgeInsets.all(16),
        itemCount: items.length,
        separatorBuilder: (_, _) => const SizedBox(height: 8),
        itemBuilder: (context, index) {
          final item = items[index];
          return Card(
            child: ListTile(
              title: Text(item.title),
              subtitle: item.lastMessagePreview == null
                  ? null
                  : Text(item.lastMessagePreview!),
              trailing: item.unreadCount > 0
                  ? CircleAvatar(
                      radius: 11,
                      child: Text('${item.unreadCount}'),
                    )
                  : null,
            ),
          );
        },
      ),
    );
  }
}
