import 'package:flutter/material.dart';

import '../../core/auth/biometric_unlock.dart';
import '../../core/storage/secure_credential_store.dart';

/// Biometric unlock opt-in/out (addendum §3). Lives on the profile /
/// security settings screen. Opt-in is explicit and never forced:
/// the user enables it after a password login, and disabling it
/// only clears the flag. The refresh credential stays in secure
/// storage either way and remains usable with the password flow.
class BiometricSettingTile extends StatefulWidget {
  const BiometricSettingTile({
    super.key,
    required this.biometric,
    required this.store,
  });

  final BiometricUnlock biometric;
  final SecureCredentialStore store;

  @override
  State<BiometricSettingTile> createState() => _BiometricSettingTileState();
}

class _BiometricSettingTileState extends State<BiometricSettingTile> {
  bool? _available;
  bool? _enabled;
  bool _busy = false;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    final available = await widget.biometric.isAvailable;
    final enrolled = available && await widget.biometric.isEnrolled;
    final enabled = await widget.store.readBiometricEnabled();
    if (!mounted) return;
    setState(() {
      _available = available && enrolled;
      _enabled = enabled && available && enrolled;
    });
  }

  Future<void> _toggle(bool value) async {
    if (value) {
      setState(() => _busy = true);
      final ok = await widget.biometric.authenticate(
        reason: 'Confirm it is you to enable biometric unlock.',
      );
      if (!mounted) return;
      setState(() => _busy = false);
      if (!ok) {
        ScaffoldMessenger.of(context).showSnackBar(
          const SnackBar(
            content: Text('Biometric check did not succeed. Not enabled.'),
          ),
        );
        return;
      }
    }
    await widget.store.writeBiometricEnabled(value);
    if (!mounted) return;
    setState(() => _enabled = value);
  }

  @override
  Widget build(BuildContext context) {
    if (_available == null || _enabled == null) {
      return const ListTile(
        title: Text('Biometric unlock'),
        trailing: SizedBox(
          width: 20,
          height: 20,
          child: CircularProgressIndicator(strokeWidth: 2),
        ),
      );
    }
    if (!_available!) {
      return const ListTile(
        title: Text('Biometric unlock'),
        subtitle: Text(
          'Not available on this device. Password sign-in still works.',
        ),
      );
    }
    return SwitchListTile(
      title: const Text('Biometric unlock'),
      subtitle: const Text(
        'Re-enter with fingerprint or face instead of your password. '
        'Your biometric data never leaves this device.',
      ),
      value: _enabled!,
      onChanged: _busy ? null : _toggle,
    );
  }
}
