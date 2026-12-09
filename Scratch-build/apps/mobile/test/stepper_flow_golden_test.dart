import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:school_platform/core/network/api_client.dart';
import 'package:school_platform/core/ui/illustrations.dart';
import 'package:school_platform/features/flows/admission_page.dart';
import 'package:school_platform/theme/app_theme.dart';
import 'package:school_platform/theme/theme_mode.dart';

import 'app_router_test.dart' show LenientFakeClient;
import 'finance_repository_test.dart' show pageOf;
import 'test_client.dart';

/// Goldens for one stepper flow (CHANGES.md §7 item 5): the
/// admission flow on its Applying-for step, in lavender and
/// lavenderDark. The step shows the §6.2 onboarding line
/// illustration, the VerticalStepper with the Applicant step
/// complete, the grade radios, and the pinned Back / Continue
/// bar. The date of birth is picked but never rendered on this
/// step, so the golden is deterministic across run dates.

Future<void> _pump(
  WidgetTester tester,
  Widget child,
  SchoolThemeMode mode,
) async {
  tester.view.physicalSize = const Size(780, 1688);
  tester.view.devicePixelRatio = 2.0;
  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);
  await tester.pumpWidget(
    MaterialApp(theme: schoolThemeDataFor(mode), home: child),
  );
  // The stepper illustration decodes asynchronously and
  // pumpAndSettle alone does not wait for it, so precache it
  // or the golden captures a blank box instead of the render.
  await tester.runAsync(() async {
    await precacheImage(
      AssetImage(SchoolIllustrations.onboarding),
      tester.element(find.byType(Scaffold).first),
    );
  });
  await tester.pumpAndSettle();
}

String _modeName(SchoolThemeMode mode) =>
    mode == SchoolThemeMode.lavender ? 'lavender' : 'lavender_dark';

void main() {
  group('stepper flow goldens', () {
    for (final mode in [
      SchoolThemeMode.lavender,
      SchoolThemeMode.lavenderDark,
    ]) {
      final suffix = _modeName(mode);
      testWidgets('admission applying-for step, $suffix', (tester) async {
        final api = ApiClient(
          baseUrl: Uri.parse('http://localhost:8080'),
          httpClient: LenientFakeClient({
            '/api/v1/academics/structures': (_) => jsonResponse(
                  pageOf([
                    {
                      'id': 'struct-g8',
                      'name': 'Grade 8',
                      'kind': 'grade',
                      'code': 'G8',
                      'academic_year_id': 'year-1',
                    },
                  ]),
                  200,
                ),
            '/api/v1/institution/academic-years': (_) => jsonResponse(
                  pageOf([
                    {
                      'id': 'year-1',
                      'name': '2026-27',
                      'starts_on': '2026-04-01',
                      'ends_on': '2027-03-31',
                      'status': 'active',
                    },
                  ]),
                  200,
                ),
            '/api/v1/students': (_) => jsonResponse(
                  pageOf([
                    {
                      'id': 'child-1',
                      'first_name': 'Riya',
                      'last_name': 'Singh',
                      'enrollment_status': 'active',
                      'structure_id': 'struct-g8',
                      'academic_year_id': 'year-1',
                    },
                  ]),
                  200,
                ),
          }),
          maxAttempts: 1,
        );
        api.csrfToken = 'csrf-1';
        await _pump(
          tester,
          Scaffold(body: AdmissionPage(apiClient: api)),
          mode,
        );

        await tester.enterText(find.byType(TextField).at(0), 'Asha');
        await tester.enterText(find.byType(TextField).at(1), 'Smoke');
        await tester.tap(find.text('Pick a date'));
        await tester.pumpAndSettle();
        await tester.tap(find.text('OK'));
        await tester.pumpAndSettle();
        await tester.tap(find.widgetWithText(FilledButton, 'Continue'));
        await tester.pumpAndSettle();

        await expectLater(
          find.byType(AdmissionPage),
          matchesGoldenFile('goldens/admission_applying_for_$suffix.png'),
        );
      });
    }
  });
}
