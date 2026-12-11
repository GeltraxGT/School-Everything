import 'package:uuid/uuid.dart';

import '../../core/models/campus_models.dart';
import '../../core/models/models.dart';
import '../../core/network/api_client.dart';

/// Academic flows, backed by the Phase 2 endpoints (openapi
/// v0.3.0-phase3). The app never invents a student, term, or
/// structure id: list endpoints are the source of ids, and the
/// server scopes every read to the session tenant (ADR-011).
/// Parents see only linked children on `GET /students`; students
/// see only their own record.
///
/// Permission reality, surfaced honestly by the pages: several
/// reads are permission-gated server-side (for example `GET
/// /api/v1/timetable` requires `academics.timetable.manage`, which
/// the teacher/parent/student presets do not carry). A 403 from
/// any call here is a permission-denied state in the UI, never an
/// empty list and never fabricated data.
class AcademicRepository {
  AcademicRepository({required ApiClient apiClient}) : _api = apiClient;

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

  /// Students visible to the caller: linked children for a parent,
  /// the caller's own record for a student, the tenant's students
  /// for staff with the permission.
  Future<List<StudentRecord>> fetchMyStudents() async {
    final response = await _api.get('/api/v1/students', query: {
      'page': '1',
      'page_size': '50',
    });
    return _list(response.body, StudentRecord.fromJson);
  }

  /// One student by id (`GET /api/v1/students/{studentId}`).
  /// The server enforces ownership: a parent gets 403 for a
  /// child that is not linked to them.
  Future<StudentRecord> fetchStudent(String studentId) async {
    final response = await _api.get('/api/v1/students/$studentId');
    final body = response.body;
    if (body is! Map<String, dynamic>) {
      throw const FormatException('Unexpected student response');
    }
    return StudentRecord.fromJson(body);
  }

  Future<AttendanceSummary> fetchAttendanceSummary({
    required String studentId,
    required String from,
    required String to,
  }) async {
    final response = await _api.get(
      '/api/v1/attendance/summary',
      query: {'student_id': studentId, 'from': from, 'to': to},
    );
    final body = response.body;
    if (body is! Map<String, dynamic>) {
      throw const FormatException('Unexpected attendance summary response');
    }
    return AttendanceSummary.fromJson(body);
  }

  Future<List<TimetableSlot>> fetchTimetable({
    String? structureId,
    String? staffUserId,
    int? dayOfWeek,
  }) async {
    final response = await _api.get(
      '/api/v1/timetable',
      query: {
        'structure_id': ?structureId,
        'staff_user_id': ?staffUserId,
        if (dayOfWeek != null) 'day_of_week': '$dayOfWeek',
        'page': '1',
        'page_size': '100',
      },
    );
    return _list(response.body, TimetableSlot.fromJson);
  }

  /// Marks entered for one assessment. The contract shape is
  /// the same as [ReportMark]: absent marks are null, never zero.
  Future<List<ReportMark>> fetchMarks(String assessmentId) async {
    final response = await _api.get(
      '/api/v1/assessment/assessments/$assessmentId/marks',
      query: {'page': '1', 'page_size': '100'},
    );
    return _list(response.body, ReportMark.fromJson);
  }

  /// Enters marks for an assessment. Resubmitting replaces the
  /// assessment marks. Each entry is `{student_id, marks?,
  /// absent}`; absent stays distinct from zero.
  Future<List<ReportMark>> submitMarks({
    required String assessmentId,
    required List<Map<String, dynamic>> marks,
    String? idempotencyKey,
  }) async {
    final response = await _api.post(
      '/api/v1/assessment/assessments/$assessmentId/marks',
      jsonBody: {'marks': marks},
      idempotencyKey: idempotencyKey,
    );
    return _list(response.body, ReportMark.fromJson);
  }

  Future<List<TermItem>> fetchTerms(String academicYearId) async {
    final response = await _api.get(
      '/api/v1/institution/academic-years/$academicYearId/terms',
      query: {'page': '1', 'page_size': '50'},
    );
    return _list(response.body, TermItem.fromJson);
  }

  Future<List<ReportCard>> fetchReportCards({
    required String studentId,
    required String termId,
  }) async {
    final response = await _api.get(
      '/api/v1/assessment/report-cards',
      query: {'student_id': studentId, 'term_id': termId},
    );
    return _list(response.body, ReportCard.fromJson);
  }

  Future<Transcript> fetchTranscript(String studentId) async {
    final response = await _api.get(
      '/api/v1/assessment/transcripts/$studentId',
    );
    final body = response.body;
    if (body is! Map<String, dynamic>) {
      throw const FormatException('Unexpected transcript response');
    }
    return Transcript.fromJson(body);
  }

  Future<List<AcademicStructure>> fetchStructures() async {
    final response = await _api.get(
      '/api/v1/academics/structures',
      query: {'page': '1', 'page_size': '100'},
    );
    return _list(response.body, AcademicStructure.fromJson);
  }

  Future<List<RosterEntry>> fetchRoster(String structureId) async {
    final response = await _api.get(
      '/api/v1/academics/structures/$structureId/roster',
      query: {'page': '1', 'page_size': '100'},
    );
    return _list(response.body, RosterEntry.fromJson);
  }

  Future<List<AttendanceSession>> fetchAttendanceSessions({
    String? structureId,
    String? date,
    String? status,
  }) async {
    final response = await _api.get(
      '/api/v1/attendance/sessions',
      query: {
        'structure_id': ?structureId,
        'date': ?date,
        'status': ?status,
        'page': '1',
        'page_size': '50',
      },
    );
    return _list(response.body, AttendanceSession.fromJson);
  }

  /// Opens today's register for a timetable slot:
  /// `POST /api/v1/attendance/sessions`. The server enforces who
  /// may open one and refuses a duplicate for the same slot/date.
  Future<AttendanceSession> createAttendanceSession({
    required String structureId,
    required String date,
    required String startsAt,
    String? timetableSlotId,
  }) async {
    final response = await _api.post(
      '/api/v1/attendance/sessions',
      jsonBody: {
        'structure_id': structureId,
        'date': date,
        'starts_at': startsAt.length >= 5 ? startsAt.substring(0, 5) : startsAt,
        'timetable_slot_id': ?timetableSlotId,
      },
    );
    final body = response.body;
    if (body is! Map<String, dynamic>) {
      throw const FormatException('Unexpected create-session response');
    }
    return AttendanceSession.fromJson(body);
  }

  Future<List<AttendanceRecord>> fetchSessionRecords(String sessionId) async {
    final response = await _api.get(
      '/api/v1/attendance/sessions/$sessionId/records',
      query: {'page': '1', 'page_size': '100'},
    );
    return _list(response.body, AttendanceRecord.fromJson);
  }

  /// Marks attendance for a session. Resubmitting replaces the
  /// session marks. Only assigned teachers may mark their own
  /// sessions; the server enforces it.
  Future<List<AttendanceRecord>> markAttendance({
    required String sessionId,
    required List<Map<String, dynamic>> records,
  }) async {
    final response = await _api.post(
      '/api/v1/attendance/sessions/$sessionId/mark',
      jsonBody: {'records': records},
    );
    return _list(response.body, AttendanceRecord.fromJson);
  }

  /// Assessments in a status, for the approvals surface.
  /// `moderated` assessments are ready to approve; `approved`
  /// ones are ready to publish (publish is a separate call the
  /// approvals page does not take — see README).
  Future<List<AssessmentItem>> fetchAssessments({String? status}) async {
    final response = await _api.get(
      '/api/v1/assessment/assessments',
      query: {
        'status': ?status,
        'page': '1',
        'page_size': '50',
      },
    );
    return _list(response.body, AssessmentItem.fromJson);
  }

  Future<AssessmentItem> approveAssessment(String assessmentId) async {
    final response = await _api.post(
      '/api/v1/assessment/assessments/$assessmentId/approve',
    );
    final body = response.body;
    if (body is! Map<String, dynamic>) {
      throw const FormatException('Unexpected assessment response');
    }
    return AssessmentItem.fromJson(body);
  }

  Future<List<AttendanceCorrection>> fetchCorrections({
    String? status,
  }) async {
    final response = await _api.get(
      '/api/v1/attendance/corrections',
      query: {
        'status': ?status,
        'page': '1',
        'page_size': '50',
      },
    );
    return _list(response.body, AttendanceCorrection.fromJson);
  }

  Future<AttendanceCorrection> decideCorrection({
    required String correctionId,
    required String decision,
  }) async {
    final response = await _api.post(
      '/api/v1/attendance/corrections/$correctionId/approve',
      jsonBody: {'decision': decision},
    );
    final body = response.body;
    if (body is! Map<String, dynamic>) {
      throw const FormatException('Unexpected correction response');
    }
    return AttendanceCorrection.fromJson(body);
  }

  Future<List<SubstitutionItem>> fetchSubstitutions() async {
    final response = await _api.get(
      '/api/v1/timetable/substitutions',
      query: {'page': '1', 'page_size': '50'},
    );
    return _list(response.body, SubstitutionItem.fromJson);
  }

  Future<SubstitutionItem> decideSubstitution({
    required String substitutionId,
    required String decision,
  }) async {
    final response = await _api.post(
      '/api/v1/timetable/substitutions/$substitutionId/approve',
      jsonBody: {'decision': decision},
    );
    final body = response.body;
    if (body is! Map<String, dynamic>) {
      throw const FormatException('Unexpected substitution response');
    }
    return SubstitutionItem.fromJson(body);
  }

  Future<List<AdmissionApplication>> fetchApplications() async {
    final response = await _api.get(
      '/api/v1/admissions/applications',
      query: {'page': '1', 'page_size': '50'},
    );
    return _list(response.body, AdmissionApplication.fromJson);
  }

  Future<AdmissionApplication> decideApplication({
    required String applicationId,
    required String decision,
    String? notes,
  }) async {
    final response = await _api.post(
      '/api/v1/admissions/applications/$applicationId/decide',
      jsonBody: {
        'decision': decision,
        'notes': ?notes,
      },
    );
    final body = response.body;
    if (body is! Map<String, dynamic>) {
      throw const FormatException('Unexpected application response');
    }
    return AdmissionApplication.fromJson(body);
  }

  /// Academic years (`GET /api/v1/institution/academic-years`).
  /// The server gates this list on `institution.profile.read`;
  /// a parent's call 403s, and the admission flow falls back to
  /// the years on the caller's linked children instead.
  Future<List<AcademicYear>> fetchAcademicYears() async {
    final response = await _api.get(
      '/api/v1/institution/academic-years',
      query: {'page': '1', 'page_size': '50'},
    );
    return _list(response.body, AcademicYear.fromJson);
  }

  /// Submits an admission application (`POST
  /// /api/v1/admissions/applications`). The caller must hold
  /// `admissions.application.create` (the parent preset does);
  /// the idempotency key makes a retried tap safe.
  Future<AdmissionApplication> createApplication({
    required String firstName,
    required String lastName,
    required String dateOfBirth,
    required String structureId,
    required String academicYearId,
  }) async {
    final response = await _api.post(
      '/api/v1/admissions/applications',
      jsonBody: {
        'applicant_first_name': firstName,
        'applicant_last_name': lastName,
        'date_of_birth': dateOfBirth,
        'applying_for_structure_id': structureId,
        'academic_year_id': academicYearId,
      },
      idempotencyKey: const Uuid().v4(),
    );
    final body = response.body;
    if (body is! Map<String, dynamic>) {
      throw const FormatException('Unexpected application response');
    }
    return AdmissionApplication.fromJson(body);
  }
}
