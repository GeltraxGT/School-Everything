import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:school_platform/features/campus/campus_page.dart';
import 'package:school_platform/features/campus/facilities_page.dart';
import 'package:school_platform/features/campus/hostel_page.dart';
import 'package:school_platform/features/campus/library_page.dart';
import 'package:school_platform/features/campus/transport_page.dart';

import 'academic_repository_test.dart' show studentJson;
import 'campus_repository_test.dart'
    show
        apiWithFake,
        applicationJson,
        allocationJson,
        catalogueJson,
        fineJson,
        loanJson,
        outPassJson,
        pageOf;
import 'test_client.dart';

Widget wrap(Widget child) {
  return MaterialApp(home: Scaffold(body: child));
}

/// Hostel load, in the order the page issues requests: students,
/// applications, allocations, out-passes, visitors, menus,
/// meal-attendance, academic years, buildings, then room and beds
/// when an active allocation exists.
List<http.Response> hostelLoad({
  List<Map<String, dynamic>> applications = const [],
  List<Map<String, dynamic>> allocations = const [],
  List<Map<String, dynamic>> outPasses = const [],
  List<Map<String, dynamic>> visitors = const [],
  List<Map<String, dynamic>> menus = const [],
  List<Map<String, dynamic>> years = const [],
  List<Map<String, dynamic>> buildings = const [],
  bool withRoom = false,
}) {
  final responses = [
    jsonResponse(pageOf([studentJson(id: 'student-1')]), 200),
    jsonResponse(pageOf(applications), 200),
    jsonResponse(pageOf(allocations), 200),
    jsonResponse(pageOf(outPasses), 200),
    jsonResponse(pageOf(visitors), 200),
    jsonResponse(pageOf(menus), 200),
    jsonResponse(pageOf([]), 200),
    jsonResponse(pageOf(years), 200),
    jsonResponse(pageOf(buildings), 200),
  ];
  if (withRoom) {
    responses.add(
      jsonResponse({
        'id': 'room-1',
        'floor_id': 'floor-1',
        'room_number': '204',
        'room_type': 'double',
        'capacity': 2,
        'status': 'occupied',
        'created_at': '2026-12-06T10:00:00Z',
        'updated_at': '2026-12-06T10:00:00Z',
      }, 200),
    );
    responses.add(
      jsonResponse(
        pageOf([
          {
            'id': 'bed-1',
            'room_id': 'room-1',
            'bed_number': 'A',
            'status': 'occupied',
            'created_at': '2026-12-06T10:00:00Z',
            'updated_at': '2026-12-06T10:00:00Z',
          },
          {
            'id': 'bed-2',
            'room_id': 'room-1',
            'bed_number': 'B',
            'status': 'available',
            'created_at': '2026-12-06T10:00:00Z',
            'updated_at': '2026-12-06T10:00:00Z',
          },
        ]),
        200,
      ),
    );
  }
  return responses;
}

/// Library load, in request order: students, catalogue, loans,
/// overdue, reservations, fines.
List<http.Response> libraryLoad({
  List<Map<String, dynamic>> catalogue = const [],
  List<Map<String, dynamic>> loans = const [],
  List<Map<String, dynamic>> overdue = const [],
  List<Map<String, dynamic>> reservations = const [],
  List<Map<String, dynamic>> fines = const [],
}) {
  return [
    jsonResponse(pageOf([studentJson(id: 'student-1')]), 200),
    jsonResponse(pageOf(catalogue), 200),
    jsonResponse(pageOf(loans), 200),
    jsonResponse(pageOf(overdue), 200),
    jsonResponse(pageOf(reservations), 200),
    jsonResponse(pageOf(fines), 200),
  ];
}

void main() {
  group('HostelPage widget', () {
    testWidgets('empty applications state names the empty state', (
      tester,
    ) async {
      final fake = FakeHttpClient(hostelLoad());
      await tester.pumpWidget(wrap(HostelPage(apiClient: apiWithFake(fake))));
      await tester.pumpAndSettle();
      expect(find.text('No hostel applications'), findsOneWidget);
      expect(find.text('Apply for a hostel'), findsOneWidget);
    });

    testWidgets('403 on applications renders the reason, not an empty list', (
      tester,
    ) async {
      final fake = FakeHttpClient([
        jsonResponse(pageOf([studentJson(id: 'student-1')]), 200),
        jsonResponse(
          errorBody(
            'identity.forbidden',
            'Permission hostel.application.read is required.',
          ),
          403,
        ),
        jsonResponse(pageOf([]), 200),
        jsonResponse(pageOf([]), 200),
        jsonResponse(pageOf([]), 200),
        jsonResponse(pageOf([]), 200),
        jsonResponse(pageOf([]), 200),
        jsonResponse(pageOf([]), 200),
        jsonResponse(pageOf([]), 200),
      ]);
      await tester.pumpWidget(wrap(HostelPage(apiClient: apiWithFake(fake))));
      await tester.pumpAndSettle();
      expect(find.text('Not allowed: applications'), findsOneWidget);
      expect(find.textContaining("access to this yet"), findsOneWidget);
      expect(find.text('No hostel applications'), findsNothing);
    });

    testWidgets('withdraw posts and the card shows the new status', (
      tester,
    ) async {
      final fake = FakeHttpClient([
        ...hostelLoad(applications: [applicationJson()]),
        jsonResponse(applicationJson(status: 'withdrawn'), 200),
        ...hostelLoad(
          applications: [applicationJson(status: 'withdrawn')],
        ).sublist(1),
      ]);
      await tester.pumpWidget(wrap(HostelPage(apiClient: apiWithFake(fake))));
      await tester.pumpAndSettle();
      expect(find.text('Submitted'), findsOneWidget);
      await tester.tap(find.text('Withdraw application'));
      await tester.pumpAndSettle();
      expect(find.text('Withdrawn'), findsOneWidget);
      expect(
        fake.requests.any(
          (r) => r.url.path == '/api/v1/hostel/applications/app-1/withdraw',
        ),
        isTrue,
      );
    });

    testWidgets('room tab shows room number and bed occupancy', (tester) async {
      final fake = FakeHttpClient(
        hostelLoad(allocations: [allocationJson()], withRoom: true),
      );
      await tester.pumpWidget(wrap(HostelPage(apiClient: apiWithFake(fake))));
      await tester.pumpAndSettle();
      await tester.tap(find.text('My room'));
      await tester.pumpAndSettle();
      expect(find.text('Room 204'), findsOneWidget);
      expect(find.text('Bed A'), findsOneWidget);
      expect(find.text('1 of 2'), findsOneWidget);
    });

    testWidgets('out-pass tab shows the request and its status', (
      tester,
    ) async {
      final fake = FakeHttpClient(
        hostelLoad(
          outPasses: [outPassJson()],
          allocations: [allocationJson()],
          withRoom: true,
        ),
      );
      await tester.pumpWidget(wrap(HostelPage(apiClient: apiWithFake(fake))));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Out-passes'));
      await tester.pumpAndSettle();
      expect(find.text('Family visit'), findsOneWidget);
      expect(find.text('Requested'), findsOneWidget);
    });
  });

  group('LibraryPage widget', () {
    testWidgets('catalogue search filters client-side', (tester) async {
      final fake = FakeHttpClient(
        libraryLoad(
          catalogue: [
            catalogueJson(),
            catalogueJson(
              id: 'item-2',
              title: 'Chemistry Basics',
              author: 'M. Iyer',
            ),
          ],
        ),
      );
      await tester.pumpWidget(wrap(LibraryPage(apiClient: apiWithFake(fake))));
      await tester.pumpAndSettle();
      expect(find.text('Physics Fundamentals'), findsOneWidget);
      await tester.enterText(find.byType(TextField), 'rao');
      await tester.pump();
      expect(find.text('Physics Fundamentals'), findsOneWidget);
      expect(find.text('Chemistry Basics'), findsNothing);
    });

    testWidgets('fines tab points payment at the Fees tab', (tester) async {
      final fake = FakeHttpClient(libraryLoad(fines: [fineJson()]));
      await tester.pumpWidget(wrap(LibraryPage(apiClient: apiWithFake(fake))));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Fines'));
      await tester.pumpAndSettle();
      expect(find.textContaining('paid from the Fees tab'), findsOneWidget);
      expect(find.text('INR 150.00'), findsOneWidget);
      expect(find.text('Unpaid'), findsOneWidget);
    });

    testWidgets('return posts and the loan shows returned', (tester) async {
      final fake = FakeHttpClient([
        ...libraryLoad(loans: [loanJson()]),
        jsonResponse(loanJson(status: 'returned'), 200),
        ...libraryLoad(loans: [loanJson(status: 'returned')]).sublist(1),
      ]);
      await tester.pumpWidget(wrap(LibraryPage(apiClient: apiWithFake(fake))));
      await tester.pumpAndSettle();
      await tester.tap(find.text('My loans'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Return book'));
      await tester.pumpAndSettle();
      expect(find.text('Returned'), findsOneWidget);
      expect(
        fake.requests.any(
          (r) => r.url.path == '/api/v1/library/loans/loan-1/return',
        ),
        isTrue,
      );
    });
  });

  group('TransportPage widget', () {
    testWidgets('403 renders the permission reason', (tester) async {
      final fake = FakeHttpClient([
        jsonResponse(pageOf([studentJson(id: 'student-1')]), 200),
        jsonResponse(
          errorBody(
            'identity.forbidden',
            'Permission transport.assignment.read is required.',
          ),
          403,
        ),
        jsonResponse(pageOf([]), 200),
        jsonResponse(pageOf([]), 200),
      ]);
      await tester.pumpWidget(
        wrap(TransportPage(apiClient: apiWithFake(fake))),
      );
      await tester.pumpAndSettle();
      expect(find.textContaining("access to this yet"), findsOneWidget);
    });
  });

  group('FacilitiesPage widget', () {
    testWidgets('empty bookings state names the empty state', (tester) async {
      final fake = FakeHttpClient([
        jsonResponse(pageOf([]), 200),
        jsonResponse(pageOf([]), 200),
        jsonResponse(pageOf([]), 200),
      ]);
      await tester.pumpWidget(
        wrap(FacilitiesPage(apiClient: apiWithFake(fake))),
      );
      await tester.pumpAndSettle();
      expect(find.text('No bookings'), findsOneWidget);
      expect(find.text('Book a room or lab'), findsOneWidget);
    });
  });

  group('CampusPage widget', () {
    testWidgets('hub lists four areas and opens the hostel page', (
      tester,
    ) async {
      final fake = FakeHttpClient(hostelLoad());
      await tester.pumpWidget(wrap(CampusPage(apiClient: apiWithFake(fake))));
      expect(find.text('Hostel'), findsOneWidget);
      expect(find.text('Library'), findsOneWidget);
      expect(find.text('Transport'), findsOneWidget);
      expect(find.text('Facilities'), findsOneWidget);
      await tester.tap(find.text('Hostel'));
      await tester.pumpAndSettle();
      expect(find.text('No hostel applications'), findsOneWidget);
    });
  });
}
