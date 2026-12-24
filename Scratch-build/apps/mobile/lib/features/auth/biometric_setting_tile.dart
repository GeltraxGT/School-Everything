import 'package:flutter/material.dart';

import '../../core/auth/biometric_unlock.dart';
import '../../core/storage/secure_credential_store.dart';
import '../../core/ui/caps_list.dart';
import '../../core/ui/sky.dart';
import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';

/// Biometric unlock opt-in/out (addendum §3), drawn as a settings
/// row: label and caption on the left, a switch on the right, at
/// the profile's 56pt row height. Opt-in is explicit and never
/// forced: the user enables it after a password login, and
/// disabling it only clears the flag. The refresh credential stays
/// in secure storage either way and remains usable with the
/// password flow.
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
    final colors = schoolColorsOf(context);
    final loading = _available == null || _enabled == null;
    final available = _available ?? false;

    final String caption;
    if (loading) {
      caption = '';
    } else if (!available) {
      caption = 'Not available on this device. Password sign-in still works.';
    } else {
      caption =
          'Re-enter with fingerprint or face instead of your password. '
          'Your biometric data never leaves this device.';
    }

    final Widget trailing = loading
        ? SizedBox(
            width: SchoolSpacing.lg,
            height: SchoolSpacing.lg,
            child: CircularProgressIndicator(
              strokeWidth: 2,
              color: colors.textTextSecondary,
            ),
          )
        : available
        ? Switch.adaptive(value: _enabled!, onChanged: _busy ? null : _toggle)
        : const SizedBox.shrink();

    return MergeSemantics(
      child: Container(
        constraints: const BoxConstraints(minHeight: kCapsRowHeight),
        decoration: BoxDecoration(
          color: colors.surfaceSurface,
          borderRadius: BorderRadius.circular(SchoolRadius.card),
          border: skyEdge(context),
        ),
        padding: const EdgeInsets.all(SchoolSpacing.lg),
        child: Row(
          children: [
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                mainAxisSize: MainAxisSize.min,
                children: [
                  Text(
                    'Biometric unlock',
                    style: SchoolType.body.copyWith(
                      color: colors.textTextPrimary,
                      fontWeight: FontWeight.w500,
                    ),
                  ),
                  if (caption.isNotEmpty) ...[
                    SizedBox(height: SchoolSpacing.xs),
                    Text(
                      caption,
                      style: SchoolType.caption.copyWith(
                        color: colors.textTextSecondary,
                      ),
                    ),
                  ],
                ],
              ),
            ),
            SizedBox(width: SchoolSpacing.md),
            trailing,
          ],
        ),
      ),
    );
  }
}
