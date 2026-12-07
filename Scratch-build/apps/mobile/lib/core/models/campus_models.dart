// Typed models for the Phase 4 campus contracts (openapi
// v0.4.0-phase4): hostel, library, transport, facilities.
//
// Parsing happens at the boundary, same as models.dart: JSON is
// validated here, and the rest of the app only ever sees these
// types. Single-object endpoints return the bare object; list
// endpoints return `{data, pagination}` and the repositories unwrap
// the `data` array.
//
// Finance honesty: library fines carry an amount and a status.
// A fine charged onto an invoice appears as an invoice line
// with source_type library_fine (openapi v0.5.0-phase5); the
// payment itself is recorded against the invoice from the Fees
// tab. This file never offers a pay action.

/// A hostel application. Approval does not allocate a bed;
/// allocation is a separate step (contract description).
class HostelApplication {
  const HostelApplication({
    required this.id,
    required this.studentId,
    required this.academicYearId,
    required this.status,
    required this.createdAt,
    required this.updatedAt,
    this.buildingId,
    this.preferredRoomType,
    this.decisionNote,
  });

  factory HostelApplication.fromJson(Map<String, dynamic> json) {
    return HostelApplication(
      id: _string(json, 'id'),
      studentId: _string(json, 'student_id'),
      academicYearId: _string(json, 'academic_year_id'),
      status: _string(json, 'status'),
      createdAt: _dateTime(json, 'created_at'),
      updatedAt: _dateTime(json, 'updated_at'),
      buildingId: _optString(json['building_id']),
      preferredRoomType: _optString(json['preferred_room_type']),
      decisionNote: _optString(json['decision_note']),
    );
  }

  final String id;
  final String studentId;
  final String academicYearId;
  final String status;
  final DateTime createdAt;
  final DateTime updatedAt;
  final String? buildingId;
  final String? preferredRoomType;
  final String? decisionNote;

  bool get isDecidable => status == 'submitted' || status == 'under_review';
  bool get isWithdrawable => status == 'submitted' || status == 'under_review';
}

/// A resident's bed allocation: building, room, and bed ids plus
/// the lifecycle status. Check-in/out times are null until they happen.
class HostelAllocation {
  const HostelAllocation({
    required this.id,
    required this.studentId,
    required this.academicYearId,
    required this.bedId,
    required this.buildingId,
    required this.roomId,
    required this.status,
    required this.createdAt,
    required this.updatedAt,
    this.checkInAt,
    this.checkOutAt,
  });

  factory HostelAllocation.fromJson(Map<String, dynamic> json) {
    return HostelAllocation(
      id: _string(json, 'id'),
      studentId: _string(json, 'student_id'),
      academicYearId: _string(json, 'academic_year_id'),
      bedId: _string(json, 'bed_id'),
      buildingId: _string(json, 'building_id'),
      roomId: _string(json, 'room_id'),
      status: _string(json, 'status'),
      createdAt: _dateTime(json, 'created_at'),
      updatedAt: _dateTime(json, 'updated_at'),
      checkInAt: _optDateTime(json['check_in_at']),
      checkOutAt: _optDateTime(json['check_out_at']),
    );
  }

  final String id;
  final String studentId;
  final String academicYearId;
  final String bedId;
  final String buildingId;
  final String roomId;
  final String status;
  final DateTime createdAt;
  final DateTime updatedAt;
  final DateTime? checkInAt;
  final DateTime? checkOutAt;

  bool get isActive => status == 'active';
}

/// A hostel building (structure read for the application form).
class HostelBuilding {
  const HostelBuilding({
    required this.id,
    required this.name,
    required this.buildingType,
    required this.status,
    required this.createdAt,
    this.campusId,
    this.address,
  });

  factory HostelBuilding.fromJson(Map<String, dynamic> json) {
    return HostelBuilding(
      id: _string(json, 'id'),
      name: json['name'] is String ? json['name'] as String : '',
      buildingType:
          json['building_type'] is String ? json['building_type'] as String : '',
      status: json['status'] is String ? json['status'] as String : '',
      createdAt: _dateTime(json, 'created_at'),
      campusId: _optString(json['campus_id']),
      address: _optString(json['address']),
    );
  }

  final String id;
  final String name;
  final String buildingType;
  final String status;
  final DateTime createdAt;
  final String? campusId;
  final String? address;
}

/// A room inside a hostel floor: number, type, capacity, status.
class HostelRoom {
  const HostelRoom({
    required this.id,
    required this.floorId,
    required this.roomNumber,
    required this.roomType,
    required this.capacity,
    required this.status,
    required this.createdAt,
    required this.updatedAt,
  });

  factory HostelRoom.fromJson(Map<String, dynamic> json) {
    return HostelRoom(
      id: _string(json, 'id'),
      floorId: _string(json, 'floor_id'),
      roomNumber: _string(json, 'room_number'),
      roomType: _string(json, 'room_type'),
      capacity: _int(json, 'capacity', fallback: 0),
      status: _string(json, 'status'),
      createdAt: _dateTime(json, 'created_at'),
      updatedAt: _dateTime(json, 'updated_at'),
    );
  }

  final String id;
  final String floorId;
  final String roomNumber;
  final String roomType;
  final int capacity;
  final String status;
  final DateTime createdAt;
  final DateTime updatedAt;
}

/// A bed inside a hostel room.
class HostelBed {
  const HostelBed({
    required this.id,
    required this.roomId,
    required this.bedNumber,
    required this.status,
    required this.createdAt,
    required this.updatedAt,
  });

  factory HostelBed.fromJson(Map<String, dynamic> json) {
    return HostelBed(
      id: _string(json, 'id'),
      roomId: _string(json, 'room_id'),
      bedNumber: _string(json, 'bed_number'),
      status: _string(json, 'status'),
      createdAt: _dateTime(json, 'created_at'),
      updatedAt: _dateTime(json, 'updated_at'),
    );
  }

  final String id;
  final String roomId;
  final String bedNumber;
  final String status;
  final DateTime createdAt;
  final DateTime updatedAt;

  bool get isOccupied => status == 'occupied';
}

/// An out-pass: leave and expected return times, reason, and the
/// approval lifecycle. `guardianApproved` is recorded where the
/// tenant requires it; null means the server has not recorded one.
class HostelOutPass {
  const HostelOutPass({
    required this.id,
    required this.studentId,
    required this.allocationId,
    required this.leaveAt,
    required this.expectedReturnAt,
    required this.reason,
    required this.status,
    required this.createdAt,
    required this.updatedAt,
    this.actualReturnAt,
    this.approvedByUserId,
    this.guardianApproved,
  });

  factory HostelOutPass.fromJson(Map<String, dynamic> json) {
    return HostelOutPass(
      id: _string(json, 'id'),
      studentId: _string(json, 'student_id'),
      allocationId: _string(json, 'allocation_id'),
      leaveAt: _dateTime(json, 'leave_at'),
      expectedReturnAt: _dateTime(json, 'expected_return_at'),
      reason: _string(json, 'reason'),
      status: _string(json, 'status'),
      createdAt: _dateTime(json, 'created_at'),
      updatedAt: _dateTime(json, 'updated_at'),
      actualReturnAt: _optDateTime(json['actual_return_at']),
      approvedByUserId: _optString(json['approved_by_user_id']),
      guardianApproved: json['guardian_approved'] is bool
          ? json['guardian_approved'] as bool
          : null,
    );
  }

  final String id;
  final String studentId;
  final String allocationId;
  final DateTime leaveAt;
  final DateTime expectedReturnAt;
  final String reason;
  final String status;
  final DateTime createdAt;
  final DateTime updatedAt;
  final DateTime? actualReturnAt;
  final String? approvedByUserId;
  final bool? guardianApproved;

  bool get isDecidable => status == 'requested';
  bool get isReturnable => status == 'approved';
}

/// A registered visitor: name, purpose, visit date, and the
/// check-in / check-out lifecycle.
class HostelVisitor {
  const HostelVisitor({
    required this.id,
    required this.studentId,
    required this.visitorName,
    required this.purpose,
    required this.visitDate,
    required this.status,
    required this.createdAt,
    this.relation,
    this.visitorPhone,
    this.checkedInAt,
    this.checkedOutAt,
  });

  factory HostelVisitor.fromJson(Map<String, dynamic> json) {
    return HostelVisitor(
      id: _string(json, 'id'),
      studentId: _string(json, 'student_id'),
      visitorName: _string(json, 'visitor_name'),
      purpose: _string(json, 'purpose'),
      visitDate: json['visit_date'] is String ? json['visit_date'] as String : '',
      status: _string(json, 'status'),
      createdAt: _dateTime(json, 'created_at'),
      relation: _optString(json['relation']),
      visitorPhone: _optString(json['visitor_phone']),
      checkedInAt: _optDateTime(json['checked_in_at']),
      checkedOutAt: _optDateTime(json['checked_out_at']),
    );
  }

  final String id;
  final String studentId;
  final String visitorName;
  final String purpose;
  final String visitDate;
  final String status;
  final DateTime createdAt;
  final String? relation;
  final String? visitorPhone;
  final DateTime? checkedInAt;
  final DateTime? checkedOutAt;

  bool get isCheckInable => status == 'registered' || status == 'approved';
  bool get isCheckOutable => status == 'checked_in';
}

/// One mess menu: a meal on a date, with its items and whether the
/// menu is published. Only published menus are shown to residents.
class HostelMessMenu {
  const HostelMessMenu({
    required this.id,
    required this.buildingId,
    required this.meal,
    required this.menuDate,
    required this.items,
    required this.published,
    required this.createdAt,
    required this.updatedAt,
  });

  factory HostelMessMenu.fromJson(Map<String, dynamic> json) {
    return HostelMessMenu(
      id: _string(json, 'id'),
      buildingId: _string(json, 'building_id'),
      meal: _string(json, 'meal'),
      menuDate: json['menu_date'] is String ? json['menu_date'] as String : '',
      items: _stringList(json['items']),
      published: _bool(json, 'published'),
      createdAt: _dateTime(json, 'created_at'),
      updatedAt: _dateTime(json, 'updated_at'),
    );
  }

  final String id;
  final String buildingId;
  final String meal;
  final String menuDate;
  final List<String> items;
  final bool published;
  final DateTime createdAt;
  final DateTime updatedAt;
}

/// One meal-attendance record: whether the resident attended a
/// meal on a menu.
class HostelMealAttendance {
  const HostelMealAttendance({
    required this.id,
    required this.studentId,
    required this.menuId,
    required this.meal,
    required this.attended,
    required this.createdAt,
    required this.updatedAt,
  });

  factory HostelMealAttendance.fromJson(Map<String, dynamic> json) {
    return HostelMealAttendance(
      id: _string(json, 'id'),
      studentId: _string(json, 'student_id'),
      menuId: _string(json, 'menu_id'),
      meal: _string(json, 'meal'),
      attended: _bool(json, 'attended'),
      createdAt: _dateTime(json, 'created_at'),
      updatedAt: _dateTime(json, 'updated_at'),
    );
  }

  final String id;
  final String studentId;
  final String menuId;
  final String meal;
  final bool attended;
  final DateTime createdAt;
  final DateTime updatedAt;
}

/// One library catalogue item. The contract exposes no server-side
/// search query, so the library page filters the fetched page
/// client-side by title, author, and ISBN.
class LibraryCatalogueItem {
  const LibraryCatalogueItem({
    required this.id,
    required this.title,
    required this.category,
    required this.status,
    required this.availableCopies,
    required this.totalCopies,
    required this.createdAt,
    required this.updatedAt,
    this.author,
    this.isbn,
    this.language,
    this.publisher,
    this.publishedYear,
  });

  factory LibraryCatalogueItem.fromJson(Map<String, dynamic> json) {
    return LibraryCatalogueItem(
      id: _string(json, 'id'),
      title: _string(json, 'title'),
      category: _string(json, 'category'),
      status: _string(json, 'status'),
      availableCopies: _int(json, 'available_copies', fallback: 0),
      totalCopies: _int(json, 'total_copies', fallback: 0),
      createdAt: _dateTime(json, 'created_at'),
      updatedAt: _dateTime(json, 'updated_at'),
      author: _optString(json['author']),
      isbn: _optString(json['isbn']),
      language: _optString(json['language']),
      publisher: _optString(json['publisher']),
      publishedYear:
          json['published_year'] is int ? json['published_year'] as int : null,
    );
  }

  final String id;
  final String title;
  final String category;
  final String status;
  final int availableCopies;
  final int totalCopies;
  final DateTime createdAt;
  final DateTime updatedAt;
  final String? author;
  final String? isbn;
  final String? language;
  final String? publisher;
  final int? publishedYear;

  bool get isAvailable => availableCopies > 0 && status == 'active';

  bool matchesQuery(String query) {
    final needle = query.trim().toLowerCase();
    if (needle.isEmpty) return true;
    final haystack = [
      title,
      author ?? '',
      isbn ?? '',
      category,
    ].join(' ').toLowerCase();
    return haystack.contains(needle);
  }
}

/// One physical copy of a catalogue item.
class LibraryCopy {
  const LibraryCopy({
    required this.id,
    required this.catalogueItemId,
    required this.status,
    required this.createdAt,
    this.barcode,
    this.condition,
  });

  factory LibraryCopy.fromJson(Map<String, dynamic> json) {
    return LibraryCopy(
      id: _string(json, 'id'),
      catalogueItemId: _string(json, 'catalogue_item_id'),
      status: json['status'] is String ? json['status'] as String : '',
      createdAt: _dateTime(json, 'created_at'),
      barcode: _optString(json['barcode']),
      condition: _optString(json['condition']),
    );
  }

  final String id;
  final String catalogueItemId;
  final String status;
  final DateTime createdAt;
  final String? barcode;
  final String? condition;
}

/// One issued book: copy, student, due date, and lifecycle.
/// A loan is overdue when its status says so or its due date has
/// passed while it is still active.
class LibraryLoan {
  const LibraryLoan({
    required this.id,
    required this.studentId,
    required this.copyId,
    required this.issuedAt,
    required this.dueAt,
    required this.status,
    required this.renewedCount,
    required this.createdAt,
    required this.updatedAt,
    this.returnedAt,
  });

  factory LibraryLoan.fromJson(Map<String, dynamic> json) {
    return LibraryLoan(
      id: _string(json, 'id'),
      studentId: _string(json, 'student_id'),
      copyId: _string(json, 'copy_id'),
      issuedAt: _dateTime(json, 'issued_at'),
      dueAt: _dateTime(json, 'due_at'),
      status: _string(json, 'status'),
      renewedCount: _int(json, 'renewed_count', fallback: 0),
      createdAt: _dateTime(json, 'created_at'),
      updatedAt: _dateTime(json, 'updated_at'),
      returnedAt: _optDateTime(json['returned_at']),
    );
  }

  final String id;
  final String studentId;
  final String copyId;
  final DateTime issuedAt;
  final DateTime dueAt;
  final String status;
  final int renewedCount;
  final DateTime createdAt;
  final DateTime updatedAt;
  final DateTime? returnedAt;

  bool get isActive => status == 'active' || status == 'renewed';
  bool get isOverdue =>
      status == 'overdue' ||
      (isActive && DateTime.now().isAfter(dueAt));
}

/// One reservation: a queue position on a catalogue item.
class LibraryReservation {
  const LibraryReservation({
    required this.id,
    required this.studentId,
    required this.catalogueItemId,
    required this.queuePosition,
    required this.status,
    required this.createdAt,
    this.expiresAt,
  });

  factory LibraryReservation.fromJson(Map<String, dynamic> json) {
    return LibraryReservation(
      id: _string(json, 'id'),
      studentId: _string(json, 'student_id'),
      catalogueItemId: _string(json, 'catalogue_item_id'),
      queuePosition: _int(json, 'queue_position', fallback: 0),
      status: _string(json, 'status'),
      createdAt: _dateTime(json, 'created_at'),
      expiresAt: _optDateTime(json['expires_at']),
    );
  }

  final String id;
  final String studentId;
  final String catalogueItemId;
  final int queuePosition;
  final String status;
  final DateTime createdAt;
  final DateTime? expiresAt;

  bool get isActive => status == 'active';
}

/// One library fine. The amount is real and shown; payment is not
/// wired (finance is a Phase 5 stub), so the UI never offers a pay
/// action and says so next to the amount.
class LibraryFine {
  const LibraryFine({
    required this.id,
    required this.studentId,
    required this.amount,
    required this.currency,
    required this.reason,
    required this.status,
    required this.financeCategory,
    required this.createdAt,
    required this.updatedAt,
    this.loanId,
    this.financeInvoiceId,
  });

  factory LibraryFine.fromJson(Map<String, dynamic> json) {
    return LibraryFine(
      id: _string(json, 'id'),
      studentId: _string(json, 'student_id'),
      amount: _optDouble(json, 'amount') ?? 0,
      currency: json['currency'] is String ? json['currency'] as String : '',
      reason: _string(json, 'reason'),
      status: _string(json, 'status'),
      financeCategory: json['finance_category'] is String
          ? json['finance_category'] as String
          : '',
      createdAt: _dateTime(json, 'created_at'),
      updatedAt: _dateTime(json, 'updated_at'),
      loanId: _optString(json['loan_id']),
      financeInvoiceId: _optString(json['finance_invoice_id']),
    );
  }

  final String id;
  final String studentId;
  final double amount;
  final String currency;
  final String reason;
  final String status;
  final String financeCategory;
  final DateTime createdAt;
  final DateTime updatedAt;
  final String? loanId;
  final String? financeInvoiceId;

  bool get isUnpaid => status == 'unpaid';
}

/// A transport route: named, with start and end points.
class TransportRoute {
  const TransportRoute({
    required this.id,
    required this.name,
    required this.code,
    required this.startPoint,
    required this.endPoint,
    required this.status,
    required this.createdAt,
    required this.updatedAt,
    this.estimatedDurationMinutes,
  });

  factory TransportRoute.fromJson(Map<String, dynamic> json) {
    return TransportRoute(
      id: _string(json, 'id'),
      name: _string(json, 'name'),
      code: _string(json, 'code'),
      startPoint: _string(json, 'start_point'),
      endPoint: _string(json, 'end_point'),
      status: _string(json, 'status'),
      createdAt: _dateTime(json, 'created_at'),
      updatedAt: _dateTime(json, 'updated_at'),
      estimatedDurationMinutes: json['estimated_duration_minutes'] is int
          ? json['estimated_duration_minutes'] as int
          : null,
    );
  }

  final String id;
  final String name;
  final String code;
  final String startPoint;
  final String endPoint;
  final String status;
  final DateTime createdAt;
  final DateTime updatedAt;
  final int? estimatedDurationMinutes;

  String get displayName => '$name ($code)';
}

/// One stop on a route, in sequence order.
class TransportStop {
  const TransportStop({
    required this.id,
    required this.routeId,
    required this.name,
    required this.sequence,
    required this.createdAt,
    required this.updatedAt,
    this.latitude,
    this.longitude,
    this.pickupTime,
  });

  factory TransportStop.fromJson(Map<String, dynamic> json) {
    return TransportStop(
      id: _string(json, 'id'),
      routeId: _string(json, 'route_id'),
      name: _string(json, 'name'),
      sequence: _int(json, 'sequence', fallback: 0),
      createdAt: _dateTime(json, 'created_at'),
      updatedAt: _dateTime(json, 'updated_at'),
      latitude: _optDouble(json, 'latitude'),
      longitude: _optDouble(json, 'longitude'),
      pickupTime: _optString(json['pickup_time']),
    );
  }

  final String id;
  final String routeId;
  final String name;
  final int sequence;
  final DateTime createdAt;
  final DateTime updatedAt;
  final double? latitude;
  final double? longitude;
  final String? pickupTime;
}

/// A student's route assignment: route, stop, and the pickup/drop
/// outcome for the trip. Pickup and drop are recorded by staff
/// (transport.trip.manage); the page shows the outcome and offers
/// the record action, and the server decides whether it is allowed.
class TransportAssignment {
  const TransportAssignment({
    required this.id,
    required this.studentId,
    required this.academicYearId,
    required this.routeId,
    required this.stopId,
    required this.pickupStatus,
    required this.dropStatus,
    required this.status,
    required this.createdAt,
    required this.updatedAt,
    this.vehicleId,
  });

  factory TransportAssignment.fromJson(Map<String, dynamic> json) {
    return TransportAssignment(
      id: _string(json, 'id'),
      studentId: _string(json, 'student_id'),
      academicYearId: _string(json, 'academic_year_id'),
      routeId: _string(json, 'route_id'),
      stopId: _string(json, 'stop_id'),
      pickupStatus: _string(json, 'pickup_status'),
      dropStatus: _string(json, 'drop_status'),
      status: _string(json, 'status'),
      createdAt: _dateTime(json, 'created_at'),
      updatedAt: _dateTime(json, 'updated_at'),
      vehicleId: _optString(json['vehicle_id']),
    );
  }

  final String id;
  final String studentId;
  final String academicYearId;
  final String routeId;
  final String stopId;
  final String pickupStatus;
  final String dropStatus;
  final String status;
  final DateTime createdAt;
  final DateTime updatedAt;
  final String? vehicleId;

  bool get isActive => status == 'active';
  bool get pickupPending => pickupStatus == 'pending';
  bool get dropPending => dropStatus == 'pending';
}

/// A facility (a building, lab, hall, or other bookable place).
class Facility {
  const Facility({
    required this.id,
    required this.name,
    required this.facilityType,
    required this.status,
    required this.createdAt,
    required this.updatedAt,
    this.campusId,
    this.capacity,
  });

  factory Facility.fromJson(Map<String, dynamic> json) {
    return Facility(
      id: _string(json, 'id'),
      name: _string(json, 'name'),
      facilityType: json['facility_type'] is String
          ? json['facility_type'] as String
          : '',
      status: json['status'] is String ? json['status'] as String : '',
      createdAt: _dateTime(json, 'created_at'),
      updatedAt: _dateTime(json, 'updated_at'),
      campusId: _optString(json['campus_id']),
      capacity: json['capacity'] is int ? json['capacity'] as int : null,
    );
  }

  final String id;
  final String name;
  final String facilityType;
  final String status;
  final DateTime createdAt;
  final DateTime updatedAt;
  final String? campusId;
  final int? capacity;
}

/// A room or lab inside a facility.
class FacilityRoom {
  const FacilityRoom({
    required this.id,
    required this.facilityId,
    required this.name,
    required this.status,
    required this.createdAt,
    this.capacity,
  });

  factory FacilityRoom.fromJson(Map<String, dynamic> json) {
    return FacilityRoom(
      id: _string(json, 'id'),
      facilityId: _string(json, 'facility_id'),
      name: _string(json, 'name'),
      status: _string(json, 'status'),
      createdAt: _dateTime(json, 'created_at'),
      capacity:
          json['capacity'] is int ? json['capacity'] as int : null,
    );
  }

  final String id;
  final String facilityId;
  final String name;
  final String status;
  final DateTime createdAt;
  final int? capacity;
}

/// A booking of a facility room for a time window, with the
/// approval lifecycle.
class FacilityBooking {
  const FacilityBooking({
    required this.id,
    required this.facilityId,
    required this.bookedByUserId,
    required this.startsAt,
    required this.endsAt,
    required this.purpose,
    required this.status,
    required this.createdAt,
    required this.updatedAt,
    this.roomId,
  });

  factory FacilityBooking.fromJson(Map<String, dynamic> json) {
    return FacilityBooking(
      id: _string(json, 'id'),
      facilityId: _string(json, 'facility_id'),
      bookedByUserId: _string(json, 'booked_by_user_id'),
      startsAt: _dateTime(json, 'starts_at'),
      endsAt: _dateTime(json, 'ends_at'),
      purpose: _string(json, 'purpose'),
      status: _string(json, 'status'),
      createdAt: _dateTime(json, 'created_at'),
      updatedAt: _dateTime(json, 'updated_at'),
      roomId: _optString(json['room_id']),
    );
  }

  final String id;
  final String facilityId;
  final String bookedByUserId;
  final DateTime startsAt;
  final DateTime endsAt;
  final String purpose;
  final String status;
  final DateTime createdAt;
  final DateTime updatedAt;
  final String? roomId;

  bool get isCancellable => status == 'requested' || status == 'approved';
  bool get isDecidable => status == 'requested';
}

/// A maintenance request on a facility, with priority and status.
class FacilityMaintenanceRequest {
  const FacilityMaintenanceRequest({
    required this.id,
    required this.facilityId,
    required this.title,
    required this.description,
    required this.priority,
    required this.status,
    required this.reportedByUserId,
    required this.createdAt,
    required this.updatedAt,
    this.roomId,
  });

  factory FacilityMaintenanceRequest.fromJson(Map<String, dynamic> json) {
    return FacilityMaintenanceRequest(
      id: _string(json, 'id'),
      facilityId: _string(json, 'facility_id'),
      title: _string(json, 'title'),
      description: _string(json, 'description'),
      priority: _string(json, 'priority'),
      status: _string(json, 'status'),
      reportedByUserId: _string(json, 'reported_by_user_id'),
      createdAt: _dateTime(json, 'created_at'),
      updatedAt: _dateTime(json, 'updated_at'),
      roomId: _optString(json['room_id']),
    );
  }

  final String id;
  final String facilityId;
  final String title;
  final String description;
  final String priority;
  final String status;
  final String reportedByUserId;
  final DateTime createdAt;
  final DateTime updatedAt;
  final String? roomId;

  bool get isOpen => status == 'open' || status == 'triaged' || status == 'in_progress';
}

/// An academic year, the id source for hostel applications and
/// transport assignments (GET /api/v1/institution/academic-years).
class AcademicYear {
  const AcademicYear({
    required this.id,
    required this.name,
    required this.startsOn,
    required this.endsOn,
    required this.status,
    required this.createdAt,
    this.campusId,
  });

  factory AcademicYear.fromJson(Map<String, dynamic> json) {
    return AcademicYear(
      id: _string(json, 'id'),
      name: json['name'] is String ? json['name'] as String : '',
      startsOn: json['starts_on'] is String ? json['starts_on'] as String : '',
      endsOn: json['ends_on'] is String ? json['ends_on'] as String : '',
      status: json['status'] is String ? json['status'] as String : '',
      createdAt: _dateTime(json, 'created_at'),
      campusId: _optString(json['campus_id']),
    );
  }

  final String id;
  final String name;
  final String startsOn;
  final String endsOn;
  final String status;
  final DateTime createdAt;
  final String? campusId;

  bool get isActive => status == 'active';
}

/// A hostel incident report (openapi `HostelIncident`).
/// Restricted records are readable only by wardens and
/// administrators; the server enforces that, not the app.
class HostelIncident {
  const HostelIncident({
    required this.id,
    required this.buildingId,
    required this.title,
    required this.description,
    required this.severity,
    required this.status,
    required this.createdAt,
    required this.updatedAt,
    this.roomId,
    this.studentId,
    this.reportedByUserId,
    this.restricted = false,
  });

  factory HostelIncident.fromJson(Map<String, dynamic> json) {
    return HostelIncident(
      id: _string(json, 'id'),
      buildingId: _string(json, 'building_id'),
      title: _string(json, 'title'),
      description: _string(json, 'description'),
      severity: _string(json, 'severity'),
      status: _string(json, 'status'),
      createdAt: _dateTime(json, 'created_at'),
      updatedAt: _dateTime(json, 'updated_at'),
      roomId: _optString(json['room_id']),
      studentId: _optString(json['student_id']),
      reportedByUserId: _optString(json['reported_by_user_id']),
      restricted: _bool(json, 'restricted'),
    );
  }

  final String id;
  final String buildingId;
  final String title;
  final String description;
  final String severity;
  final String status;
  final DateTime createdAt;
  final DateTime updatedAt;
  final String? roomId;
  final String? studentId;
  final String? reportedByUserId;
  final bool restricted;
}

/// One hostel roll-call session (openapi `HostelRollCall`).
class HostelRollCall {
  const HostelRollCall({
    required this.id,
    required this.buildingId,
    required this.rollCallDate,
    required this.session,
    required this.presentCount,
    required this.absentCount,
    required this.status,
    required this.createdAt,
    required this.updatedAt,
    this.markedByUserId,
    this.records = const [],
  });

  factory HostelRollCall.fromJson(Map<String, dynamic> json) {
    return HostelRollCall(
      id: _string(json, 'id'),
      buildingId: _string(json, 'building_id'),
      rollCallDate: _string(json, 'roll_call_date'),
      session: _string(json, 'session'),
      presentCount: _int(json, 'present_count', fallback: 0),
      absentCount: _int(json, 'absent_count', fallback: 0),
      status: _string(json, 'status'),
      createdAt: _dateTime(json, 'created_at'),
      updatedAt: _dateTime(json, 'updated_at'),
      markedByUserId: _optString(json['marked_by_user_id']),
      records: (json['records'] is List
              ? (json['records'] as List)
                  .whereType<Map<String, dynamic>>()
                  .map(HostelRollCallRecord.fromJson)
                  .toList(growable: false)
              : const <HostelRollCallRecord>[]),
    );
  }

  final String id;
  final String buildingId;
  final String rollCallDate;
  final String session;
  final int presentCount;
  final int absentCount;
  final String status;
  final DateTime createdAt;
  final DateTime updatedAt;
  final String? markedByUserId;
  final List<HostelRollCallRecord> records;
}

/// One resident record inside a roll-call.
class HostelRollCallRecord {
  const HostelRollCallRecord({required this.studentId, required this.status});

  factory HostelRollCallRecord.fromJson(Map<String, dynamic> json) {
    return HostelRollCallRecord(
      studentId: _string(json, 'student_id'),
      status: _string(json, 'status'),
    );
  }

  final String studentId;
  final String status;
}

String _string(Map<String, dynamic> json, String key) {
  final value = json[key];
  if (value is! String || value.isEmpty) {
    throw FormatException('Expected non-empty string for "$key", got: $value');
  }
  return value;
}

String? _optString(Object? value) => value is String && value.isNotEmpty ? value : null;

DateTime _dateTime(Map<String, dynamic> json, String key) {
  final value = json[key];
  if (value is! String) {
    throw FormatException('Expected date-time string for "$key", got: $value');
  }
  final parsed = DateTime.tryParse(value);
  if (parsed == null) {
    throw FormatException('Invalid date-time for "$key": $value');
  }
  return parsed;
}

DateTime? _optDateTime(Object? value) {
  if (value is! String) return null;
  return DateTime.tryParse(value);
}

int _int(Map<String, dynamic> json, String key, {required int fallback}) {
  final value = json[key];
  if (value is int) return value;
  return fallback;
}

double? _optDouble(Map<String, dynamic> json, String key) {
  final value = json[key];
  if (value is num) return value.toDouble();
  return null;
}

bool _bool(Map<String, dynamic> json, String key, {bool fallback = false}) {
  final value = json[key];
  if (value is bool) return value;
  return fallback;
}

List<String> _stringList(Object? value) {
  if (value is! List) return const [];
  return value.whereType<String>().toList(growable: false);
}
