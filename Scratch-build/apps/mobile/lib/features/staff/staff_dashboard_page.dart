import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../../core/components/components.dart';
import '../../core/errors/api_error.dart';
import '../../core/models/models.dart';
import '../../core/network/api_client.dart';
import '../../core/ui/illustrations.dart';
import '../../core/ui/hero_promo_card.dart';
import '../../core/ui/motion.dart';
import '../../core/ui/object_card.dart';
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
    context.go(
      '/classes/${p.structureId}/attendance?period=$period&slot=$slot',
    );
  }

  String _greeting(DateTime now) {
    final part = now.hour < 12
        ? 'Good morning'
        : now.hour < 17
        ? 'Good afternoon'
        : 'Good evening';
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
      padding: EdgeInsets.fromLTRB(
        SchoolSpacing.lg,
        SchoolSpacing.xl,
        SchoolSpacing.lg,
        SchoolSpacing.sm,
      ),
      child: Text(
        text.toUpperCase(),
        style: SchoolType.label.copyWith(color: colors.textTextSecondary),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    if (_loadError != null) {
      return ScreenStates.error(_loadError!, onRetry: _load);
    }
    final colors = schoolColorsOf(context);
    final now = _now();
    if (_loading) {
      return ListView(
        padding: EdgeInsets.only(
          top: SchoolSpacing.lg,
          bottom: SchoolSpacing.lg,
        ),
        physics: const NeverScrollableScrollPhysics(),
        children: [
          Padding(
            padding: EdgeInsets.symmetric(horizontal: SchoolSpacing.lg),
            child: Align(
              alignment: Alignment.centerLeft,
              child: Shimmer(
                child: Container(
                  width: 220,
                  height: 30,
                  decoration: BoxDecoration(
                    color: colors.surfaceChip,
                    borderRadius: BorderRadius.circular(SchoolRadius.control),
                  ),
                ),
              ),
            ),
          ),
          SizedBox(height: SchoolSpacing.lg),
          PeriodStrip.skeleton(),
        ],
      );
    }
    final padH = EdgeInsets.symmetric(horizontal: SchoolSpacing.lg);
    final header = <Widget>[
      Padding(
        padding: EdgeInsets.fromLTRB(
          SchoolSpacing.lg,
          SchoolSpacing.sm,
          SchoolSpacing.lg,
          0,
        ),
        child: Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Expanded(
              child: Semantics(
                header: true,
                child: Text(
                  _greeting(now),
                  style: SchoolType.display.copyWith(
                    color: colors.textTextPrimary,
                  ),
                ),
              ),
            ),
          ],
        ),
      ),
      Padding(
        padding: EdgeInsets.fromLTRB(
          SchoolSpacing.lg,
          SchoolSpacing.xs,
          SchoolSpacing.lg,
          SchoolSpacing.lg,
        ),
        child: Text(
          _caption(now),
          style: SchoolType.caption.copyWith(color: colors.textTextSecondary),
        ),
      ),
    ];
    if (_periods.isEmpty) {
      return RefreshIndicator(
        onRefresh: _load,
        child: ListView(
          children: [
            ...header,
            ScreenStates.empty(
              title: 'No classes today. Enjoy the break.',
              body: 'Your timetable has nothing scheduled for today.',
              illustration: SchoolIllustrations.image(
                SchoolIllustrations.timetable,
                height: 120,
                semanticsLabel: 'Timetable illustration',
              ),
            ),
          ],
        ),
      );
    }
    PeriodItem? next;
    for (final p in _periods) {
      if (!p.done) {
        next = p;
        break;
      }
    }
    final nextTitle = next == null
        ? null
        : 'Mark attendance · ${next.classLabel} ${next.subjectName}'.trim();
    return RefreshIndicator(
      onRefresh: _load,
      child: ListView(
        padding: EdgeInsets.only(bottom: SchoolSpacing.xxxl * 2),
        children: [
          ...header,
          PeriodStrip(periods: _periods, now: now, onOpen: _openAttendance),
          SizedBox(height: SchoolSpacing.lg),
          Padding(
            padding: padH,
            child: next == null
                ? ObjectCard(
                    title: 'All registers done for today ✓',
                    trailingImage: SchoolIllustrations.image(
                      SchoolIllustrations.attendance,
                      semanticsLabel: 'Attendance illustration',
                    ),
                  )
                : ObjectCard(
                    title: nextTitle!,
                    trailingImage: SchoolIllustrations.image(
                      SchoolIllustrations.attendance,
                      semanticsLabel: 'Attendance illustration',
                    ),
                    status: Align(
                      alignment: Alignment.centerLeft,
                      child: FilledButton(
                        onPressed: () => _openAttendance(next!),
                        style: FilledButton.styleFrom(
                          backgroundColor: colors.textLink,
                          foregroundColor: colors.brandOnPrimary,
                          shape: const StadiumBorder(),
                        ),
                        child: const Text('Mark now'),
                      ),
                    ),
                  ),
          ),
          _caps('Needs you'),
          if (_pendingCorrections == 0)
            Padding(
              padding: padH,
              child: Text(
                'Nothing waiting on you.',
                style: SchoolType.body.copyWith(
                  color: colors.textTextSecondary,
                ),
              ),
            )
          else
            _rowCard([
              ListRow(
                label: _pendingCorrections == 1
                    ? 'Review 1 attendance correction'
                    : 'Review $_pendingCorrections attendance corrections',
                value: '›',
                onTap: () => context.go('/approvals'),
              ),
            ]),
          if (_notices.isEmpty) ...[
            _caps('Notices'),
            Padding(
              padding: padH,
              child: Text(
                'No notices yet.',
                style: SchoolType.body.copyWith(
                  color: colors.textTextSecondary,
                ),
              ),
            ),
          ] else ...[
            SizedBox(height: SchoolSpacing.xl),
            Padding(
              padding: padH,
              child: HeroPromoCard(
                eyebrow: 'Next up',
                headline: _notices.first.displayTitle(),
                linkLabel: 'Read',
                onTap: () => context.go('/messages'),
              ),
            ),
            _caps('Notices'),
            _rowCard([
              for (final n in _notices.skip(1).take(2))
                ListRow(label: n.displayTitle()),
              ListRow(label: 'See all ›', onTap: () => context.go('/messages')),
            ]),
          ],
        ],
      ),
    );
  }

  Widget _rowCard(List<Widget> rows) {
    final colors = schoolColorsOf(context);
    return Padding(
      padding: EdgeInsets.symmetric(horizontal: SchoolSpacing.lg),
      child: Material(
        color: colors.surfaceSurface,
        elevation: SchoolElevation.row,
        borderRadius: BorderRadius.circular(SchoolRadius.card),
        clipBehavior: Clip.antiAlias,
        child: Column(children: rows),
      ),
    );
  }
}
