import 'package:flutter/material.dart';

import '../../core/auth/auth_state.dart';
import '../../core/network/api_client.dart';
import '../../core/network/connectivity_monitor.dart';
import '../chat/conversations_page.dart';
import '../notifications/inbox_page.dart';
import 'section_placeholder.dart';

/// Home shell and navigation skeleton.
///
/// Tabs are role-shaped, not role-enforced. A family audience
/// (student / parent / guardian) gets the learner tabs; a staff
/// audience (teacher, administrator, warden, and the rest of the
/// spec §3 presets) gets the operational tabs. The server decides
/// what data each tab may load; the shell only decides which tabs
/// to show. Feature units build each tab on this skeleton.
///
/// Deep links land here through [initialDeepLink]: the shell picks
/// the matching tab, and detail links are handed to the tab page.
class HomeShell extends StatefulWidget {
  const HomeShell({
    super.key,
    required this.auth,
    required this.apiClient,
    required this.connectivity,
    this.initialTab = 0,
  });

  final AuthController auth;
  final ApiClient apiClient;
  final ConnectivityMonitor connectivity;
  final int initialTab;

  @override
  State<HomeShell> createState() => _HomeShellState();
}

class _HomeShellState extends State<HomeShell> {
  late int _index;
  late final List<_Tab> _tabs;

  @override
  void initState() {
    super.initState();
    final audience = widget.auth.me == null
        ? HomeAudience.family
        : audienceFor(widget.auth.me!);
    _tabs = audience == HomeAudience.staff ? _staffTabs() : _familyTabs();
    _index = widget.initialTab.clamp(0, _tabs.length - 1);
  }

  List<_Tab> _familyTabs() => [
        _Tab(
          label: 'Home',
          icon: Icons.home_outlined,
          page: SectionPlaceholder(
            title: 'Home',
            body: 'Your day at a glance. Timetable, notices, and '
                'upcoming work land here in the next unit.',
          ),
        ),
        _Tab(
          label: 'Timetable',
          icon: Icons.calendar_today_outlined,
          page: const SectionPlaceholder(
            title: 'Timetable',
            body: 'Classes, rooms, and teachers for today and the week.',
            state: SectionState.notImplemented,
          ),
        ),
        _Tab(
          label: 'Attendance',
          icon: Icons.check_circle_outlined,
          page: const SectionPlaceholder(
            title: 'Attendance',
            body: 'Your attendance record by subject and term.',
            state: SectionState.notImplemented,
          ),
        ),
        _Tab(
          label: 'Results',
          icon: Icons.grade_outlined,
          page: const SectionPlaceholder(
            title: 'Results',
            body: 'Marks, report cards, and transcripts.',
            state: SectionState.notImplemented,
          ),
        ),
        _Tab(
          label: 'Chat',
          icon: Icons.chat_bubble_outlined,
          page: ConversationsPage(apiClient: widget.apiClient),
        ),
        _Tab(
          label: 'Alerts',
          icon: Icons.notifications_outlined,
          page: InboxPage(apiClient: widget.apiClient),
        ),
      ];

  List<_Tab> _staffTabs() => [
        _Tab(
          label: 'Home',
          icon: Icons.home_outlined,
          page: SectionPlaceholder(
            title: 'Home',
            body: 'Your classes, pending attendance, and notices.',
          ),
        ),
        _Tab(
          label: 'Attendance',
          icon: Icons.check_circle_outlined,
          page: const SectionPlaceholder(
            title: 'Attendance',
            body: 'Mark attendance for your assigned sessions.',
            state: SectionState.notImplemented,
          ),
        ),
        _Tab(
          label: 'Timetable',
          icon: Icons.calendar_today_outlined,
          page: const SectionPlaceholder(
            title: 'Timetable',
            body: 'Your teaching timetable and room changes.',
            state: SectionState.notImplemented,
          ),
        ),
        _Tab(
          label: 'Chat',
          icon: Icons.chat_bubble_outlined,
          page: ConversationsPage(apiClient: widget.apiClient),
        ),
        _Tab(
          label: 'Alerts',
          icon: Icons.notifications_outlined,
          page: InboxPage(apiClient: widget.apiClient),
        ),
      ];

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
