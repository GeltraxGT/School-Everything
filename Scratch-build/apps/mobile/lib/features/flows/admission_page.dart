import 'package:flutter/cupertino.dart' show CupertinoIcons;
import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../../core/errors/api_error.dart';
import '../../core/models/campus_models.dart';
import '../../core/models/models.dart';
import '../../core/network/api_client.dart';
import '../../core/ui/illustrations.dart';
import '../../core/ui/stepper_flow_scaffold.dart';
import '../../core/ui/tint_scaffold.dart';
import '../../core/ui/vertical_stepper.dart';
import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import '../academics/academic_repository.dart';
import '../campus/campus_widgets.dart';
import '../home/screen_states.dart';

/// Admission application (CHANGES.md §3.2, ref 2): a vertical
/// stepper that submits a real application with `POST
/// /api/v1/admissions/applications`.
///
/// Steps: Applicant → Applying for → Review. The grade and year
/// pickers read the server lists when the role may (`GET
/// /api/v1/academics/structures`, `GET
/// /api/v1/institution/academic-years`); the parent preset holds
/// neither read, so the flow also offers "Same grade as …" options
/// taken from the caller's own linked children, whose records
/// carry both ids. When neither source yields a grade, the step
/// shows the permission state and the flow stops there with the
/// reason named, instead of inventing an id or letting the user
/// type a UUID. The submit is a real POST with an idempotency key;
/// a failure stays on the review step with the server message and
/// its correlation id.
class AdmissionPage extends StatefulWidget {
  const AdmissionPage({super.key, required this.apiClient});

  final ApiClient apiClient;

  @override
  State<AdmissionPage> createState() => _AdmissionPageState();
}

class _AdmissionPageState extends State<AdmissionPage> {
  late final AcademicRepository _repo;
  int _step = 0;
  bool _loadingOptions = true;
  ApiError? _optionsError;

  final _firstName = TextEditingController();
  final _lastName = TextEditingController();
  DateTime? _dob;

  List<AcademicStructure> _structures = const [];
  List<AcademicYear> _years = const [];
  List<StudentRecord> _children = const [];
  String? _structuresNote;
  String? _yearsNote;

  String? _structureId;
  String? _academicYearId;
  String _gradeLabel = '';
  String _yearLabel = '';
  String? _gradeOptionKey;

  bool _submitting = false;
  ApiError? _submitError;
  AdmissionApplication? _submitted;

  @override
  void initState() {
    super.initState();
    _repo = AcademicRepository(apiClient: widget.apiClient);
    _loadOptions();
  }

  @override
  void dispose() {
    _firstName.dispose();
    _lastName.dispose();
    super.dispose();
  }

  Future<void> _loadOptions() async {
    setState(() {
      _loadingOptions = true;
      _optionsError = null;
    });
    List<AcademicStructure> structures = const [];
    List<AcademicYear> years = const [];
    List<StudentRecord> children = const [];
    String? structuresNote;
    String? yearsNote;
    ApiError? fatal;
    try {
      structures = await _repo.fetchStructures();
    } catch (e) {
      structuresNote = _listNote(e);
    }
    try {
      years = await _repo.fetchAcademicYears();
    } catch (e) {
      yearsNote = _listNote(e);
    }
    try {
      children = await _repo.fetchMyStudents();
    } catch (e) {
      fatal = toApiError(e);
    }
    if (!mounted) return;
    setState(() {
      _structures = structures;
      _years = years;
      _children = children;
      _structuresNote = structuresNote;
      _yearsNote = yearsNote;
      _optionsError = fatal;
      _loadingOptions = false;
    });
  }

  /// A failed reference list is a note on its picker, not a page
  /// failure: the child-derived options may still work. A 403
  /// names the missing read so the user knows why the list is
  /// absent instead of seeing an empty picker.
  String _listNote(Object e) {
    final error = toApiError(e);
    if (error.isForbidden || error.statusCode == 403) {
      return 'Not available for your role: ${error.message}';
    }
    return error.message;
  }

  bool get _applicantValid =>
      _firstName.text.trim().isNotEmpty &&
      _lastName.text.trim().isNotEmpty &&
      _dob != null;

  bool get _applyingForValid =>
      _structureId != null && _academicYearId != null;

  bool get _canContinue =>
      _submitted == null &&
      switch (_step) {
        0 => _applicantValid,
        1 => _applyingForValid,
        _ => true,
      };

  List<VerticalStep> get _steps {
    return [
      VerticalStep(
        title: 'Applicant',
        subtitle: _step > 0 && _applicantValid
            ? '${_firstName.text.trim()} ${_lastName.text.trim()}'
            : null,
        state: _step > 0
            ? VerticalStepState.complete
            : _step == 0
                ? VerticalStepState.active
                : VerticalStepState.upcoming,
      ),
      VerticalStep(
        title: 'Applying for',
        subtitle: _step > 1 && _applyingForValid ? _gradeLabel : null,
        state: _step > 1
            ? VerticalStepState.complete
            : _step == 1
                ? VerticalStepState.active
                : VerticalStepState.upcoming,
      ),
      VerticalStep(
        title: 'Review',
        subtitle: _submitted != null ? 'Submitted' : null,
        state: _submitted != null
            ? VerticalStepState.complete
            : _step == 2
                ? VerticalStepState.active
                : VerticalStepState.upcoming,
      ),
    ];
  }

  void _pickGrade(String optionKey, String structureId,
      String? academicYearId, String gradeLabel, String yearLabel) {
    setState(() {
      _gradeOptionKey = optionKey;
      _structureId = structureId;
      _academicYearId = academicYearId;
      _gradeLabel = gradeLabel;
      _yearLabel = yearLabel;
    });
  }

  void _pickYear(AcademicYear year) {
    setState(() {
      _academicYearId = year.id;
      _yearLabel = year.name;
    });
  }

  Future<void> _pickDob() async {
    final now = DateTime.now();
    final picked = await showDatePicker(
      context: context,
      initialDate: DateTime(now.year - 6, now.month, now.day),
      firstDate: DateTime(now.year - 30),
      lastDate: now,
    );
    if (picked != null) setState(() => _dob = picked);
  }

  Future<void> _submit() async {
    setState(() {
      _submitting = true;
      _submitError = null;
    });
    try {
      final created = await _repo.createApplication(
        firstName: _firstName.text.trim(),
        lastName: _lastName.text.trim(),
        dateOfBirth: isoDate(_dob!),
        structureId: _structureId!,
        academicYearId: _academicYearId!,
      );
      if (!mounted) return;
      setState(() {
        _submitted = created;
        _submitting = false;
      });
    } catch (e) {
      if (!mounted) return;
      setState(() {
        _submitError = toApiError(e);
        _submitting = false;
      });
    }
  }

  void _continue() {
    if (_step < 2) {
      setState(() => _step++);
    } else if (_submitted == null) {
      _submit();
    }
  }

  void _back() {
    if (_step > 0) {
      setState(() => _step--);
    } else {
      context.pop();
    }
  }

  @override
  Widget build(BuildContext context) {
    if (_submitted != null) return _success(context);
    return StepperFlowScaffold(
      illustration: SchoolIllustrations.image(
        SchoolIllustrations.onboarding,
        semanticsLabel: 'Admission illustration',
      ),
      title: 'Apply for admission',
      subtitle: 'A new student application for your school',
      instruction:
          'Tell us who is applying and which grade they are applying for. You can review everything before it is sent.',
      steps: _steps,
      stepBody: switch (_step) {
        0 => _applicantStep(),
        1 => _applyingForStep(),
        _ => _reviewStep(),
      },
      canContinue: _canContinue,
      onBack: _back,
      onContinue: _continue,
      continueLabel: _step == 2 ? 'Submit application' : 'Continue',
      isSubmitting: _submitting,
      // The applying-for step renders a ScreenStates error when
      // the children list itself fails to load; its ListView
      // needs a bounded height, so it renders un-scrolled.
      scrollStepBody: _optionsError == null,
    );
  }

  Widget _applicantStep() {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        TextField(
          controller: _firstName,
          textCapitalization: TextCapitalization.words,
          decoration: const InputDecoration(
            labelText: 'Applicant first name',
          ),
          onChanged: (_) => setState(() {}),
        ),
        SizedBox(height: SchoolSpacing.md),
        TextField(
          controller: _lastName,
          textCapitalization: TextCapitalization.words,
          decoration: const InputDecoration(
            labelText: 'Applicant last name',
          ),
          onChanged: (_) => setState(() {}),
        ),
        SizedBox(height: SchoolSpacing.md),
        ListTile(
          contentPadding: EdgeInsets.zero,
          title: const Text('Date of birth'),
          subtitle: Text(
            _dob == null ? 'Pick a date' : shortDate(_dob!),
          ),
          trailing: const Icon(CupertinoIcons.calendar),
          onTap: _pickDob,
        ),
      ],
    );
  }

  Widget _applyingForStep() {
    if (_loadingOptions) return ScreenStates.loading(rows: 3);
    if (_optionsError != null) {
      return ScreenStates.error(_optionsError!, onRetry: _loadOptions);
    }
    final childOptions = _children
        .where((c) => c.structureId != null && c.structureId!.isNotEmpty)
        .toList(growable: false);
    final canPick = _structures.isNotEmpty || childOptions.isNotEmpty;
    final colors = schoolColorsOf(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(
          'Grade',
          style: SchoolType.title.copyWith(color: colors.textTextPrimary),
        ),
        SizedBox(height: SchoolSpacing.sm),
        if (_structures.isNotEmpty)
          RadioGroup<String>(
            groupValue: _gradeOptionKey,
            onChanged: (value) {
              if (value == null || !value.startsWith('server:')) return;
              final id = value.substring('server:'.length);
              for (final structure in _structures) {
                if (structure.id != id) continue;
                _pickGrade(
                  value,
                  structure.id,
                  structure.academicYearId,
                  structure.name,
                  _yearNameFor(structure.academicYearId),
                );
              }
            },
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                for (final structure in _structures)
                  RadioListTile<String>(
                    title: Text(structure.name),
                    subtitle: structure.code == null
                        ? Text(structure.kind)
                        : Text('${structure.kind} · ${structure.code}'),
                    value: 'server:${structure.id}',
                  ),
              ],
            ),
          ),
        if (childOptions.isNotEmpty) ...[
          SizedBox(height: SchoolSpacing.sm),
          Text(
            'Or the same grade as one of your children',
            style: SchoolType.body.copyWith(
              color: colors.textTextSecondary,
            ),
          ),
          RadioGroup<String>(
            groupValue: _gradeOptionKey,
            onChanged: (value) {
              if (value == null || !value.startsWith('child:')) return;
              final id = value.substring('child:'.length);
              for (final child in childOptions) {
                if (child.id != id) continue;
                _pickGrade(
                  value,
                  child.structureId!,
                  child.academicYearId,
                  'Same grade as ${child.displayName}',
                  child.academicYearId == null
                      ? ''
                      : 'Academic year from ${child.displayName}\'s record',
                );
              }
            },
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                for (final child in childOptions)
                  RadioListTile<String>(
                    title: Text('Same grade as ${child.displayName}'),
                    value: 'child:${child.id}',
                  ),
              ],
            ),
          ),
        ],
        if (_structuresNote != null) ...[
          SizedBox(height: SchoolSpacing.sm),
          Text(
            _structuresNote!,
            style: SchoolType.caption.copyWith(
              color: colors.textTextSecondary,
            ),
          ),
        ],
        if (!canPick)
          ScreenStates.empty(
            title: 'No grade to apply for',
            body:
                'The school grade list is not available for your role and none of your linked children carries a grade. Ask the school office for the grade to apply for.',
          ),
        if (_structureId != null &&
            _academicYearId == null &&
            _years.isNotEmpty) ...[
          SizedBox(height: SchoolSpacing.lg),
          Text(
            'Academic year',
            style: SchoolType.title.copyWith(
              color: colors.textTextPrimary,
            ),
          ),
          SizedBox(height: SchoolSpacing.sm),
          RadioGroup<String>(
            groupValue: _academicYearId,
            onChanged: (value) {
              if (value == null) return;
              for (final year in _years) {
                if (year.id == value) _pickYear(year);
              }
            },
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                for (final year in _years)
                  RadioListTile<String>(
                    title: Text(year.name),
                    subtitle: _yearRange(year) == null
                        ? null
                        : Text(_yearRange(year)!),
                    value: year.id,
                  ),
              ],
            ),
          ),
        ],
        if (_structureId != null &&
            _academicYearId == null &&
            _years.isEmpty &&
            _yearsNote != null) ...[
          SizedBox(height: SchoolSpacing.sm),
          Text(
            _yearsNote!,
            style: SchoolType.caption.copyWith(
              color: colors.textTextSecondary,
            ),
          ),
        ],
      ],
    );
  }

  /// The display name for a year id from the loaded years, or a
  /// generic label when the year list did not load.
  String _yearNameFor(String? academicYearId) {
    if (academicYearId == null) return '';
    for (final year in _years) {
      if (year.id == academicYearId) return year.name;
    }
    return 'Academic year for this grade';
  }

  /// The date range for a year, or null when the year carries no
  /// dates.
  String? _yearRange(AcademicYear year) {
    if (year.startsOn.isEmpty || year.endsOn.isEmpty) return null;
    return '${shortDate(DateTime.parse(year.startsOn))} – ${shortDate(DateTime.parse(year.endsOn))}';
  }

  Widget _reviewStep() {
    final colors = schoolColorsOf(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        StepperReviewRow(
          label: 'Name',
          value: '${_firstName.text.trim()} ${_lastName.text.trim()}',
        ),
        StepperReviewRow(
          label: 'Date of birth',
          value: _dob == null ? '' : shortDate(_dob!),
        ),
        StepperReviewRow(label: 'Grade', value: _gradeLabel),
        StepperReviewRow(label: 'Academic year', value: _yearLabel),
        if (_submitError != null) ...[
          SizedBox(height: SchoolSpacing.md),
          Text(
            _submitError!.message,
            style: SchoolType.body.copyWith(color: colors.statusDanger),
          ),
          if (_submitError!.correlationId != null)
            Text(
              'Reference: ${_submitError!.correlationId}',
              style: SchoolType.caption.copyWith(
                color: colors.textTextSecondary,
              ),
            ),
        ],
      ],
    );
  }

  Widget _success(BuildContext context) {
    final colors = schoolColorsOf(context);
    final submitted = _submitted!;
    return TintScaffold(
      title: 'Apply for admission',
      subtitle: 'Application submitted',
      body: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          SizedBox(height: SchoolSpacing.xl),
          Icon(
            CupertinoIcons.checkmark_circle,
            size: 64,
            color: colors.statusSuccess,
          ),
          SizedBox(height: SchoolSpacing.md),
          Text(
            'Application submitted for ${submitted.applicantName}.',
            textAlign: TextAlign.center,
            style: SchoolType.title.copyWith(
              color: colors.textTextPrimary,
            ),
          ),
          SizedBox(height: SchoolSpacing.sm),
          Text(
            'The school reviews applications in the admissions queue. You can follow its status there.',
            textAlign: TextAlign.center,
            style: SchoolType.body.copyWith(
              color: colors.textTextSecondary,
            ),
          ),
          const Spacer(),
          FilledButton(
            onPressed: () => context.pop(),
            child: const Text('Done'),
          ),
          SizedBox(height: SchoolSpacing.md),
        ],
      ),
    );
  }
}
