import 'package:flutter/services.dart';
import 'package:local_auth/local_auth.dart';

/// Device-local biometric / device-owner re-entry (addendum §3,
/// ADR-008).
///
/// The operating system performs the match. The app receives a
/// boolean, never a biometric sample, template, or secret. A
/// successful local check unlocks access to the refresh credential
/// in secure storage; the app then refreshes the server session.
/// A biometric success alone never proves the server session is
/// valid: the refresh still has to pass server-side.
///
/// Consent is explicit: biometric unlock is off until the user opts
/// in, and opting out deletes nothing except the flag. The refresh
/// credential stays usable with the password flow either way.
///
/// Failure modes, handled by callers:
/// - unavailable on the device: fall back to password.
/// - locked out after too many failures: fall back to password.
/// - enrollment changed or passcode changed: treat as unavailable
///   until the user re-enables it. The stored credential is not
///   trusted on an enrollment change the OS reports.
abstract class BiometricUnlock {
  Future<bool> get isAvailable;
  Future<bool> get isEnrolled;
  Future<bool> authenticate({required String reason});
}

/// Production implementation over `local_auth`.
class LocalAuthBiometricUnlock implements BiometricUnlock {
  LocalAuthBiometricUnlock({LocalAuthentication? auth}) : _auth = auth ?? LocalAuthentication();

  final LocalAuthentication _auth;

  @override
  Future<bool> get isAvailable async {
    try {
      return await _auth.canCheckBiometrics || await _auth.isDeviceSupported();
    } on PlatformException {
      return false;
    }
  }

  @override
  Future<bool> get isEnrolled async {
    try {
      final available = await _auth.getAvailableBiometrics();
      return available.isNotEmpty;
    } on PlatformException {
      return false;
    }
  }

  @override
  Future<bool> authenticate({required String reason}) async {
    try {
      return await _auth.authenticate(
        localizedReason: reason,
        biometricOnly: false,
        persistAcrossBackgrounding: true,
      );
    } on PlatformException {
      return false;
    } on Exception {
      return false;
    }
  }
}

/// Fake for tests and previews. The test sets [nextResult] and the
/// fake reports it, so unlock flows are testable without hardware.
class FakeBiometricUnlock implements BiometricUnlock {
  FakeBiometricUnlock({this.available = true, this.enrolled = true, this.nextResult = true});

  bool available;
  bool enrolled;
  bool nextResult;
  int authenticateCalls = 0;

  @override
  Future<bool> get isAvailable async => available;

  @override
  Future<bool> get isEnrolled async => enrolled;

  @override
  Future<bool> authenticate({required String reason}) async {
    authenticateCalls++;
    return nextResult;
  }
}

/// Result of a step-up authentication attempt.
enum StepUpResult { approved, denied, unavailable }

/// Step-up authentication for high-risk actions (addendum §3 item 8,
/// ADR-008): changing payout/bank details, exporting sensitive
/// records, changing security settings, privileged administration.
///
/// The rule is fresh authentication, not a remembered session. The
/// caller wraps the risky action in [requireStepUp] and only runs
/// it when the result is [StepUpResult.approved]. Biometric is
/// tried first when the user enabled it; the password fallback runs
/// when biometrics are unavailable, locked out, or fail. The
/// password itself is verified by [verifyPassword], which the app
/// supplies: re-authentication against the server login endpoint,
/// never a local password comparison.
class StepUpAuth {
  StepUpAuth({
    required BiometricUnlock biometric,
    required Future<bool> Function(String password) verifyPassword,
  })  : _biometric = biometric,
        _verifyPassword = verifyPassword;

  final BiometricUnlock _biometric;
  final Future<bool> Function(String password) _verifyPassword;

  Future<StepUpResult> requireStepUp({
    required bool biometricEnabled,
    required String reason,
    String? password,
  }) async {
    if (biometricEnabled) {
      final available = await _biometric.isAvailable;
      final enrolled = available && await _biometric.isEnrolled;
      if (enrolled) {
        final ok = await _biometric.authenticate(reason: reason);
        if (ok) return StepUpResult.approved;
        if (password == null) return StepUpResult.denied;
      }
    }
    if (password == null) return StepUpResult.unavailable;
    final ok = await _verifyPassword(password);
    return ok ? StepUpResult.approved : StepUpResult.denied;
  }
}
