import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:school_platform/core/auth/auth_repository.dart';
import 'package:school_platform/core/errors/api_error.dart';
import 'package:school_platform/core/network/api_client.dart';
import 'package:school_platform/core/storage/secure_credential_store.dart';
import 'package:school_platform/features/campus/campus_repository.dart';
import 'package:school_platform/features/finance/finance_repository.dart';

/// Live check for the Phase 4 campus surface against a locally
/// built Go server. Skipped unless the environment asks for it, so
/// the normal `flutter test` run stays hermetic:
///
/// ```sh
/// LIVE_CHECK=1 LIVE_BASE_URL=http://localhost:18095 \
///   LIVE_EMAIL=<redacted> LIVE_PASSWORD=<redacted> \
///   flutter test test/live_campus_check_test.dart
/// ```
///
/// The live-check user is provisioned outside the app (test
/// database only) and is NOT guaranteed to hold the Phase 4
/// permissions. A list call therefore has two truthful outcomes:
/// a 200 list when the user holds the read permission, or a 403
/// carrying the server's reason when it does not. Either outcome
/// passes: the check proves the app is wired to the real contract
/// and renders what the server says. What must never happen is a
/// crash, a 500, or a fabricated list. No write is attempted here:
/// writes are covered by the fake-client repository tests, and a
/// live write would mutate the shared test database.
void main() {
  final enabled = Platform.environment['LIVE_CHECK'] == '1';
  final baseUrl = Platform.environment['LIVE_BASE_URL'] ?? '';
  final email = Platform.environment['LIVE_EMAIL'] ?? '';
  final password = Platform.environment['LIVE_PASSWORD'] ?? '';

  test('live campus: unauthenticated lists answer 401', () async {
    if (!enabled) {
      markTestSkipped('LIVE_CHECK is not 1; live check skipped.');
      return;
    }
    expect(baseUrl, isNotEmpty, reason: 'LIVE_BASE_URL is required.');
    final api = ApiClient(baseUrl: Uri.parse(baseUrl));
    final repo = CampusRepository(apiClient: api);
    final finance = FinanceRepository(apiClient: api);
    final calls = <String, Future<List<dynamic>> Function()>{
      'hostel applications': () => repo.fetchApplications(),
      'hostel allocations': () => repo.fetchAllocations(),
      'hostel mess menus': () => repo.fetchMessMenus(),
      'library catalogue': () => repo.fetchCatalogue(),
      'library loans': () => repo.fetchLoans(),
      'library fines': () => repo.fetchFines(),
      'transport assignments': () => repo.fetchAssignments(),
      'transport routes': () => repo.fetchRoutes(),
      'facility bookings': () => repo.fetchBookings(),
      'facility maintenance': () => repo.fetchMaintenance(),
      'finance invoices': () => finance.fetchInvoices(),
      'finance receipts': () => finance.fetchReceipts(),
      'finance fee heads': () => finance.fetchFeeHeads(),
    };
    for (final entry in calls.entries) {
      try {
        await entry.value();
        fail('${entry.key} must not answer without a session.');
      } on ApiError catch (e) {
        expect(
          e.statusCode,
          401,
          reason: '${entry.key} must answer 401 unauthenticated.',
        );
      }
    }
  });

  test('live campus: authenticated lists answer 200 or a 403 reason', () async {
    if (!enabled) {
      markTestSkipped('LIVE_CHECK is not 1; live check skipped.');
      return;
    }
    expect(baseUrl, isNotEmpty, reason: 'LIVE_BASE_URL is required.');
    expect(email, isNotEmpty, reason: 'LIVE_EMAIL is required.');
    expect(password, isNotEmpty, reason: 'LIVE_PASSWORD is required.');

    final api = ApiClient(baseUrl: Uri.parse(baseUrl));
    final auth = AuthRepository(
      apiClient: api,
      credentialStore: InMemoryCredentialStore(),
    );
    await auth.login(identifier: email, password: password);
    final repo = CampusRepository(apiClient: api);

    // Each entry records its outcome. 200 means the live user
    // holds the read permission; 403 means the server said no and
    // gave its reason. Both are real answers from the live server.
    final outcomes = <String, String>{};
    Future<void> probe(
      String name,
      Future<List<dynamic>> Function() call,
    ) async {
      try {
        final items = await call();
        outcomes[name] = '200 with ${items.length} item(s)';
      } on ApiError catch (e) {
        expect(
          e.statusCode,
          403,
          reason: '$name must answer 200 or 403, got ${e.statusCode}.',
        );
        expect(e.message, isNotEmpty);
        outcomes[name] = '403 ${e.message}';
      }
    }

    await probe('hostel applications', () => repo.fetchApplications());
    await probe('hostel allocations', () => repo.fetchAllocations());
    await probe('hostel out-passes', () => repo.fetchOutPasses());
    await probe('hostel visitors', () => repo.fetchVisitors());
    await probe('hostel mess menus', () => repo.fetchMessMenus());
    await probe('library catalogue', () => repo.fetchCatalogue());
    await probe('library loans', () => repo.fetchLoans());
    await probe('library overdue', () => repo.fetchOverdue());
    await probe('library reservations', () => repo.fetchReservations());
    await probe('library fines', () => repo.fetchFines());
    await probe('transport routes', () => repo.fetchRoutes());
    await probe('transport assignments', () => repo.fetchAssignments());
    await probe('facility list', () => repo.fetchFacilities());
    await probe('facility bookings', () => repo.fetchBookings());
    await probe('facility maintenance', () => repo.fetchMaintenance());

    final finance = FinanceRepository(apiClient: api);
    await probe('finance invoices', () => finance.fetchInvoices());
    await probe('finance receipts', () => finance.fetchReceipts());
    await probe('finance fee heads', () => finance.fetchFeeHeads());
    await probe('finance fee plans', () => finance.fetchFeePlans());
    await probe('finance payments', () => finance.fetchPayments());

    // The report is the evidence: the test log names every
    // endpoint and the live answer it gave.
    for (final entry in outcomes.entries) {
      // ignore: avoid_print
      print('LIVE ${entry.key}: ${entry.value}');
    }
    expect(outcomes, hasLength(20));

    // Finance is wired in Phase 5 (openapi v0.5.0-phase5): the
    // invoices endpoint is a real operation, so an authenticated
    // call answers 200 or a 403 reason, never 501. No write is
    // attempted here: writes are covered by the fake-client
    // repository tests, and a live write would mutate the shared
    // test database.
    try {
      final invoices = await finance.fetchInvoices();
      // ignore: avoid_print
      print('LIVE finance invoices: 200 with ${invoices.length} item(s)');
    } on ApiError catch (e) {
      expect(
        e.statusCode,
        403,
        reason: 'Finance invoices must answer 200 or 403, got ${e.statusCode}.',
      );
      expect(e.message, isNotEmpty);
      // ignore: avoid_print
      print('LIVE finance invoices: 403 ${e.message}');
    }

    await auth.logout();
  }, timeout: const Timeout(Duration(minutes: 2)));
}
