import 'package:flutter/cupertino.dart' show CupertinoIcons;
import 'package:flutter/material.dart';

import '../../core/auth/biometric_unlock.dart';
import '../../core/errors/api_error.dart';
import '../../core/format/dates.dart';
import '../../core/models/models.dart';
import '../../core/network/api_client.dart';
import '../../core/ui/glass.dart';
import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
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
/// decision. A 403 on a queue removes its section and names it in
/// one line at the bottom, so it is never mistaken for an empty list.
class ApprovalsPage extends StatefulWidget {
  const ApprovalsPage({super.key, required this.apiClient, this.biometric});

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

  /// Queues this role may not read (403), named in one quiet line.
  Set<String> _hidden = const {};
  Map<String, String> _names = const {};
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
    final hidden = <String>{};
    final names = <String, String>{};
    try {
      corrections = await _repo.fetchCorrections(status: 'requested');
    } on ApiError catch (e) {
      correctionsError = e.message;
      if (e.statusCode == 403 || e.isForbidden) {
        hidden.add('Attendance corrections');
      }
      firstError ??= toApiError(e);
    } on TransportException catch (e) {
      correctionsError = e.message;
      firstError ??= toApiError(e);
    }
    try {
      final all = await _repo.fetchSubstitutions();
      substitutions = all.where((s) => s.isRequested).toList(growable: false);
    } on ApiError catch (e) {
      substitutionsError = e.message;
      if (e.statusCode == 403 || e.isForbidden) {
        hidden.add('Timetable substitutions');
      }
      firstError ??= toApiError(e);
    } on TransportException catch (e) {
      substitutionsError = e.message;
      firstError ??= toApiError(e);
    }
    try {
      assessments = await _repo.fetchAssessments(status: 'moderated');
    } on ApiError catch (e) {
      assessmentsError = e.message;
      if (e.statusCode == 403 || e.isForbidden) {
        hidden.add('Assessments ready to approve');
      }
      firstError ??= toApiError(e);
    } on TransportException catch (e) {
      assessmentsError = e.message;
      firstError ??= toApiError(e);
    }
    try {
      final all = await _repo.fetchApplications();
      applications = all.where((a) => a.isDecidable).toList(growable: false);
    } on ApiError catch (e) {
      applicationsError = e.message;
      if (e.statusCode == 403 || e.isForbidden) {
        hidden.add('Admissions applications');
      }
      firstError ??= toApiError(e);
    } on TransportException catch (e) {
      applicationsError = e.message;
      firstError ??= toApiError(e);
    }
    await Future.wait([
      for (final id in {for (final c in corrections) c.studentId})
        () async {
          try {
            names[id] = (await _repo.fetchStudent(id)).displayName;
          } on ApiError {
            // The card falls back to "A student".
          } on TransportException {
            // Same.
          } on FormatException {
            // Same.
          }
        }(),
    ]);
    if (!mounted) return;
    setState(() {
      _hidden = hidden;
      _names = names;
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

  Future<void> _decide(String label, Future<void> Function() action) async {
    if (!await _stepUp()) return;
    try {
      await action();
      await _load();
      if (mounted) {
        ScaffoldMessenger.of(
          context,
        ).showSnackBar(SnackBar(content: Text('$label decided.')));
      }
    } on ApiError catch (e) {
      if (mounted) {
        ScaffoldMessenger.of(
          context,
        ).showSnackBar(SnackBar(content: Text(e.message)));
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
        padding: const EdgeInsets.fromLTRB(16, 12, 16, 120),
        children: [
          _section<AttendanceCorrection>(
            title: 'Attendance corrections',
            items: _corrections,
            error: _correctionsError,
            emptyText: 'No corrections awaiting a decision.',
            icon: CupertinoIcons.person_crop_circle_badge_checkmark,
            hue: (c) => c.brandPrimary,
            label: (c) => (
              _names[c.studentId] ?? 'A student',
              'Change to ${c.requestedStatus}'
                  '${c.reason == null ? '' : ' · ${c.reason}'}',
            ),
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
            icon: CupertinoIcons.calendar,
            hue: (c) => c.subjectsPe,
            label: (s) => ('Substitute teacher', formatIsoDate(s.date)),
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
            icon: CupertinoIcons.doc_text_fill,
            hue: (c) => c.subjectsScience,
            label: (a) =>
                (a.title ?? a.kind, '${a.heldOn} · out of ${a.maxMarks}'),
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
            icon: CupertinoIcons.person_add_solid,
            hue: (c) => c.subjectsEnglish,
            label: (a) => (a.applicantName, 'New application'),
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
          if (_hidden.isNotEmpty)
            Text(
              'Not part of your role: ${_hidden.join(', ')}.',
              style: SchoolType.caption.copyWith(
                color: schoolColorsOf(context).textTextSecondary,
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
    required IconData icon,
    required Color Function(SchoolColors) hue,
    required (String, String) Function(T item) label,
    required Future<void> Function(T item, String decision) onDecide,
    bool approveOnly = false,
    (String, String) decideLabels = ('Approve', 'Reject'),
    (String, String) decideValues = ('approved', 'rejected'),
  }) {
    if (_hidden.contains(title)) return const SizedBox.shrink();
    final colors = schoolColorsOf(context);
    final quiet = SchoolType.body.copyWith(color: colors.textTextSecondary);
    return Padding(
      padding: const EdgeInsets.only(bottom: SchoolSpacing.xl),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Padding(
            padding: const EdgeInsets.fromLTRB(4, 0, 4, SchoolSpacing.sm),
            child: Row(
              children: [
                Expanded(
                  child: Text(
                    title,
                    style: SchoolType.headline.copyWith(
                      fontSize: 18,
                      fontWeight: FontWeight.w600,
                      color: colors.textTextPrimary,
                    ),
                  ),
                ),
                if (items.isNotEmpty)
                  Text('${items.length} waiting', style: quiet),
              ],
            ),
          ),
          if (error != null || items.isEmpty)
            Card(
              margin: EdgeInsets.zero,
              child: Padding(
                padding: const EdgeInsets.all(SchoolSpacing.lg),
                child: Text(
                  error ?? emptyText,
                  style: error == null
                      ? quiet
                      : quiet.copyWith(color: colors.statusDanger),
                ),
              ),
            )
          else
            for (final (i, item) in items.indexed) ...[
              if (i > 0) const SizedBox(height: SchoolSpacing.md),
              Card(
                margin: EdgeInsets.zero,
                child: Padding(
                  padding: const EdgeInsets.all(SchoolSpacing.lg),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      Row(
                        children: [
                          IconBadge(icon: icon, color: hue(colors), size: 40),
                          const SizedBox(width: SchoolSpacing.md),
                          Expanded(
                            child: Column(
                              crossAxisAlignment: CrossAxisAlignment.start,
                              children: [
                                Text(
                                  label(item).$1,
                                  style: SchoolType.headline.copyWith(
                                    fontSize: 17,
                                    fontWeight: FontWeight.w600,
                                    color: colors.textTextPrimary,
                                  ),
                                ),
                                Text(
                                  label(item).$2,
                                  style: SchoolType.caption.copyWith(
                                    fontSize: 14,
                                    color: colors.textTextSecondary,
                                  ),
                                ),
                              ],
                            ),
                          ),
                        ],
                      ),
                      const SizedBox(height: SchoolSpacing.lg),
                      Row(
                        children: [
                          if (!approveOnly) ...[
                            Expanded(
                              child: OutlinedButton(
                                onPressed: () =>
                                    onDecide(item, decideValues.$2),
                                child: Text(decideLabels.$2),
                              ),
                            ),
                            const SizedBox(width: SchoolSpacing.md),
                          ],
                          Expanded(
                            child: FilledButton(
                              onPressed: () => onDecide(item, decideValues.$1),
                              child: Text(decideLabels.$1),
                            ),
                          ),
                        ],
                      ),
                    ],
                  ),
                ),
              ),
            ],
        ],
      ),
    );
  }
}
