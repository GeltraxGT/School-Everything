import 'package:flutter/material.dart';

import '../../core/auth/biometric_unlock.dart';
import '../../core/errors/api_error.dart';
import '../../core/models/models.dart';
import '../../core/network/api_client.dart';
import '../../core/ui/illustrations.dart';
import '../../core/ui/motion.dart';
import '../../core/ui/stepper_flow_scaffold.dart';
import '../../core/ui/vertical_stepper.dart';
import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import '../academics/academic_repository.dart';
import '../home/screen_states.dart';

/// Staff attendance marking: pick a structure, pick one of
/// today's sessions, mark every roster student, submit.
///
/// - Sessions come from `GET /api/v1/attendance/sessions`
///   (requires `attendance.mark`, which the teacher preset has).
/// - The roster comes from `GET /academics/structures/{id}/roster`.
/// - Submitting posts `POST /api/v1/attendance/sessions/{id}/mark`
///   with one record per student; resubmitting replaces the marks.
/// - Nothing is pre-marked: every student starts unmarked and the
///   submit stays disabled until each one has a status, so an
///   absent student is never silently recorded present.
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
  List<StudentRecord> _students = const [];
  final Map<String, String> _marks = {};
  final Map<String, String> _notes = {};
  ApiError? _error;
  bool _loading = true;
  bool _submitting = false;
  String? _savedMessage;
  int _step = 0;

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
      final students = await _repo.fetchMyStudents();
      final existing = await _repo.fetchSessionRecords(sessionId);
      if (!mounted) return;
      setState(() {
        _roster = roster.where((r) => r.isActive).toList(growable: false);
        _students = students;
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
    }
  }

  String _studentName(String studentId) {
    final match = _students.where((s) => s.id == studentId).firstOrNull;
    return match?.displayName ?? studentId;
  }

  int _count(String status) =>
      _roster.where((e) => _marks[e.studentId] == status).length;

  String get _reviewLabel {
    final late = _count('late');
    return 'Review ${_count('present')} present · ${_count('absent')} absent'
        '${late > 0 ? ' · $late late' : ''}';
  }

  void _back() {
    if (_step > 0) setState(() => _step--);
  }

  void _next() {
    if (_step == 0 && _selectedSessionId != null) {
      setState(() => _step = 1);
    } else if (_step == 1 && _allMarked) {
      setState(() => _step = 2);
    } else if (_step == 2) {
      _submit();
    }
  }

  bool get _canContinue => switch (_step) {
    0 => _selectedSessionId != null && !_loading,
    1 => _allMarked,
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
        1 => 'Mark every student. Nothing is pre-marked.',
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
        1 => _allMarked ? _reviewLabel : 'Mark every student to review',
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
        DropdownButtonFormField<String>(
          initialValue: _selectedStructureId,
          decoration: const InputDecoration(
            labelText: 'Class / section',
            border: OutlineInputBorder(),
          ),
          items: [
            for (final structure in _structures)
              DropdownMenuItem(
                value: structure.id,
                child: Text(structure.displayName),
              ),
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
            DropdownButtonFormField<String>(
              initialValue: _selectedSessionId,
              decoration: const InputDecoration(
                labelText: 'Session today',
                border: OutlineInputBorder(),
              ),
              items: [
                for (final session in _sessions)
                  DropdownMenuItem(
                    value: session.id,
                    child: Text('${session.startsAt} — ${session.status}'),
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
        Align(
          alignment: Alignment.centerRight,
          child: TextButton(
            onPressed: () => setState(() {
              for (final e in _roster) {
                _marks[e.studentId] = 'present';
              }
            }),
            child: const Text('Mark all present'),
          ),
        ),
        for (final entry in _roster)
          _RosterRow(
            name: _studentName(entry.studentId),
            status: _marks[entry.studentId],
            onChanged: (v) => setState(() => _marks[entry.studentId] = v),
          ),
      ],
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
        StepperReviewRow(label: 'Excused', value: '${_count('excused')}'),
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

/// One 56pt roster row with a P / A / L segmented pill.
class _RosterRow extends StatelessWidget {
  const _RosterRow({
    required this.name,
    required this.status,
    required this.onChanged,
  });

  final String name;
  final String? status;
  final ValueChanged<String> onChanged;

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    final minTarget = schoolMinTarget(context);
    return ConstrainedBox(
      constraints: const BoxConstraints(minHeight: 56),
      child: Row(
        children: [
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
                  maxLines: 2,
                  overflow: TextOverflow.ellipsis,
                ),
                if (status == 'excused')
                  Text(
                    'Excused',
                    style: SchoolType.caption.copyWith(
                      color: colors.textTextSecondary,
                    ),
                  ),
              ],
            ),
          ),
          SizedBox(width: SchoolSpacing.sm),
          Container(
            decoration: BoxDecoration(
              color: colors.surfaceChip,
              borderRadius: BorderRadius.circular(SchoolRadius.pill),
            ),
            child: Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                for (final (code, value, word) in const [
                  ('P', 'present', 'Present'),
                  ('A', 'absent', 'Absent'),
                  ('L', 'late', 'Late'),
                ])
                  Semantics(
                    button: true,
                    selected: status == value,
                    label: '$name $word',
                    excludeSemantics: true,
                    child: Pressable(
                      onTap: () => onChanged(value),
                      child: AnimatedContainer(
                        duration: motionDur(context, SchoolMotion.press),
                        curve: kMotionEasing,
                        width: minTarget,
                        height: minTarget,
                        alignment: Alignment.center,
                        decoration: BoxDecoration(
                          color: status == value
                              ? (value == 'absent'
                                    ? colors.statusDanger
                                    : value == 'late'
                                    ? colors.statusWarning
                                    : colors.brandPrimary)
                              : Colors.transparent,
                          borderRadius: BorderRadius.circular(
                            SchoolRadius.pill,
                          ),
                        ),
                        child: Text(
                          code,
                          style: SchoolType.body.copyWith(
                            fontWeight: FontWeight.w600,
                            color: status == value
                                ? colors.brandOnPrimary
                                : colors.textTextSecondary,
                          ),
                        ),
                      ),
                    ),
                  ),
              ],
            ),
          ),
        ],
      ),
    );
  }
}
