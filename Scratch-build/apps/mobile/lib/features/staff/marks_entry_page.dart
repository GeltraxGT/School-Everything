import 'package:flutter/cupertino.dart' show CupertinoIcons;
import 'package:flutter/material.dart';
import 'package:uuid/uuid.dart';

import '../../core/errors/api_error.dart';
import '../../core/format/dates.dart';
import '../../core/models/models.dart';
import '../../core/network/api_client.dart';
import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import '../academics/academic_repository.dart';
import '../campus/campus_widgets.dart';
import '../home/screen_states.dart';
import 'roll.dart';

/// Marks entry for `/classes/:classId/marks`, or for every class at
/// `/enter-marks` (no [classId]): the tests still open for marks, then one assessment's roster with a marks field
/// per student and an absent toggle. Absent stays distinct from
/// zero: an absent student sends `absent: true` with no marks,
/// never a zero.
///
/// Submitting posts `POST /assessment/assessments/{id}/marks`
/// with one entry per roster student; resubmitting replaces the
/// marks. One idempotency key is kept for the attempt and reused
/// on retry. The server checks the marks permission, not whether the
/// teacher takes this class.
class MarksEntryPage extends StatefulWidget {
  const MarksEntryPage({
    super.key,
    required this.apiClient,
    this.classId,
    this.staffUserId,
    this.initialSubject,
  });

  final ApiClient apiClient;
  final String? classId;

  /// With no [classId], keeps the list to the classes this teacher has on
  /// the timetable.
  final String? staffUserId;
  final String? initialSubject;

  @override
  State<MarksEntryPage> createState() => _MarksEntryPageState();
}

class _MarksEntryPageState extends State<MarksEntryPage> {
  late final AcademicRepository _repo;
  List<AssessmentItem> _assessments = const [];
  Map<String, String> _classNames = const {};
  AssessmentItem? _selected;
  List<RosterEntry> _roster = const [];
  Map<String, StudentRecord> _students = const {};
  final Map<String, TextEditingController> _controllers = {};
  final Map<String, bool> _absent = {};
  ApiError? _error;
  bool _loading = true;
  bool _submitting = false;
  String? _submitError;
  String? _submitKey;
  String? _savedMessage;

  @override
  void initState() {
    super.initState();
    _repo = AcademicRepository(apiClient: widget.apiClient);
    _load();
  }

  @override
  void dispose() {
    for (final c in _controllers.values) {
      c.dispose();
    }
    super.dispose();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      // Only tests the server still takes marks for, asked for by status:
      // its plain list starts with the oldest, long since published.
      final open = {
        for (final page in await Future.wait([
          for (final status in const ['draft', 'marks_open', 'moderated'])
            _repo.fetchAssessments(status: status),
        ]))
          for (final a in page) a.id: a,
      }.values;
      var classNames = const <String, String>{};
      var mine = {?widget.classId};
      if (widget.classId == null) {
        try {
          final (structures, slots) = await (
            _repo.fetchStructures(),
            _repo.fetchTimetable(staffUserId: widget.staffUserId),
          ).wait;
          classNames = {for (final s in structures) s.id: s.name};
          mine = {for (final s in slots) s.structureId};
        } catch (_) {
          // Then every open test is listed, without its class name.
        }
      }
      if (!mounted) return;
      setState(() {
        _assessments = [
          for (final a in open)
            if (mine.isEmpty || mine.contains(a.structureId)) a,
        ]..sort((a, b) => b.heldOn.compareTo(a.heldOn));
        _classNames = classNames;
        _loading = false;
      });
    } catch (e) {
      if (!mounted) return;
      setState(() {
        _error = toApiError(e);
        _loading = false;
      });
    }
  }

  Future<void> _selectAssessment(AssessmentItem assessment) async {
    setState(() {
      _selected = assessment;
      _loading = true;
      _error = null;
      _submitKey = null;
      _submitError = null;
      _savedMessage = null;
    });
    try {
      final roster = await _repo.fetchRoster(assessment.structureId);
      final existing = await _repo.fetchMarks(assessment.id);
      final students = await _repo.fetchStudentsById(
        roster.map((e) => e.studentId),
        structureId: assessment.structureId,
      );
      if (!mounted) return;
      for (final c in _controllers.values) {
        c.dispose();
      }
      _controllers.clear();
      _absent.clear();
      for (final entry in roster) {
        final mark = existing
            .where((m) => m.studentId == entry.studentId)
            .firstOrNull;
        _controllers[entry.studentId] = TextEditingController(
          text: mark?.marks == null ? '' : _trimNumber(mark!.marks!),
        );
        _absent[entry.studentId] = mark?.absent ?? false;
      }
      setState(() {
        _roster = byRoll(roster, students);
        _students = students;
        _loading = false;
      });
    } catch (e) {
      if (!mounted) return;
      setState(() {
        _error = toApiError(e);
        _loading = false;
      });
    }
  }

  String _trimNumber(double value) {
    return value == value.truncateToDouble()
        ? value.truncate().toString()
        : value.toString();
  }

  Future<void> _submit() async {
    final assessment = _selected;
    if (assessment == null || _submitting) return;
    final marks = <Map<String, dynamic>>[];
    for (final entry in _roster) {
      final absent = _absent[entry.studentId] ?? false;
      if (absent) {
        marks.add({'student_id': entry.studentId, 'absent': true});
        continue;
      }
      final text = _controllers[entry.studentId]?.text.trim() ?? '';
      if (text.isEmpty) continue;
      final value = double.tryParse(text);
      if (value == null || value < 0 || value > assessment.maxMarks) {
        setState(
          () => _submitError =
              'Enter a mark between 0 and ${formatMarks(assessment.maxMarks)} for every student, or mark them absent.',
        );
        return;
      }
      marks.add({'student_id': entry.studentId, 'marks': value});
    }
    if (marks.isEmpty) {
      setState(() => _submitError = 'Enter at least one mark.');
      return;
    }
    _submitKey ??= const Uuid().v4();
    setState(() {
      _submitting = true;
      _submitError = null;
    });
    try {
      await _repo.submitMarks(
        assessmentId: assessment.id,
        marks: marks,
        idempotencyKey: _submitKey,
      );
      _submitKey = null;
      if (!mounted) return;
      setState(() {
        _submitting = false;
        _savedMessage = 'Marks saved for ${marks.length} student(s).';
      });
    } catch (e) {
      if (!mounted) return;
      setState(() {
        _submitError = toApiError(e).message;
        _submitting = false;
      });
    }
  }

  List<Widget> _rows(BuildContext context) {
    final colors = schoolColorsOf(context);
    final caption = SchoolType.caption.copyWith(
      color: colors.textTextSecondary,
    );
    final rollColumn = rollsFitColumn(_students.values);
    // Large phone text: the box and button go under the name.
    final large = MediaQuery.textScalerOf(context).scale(1) > 1.3;
    return [
      Padding(
        padding: const EdgeInsets.symmetric(horizontal: SchoolSpacing.lg),
        child: Row(
          children: [
            if (rollColumn) const RollCell('Roll'),
            Expanded(child: Text('Tap A if absent', style: caption)),
          ],
        ),
      ),
      const SizedBox(height: SchoolSpacing.xs),
      for (final entry in _roster)
        _row(context, entry, rollColumn: rollColumn, large: large),
    ];
  }

  Widget _row(
    BuildContext context,
    RosterEntry entry, {
    required bool rollColumn,
    required bool large,
  }) {
    final colors = schoolColorsOf(context);
    final id = entry.studentId;
    final name = _students[id]?.displayName ?? unnamedStudent(id);
    final roll = rollOf(_students[id]);
    final absent = _absent[id] ?? false;
    final student = Row(
      children: [
        if (rollColumn) RollCell(roll ?? '–'),
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                name,
                style: SchoolType.body.copyWith(fontWeight: FontWeight.w500),
              ),
              if (!rollColumn)
                Text(
                  roll == null ? 'No roll number' : 'Roll $roll',
                  style: SchoolType.caption.copyWith(
                    color: colors.textTextSecondary,
                  ),
                ),
            ],
          ),
        ),
      ],
    );
    final controls = Row(
      mainAxisSize: MainAxisSize.min,
      spacing: SchoolSpacing.sm,
      children: [
        SizedBox(
          width: 96,
          child: TextField(
            controller: _controllers[id],
            enabled: !absent,
            decoration: const InputDecoration(
              labelText: 'Marks',
              // Leaves room for the word at large text.
              contentPadding: EdgeInsets.symmetric(
                horizontal: SchoolSpacing.md,
                vertical: SchoolSpacing.lg,
              ),
            ),
            keyboardType: const TextInputType.numberWithOptions(decimal: true),
          ),
        ),
        MarkButton(
          code: 'A',
          label: '$name Absent',
          color: colors.statusDanger,
          selected: absent,
          onTap: () => setState(() => _absent[id] = !absent),
        ),
      ],
    );
    return Card(
      key: ValueKey(id),
      child: Padding(
        padding: const EdgeInsets.symmetric(
          horizontal: SchoolSpacing.lg,
          vertical: SchoolSpacing.sm,
        ),
        child: large
            ? Column(
                crossAxisAlignment: CrossAxisAlignment.end,
                spacing: SchoolSpacing.sm,
                children: [student, controls],
              )
            : Row(
                children: [
                  Expanded(child: student),
                  const SizedBox(width: SchoolSpacing.sm),
                  controls,
                ],
              ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final selected = _selected;
    return Scaffold(
      appBar: AppBar(title: const Text('Marks entry')),
      body: _loading
          ? ScreenStates.loading()
          : _error != null
          ? ScreenStates.error(
              _error!,
              onRetry: selected == null
                  ? _load
                  : () => _selectAssessment(selected),
            )
          : selected == null
          ? _assessments.isEmpty
                ? ScreenStates.empty(
                    title: 'No tests waiting for marks',
                    body: 'Tests show here until their marks are approved.',
                    actionLabel: 'Retry',
                    onAction: _load,
                  )
                : ListView.separated(
                    padding: const EdgeInsets.all(16),
                    itemCount: _assessments.length,
                    // The card margin gives the 8 gap.
                    separatorBuilder: (_, _) => const SizedBox.shrink(),
                    itemBuilder: (context, index) {
                      final a = _assessments[index];
                      return Card(
                        child: ListTile(
                          title: Text(
                            a.title ??
                                '${humanizeStatus(a.kind)} · ${formatIsoDate(a.heldOn)}',
                          ),
                          subtitle: Text(
                            [
                              ?_classNames[a.structureId],
                              formatIsoDate(a.heldOn),
                              'Max ${formatMarks(a.maxMarks)}',
                            ].join(' · '),
                          ),
                          trailing: const Icon(CupertinoIcons.chevron_right),
                          onTap: () => _selectAssessment(a),
                        ),
                      );
                    },
                  )
          : RefreshIndicator(
              onRefresh: () => _selectAssessment(selected),
              child: ListView(
                padding: const EdgeInsets.all(16),
                children: [
                  Text(
                    selected.title ?? humanizeStatus(selected.kind),
                    style: sectionTitleStyle(context),
                  ),
                  const SizedBox(height: 4),
                  Text('Max marks ${formatMarks(selected.maxMarks)}'),
                  const SizedBox(height: 12),
                  if (_roster.isEmpty)
                    ScreenStates.empty(
                      title: 'No students on the roster',
                      body:
                          'This class has no roster yet, so there is nobody to mark.',
                    )
                  else
                    ..._rows(context),
                  if (_submitError != null) ...[
                    const SizedBox(height: 12),
                    Text(
                      _submitError!,
                      style: TextStyle(
                        color: Theme.of(context).colorScheme.error,
                      ),
                    ),
                  ],
                  if (_savedMessage != null) ...[
                    const SizedBox(height: 12),
                    Text(_savedMessage!),
                  ],
                  const SizedBox(height: 16),
                  FilledButton(
                    onPressed: _submitting ? null : _submit,
                    child: Text(_submitting ? 'Saving…' : 'Save marks'),
                  ),
                  const SizedBox(height: 8),
                  TextButton(
                    onPressed: () => setState(() => _selected = null),
                    child: const Text('Choose another assessment'),
                  ),
                ],
              ),
            ),
    );
  }
}
