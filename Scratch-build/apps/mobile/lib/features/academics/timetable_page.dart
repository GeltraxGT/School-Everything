import 'package:flutter/material.dart';

import '../../core/errors/api_error.dart';
import '../../core/models/models.dart';
import '../../core/network/api_client.dart';
import '../../core/ui/ui.dart';
import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import '../home/screen_states.dart';
import 'academic_repository.dart';
import 'class_timetable.dart';
import 'student_picker.dart';

/// The week, one day at a time.
///
/// A family sees the class of the chosen child; with [staffUserId] a
/// teacher sees their own periods. It opens on the day of the next class.
class TimetablePage extends StatefulWidget {
  const TimetablePage({
    super.key,
    required this.apiClient,
    this.staffUserId,
    this.initialChildId,
    this.onSelectChild,
  });

  final ApiClient apiClient;
  final String? staffUserId;
  final String? initialChildId;
  final ValueChanged<String>? onSelectChild;

  @override
  State<TimetablePage> createState() => _TimetablePageState();
}

class _TimetablePageState extends State<TimetablePage> {
  late final _repo = AcademicRepository(apiClient: widget.apiClient);
  late String? _childId = widget.initialChildId;
  List<StudentRecord> _students = const [];
  ClassTimetable? _timetable;
  ApiError? _error;

  /// The day tapped; null follows the next class.
  int? _day;

  /// Counts loads, so a slow answer for another child is dropped.
  int _load = 0;

  @override
  void initState() {
    super.initState();
    _fetch();
  }

  @override
  void didUpdateWidget(TimetablePage old) {
    super.didUpdateWidget(old);
    final id = widget.initialChildId;
    if (id != old.initialChildId && id != null && id != _childId) {
      _childId = id;
      _fetch();
    }
  }

  Future<void> _fetch({bool quiet = false}) async {
    final load = ++_load;
    setState(() {
      _error = null;
      if (!quiet) _timetable = null;
    });
    try {
      ClassTimetable timetable;
      if (widget.staffUserId != null) {
        timetable = await _repo.fetchStaffTimetable(widget.staffUserId!);
      } else {
        if (_students.isEmpty || quiet) {
          final students = await _repo.fetchMyStudents();
          if (!mounted || load != _load) return;
          _students = students;
          if (!students.any((s) => s.id == _childId)) {
            _childId = students.firstOrNull?.id;
          }
        }
        timetable = _childId == null
            ? const ClassTimetable()
            : await _repo.fetchStudentTimetable(_childId!);
      }
      if (!mounted || load != _load) return;
      setState(() => _timetable = timetable);
    } catch (e) {
      if (!mounted || load != _load) return;
      setState(() => _error = toApiError(e));
    }
  }

  void _selectChild(String? id) {
    if (id == null || id == _childId) return;
    _childId = id;
    widget.onSelectChild?.call(id);
    _fetch();
  }

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        StudentPicker(
          students: _students,
          selectedId: _childId,
          onSelected: _selectChild,
        ),
        Expanded(child: _body(context)),
      ],
    );
  }

  Widget _body(BuildContext context) {
    final error = _error;
    if (error != null) {
      if (error.isForbidden || error.statusCode == 403) {
        return ScreenStates.empty(
          title: 'Timetable coming soon',
          body: "Your school hasn't shared timetables with parents yet.",
        );
      }
      return ScreenStates.error(
        error,
        title: 'Could not load timetable',
        onRetry: _fetch,
      );
    }
    final timetable = _timetable;
    if (timetable == null) return ScreenStates.loading();
    final next = timetable.upNext(DateTime.now());
    if (next == null) {
      return ScreenStates.empty(
        title: 'No timetable yet',
        body: widget.staffUserId != null
            ? 'The school has not given you any periods yet.'
            : _students.isEmpty
            ? 'Link your child from the + menu on Home first.'
            : 'The school has not added classes for this child yet.',
      );
    }
    final c = schoolColorsOf(context);
    final today = DateTime.now().weekday;
    final day = _day ?? next.day;
    final periods = timetable.on(day);
    final days = {
      1,
      2,
      3,
      4,
      5,
      ...timetable.periods.map((p) => p.day),
    }.toList()..sort();
    final name = TimetableSlot.dayNames[day]!;
    return RefreshIndicator(
      onRefresh: () => _fetch(quiet: true),
      child: ListView(
        padding: EdgeInsets.only(
          top: SchoolSpacing.sm,
          // Pushed, it covers the nav; as a tab it scrolls under it.
          bottom: (ModalRoute.of(context)?.canPop ?? false)
              ? SchoolSpacing.xl
              : 120,
        ),
        children: [
          SingleChildScrollView(
            scrollDirection: Axis.horizontal,
            padding: const EdgeInsets.symmetric(horizontal: SchoolSpacing.lg),
            child: Row(
              children: [
                for (final d in days)
                  Padding(
                    padding: const EdgeInsets.only(right: SchoolSpacing.sm),
                    child: ChoiceChip(
                      label: Text(TimetableSlot.dayNames[d]!.substring(0, 3)),
                      selected: day == d,
                      onSelected: (_) => setState(() => _day = d),
                    ),
                  ),
              ],
            ),
          ),
          Padding(
            padding: const EdgeInsets.all(SchoolSpacing.lg),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  day == today ? 'Today' : name,
                  style: SchoolType.title.copyWith(
                    fontWeight: FontWeight.w600,
                    color: c.textTextPrimary,
                  ),
                ),
                const SizedBox(height: SchoolSpacing.xs),
                Text(
                  [
                    if (timetable.className.isNotEmpty) timetable.className,
                    if (periods.isEmpty)
                      'No classes'
                    else ...[
                      periods.length == 1
                          ? '1 period'
                          : '${periods.length} periods',
                      '${periods.first.start}–${periods.last.end}',
                    ],
                  ].join(' · '),
                  style: SchoolType.body.copyWith(color: c.textTextSecondary),
                ),
              ],
            ),
          ),
          Padding(
            padding: const EdgeInsets.symmetric(horizontal: SchoolSpacing.lg),
            child: periods.isEmpty
                ? HomeCard(
                    child: Text(
                      'Nothing on $name.',
                      style: SchoolType.body.copyWith(
                        color: c.textTextSecondary,
                      ),
                    ),
                  )
                : SkyStagger(
                    key: ValueKey('$_childId-$day'),
                    index: 0,
                    child: DayPeriods(
                      periods: periods,
                      next: day == next.day ? next : null,
                    ),
                  ),
          ),
        ],
      ),
    );
  }
}
