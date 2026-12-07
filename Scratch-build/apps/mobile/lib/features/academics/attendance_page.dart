import 'package:flutter/material.dart';

import '../../core/errors/api_error.dart';
import '../../core/models/models.dart';
import '../../core/network/api_client.dart';
import '../home/screen_states.dart';
import '../home/section_placeholder.dart';
import 'academic_repository.dart';
import 'student_picker.dart';

/// Family attendance page: the attendance summary for one student
/// over the last 30 days. The student list comes from
/// `GET /api/v1/students` (parents see only linked children).
/// Percentages are derived server-side from records.
class AttendancePage extends StatefulWidget {
  const AttendancePage({super.key, required this.apiClient});

  final ApiClient apiClient;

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
      return SectionPlaceholder(
        title: 'Could not load attendance',
        body: _error!.message,
        state: _error!.code == 'platform.offline'
            ? SectionState.offline
            : SectionState.error,
        onRetry: _load,
      );
    }
    if (_students.isEmpty) {
      return const SectionPlaceholder(
        title: 'No students linked',
        body: 'No student record is visible to this account yet. '
            'Ask your institution to link a student to this account.',
        state: SectionState.empty,
      );
    }
    final summary = _summary;
    return RefreshIndicator(
      onRefresh: _load,
      child: ListView(
        padding: const EdgeInsets.only(bottom: 16),
        children: [
          StudentPicker(
            students: _students,
            selectedId: _selectedStudentId,
            onSelected: _selectStudent,
          ),
          if (_error != null)
            Padding(
              padding: const EdgeInsets.all(16),
              child: Text(
                _error!.message,
                style: TextStyle(
                  color: Theme.of(context).colorScheme.error,
                ),
              ),
            ),
          if (summary == null)
            const SectionPlaceholder(
              title: 'No attendance yet',
              body: 'No sessions in the last 30 days for this student.',
              state: SectionState.empty,
            )
          else ...[
            Padding(
              padding: const EdgeInsets.all(16),
              child: Card(
                child: Padding(
                  padding: const EdgeInsets.all(16),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        'Last 30 days (${summary.from} to ${summary.to})',
                        style: Theme.of(context).textTheme.titleMedium,
                      ),
                      const SizedBox(height: 8),
                      Text(
                        summary.attendancePercentage == null
                            ? 'No sessions recorded'
                            : '${summary.attendancePercentage!.toStringAsFixed(1)}% present',
                        style: Theme.of(context).textTheme.headlineMedium,
                      ),
                      const SizedBox(height: 12),
                      _countRow('Present', summary.present),
                      _countRow('Absent', summary.absent),
                      _countRow('Late', summary.late),
                      _countRow('Excused', summary.excused),
                      _countRow('Total sessions', summary.totalSessions),
                    ],
                  ),
                ),
              ),
            ),
          ],
        ],
      ),
    );
  }

  Widget _countRow(String label, int count) {
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 2),
      child: Row(
        children: [
          Expanded(child: Text(label)),
          Text('$count'),
        ],
      ),
    );
  }
}
