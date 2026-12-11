import 'package:flutter/material.dart';
import 'package:flutter/physics.dart';

import '../../core/auth/auth_state.dart';
import '../../core/auth/biometric_unlock.dart';
import '../../core/errors/api_error.dart';
import '../../core/ui/illustrations.dart';
import '../../core/ui/ui.dart';
import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';

/// Login screen (phoneUI §1, refs 9 and 8). No app bar: a lavender
/// canvas with the sign-in illustration, a Display title, and a
/// white sheet holding two filled fields and a primary pill. The
/// pill stays disabled until both fields hold text.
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

class _LoginPageState extends State<LoginPage> with SingleTickerProviderStateMixin {
  final _formKey = GlobalKey<FormState>();
  final _identifier = TextEditingController();
  final _password = TextEditingController();
  bool _obscurePassword = true;
  bool _submitting = false;

  /// Sheet entrance: a spring from the bottom (kSheetSpring). Under
  /// reduced motion it jumps to rest.
  late final AnimationController _sheet = AnimationController.unbounded(vsync: this);
  bool _sheetStarted = false;

  @override
  void initState() {
    super.initState();
    _identifier.addListener(_onFieldChanged);
    _password.addListener(_onFieldChanged);
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_sheetStarted) return;
    _sheetStarted = true;
    if (reduceMotion(context)) {
      _sheet.value = 1;
    } else {
      _sheet.animateWith(SpringSimulation(kSheetSpring, 0, 1, 0));
    }
  }

  void _onFieldChanged() => setState(() {});

  @override
  void dispose() {
    _identifier.removeListener(_onFieldChanged);
    _password.removeListener(_onFieldChanged);
    _sheet.dispose();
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
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text(error.message)),
      );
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
    final radius = BorderRadius.circular(kFieldRadius);
    return InputDecoration(
      labelText: label,
      // Filled iOS-style field: the label is a placeholder, it never
      // floats above the fill (which would sit outside the field).
      floatingLabelBehavior: FloatingLabelBehavior.never,
      labelStyle: SchoolType.body.copyWith(color: colors.textTextSecondary),
      filled: true,
      fillColor: colors.surfaceSurfaceRaised,
      contentPadding: EdgeInsets.symmetric(
        horizontal: SchoolSpacing.lg,
        vertical: SchoolSpacing.md,
      ),
      border: OutlineInputBorder(borderRadius: radius, borderSide: BorderSide.none),
      enabledBorder: OutlineInputBorder(borderRadius: radius, borderSide: BorderSide.none),
      focusedBorder: OutlineInputBorder(
        borderRadius: radius,
        borderSide: BorderSide(color: colors.brandPrimary, width: 2),
      ),
      suffixIcon: suffixIcon,
    );
  }

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    return TintScaffold(
      body: ListenableBuilder(
        listenable: widget.auth,
        builder: (context, _) {
          if (widget.auth.status == AuthStatus.authenticated ||
              widget.auth.status == AuthStatus.needsTenant) {
            WidgetsBinding.instance.addPostFrameCallback((_) => _offerBiometricOptIn());
          }
          final error = widget.auth.lastError;
          return SingleChildScrollView(
            padding: EdgeInsets.only(
              top: SchoolSpacing.xl,
              bottom: SchoolSpacing.xl,
            ),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Center(
                  child: ExcludeSemantics(
                    // The PNG has an opaque white ground: a card
                    // radius makes it read as a tile, not a box.
                    child: ClipRRect(
                      borderRadius: BorderRadius.circular(SchoolRadius.card),
                      child: SchoolIllustrations.image(
                        SchoolIllustrations.onboarding,
                        height: SchoolSpacing.xxxl * 3 + SchoolSpacing.xl,
                      ),
                    ),
                  ),
                ),
                SizedBox(height: SchoolSpacing.lg),
                Text(
                  'School Platform',
                  textAlign: TextAlign.center,
                  style: SchoolType.display.copyWith(color: colors.textTextPrimary),
                ),
                SizedBox(height: SchoolSpacing.sm),
                Text(
                  'Sign in with your school account. Your institution is '
                  'picked from your memberships after sign-in.',
                  textAlign: TextAlign.center,
                  style: SchoolType.body.copyWith(color: colors.textTextSecondary),
                ),
                SizedBox(height: SchoolSpacing.xl),
                AnimatedBuilder(
                  animation: _sheet,
                  builder: (context, child) => Transform.translate(
                    offset: Offset(
                      0,
                      (1 - _sheet.value.clamp(0.0, 1.0).toDouble()) * SchoolSpacing.xxxl * 2,
                    ),
                    child: child,
                  ),
                  child: Container(
                    padding: EdgeInsets.all(SchoolSpacing.lg),
                    decoration: BoxDecoration(
                      color: colors.surfaceSurface,
                      borderRadius: BorderRadius.circular(SchoolRadius.sheet),
                      boxShadow: [
                        BoxShadow(
                          color: colors.textTextPrimary.withValues(alpha: 0.08),
                          offset: Offset(0, SchoolSpacing.xs),
                          blurRadius: SchoolSpacing.lg,
                        ),
                      ],
                    ),
                    child: Form(
                      key: _formKey,
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.stretch,
                        children: [
                          TextFormField(
                            controller: _identifier,
                            keyboardType: TextInputType.emailAddress,
                            textInputAction: TextInputAction.next,
                            autofillHints: const [AutofillHints.username],
                            decoration: _fieldDecoration(colors, 'Email or username'),
                            validator: (value) {
                              if (value == null || value.trim().isEmpty) {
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
                            autofillHints: const [AutofillHints.password],
                            decoration: _fieldDecoration(
                              colors,
                              'Password',
                              suffixIcon: IconButton(
                                tooltip: _obscurePassword
                                    ? 'Show password'
                                    : 'Hide password',
                                icon: Icon(
                                  _obscurePassword
                                      ? Icons.visibility
                                      : Icons.visibility_off,
                                  color: colors.textTextSecondary,
                                ),
                                onPressed: () => setState(
                                  () => _obscurePassword = !_obscurePassword,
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
                          if (error != null && widget.auth.status == AuthStatus.failure)
                            _ErrorBanner(error: error),
                          SizedBox(height: SchoolSpacing.lg),
                          SizedBox(
                            height: SchoolSpacing.xxxl + SchoolSpacing.xs,
                            child: FilledButton(
                              onPressed: _canSubmit ? _submit : null,
                              style: FilledButton.styleFrom(
                                backgroundColor: colors.brandPrimary,
                                foregroundColor: colors.brandOnPrimary,
                                disabledBackgroundColor: colors.surfaceChip,
                                disabledForegroundColor: colors.textTextMuted,
                                shape: RoundedRectangleBorder(
                                  borderRadius: BorderRadius.circular(SchoolRadius.button),
                                ),
                              ),
                              child: _submitting
                                  ? const SizedBox(
                                      height: SchoolSpacing.lg,
                                      width: SchoolSpacing.lg,
                                      child: CircularProgressIndicator(strokeWidth: 2),
                                    )
                                  : const Text('Sign in'),
                            ),
                          ),
                          if (error != null && error.isRateLimited)
                            Padding(
                              padding: EdgeInsets.only(top: SchoolSpacing.md),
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
              ],
            ),
          );
        },
      ),
    );
  }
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
        color: colors.surfaceSurfaceRaised,
        borderRadius: BorderRadius.circular(SchoolRadius.control),
        border: Border.all(color: colors.statusDanger),
      ),
      child: Text(
        error.message,
        style: SchoolType.body.copyWith(color: colors.statusDanger),
      ),
    );
  }
}
