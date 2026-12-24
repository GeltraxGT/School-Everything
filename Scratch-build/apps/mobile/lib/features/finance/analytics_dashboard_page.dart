import 'package:flutter/material.dart';

import '../../core/errors/api_error.dart';
import '../../core/models/finance_models.dart';
import '../../core/network/api_client.dart';
import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import '../campus/campus_widgets.dart';
import '../home/screen_states.dart';
import 'finance_repository.dart';

/// Analytics dashboard summaries (openapi v0.5.0-phase5):
/// enrollment, attendance, academic, finance, and hostel.
///
/// Each summary loads independently and reports its own state:
/// a 403 on one card renders the server's reason on that card
/// and never fails the whole dashboard, and nothing is fabricated
/// to fill a gap. Money comes from integer minor units (see
/// [Money]); rates are 0-1 shares shown as percentages.
class AnalyticsDashboardPage extends StatefulWidget {
  const AnalyticsDashboardPage({super.key, required this.apiClient});

  final ApiClient apiClient;

  @override
  State<AnalyticsDashboardPage> createState() => _AnalyticsDashboardPageState();
}

class _AnalyticsDashboardPageState extends State<AnalyticsDashboardPage> {
  late final AnalyticsRepository _repo;

  EnrollmentDashboard? _enrollment;
  AttendanceDashboard? _attendance;
  AcademicDashboard? _academic;
  FinanceDashboard? _finance;
  HostelDashboard? _hostel;
  final Map<String, ApiError> _errors = {};
  bool _loading = true;

  @override
  void initState() {
    super.initState();
    _repo = AnalyticsRepository(apiClient: widget.apiClient);
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _errors.clear();
    });
    await Future.wait([
      _guard('enrollment', () async {
        _enrollment = await _repo.fetchEnrollment();
      }),
      _guard('attendance', () async {
        _attendance = await _repo.fetchAttendance();
      }),
      _guard('academic', () async {
        _academic = await _repo.fetchAcademic();
      }),
      _guard('finance', () async {
        _finance = await _repo.fetchFinance();
      }),
      _guard('hostel', () async {
        _hostel = await _repo.fetchHostel();
      }),
    ]);
    if (mounted) setState(() => _loading = false);
  }

  Future<void> _guard(String key, Future<void> Function() run) async {
    try {
      await run();
      _errors.remove(key);
    } on ApiError catch (e) {
      _errors[key] = e;
    } on TransportException catch (e) {
      _errors[key] = ApiError(
        code: 'platform.offline',
        module: 'platform',
        message: e.message,
      );
    }
  }

  @override
  Widget build(BuildContext context) {
    if (_loading) return ScreenStates.loading();
    if (_errors.length == 5) {
      return ScreenStates.error(_errors.values.first, onRetry: _load);
    }
    if (_enrollment == null &&
        _attendance == null &&
        _academic == null &&
        _finance == null &&
        _hostel == null) {
      return ScreenStates.empty(
        title: 'No summary available yet',
        body:
            'Analytics summaries will appear here once the backend serves them.',
      );
    }
    return RefreshIndicator(
      onRefresh: _load,
      child: ListView(
        // Card margins add 4.
        padding: const EdgeInsets.only(top: 16, bottom: SchoolSpacing.xl),
        children: [
          _card(
            title: 'Enrollment',
            error: _errors['enrollment'],
            child: _enrollment == null
                ? null
                : Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      DetailRow(
                        label: 'Total students',
                        value: '${_enrollment!.totalStudents}',
                      ),
                      DetailRow(
                        label: 'New enrolments',
                        value: '${_enrollment!.newEnrolments}',
                      ),
                      DetailRow(
                        label: 'Withdrawals',
                        value: '${_enrollment!.withdrawals}',
                      ),
                      if (_enrollment!.transfersIn != null)
                        DetailRow(
                          label: 'Transfers in',
                          value: '${_enrollment!.transfersIn}',
                        ),
                      if (_enrollment!.transfersOut != null)
                        DetailRow(
                          label: 'Transfers out',
                          value: '${_enrollment!.transfersOut}',
                        ),
                      DetailRow(
                        label: 'As of',
                        value: shortDateTime(_enrollment!.asOf),
                      ),
                    ],
                  ),
          ),
          _card(
            title: 'Attendance',
            error: _errors['attendance'],
            child: _attendance == null
                ? null
                : Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      DetailRow(
                        label: 'Attendance rate',
                        value: percent(_attendance!.attendanceRate),
                      ),
                      DetailRow(
                        label: 'Present',
                        value: '${_attendance!.present}',
                      ),
                      DetailRow(
                        label: 'Absent',
                        value: '${_attendance!.absent}',
                      ),
                      DetailRow(label: 'Late', value: '${_attendance!.late}'),
                      if (_attendance!.sessions != null)
                        DetailRow(
                          label: 'Sessions',
                          value: '${_attendance!.sessions}',
                        ),
                      DetailRow(
                        label: 'As of',
                        value: shortDateTime(_attendance!.asOf),
                      ),
                    ],
                  ),
          ),
          _card(
            title: 'Academic',
            error: _errors['academic'],
            child: _academic == null
                ? null
                : Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      DetailRow(
                        label: 'Pass rate',
                        value: percent(_academic!.passRate),
                      ),
                      if (_academic!.averageScore != null)
                        DetailRow(
                          label: 'Average score',
                          value: _academic!.averageScore!.toStringAsFixed(1),
                        ),
                      DetailRow(
                        label: 'Assessments',
                        value: '${_academic!.assessments}',
                      ),
                      DetailRow(
                        label: 'Published results',
                        value: '${_academic!.publishedResults}',
                      ),
                      if (_academic!.absentMarks != null)
                        DetailRow(
                          label: 'Absent marks',
                          value: '${_academic!.absentMarks}',
                        ),
                      DetailRow(
                        label: 'As of',
                        value: shortDateTime(_academic!.asOf),
                      ),
                    ],
                  ),
          ),
          _card(
            title: 'Finance',
            error: _errors['finance'],
            child: _finance == null
                ? null
                : Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      DetailRow(
                        label: 'Collection rate',
                        value: percent(_finance!.collectionRate),
                      ),
                      DetailRow(
                        label: 'Invoiced',
                        value: _finance!.totalInvoiced.rupees,
                      ),
                      DetailRow(
                        label: 'Collected',
                        value: _finance!.totalCollected.rupees,
                      ),
                      DetailRow(
                        label: 'Outstanding',
                        value: _finance!.totalOutstanding.rupees,
                      ),
                      DetailRow(
                        label: 'Overdue',
                        value: _finance!.totalOverdue.rupees,
                      ),
                      DetailRow(
                        label: 'As of',
                        value: shortDateTime(_finance!.asOf),
                      ),
                    ],
                  ),
          ),
          _card(
            title: 'Hostel',
            error: _errors['hostel'],
            child: _hostel == null
                ? null
                : Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      DetailRow(
                        label: 'Occupancy rate',
                        value: percent(_hostel!.occupancyRate),
                      ),
                      DetailRow(
                        label: 'Occupied beds',
                        value:
                            '${_hostel!.occupiedBeds} of ${_hostel!.totalBeds}',
                      ),
                      if (_hostel!.openTickets != null)
                        DetailRow(
                          label: 'Open tickets',
                          value: '${_hostel!.openTickets}',
                        ),
                      if (_hostel!.pendingApplications != null)
                        DetailRow(
                          label: 'Pending applications',
                          value: '${_hostel!.pendingApplications}',
                        ),
                      if (_hostel!.activeOutpasses != null)
                        DetailRow(
                          label: 'Active out-passes',
                          value: '${_hostel!.activeOutpasses}',
                        ),
                      DetailRow(
                        label: 'As of',
                        value: shortDateTime(_hostel!.asOf),
                      ),
                    ],
                  ),
          ),
        ],
      ),
    );
  }

  Widget _card({
    required String title,
    required ApiError? error,
    required Widget? child,
  }) {
    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: SchoolSpacing.lg),
      child: Card(
        child: Padding(
          padding: const EdgeInsets.all(16),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                title,
                style: SchoolType.headline.copyWith(
                  fontSize: 18,
                  fontWeight: FontWeight.w600,
                  color: schoolColorsOf(context).textTextPrimary,
                ),
              ),
              const SizedBox(height: 8),
              if (error != null)
                Text(
                  (error.statusCode == 403 || error.isForbidden)
                      ? 'Not allowed: ${error.message}'
                      : error.message,
                )
              else if (child == null)
                const Text('No summary available yet.')
              else
                child,
            ],
          ),
        ),
      ),
    );
  }
}
