import 'dart:async';

import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../../core/errors/api_error.dart';
import '../../core/format/dates.dart';
import '../../core/models/models.dart';
import '../../core/network/api_client.dart';
import '../../core/ui/sky.dart';
import '../../core/ui/tint_scaffold.dart';
import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import '../campus/campus_widgets.dart';
import '../finance/finance_repository.dart';
import '../home/child_health.dart';
import '../home/child_home_card.dart';
import '../home/home_models.dart';
import '../home/screen_states.dart';
import 'academic_repository.dart';

/// Student detail for `/students/:id` (CHANGES.md §3.2): the same
/// [ObjectCard] treatment as the Home child card — a large avatar
/// header with the four health bars, each bar tappable to its
/// screen filtered to this child — then the record facts. The
/// record comes from `GET /api/v1/students/{studentId}` and the
/// bars from the shared [loadChildHealth] loader, so Home and
/// detail can never disagree about a child. The server enforces
/// ownership: a parent asking for an unlinked child gets a 403,
/// rendered as a permission state, never another child's record.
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
  late final FinanceRepository _finance;
  StudentRecord? _student;
  ChildHealth? _health;
  String _className = '';
  ApiError? _error;
  bool _loading = true;

  @override
  void initState() {
    super.initState();
    _repo = AcademicRepository(apiClient: widget.apiClient);
    _finance = FinanceRepository(apiClient: widget.apiClient);
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final student = await _repo.fetchStudent(widget.studentId);
      final (health, className) = await (
        loadChildHealth(academics: _repo, finance: _finance, student: student),
        _repo
            .fetchStudentTimetable(student.id)
            .then((week) => week.className, onError: (_) => ''),
      ).wait;
      if (!mounted) return;
      setState(() {
        _student = student;
        _health = health;
        _className = className;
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

  void _push(String destination) {
    unawaited(context.push(destination));
  }

  @override
  Widget build(BuildContext context) {
    final student = _student;
    final colors = schoolColorsOf(context);
    return TintScaffold(
      title: 'Student details', // The card below has the whole name.
      onBack: () => context.pop(),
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
                padding: EdgeInsets.only(
                  top: SchoolSpacing.lg,
                  bottom: SchoolSpacing.xl,
                ),
                children: [
                  ChildHomeCard(
                    health:
                        _health ??
                        ChildHealth(
                          child: HomeChild(
                            id: student.id,
                            name: student.displayName,
                          ),
                        ),
                    primary: true,
                    onNavigate: _push,
                  ),
                  const SizedBox(height: SchoolSpacing.sm),
                  Container(
                    decoration: BoxDecoration(
                      color: colors.surfaceSurface,
                      borderRadius: BorderRadius.circular(SchoolRadius.card),
                      border: skyEdge(context),
                    ),
                    padding: EdgeInsets.all(SchoolSpacing.lg),
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(
                          'Details',
                          style: SchoolType.title.copyWith(
                            fontSize: 18,
                            fontWeight: FontWeight.w600,
                            color: colors.textTextPrimary,
                          ),
                        ),
                        SizedBox(height: SchoolSpacing.sm),
                        if (_className.isNotEmpty)
                          DetailRow(label: 'Class', value: _className),
                        DetailRow(
                          label: 'Status',
                          value: humanizeStatus(student.enrollmentStatus),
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
                            value: formatIsoDate(student.dateOfBirth!),
                          ),
                      ],
                    ),
                  ),
                ],
              ),
            ),
    );
  }
}
