import 'package:flutter/cupertino.dart' show CupertinoIcons;
import 'package:flutter/material.dart';

import '../../core/auth/biometric_unlock.dart';
import '../../core/errors/api_error.dart';
import '../../core/models/models.dart';
import '../../core/network/api_client.dart';
import '../../core/notifications/notification_service.dart';
import '../../core/ui/illustrations.dart';
import '../../core/ui/ui.dart';
import '../../theme/app_theme.dart';
import '../home/section_placeholder.dart';
import '../home/screen_states.dart';
import 'inbox_repository.dart';
import 'preferences_page.dart';

/// Notification inbox page.
///
/// The inbox is the source of truth push reconciles against: push
/// delivery is not guaranteed, so on reconnect the app re-fetches
/// this list instead of trusting what arrived. Tapping a
/// notification marks it read and opens its deep-link target when
/// one exists (conversation, result, or announcement). The
/// preferences page (quiet hours, per-category opt-outs, device
/// registration) is one tap away.
class InboxPage extends StatefulWidget {
  const InboxPage({
    super.key,
    required this.apiClient,
    this.initialNotificationId,
    this.onOpenConversation,
    this.notificationService,
    this.biometric,
  });

  final ApiClient apiClient;

  /// Deep link target: highlight and open this notification once
  /// the inbox loads.
  final String? initialNotificationId;

  /// Called with a conversation id when a notification's
  /// deep link points at a conversation. The shell navigates.
  final void Function(String conversationId)? onOpenConversation;

  /// Passed through to the preferences page for device
  /// registration. Null means the page reports no push token.
  final NotificationService? notificationService;

  /// Passed through to the preferences page for the step-up on
  /// device revoke.
  final BiometricUnlock? biometric;

  @override
  State<InboxPage> createState() => _InboxPageState();
}

class _InboxPageState extends State<InboxPage> {
  late final InboxRepository _repo;
  InboxResult? _result;
  ApiError? _error;
  bool _loading = true;
  bool _openedInitial = false;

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
      _maybeOpenInitial();
    } on ApiError catch (e) {
      if (!mounted) return;
      setState(() {
        _error = e;
        _loading = false;
      });
    } on TransportException catch (e) {
      if (!mounted) return;
      setState(() {
        _error = ApiError(
          code: 'platform.offline',
          module: 'platform',
          message: e.message,
        );
        _loading = false;
      });
    }
  }

  void _maybeOpenInitial() {
    final target = widget.initialNotificationId;
    if (target == null || _openedInitial) return;
    final match = (_result?.items ?? const [])
        .where((item) => item.id == target)
        .firstOrNull;
    if (match == null) return;
    _openedInitial = true;
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted) _openNotification(match);
    });
  }

  Future<void> _openNotification(NotificationItem item) async {
    try {
      final read = await _repo.markRead(item.id);
      if (!mounted) return;
      setState(() {
        _result = InboxResult(
          items: (_result?.items ?? const [])
              .map((i) => i.id == read.id ? read : i)
              .toList(growable: false),
        );
      });
    } on ApiError catch (e) {
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text(e.message)),
        );
      }
      return;
    }
    if (!mounted) return;
    final deepLink = item.deepLink;
    if (deepLink != null && deepLink.contains('/chat/')) {
      final conversationId = deepLink.split('/chat/').last.split('/').first;
      widget.onOpenConversation?.call(conversationId);
      return;
    }
    await showDialog<void>(
      context: context,
      builder: (context) => AlertDialog(
        title: Text(item.title),
        content: Text(item.body),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(context).pop(),
            child: const Text('Close'),
          ),
        ],
      ),
    );
  }

  Future<void> _markAllRead() async {
    try {
      await _repo.markAllRead();
      await _load();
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
    if (_loading) return ScreenStates.loading();
    if (_error != null) {
      return ScreenStates.error(
        _error!,
        title: 'Could not load notifications',
        onRetry: _load,
      );
    }
    if (_result?.notImplemented == true) {
      return const SectionPlaceholder(
        title: 'Notifications are not available yet',
        body: 'The server reports the inbox as not implemented. '
            'Nothing here is hidden: the inbox will appear once the '
            'backend serves it.',
        state: SectionState.notImplemented,
      );
    }
    final items = _result?.items ?? const [];
    final unread = _repo.unreadCount(items);
    return Column(
      children: [
        Padding(
          padding: const EdgeInsets.fromLTRB(16, 12, 16, 4),
          child: Row(
            children: [
              Text(
                unread > 0
                    ? '$unread unread'
                    : 'All caught up',
                style: Theme.of(context).textTheme.bodySmall,
              ),
              const Spacer(),
              if (unread > 0)
                TextButton(
                  onPressed: _markAllRead,
                  child: const Text('Mark all read'),
                ),
              IconButton(
                icon: const Icon(CupertinoIcons.gear),
                tooltip: 'Notification preferences',
                onPressed: () => Navigator.of(context).push(
                  MaterialPageRoute<void>(
                    builder: (context) => NotificationPreferencesPage(
                      apiClient: widget.apiClient,
                      notificationService: widget.notificationService,
                      biometric: widget.biometric,
                    ),
                  ),
                ),
              ),
            ],
          ),
        ),
        Expanded(
          child: items.isEmpty
              ? ScreenStates.empty(
                  title: 'No notifications',
                  body: 'When your institution sends you a notice, it will show up here.',
                )
              : RefreshIndicator(
                  onRefresh: _load,
                  child: ListView.separated(
                    padding: const EdgeInsets.all(SchoolSpacing.lg),
                    itemCount: items.length,
                    separatorBuilder: (_, _) =>
                        const SizedBox(height: SchoolSpacing.md),
                    itemBuilder: (context, index) {
                      final item = items[index];
                      if (index == 0) {
                        // The newest notice leads as a hero (phoneUI ref 10).
                        final banner =
                            SchoolIllustrations.heroBannerForNotice(item.title);
                        return HeroPromoCard(
                          eyebrow: item.category ?? 'Notice',
                          headline: item.title,
                          linkLabel: 'Read',
                          trailingImage: banner == null
                              ? null
                              : SchoolIllustrations.image(
                                  banner,
                                  semanticsLabel: item.category ?? 'Notice',
                                ),
                          onTap: () => _openNotification(item),
                        );
                      }
                      return FeedCard(
                        title: item.title,
                        subtitle: item.body,
                        linkLabel: 'Read',
                        onTap: () => _openNotification(item),
                      );
                    },
                  ),
                ),
        ),
      ],
    );
  }
}
