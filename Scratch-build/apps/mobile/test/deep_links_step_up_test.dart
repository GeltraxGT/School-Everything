import 'package:flutter_test/flutter_test.dart';
import 'package:school_platform/core/auth/biometric_unlock.dart';
import 'package:school_platform/core/notifications/deep_links.dart';

void main() {
  group('DeepLink.parse', () {
    test('parses a conversation link with its id', () {
      final link = DeepLink.parse('schoolapp://chat/conv-123');
      expect(link.kind, DeepLinkKind.conversation);
      expect(link.id, 'conv-123');
    });

    test('parses list links without an id', () {
      expect(DeepLink.parse('schoolapp://chat').kind, DeepLinkKind.chat);
      expect(
        DeepLink.parse('schoolapp://notifications').kind,
        DeepLinkKind.notifications,
      );
      expect(
        DeepLink.parse('schoolapp://timetable').kind,
        DeepLinkKind.timetable,
      );
      expect(
        DeepLink.parse('schoolapp://attendance').kind,
        DeepLinkKind.attendance,
      );
      expect(DeepLink.parse('schoolapp://results').kind, DeepLinkKind.results);
      expect(DeepLink.parse('schoolapp://fees').kind, DeepLinkKind.fees);
      expect(DeepLink.parse('schoolapp://profile').kind, DeepLinkKind.profile);
    });

    test('parses a notification detail link', () {
      final link = DeepLink.parse('schoolapp://notifications/n-9');
      expect(link.kind, DeepLinkKind.notificationDetail);
      expect(link.id, 'n-9');
    });

    test('parses an invoice link in either noun form, either scheme', () {
      for (final raw in [
        'schoolapp://finance/invoices/INV-2026-0114',
        'schoolapp://fees/invoices/INV-2026-0114',
        'https://app.example/finance/invoices/INV-2026-0114',
        'https://app.example/fees/invoices/INV-2026-0114',
      ]) {
        final link = DeepLink.parse(raw);
        expect(link.kind, DeepLinkKind.invoiceDetail, reason: raw);
        expect(link.id, 'INV-2026-0114', reason: raw);
      }
    });

    test('an invoice link without an id stays on the fees tab', () {
      expect(
        DeepLink.parse('schoolapp://fees/invoices').kind,
        DeepLinkKind.fees,
      );
      expect(DeepLink.parse('schoolapp://finance').isUnknown, isTrue);
    });

    test('accepts https app links and trailing slashes', () {
      final link = DeepLink.parse('https://app.example.school/chat/conv-1/');
      expect(link.kind, DeepLinkKind.conversation);
      expect(link.id, 'conv-1');
    });

    test('unknown paths resolve to unknown, never crash', () {
      expect(DeepLink.parse('schoolapp://settings/secret').isUnknown, isTrue);
      expect(DeepLink.parse('not a url at all').isUnknown, isTrue);
      expect(DeepLink.parse('').kind, DeepLinkKind.home);
    });

    test('reads the deep link from an FCM data payload', () {
      final link = DeepLink.fromMessageData({
        'deep_link': 'schoolapp://chat/c-2',
      });
      expect(link?.kind, DeepLinkKind.conversation);
      expect(DeepLink.fromMessageData({'title': 'No link here'}), isNull);
      expect(DeepLink.fromMessageData({'deep_link': ''}), isNull);
    });
  });

  group('StepUpAuth', () {
    test('biometric approval passes without a password', () async {
      final stepUp = StepUpAuth(
        biometric: FakeBiometricUnlock(nextResult: true),
        verifyPassword: (_) async => false,
      );
      final result = await stepUp.requireStepUp(
        biometricEnabled: true,
        reason: 'Export records',
      );
      expect(result, StepUpResult.approved);
    });

    test('biometric denial falls back to the password', () async {
      final biometric = FakeBiometricUnlock(nextResult: false);
      final stepUp = StepUpAuth(
        biometric: biometric,
        verifyPassword: (password) async => password == 'correct',
      );
      final denied = await stepUp.requireStepUp(
        biometricEnabled: true,
        reason: 'Export records',
        password: 'wrong',
      );
      expect(denied, StepUpResult.denied);
      expect(biometric.authenticateCalls, 1);

      final approved = await stepUp.requireStepUp(
        biometricEnabled: true,
        reason: 'Export records',
        password: 'correct',
      );
      expect(approved, StepUpResult.approved);
    });

    test('unavailable biometrics need the password', () async {
      final stepUp = StepUpAuth(
        biometric: FakeBiometricUnlock(available: false, enrolled: false),
        verifyPassword: (_) async => true,
      );
      expect(
        await stepUp.requireStepUp(
          biometricEnabled: true,
          reason: 'Change bank details',
        ),
        StepUpResult.unavailable,
      );
      expect(
        await stepUp.requireStepUp(
          biometricEnabled: false,
          reason: 'Change bank details',
          password: 'anything',
        ),
        StepUpResult.approved,
      );
    });
  });
}
