import 'package:flutter/material.dart';

import '../../core/auth/biometric_unlock.dart';
import '../../core/errors/api_error.dart';
import '../../core/models/models.dart';
import '../../core/network/api_client.dart';
import '../academics/academic_repository.dart';
import '../home/screen_states.dart';

/// Staff approvals: the pending queues that have an endpoint.
///
/// - Attendance corrections awaiting a decision
///   (`GET /api/v1/attendance/corrections?status=requested`,
///   decide with `POST .../approve {decision: approved|rejected}`).
/// - Timetable substitutions awaiting a decision
///   (`GET /api/v1/timetable/substitutions`,
///   `POST .../approve`).
/// - Assessments that passed moderation and are ready to approve
///   (`GET /api/v1/assessment/assessments?status=moderated`,
///   `POST .../approve`). Publishing an approved assessment is a
///   separate step this page does not take.
/// - Admissions applications that can be decided
///   (`GET /api/v1/admissions/applications`,
///   `POST .../decide {decision: accepted|rejected}`).
///
/// Every decision is a high-risk action: when a [biometric]
/// step-up is available the page asks for it before sending the
/// decision. A 403 on any queue renders that queue as
/// permission-denied instead of an empty list.
class ApprovalsPage extends StatefulWidget {
  const ApprovalsPage({
    super.key,
    required this.apiClient,
    this.biometric,
  });

  final ApiClient apiClient;
  final BiometricUnlock? biometric;

  @override
  State<ApprovalsPage> createState() => _ApprovalsPageState();
}

class _ApprovalsPageState extends State<ApprovalsPage> {
  late final AcademicRepository _repo;
  List<AttendanceCorrection> _corrections = const [];
  List<SubstitutionItem> _substitutions = const [];
  List<AssessmentItem> _assessments = const [];
  List<AdmissionApplication> _applications = const [];
  String? _correctionsError;
  String? _substitutionsError;
  String? _assessmentsError;
  String? _applicationsError;
  ApiError? _loadError;
  bool _loading = true;

  @override
  void initState() {
    super.initState();
    _repo = AcademicRepository(apiClient: widget.apiClient);
    _load();
  }

  Future<void> _load() async {
    setState(() => _loading = true);
    List<AttendanceCorrection> corrections = const [];
    List<SubstitutionItem> substitutions = const [];
    List<AssessmentItem> assessments = const [];
    List<AdmissionApplication> applications = const [];
    String? correctionsError;
    String? substitutionsError;
    String? assessmentsError;
    String? applicationsError;
    ApiError? firstError;
    try {
      corrections = await _repo.fetchCorrections(status: 'requested');
    } on ApiError catch (e) {
      correctionsError = e.message;
      firstError ??= toApiError(e);
    } on TransportException catch (e) {
      correctionsError = e.message;
      firstError ??= toApiError(e);
    }
    try {
      final all = await _repo.fetchSubstitutions();
      substitutions =
          all.where((s) => s.isRequested).toList(growable: false);
    } on ApiError catch (e) {
      substitutionsError = e.message;
      firstError ??= toApiError(e);
    } on TransportException catch (e) {
      substitutionsError = e.message;
      firstError ??= toApiError(e);
    }
    try {
      assessments = await _repo.fetchAssessments(status: 'moderated');
    } on ApiError catch (e) {
      assessmentsError = e.message;
      firstError ??= toApiError(e);
    } on TransportException catch (e) {
      assessmentsError = e.message;
      firstError ??= toApiError(e);
    }
    try {
      final all = await _repo.fetchApplications();
      applications =
          all.where((a) => a.isDecidable).toList(growable: false);
    } on ApiError catch (e) {
      applicationsError = e.message;
      firstError ??= toApiError(e);
    } on TransportException catch (e) {
      applicationsError = e.message;
      firstError ??= toApiError(e);
    }
    if (!mounted) return;
    setState(() {
      _corrections = corrections;
      _substitutions = substitutions;
      _assessments = assessments;
      _applications = applications;
      _correctionsError = correctionsError;
      _substitutionsError = substitutionsError;
      _assessmentsError = assessmentsError;
      _applicationsError = applicationsError;
      _loadError = firstError;
      _loading = false;
    });
  }

  Future<bool> _stepUp() async {
    final biometric = widget.biometric;
    if (biometric == null) return true;
    return biometric.authenticate(
      reason: 'Confirm it is you before deciding this item.',
    );
  }

  Future<void> _decide(
    String label,
    Future<void> Function() action,
  ) async {
    if (!await _stepUp()) return;
    try {
      await action();
      await _load();
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text('$label decided.')),
        );
      }
    } on ApiError catch (e) {
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text(e.message)),
        );
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    if (_loading) return ScreenStates.loading();
    if (_loadError != null &&
        _correctionsError != null &&
        _substitutionsError != null &&
        _assessmentsError != null &&
        _applicationsError != null) {
      return ScreenStates.error(_loadError!, onRetry: _load);
    }
    return RefreshIndicator(
      onRefresh: _load,
      child: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          _section<AttendanceCorrection>(
            title: 'Attendance corrections',
            items: _corrections,
            error: _correctionsError,
            emptyText: 'No corrections awaiting a decision.',
            label: (c) =>
                'Student ${c.studentId} — change to ${c.requestedStatus}'
                '${c.reason == null ? '' : ': ${c.reason}'}',
            onDecide: (correction, decision) => _decide(
              'Correction',
              () => _repo.decideCorrection(
                correctionId: correction.id,
                decision: decision,
              ),
            ),
          ),
          _section<SubstitutionItem>(
            title: 'Timetable substitutions',
            items: _substitutions,
            error: _substitutionsError,
            emptyText: 'No substitutions awaiting a decision.',
            label: (s) => 'Slot ${s.slotId} on ${s.date}',
            onDecide: (substitution, decision) => _decide(
              'Substitution',
              () => _repo.decideSubstitution(
                substitutionId: substitution.id,
                decision: decision,
              ),
            ),
          ),
          _section<AssessmentItem>(
            title: 'Assessments ready to approve',
            items: _assessments,
            error: _assessmentsError,
            emptyText: 'No moderated assessments awaiting approval.',
            label: (a) =>
                '${a.title ?? a.kind} — ${a.heldOn} (max ${a.maxMarks})',
            approveOnly: true,
            onDecide: (assessment, decision) => _decide(
              'Assessment',
              () => _repo.approveAssessment(assessment.id),
            ),
          ),
          _section<AdmissionApplication>(
            title: 'Admissions applications',
            items: _applications,
            error: _applicationsError,
            emptyText: 'No applications awaiting a decision.',
            label: (a) => a.applicantName,
            decideLabels: ('Accept', 'Reject'),
            decideValues: ('accepted', 'rejected'),
            onDecide: (application, decision) => _decide(
              'Application',
              () => _repo.decideApplication(
                applicationId: application.id,
                decision: decision,
              ),
            ),
          ),
        ],
      ),
    );
  }

  Widget _section<T>({
    required String title,
    required List<T> items,
    required String? error,
    required String emptyText,
    required String Function(T item) label,
    required Future<void> Function(T item, String decision) onDecide,
    bool approveOnly = false,
    (String, String) decideLabels = ('Approve', 'Reject'),
    (String, String) decideValues = ('approved', 'rejected'),
  }) {
    return Padding(
      padding: const EdgeInsets.only(bottom: 16),
      child: Card(
        child: Padding(
          padding: const EdgeInsets.all(16),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                '$title (${items.length})',
                style: Theme.of(context).textTheme.titleMedium,
              ),
              const SizedBox(height: 8),
              if (error != null)
                Text(
                  error,
                  style: TextStyle(
                    color: Theme.of(context).colorScheme.error,
                  ),
                )
              else if (items.isEmpty)
                Text(emptyText)
              else
                for (final item in items)
                  ListTile(
                    contentPadding: EdgeInsets.zero,
                    title: Text(label(item)),
                    trailing: Row(
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        TextButton(
                          onPressed: () =>
                              onDecide(item, decideValues.$1),
                          child: Text(decideLabels.$1),
                        ),
                        if (!approveOnly)
                          TextButton(
                            onPressed: () =>
                                onDecide(item, decideValues.$2),
                            child: Text(decideLabels.$2),
                          ),
                      ],
                    ),
                  ),
            ],
          ),
        ),
      ),
    );
  }
}
