import 'package:flutter/cupertino.dart' show CupertinoIcons;
import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../../core/auth/auth_state.dart';
import '../../core/errors/api_error.dart';
import '../../core/models/models.dart';
import '../../core/network/api_client.dart';
import '../../core/ui/illustrations.dart';
import '../../core/ui/stepper_flow_scaffold.dart';
import '../../core/ui/vertical_stepper.dart';
import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import '../academics/academic_repository.dart';
import '../home/screen_states.dart';
import '../notifications/inbox_repository.dart';

/// Onboarding (CHANGES.md §3.2, ref 2): the guided first-run
/// stepper for a signed-in parent — Verify account → Find your
/// school → Link child → Turn on alerts.
///
/// Every step shows real session data, never placeholders: the
/// signed-in account from [AuthController.me], the active tenant
/// from its memberships, the linked children from `GET
/// /api/v1/students`, and the alert switch writes the real
/// notification preferences. A step that has nothing to show says
/// so with the next action: no school yet links to `/tenant`, no
/// children yet links to the admission flow. Finishing goes Home.
class OnboardingPage extends StatefulWidget {
  const OnboardingPage({
    super.key,
    required this.apiClient,
    required this.auth,
  });

  final ApiClient apiClient;
  final AuthController auth;

  @override
  State<OnboardingPage> createState() => _OnboardingPageState();
}

class _OnboardingPageState extends State<OnboardingPage> {
  late final AcademicRepository _academics;
  late final InboxRepository _inbox;
  int _step = 0;

  bool _childrenLoading = true;
  ApiError? _childrenError;
  List<StudentRecord> _children = const [];

  bool _prefsLoading = true;
  ApiError? _prefsError;
  NotificationPreferences? _prefs;
  bool _savingAlerts = false;

  @override
  void initState() {
    super.initState();
    _academics = AcademicRepository(apiClient: widget.apiClient);
    _inbox = InboxRepository(apiClient: widget.apiClient);
    _loadChildren();
    _loadPrefs();
  }

  Future<void> _loadChildren() async {
    setState(() {
      _childrenLoading = true;
      _childrenError = null;
    });
    try {
      final children = await _academics.fetchMyStudents();
      if (!mounted) return;
      setState(() {
        _children = children;
        _childrenLoading = false;
      });
    } catch (e) {
      if (!mounted) return;
      setState(() {
        _childrenError = toApiError(e);
        _childrenLoading = false;
      });
    }
  }

  Future<void> _loadPrefs() async {
    setState(() {
      _prefsLoading = true;
      _prefsError = null;
    });
    try {
      final prefs = await _inbox.fetchPreferences();
      if (!mounted) return;
      setState(() {
        _prefs = prefs;
        _prefsLoading = false;
      });
    } catch (e) {
      if (!mounted) return;
      setState(() {
        _prefsError = toApiError(e);
        _prefsLoading = false;
      });
    }
  }

  Future<void> _setAlerts(bool enabled) async {
    setState(() => _savingAlerts = true);
    try {
      final prefs = await _inbox.updatePreferences(pushEnabled: enabled);
      if (!mounted) return;
      setState(() {
        _prefs = prefs;
        _savingAlerts = false;
      });
    } catch (e) {
      if (!mounted) return;
      setState(() {
        _prefsError = toApiError(e);
        _savingAlerts = false;
      });
    }
  }

  String get _accountName {
    final me = widget.auth.me;
    if (me == null) return '';
    return me.user.displayName.isNotEmpty
        ? me.user.displayName
        : me.user.email;
  }

  String? get _tenantName {
    final me = widget.auth.me;
    if (me == null) return null;
    final activeId = me.activeTenantId;
    for (final membership in me.memberships) {
      if (activeId != null && membership.tenantId == activeId) {
        return membership.tenantName;
      }
    }
    if (me.memberships.isNotEmpty) return me.memberships.first.tenantName;
    return null;
  }

  List<VerticalStep> get _steps {
    return [
      VerticalStep(
        title: 'Verify account',
        subtitle: _step > 0 ? _accountName : null,
        state: _step > 0
            ? VerticalStepState.complete
            : _step == 0
                ? VerticalStepState.active
                : VerticalStepState.upcoming,
      ),
      VerticalStep(
        title: 'Find your school',
        subtitle: _step > 1 ? _tenantName : null,
        state: _step > 1
            ? VerticalStepState.complete
            : _step == 1
                ? VerticalStepState.active
                : VerticalStepState.upcoming,
      ),
      VerticalStep(
        title: 'Link child',
        subtitle: _step > 2
            ? (_children.isEmpty
                ? 'No children linked yet'
                : '${_children.length} linked')
            : null,
        state: _step > 2
            ? VerticalStepState.complete
            : _step == 2
                ? VerticalStepState.active
                : VerticalStepState.upcoming,
      ),
      VerticalStep(
        title: 'Turn on alerts',
        subtitle: _step > 3
            ? (_prefs?.pushEnabled == true ? 'Alerts on' : 'Alerts off')
            : null,
        state: _step == 3
            ? VerticalStepState.active
            : VerticalStepState.upcoming,
      ),
    ];
  }

  void _continue() {
    if (_step < 3) {
      setState(() => _step++);
    } else {
      context.go('/home');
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
        SchoolIllustrations.onboarding,
        semanticsLabel: 'Onboarding illustration',
      ),
      title: 'Get set up',
      subtitle: 'Four quick steps before you start',
      instruction:
          'This walks you through your account, your school, your children, and alerts. Each step shows what the school already knows about you.',
      steps: _steps,
      stepBody: switch (_step) {
        0 => _accountStep(),
        1 => _schoolStep(),
        2 => _childrenStep(),
        _ => _alertsStep(),
      },
      canContinue: true,
      onBack: _back,
      onContinue: _continue,
      continueLabel: _step == 3 ? 'Done' : 'Continue',
      // The children / alerts steps render a ScreenStates
      // loading or error state; their ListView needs a bounded
      // height, so they render un-scrolled (see the scaffold).
      scrollStepBody: !((_step == 2 &&
              (_childrenLoading || _childrenError != null)) ||
          (_step == 3 && (_prefsLoading || _prefsError != null))),
    );
  }

  Widget _accountStep() {
    final me = widget.auth.me;
    final colors = schoolColorsOf(context);
    if (me == null) {
      return Text(
        'You are not signed in. Sign in first, then come back here.',
        style: SchoolType.body.copyWith(color: colors.textTextSecondary),
      );
    }
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        StepperReviewRow(label: 'Name', value: _accountName),
        StepperReviewRow(label: 'Email', value: me.user.email),
        SizedBox(height: SchoolSpacing.md),
        Text(
          'This is the account you signed in with. If it is not you, sign out and sign in with the right account.',
          style: SchoolType.body.copyWith(
            color: colors.textTextSecondary,
          ),
        ),
      ],
    );
  }

  Widget _schoolStep() {
    final colors = schoolColorsOf(context);
    final tenant = _tenantName;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (tenant != null)
          StepperReviewRow(label: 'School', value: tenant)
        else
          Text(
            'No school is selected for this account yet.',
            style: SchoolType.body.copyWith(
              color: colors.textTextSecondary,
            ),
          ),
        SizedBox(height: SchoolSpacing.md),
        OutlinedButton(
          onPressed: () => context.go('/tenant'),
          child: Text(tenant == null ? 'Choose your school' : 'Change school'),
        ),
      ],
    );
  }

  Widget _childrenStep() {
    if (_childrenLoading) return ScreenStates.loading(rows: 2);
    if (_childrenError != null) {
      return ScreenStates.error(_childrenError!, onRetry: _loadChildren);
    }
    final colors = schoolColorsOf(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (_children.isEmpty) ...[
          Text(
            'No children are linked to this account yet. The school links children to parents; if your child is already a student here, ask the school office to link them. If they are not a student yet, apply for admission.',
            style: SchoolType.body.copyWith(
              color: colors.textTextSecondary,
            ),
          ),
          SizedBox(height: SchoolSpacing.md),
          OutlinedButton(
            onPressed: () => context.push('/admissions/new'),
            child: const Text('Apply for admission'),
          ),
          SizedBox(height: SchoolSpacing.sm),
          OutlinedButton(
            onPressed: () => context.push('/link-child'),
            child: const Text('Link a child'),
          ),
        ] else
          for (final child in _children)
            ListTile(
              contentPadding: EdgeInsets.zero,
              title: Text(child.displayName),
              subtitle: Text(child.enrollmentStatus),
              trailing: const Icon(CupertinoIcons.checkmark_circle),
            ),
      ],
    );
  }

  Widget _alertsStep() {
    if (_prefsLoading) return ScreenStates.loading(rows: 2);
    if (_prefsError != null) {
      return ScreenStates.error(_prefsError!, onRetry: _loadPrefs);
    }
    final colors = schoolColorsOf(context);
    final prefs = _prefs!;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        SwitchListTile.adaptive(
          contentPadding: EdgeInsets.zero,
          title: const Text('Push alerts'),
          subtitle: const Text(
            'Fee reminders, notices, and attendance alerts on this device.',
          ),
          value: prefs.pushEnabled,
          onChanged: _savingAlerts ? null : _setAlerts,
        ),
        SizedBox(height: SchoolSpacing.sm),
        Text(
          'You can change this later in Me → Notifications.',
          style: SchoolType.body.copyWith(
            color: colors.textTextSecondary,
          ),
        ),
      ],
    );
  }
}
