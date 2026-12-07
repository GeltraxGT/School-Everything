import 'package:uuid/uuid.dart';

import '../../core/models/campus_models.dart';
import '../../core/network/api_client.dart';

/// Hostel, library, transport, and facilities flows, backed by the
/// Phase 4 endpoints (openapi v0.4.0-phase4).
///
/// The app never invents an id: list endpoints are the source of
/// ids (students from `GET /api/v1/students`, academic years from
/// `GET /api/v1/institution/academic-years`, buildings, menus,
/// routes, stops, facilities), and the server scopes every read to
/// the session tenant (ADR-011).
///
/// Permission reality, surfaced honestly by the pages: several
/// reads and writes are permission-gated server-side (for example
/// `hostel.application.read`, `library.circulation.read`,
/// `transport.assignment.read`). A 403 from any call here is a
/// permission-denied state in the UI, never an empty list and never
/// fabricated data. The repository rethrows [ApiError] unchanged so
/// pages can render the server's reason.
///
/// Fees and fines: library fines are listed and shown, and a fine
/// charged onto an invoice appears as an invoice line with
/// `source_type` library_fine (openapi v0.5.0-phase5). Payment
/// itself lives in the finance flows: record a payment against
/// the invoice from the Fees tab.
class CampusRepository {
  CampusRepository({required ApiClient apiClient}) : _api = apiClient;

  final ApiClient _api;

  List<T> _list<T>(
    Object? body,
    T Function(Map<String, dynamic> json) parse,
  ) {
    if (body is! Map<String, dynamic>) return const [];
    final data = body['data'];
    if (data is! List) return const [];
    return data
        .whereType<Map<String, dynamic>>()
        .map(parse)
        .toList(growable: false);
  }

  T _single<T>(Object? body, T Function(Map<String, dynamic> json) parse) {
    if (body is! Map<String, dynamic>) {
      throw const FormatException('Unexpected response body');
    }
    return parse(body);
  }

  // ---- shared id sources ----

  Future<List<AcademicYear>> fetchAcademicYears() async {
    final response = await _api.get(
      '/api/v1/institution/academic-years',
      query: {'page': '1', 'page_size': '100'},
    );
    return _list(response.body, AcademicYear.fromJson);
  }

  // ---- hostel ----

  Future<List<HostelApplication>> fetchApplications({String? status}) async {
    final response = await _api.get(
      '/api/v1/hostel/applications',
      query: {
        'status': ?status,
        'page': '1',
        'page_size': '50',
      },
    );
    return _list(response.body, HostelApplication.fromJson);
  }

  Future<HostelApplication> createApplication({
    required String studentId,
    required String academicYearId,
    String? buildingId,
    String? preferredRoomType,
  }) async {
    final response = await _api.post(
      '/api/v1/hostel/applications',
      jsonBody: {
        'student_id': studentId,
        'academic_year_id': academicYearId,
        'building_id': ?buildingId,
        'preferred_room_type': ?preferredRoomType,
      },
      idempotencyKey: const Uuid().v4(),
    );
    return _single(response.body, HostelApplication.fromJson);
  }

  Future<HostelApplication> withdrawApplication(String applicationId) async {
    final response = await _api.post(
      '/api/v1/hostel/applications/$applicationId/withdraw',
    );
    return _single(response.body, HostelApplication.fromJson);
  }

  /// Warden decision. Approval does not allocate a bed; allocation
  /// is a separate step. The server enforces who may decide.
  Future<HostelApplication> decideApplication({
    required String applicationId,
    required bool approve,
    String? decisionNote,
  }) async {
    final response = await _api.post(
      '/api/v1/hostel/applications/$applicationId/${approve ? 'approve' : 'reject'}',
      jsonBody: {'decision_note': ?decisionNote},
    );
    return _single(response.body, HostelApplication.fromJson);
  }

  Future<List<HostelAllocation>> fetchAllocations() async {
    final response = await _api.get(
      '/api/v1/hostel/allocations',
      query: {'page': '1', 'page_size': '50'},
    );
    return _list(response.body, HostelAllocation.fromJson);
  }

  Future<List<HostelBuilding>> fetchBuildings() async {
    final response = await _api.get(
      '/api/v1/hostel/buildings',
      query: {'page': '1', 'page_size': '100'},
    );
    return _list(response.body, HostelBuilding.fromJson);
  }

  Future<HostelRoom> fetchRoom(String roomId) async {
    final response = await _api.get('/api/v1/hostel/rooms/$roomId');
    return _single(response.body, HostelRoom.fromJson);
  }

  Future<List<HostelBed>> fetchRoomBeds(String roomId) async {
    final response = await _api.get(
      '/api/v1/hostel/rooms/$roomId/beds',
      query: {'page': '1', 'page_size': '50'},
    );
    return _list(response.body, HostelBed.fromJson);
  }

  Future<List<HostelOutPass>> fetchOutPasses() async {
    final response = await _api.get(
      '/api/v1/hostel/out-passes',
      query: {'page': '1', 'page_size': '50'},
    );
    return _list(response.body, HostelOutPass.fromJson);
  }

  /// Hostel incidents. Restricted records are readable only by
  /// wardens and administrators; the server enforces it and a
  /// 403 renders as a permission state, never an empty list.
  Future<List<HostelIncident>> fetchIncidents() async {
    final response = await _api.get(
      '/api/v1/hostel/incidents',
      query: {'page': '1', 'page_size': '50'},
    );
    return _list(response.body, HostelIncident.fromJson);
  }

  Future<List<HostelRollCall>> fetchRollCalls() async {
    final response = await _api.get(
      '/api/v1/hostel/roll-calls',
      query: {'page': '1', 'page_size': '50'},
    );
    return _list(response.body, HostelRollCall.fromJson);
  }

  Future<HostelOutPass> createOutPass({
    required String studentId,
    required String allocationId,
    required DateTime leaveAt,
    required DateTime expectedReturnAt,
    required String reason,
  }) async {
    final response = await _api.post(
      '/api/v1/hostel/out-passes',
      jsonBody: {
        'student_id': studentId,
        'allocation_id': allocationId,
        'leave_at': leaveAt.toUtc().toIso8601String(),
        'expected_return_at': expectedReturnAt.toUtc().toIso8601String(),
        'reason': reason,
      },
      idempotencyKey: const Uuid().v4(),
    );
    return _single(response.body, HostelOutPass.fromJson);
  }

  /// Warden decision on an out-pass. `guardianApproved` records a
  /// guardian approval where the tenant requires it.
  Future<HostelOutPass> decideOutPass({
    required String outPassId,
    required bool approve,
    bool? guardianApproved,
    String? decisionNote,
  }) async {
    final response = await _api.post(
      '/api/v1/hostel/out-passes/$outPassId/${approve ? 'approve' : 'reject'}',
      jsonBody: {
        'guardian_approved': ?guardianApproved,
        'decision_note': ?decisionNote,
      },
    );
    return _single(response.body, HostelOutPass.fromJson);
  }

  /// Confirms the resident is back. Only a pass that has been
  /// approved (and left) can be returned; the server enforces it.
  Future<HostelOutPass> confirmOutPassReturn(String outPassId) async {
    final response = await _api.post(
      '/api/v1/hostel/out-passes/$outPassId/return',
    );
    return _single(response.body, HostelOutPass.fromJson);
  }

  Future<List<HostelVisitor>> fetchVisitors() async {
    final response = await _api.get(
      '/api/v1/hostel/visitors',
      query: {'page': '1', 'page_size': '50'},
    );
    return _list(response.body, HostelVisitor.fromJson);
  }

  Future<HostelVisitor> registerVisitor({
    required String studentId,
    required String visitorName,
    required String purpose,
    required String visitDate,
    String? relation,
    String? visitorPhone,
  }) async {
    final response = await _api.post(
      '/api/v1/hostel/visitors',
      jsonBody: {
        'student_id': studentId,
        'visitor_name': visitorName,
        'purpose': purpose,
        'visit_date': visitDate,
        'relation': ?relation,
        'visitor_phone': ?visitorPhone,
      },
      idempotencyKey: const Uuid().v4(),
    );
    return _single(response.body, HostelVisitor.fromJson);
  }

  Future<HostelVisitor> checkInVisitor(String visitorId) async {
    final response = await _api.post(
      '/api/v1/hostel/visitors/$visitorId/check-in',
    );
    return _single(response.body, HostelVisitor.fromJson);
  }

  Future<HostelVisitor> checkOutVisitor(String visitorId) async {
    final response = await _api.post(
      '/api/v1/hostel/visitors/$visitorId/check-out',
    );
    return _single(response.body, HostelVisitor.fromJson);
  }

  Future<List<HostelMessMenu>> fetchMessMenus() async {
    final response = await _api.get(
      '/api/v1/hostel/mess/menus',
      query: {'page': '1', 'page_size': '50'},
    );
    return _list(response.body, HostelMessMenu.fromJson);
  }

  Future<List<HostelMealAttendance>> fetchMealAttendance() async {
    final response = await _api.get(
      '/api/v1/hostel/mess/meal-attendance',
      query: {'page': '1', 'page_size': '50'},
    );
    return _list(response.body, HostelMealAttendance.fromJson);
  }

  Future<HostelMealAttendance> markMealAttendance({
    required String studentId,
    required String menuId,
    required String meal,
    required bool attended,
  }) async {
    final response = await _api.post(
      '/api/v1/hostel/mess/meal-attendance',
      jsonBody: {
        'student_id': studentId,
        'menu_id': menuId,
        'meal': meal,
        'attended': attended,
      },
      idempotencyKey: const Uuid().v4(),
    );
    return _single(response.body, HostelMealAttendance.fromJson);
  }

  // ---- library ----

  /// The contract has no server-side catalogue search query, so
  /// callers filter the returned page client-side (see
  /// [LibraryCatalogueItem.matchesQuery]).
  Future<List<LibraryCatalogueItem>> fetchCatalogue() async {
    final response = await _api.get(
      '/api/v1/library/catalogue',
      query: {'page': '1', 'page_size': '100'},
    );
    return _list(response.body, LibraryCatalogueItem.fromJson);
  }

  Future<List<LibraryCopy>> fetchCopies({String? catalogueItemId}) async {
    final response = await _api.get(
      '/api/v1/library/copies',
      query: {
        'catalogue_item_id': ?catalogueItemId,
        'page': '1',
        'page_size': '50',
      },
    );
    return _list(response.body, LibraryCopy.fromJson);
  }

  Future<List<LibraryLoan>> fetchLoans() async {
    final response = await _api.get(
      '/api/v1/library/loans',
      query: {'page': '1', 'page_size': '50'},
    );
    return _list(response.body, LibraryLoan.fromJson);
  }

  Future<List<LibraryLoan>> fetchOverdue({String? asOf}) async {
    final response = await _api.get(
      '/api/v1/library/overdue',
      query: {
        'as_of': ?asOf,
        'page': '1',
        'page_size': '50',
      },
    );
    return _list(response.body, LibraryLoan.fromJson);
  }

  /// Issues a copy to a student. Circulation staff only; the
  /// server enforces it.
  Future<LibraryLoan> issueLoan({
    required String studentId,
    required String copyId,
    required DateTime dueAt,
  }) async {
    final response = await _api.post(
      '/api/v1/library/loans',
      jsonBody: {
        'student_id': studentId,
        'copy_id': copyId,
        'due_at': dueAt.toUtc().toIso8601String(),
      },
      idempotencyKey: const Uuid().v4(),
    );
    return _single(response.body, LibraryLoan.fromJson);
  }

  Future<LibraryLoan> returnLoan(String loanId) async {
    final response = await _api.post(
      '/api/v1/library/loans/$loanId/return',
    );
    return _single(response.body, LibraryLoan.fromJson);
  }

  Future<LibraryLoan> renewLoan({
    required String loanId,
    required DateTime dueAt,
  }) async {
    final response = await _api.post(
      '/api/v1/library/loans/$loanId/renew',
      jsonBody: {'due_at': dueAt.toUtc().toIso8601String()},
    );
    return _single(response.body, LibraryLoan.fromJson);
  }

  Future<List<LibraryReservation>> fetchReservations() async {
    final response = await _api.get(
      '/api/v1/library/reservations',
      query: {'page': '1', 'page_size': '50'},
    );
    return _list(response.body, LibraryReservation.fromJson);
  }

  Future<LibraryReservation> createReservation({
    required String studentId,
    required String catalogueItemId,
  }) async {
    final response = await _api.post(
      '/api/v1/library/reservations',
      jsonBody: {
        'student_id': studentId,
        'catalogue_item_id': catalogueItemId,
      },
      idempotencyKey: const Uuid().v4(),
    );
    return _single(response.body, LibraryReservation.fromJson);
  }

  Future<LibraryReservation> cancelReservation(String reservationId) async {
    final response = await _api.post(
      '/api/v1/library/reservations/$reservationId/cancel',
    );
    return _single(response.body, LibraryReservation.fromJson);
  }

/// Fines are read-only in the library page: the amount is shown,
/// and payment is recorded against the linked invoice from the
/// Fees tab (openapi v0.5.0-phase5). No pay call exists here.
  Future<List<LibraryFine>> fetchFines() async {
    final response = await _api.get(
      '/api/v1/library/fines',
      query: {'page': '1', 'page_size': '50'},
    );
    return _list(response.body, LibraryFine.fromJson);
  }

  // ---- transport ----

  Future<List<TransportRoute>> fetchRoutes() async {
    final response = await _api.get(
      '/api/v1/transport/routes',
      query: {'page': '1', 'page_size': '100'},
    );
    return _list(response.body, TransportRoute.fromJson);
  }

  Future<TransportRoute> fetchRoute(String routeId) async {
    final response = await _api.get('/api/v1/transport/routes/$routeId');
    return _single(response.body, TransportRoute.fromJson);
  }

  Future<List<TransportStop>> fetchRouteStops(String routeId) async {
    final response = await _api.get(
      '/api/v1/transport/routes/$routeId/stops',
      query: {'page': '1', 'page_size': '100'},
    );
    return _list(response.body, TransportStop.fromJson);
  }

  Future<List<TransportAssignment>> fetchAssignments() async {
    final response = await _api.get(
      '/api/v1/transport/assignments',
      query: {'page': '1', 'page_size': '50'},
    );
    return _list(response.body, TransportAssignment.fromJson);
  }

  Future<TransportAssignment> createAssignment({
    required String studentId,
    required String academicYearId,
    required String routeId,
    required String stopId,
  }) async {
    final response = await _api.post(
      '/api/v1/transport/assignments',
      jsonBody: {
        'student_id': studentId,
        'academic_year_id': academicYearId,
        'route_id': routeId,
        'stop_id': stopId,
      },
      idempotencyKey: const Uuid().v4(),
    );
    return _single(response.body, TransportAssignment.fromJson);
  }

  Future<TransportAssignment> cancelAssignment(String assignmentId) async {
    final response = await _api.post(
      '/api/v1/transport/assignments/$assignmentId/cancel',
    );
    return _single(response.body, TransportAssignment.fromJson);
  }

  /// Records a pickup outcome. Trip staff only; the server
  /// enforces it.
  Future<TransportAssignment> recordPickup({
    required String assignmentId,
    required String status,
    DateTime? recordedAt,
  }) async {
    final response = await _api.post(
      '/api/v1/transport/assignments/$assignmentId/pickup',
      jsonBody: {
        'status': status,
        if (recordedAt != null)
          'recorded_at': recordedAt.toUtc().toIso8601String(),
      },
    );
    return _single(response.body, TransportAssignment.fromJson);
  }

  /// Records a drop outcome. Trip staff only; the server enforces it.
  Future<TransportAssignment> recordDrop({
    required String assignmentId,
    required String status,
    DateTime? recordedAt,
  }) async {
    final response = await _api.post(
      '/api/v1/transport/assignments/$assignmentId/drop',
      jsonBody: {
        'status': status,
        if (recordedAt != null)
          'recorded_at': recordedAt.toUtc().toIso8601String(),
      },
    );
    return _single(response.body, TransportAssignment.fromJson);
  }

  // ---- facilities ----

  Future<List<Facility>> fetchFacilities() async {
    final response = await _api.get(
      '/api/v1/facilities',
      query: {'page': '1', 'page_size': '100'},
    );
    return _list(response.body, Facility.fromJson);
  }

  Future<List<FacilityRoom>> fetchFacilityRooms(String facilityId) async {
    final response = await _api.get(
      '/api/v1/facilities/rooms',
      query: {
        'facility_id': facilityId,
        'page': '1',
        'page_size': '50',
      },
    );
    return _list(response.body, FacilityRoom.fromJson);
  }

  Future<List<FacilityBooking>> fetchBookings() async {
    final response = await _api.get(
      '/api/v1/facilities/bookings',
      query: {'page': '1', 'page_size': '50'},
    );
    return _list(response.body, FacilityBooking.fromJson);
  }

  Future<FacilityBooking> createBooking({
    required String facilityId,
    required DateTime startsAt,
    required DateTime endsAt,
    required String purpose,
    String? roomId,
  }) async {
    final response = await _api.post(
      '/api/v1/facilities/bookings',
      jsonBody: {
        'facility_id': facilityId,
        'starts_at': startsAt.toUtc().toIso8601String(),
        'ends_at': endsAt.toUtc().toIso8601String(),
        'purpose': purpose,
        'room_id': ?roomId,
      },
      idempotencyKey: const Uuid().v4(),
    );
    return _single(response.body, FacilityBooking.fromJson);
  }

  Future<FacilityBooking> cancelBooking(String bookingId) async {
    final response = await _api.post(
      '/api/v1/facilities/bookings/$bookingId/cancel',
    );
    return _single(response.body, FacilityBooking.fromJson);
  }

  /// Approves a booking. The contract has no reject endpoint for
  /// bookings: a booking that cannot be approved is cancelled
  /// instead (see [cancelBooking]). Staff only; the server
  /// enforces it.
  Future<FacilityBooking> approveBooking({
    required String bookingId,
    String? decisionNote,
  }) async {
    final response = await _api.post(
      '/api/v1/facilities/bookings/$bookingId/approve',
      jsonBody: {'decision_note': ?decisionNote},
    );
    return _single(response.body, FacilityBooking.fromJson);
  }

  Future<List<FacilityMaintenanceRequest>> fetchMaintenance() async {
    final response = await _api.get(
      '/api/v1/facilities/maintenance',
      query: {'page': '1', 'page_size': '50'},
    );
    return _list(response.body, FacilityMaintenanceRequest.fromJson);
  }

  Future<FacilityMaintenanceRequest> createMaintenance({
    required String facilityId,
    required String title,
    required String description,
    required String priority,
    String? roomId,
  }) async {
    final response = await _api.post(
      '/api/v1/facilities/maintenance',
      jsonBody: {
        'facility_id': facilityId,
        'title': title,
        'description': description,
        'priority': priority,
        'room_id': ?roomId,
      },
      idempotencyKey: const Uuid().v4(),
    );
    return _single(response.body, FacilityMaintenanceRequest.fromJson);
  }

  Future<FacilityMaintenanceRequest> resolveMaintenance(
    String maintenanceId,
  ) async {
    final response = await _api.post(
      '/api/v1/facilities/maintenance/$maintenanceId/resolve',
    );
    return _single(response.body, FacilityMaintenanceRequest.fromJson);
  }
}
