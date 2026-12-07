import 'package:flutter/material.dart';
import 'package:uuid/uuid.dart';

import '../../core/errors/api_error.dart';
import '../../core/models/models.dart';
import '../../core/network/api_client.dart';
import '../academics/academic_repository.dart';
import '../home/screen_states.dart';

/// Marks entry for `/classes/:classId/marks`: the class's
/// assessments, then one assessment's roster with a marks field
/// per student and an absent toggle. Absent stays distinct from
/// zero: an absent student sends `absent: true` with no marks,
/// never a zero.
///
/// Submitting posts `POST /assessment/assessments/{id}/marks`
/// with one entry per roster student; resubmitting replaces the
/// marks. One idempotency key is kept for the attempt and reused
/// on retry. Only assigned teachers may enter marks; the server
/// enforces it and a 403 renders as a permission state.
class MarksEntryPage extends StatefulWidget {
  const MarksEntryPage({
    super.key,
    required this.apiClient,
    required this.classId,
    this.initialSubject,
  });

  final ApiClient apiClient;
  final String classId;
  final String? initialSubject;

  @override
  State<MarksEntryPage> createState() => _MarksEntryPageState();
}

class _MarksEntryPageState extends State<MarksEntryPage> {
  late final AcademicRepository _repo;
  List<AssessmentItem> _assessments = const [];
  AssessmentItem? _selected;
  List<RosterEntry> _roster = const [];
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
      final assessments = await _repo.fetchAssessments();
      if (!mounted) return;
      setState(() {
        _assessments = assessments
            .where((a) => a.structureId == widget.classId)
            .toList(growable: false);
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
      _submitError = null;
      _savedMessage = null;
    });
    try {
      final roster = await _repo.fetchRoster(assessment.structureId);
      final existing = await _repo.fetchMarks(assessment.id);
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
        _roster = roster;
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
              'Enter a mark between 0 and ${assessment.maxMarks} for every student, or mark them absent.',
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

  @override
  Widget build(BuildContext context) {
    final selected = _selected;
    return Scaffold(
      appBar: AppBar(title: Text('Marks entry · ${widget.classId}')),
      body: _loading
          ? ScreenStates.loading()
          : _error != null
              ? ScreenStates.error(_error!, onRetry: _load)
              : selected == null
                  ? _assessments.isEmpty
                      ? ScreenStates.empty(
                          title: 'No assessments for this class',
                          body:
                              'No assessments exist for class ${widget.classId} yet. Create one from the assessments surface, then enter marks here.',
                          actionLabel: 'Retry',
                          onAction: _load,
                        )
                      : ListView.separated(
                          padding: const EdgeInsets.all(16),
                          itemCount: _assessments.length,
                          separatorBuilder: (_, _) =>
                              const SizedBox(height: 8),
                          itemBuilder: (context, index) {
                            final a = _assessments[index];
                            return Card(
                              child: ListTile(
                                title: Text(
                                  a.title ?? '${a.kind} · ${a.heldOn}',
                                ),
                                subtitle: Text(
                                  'Max ${a.maxMarks} · ${a.status}',
                                ),
                                trailing: const Icon(Icons.chevron_right),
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
                            selected.title ?? selected.kind,
                            style: Theme.of(context).textTheme.titleMedium,
                          ),
                          Text('Max marks ${selected.maxMarks}'),
                          const SizedBox(height: 12),
                          if (_roster.isEmpty)
                            ScreenStates.empty(
                              title: 'No students on the roster',
                              body:
                                  'This class has no roster yet, so there is nobody to mark.',
                            )
                          else
                            for (final entry in _roster)
                              Card(
                                child: Padding(
                                  padding: const EdgeInsets.symmetric(
                                    horizontal: 12,
                                    vertical: 4,
                                  ),
                                  child: Row(
                                    children: [
                                      Expanded(
                                        child: Text(entry.studentId),
                                      ),
                                      SizedBox(
                                        width: 96,
                                        child: TextField(
                                          controller:
                                              _controllers[entry.studentId],
                                          enabled:
                                              !(_absent[entry.studentId] ??
                                                  false),
                                          decoration: const InputDecoration(
                                            labelText: 'Marks',
                                            border: OutlineInputBorder(),
                                          ),
                                          keyboardType:
                                              const TextInputType.numberWithOptions(
                                            decimal: true,
                                          ),
                                        ),
                                      ),
                                      const SizedBox(width: 8),
                                      Row(
                                        mainAxisSize: MainAxisSize.min,
                                        children: [
                                          Checkbox(
                                            value:
                                                _absent[entry.studentId] ??
                                                    false,
                                            onChanged: (v) => setState(
                                              () => _absent[entry.studentId] =
                                                  v ?? false,
                                            ),
                                          ),
                                          const Text('Absent'),
                                        ],
                                      ),
                                    ],
                                  ),
                                ),
                              ),
                          if (_submitError != null) ...[
                            const SizedBox(height: 12),
                            Text(
                              _submitError!,
                              style: TextStyle(
                                color: Theme.of(
                                  context,
                                ).colorScheme.error,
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
                            child: Text(
                              _submitting ? 'Saving…' : 'Save marks',
                            ),
                          ),
                          const SizedBox(height: 8),
                          TextButton(
                            onPressed: () =>
                                setState(() => _selected = null),
                            child: const Text('Choose another assessment'),
                          ),
                        ],
                      ),
                    ),
    );
  }
}
