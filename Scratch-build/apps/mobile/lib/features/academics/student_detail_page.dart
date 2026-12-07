import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../../core/errors/api_error.dart';
import '../../core/models/models.dart';
import '../../core/network/api_client.dart';
import '../campus/campus_widgets.dart';
import '../home/screen_states.dart';
import 'academic_repository.dart';
import 'student_picker.dart';

/// Student detail for `/students/:id`: the record from
/// `GET /api/v1/students/{studentId}`, with links back to the
/// screens scoped to this child. The server enforces ownership:
/// a parent asking for an unlinked child gets a 403, rendered as
/// a permission state, never another child's record.
class StudentDetailPage extends StatefulWidget {
  const StudentDetailPage({
    super.key,
    required this.apiClient,
    required this.studentId,
  });

  final ApiClient apiClient;
  final String studentId;

  @override
  State<StudentDetailPage> createState() => _StudentDetailPageState();
}

class _StudentDetailPageState extends State<StudentDetailPage> {
  late final AcademicRepository _repo;
  StudentRecord? _student;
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
      final student = await _repo.fetchStudent(widget.studentId);
      AttendanceSummary? summary;
      try {
        final range = last30Days();
        summary = await _repo.fetchAttendanceSummary(
          studentId: student.id,
          from: range.from,
          to: range.to,
        );
      } on ApiError {
        summary = null;
      } on TransportException {
        summary = null;
      }
      if (!mounted) return;
      setState(() {
        _student = student;
        _summary = summary;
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

  @override
  Widget build(BuildContext context) {
    final student = _student;
    return Scaffold(
      appBar: AppBar(
        title: Text(student == null ? 'Student' : student.displayName),
      ),
      body: _loading
          ? ScreenStates.loading()
          : _error != null
              ? ScreenStates.error(_error!, onRetry: _load)
              : student == null
                  ? ScreenStates.empty(
                      title: 'Student not found',
                      body: 'This student record is not available.',
                    )
                  : RefreshIndicator(
                      onRefresh: _load,
                      child: ListView(
                        padding: const EdgeInsets.all(16),
                        children: [
                          Card(
                            child: Padding(
                              padding: const EdgeInsets.all(16),
                              child: Column(
                                crossAxisAlignment: CrossAxisAlignment.start,
                                children: [
                                  Text(
                                    student.displayName,
                                    style: Theme.of(
                                      context,
                                    ).textTheme.titleLarge,
                                  ),
                                  const SizedBox(height: 8),
                                  DetailRow(
                                    label: 'Status',
                                    value: student.enrollmentStatus,
                                  ),
                                  if (student.admissionNumber != null)
                                    DetailRow(
                                      label: 'Admission number',
                                      value: student.admissionNumber!,
                                    ),
                                  if (student.rollNumber != null)
                                    DetailRow(
                                      label: 'Roll number',
                                      value: student.rollNumber!,
                                    ),
                                  if (student.dateOfBirth != null)
                                    DetailRow(
                                      label: 'Date of birth',
                                      value: student.dateOfBirth!,
                                    ),
                                ],
                              ),
                            ),
                          ),
                          const SizedBox(height: 16),
                          if (_summary != null) ...[
                            Card(
                              child: Padding(
                                padding: const EdgeInsets.all(16),
                                child: Column(
                                  crossAxisAlignment: CrossAxisAlignment.start,
                                  children: [
                                    Text(
                                      'Attendance, last 30 days',
                                      style: Theme.of(
                                        context,
                                      ).textTheme.titleMedium,
                                    ),
                                    const SizedBox(height: 8),
                                    Text(
                                      _summary!.attendancePercentage == null
                                          ? 'No sessions recorded'
                                          : '${_summary!.attendancePercentage!.toStringAsFixed(1)}% present '
                                              '(${_summary!.present} present, '
                                              '${_summary!.absent} absent)',
                                    ),
                                  ],
                                ),
                              ),
                            ),
                            const SizedBox(height: 16),
                          ],
                          _link(
                            context,
                            label: 'Attendance',
                            icon: Icons.check_circle_outline,
                            location:
                                '/learning/attendance?child=${student.id}',
                          ),
                          _link(
                            context,
                            label: 'Results',
                            icon: Icons.school_outlined,
                            location:
                                '/learning/results?child=${student.id}',
                          ),
                          _link(
                            context,
                            label: 'Fees',
                            icon: Icons.receipt_long_outlined,
                            location: '/fees?child=${student.id}',
                          ),
                          _link(
                            context,
                            label: 'Messages',
                            icon: Icons.chat_bubble_outline,
                            location: '/messages',
                          ),
                        ],
                      ),
                    ),
    );
  }

  Widget _link(
    BuildContext context, {
    required String label,
    required IconData icon,
    required String location,
  }) {
    return Card(
      child: ListTile(
        leading: Icon(icon),
        title: Text(label),
        trailing: const Icon(Icons.chevron_right),
        onTap: () => context.go(location),
      ),
    );
  }
}
