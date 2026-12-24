import 'package:flutter/cupertino.dart' show CupertinoIcons;
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:go_router/go_router.dart';

import '../../core/errors/api_error.dart';
import '../../core/models/models.dart';
import '../../core/network/api_client.dart';
import '../../core/ui/stepper_flow_scaffold.dart';
import '../../core/ui/vertical_stepper.dart';
import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import '../academics/academic_repository.dart';
import '../campus/campus_widgets.dart';
import '../home/screen_states.dart';

/// Apply leave (CHANGES.md §3.2, ref 2): a vertical stepper for a
/// leave application.
///
/// Steps: Child → Dates → Reason → Review. The flow collects and
/// validates everything a leave application needs, and the review
/// step shows the full summary. There is no leave-application
/// endpoint on the server (no `/leaves` resource in the OpenAPI
/// contract, and no leave permission in any preset), so the request
/// cannot be filed from the app today: the review step says so
/// plainly, and Continue becomes "Copy summary", which copies the
/// application text for the parent to send to the school by
/// another route. Nothing is faked as submitted. When the backend
/// gains a leave endpoint, the review step is where the POST goes.
class LeavePage extends StatefulWidget {
  const LeavePage({super.key, required this.apiClient});

  final ApiClient apiClient;

  @override
  State<LeavePage> createState() => _LeavePageState();
}

class _LeavePageState extends State<LeavePage> {
  late final AcademicRepository _repo;
  int _step = 0;
  bool _loading = true;
  ApiError? _error;

  List<StudentRecord> _children = const [];
  String? _childId;

  DateTime? _from;
  DateTime? _to;
  final _reason = TextEditingController();
  bool _copied = false;

  @override
  void initState() {
    super.initState();
    _repo = AcademicRepository(apiClient: widget.apiClient);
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
      final children = await _repo.fetchMyStudents();
      if (!mounted) return;
      setState(() {
        _children = children;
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

  String get _childName {
    for (final child in _children) {
      if (child.id == _childId) return child.displayName;
    }
    return '';
  }

  bool get _datesValid =>
      _from != null && _to != null && !_to!.isBefore(_from!);

  bool get _reasonValid => _reason.text.trim().isNotEmpty;

  bool get _canContinue => switch (_step) {
        0 => _childId != null,
        1 => _datesValid,
        2 => _reasonValid,
        _ => true,
      };

  List<VerticalStep> get _steps {
    return [
      VerticalStep(
        title: 'Child',
        subtitle: _step > 0 && _childId != null ? _childName : null,
        state: _step > 0
            ? VerticalStepState.complete
            : _step == 0
                ? VerticalStepState.active
                : VerticalStepState.upcoming,
      ),
      VerticalStep(
        title: 'Dates',
        subtitle: _step > 1 && _datesValid
            ? '${shortDate(_from!)} – ${shortDate(_to!)}'
            : null,
        state: _step > 1
            ? VerticalStepState.complete
            : _step == 1
                ? VerticalStepState.active
                : VerticalStepState.upcoming,
      ),
      VerticalStep(
        title: 'Reason',
        subtitle: _step > 2 && _reasonValid ? _reason.text.trim() : null,
        state: _step > 2
            ? VerticalStepState.complete
            : _step == 2
                ? VerticalStepState.active
                : VerticalStepState.upcoming,
      ),
      VerticalStep(
        title: 'Review',
        subtitle: _copied ? 'Summary copied' : null,
        state: _copied
            ? VerticalStepState.complete
            : _step == 3
                ? VerticalStepState.active
                : VerticalStepState.upcoming,
      ),
    ];
  }

  String get _summary {
    final from = _from == null ? '' : shortDate(_from!);
    final to = _to == null ? '' : shortDate(_to!);
    return 'Leave application for $_childName\n'
        'From $from to $to\n'
        'Reason: ${_reason.text.trim()}';
  }

  Future<void> _pickFrom() async {
    final picked = await showDatePicker(
      context: context,
      initialDate: _from ?? DateTime.now(),
      firstDate: DateTime.now().subtract(const Duration(days: 1)),
      lastDate: DateTime.now().add(const Duration(days: 365)),
    );
    if (picked != null) setState(() => _from = picked);
  }

  Future<void> _pickTo() async {
    final picked = await showDatePicker(
      context: context,
      initialDate: _to ?? (_from ?? DateTime.now()),
      firstDate: _from ?? DateTime.now().subtract(const Duration(days: 1)),
      lastDate: DateTime.now().add(const Duration(days: 365)),
    );
    if (picked != null) setState(() => _to = picked);
  }

  Future<void> _copySummary() async {
    await Clipboard.setData(ClipboardData(text: _summary));
    if (!mounted) return;
    setState(() => _copied = true);
  }

  void _continue() {
    if (_step < 3) {
      setState(() => _step++);
    } else {
      _copySummary();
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
    return StepperFlowScaffold(
      title: 'Apply leave',
      subtitle: 'A leave application for your child',
      instruction:
          'Pick your child, the dates they will be away, and why. Review it on the last step.',
      steps: _steps,
      stepBody: _loading
          ? ScreenStates.loading(rows: 3)
          : _error != null
              ? ScreenStates.error(_error!, onRetry: _load)
              : switch (_step) {
                  0 => _childStep(),
                  1 => _datesStep(),
                  2 => _reasonStep(),
                  _ => _reviewStep(),
                },
      canContinue: !_loading && _error == null && _canContinue,
      onBack: _back,
      onContinue: _continue,
      continueLabel: _step == 3 ? 'Copy summary' : 'Continue',
      // Loading / error / the no-children empty state are
      // ScreenStates widgets; their ListView needs a bounded
      // height, so they render un-scrolled (see the scaffold).
      scrollStepBody: !(_loading ||
          _error != null ||
          (_step == 0 && _children.isEmpty)),
    );
  }

  Widget _childStep() {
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
            if (value != null) setState(() => _childId = value);
          },
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              for (final child in _children)
                RadioListTile<String>(
                  title: Text(child.displayName),
                  value: child.id,
                ),
            ],
          ),
        ),
      ],
    );
  }

  Widget _datesStep() {
    final colors = schoolColorsOf(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        ListTile(
          contentPadding: EdgeInsets.zero,
          title: const Text('From'),
          subtitle: Text(_from == null ? 'Pick a date' : shortDate(_from!)),
          trailing: const Icon(CupertinoIcons.calendar),
          onTap: _pickFrom,
        ),
        ListTile(
          contentPadding: EdgeInsets.zero,
          title: const Text('To'),
          subtitle: Text(_to == null ? 'Pick a date' : shortDate(_to!)),
          trailing: const Icon(CupertinoIcons.calendar),
          onTap: _pickTo,
        ),
        if (_from != null && _to != null && _to!.isBefore(_from!))
          Text(
            'The end date must be on or after the start date.',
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
        labelText: 'Reason for leave',
        hintText: 'Family wedding out of town',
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
          label: 'From',
          value: _from == null ? '' : shortDate(_from!),
        ),
        StepperReviewRow(
          label: 'To',
          value: _to == null ? '' : shortDate(_to!),
        ),
        StepperReviewRow(label: 'Reason', value: _reason.text.trim()),
        SizedBox(height: SchoolSpacing.md),
        Text(
          'Leave applications cannot be filed from the app yet: the school has no leave endpoint to receive them. Copy the summary above and send it to the school office.',
          style: SchoolType.body.copyWith(
            color: colors.textTextSecondary,
          ),
        ),
        if (_copied) ...[
          SizedBox(height: SchoolSpacing.sm),
          Text(
            'Summary copied.',
            style: SchoolType.body.copyWith(color: colors.statusSuccess),
          ),
        ],
      ],
    );
  }
}
