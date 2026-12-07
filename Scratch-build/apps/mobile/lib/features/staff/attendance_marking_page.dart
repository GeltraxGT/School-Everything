import 'package:flutter/material.dart';

import '../../core/auth/biometric_unlock.dart';
import '../../core/errors/api_error.dart';
import '../../core/models/models.dart';
import '../../core/network/api_client.dart';
import '../academics/academic_repository.dart';
import '../home/section_placeholder.dart';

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
    } on ApiError catch (e) {
      if (!mounted) return;
      setState(() {
        _error = e;
        _loading = false;
      });
    }
  }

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
        _savedMessage =
            'Attendance saved for ${_roster.length} student(s).';
      });
    } on ApiError catch (e) {
      if (!mounted) return;
      setState(() => _submitting = false);
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text(e.message)),
      );
    }
  }

  String _studentName(String studentId) {
    final match = _students
        .where((s) => s.id == studentId)
        .firstOrNull;
    return match?.displayName ?? studentId;
  }

  @override
  Widget build(BuildContext context) {
    if (_loading && _structures.isEmpty) {
      return const Center(child: CircularProgressIndicator());
    }
    if (_error != null && _structures.isEmpty) {
      return SectionPlaceholder(
        title: 'Could not load attendance marking',
        body: _error!.message,
        state: _error!.code == 'platform.offline'
            ? SectionState.offline
            : SectionState.error,
        onRetry: _loadStructures,
      );
    }
    if (_structures.isEmpty) {
      return const SectionPlaceholder(
        title: 'No classes assigned',
        body: 'No academic structures are visible to this account yet.',
        state: SectionState.empty,
      );
    }
    return ListView(
      padding: const EdgeInsets.all(16),
      children: [
        if (widget.initialPeriod != null &&
            widget.initialPeriod!.isNotEmpty)
          Padding(
            padding: const EdgeInsets.only(bottom: 12),
            child: Text(
              'Marking period ${widget.initialPeriod} — pick the session for this period below.',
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
        const SizedBox(height: 12),
        if (_selectedStructureId != null) ...[
          if (_sessions.isEmpty)
            const Text('No sessions scheduled for today for this class.')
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
                    child: Text(
                      '${session.startsAt} — ${session.status}',
                    ),
                  ),
              ],
              onChanged: _selectSession,
            ),
        ],
        if (_error != null) ...[
          const SizedBox(height: 12),
          Text(
            _error!.message,
            style: TextStyle(color: Theme.of(context).colorScheme.error),
          ),
        ],
        if (_selectedSessionId != null) ...[
          const SizedBox(height: 12),
          if (_roster.isEmpty)
            const Text('No active students on this roster.')
          else
            for (final entry in _roster)
              Card(
                child: Padding(
                  padding: const EdgeInsets.all(12),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        _studentName(entry.studentId),
                        style: Theme.of(context).textTheme.titleMedium,
                      ),
                      const SizedBox(height: 8),
                      Wrap(
                        spacing: 8,
                        children: [
                          for (final status in const [
                            'present',
                            'absent',
                            'late',
                            'excused',
                          ])
                            ChoiceChip(
                              label: Text(status),
                              selected: _marks[entry.studentId] == status,
                              onSelected: (_) => setState(
                                () => _marks[entry.studentId] = status,
                              ),
                            ),
                        ],
                      ),
                    ],
                  ),
                ),
              ),
          const SizedBox(height: 12),
          FilledButton(
            onPressed: _allMarked && !_submitting ? _submit : null,
            child: _submitting
                ? const Text('Saving…')
                : Text(
                    _allMarked
                        ? 'Submit attendance'
                        : 'Mark every student to submit',
                  ),
          ),
          if (_savedMessage != null) ...[
            const SizedBox(height: 8),
            Text(_savedMessage!),
          ],
        ],
      ],
    );
  }
}
