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
import '../campus/campus_repository.dart';
import '../campus/campus_widgets.dart';
import '../academics/academic_repository.dart';
import '../home/screen_states.dart';

/// Out-pass request (CHANGES.md §3.2, ref 2): a vertical stepper
/// that files a real request with `POST /api/v1/hostel/out-passes`.
///
/// Steps: Child → Leave & return → Reason → Review. The child
/// picker lists the caller's linked children; the allocation comes
/// from the caller's hostel allocations, so the request always
/// carries a real allocation id. A child with no allocation cannot
/// proceed, and the step says so instead of letting the request
/// fail server-side. The submit uses the repository's
/// [CampusRepository.createOutPass] with its idempotency key; a
/// failure stays on the review step with the server message and
/// its correlation id.
class OutPassRequestPage extends StatefulWidget {
  const OutPassRequestPage({super.key, required this.apiClient});

  final ApiClient apiClient;

  @override
  State<OutPassRequestPage> createState() => _OutPassRequestPageState();
}

class _OutPassRequestPageState extends State<OutPassRequestPage> {
  late final AcademicRepository _academics;
  late final CampusRepository _campus;
  int _step = 0;
  bool _loading = true;
  ApiError? _error;

  List<StudentRecord> _children = const [];
  List<HostelAllocation> _allocations = const [];
  String? _childId;
  String? _allocationId;
  String? _blockedChildName;

  DateTime? _leaveAt;
  DateTime? _returnAt;
  final _reason = TextEditingController();

  bool _submitting = false;
  ApiError? _submitError;
  HostelOutPass? _submitted;

  @override
  void initState() {
    super.initState();
    _academics = AcademicRepository(apiClient: widget.apiClient);
    _campus = CampusRepository(apiClient: widget.apiClient);
    _load();
  }

  @override
  void dispose() {
    _reason.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final children = await _academics.fetchMyStudents();
      final allocations = await _campus.fetchAllocations();
      if (!mounted) return;
      setState(() {
        _children = children;
        _allocations = allocations;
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

  /// The allocation for a child: the active one when there is one,
  /// otherwise the first the server returned.
  HostelAllocation? _allocationFor(String childId) {
    final mine = _allocations
        .where((a) => a.studentId == childId)
        .toList(growable: false);
    if (mine.isEmpty) return null;
    for (final allocation in mine) {
      if (allocation.status == 'active') return allocation;
    }
    return mine.first;
  }

  String get _childName {
    for (final child in _children) {
      if (child.id == _childId) return child.displayName;
    }
    return '';
  }

  bool get _childValid => _childId != null && _allocationId != null;

  bool get _timesValid =>
      _leaveAt != null &&
      _returnAt != null &&
      _leaveAt!.isAfter(DateTime.now()) &&
      _returnAt!.isAfter(_leaveAt!);

  bool get _reasonValid => _reason.text.trim().isNotEmpty;

  bool get _canContinue =>
      _submitted == null &&
      switch (_step) {
        0 => _childValid,
        1 => _timesValid,
        2 => _reasonValid,
        _ => true,
      };

  List<VerticalStep> get _steps {
    return [
      VerticalStep(
        title: 'Child',
        subtitle: _step > 0 && _childValid ? _childName : null,
        state: _step > 0
            ? VerticalStepState.complete
            : _step == 0
                ? VerticalStepState.active
                : VerticalStepState.upcoming,
      ),
      VerticalStep(
        title: 'Leave & return',
        subtitle: _step > 1 && _timesValid
            ? '${shortDateTime(_leaveAt!)} → ${shortDateTime(_returnAt!)}'
            : null,
        state: _step > 1
            ? VerticalStepState.complete
            : _step == 1
                ? VerticalStepState.active
                : VerticalStepState.upcoming,
      ),
      VerticalStep(
        title: 'Reason',
        subtitle: _step > 2 && _reasonValid
            ? _reason.text.trim()
            : null,
        state: _step > 2
            ? VerticalStepState.complete
            : _step == 2
                ? VerticalStepState.active
                : VerticalStepState.upcoming,
      ),
      VerticalStep(
        title: 'Review',
        subtitle: _submitted != null ? 'Submitted' : null,
        state: _submitted != null
            ? VerticalStepState.complete
            : _step == 3
                ? VerticalStepState.active
                : VerticalStepState.upcoming,
      ),
    ];
  }

  void _pickChild(String childId) {
    final allocation = _allocationFor(childId);
    setState(() {
      _childId = childId;
      _allocationId = allocation?.id;
    });
  }

  Future<void> _pickLeave() async {
    final picked = await pickDateTime(
      context,
      _leaveAt ?? DateTime.now().add(const Duration(hours: 1)),
    );
    if (picked != null) setState(() => _leaveAt = picked);
  }

  Future<void> _pickReturn() async {
    final picked = await pickDateTime(
      context,
      _returnAt ??
          (_leaveAt ?? DateTime.now()).add(const Duration(hours: 4)),
    );
    if (picked != null) setState(() => _returnAt = picked);
  }

  Future<void> _submit() async {
    setState(() {
      _submitting = true;
      _submitError = null;
    });
    try {
      final created = await _campus.createOutPass(
        studentId: _childId!,
        allocationId: _allocationId!,
        leaveAt: _leaveAt!,
        expectedReturnAt: _returnAt!,
        reason: _reason.text.trim(),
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
    if (_step < 3) {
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
        SchoolIllustrations.outPass,
        semanticsLabel: 'Out-pass illustration',
      ),
      title: 'Request out-pass',
      subtitle: 'A hostel leave request for your child',
      instruction:
          'Pick your child, when they leave and when they will be back, and why. The warden reviews the request.',
      steps: _steps,
      stepBody: _loading
          ? ScreenStates.loading(rows: 3)
          : _error != null
              ? ScreenStates.error(_error!, onRetry: _load)
              : switch (_step) {
                  0 => _childStep(),
                  1 => _timesStep(),
                  2 => _reasonStep(),
                  _ => _reviewStep(),
                },
      canContinue: !_loading && _error == null && _canContinue,
      onBack: _back,
      onContinue: _continue,
      continueLabel: _step == 3 ? 'Submit request' : 'Continue',
      isSubmitting: _submitting,
      // Loading / error / the no-children empty state are
      // ScreenStates widgets; their ListView needs a bounded
      // height, so they render un-scrolled (see the scaffold).
      scrollStepBody: !(_loading ||
          _error != null ||
          (_step == 0 && _children.isEmpty)),
    );
  }

  Widget _childStep() {
    final colors = schoolColorsOf(context);
    if (_children.isEmpty) {
      return ScreenStates.empty(
        title: 'No children linked',
        body:
            'No student record is visible to this account yet. Ask your institution to link a student to this account.',
      );
    }
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        RadioGroup<String>(
          groupValue: _childId,
          onChanged: (value) {
            if (value == null) return;
            if (_allocationFor(value) != null) {
              setState(() => _blockedChildName = null);
              _pickChild(value);
            } else {
              setState(
                () => _blockedChildName = _children
                    .firstWhere((c) => c.id == value)
                    .displayName,
              );
            }
          },
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              for (final child in _children)
                RadioListTile<String>(
                  title: Text(child.displayName),
                  subtitle: _allocationFor(child.id) == null
                      ? const Text('No hostel allocation')
                      : null,
                  value: child.id,
                ),
            ],
          ),
        ),
        if (_blockedChildName != null)
          Padding(
            padding: EdgeInsets.only(top: SchoolSpacing.sm),
            child: Text(
              '$_blockedChildName has no hostel allocation, so an out-pass cannot be requested for them.',
              style: SchoolType.body.copyWith(color: colors.statusDanger),
            ),
          ),
      ],
    );
  }

  Widget _timesStep() {
    final colors = schoolColorsOf(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        ListTile(
          contentPadding: EdgeInsets.zero,
          title: const Text('Leave at'),
          subtitle: Text(
            _leaveAt == null ? 'Pick a date and time' : shortDateTime(_leaveAt!),
          ),
          trailing: const Icon(CupertinoIcons.calendar),
          onTap: _pickLeave,
        ),
        ListTile(
          contentPadding: EdgeInsets.zero,
          title: const Text('Expected return'),
          subtitle: Text(
            _returnAt == null
                ? 'Pick a date and time'
                : shortDateTime(_returnAt!),
          ),
          trailing: const Icon(CupertinoIcons.calendar),
          onTap: _pickReturn,
        ),
        if (_leaveAt != null &&
            _returnAt != null &&
            !_returnAt!.isAfter(_leaveAt!))
          Text(
            'The return must be after the leave time.',
            style: SchoolType.body.copyWith(color: colors.statusDanger),
          ),
        if (_leaveAt != null && !_leaveAt!.isAfter(DateTime.now()))
          Text(
            'The leave time must be in the future.',
            style: SchoolType.body.copyWith(color: colors.statusDanger),
          ),
      ],
    );
  }

  Widget _reasonStep() {
    return TextField(
      controller: _reason,
      maxLines: 4,
      textCapitalization: TextCapitalization.sentences,
      decoration: const InputDecoration(
        labelText: 'Reason for the out-pass',
        hintText: 'Family function in town',
      ),
      onChanged: (_) => setState(() {}),
    );
  }

  Widget _reviewStep() {
    final colors = schoolColorsOf(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        StepperReviewRow(label: 'Child', value: _childName),
        StepperReviewRow(
          label: 'Leave at',
          value: _leaveAt == null ? '' : shortDateTime(_leaveAt!),
        ),
        StepperReviewRow(
          label: 'Expected return',
          value: _returnAt == null ? '' : shortDateTime(_returnAt!),
        ),
        StepperReviewRow(label: 'Reason', value: _reason.text.trim()),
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
    return TintScaffold(
      title: 'Request out-pass',
      subtitle: 'Request submitted',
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
            'Out-pass requested for $_childName.',
            textAlign: TextAlign.center,
            style: SchoolType.title.copyWith(
              color: colors.textTextPrimary,
            ),
          ),
          SizedBox(height: SchoolSpacing.sm),
          Text(
            'The warden reviews the request. You can follow its status on the out-passes list.',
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
