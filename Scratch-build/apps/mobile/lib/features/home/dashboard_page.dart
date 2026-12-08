import 'dart:async';

import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../../core/errors/api_error.dart';
import '../../core/models/campus_models.dart';
import '../../core/models/finance_models.dart';
import '../../core/models/models.dart';
import '../../core/network/api_client.dart';
import '../academics/academic_repository.dart';
import '../academics/student_picker.dart';
import '../campus/campus_repository.dart';
import '../chat/conversations_repository.dart';
import '../finance/finance_repository.dart';
import '../home/screen_states.dart';
import '../notifications/inbox_repository.dart';
import 'home_bento.dart';
import 'home_models.dart';

/// Family home dashboard: the day at a glance, wired to real
/// endpoints. Home is a bento grid (brief section 4.3): the grid
/// replaces the old dashboard cards as the Home content, and every
/// tile taps through the shell router to its reconciled
/// destination. Tiles are built from the same repositories the
/// dashboard already used, plus the existing finance, terms,
/// report-card, timetable, and transport reads — no new endpoints,
/// and no tile is ever rendered with a placeholder value.
///
/// Each tile loads independently and a failed tile read only omits
/// that tile: a 403 on one read (for example the timetable, which
/// needs `academics.timetable.manage`) never fails the whole
/// dashboard, and nothing is fabricated to fill a gap.
///
/// Three tiles cannot come out of the typed [parentHomeTiles]
/// builder, because the builder inputs have no endpoint behind
/// them, so the dashboard builds those three directly as
/// [HomeTileData] and merges them into brief order:
/// results (the API returns grade and rank, but no class size, so
/// there is no rank total to show), timetable (there is no
/// subject-name endpoint, so the tile shows the time range the
/// timetable page itself shows), and bus (there is no live-trip
/// endpoint and no vehicle position feed, so the tile shows the
/// assignment pickup state and opens the trip detail for the
/// route, which resolves a route id as its trip id).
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

/// Brief order of the parent Home tiles. Builder tiles and
/// dashboard-built tiles merge into this order.
const _tileOrder = [
  'attendance',
  'results',
  'timetable',
  'fees',
  'transport',
  'notice',
  'chat',
];

class _DashboardPageState extends State<DashboardPage> {
  late final AcademicRepository _academics;
  late final ConversationsRepository _conversations;
  late final InboxRepository _inbox;
  late final FinanceRepository _finance;
  late final CampusRepository _campus;

  List<StudentRecord> _students = const [];
  String? _selectedStudentId;
  List<HomeTileData> _tiles = const [];
  ApiError? _error;
  bool _loading = true;

  @override
  void initState() {
    super.initState();
    _academics = AcademicRepository(apiClient: widget.apiClient);
    _conversations = ConversationsRepository(apiClient: widget.apiClient);
    _inbox = InboxRepository(apiClient: widget.apiClient);
    _finance = FinanceRepository(apiClient: widget.apiClient);
    _campus = CampusRepository(apiClient: widget.apiClient);
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    List<StudentRecord> students = const [];
    String? selectedId;
    StudentRecord? selectedStudent;
    AttendanceSummary? summary;
    UnreadCounts? unread;
    List<NotificationItem> recent = const [];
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
        selectedStudent =
            students.firstWhere((s) => s.id == selectedId);
        try {
          final range = last30Days();
          summary = await _academics.fetchAttendanceSummary(
            studentId: selectedId,
            from: range.from,
            to: range.to,
          );
        } on ApiError {
          summary = null;
        } on TransportException {
          summary = null;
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
    // Chat and inbox are best-effort: their failure leaves a tile
    // out, never a failed dashboard.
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
    final tiles = await _buildTiles(
      selectedStudent: selectedStudent,
      summary: summary,
      unread: unread,
      recentNotifications: recent,
    );
    if (!mounted) return;
    setState(() {
      _students = students;
      _selectedStudentId = selectedId;
      _tiles = tiles;
      _loading = false;
    });
  }

  /// Builds the parent bento tiles from the selected student and
  /// the reads above. Every enrichment read is best-effort in its
  /// own try/catch: a failure omits that tile, never the grid.
  /// The catches are deliberately broad (`catch (_)`) so a tile
  /// read can never fail Home — including a transport failure the
  /// repository surfaces as something other than [ApiError].
  Future<List<HomeTileData>> _buildTiles({
    required StudentRecord? selectedStudent,
    required AttendanceSummary? summary,
    required UnreadCounts? unread,
    required List<NotificationItem> recentNotifications,
  }) async {
    final student = selectedStudent;
    if (student == null) return const [];
    final child = HomeChild(id: student.id, name: student.displayName);

    TermItem? term;
    ReportCard? card;
    try {
      if (student.academicYearId != null) {
        final terms =
            await _academics.fetchTerms(student.academicYearId!);
        term = terms.where((t) => t.isActive).firstOrNull ??
            terms.firstOrNull;
        if (term != null) {
          final cards = await _academics.fetchReportCards(
            studentId: student.id,
            termId: term.id,
          );
          card = cards.firstOrNull;
        }
      }
    } catch (_) {
      term = null;
      card = null;
    }

    ({TimetableSlot slot, int periodIndex})? next;
    try {
      if (student.structureId != null) {
        final slots = await _academics.fetchTimetable(
          structureId: student.structureId,
        );
        next = _nextSlot(slots);
      }
    } catch (_) {
      next = null;
    }

    Invoice? invoice;
    try {
      final invoices =
          await _finance.fetchInvoices(studentId: student.id);
      invoice = invoices
          .where((i) => i.outstanding.minorUnits > 0)
          .firstOrNull;
    } catch (_) {
      invoice = null;
    }

    TransportRoute? route;
    TransportAssignment? assignment;
    try {
      final assignments = await _campus.fetchAssignments();
      assignment = assignments
          .where((a) => a.studentId == student.id)
          .firstOrNull;
      if (assignment != null) {
        route = await _campus.fetchRoute(assignment.routeId);
      }
    } catch (_) {
      route = null;
      assignment = null;
    }

    ConversationSummary? thread;
    try {
      final threads =
          await _conversations.fetchConversations(pageSize: 5);
      final items = threads.notImplemented ? const [] : threads.items;
      thread = items.where((c) => c.type == 'teacher_parent').firstOrNull ??
          items.where((c) => c.type == 'direct').firstOrNull ??
          items.where((c) => c.type != 'announcement').firstOrNull;
    } catch (_) {
      thread = null;
    }

    final notice = recentNotifications.firstOrNull;
    final data = ParentHomeData(
      child: child,
      term: term?.name ?? '',
      attendancePercent: summary?.attendancePercentage,
      feeInvoiceId: invoice?.id,
      feeAmountPaise: invoice?.outstanding.minorUnits,
      feeDueLabel: invoice == null || invoice.dueDate.isEmpty
          ? null
          : _shortDate(invoice.dueDate),
      noticeId: notice?.id,
      noticeTitle: notice?.title,
      noticeDateLabel:
          notice == null ? null : _noticeDateLabel(notice.createdAt),
      unreadChatCount:
          thread == null ? 0 : unread?.forConversation(thread.id) ?? 0,
      teacherThreadId: thread?.id,
    );
    final byId = <String, HomeTileData>{
      for (final tile in parentHomeTiles(data)) tile.id: tile,
    };
    if (card != null) {
      final results = _resultsTile(child: child, term: term, card: card);
      if (results != null) byId['results'] = results;
    }
    if (next != null) {
      byId['timetable'] = _timetableTile(
        child: child,
        term: term?.name ?? '',
        slot: next.slot,
        periodIndex: next.periodIndex,
      );
    }
    if (route != null && assignment != null) {
      byId['transport'] = HomeTileData(
        id: 'transport',
        title: 'Bus ${route.code}',
        value:
            assignment.pickupPending ? 'Pickup pending' : 'Picked up',
        detail: 'Route ${route.displayName}',
        icon: Icons.directions_bus_outlined,
        destination: '/campus/transport/trips/${route.id}',
      );
    }
    return [
      for (final id in _tileOrder)
        if (byId[id] != null) byId[id]!,
    ];
  }

  /// The results tile the typed builder cannot express: the API
  /// returns grade and rank but no class size, so the value shows
  /// grade and rank without a total. The destination carries the
  /// term id, which the result detail page matches directly, so it
  /// works for any term name, not only Half-yearly.
  HomeTileData? _resultsTile({
    required HomeChild child,
    required TermItem? term,
    required ReportCard card,
  }) {
    if (term == null) return null;
    final grade = card.overallGrade;
    final rank = card.rank;
    final String value;
    if (grade != null && rank != null) {
      value = '$grade · Rank $rank';
    } else if (grade != null) {
      value = grade;
    } else if (rank != null) {
      value = 'Rank $rank';
    } else if (card.overallPercentage != null) {
      value = '${card.overallPercentage!.toStringAsFixed(1)}%';
    } else {
      return null;
    }
    return HomeTileData(
      id: 'results',
      title: 'Half-yearly results',
      value: value,
      detail: 'Report card for ${child.name}',
      icon: Icons.school_outlined,
      destination:
          '/learning/results/${term.id}?child=${Uri.encodeComponent(child.id)}'
          '&term=${Uri.encodeComponent(term.name)}',
    );
  }

  /// The timetable tile the typed builder cannot express: there is
  /// no subject-name endpoint, so the detail shows the time range
  /// the timetable page itself shows for the slot.
  HomeTileData _timetableTile({
    required HomeChild child,
    required String term,
    required TimetableSlot slot,
    required int periodIndex,
  }) {
    final period = 'P$periodIndex';
    return HomeTileData(
      id: 'timetable',
      title: 'Next period',
      value: period,
      detail: '${slot.startsAt}–${slot.endsAt}',
      icon: Icons.schedule_outlined,
      destination: '/learning/timetable?child=${Uri.encodeComponent(child.id)}'
          '&term=${Uri.encodeComponent(term)}'
          '&period=${Uri.encodeComponent(period)}',
    );
  }

  /// The next slot from today onward: the first slot today at or
  /// after now, else the first slot of the next day that has one.
  /// The period index is the slot's position in that day, so the
  /// label is stable even though slots carry no period number.
  ({TimetableSlot slot, int periodIndex})? _nextSlot(
    List<TimetableSlot> slots,
  ) {
    int minutes(String hhmm) {
      final parts = hhmm.split(':');
      final hours = int.tryParse(parts[0]) ?? 0;
      final mins = parts.length > 1 ? int.tryParse(parts[1]) ?? 0 : 0;
      return hours * 60 + mins;
    }

    final now = DateTime.now();
    final nowMinutes = now.hour * 60 + now.minute;
    final byDay = <int, List<TimetableSlot>>{};
    for (final slot in slots) {
      (byDay[slot.dayOfWeek] ??= []).add(slot);
    }
    for (final day in byDay.values) {
      day.sort((a, b) => a.startsAt.compareTo(b.startsAt));
    }
    for (var offset = 0; offset < 7; offset++) {
      final day = ((now.weekday - 1 + offset) % 7) + 1;
      final daySlots = byDay[day];
      if (daySlots == null) continue;
      for (var i = 0; i < daySlots.length; i++) {
        if (offset == 0 && minutes(daySlots[i].startsAt) < nowMinutes) {
          continue;
        }
        return (slot: daySlots[i], periodIndex: i + 1);
      }
    }
    return null;
  }

  String _noticeDateLabel(DateTime at) {
    const months = [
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
    final hour12 = at.hour % 12 == 0 ? 12 : at.hour % 12;
    final ampm = at.hour < 12 ? 'AM' : 'PM';
    final minute = at.minute.toString().padLeft(2, '0');
    return '${at.day} ${months[at.month - 1]}, $hour12:$minute $ampm';
  }

  /// `2026-12-20` renders as `20 Dec`; anything unparsable is
  /// shown as-is rather than dropped.
  String _shortDate(String iso) {
    final parsed = DateTime.tryParse(iso);
    if (parsed == null) return iso;
    const months = [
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
    return '${parsed.day} ${months[parsed.month - 1]}';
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
          if (_tiles.isEmpty)
            ScreenStates.empty(
              title: 'Nothing to show yet',
              body:
                  'There is nothing on your Home right now. Your school adds attendance, results, fees, and notices here as they become available.',
            )
          else
            HomeBentoGrid(
              tiles: _tiles,
              // Push, not go: go rebuilds the stack as tab root plus
              // detail, so back lands on the tab root. A push adds
              // the detail on top of the Home branch stack, so back
              // returns to Home. The shell AppBar and its back arrow
              // stay above the pushed detail (go_router pushes onto
              // the current branch), and details with their own
              // Scaffold bring their own back arrow; the trip detail
              // is a top-level route, so its push lands on the root
              // navigator above the shell with its own AppBar. No
              // extra is needed: the push itself is the mechanism.
              // In-tab navigation is untouched and still pops to its
              // tab root.
              onNavigate: (destination) =>
                  unawaited(context.push(destination)),
            ),
        ],
      ),
    );
  }
}
