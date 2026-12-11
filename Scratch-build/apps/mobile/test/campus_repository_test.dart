import 'package:flutter_test/flutter_test.dart';
import 'package:school_platform/core/errors/api_error.dart';
import 'package:school_platform/core/network/api_client.dart';
import 'package:school_platform/features/campus/campus_repository.dart';

import 'test_client.dart';

ApiClient apiWithFake(FakeHttpClient fake) {
  final api = ApiClient(
    baseUrl: Uri.parse('http://localhost:8080'),
    httpClient: fake,
    maxAttempts: 1,
  );
  api.csrfToken = 'csrf-1';
  return api;
}

Map<String, dynamic> pageOf(List<Map<String, dynamic>> items) {
  return {
    'data': items,
    'pagination': {
      'page': 1,
      'page_size': 50,
      'total_items': items.length,
      'total_pages': 1,
    },
  };
}

const _now = '2026-12-06T10:00:00Z';

Map<String, dynamic> applicationJson({
  String id = 'app-1',
  String status = 'submitted',
}) {
  return {
    'id': id,
    'student_id': 'student-1',
    'academic_year_id': 'year-1',
    'status': status,
    'preferred_room_type': 'double',
    'created_at': _now,
    'updated_at': _now,
  };
}

Map<String, dynamic> allocationJson({String status = 'active'}) {
  return {
    'id': 'alloc-1',
    'student_id': 'student-1',
    'academic_year_id': 'year-1',
    'bed_id': 'bed-1',
    'building_id': 'bldg-1',
    'room_id': 'room-1',
    'status': status,
    'created_at': _now,
    'updated_at': _now,
  };
}

Map<String, dynamic> outPassJson({String status = 'requested'}) {
  return {
    'id': 'pass-1',
    'student_id': 'student-1',
    'allocation_id': 'alloc-1',
    'leave_at': '2026-12-07T09:00:00Z',
    'expected_return_at': '2026-12-07T17:00:00Z',
    'reason': 'Family visit',
    'status': status,
    'created_at': _now,
    'updated_at': _now,
  };
}

Map<String, dynamic> visitorJson({String status = 'registered'}) {
  return {
    'id': 'vis-1',
    'student_id': 'student-1',
    'visitor_name': 'Asha Singh',
    'purpose': 'Parent visit',
    'visit_date': '2026-12-07',
    'status': status,
    'created_at': _now,
  };
}

Map<String, dynamic> menuJson({
  String meal = 'lunch',
  String date = '2026-12-06',
}) {
  return {
    'id': 'menu-1',
    'building_id': 'bldg-1',
    'meal': meal,
    'menu_date': date,
    'items': ['Rice', 'Dal', 'Salad'],
    'published': true,
    'created_at': _now,
    'updated_at': _now,
  };
}

Map<String, dynamic> catalogueJson({
  String id = 'item-1',
  String title = 'Physics Fundamentals',
  String author = 'R. Rao',
  int available = 2,
}) {
  return {
    'id': id,
    'title': title,
    'author': author,
    'category': 'textbook',
    'status': 'active',
    'available_copies': available,
    'total_copies': 3,
    'created_at': _now,
    'updated_at': _now,
  };
}

Map<String, dynamic> loanJson({
  String id = 'loan-1',
  String status = 'active',
  String dueAt = '2026-12-20T00:00:00Z',
}) {
  return {
    'id': id,
    'student_id': 'student-1',
    'copy_id': 'copy-1',
    'issued_at': '2026-12-01T00:00:00Z',
    'due_at': dueAt,
    'status': status,
    'renewed_count': 0,
    'created_at': _now,
    'updated_at': _now,
  };
}

Map<String, dynamic> fineJson({String status = 'unpaid'}) {
  return {
    'id': 'fine-1',
    'student_id': 'student-1',
    'amount': 150.0,
    'currency': 'INR',
    'reason': 'overdue',
    'status': status,
    'finance_category': 'library_fine',
    'created_at': _now,
    'updated_at': _now,
  };
}

void main() {
  group('CampusRepository hostel', () {
    test('fetchApplications parses the list and pages', () async {
      final fake = FakeHttpClient([
        jsonResponse(pageOf([applicationJson()]), 200),
      ]);
      final repo = CampusRepository(apiClient: apiWithFake(fake));
      final items = await repo.fetchApplications();
      expect(items, hasLength(1));
      expect(items.first.status, 'submitted');
      expect(items.first.isDecidable, isTrue);
      expect(items.first.preferredRoomType, 'double');
      expect(fake.requests.first.url.path, '/api/v1/hostel/applications');
      expect(fake.requests.first.url.queryParameters['page'], '1');
    });

    test('createApplication posts ids and an idempotency key', () async {
      final fake = FakeHttpClient([jsonResponse(applicationJson(), 201)]);
      final repo = CampusRepository(apiClient: apiWithFake(fake));
      final created = await repo.createApplication(
        studentId: 'student-1',
        academicYearId: 'year-1',
        preferredRoomType: 'double',
      );
      expect(created.id, 'app-1');
      final request = fake.requests.first;
      expect(request.url.path, '/api/v1/hostel/applications');
      expect(request.headers['Idempotency-Key'], isNotEmpty);
      expect(
        fake.requestBodies.first,
        contains('"preferred_room_type":"double"'),
      );
    });

    test('withdrawApplication posts to the withdraw action', () async {
      final fake = FakeHttpClient([
        jsonResponse(applicationJson(status: 'withdrawn'), 200),
      ]);
      final repo = CampusRepository(apiClient: apiWithFake(fake));
      final withdrawn = await repo.withdrawApplication('app-1');
      expect(withdrawn.status, 'withdrawn');
      expect(withdrawn.isWithdrawable, isFalse);
      expect(
        fake.requests.first.url.path,
        '/api/v1/hostel/applications/app-1/withdraw',
      );
    });

    test('fetchAllocations and room beds describe occupancy', () async {
      final fake = FakeHttpClient([
        jsonResponse(pageOf([allocationJson()]), 200),
        jsonResponse({
          'id': 'room-1',
          'floor_id': 'floor-1',
          'room_number': '204',
          'room_type': 'double',
          'capacity': 2,
          'status': 'occupied',
          'created_at': _now,
          'updated_at': _now,
        }, 200),
        jsonResponse(
          pageOf([
            {
              'id': 'bed-1',
              'room_id': 'room-1',
              'bed_number': 'A',
              'status': 'occupied',
              'created_at': _now,
              'updated_at': _now,
            },
            {
              'id': 'bed-2',
              'room_id': 'room-1',
              'bed_number': 'B',
              'status': 'available',
              'created_at': _now,
              'updated_at': _now,
            },
          ]),
          200,
        ),
      ]);
      final repo = CampusRepository(apiClient: apiWithFake(fake));
      final allocations = await repo.fetchAllocations();
      expect(allocations.first.isActive, isTrue);
      final room = await repo.fetchRoom('room-1');
      expect(room.roomNumber, '204');
      final beds = await repo.fetchRoomBeds('room-1');
      expect(beds.where((b) => b.isOccupied), hasLength(1));
      expect(beds.last.status, 'available');
    });

    test(
      'out-pass create, approve, and return hit the contract paths',
      () async {
        final fake = FakeHttpClient([
          jsonResponse(outPassJson(), 201),
          jsonResponse(outPassJson(status: 'approved'), 200),
          jsonResponse(outPassJson(status: 'returned'), 200),
        ]);
        final repo = CampusRepository(apiClient: apiWithFake(fake));
        final created = await repo.createOutPass(
          studentId: 'student-1',
          allocationId: 'alloc-1',
          leaveAt: DateTime.utc(2026, 12, 7, 9),
          expectedReturnAt: DateTime.utc(2026, 12, 7, 17),
          reason: 'Family visit',
        );
        expect(created.isDecidable, isTrue);
        final approved = await repo.decideOutPass(
          outPassId: 'pass-1',
          approve: true,
        );
        expect(approved.isReturnable, isTrue);
        final returned = await repo.confirmOutPassReturn('pass-1');
        expect(returned.status, 'returned');
        expect(
          fake.requests[1].url.path,
          '/api/v1/hostel/out-passes/pass-1/approve',
        );
        expect(
          fake.requests[2].url.path,
          '/api/v1/hostel/out-passes/pass-1/return',
        );
      },
    );

    test('visitor register, check-in, and check-out', () async {
      final fake = FakeHttpClient([
        jsonResponse(visitorJson(), 201),
        jsonResponse(visitorJson(status: 'checked_in'), 200),
        jsonResponse(visitorJson(status: 'checked_out'), 200),
      ]);
      final repo = CampusRepository(apiClient: apiWithFake(fake));
      final registered = await repo.registerVisitor(
        studentId: 'student-1',
        visitorName: 'Asha Singh',
        purpose: 'Parent visit',
        visitDate: '2026-12-07',
      );
      expect(registered.isCheckInable, isTrue);
      final inVisit = await repo.checkInVisitor('vis-1');
      expect(inVisit.isCheckOutable, isTrue);
      final outVisit = await repo.checkOutVisitor('vis-1');
      expect(outVisit.status, 'checked_out');
      expect(fake.requestBodies.first, contains('"visit_date":"2026-12-07"'));
    });

    test('mess menus and meal attendance marking', () async {
      final fake = FakeHttpClient([
        jsonResponse(pageOf([menuJson()]), 200),
        jsonResponse({
          'id': 'att-1',
          'student_id': 'student-1',
          'menu_id': 'menu-1',
          'meal': 'lunch',
          'attended': true,
          'created_at': _now,
          'updated_at': _now,
        }, 201),
      ]);
      final repo = CampusRepository(apiClient: apiWithFake(fake));
      final menus = await repo.fetchMessMenus();
      expect(menus.first.items, ['Rice', 'Dal', 'Salad']);
      final marked = await repo.markMealAttendance(
        studentId: 'student-1',
        menuId: 'menu-1',
        meal: 'lunch',
        attended: true,
      );
      expect(marked.attended, isTrue);
      expect(fake.requestBodies.last, contains('"attended":true'));
    });

    test('a 403 is rethrown with the server reason, not swallowed', () async {
      final fake = FakeHttpClient([
        jsonResponse(
          errorBody(
            'identity.forbidden',
            'Permission hostel.application.read is required.',
          ),
          403,
        ),
      ]);
      final repo = CampusRepository(apiClient: apiWithFake(fake));
      expect(
        repo.fetchApplications,
        throwsA(
          isA<ApiError>().having(
            (e) => e.message,
            'message',
            contains('access'),
          ),
        ),
      );
    });
  });

  group('CampusRepository library', () {
    test('catalogue search is client-side over title, author, ISBN', () async {
      final fake = FakeHttpClient([
        jsonResponse(
          pageOf([
            catalogueJson(),
            catalogueJson(
              id: 'item-2',
              title: 'Chemistry Basics',
              author: 'M. Iyer',
            ),
          ]),
          200,
        ),
      ]);
      final repo = CampusRepository(apiClient: apiWithFake(fake));
      final items = await repo.fetchCatalogue();
      expect(items.where((i) => i.matchesQuery('rao')), hasLength(1));
      expect(items.where((i) => i.matchesQuery('CHEMISTRY')), hasLength(1));
      expect(items.where((i) => i.matchesQuery('no such book')), isEmpty);
      expect(items.first.isAvailable, isTrue);
    });

    test('loans: overdue flag, return, and renew', () async {
      final fake = FakeHttpClient([
        jsonResponse(
          pageOf([
            loanJson(),
            loanJson(id: 'loan-2', dueAt: '2020-01-01T00:00:00Z'),
          ]),
          200,
        ),
        jsonResponse(loanJson(status: 'returned'), 200),
        jsonResponse(loanJson(status: 'renewed'), 200),
      ]);
      final repo = CampusRepository(apiClient: apiWithFake(fake));
      final loans = await repo.fetchLoans();
      expect(loans.first.isOverdue, isFalse);
      expect(loans.last.isOverdue, isTrue);
      final returned = await repo.returnLoan('loan-1');
      expect(returned.status, 'returned');
      final renewed = await repo.renewLoan(
        loanId: 'loan-1',
        dueAt: DateTime.utc(2027, 1, 3),
      );
      expect(renewed.status, 'renewed');
      expect(
        fake.requestBodies.last,
        contains('"due_at":"2027-01-03T00:00:00.000Z"'),
      );
    });

    test('reservations and fines', () async {
      final fake = FakeHttpClient([
        jsonResponse({
          'id': 'res-1',
          'student_id': 'student-1',
          'catalogue_item_id': 'item-1',
          'queue_position': 1,
          'status': 'active',
          'created_at': _now,
        }, 201),
        jsonResponse(pageOf([fineJson()]), 200),
      ]);
      final repo = CampusRepository(apiClient: apiWithFake(fake));
      final reservation = await repo.createReservation(
        studentId: 'student-1',
        catalogueItemId: 'item-1',
      );
      expect(reservation.isActive, isTrue);
      expect(reservation.queuePosition, 1);
      final fines = await repo.fetchFines();
      expect(fines.first.isUnpaid, isTrue);
      expect(fines.first.amount, 150.0);
      expect(fines.first.currency, 'INR');
    });
  });

  group('CampusRepository transport and facilities', () {
    test('routes, stops, assignments, pickup and drop', () async {
      final fake = FakeHttpClient([
        jsonResponse(
          pageOf([
            {
              'id': 'route-1',
              'name': 'North Route',
              'code': 'N1',
              'start_point': 'Campus Gate',
              'end_point': 'City Centre',
              'status': 'active',
              'created_at': _now,
              'updated_at': _now,
            },
          ]),
          200,
        ),
        jsonResponse(
          pageOf([
            {
              'id': 'stop-1',
              'route_id': 'route-1',
              'name': 'Main Gate',
              'sequence': 1,
              'pickup_time': '07:30',
              'created_at': _now,
              'updated_at': _now,
            },
          ]),
          200,
        ),
        jsonResponse({
          'id': 'assign-1',
          'student_id': 'student-1',
          'academic_year_id': 'year-1',
          'route_id': 'route-1',
          'stop_id': 'stop-1',
          'pickup_status': 'pending',
          'drop_status': 'pending',
          'status': 'active',
          'created_at': _now,
          'updated_at': _now,
        }, 201),
        jsonResponse({
          'id': 'assign-1',
          'student_id': 'student-1',
          'academic_year_id': 'year-1',
          'route_id': 'route-1',
          'stop_id': 'stop-1',
          'pickup_status': 'picked_up',
          'drop_status': 'pending',
          'status': 'active',
          'created_at': _now,
          'updated_at': _now,
        }, 200),
      ]);
      final repo = CampusRepository(apiClient: apiWithFake(fake));
      final routes = await repo.fetchRoutes();
      expect(routes.first.displayName, 'North Route (N1)');
      final stops = await repo.fetchRouteStops('route-1');
      expect(stops.first.pickupTime, '07:30');
      final created = await repo.createAssignment(
        studentId: 'student-1',
        academicYearId: 'year-1',
        routeId: 'route-1',
        stopId: 'stop-1',
      );
      expect(created.pickupPending, isTrue);
      final picked = await repo.recordPickup(
        assignmentId: 'assign-1',
        status: 'picked_up',
      );
      expect(picked.pickupStatus, 'picked_up');
      expect(fake.requestBodies.last, contains('"status":"picked_up"'));
    });

    test(
      'facilities: booking create and approve, maintenance create',
      () async {
        final fake = FakeHttpClient([
          jsonResponse(
            pageOf([
              {
                'id': 'fac-1',
                'name': 'Science Block',
                'facility_type': 'academic',
                'status': 'active',
                'created_at': _now,
                'updated_at': _now,
              },
            ]),
            200,
          ),
          jsonResponse({
            'id': 'book-1',
            'facility_id': 'fac-1',
            'booked_by_user_id': 'user-1',
            'starts_at': '2026-12-08T10:00:00Z',
            'ends_at': '2026-12-08T12:00:00Z',
            'purpose': 'Physics lab',
            'status': 'requested',
            'created_at': _now,
            'updated_at': _now,
          }, 201),
          jsonResponse({
            'id': 'book-1',
            'facility_id': 'fac-1',
            'booked_by_user_id': 'user-1',
            'starts_at': '2026-12-08T10:00:00Z',
            'ends_at': '2026-12-08T12:00:00Z',
            'purpose': 'Physics lab',
            'status': 'approved',
            'created_at': _now,
            'updated_at': _now,
          }, 200),
          jsonResponse({
            'id': 'maint-1',
            'facility_id': 'fac-1',
            'title': 'Leaking tap',
            'description': 'Tap leaks in lab 2.',
            'priority': 'high',
            'status': 'open',
            'reported_by_user_id': 'user-1',
            'created_at': _now,
            'updated_at': _now,
          }, 201),
        ]);
        final repo = CampusRepository(apiClient: apiWithFake(fake));
        final facilities = await repo.fetchFacilities();
        expect(facilities.first.name, 'Science Block');
        final booking = await repo.createBooking(
          facilityId: 'fac-1',
          startsAt: DateTime.utc(2026, 12, 8, 10),
          endsAt: DateTime.utc(2026, 12, 8, 12),
          purpose: 'Physics lab',
        );
        expect(booking.isDecidable, isTrue);
        final approved = await repo.approveBooking(bookingId: 'book-1');
        expect(approved.status, 'approved');
        final request = await repo.createMaintenance(
          facilityId: 'fac-1',
          title: 'Leaking tap',
          description: 'Tap leaks in lab 2.',
          priority: 'high',
        );
        expect(request.isOpen, isTrue);
        expect(
          fake.requests[2].url.path,
          '/api/v1/facilities/bookings/book-1/approve',
        );
      },
    );
  });
}
