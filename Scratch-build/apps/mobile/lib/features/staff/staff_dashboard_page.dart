import 'package:flutter/cupertino.dart' show CupertinoIcons;
import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../../core/errors/api_error.dart';
import '../../core/models/models.dart';
import '../../core/network/api_client.dart';
import '../../core/ui/glass.dart';
import '../../core/ui/motion.dart';
import '../../core/ui/sky.dart';
import '../../core/ui/large_title.dart';
import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import '../academics/academic_repository.dart';
import '../chat/conversations_repository.dart';
import '../home/screen_states.dart';
import 'period_strip.dart';

/// Teacher Home: "What do I teach next, and have I taken attendance?"
///
/// Today's periods come from `GET /api/v1/timetable` filtered by
/// `staff_user_id` (me) and `day_of_week` (today), left-joined with
/// `GET /api/v1/attendance/sessions?date=` (today) to mark each slot
/// Done or Pending. Subject and section names come from
/// `/academics/subjects` and `/academics/structures`.
/// Corrections and notices load independently; a failure on one is a
/// quiet note, not a failed page.
class StaffDashboardPage extends StatefulWidget {
  const StaffDashboardPage({super.key, required this.apiClient, this.clock});

  final ApiClient apiClient;

  /// Injectable clock for tests.
  final DateTime Function()? clock;

  @override
  State<StaffDashboardPage> createState() => _StaffDashboardPageState();
}

class _StaffDashboardPageState extends State<StaffDashboardPage> {
  late final AcademicRepository _academics;
  late final ConversationsRepository _conversations;
  String _firstName = '';
  List<PeriodItem> _periods = const [];
  int _pendingCorrections = 0;
  List<ConversationSummary> _notices = const [];
  ApiError? _loadError;
  bool _loading = true;

  static const _months = [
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

  DateTime _now() => (widget.clock ?? DateTime.now)();

  String _dateString(DateTime d) =>
      '${d.year.toString().padLeft(4, '0')}-'
      '${d.month.toString().padLeft(2, '0')}-'
      '${d.day.toString().padLeft(2, '0')}';

  @override
  void initState() {
    super.initState();
    _academics = AcademicRepository(apiClient: widget.apiClient);
    _conversations = ConversationsRepository(apiClient: widget.apiClient);
    _load();
  }

  /// `Grade 8-A` -> `8-A`.
  String _classLabel(AcademicStructure? s) {
    if (s == null) return '';
    final name = s.name.replaceFirst(
      RegExp(r'^Grade\s+', caseSensitive: false),
      '',
    );
    return name.isEmpty ? (s.code ?? '') : name;
  }

  Future<Map<String, String>> _fetchSubjectNames() async {
    try {
      final r = await widget.apiClient.get(
        '/api/v1/academics/subjects',
        query: {'page': '1', 'page_size': '100'},
      );
      final body = r.body;
      final data = body is Map<String, dynamic> ? body['data'] : null;
      if (data is! List) return const {};
      return {
        for (final s in data.whereType<Map<String, dynamic>>())
          if (s['id'] is String && s['name'] is String)
            s['id'] as String: s['name'] as String,
      };
    } on ApiError {
      return const {};
    } on TransportException {
      return const {};
    }
  }

  Future<void> _load() async {
    setState(() => _loading = true);
    final now = _now();
    var periods = <PeriodItem>[];
    var firstName = '';
    var pendingCorrections = 0;
    var notices = <ConversationSummary>[];
    ApiError? failure;
    try {
      final me = await widget.apiClient.get('/api/v1/identity/auth/me');
      final body = me.body;
      if (body is! Map<String, dynamic>) {
        throw const FormatException('Unexpected /me response');
      }
      final user = MeResponse.fromJson(body).user;
      final parts = user.displayName.trim().split(RegExp(r'\s+'));
      firstName = parts.first;
      final slots = await _academics.fetchTimetable(
        staffUserId: user.id,
        dayOfWeek: now.weekday,
      );
      if (slots.isNotEmpty) {
        List<AttendanceSession> sessions = const [];
        List<AcademicStructure> structures = const [];
        try {
          sessions = await _academics.fetchAttendanceSessions(
            date: _dateString(now),
          );
        } on ApiError {
          // Treated as nothing marked yet.
        } on TransportException {
          // Same.
        }
        try {
          structures = await _academics.fetchStructures();
        } on ApiError {
          // Class labels fall back to empty.
        } on TransportException {
          // Same.
        }
        final subjectNames = await _fetchSubjectNames();
        final structureById = {for (final s in structures) s.id: s};
        bool marked(TimetableSlot slot) => sessions.any(
          (s) =>
              s.isClosed &&
              (s.timetableSlotId == slot.id ||
                  (s.timetableSlotId == null &&
                      s.structureId == slot.structureId &&
                      s.startsAt == slot.startsAt)),
        );
        periods = [
          for (final slot in slots)
            PeriodItem(
              slotId: slot.id,
              structureId: slot.structureId,
              startsAt: slot.startsAt,
              endsAt: slot.endsAt,
              classLabel: _classLabel(structureById[slot.structureId]),
              subjectName: subjectNames[slot.subjectId] ?? 'Class',
              done: marked(slot),
            ),
        ]..sort((a, b) => a.startMinutes.compareTo(b.startMinutes));
      }
    } on ApiError catch (e) {
      failure = e;
    } on TransportException catch (e) {
      failure = toApiError(e);
    } on FormatException catch (e) {
      failure = toApiError(e);
    }
    if (failure == null) {
      try {
        pendingCorrections = (await _academics.fetchCorrections(
          status: 'requested',
        )).length;
      } on ApiError {
        // Quiet: shown as nothing waiting.
      } on TransportException {
        // Same.
      }
      try {
        final result = await _conversations.fetchConversations(
          type: 'announcement',
          pageSize: 3,
        );
        notices = result.notImplemented ? const [] : result.items;
      } on ApiError {
        // Quiet.
      } on TransportException {
        // Same.
      }
    }
    if (!mounted) return;
    setState(() {
      _firstName = firstName;
      _periods = periods;
      _pendingCorrections = pendingCorrections;
      _notices = notices;
      _loadError = failure;
      _loading = false;
    });
  }

  void _openAttendance(PeriodItem p) {
    final period = Uri.encodeQueryComponent(p.startsAt);
    final slot = Uri.encodeQueryComponent(p.slotId);
    context.push(
      '/classes/${p.structureId}/attendance?period=$period&slot=$slot',
    );
  }

  String _greeting(DateTime now) {
    final part = greetingFor(now);
    return _firstName.isEmpty ? part : '$part, $_firstName';
  }

  String _caption(DateTime now) {
    final day = TimetableSlot.dayNames[now.weekday] ?? '';
    final date = '$day ${now.day} ${_months[now.month - 1]}';
    if (_periods.isEmpty) return date;
    final marked = _periods.where((p) => p.done).length;
    final n = _periods.length;
    return '$date · $n ${n == 1 ? 'period' : 'periods'} · $marked marked';
  }

  Widget _caps(String text) {
    final colors = schoolColorsOf(context);
    return Padding(
      padding: EdgeInsets.fromLTRB(0, SchoolSpacing.xl, 0, SchoolSpacing.sm),
      child: Text(
        text,
        style: SchoolType.headline.copyWith(
          fontSize: 18,
          fontWeight: FontWeight.w600,
          color: colors.textTextPrimary,
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    if (_loadError != null) {
      return SkyHomeNotice(
        child: ScreenStates.error(_loadError!, onRetry: _load),
      );
    }
    if (_loading) return SkyHomeNotice(child: ScreenStates.loading());
    final colors = schoolColorsOf(context);
    final now = _now();
    final n = _periods.length;
    final marked = _periods.where((p) => p.done).length;
    final next = _periods.where((p) => !p.done).firstOrNull;
    final body = SchoolType.body.copyWith(color: colors.textTextSecondary);

    return SkyHomeScroll(
      onRefresh: _load,
      header: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (!ShellTitleScope.of(context))
            Padding(
              padding: const EdgeInsets.all(SchoolSpacing.lg),
              child: Semantics(
                header: true,
                child: ShellTitle(_greeting(now), color: colors.skyOn),
              ),
            ),
          SkyDateLine(_caption(now)),
        ],
      ),
      hero: SkyStagger(
        index: 0,
        child: _Registers(
          total: n,
          marked: marked,
          next: next,
          period: next == null ? 0 : _periods.indexOf(next) + 1,
          onMark: _openAttendance,
        ),
      ),
      children: [
        if (n > 0) ...[
          _caps("Today's classes"),
          PeriodStrip(periods: _periods, now: now, onOpen: _openAttendance),
        ],
        _caps('Needs you'),
        SkyStagger(
          index: 4,
          child: _pendingCorrections == 0
              ? HomeCard(child: Text('Nothing waiting on you.', style: body))
              : _ActionCard(
                  icon: CupertinoIcons.checkmark_seal,
                  title: 'Attendance corrections',
                  caption: 'Approve or reject each one',
                  count: _pendingCorrections,
                  onTap: () => context.go('/approvals'),
                ),
        ),
        _caps('Notices'),
        if (_notices.isEmpty)
          HomeCard(child: Text('No notices yet.', style: body))
        else ...[
          for (final (i, x) in _notices.indexed)
            Padding(
              padding: const EdgeInsets.only(bottom: SchoolSpacing.sm),
              child: SkyStagger(
                index: i + 5,
                child: _ActionCard(
                  icon: CupertinoIcons.doc_text,
                  title: x.displayTitle(),
                  onTap: () => context.go('/messages'),
                ),
              ),
            ),
          Align(
            alignment: Alignment.centerLeft,
            child: TextButton(
              onPressed: () => context.go('/messages'),
              child: const Text('See all'),
            ),
          ),
        ],
      ],
    );
  }
}

/// The next register to mark, over one bar per register today.
class _Registers extends StatelessWidget {
  const _Registers({
    required this.total,
    required this.marked,
    required this.next,
    required this.period,
    required this.onMark,
  });

  final int total, marked, period;
  final PeriodItem? next;
  final void Function(PeriodItem period) onMark;

  @override
  Widget build(BuildContext context) {
    final c = schoolColorsOf(context);
    final title = SchoolType.title.copyWith(
      fontWeight: FontWeight.w600,
      color: c.textTextPrimary,
    );
    final body = SchoolType.body.copyWith(color: c.textTextSecondary);
    final next = this.next;
    return HomeCard(
      lifted: true,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (total == 0) ...[
            Text('No classes today. Enjoy the break.', style: title),
            const SizedBox(height: SchoolSpacing.xs),
            Text('Your timetable has nothing scheduled.', style: body),
          ] else if (next == null) ...[
            Row(
              children: [
                const _Tick(),
                const SizedBox(width: SchoolSpacing.md),
                Expanded(child: Text('All registers marked', style: title)),
              ],
            ),
            const SizedBox(height: SchoolSpacing.lg),
          ] else ...[
            Text(
              'Mark attendance · ${next.classLabel} ${next.subjectName}'.trim(),
              style: title,
            ),
            const SizedBox(height: SchoolSpacing.xs),
            Text(
              'Period $period · ${next.startsAt} – ${next.endsAt}',
              style: body,
            ),
            const SizedBox(height: SchoolSpacing.lg),
          ],
          if (total > 0) ...[
            StepBar(total: total, value: marked.toDouble()),
            const SizedBox(height: SchoolSpacing.sm),
            Text(
              '$marked of $total registers marked',
              style: SchoolType.caption.copyWith(color: c.textTextSecondary),
            ),
          ],
          if (next != null) ...[
            const SizedBox(height: SchoolSpacing.lg),
            FilledButton(
              onPressed: () => onMark(next),
              child: const Text('Mark now'),
            ),
          ],
        ],
      ),
    );
  }
}

/// Green tick that lands with a small pop.
class _Tick extends StatelessWidget {
  const _Tick();

  @override
  Widget build(BuildContext context) => TweenAnimationBuilder<double>(
    tween: Tween(begin: 0.6, end: 1),
    duration: motionDur(context, const Duration(milliseconds: 420)),
    curve: Curves.easeOutBack,
    builder: (_, v, child) => Transform.scale(scale: v, child: child),
    child: Icon(
      CupertinoIcons.checkmark_circle_fill,
      size: 32,
      color: schoolColorsOf(context).statusSuccess,
    ),
  );
}

/// Icon, title, and a count or chevron. The whole card is the button.
class _ActionCard extends StatelessWidget {
  const _ActionCard({
    required this.icon,
    required this.title,
    required this.onTap,
    this.caption,
    this.count,
  });

  final IconData icon;
  final String title;
  final String? caption;
  final int? count;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final c = schoolColorsOf(context);
    return HomeCard(
      onTap: onTap,
      child: Row(
        children: [
          IconBadge(icon: icon, color: c.brandPrimary, size: 44),
          const SizedBox(width: SchoolSpacing.md),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  title,
                  maxLines: 2,
                  overflow: TextOverflow.ellipsis,
                  style: SchoolType.body.copyWith(
                    fontWeight: FontWeight.w600,
                    color: c.textTextPrimary,
                  ),
                ),
                if (caption != null)
                  Text(
                    caption!,
                    style: SchoolType.caption.copyWith(
                      color: c.textTextSecondary,
                    ),
                  ),
              ],
            ),
          ),
          const SizedBox(width: SchoolSpacing.sm),
          if (count != null)
            SoftPill('$count waiting')
          else
            Icon(
              CupertinoIcons.chevron_right,
              size: 16,
              color: c.textTextMuted,
            ),
        ],
      ),
    );
  }
}
