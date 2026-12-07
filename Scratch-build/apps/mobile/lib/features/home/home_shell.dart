import 'dart:async';

import 'package:flutter/material.dart';

import '../../core/auth/auth_state.dart';
import '../../core/auth/biometric_unlock.dart';
import '../../core/network/api_client.dart';
import '../../core/network/connectivity_monitor.dart';
import '../../core/notifications/deep_links.dart';
import '../../core/notifications/notification_service.dart';
import '../../core/realtime/chat_socket.dart';
import '../../core/storage/outbox.dart';
import '../academics/attendance_page.dart';
import '../campus/campus_page.dart';
import 'dashboard_page.dart';
import '../finance/analytics_dashboard_page.dart';
import '../academics/fees_page.dart';
import '../academics/results_page.dart';
import '../academics/timetable_page.dart';
import '../chat/conversations_page.dart';
import '../notifications/inbox_page.dart';
import '../staff/approvals_page.dart';
import '../staff/attendance_marking_page.dart';
import '../staff/staff_dashboard_page.dart';

/// Home shell and navigation.
///
/// Tabs are role-shaped, not role-enforced. A family audience
/// (student / parent / guardian) gets the learner tabs; a staff
/// audience (teacher, administrator, warden, and the rest of the
/// spec §3 presets) gets the operational tabs. The server decides
/// what data each tab may load; the shell only decides which tabs
/// to show. Feature units build each tab on this skeleton.
///
/// The shell owns the one shared realtime socket: it connects on
/// entry (the socket resumes from its last event id after a drop)
/// and hands it to the chat pages. Deep links land here through
/// [deepLink]: the shell picks the matching tab, and detail links
/// rebuild the target tab so it opens the conversation or
/// notification.
class HomeShell extends StatefulWidget {
  const HomeShell({
    super.key,
    required this.auth,
    required this.apiClient,
    required this.connectivity,
    required this.outbox,
    required this.biometric,
    this.notificationService,
    this.initialTab = 0,
    this.deepLink,
  });

  final AuthController auth;
  final ApiClient apiClient;
  final ConnectivityMonitor connectivity;
  final Outbox outbox;
  final BiometricUnlock biometric;
  final NotificationService? notificationService;
  final int initialTab;
  final DeepLink? deepLink;

  @override
  State<HomeShell> createState() => _HomeShellState();
}

class _HomeShellState extends State<HomeShell> {
  late int _index;
  late final ChatSocket _socket;
  String? _openConversationId;
  String? _openNotificationId;
  Key _chatKey = UniqueKey();
  Key _inboxKey = UniqueKey();

  @override
  void initState() {
    super.initState();
    final audience = widget.auth.me == null
        ? HomeAudience.family
        : audienceFor(widget.auth.me!);
    _socket = RealChatSocket(apiClient: widget.apiClient);
    _audience = audience;
    _index = widget.initialTab.clamp(0, _tabCount - 1);
    _applyDeepLink(widget.deepLink);
    // Connect lazily: a failed connect retries inside the socket
    // with backoff; a missing session cookie means the auth layer
    // has not finished, and the socket stays disconnected until
    // the next explicit connect.
    unawaited(_socket.connect());
  }

  late final HomeAudience _audience;

  /// Tabs are built on every build, not once in initState: deep
  /// links change [_openConversationId] / [_chatKey] after entry,
  /// and the rebuilt tab must see the new values. State is
  /// preserved across rebuilds because the pages keep stable
  /// keys; only a deep link swaps in a fresh key.
  List<_Tab> get _tabs =>
      _audience == HomeAudience.staff ? _staffTabs() : _familyTabs();

  int get _tabCount => _audience == HomeAudience.staff ? 8 : 8;

  @override
  void didUpdateWidget(HomeShell oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (widget.deepLink != oldWidget.deepLink && widget.deepLink != null) {
      _applyDeepLink(widget.deepLink);
    }
  }

  void _applyDeepLink(DeepLink? link) {
    if (link == null) return;
    final chatIndex = _tabs.indexWhere((t) => t.label == 'Chat');
    final alertsIndex = _tabs.indexWhere((t) => t.label == 'Alerts');
    switch (link.kind) {
      case DeepLinkKind.chat:
        if (chatIndex >= 0) _index = chatIndex;
      case DeepLinkKind.conversation:
        if (chatIndex >= 0) {
          _index = chatIndex;
          _openConversationId = link.id;
          _chatKey = UniqueKey();
        }
      case DeepLinkKind.notifications:
        if (alertsIndex >= 0) _index = alertsIndex;
      case DeepLinkKind.notificationDetail:
        if (alertsIndex >= 0) {
          _index = alertsIndex;
          _openNotificationId = link.id;
          _inboxKey = UniqueKey();
        }
      case DeepLinkKind.timetable:
        final i = _tabs.indexWhere((t) => t.label == 'Timetable');
        if (i >= 0) _index = i;
      case DeepLinkKind.attendance:
        final i = _tabs.indexWhere((t) => t.label == 'Attendance');
        if (i >= 0) _index = i;
      case DeepLinkKind.results:
        final i = _tabs.indexWhere((t) => t.label == 'Results');
        if (i >= 0) _index = i;
      case DeepLinkKind.fees:
        final i = _tabs.indexWhere((t) => t.label == 'Fees');
        if (i >= 0) _index = i;
      case DeepLinkKind.profile:
        WidgetsBinding.instance.addPostFrameCallback((_) {
          if (mounted) Navigator.of(context).pushNamed('/profile');
        });
      case DeepLinkKind.home:
      case DeepLinkKind.unknown:
        break;
    }
  }

  String get _currentUserId => widget.auth.me?.user.id ?? '';

  List<_Tab> _familyTabs() => [
        _Tab(
          label: 'Home',
          icon: Icons.home_outlined,
          page: DashboardPage(
            apiClient: widget.apiClient,
            currentUserId: _currentUserId,
          ),
        ),
        _Tab(
          label: 'Timetable',
          icon: Icons.calendar_today_outlined,
          page: TimetablePage(apiClient: widget.apiClient),
        ),
        _Tab(
          label: 'Attendance',
          icon: Icons.check_circle_outlined,
          page: AttendancePage(apiClient: widget.apiClient),
        ),
        _Tab(
          label: 'Results',
          icon: Icons.grade_outlined,
          page: ResultsPage(apiClient: widget.apiClient),
        ),
        _Tab(
          label: 'Fees',
          icon: Icons.receipt_long_outlined,
          page: FeesPage(apiClient: widget.apiClient),
        ),
        _Tab(
          label: 'Campus',
          icon: Icons.school_outlined,
          page: CampusPage(apiClient: widget.apiClient),
        ),
        _Tab(
          label: 'Chat',
          icon: Icons.chat_bubble_outlined,
          page: ConversationsPage(
            key: _chatKey,
            apiClient: widget.apiClient,
            outbox: widget.outbox,
            currentUserId: _currentUserId,
            socket: _socket,
            initialConversationId: _openConversationId,
          ),
        ),
        _Tab(
          label: 'Alerts',
          icon: Icons.notifications_outlined,
          page: InboxPage(
            key: _inboxKey,
            apiClient: widget.apiClient,
            notificationService: widget.notificationService,
            biometric: widget.biometric,
            initialNotificationId: _openNotificationId,
            onOpenConversation: (conversationId) {
              setState(() {
                final chatIndex =
                    _tabs.indexWhere((t) => t.label == 'Chat');
                if (chatIndex >= 0) {
                  _index = chatIndex;
                  _openConversationId = conversationId;
                  _chatKey = UniqueKey();
                }
              });
            },
          ),
        ),
      ];

  List<_Tab> _staffTabs() => [
        _Tab(
          label: 'Home',
          icon: Icons.home_outlined,
          page: StaffDashboardPage(apiClient: widget.apiClient),
        ),
        _Tab(
          label: 'Attendance',
          icon: Icons.check_circle_outlined,
          page: AttendanceMarkingPage(
            apiClient: widget.apiClient,
            biometric: widget.biometric,
          ),
        ),
        _Tab(
          label: 'Timetable',
          icon: Icons.calendar_today_outlined,
          page: TimetablePage(apiClient: widget.apiClient),
        ),
        _Tab(
          label: 'Approvals',
          icon: Icons.fact_check_outlined,
          page: ApprovalsPage(
            apiClient: widget.apiClient,
            biometric: widget.biometric,
          ),
        ),
        _Tab(
          label: 'Analytics',
          icon: Icons.insights_outlined,
          page: AnalyticsDashboardPage(apiClient: widget.apiClient),
        ),
        _Tab(
          label: 'Campus',
          icon: Icons.school_outlined,
          page: CampusPage(apiClient: widget.apiClient),
        ),
        _Tab(
          label: 'Chat',
          icon: Icons.chat_bubble_outlined,
          page: ConversationsPage(
            key: _chatKey,
            apiClient: widget.apiClient,
            outbox: widget.outbox,
            currentUserId: _currentUserId,
            socket: _socket,
            initialConversationId: _openConversationId,
          ),
        ),
        _Tab(
          label: 'Alerts',
          icon: Icons.notifications_outlined,
          page: InboxPage(
            key: _inboxKey,
            apiClient: widget.apiClient,
            notificationService: widget.notificationService,
            biometric: widget.biometric,
            initialNotificationId: _openNotificationId,
            onOpenConversation: (conversationId) {
              setState(() {
                final chatIndex =
                    _tabs.indexWhere((t) => t.label == 'Chat');
                if (chatIndex >= 0) {
                  _index = chatIndex;
                  _openConversationId = conversationId;
                  _chatKey = UniqueKey();
                }
              });
            },
          ),
        ),
      ];

  @override
  void dispose() {
    _socket.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final me = widget.auth.me;
    final name = me?.user.displayName.isNotEmpty == true
        ? me!.user.displayName
        : (me?.user.email ?? '');
    return Scaffold(
      appBar: AppBar(
        title: Text(name.isEmpty ? 'School Platform' : name),
        actions: [
          IconButton(
            icon: const Icon(Icons.person_outlined),
            tooltip: 'Profile and security',
            onPressed: () => Navigator.of(context).pushNamed('/profile'),
          ),
        ],
      ),
      body: Column(
        children: [
          StreamBuilder<bool>(
            stream: widget.connectivity.onConnectivityChanged,
            initialData: widget.connectivity.isOnline,
            builder: (context, snapshot) {
              if (snapshot.data == true) return const SizedBox.shrink();
              return Container(
                width: double.infinity,
                padding: const EdgeInsets.symmetric(vertical: 8, horizontal: 16),
                color: Theme.of(context).colorScheme.errorContainer,
                child: const Text(
                  'You are offline. Changes will be queued and sent when you reconnect.',
                  textAlign: TextAlign.center,
                ),
              );
            },
          ),
          Expanded(child: _tabs[_index].page),
        ],
      ),
      bottomNavigationBar: NavigationBar(
        selectedIndex: _index,
        onDestinationSelected: (i) => setState(() => _index = i),
        destinations: [
          for (final tab in _tabs)
            NavigationDestination(icon: Icon(tab.icon), label: tab.label),
        ],
      ),
    );
  }
}

class _Tab {
  const _Tab({required this.label, required this.icon, required this.page});

  final String label;
  final IconData icon;
  final Widget page;
}
