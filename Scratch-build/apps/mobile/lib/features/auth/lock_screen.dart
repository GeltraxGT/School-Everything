import 'package:flutter/cupertino.dart' show CupertinoIcons;
import 'package:flutter/material.dart';

import '../../core/auth/auth_state.dart';
import '../../core/auth/biometric_unlock.dart';
import '../../core/storage/secure_credential_store.dart';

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
    return Scaffold(
      body: Center(
        child: SingleChildScrollView(
          padding: const EdgeInsets.all(24),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              const Icon(CupertinoIcons.lock, size: 48),
              const SizedBox(height: 16),
              Text(
                'Locked',
                style: Theme.of(context).textTheme.headlineMedium,
                textAlign: TextAlign.center,
              ),
              const SizedBox(height: 8),
              const Text(
                'Your session is still signed in. Unlock to continue.',
                textAlign: TextAlign.center,
              ),
              const SizedBox(height: 24),
              if (_biometricOffered)
                FilledButton.icon(
                  onPressed: _busy ? null : _tryBiometric,
                  icon: const Icon(CupertinoIcons.lock_shield),
                  label: const Text('Unlock with biometrics'),
                ),
              if (_biometricOffered) const SizedBox(height: 16),
              TextField(
                controller: _password,
                obscureText: true,
                autofillHints: const [AutofillHints.password],
                decoration: const InputDecoration(labelText: 'Password'),
                onSubmitted: (_) => _unlockWithPassword(),
              ),
              const SizedBox(height: 16),
              FilledButton(
                onPressed: _busy ? null : _unlockWithPassword,
                child: _busy
                    ? const SizedBox(
                        height: 20,
                        width: 20,
                        child: CircularProgressIndicator(strokeWidth: 2),
                      )
                    : const Text('Unlock with password'),
              ),
              if (_message != null) ...[
                const SizedBox(height: 12),
                Text(_message!, textAlign: TextAlign.center),
              ],
              const SizedBox(height: 24),
              TextButton(
                onPressed: () => widget.auth.logout(),
                child: const Text('Sign out instead'),
              ),
            ],
          ),
        ),
      ),
    );
  }
}
