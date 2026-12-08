import 'package:flutter/material.dart';

import '../../core/errors/api_error.dart';
import '../../core/models/models.dart';
import '../../core/network/api_client.dart';
import '../academics/academic_repository.dart';
import '../chat/conversations_repository.dart';
import '../home/screen_states.dart';

/// Staff home dashboard: today's attendance sessions, pending
/// correction decisions, and notices. Each card loads
/// independently and reports its own state; a 403 on one card is
/// a note, not a failed dashboard.
class StaffDashboardPage extends StatefulWidget {
  const StaffDashboardPage({super.key, required this.apiClient});

  final ApiClient apiClient;

  @override
  State<StaffDashboardPage> createState() => _StaffDashboardPageState();
}

class _StaffDashboardPageState extends State<StaffDashboardPage> {
  late final AcademicRepository _academics;
  late final ConversationsRepository _conversations;
  List<AttendanceSession> _sessions = const [];
  String? _sessionsNote;
  int _pendingCorrections = 0;
  String? _correctionsNote;
  List<ConversationSummary> _notices = const [];
  String? _noticesNote;
  ApiError? _loadError;
  bool _loading = true;

  String _today() {
    final now = DateTime.now();
    return '${now.year.toString().padLeft(4, '0')}-'
        '${now.month.toString().padLeft(2, '0')}-'
        '${now.day.toString().padLeft(2, '0')}';
  }

  @override
  void initState() {
    super.initState();
    _academics = AcademicRepository(apiClient: widget.apiClient);
    _conversations = ConversationsRepository(apiClient: widget.apiClient);
    _load();
  }

  Future<void> _load() async {
    setState(() => _loading = true);
    List<AttendanceSession> sessions = const [];
    String? sessionsNote;
    ApiError? sessionsFailure;
    int pendingCorrections = 0;
    String? correctionsNote;
    ApiError? correctionsFailure;
    List<ConversationSummary> notices = const [];
    String? noticesNote;
    ApiError? noticesFailure;
    try {
      sessions = await _academics.fetchAttendanceSessions(date: _today());
    } on ApiError catch (e) {
      sessionsNote = e.message;
      sessionsFailure = e;
    } on TransportException catch (e) {
      sessionsNote = e.message;
      sessionsFailure = toApiError(e);
    }
    try {
      final corrections =
          await _academics.fetchCorrections(status: 'requested');
      pendingCorrections = corrections.length;
    } on ApiError catch (e) {
      correctionsNote = e.message;
      correctionsFailure = e;
    } on TransportException catch (e) {
      correctionsNote = e.message;
      correctionsFailure = toApiError(e);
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
      noticesFailure = e;
    } on TransportException catch (e) {
      noticesNote = e.message;
      noticesFailure = toApiError(e);
    }
    if (!mounted) return;
    setState(() {
      _sessions = sessions;
      _sessionsNote = sessionsNote;
      _pendingCorrections = pendingCorrections;
      _correctionsNote = correctionsNote;
      _notices = notices;
      _noticesNote = noticesNote;
      _loadError =
          sessionsFailure != null &&
                  correctionsFailure != null &&
                  noticesFailure != null
              ? sessionsFailure
              : null;
      _loading = false;
    });
  }

  @override
  Widget build(BuildContext context) {
    if (_loading) return ScreenStates.loading();
    if (_loadError != null) {
      return ScreenStates.error(_loadError!, onRetry: _load);
    }
    return RefreshIndicator(
      onRefresh: _load,
      child: ListView(
        padding: const EdgeInsets.only(bottom: 16),
        children: [
          _card(
            title: 'Today’s sessions',
            child: _sessionsNote != null
                ? Text(_sessionsNote!)
                : _sessions.isEmpty
                    ? const Text('No sessions scheduled for today.')
                    : Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          for (final session in _sessions)
                            Padding(
                              padding: const EdgeInsets.symmetric(vertical: 2),
                              child: Text(
                                '• ${session.startsAt} — ${session.status}',
                              ),
                            ),
                        ],
                      ),
          ),
          _card(
            title: 'Pending decisions',
            child: _correctionsNote != null
                ? Text(_correctionsNote!)
                : Text(
                    _pendingCorrections == 0
                        ? 'No corrections awaiting a decision.'
                        : '$_pendingCorrections correction(s) awaiting a decision. Open Approvals to decide.',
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
