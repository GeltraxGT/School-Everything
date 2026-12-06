import 'package:flutter/material.dart';

import '../../core/errors/api_error.dart';
import '../../core/network/api_client.dart';
import '../home/section_placeholder.dart';
import 'inbox_repository.dart';

/// Notification inbox page.
///
/// The inbox is the source of truth push reconciles against: push
/// delivery is not guaranteed, so on reconnect the app re-fetches
/// this list instead of trusting what arrived. While the endpoint
/// is a 501 stub in the contract, the page shows the
/// not-implemented state and a retry, not a fake empty inbox.
class InboxPage extends StatefulWidget {
  const InboxPage({super.key, required this.apiClient});

  final ApiClient apiClient;

  @override
  State<InboxPage> createState() => _InboxPageState();
}

class _InboxPageState extends State<InboxPage> {
  late final InboxRepository _repo;
  InboxResult? _result;
  ApiError? _error;
  bool _loading = true;

  @override
  void initState() {
    super.initState();
    _repo = InboxRepository(apiClient: widget.apiClient);
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final result = await _repo.fetchInbox();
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
        title: 'Could not load notifications',
        body: _error!.message,
        state: _error!.code == 'platform.offline'
            ? SectionState.offline
            : SectionState.error,
        onRetry: _load,
      );
    }
    if (_result?.notImplemented == true) {
      return const SectionPlaceholder(
        title: 'Notifications are coming',
        body: 'The notification inbox is planned for Phase 3 and the '
            'server does not serve it yet. Nothing here is hidden: '
            'the inbox will appear once the backend lands it.',
        state: SectionState.notImplemented,
      );
    }
    final items = _result?.items ?? const [];
    if (items.isEmpty) {
      return const SectionPlaceholder(
        title: 'No notifications',
        body: 'When your institution sends you a notice, it will show up here.',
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
              subtitle: Text(item.body),
              trailing: item.isRead
                  ? null
                  : const Icon(Icons.circle, size: 10),
            ),
          );
        },
      ),
    );
  }
}
