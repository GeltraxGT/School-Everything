import 'package:flutter/material.dart';

import '../../core/ui/pickers.dart';
import '../../core/auth/biometric_unlock.dart';
import '../../core/errors/api_error.dart';
import '../../core/models/models.dart';
import '../../core/network/api_client.dart';
import '../../core/ui/illustrations.dart';
import '../../core/ui/stepper_flow_scaffold.dart';
import '../../core/ui/vertical_stepper.dart';
import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import '../academics/academic_repository.dart';
import '../campus/campus_widgets.dart';
import '../home/screen_states.dart';
import 'roll.dart';

/// Staff attendance marking: pick a structure, pick one of
/// today's sessions, mark every roster student, submit.
///
/// - Sessions come from `GET /api/v1/attendance/sessions`
///   (requires `attendance.mark`, which the teacher preset has).
/// - The roster comes from `GET /academics/structures/{id}/roster`.
/// - Submitting posts `POST /api/v1/attendance/sessions/{id}/mark`
///   with one record per student; resubmitting replaces the marks.
/// - Nothing is pre-marked. The teacher taps only the absent and late,
///   then the button marks everyone else present: one deliberate tap,
///   so an absent student is never silently recorded present.
/// - Submitting is a high-risk action: when a [biometric] step-up
///   is available the page asks for it first.
class AttendanceMarkingPage extends StatefulWidget {
  const AttendanceMarkingPage({
    super.key,
    required this.apiClient,
    this.biometric,
    this.initialStructureId,
    this.initialPeriod,
    this.initialSlotId,
    this.showTitle = true,
  });

  final ApiClient apiClient;
  final BiometricUnlock? biometric;

  /// The class the route scoped to (`/classes/:classId/attendance`):
  /// pre-selected when it matches a structure the teacher owns.
  /// Sessions carry no period label in the contract, so
  /// [initialPeriod] is shown as the requested period and the
  /// teacher picks the matching session; it never invents a
  /// session for the period.
  final String? initialStructureId;
  final String? initialPeriod;

  /// The timetable slot the teacher tapped on Home. When no session
  /// exists yet for it today, the page opens one for this slot.
  final String? initialSlotId;

  /// False when the host app bar already names the page (the
  /// `/classes/:id/attendance` detail route), so the title is not
  /// shown twice.
  final bool showTitle;

  @override
  State<AttendanceMarkingPage> createState() => _AttendanceMarkingPageState();
}

class _AttendanceMarkingPageState extends State<AttendanceMarkingPage> {
  late final AcademicRepository _repo;
  List<AcademicStructure> _structures = const [];
  String? _selectedStructureId;
  List<AttendanceSession> _sessions = const [];
  String? _selectedSessionId;
  List<RosterEntry> _roster = const [];
  Map<String, StudentRecord> _students = const {};

  /// Roll numbers fit the narrow column in front of the names. Longer
  /// ones ("2026-7A-001") go under the name instead.
  bool _rollColumn = true;

  /// Who was not present when the review opened. They stay listed there
  /// while the teacher corrects them.
  Set<String> _exceptions = const {};
  final Map<String, String> _marks = {};
  final Map<String, String> _notes = {};
  ApiError? _error;
  bool _loading = true;
  bool _submitting = false;
  String? _savedMessage;
  int _step = 0;

  /// The last change marked everyone left present: it runs down the list.
  bool _wave = false;

  String _today() {
    final now = DateTime.now();
    return '${now.year.toString().padLeft(4, '0')}-'
        '${now.month.toString().padLeft(2, '0')}-'
        '${now.day.toString().padLeft(2, '0')}';
  }

  @override
  void initState() {
    super.initState();
    _repo = AcademicRepository(apiClient: widget.apiClient);
    _loadStructures();
  }

  Future<void> _loadStructures() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final structures = await _repo.fetchStructures();
      if (!mounted) return;
      setState(() {
        _structures = structures;
        _loading = false;
      });
      final initial = widget.initialStructureId;
      if (initial != null &&
          initial.isNotEmpty &&
          structures.any((st) => st.id == initial)) {
        await _selectStructure(initial);
      }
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

  Future<void> _selectStructure(String? structureId) async {
    if (structureId == null) return;
    setState(() {
      _selectedStructureId = structureId;
      _selectedSessionId = null;
      _roster = const [];
      _marks.clear();
      _loading = true;
      _error = null;
      _savedMessage = null;
    });
    try {
      final sessions = await _repo.fetchAttendanceSessions(
        structureId: structureId,
        date: _today(),
      );
      if (!mounted) return;
      setState(() {
        _sessions = sessions;
        _loading = false;
      });
      // Only one register today: there is nothing to choose.
      if (widget.initialPeriod == null && sessions.length == 1) {
        await _selectSession(sessions.single.id);
        return;
      }
      final period = widget.initialPeriod;
      if (period != null && period.isNotEmpty) {
        final slotId = widget.initialSlotId;
        var match = sessions
            .where(
              (x) =>
                  (slotId != null && x.timetableSlotId == slotId) ||
                  _sameTime(x.startsAt, period),
            )
            .firstOrNull;
        match ??= await _openSession(structureId, period, slotId);
        if (match != null) await _selectSession(match.id);
      }
    } on ApiError catch (e) {
      if (!mounted) return;
      setState(() {
        _error = e;
        _loading = false;
      });
    } on TransportException catch (e) {
      if (!mounted) return;
      setState(() {
        _error = toApiError(e);
        _loading = false;
      });
    }
  }

  /// No register exists for the tapped period yet: open today's.
  /// A refusal is shown as plain words, never a permission code.
  Future<AttendanceSession?> _openSession(
    String structureId,
    String period,
    String? slotId,
  ) async {
    setState(() => _loading = true);
    try {
      final created = await _repo.createAttendanceSession(
        structureId: structureId,
        date: _today(),
        startsAt: period,
        timetableSlotId: slotId,
      );
      if (!mounted) return null;
      setState(() => _sessions = [..._sessions, created]);
      return created;
    } on ApiError catch (e) {
      if (!mounted) return null;
      setState(() {
        _error = e.isForbidden || e.statusCode == 403
            ? const ApiError(
                code: 'identity.forbidden',
                module: 'attendance',
                message:
                    "Today's register for this period isn't open yet, and "
                    'your account cannot open it. Ask your school admin.',
              )
            : e;
        _loading = false;
      });
      return null;
    }
  }

  /// `09:00` vs `09:00:00`: compares the HH:MM prefix.
  bool _sameTime(String a, String b) =>
      a.length >= 5 && b.length >= 5 && a.substring(0, 5) == b.substring(0, 5);

  Future<void> _selectSession(String? sessionId) async {
    if (sessionId == null || _selectedStructureId == null) return;
    setState(() {
      _selectedSessionId = sessionId;
      _marks.clear();
      _loading = true;
    });
    try {
      final roster = await _repo.fetchRoster(_selectedStructureId!);
      final students = await _repo.fetchStudentsById(
        roster.map((e) => e.studentId),
        structureId: _selectedStructureId,
      );
      final existing = await _repo.fetchSessionRecords(sessionId);
      if (!mounted) return;
      setState(() {
        _students = students;
        _roster = byRoll(roster.where((r) => r.isActive), students);
        _rollColumn = rollsFitColumn(students.values);
        for (final record in existing) {
          _marks[record.studentId] = record.status;
        }
        _loading = false;
        _step = 1;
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
        _error = toApiError(e);
        _loading = false;
      });
    }
  }

  bool get _allMarked =>
      _roster.isNotEmpty &&
      _roster.every((entry) => _marks.containsKey(entry.studentId));

  Future<void> _submit() async {
    final sessionId = _selectedSessionId;
    if (sessionId == null || !_allMarked) return;
    final biometric = widget.biometric;
    if (biometric != null) {
      final ok = await biometric.authenticate(
        reason: 'Confirm it is you before submitting attendance.',
      );
      if (!ok) return;
    }
    setState(() => _submitting = true);
    try {
      await _repo.markAttendance(
        sessionId: sessionId,
        records: [
          for (final entry in _roster)
            {
              'student_id': entry.studentId,
              'status': _marks[entry.studentId]!,
              if (_notes[entry.studentId]?.isNotEmpty == true)
                'note': _notes[entry.studentId]!,
            },
        ],
      );
      if (!mounted) return;
      setState(() {
        _submitting = false;
        _savedMessage = 'Attendance saved for ${_roster.length} student(s).';
      });
    } on ApiError catch (e) {
      if (!mounted) return;
      setState(() => _submitting = false);
      ScaffoldMessenger.of(
        context,
      ).showSnackBar(SnackBar(content: Text(e.message)));
    } on TransportException catch (e) {
      // The marks stay on screen, so submitting again is one tap.
      if (!mounted) return;
      setState(() => _submitting = false);
      ScaffoldMessenger.of(
        context,
      ).showSnackBar(SnackBar(content: Text(e.message)));
    }
  }

  String _studentName(String studentId) =>
      _students[studentId]?.displayName ?? unnamedStudent(studentId);

  int get _left =>
      _roster.where((e) => !_marks.containsKey(e.studentId)).length;

  /// Fills only the blanks: an absent or late mark is never overwritten.
  void _markRestPresent() => setState(() {
    _wave = true;
    for (final e in _roster) {
      _marks.putIfAbsent(e.studentId, () => 'present');
    }
  });

  String get _markLabel => switch (_left) {
    0 => _reviewLabel,
    1 when _roster.length > 1 => 'Mark the last one present',
    final left when left == _roster.length => 'Mark all present',
    final left => 'Mark the other $left present',
  };

  int _count(String status) =>
      _roster.where((e) => _marks[e.studentId] == status).length;

  /// Short enough for one line, so the button never changes height.
  String get _reviewLabel {
    final (absent, late) = (_count('absent'), _count('late'));
    final away = [if (absent > 0) '$absent absent', if (late > 0) '$late late'];
    return 'Review · ${away.isEmpty ? 'nobody absent' : away.join(', ')}';
  }

  void _back() {
    if (_step > 0) setState(() => _step--);
  }

  void _next() {
    if (_step == 0 && _selectedSessionId != null) {
      setState(() => _step = 1);
    } else if (_step == 1 && !_allMarked) {
      _markRestPresent();
    } else if (_step == 1) {
      setState(() {
        _wave = false;
        _exceptions = {
          for (final e in _roster)
            if (_marks[e.studentId] != 'present') e.studentId,
        };
        _step = 2;
      });
    } else if (_step == 2) {
      _submit();
    }
  }

  bool get _canContinue => switch (_step) {
    0 => _selectedSessionId != null && !_loading,
    1 => _roster.isNotEmpty && !_loading,
    _ => _allMarked && !_submitting,
  };

  List<VerticalStep> get _steps => [
    for (final (i, t) in const [
      'Pick period',
      'Mark',
      'Review & submit',
    ].indexed)
      VerticalStep(
        title: t,
        subtitle: switch (i) {
          0 when _step > 0 => _periodSummary,
          1 when _step > 1 => '${_count('present')} present',
          _ => null,
        },
        state: i < _step
            ? VerticalStepState.complete
            : i == _step
            ? VerticalStepState.active
            : VerticalStepState.upcoming,
      ),
  ];

  String? get _periodSummary {
    final session = _sessions
        .where((x) => x.id == _selectedSessionId)
        .firstOrNull;
    final structure = _structures
        .where((x) => x.id == _selectedStructureId)
        .firstOrNull;
    if (session == null) return null;
    return '${structure?.displayName ?? ''} ${session.startsAt}'.trim();
  }

  @override
  Widget build(BuildContext context) {
    if (_loading && _structures.isEmpty) {
      return ScreenStates.loading();
    }
    if (_error != null && _structures.isEmpty) {
      return ScreenStates.error(
        _error!,
        title: 'Could not load attendance marking',
        onRetry: _loadStructures,
      );
    }
    if (_structures.isEmpty) {
      return ScreenStates.empty(
        title: 'No classes assigned',
        body: 'No academic structures are visible to this account yet.',
      );
    }
    return StepperFlowScaffold(
      embedded: true,
      scrollAll: true,
      title: widget.showTitle ? 'Mark attendance' : '',
      subtitle: 'Three quick steps',
      instruction: switch (_step) {
        0 => 'Pick the class and the period you are marking.',
        1 => 'Tap A or L. One tap marks the rest present.',
        _ => 'Check the totals, then submit the register.',
      },
      illustration: SchoolIllustrations.image(
        SchoolIllustrations.attendance,
        semanticsLabel: 'Attendance illustration',
      ),
      steps: _steps,
      stepBody: switch (_step) {
        0 => _pickStep(context),
        1 => _markStep(context),
        _ => _reviewStep(context),
      },
      canContinue: _canContinue,
      isSubmitting: _submitting,
      onBack: _back,
      onContinue: _next,
      continueLabel: switch (_step) {
        0 => 'Continue',
        1 => _roster.isEmpty || _loading ? 'Continue' : _markLabel,
        _ => _savedMessage != null ? 'Update attendance' : 'Submit attendance',
      },
    );
  }

  Widget _pickStep(BuildContext context) {
    final colors = schoolColorsOf(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (widget.initialPeriod != null && widget.initialPeriod!.isNotEmpty)
          Padding(
            padding: EdgeInsets.only(bottom: SchoolSpacing.md),
            child: Text(
              'Period ${widget.initialPeriod} requested.',
              style: SchoolType.caption.copyWith(
                color: colors.textTextSecondary,
              ),
            ),
          ),
        SheetDropdown<String>(
          label: 'Class / section',
          value: _selectedStructureId,
          options: [
            for (final structure in _structures)
              (structure.id, structure.displayName),
          ],
          onChanged: _selectStructure,
        ),
        SizedBox(height: SchoolSpacing.md),
        if (_selectedStructureId != null) ...[
          if (_sessions.isEmpty)
            Text(
              'No sessions scheduled for today for this class.',
              style: SchoolType.body.copyWith(color: colors.textTextSecondary),
            )
          else
            SheetDropdown<String>(
              label: 'Session today',
              value: _selectedSessionId,
              options: [
                for (final session in _sessions)
                  (
                    session.id,
                    '${session.startsAt} — ${humanizeStatus(session.status)}',
                  ),
              ],
              onChanged: _selectSession,
            ),
        ],
        if (_error != null) ...[
          SizedBox(height: SchoolSpacing.md),
          Text(
            _error!.message,
            style: SchoolType.body.copyWith(color: colors.statusDanger),
          ),
        ],
      ],
    );
  }

  Widget _markStep(BuildContext context) {
    final colors = schoolColorsOf(context);
    if (_loading) return ScreenStates.loading(rows: 2);
    if (_roster.isEmpty) {
      return Text(
        'No active students on this roster.',
        style: SchoolType.body.copyWith(color: colors.textTextSecondary),
      );
    }
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Row(
          children: [
            if (_rollColumn) const RollCell('Roll'),
            Text(
              _roster.length == 1 ? '1 student' : '${_roster.length} students',
              style: SchoolType.caption.copyWith(
                color: colors.textTextSecondary,
              ),
            ),
          ],
        ),
        const SizedBox(height: SchoolSpacing.xs),
        for (final (i, entry) in _roster.indexed) _row(i, entry),
      ],
    );
  }

  Widget _row(int i, RosterEntry entry) {
    final roll = rollOf(_students[entry.studentId]);
    return _RosterRow(
      key: ValueKey(entry.studentId),
      // Below the fold nobody sees a delay, so it stops at 12.
      delay: _wave
          ? Duration(milliseconds: 30 * i.clamp(0, 12))
          : Duration.zero,
      roll: roll,
      rollColumn: _rollColumn,
      name: _studentName(entry.studentId),
      status: _marks[entry.studentId],
      onChanged: (v) => setState(() {
        _wave = false;
        _savedMessage = null; // What is on screen is no longer what was sent.
        _marks[entry.studentId] = v;
      }),
    );
  }

  Widget _reviewStep(BuildContext context) {
    final colors = schoolColorsOf(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        StepperReviewRow(label: 'Period', value: _periodSummary ?? ''),
        StepperReviewRow(label: 'Present', value: '${_count('present')}'),
        StepperReviewRow(label: 'Absent', value: '${_count('absent')}'),
        StepperReviewRow(label: 'Late', value: '${_count('late')}'),
        if (_count('excused') > 0)
          StepperReviewRow(label: 'Excused', value: '${_count('excused')}'),
        if (_exceptions.isNotEmpty) ...[
          const SizedBox(height: SchoolSpacing.md),
          Text(
            'Not present',
            style: SchoolType.body.copyWith(
              color: colors.textTextPrimary,
              fontWeight: FontWeight.w600,
            ),
          ),
          const SizedBox(height: SchoolSpacing.xs),
          for (final (i, entry) in _roster.indexed)
            if (_exceptions.contains(entry.studentId)) _row(i, entry),
        ],
        if (_savedMessage != null)
          Padding(
            padding: EdgeInsets.only(top: SchoolSpacing.sm),
            child: Text(
              _savedMessage!,
              style: SchoolType.body.copyWith(color: colors.statusSuccess),
            ),
          ),
      ],
    );
  }
}

/// One student: roll number, whole name, and three separate P / A / L
/// buttons, with a line under the row. A long name
/// wraps and the row grows; it is never cut, because two students can
/// share the first half of a name.
class _RosterRow extends StatelessWidget {
  const _RosterRow({
    super.key,
    required this.delay,
    required this.name,
    required this.roll,
    required this.rollColumn,
    required this.status,
    required this.onChanged,
  });

  final Duration delay;
  final String name;

  /// Null when the school has not given one yet: shown as a dash.
  final String? roll;
  final bool rollColumn;
  final String? status;
  final ValueChanged<String> onChanged;

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    final caption = [
      if (!rollColumn) roll == null ? 'No roll number' : 'Roll $roll',
      if (status == 'excused') 'Excused',
    ].join(' · ');
    final student = Row(
      children: [
        if (rollColumn) RollCell(roll ?? '–'),
        Expanded(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                name,
                style: SchoolType.body.copyWith(
                  color: colors.textTextPrimary,
                  fontWeight: FontWeight.w500,
                ),
              ),
              if (caption.isNotEmpty)
                Text(
                  caption,
                  style: SchoolType.caption.copyWith(
                    color: colors.textTextSecondary,
                  ),
                ),
            ],
          ),
        ),
      ],
    );
    final buttons = Row(
      mainAxisSize: MainAxisSize.min,
      spacing: SchoolSpacing.sm,
      children: [
        for (final (code, value, word) in const [
          ('P', 'present', 'Present'),
          ('A', 'absent', 'Absent'),
          ('L', 'late', 'Late'),
        ])
          MarkButton(
            code: code,
            label: '$name $word',
            color: value == 'absent'
                ? colors.statusDanger
                : value == 'late'
                ? colors.statusWarning
                : colors.statusSuccess,
            selected: status == value,
            delay: delay,
            onTap: () => onChanged(value),
          ),
      ],
    );
    // Large phone text: the buttons go under the name so both have room.
    final large = MediaQuery.textScalerOf(context).scale(1) > 1.3;
    return Container(
      padding: const EdgeInsets.symmetric(vertical: SchoolSpacing.sm),
      decoration: BoxDecoration(
        border: Border(bottom: BorderSide(color: colors.surfaceBorder)),
      ),
      child: large
          ? Column(
              crossAxisAlignment: CrossAxisAlignment.end,
              children: [
                student,
                const SizedBox(height: SchoolSpacing.xs),
                buttons,
              ],
            )
          : Row(
              children: [
                Expanded(child: student),
                const SizedBox(width: SchoolSpacing.md),
                buttons,
              ],
            ),
    );
  }
}
