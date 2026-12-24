import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:school_platform/core/models/finance_models.dart';
import 'package:school_platform/features/academics/fees_page.dart';
import 'package:school_platform/features/finance/fee_reminder.dart';
import 'package:school_platform/theme/theme_mode.dart';

import 'app_router_test.dart' show currentLocation;
import 'bento_live_test.dart'
    show bentoInvoiceJson, bentoStudentJson, routerWithBento;
import 'chat_repository_test.dart' show pageOf;
import 'test_client.dart';

/// Two children: the second is the one with late fees, unless [due] says
/// otherwise.
Future<GoRouter> _open(
  WidgetTester t, {
  String role = 'parent',
  String due = '2026-06-15',
}) async {
  t.view.physicalSize = const Size(402, 874);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  final router = await routerWithBento(
    ThemeModeController(),
    role: role,
    overrides: {
      '/api/v1/students': (_) => jsonResponse(
        pageOf([
          bentoStudentJson(),
          {...bentoStudentJson(), 'id': 'child-2', 'first_name': 'Asha'},
        ]),
        200,
      ),
      '/api/v1/finance/invoices': (_) => jsonResponse(
        pageOf([
          bentoInvoiceJson(),
          {...bentoInvoiceJson(), 'student_id': 'child-2', 'due_date': due},
        ]),
        200,
      ),
    },
  );
  await t.pumpWidget(MaterialApp.router(routerConfig: router));
  await t.pumpAndSettle();
  return router;
}

Future<void> _leaveAndReturn(WidgetTester t) async {
  for (final s in [
    AppLifecycleState.inactive,
    AppLifecycleState.hidden,
    AppLifecycleState.paused,
    AppLifecycleState.hidden,
    AppLifecycleState.inactive,
    AppLifecycleState.resumed,
  ]) {
    t.binding.handleAppLifecycleStateChanged(s);
  }
  await t.pumpAndSettle();
}

void main() {
  final reminder = find.byType(FeeReminderPage);

  testWidgets('names only the child who is late, and closes to Home', (
    t,
  ) async {
    final router = await _open(t);
    expect(reminder, findsOneWidget);
    expect(find.bySemanticsLabel(RegExp('^Asha .*₹6,000')), findsOneWidget);
    expect(find.bySemanticsLabel(RegExp('^Riya .*₹6,000')), findsNothing);
    await t.tap(find.text('Close'));
    await t.pumpAndSettle();
    expect(reminder, findsNothing);
    expect(currentLocation(router).split('?').first, '/home');
    // Back from a glance at another app: not again.
    await _leaveAndReturn(t);
    expect(reminder, findsNothing);
  });

  testWidgets('a child opens that child\'s fees', (t) async {
    final router = await _open(t);
    await t.tap(find.bySemanticsLabel(RegExp('^Asha .*₹6,000')));
    await t.pumpAndSettle();
    expect(reminder, findsNothing);
    expect(find.byType(FeesPage), findsOneWidget);
    expect(currentLocation(router), '/fees?child=child-2');
  });

  testWidgets('silent when nothing is late, and for a student', (t) async {
    await _open(t, due: '2099-01-10');
    expect(reminder, findsNothing);
    await _open(t, role: 'student');
    expect(reminder, findsNothing);
  });

  testWidgets('five children, long names, large text, small phone', (t) async {
    t.view.physicalSize = const Size(375, 667);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    await t.pumpWidget(
      MaterialApp(
        home: MediaQuery(
          data: const MediaQueryData(
            size: Size(375, 667),
            textScaler: TextScaler.linear(2),
          ),
          child: FeeReminderPage(
            late: [
              for (var i = 0; i < 5; i++)
                (
                  childId: '$i',
                  name: 'Venkatanarasimharajuvaripeta Subramaniam Iyer',
                  balance: OutstandingBalance(
                    studentId: '$i',
                    currency: 'INR',
                    totalOutstanding: const Money(1250000, 'INR'),
                    overdue: const Money(1250000, 'INR'),
                    invoiceCount: 1,
                    oldestDueDate: '2026-11-10',
                  ),
                ),
            ],
          ),
        ),
      ),
    );
    expect(t.takeException(), isNull);
    expect(find.text('₹62,500'), findsOneWidget);
    expect(find.text('Close').hitTestable(), findsOneWidget);
  });
}
