import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:school_platform/core/network/api_client.dart';
import 'package:school_platform/features/staff/approvals_page.dart';
import 'package:school_platform/theme/app_theme.dart';
import 'package:school_platform/theme/theme_mode.dart';

void main() {
  testWidgets('approving sends once, folds the card, keeps the page', (
    tester,
  ) async {
    var posts = 0;
    final client = MockClient((req) async {
      final correction = {
        'id': 'c1',
        'session_id': 'x1',
        'student_id': 's1',
        'requested_status': 'late',
        'reason': 'Bus was late',
        'status': posts == 0 ? 'requested' : 'approved',
      };
      Object body = {'data': <Object>[]};
      if (req.method == 'POST') {
        posts++;
        body = correction;
      } else if (req.url.path.endsWith('/corrections') && posts == 0) {
        body = {
          'data': [correction],
        };
      }
      return http.Response(
        jsonEncode(body),
        200,
        headers: {'content-type': 'application/json'},
      );
    });
    await tester.pumpWidget(
      MaterialApp(
        theme: schoolThemeDataFor(SchoolThemeMode.lavender),
        home: Scaffold(
          body: ApprovalsPage(
            apiClient: ApiClient(
              baseUrl: Uri.parse('http://test'),
              httpClient: client,
            ),
          ),
        ),
      ),
    );
    await tester.pumpAndSettle();
    final approve = find.widgetWithText(FilledButton, 'Approve');

    await tester.tap(approve);
    await tester.tap(approve);
    await tester.pump();
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 200));
    // Folding, with the rest of the page still in place.
    final fold = tester.widget<AnimatedAlign>(
      find.ancestor(of: approve, matching: find.byType(AnimatedAlign)).first,
    );
    expect(fold.heightFactor, 0);
    expect(find.text('Attendance corrections'), findsOneWidget);

    await tester.pumpAndSettle();
    expect(posts, 1);
    expect(approve, findsNothing);
    expect(find.text('No corrections awaiting a decision.'), findsOneWidget);
  });
}
