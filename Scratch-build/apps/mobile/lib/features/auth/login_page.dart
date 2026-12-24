import 'package:flutter/cupertino.dart' show CupertinoIcons;
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../core/auth/auth_state.dart';
import '../../core/auth/biometric_unlock.dart';
import '../../core/errors/api_error.dart';
import '../../core/ui/ui.dart';
import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';

/// Login screen. No app bar: the full sky with the app name and one
/// line of welcome, then a sheet that fills to the bottom holding two
/// filled fields and the black "Sign in" button. The button stays disabled until both fields hold text.
///
/// First login works without biometrics; biometric re-entry is
/// offered only after a successful password login, and only with
/// the user's explicit consent (addendum §3).
class LoginPage extends StatefulWidget {
  const LoginPage({
    super.key,
    required this.auth,
    required this.biometric,
    required this.onBiometricEnrolled,
  });

  final AuthController auth;
  final BiometricUnlock biometric;
  final VoidCallback onBiometricEnrolled;

  @override
  State<LoginPage> createState() => _LoginPageState();
}

class _LoginPageState extends State<LoginPage> {
  final _formKey = GlobalKey<FormState>();
  final _identifier = TextEditingController();
  final _password = TextEditingController();
  bool _obscurePassword = true;
  bool _submitting = false;

  @override
  void initState() {
    super.initState();
    _identifier.addListener(_onFieldChanged);
    _password.addListener(_onFieldChanged);
  }

  void _onFieldChanged() => setState(() {});

  @override
  void dispose() {
    _identifier.removeListener(_onFieldChanged);
    _password.removeListener(_onFieldChanged);
    _identifier.dispose();
    _password.dispose();
    super.dispose();
  }

  bool get _canSubmit =>
      !_submitting &&
      _identifier.text.trim().isNotEmpty &&
      _password.text.isNotEmpty;

  Future<void> _submit() async {
    if (!_formKey.currentState!.validate()) return;
    setState(() => _submitting = true);
    await widget.auth.login(
      identifier: _identifier.text.trim(),
      password: _password.text,
    );
    if (!mounted) return;
    setState(() => _submitting = false);
    final error = widget.auth.lastError;
    if (error != null && widget.auth.status == AuthStatus.failure) {
      ScaffoldMessenger.of(
        context,
      ).showSnackBar(SnackBar(content: Text(error.message)));
    }
  }

  Future<void> _offerBiometricOptIn() async {
    final available = await widget.biometric.isAvailable;
    if (!available || !mounted) return;
    final enrolled = await widget.biometric.isEnrolled;
    if (!enrolled || !mounted) return;
    final enable = await showDialog<bool>(
      context: context,
      builder: (context) => AlertDialog(
        title: const Text('Unlock with biometrics?'),
        content: const Text(
          'After this login you can re-enter the app with your '
          'fingerprint or face instead of typing your password. '
          'Your biometric data never leaves your device, and you '
          'can turn this off in Settings at any time.',
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(context).pop(false),
            child: const Text('Not now'),
          ),
          FilledButton(
            onPressed: () => Navigator.of(context).pop(true),
            child: const Text('Enable'),
          ),
        ],
      ),
    );
    if (enable == true) {
      widget.onBiometricEnrolled();
    }
  }

  InputDecoration _fieldDecoration(
    SchoolColors colors,
    String label, {
    Widget? suffixIcon,
  }) {
    final border = FilledFieldBorder(
      borderRadius: BorderRadius.circular(kFieldRadius),
      borderSide: schoolModeOf(context) == SchoolThemeMode.highContrast
          ? BorderSide(color: colors.surfaceBorder)
          : BorderSide.none,
    );
    return InputDecoration(
      labelText: label,
      labelStyle: SchoolType.body.copyWith(color: colors.textTextSecondary),
      filled: true,
      fillColor: colors.skyRow,
      contentPadding: const EdgeInsets.symmetric(
        horizontal: SchoolSpacing.lg,
        vertical: SchoolSpacing.sm,
      ),
      border: border,
      enabledBorder: border,
      focusedBorder: border.copyWith(
        borderSide: BorderSide(color: colors.brandPrimary, width: 2),
      ),
      suffixIcon: suffixIcon,
    );
  }

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    return AnnotatedRegion<SystemUiOverlayStyle>(
      value: SystemUiOverlayStyle.light,
      child: SkyBackground(
        full: true,
        child: Scaffold(
          backgroundColor: Colors.transparent,
          body: ListenableBuilder(
            listenable: widget.auth,
            builder: (context, _) {
              if (widget.auth.status == AuthStatus.authenticated ||
                  widget.auth.status == AuthStatus.needsTenant) {
                WidgetsBinding.instance.addPostFrameCallback(
                  (_) => _offerBiometricOptIn(),
                );
              }
              final error = widget.auth.lastError;
              return SafeArea(
                bottom: false,
                child: CustomScrollView(
                  slivers: [
                    SliverFillRemaining(
                      hasScrollBody: false,
                      // The sky takes the free height; the panel hugs the form.
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.stretch,
                        children: [
                          Expanded(child: Center(child: _header(colors))),
                          SkyStagger(
                            index: 0,
                            child: SkyPanel(
                              hug: true,
                              color: colors.skySheet,
                              child: Padding(
                                padding: EdgeInsets.fromLTRB(
                                  SchoolSpacing.xl,
                                  SchoolSpacing.xl,
                                  SchoolSpacing.xl,
                                  SchoolSpacing.xl +
                                      MediaQuery.paddingOf(context).bottom,
                                ),
                                child: Form(
                                  key: _formKey,
                                  child: Column(
                                    crossAxisAlignment:
                                        CrossAxisAlignment.stretch,
                                    children: [
                                      TextFormField(
                                        controller: _identifier,
                                        keyboardType:
                                            TextInputType.emailAddress,
                                        textInputAction: TextInputAction.next,
                                        autofillHints: const [
                                          AutofillHints.username,
                                        ],
                                        decoration: _fieldDecoration(
                                          colors,
                                          'Email or username',
                                        ),
                                        validator: (value) {
                                          if (value == null ||
                                              value.trim().isEmpty) {
                                            return 'Enter your email or username.';
                                          }
                                          return null;
                                        },
                                      ),
                                      SizedBox(height: SchoolSpacing.md),
                                      TextFormField(
                                        controller: _password,
                                        obscureText: _obscurePassword,
                                        textInputAction: TextInputAction.done,
                                        onFieldSubmitted: (_) {
                                          if (_canSubmit) _submit();
                                        },
                                        autofillHints: const [
                                          AutofillHints.password,
                                        ],
                                        decoration: _fieldDecoration(
                                          colors,
                                          'Password',
                                          suffixIcon: IconButton(
                                            tooltip: _obscurePassword
                                                ? 'Show password'
                                                : 'Hide password',
                                            icon: Icon(
                                              _obscurePassword
                                                  ? CupertinoIcons.eye
                                                  : CupertinoIcons.eye_slash,
                                              color: colors.textTextSecondary,
                                            ),
                                            onPressed: () => setState(
                                              () => _obscurePassword =
                                                  !_obscurePassword,
                                            ),
                                          ),
                                        ),
                                        validator: (value) {
                                          if (value == null || value.isEmpty) {
                                            return 'Enter your password.';
                                          }
                                          return null;
                                        },
                                      ),
                                      SizedBox(height: SchoolSpacing.sm),
                                      if (error != null &&
                                          widget.auth.status ==
                                              AuthStatus.failure)
                                        _ErrorBanner(error: error),
                                      SizedBox(height: SchoolSpacing.lg),
                                      ConstrainedBox(
                                        constraints: const BoxConstraints(
                                          minHeight:
                                              SchoolSpacing.xxxl +
                                              SchoolSpacing.sm,
                                        ),
                                        child: FilledButton(
                                          onPressed: _canSubmit
                                              ? _submit
                                              : null,
                                          child: _submitting
                                              ? const SizedBox(
                                                  height: SchoolSpacing.lg,
                                                  width: SchoolSpacing.lg,
                                                  child:
                                                      CircularProgressIndicator(
                                                        strokeWidth: 2,
                                                      ),
                                                )
                                              : const Text('Sign in'),
                                        ),
                                      ),
                                      if (error != null && error.isRateLimited)
                                        Padding(
                                          padding: EdgeInsets.only(
                                            top: SchoolSpacing.md,
                                          ),
                                          child: Text(
                                            'Too many attempts. Wait before trying again.',
                                            textAlign: TextAlign.center,
                                            style: SchoolType.caption.copyWith(
                                              color: colors.textTextSecondary,
                                            ),
                                          ),
                                        ),
                                    ],
                                  ),
                                ),
                              ),
                            ),
                          ),
                        ],
                      ),
                    ),
                  ],
                ),
              );
            },
          ),
        ),
      ),
    );
  }

  Widget _header(SchoolColors colors) => Padding(
    padding: const EdgeInsets.fromLTRB(
      SchoolSpacing.xl,
      SchoolSpacing.xxl,
      SchoolSpacing.xl,
      SchoolSpacing.xxl,
    ),
    child: Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(
          'EduConnect',
          textAlign: TextAlign.center,
          style: SchoolType.display.copyWith(color: colors.skyOn),
        ),
        const SizedBox(height: SchoolSpacing.sm),
        Text(
          'Your school day, in one place.',
          textAlign: TextAlign.center,
          style: SchoolType.headline.copyWith(color: colors.skyOn),
        ),
        const SizedBox(height: SchoolSpacing.sm),
        Text(
          'Sign in with the account your school gave you.',
          textAlign: TextAlign.center,
          style: SchoolType.body.copyWith(fontSize: 15, color: colors.skyOn),
        ),
      ],
    ),
  );
}

class _ErrorBanner extends StatelessWidget {
  const _ErrorBanner({required this.error});

  final ApiError error;

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    return Container(
      padding: EdgeInsets.all(SchoolSpacing.md),
      decoration: BoxDecoration(
        color: colors.skyRow,
        borderRadius: BorderRadius.circular(SchoolRadius.card),
        border: Border.all(color: colors.statusDanger),
      ),
      child: Text(
        error.message,
        style: SchoolType.body.copyWith(color: colors.statusDanger),
      ),
    );
  }
}
