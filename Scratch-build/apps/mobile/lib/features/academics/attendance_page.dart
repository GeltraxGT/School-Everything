import 'package:flutter/cupertino.dart' show CupertinoIcons;
import 'package:flutter/material.dart';

import '../../core/ui/glass.dart';
import '../../core/errors/api_error.dart';
import '../../core/format/dates.dart';
import '../../core/models/models.dart';
import '../../core/network/api_client.dart';
import '../../core/ui/ui.dart';
import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import '../home/screen_states.dart';
import 'academic_repository.dart';
import 'student_picker.dart';

/// Family attendance page: the attendance summary for one student
/// over the last 30 days. The student list comes from
/// `GET /api/v1/students` (parents see only linked children).
/// Percentages are derived server-side from records.
class AttendancePage extends StatefulWidget {
  const AttendancePage({
    super.key,
    required this.apiClient,
    this.initialChildId,
  });

  final ApiClient apiClient;

  /// The child picked on Home, so both screens talk about the same one.
  final String? initialChildId;

  @override
  State<AttendancePage> createState() => _AttendancePageState();
}

class _AttendancePageState extends State<AttendancePage> {
  late final AcademicRepository _repo;
  List<StudentRecord> _students = const [];
  String? _selectedStudentId;
  AttendanceSummary? _summary;
  ApiError? _error;
  bool _loading = true;

  @override
  void initState() {
    super.initState();
    _repo = AcademicRepository(apiClient: widget.apiClient);
    _selectedStudentId = widget.initialChildId;
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final students = await _repo.fetchMyStudents();
      final selectedId = students.isEmpty
          ? null
          : (_selectedStudentId != null &&
                    students.any((s) => s.id == _selectedStudentId)
                ? _selectedStudentId
                : students.first.id);
      AttendanceSummary? summary;
      if (selectedId != null) {
        final range = last30Days();
        summary = await _repo.fetchAttendanceSummary(
          studentId: selectedId,
          from: range.from,
          to: range.to,
        );
      }
      if (!mounted) return;
      setState(() {
        _students = students;
        _selectedStudentId = selectedId;
        _summary = summary;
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
        _error = ApiError(
          code: 'platform.offline',
          module: 'platform',
          message: e.message,
        );
        _loading = false;
      });
    }
  }

  Future<void> _selectStudent(String? studentId) async {
    if (studentId == null) return;
    setState(() {
      _selectedStudentId = studentId;
      _loading = true;
    });
    try {
      final range = last30Days();
      final summary = await _repo.fetchAttendanceSummary(
        studentId: studentId,
        from: range.from,
        to: range.to,
      );
      if (!mounted) return;
      setState(() {
        _summary = summary;
        _loading = false;
      });
    } on ApiError catch (e) {
      if (!mounted) return;
      setState(() {
        _error = e;
        _loading = false;
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    if (_loading && _summary == null) {
      return ScreenStates.loading();
    }
    if (_error != null && _students.isEmpty) {
      return ScreenStates.error(
        _error!,
        title: 'Could not load attendance',
        onRetry: _load,
      );
    }
    if (_students.isEmpty) {
      return ScreenStates.empty(
        title: 'No students linked',
        body:
            'No student record is visible to this account yet. '
            'Ask your institution to link a student to this account.',
      );
    }
    final summary = _summary;
    return RefreshIndicator(
      onRefresh: _load,
      child: ListView(
        padding: const EdgeInsets.only(bottom: SchoolSpacing.xl),
        children: [
          StudentPicker(
            students: _students,
            selectedId: _selectedStudentId,
            onSelected: _selectStudent,
          ),
          if (_error != null)
            Padding(
              padding: const EdgeInsets.all(SchoolSpacing.lg),
              child: Text(
                _error!.message,
                style: TextStyle(color: Theme.of(context).colorScheme.error),
              ),
            ),
          if (summary == null)
            ScreenStates.empty(
              title: 'No attendance yet',
              body: 'No sessions in the last 30 days for this student.',
            )
          else
            Padding(
              padding: const EdgeInsets.fromLTRB(
                SchoolSpacing.lg,
                SchoolSpacing.lg,
                SchoolSpacing.lg,
                0,
              ),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: _summaryCards(summary),
              ),
            ),
        ],
      ),
    );
  }

  List<Widget> _summaryCards(AttendanceSummary summary) {
    final c = schoolColorsOf(context);
    final percentage = summary.attendancePercentage;
    final counts = [
      summary.present,
      summary.absent,
      summary.late,
      summary.excused,
    ];
    final colors = [
      c.statusSuccess,
      c.statusDanger,
      c.statusWarning,
      c.statusInfo,
    ];
    const names = ['Present', 'Absent', 'Late', 'Excused'];
    final total = summary.totalSessions;
    final across = MediaQuery.textScalerOf(context).scale(1) > 1.3 ? 2 : 4;
    return [
      _card(
        Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              percentage == null
                  ? 'No sessions recorded'
                  : '${percentage.toStringAsFixed(1)}% present',
              style: SchoolType.display.copyWith(color: c.textTextPrimary),
            ),
            const SizedBox(height: SchoolSpacing.xs),
            Text(
              'Last 30 days · ${formatIsoDate(summary.from)} to '
              '${formatIsoDate(summary.to)}',
              style: SchoolType.caption.copyWith(color: c.textTextSecondary),
            ),
            if (total > 0) ...[
              const SizedBox(height: SchoolSpacing.lg),
              Semantics(
                container: true,
                label: [
                  for (var i = 0; i < names.length; i++)
                    '${names[i]} ${counts[i]}',
                ].join(', '),
                child: SplitBar(
                  // A new student fills the bar again.
                  key: ValueKey(_selectedStudentId),
                  parts: [
                    for (var i = 0; i < names.length; i++)
                      (count: counts[i], color: colors[i]),
                  ],
                ),
              ),
            ],
            const SizedBox(height: SchoolSpacing.lg),
            // Two across at large text, so no label breaks mid-word.
            for (var start = 0; start < names.length; start += across) ...[
              if (start > 0) const SizedBox(height: SchoolSpacing.lg),
              FigureRow(
                figures: [
                  for (var i = start; i < start + across; i++)
                    (value: '${counts[i]}', label: names[i], color: colors[i]),
                ],
              ),
            ],
            const SizedBox(height: SchoolSpacing.lg),
            _countRow('Total sessions', total),
          ],
        ),
      ),
      if (percentage != null)
        _card(
          Row(
            children: [
              IconBadge(
                icon: percentage >= 90
                    ? CupertinoIcons.hand_thumbsup
                    : CupertinoIcons.chat_bubble_text,
                color: c.brandPrimary,
              ),
              const SizedBox(width: SchoolSpacing.md),
              Expanded(
                child: Text(
                  percentage >= 90
                      ? 'Present most days. Keep it up.'
                      : percentage >= 75
                      ? 'A few days missed this month.'
                      : 'Many days missed. Talk to the class teacher.',
                  style: SchoolType.body.copyWith(color: c.textTextPrimary),
                ),
              ),
            ],
          ),
        ),
    ];
  }

  Widget _card(Widget child) => Card(
    child: Padding(
      padding: const EdgeInsets.all(SchoolSpacing.lg),
      child: child,
    ),
  );

  Widget _countRow(String label, int count) {
    return Row(
      children: [
        Expanded(child: Text(label)),
        Text('$count'),
      ],
    );
  }
}
