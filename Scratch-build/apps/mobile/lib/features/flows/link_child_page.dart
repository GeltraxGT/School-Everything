import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:go_router/go_router.dart';

import '../../core/errors/api_error.dart';
import '../../core/models/models.dart';
import '../../core/network/api_client.dart';
import '../../core/ui/illustrations.dart';
import '../../core/ui/stepper_flow_scaffold.dart';
import '../../core/ui/vertical_stepper.dart';
import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import '../home/screen_states.dart';
import 'guardians_repository.dart';

/// Link a child (CHANGES.md §3.2, ref 2): a vertical stepper that
/// prepares a link request.
///
/// Steps: Your guardian record → Child details → Review. The
/// first step shows the caller's own guardian record from `GET
/// /api/v1/guardians`; the second collects the child the parent
/// wants linked (admission number, name, relationship). There is
/// no self-service link on the server: creating a relationship
/// needs `students.record.manage`, which the parent preset does
/// not hold, and the server takes a student id, which a parent
/// cannot look up by admission number. So the review step says so
/// plainly, and Continue becomes "Copy request", which copies the
/// exact details the school office needs to make the link. Nothing
/// is faked as linked. When the backend gains a lookup plus a
/// self-link, the review step is where the POST goes.
class LinkChildPage extends StatefulWidget {
  const LinkChildPage({super.key, required this.apiClient});

  final ApiClient apiClient;

  @override
  State<LinkChildPage> createState() => _LinkChildPageState();
}

class _LinkChildPageState extends State<LinkChildPage> {
  late final GuardiansRepository _repo;
  int _step = 0;
  bool _loading = true;
  ApiError? _error;

  List<GuardianRecord> _guardians = const [];
  String? _guardianId;

  final _admissionNumber = TextEditingController();
  final _firstName = TextEditingController();
  final _lastName = TextEditingController();
  String _relationship = 'mother';
  bool _copied = false;

  @override
  void initState() {
    super.initState();
    _repo = GuardiansRepository(apiClient: widget.apiClient);
    _load();
  }

  @override
  void dispose() {
    _admissionNumber.dispose();
    _firstName.dispose();
    _lastName.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final guardians = await _repo.fetchGuardians();
      if (!mounted) return;
      setState(() {
        _guardians = guardians;
        if (guardians.length == 1) _guardianId = guardians.first.id;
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

  String get _guardianName {
    for (final guardian in _guardians) {
      if (guardian.id == _guardianId) return guardian.displayName;
    }
    return '';
  }

  bool get _detailsValid =>
      _admissionNumber.text.trim().isNotEmpty &&
      _firstName.text.trim().isNotEmpty &&
      _lastName.text.trim().isNotEmpty;

  bool get _canContinue => switch (_step) {
        0 => _guardianId != null,
        1 => _detailsValid,
        _ => true,
      };

  List<VerticalStep> get _steps {
    return [
      VerticalStep(
        title: 'Your guardian record',
        subtitle: _step > 0 && _guardianId != null ? _guardianName : null,
        state: _step > 0
            ? VerticalStepState.complete
            : _step == 0
                ? VerticalStepState.active
                : VerticalStepState.upcoming,
      ),
      VerticalStep(
        title: 'Child details',
        subtitle: _step > 1 && _detailsValid
            ? '${_firstName.text.trim()} ${_lastName.text.trim()}'
            : null,
        state: _step > 1
            ? VerticalStepState.complete
            : _step == 1
                ? VerticalStepState.active
                : VerticalStepState.upcoming,
      ),
      VerticalStep(
        title: 'Review',
        subtitle: _copied ? 'Request copied' : null,
        state: _copied
            ? VerticalStepState.complete
            : _step == 2
                ? VerticalStepState.active
                : VerticalStepState.upcoming,
      ),
    ];
  }

  String get _request {
    return 'Link request\n'
        'Guardian: $_guardianName\n'
        'Child: ${_firstName.text.trim()} ${_lastName.text.trim()} '
        '(admission ${_admissionNumber.text.trim()})\n'
        'Relationship: $_relationship';
  }

  Future<void> _copyRequest() async {
    await Clipboard.setData(ClipboardData(text: _request));
    if (!mounted) return;
    setState(() => _copied = true);
  }

  void _continue() {
    if (_step < 2) {
      setState(() => _step++);
    } else {
      _copyRequest();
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
      illustration: SchoolIllustrations.image(
        SchoolIllustrations.linkChild,
        semanticsLabel: 'Link a child illustration',
      ),
      title: 'Link a child',
      subtitle: 'Connect a student to your account',
      instruction:
          'Check your guardian record, then tell us which child to link. The school makes the link; this prepares the exact request.',
      steps: _steps,
      stepBody: _loading
          ? ScreenStates.loading(rows: 3)
          : _error != null
              ? ScreenStates.error(_error!, onRetry: _load)
              : switch (_step) {
                  0 => _guardianStep(),
                  1 => _detailsStep(),
                  _ => _reviewStep(),
                },
      canContinue: !_loading && _error == null && _canContinue,
      onBack: _back,
      onContinue: _continue,
      continueLabel: _step == 2 ? 'Copy request' : 'Continue',
      // Loading / error / the no-guardian empty state are
      // ScreenStates widgets; their ListView needs a bounded
      // height, so they render un-scrolled (see the scaffold).
      scrollStepBody: !(_loading ||
          _error != null ||
          (_step == 0 && _guardians.isEmpty)),
    );
  }

  Widget _guardianStep() {
    final colors = schoolColorsOf(context);
    if (_guardians.isEmpty) {
      return ScreenStates.empty(
        title: 'No guardian record',
        body:
            'There is no guardian record for this account yet. Ask the school office to create one for you, then come back here.',
      );
    }
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(
          'Linking uses this guardian record:',
          style: SchoolType.body.copyWith(
            color: colors.textTextSecondary,
          ),
        ),
        SizedBox(height: SchoolSpacing.sm),
        RadioGroup<String>(
          groupValue: _guardianId,
          onChanged: (value) {
            if (value != null) setState(() => _guardianId = value);
          },
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              for (final guardian in _guardians)
                RadioListTile<String>(
                  title: Text(guardian.displayName),
                  subtitle: guardian.email == null
                      ? null
                      : Text(guardian.email!),
                  value: guardian.id,
                ),
            ],
          ),
        ),
      ],
    );
  }

  Widget _detailsStep() {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        TextField(
          controller: _admissionNumber,
          textCapitalization: TextCapitalization.characters,
          decoration: const InputDecoration(
            labelText: 'Admission number',
            hintText: 'As printed on the fee receipt',
          ),
          onChanged: (_) => setState(() {}),
        ),
        SizedBox(height: SchoolSpacing.md),
        TextField(
          controller: _firstName,
          textCapitalization: TextCapitalization.words,
          decoration: const InputDecoration(
            labelText: 'Child first name',
          ),
          onChanged: (_) => setState(() {}),
        ),
        SizedBox(height: SchoolSpacing.md),
        TextField(
          controller: _lastName,
          textCapitalization: TextCapitalization.words,
          decoration: const InputDecoration(
            labelText: 'Child last name',
          ),
          onChanged: (_) => setState(() {}),
        ),
        SizedBox(height: SchoolSpacing.md),
        DropdownButtonFormField<String>(
          initialValue: _relationship,
          decoration: const InputDecoration(labelText: 'Relationship'),
          items: const [
            DropdownMenuItem(value: 'mother', child: Text('Mother')),
            DropdownMenuItem(value: 'father', child: Text('Father')),
            DropdownMenuItem(value: 'guardian', child: Text('Guardian')),
            DropdownMenuItem(value: 'other', child: Text('Other')),
          ],
          onChanged: (value) {
            if (value != null) setState(() => _relationship = value);
          },
        ),
      ],
    );
  }

  Widget _reviewStep() {
    final colors = schoolColorsOf(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        StepperReviewRow(label: 'Guardian', value: _guardianName),
        StepperReviewRow(
          label: 'Child',
          value:
              '${_firstName.text.trim()} ${_lastName.text.trim()}',
        ),
        StepperReviewRow(
          label: 'Admission number',
          value: _admissionNumber.text.trim(),
        ),
        StepperReviewRow(label: 'Relationship', value: _relationship),
        SizedBox(height: SchoolSpacing.md),
        Text(
          'Parents cannot link a child themselves yet: the link needs a permission this account does not hold, and the school looks the student up by admission number. Copy this request and give it to the school office.',
          style: SchoolType.body.copyWith(
            color: colors.textTextSecondary,
          ),
        ),
        if (_copied) ...[
          SizedBox(height: SchoolSpacing.sm),
          Text(
            'Request copied.',
            style: SchoolType.body.copyWith(color: colors.statusSuccess),
          ),
        ],
      ],
    );
  }
}
