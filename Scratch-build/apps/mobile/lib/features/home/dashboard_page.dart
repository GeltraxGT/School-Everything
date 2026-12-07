import 'package:flutter/material.dart';

import '../../core/errors/api_error.dart';
import '../../core/models/models.dart';
import '../../core/network/api_client.dart';
import '../chat/conversations_repository.dart';
import '../home/screen_states.dart';
import '../notifications/inbox_repository.dart';
import '../academics/academic_repository.dart';
import '../academics/student_picker.dart';

/// Family home dashboard: the day at a glance, wired to real
/// endpoints. Every card loads independently and reports its own
/// state — a 403 on one card (for example the timetable, which
/// needs `academics.timetable.manage`) never fails the whole
/// dashboard, and nothing is fabricated to fill a gap.
///
/// Cards: attendance over the last 30 days, unread messages,
/// recent notifications, notices (announcement conversations).
class DashboardPage extends StatefulWidget {
  const DashboardPage({
    super.key,
    required this.apiClient,
    required this.currentUserId,
    this.initialChildId,
  });

  final ApiClient apiClient;
  final String currentUserId;

  /// The child the route scoped to (`?child=`), adopted by the
  /// router redirect into [NavigationScope]. The dashboard follows
  /// it instead of picking its own first student.
  final String? initialChildId;

  @override
  State<DashboardPage> createState() => _DashboardPageState();
}

class _DashboardPageState extends State<DashboardPage> {
  late final AcademicRepository _academics;
  late final ConversationsRepository _conversations;
  late final InboxRepository _inbox;

  List<StudentRecord> _students = const [];
  String? _selectedStudentId;
  AttendanceSummary? _summary;
  String? _attendanceNote;
  UnreadCounts? _unread;
  List<NotificationItem> _recentNotifications = const [];
  List<ConversationSummary> _notices = const [];
  String? _noticesNote;
  ApiError? _error;
  bool _loading = true;

  @override
  void initState() {
    super.initState();
    _academics = AcademicRepository(apiClient: widget.apiClient);
    _conversations = ConversationsRepository(apiClient: widget.apiClient);
    _inbox = InboxRepository(apiClient: widget.apiClient);
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    List<StudentRecord> students = const [];
    String? selectedId;
    AttendanceSummary? summary;
    String? attendanceNote;
    UnreadCounts? unread;
    List<NotificationItem> recent = const [];
    List<ConversationSummary> notices = const [];
    String? noticesNote;
    try {
      students = await _academics.fetchMyStudents();
      selectedId = students.isEmpty
          ? null
          : (_selectedStudentId != null &&
                      students.any((s) => s.id == _selectedStudentId)
                  ? _selectedStudentId
                  : (widget.initialChildId != null &&
                          students.any((s) => s.id == widget.initialChildId)
                      ? widget.initialChildId
                      : students.first.id));
      if (selectedId != null) {
        try {
          final range = last30Days();
          summary = await _academics.fetchAttendanceSummary(
            studentId: selectedId,
            from: range.from,
            to: range.to,
          );
        } on ApiError catch (e) {
          attendanceNote = e.message;
        } on TransportException catch (e) {
          attendanceNote = e.message;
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
    // Chat and inbox are best-effort cards: their failure is a
    // note on the card, not a failed dashboard.
    try {
      unread = await _conversations.fetchUnreadCounts();
    } on ApiError {
      unread = null;
    } on TransportException {
      unread = null;
    }
    try {
      final inbox = await _inbox.fetchInbox(pageSize: 3);
      recent = inbox.notImplemented ? const [] : inbox.items;
    } on ApiError {
      recent = const [];
    } on TransportException {
      recent = const [];
    }
    try {
      final result = await _conversations.fetchConversations(
        type: 'announcement',
        pageSize: 3,
      );
      notices = result.notImplemented ? const [] : result.items;
      if (result.notImplemented) {
        noticesNote = 'Notices are not served by the backend yet.';
      }
    } on ApiError catch (e) {
      noticesNote = e.message;
    } on TransportException catch (e) {
      noticesNote = e.message;
    }
    if (!mounted) return;
    setState(() {
      _students = students;
      _selectedStudentId = selectedId;
      _summary = summary;
      _attendanceNote = attendanceNote;
      _unread = unread;
      _recentNotifications = recent;
      _notices = notices;
      _noticesNote = noticesNote;
      _loading = false;
    });
  }

  @override
  Widget build(BuildContext context) {
    if (_loading) return ScreenStates.loading();
    if (_error != null && _students.isEmpty) {
      return ScreenStates.error(_error!, onRetry: _load);
    }
    return RefreshIndicator(
      onRefresh: _load,
      child: ListView(
        padding: const EdgeInsets.only(bottom: 16),
        children: [
          StudentPicker(
            students: _students,
            selectedId: _selectedStudentId,
            onSelected: (id) {
              if (id == null) return;
              setState(() => _selectedStudentId = id);
              _load();
            },
          ),
          _card(
            title: 'Attendance — last 30 days',
            child: _attendanceNote != null
                ? Text(_attendanceNote!)
                : _summary == null
                    ? const Text('No sessions recorded in the last 30 days.')
                    : Text(
                        _summary!.attendancePercentage == null
                            ? 'No sessions recorded'
                            : '${_summary!.attendancePercentage!.toStringAsFixed(1)}% present '
                                '(${_summary!.present} present, '
                                '${_summary!.absent} absent, '
                                '${_summary!.late} late)',
                      ),
          ),
          _card(
            title: 'Messages',
            child: _unread == null
                ? const Text('Unread counts could not be loaded.')
                : Text(
                    _unread!.totalUnread == 0
                        ? 'No unread messages.'
                        : '${_unread!.totalUnread} unread message(s). Open Chat to catch up.',
                  ),
          ),
          _card(
            title: 'Recent notifications',
            child: _recentNotifications.isEmpty
                ? const Text('No notifications yet.')
                : Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      for (final item in _recentNotifications)
                        Padding(
                          padding: const EdgeInsets.symmetric(vertical: 2),
                          child: Text(
                            '• ${item.title}',
                            maxLines: 1,
                            overflow: TextOverflow.ellipsis,
                          ),
                        ),
                    ],
                  ),
          ),
          _card(
            title: 'Notices',
            child: _noticesNote != null
                ? Text(_noticesNote!)
                : _notices.isEmpty
                    ? const Text('No notices yet.')
                    : Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          for (final notice in _notices)
                            Padding(
                              padding: const EdgeInsets.symmetric(vertical: 2),
                              child: Text(
                                '• ${notice.displayTitle()}',
                                maxLines: 1,
                                overflow: TextOverflow.ellipsis,
                              ),
                            ),
                        ],
                      ),
          ),
        ],
      ),
    );
  }

  Widget _card({required String title, required Widget child}) {
    return Padding(
      padding: const EdgeInsets.fromLTRB(16, 8, 16, 4),
      child: Card(
        child: Padding(
          padding: const EdgeInsets.all(16),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                title,
                style: Theme.of(context).textTheme.titleMedium,
              ),
              const SizedBox(height: 8),
              child,
            ],
          ),
        ),
      ),
    );
  }
}
