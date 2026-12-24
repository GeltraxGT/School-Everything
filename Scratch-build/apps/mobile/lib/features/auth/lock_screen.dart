import 'package:flutter/cupertino.dart' show CupertinoIcons;
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../core/auth/auth_state.dart';
import '../../core/auth/biometric_unlock.dart';
import '../../core/storage/secure_credential_store.dart';
import '../../core/ui/ui.dart';
import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';

/// App-lock screen. Shown when the app was backgrounded or idle and
/// the session is [AuthStatus.locked].
///
/// Flow: biometric check first when the user enabled it, password
/// fallback otherwise. Either way the local check only unlocks the
/// app: [AuthController.unlockAfterLocalCheck] re-validates the
/// server session, so a revoked session still signs the user out
/// even after a biometric success.
class LockScreen extends StatefulWidget {
  const LockScreen({
    super.key,
    required this.auth,
    required this.biometric,
    required this.store,
  });

  final AuthController auth;
  final BiometricUnlock biometric;
  final SecureCredentialStore store;

  @override
  State<LockScreen> createState() => _LockScreenState();
}

class _LockScreenState extends State<LockScreen> {
  final _password = TextEditingController();
  bool _biometricOffered = false;
  bool _busy = false;
  String? _message;

  @override
  void initState() {
    super.initState();
    _tryBiometric();
  }

  @override
  void dispose() {
    _password.dispose();
    super.dispose();
  }

  Future<void> _tryBiometric() async {
    final enabled = await widget.store.readBiometricEnabled();
    if (!enabled || !mounted) return;
    setState(() => _biometricOffered = true);
    final ok = await widget.biometric.authenticate(
      reason: 'Unlock EduConnect.',
    );
    if (!mounted) return;
    if (ok) {
      await _unlock();
    } else {
      setState(
        () => _message = 'Biometric check did not succeed. Use your password.',
      );
    }
  }

  Future<void> _unlock() async {
    setState(() => _busy = true);
    await widget.auth.unlockAfterLocalCheck();
    if (!mounted) return;
    setState(() => _busy = false);
    if (widget.auth.status == AuthStatus.failure) {
      setState(() => _message = widget.auth.lastError?.message);
    }
  }

  Future<void> _unlockWithPassword() async {
    if (_password.text.isEmpty) {
      setState(() => _message = 'Enter your password.');
      return;
    }
    setState(() => _busy = true);
    final me = widget.auth.me;
    final identifier = me?.user.email ?? '';
    await widget.auth.login(identifier: identifier, password: _password.text);
    if (!mounted) return;
    setState(() => _busy = false);
    if (widget.auth.status == AuthStatus.failure) {
      setState(() => _message = widget.auth.lastError?.message);
    }
  }

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    final body = SchoolType.body.copyWith(color: colors.skyOn);
    // The label stays inside the field: on the edge it would sit on the sky.
    final field = FilledFieldBorder(
      borderRadius: BorderRadius.circular(kFieldRadius),
      borderSide: BorderSide(color: colors.surfaceBorder),
    );
    return AnnotatedRegion<SystemUiOverlayStyle>(
      value: SystemUiOverlayStyle.light,
      child: SkyBackground(
        full: true,
        child: Scaffold(
          backgroundColor: Colors.transparent,
          body: SafeArea(
            // Top aligned: white text stays off the pale end of the sky.
            child: SingleChildScrollView(
              padding: const EdgeInsets.fromLTRB(
                SchoolSpacing.xl,
                SchoolSpacing.xxxl,
                SchoolSpacing.xl,
                SchoolSpacing.xl,
              ),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  Icon(CupertinoIcons.lock, size: 32, color: colors.skyOn),
                  const SizedBox(height: SchoolSpacing.lg),
                  Text(
                    'Locked',
                    style: SchoolType.headline.copyWith(
                      fontSize: 22,
                      fontWeight: FontWeight.w500,
                      color: colors.skyOn,
                    ),
                    textAlign: TextAlign.center,
                  ),
                  const SizedBox(height: SchoolSpacing.sm),
                  Text(
                    'Your session is still signed in. Unlock to continue.',
                    style: body,
                    textAlign: TextAlign.center,
                  ),
                  const SizedBox(height: SchoolSpacing.xl),
                  if (_biometricOffered) ...[
                    FilledButton.icon(
                      onPressed: _busy ? null : _tryBiometric,
                      icon: const Icon(CupertinoIcons.lock_shield),
                      label: const Text('Unlock with biometrics'),
                    ),
                    const SizedBox(height: SchoolSpacing.md),
                  ],
                  TextField(
                    controller: _password,
                    obscureText: true,
                    autofillHints: const [AutofillHints.password],
                    decoration: InputDecoration(
                      labelText: 'Password',
                      filled: true,
                      fillColor: colors.surfaceSurface,
                      contentPadding: const EdgeInsets.symmetric(
                        horizontal: SchoolSpacing.lg,
                        vertical: SchoolSpacing.sm,
                      ),
                      border: field,
                      enabledBorder: field,
                      focusedBorder: field.copyWith(
                        borderSide: BorderSide(
                          color: colors.brandPrimary,
                          width: 2,
                        ),
                      ),
                    ),
                    onSubmitted: (_) => _unlockWithPassword(),
                  ),
                  const SizedBox(height: SchoolSpacing.md),
                  FilledButton(
                    onPressed: _busy ? null : _unlockWithPassword,
                    child: _busy
                        ? const SizedBox(
                            height: SchoolSpacing.lg,
                            width: SchoolSpacing.lg,
                            child: CircularProgressIndicator(strokeWidth: 2),
                          )
                        : const Text('Unlock with password'),
                  ),
                  if (_message != null) ...[
                    const SizedBox(height: SchoolSpacing.md),
                    Text(_message!, style: body, textAlign: TextAlign.center),
                  ],
                  const SizedBox(height: SchoolSpacing.lg),
                  TextButton(
                    style: TextButton.styleFrom(foregroundColor: colors.skyOn),
                    onPressed: () => widget.auth.logout(),
                    child: const Text('Sign out instead'),
                  ),
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }
}
