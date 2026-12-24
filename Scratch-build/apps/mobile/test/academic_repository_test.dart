import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:school_platform/core/network/api_client.dart';
import 'package:school_platform/features/academics/academic_repository.dart';

import 'test_client.dart';

Map<String, dynamic> studentJson({
  String id = 'stu-1',
  String firstName = 'Riya',
  String lastName = 'Singh',
}) => {
  'id': id,
  'first_name': firstName,
  'last_name': lastName,
  'admission_number': 'GRN-1042',
  'roll_number': '12',
  'structure_id': 'struct-1',
  'academic_year_id': 'year-1',
  'campus_id': null,
  'date_of_birth': '2012-05-01',
  'enrollment_status': 'enrolled',
  'tenant_id': 'tenant-1',
  'created_at': '2026-12-01T00:00:00Z',
  'updated_at': '2026-12-01T00:00:00Z',
};

Map<String, dynamic> pageOf(List<Map<String, dynamic>> data) => {
  'data': data,
  'pagination': {
    'page': 1,
    'page_size': 20,
    'total_items': data.length,
    'total_pages': 1,
  },
};

ApiClient apiWith(List<http.Response> responses) {
  final client = FakeHttpClient(responses);
  final api = ApiClient(
    baseUrl: Uri.parse('http://localhost:8080'),
    httpClient: client,
    maxAttempts: 1,
  );
  api.csrfToken = 'csrf-1';
  return api;
}

void main() {
  group('AcademicRepository family reads', () {
    test('fetchMyStudents parses linked children', () async {
      final api = apiWith([
        jsonResponse(pageOf([studentJson()]), 200),
      ]);
      final students = await AcademicRepository(
        apiClient: api,
      ).fetchMyStudents();
      expect(students, hasLength(1));
      expect(students.first.displayName, 'Riya Singh');
      expect(students.first.admissionNumber, 'GRN-1042');
    });

    test('attendance summary parses derived percentages', () async {
      final api = apiWith([
        jsonResponse({
          'student_id': 'stu-1',
          'from': '2026-11-06',
          'to': '2026-12-06',
          'total_sessions': 40,
          'present': 36,
          'absent': 2,
          'late': 1,
          'excused': 1,
          'attendance_percentage': 92.5,
        }, 200),
      ]);
      final summary = await AcademicRepository(apiClient: api)
          .fetchAttendanceSummary(
            studentId: 'stu-1',
            from: '2026-11-06',
            to: '2026-12-06',
          );
      expect(summary.totalSessions, 40);
      expect(summary.attendancePercentage, 92.5);
      expect(
        summary.present + summary.absent + summary.late + summary.excused,
        40,
      );
    });

    test('timetable passes the day filter and parses slots', () async {
      final fake = FakeHttpClient([
        jsonResponse(
          pageOf([
            {
              'id': 'slot-1',
              'structure_id': 'struct-1',
              'subject_id': 'subj-1',
              'staff_user_id': 'user-9',
              'day_of_week': 1,
              'starts_at': '08:00',
              'ends_at': '08:45',
              'room': 'Room 12',
              'status': 'scheduled',
              'academic_year_id': 'year-1',
              'term_id': null,
              'tenant_id': 'tenant-1',
              'created_at': '2026-12-01T00:00:00Z',
              'updated_at': '2026-12-01T00:00:00Z',
            },
          ]),
          200,
        ),
      ]);
      final api = ApiClient(
        baseUrl: Uri.parse('http://localhost:8080'),
        httpClient: fake,
        maxAttempts: 1,
      );
      final slots = await AcademicRepository(
        apiClient: api,
      ).fetchTimetable(dayOfWeek: 1);
      expect(fake.requests.first.url.queryParameters['day_of_week'], '1');
      expect(slots, hasLength(1));
      expect(slots.first.dayName, 'Monday');
      expect(slots.first.room, 'Room 12');
    });

    test('report cards parse published marks; absent stays null', () async {
      final api = apiWith([
        jsonResponse(
          pageOf([
            {
              'student_id': 'stu-1',
              'term_id': 'term-1',
              'overall_percentage': 88.0,
              'overall_grade': 'A',
              'rank': 3,
              'assessments': [
                {
                  'id': 'mark-1',
                  'assessment_id': 'assess-1',
                  'student_id': 'stu-1',
                  'marks': 88,
                  'grade': 'A',
                  'absent': false,
                  'corrected': false,
                  'tenant_id': 'tenant-1',
                  'created_at': '2026-12-01T00:00:00Z',
                  'updated_at': '2026-12-01T00:00:00Z',
                },
                {
                  'id': 'mark-2',
                  'assessment_id': 'assess-2',
                  'student_id': 'stu-1',
                  'marks': null,
                  'grade': null,
                  'absent': true,
                  'corrected': false,
                  'tenant_id': 'tenant-1',
                  'created_at': '2026-12-01T00:00:00Z',
                  'updated_at': '2026-12-01T00:00:00Z',
                },
              ],
            },
          ]),
          200,
        ),
      ]);
      final cards = await AcademicRepository(
        apiClient: api,
      ).fetchReportCards(studentId: 'stu-1', termId: 'term-1');
      expect(cards, hasLength(1));
      expect(cards.first.overallPercentage, 88.0);
      expect(cards.first.rank, 3);
      expect(cards.first.assessments[1].absent, isTrue);
      // Absent marks are null, never zero (ADR-012).
      expect(cards.first.assessments[1].marks, isNull);
    });

    test('transcript parses published rows only', () async {
      final fake = FakeHttpClient([
        jsonResponse({
          'student_id': 'stu-1',
          'academic_year_id': 'year-1',
          'overall_percentage': 85.0,
          'overall_grade': 'A',
          'assessments': [
            {
              'assessment_id': 'assess-1',
              'subject_id': 'subj-1',
              'title': 'Half Yearly',
              'marks': 85,
              'max_marks': 100,
              'grade': 'A',
              'absent': false,
            },
          ],
        }, 200),
      ]);
      final transcript = await AcademicRepository(
        apiClient: ApiClient(
          baseUrl: Uri.parse('http://localhost:8080'),
          httpClient: fake,
        ),
      ).fetchTranscript(studentId: 'stu-1', academicYearId: 'year-1');
      expect(
        fake.requests.single.url.queryParameters['academic_year_id'],
        'year-1',
      );
      expect(transcript.assessments, hasLength(1));
      expect(transcript.assessments.first.title, 'Half Yearly');
      expect(transcript.overallPercentage, 85.0);
    });
  });

  group('AcademicRepository staff writes', () {
    test('markAttendance posts one record per student', () async {
      final fake = FakeHttpClient([
        jsonResponse(
          pageOf([
            {
              'id': 'rec-1',
              'session_id': 'sess-1',
              'student_id': 'stu-1',
              'status': 'present',
              'note': null,
              'marked_by_user_id': 'user-9',
              'marked_at': '2026-12-06T08:00:00Z',
              'tenant_id': 'tenant-1',
              'created_at': '2026-12-06T08:00:00Z',
              'updated_at': '2026-12-06T08:00:00Z',
            },
          ]),
          200,
        ),
      ]);
      final api = ApiClient(
        baseUrl: Uri.parse('http://localhost:8080'),
        httpClient: fake,
        maxAttempts: 1,
      );
      api.csrfToken = 'csrf-1';
      final records = await AcademicRepository(apiClient: api).markAttendance(
        sessionId: 'sess-1',
        records: [
          {'student_id': 'stu-1', 'status': 'present'},
          {'student_id': 'stu-2', 'status': 'absent', 'note': 'Sick'},
        ],
      );
      expect(records, hasLength(1));
      final sentBody =
          jsonDecode(fake.requestBodies.first!) as Map<String, dynamic>;
      expect((sentBody['records'] as List).length, 2);
      expect((sentBody['records'] as List)[1], {
        'student_id': 'stu-2',
        'status': 'absent',
        'note': 'Sick',
      });
    });

    test('decideCorrection posts the decision', () async {
      final fake = FakeHttpClient([
        jsonResponse({
          'id': 'corr-1',
          'session_id': 'sess-1',
          'student_id': 'stu-1',
          'requested_status': 'excused',
          'reason': 'Medical certificate',
          'status': 'approved',
          'requested_by_user_id': 'user-1',
          'decided_by_user_id': 'user-9',
          'tenant_id': 'tenant-1',
          'created_at': '2026-12-06T08:00:00Z',
          'updated_at': '2026-12-06T08:00:00Z',
        }, 200),
      ]);
      final api = ApiClient(
        baseUrl: Uri.parse('http://localhost:8080'),
        httpClient: fake,
        maxAttempts: 1,
      );
      api.csrfToken = 'csrf-1';
      final decided = await AcademicRepository(
        apiClient: api,
      ).decideCorrection(correctionId: 'corr-1', decision: 'approved');
      expect(decided.status, 'approved');
      expect(decided.requestedStatus, 'excused');
      final sentBody =
          jsonDecode(fake.requestBodies.first!) as Map<String, dynamic>;
      expect(sentBody, {'decision': 'approved'});
    });

    test('decideApplication posts accepted with notes', () async {
      final fake = FakeHttpClient([
        jsonResponse({
          'id': 'app-1',
          'applicant_first_name': 'Aarav',
          'applicant_last_name': 'Kumar',
          'applying_for_structure_id': 'struct-1',
          'academic_year_id': 'year-1',
          'date_of_birth': '2015-01-01',
          'status': 'accepted',
          'decided_at': '2026-12-06T09:00:00Z',
          'decided_by_user_id': 'user-9',
          'tenant_id': 'tenant-1',
          'created_at': '2026-12-06T08:00:00Z',
          'updated_at': '2026-12-06T09:00:00Z',
        }, 200),
      ]);
      final api = ApiClient(
        baseUrl: Uri.parse('http://localhost:8080'),
        httpClient: fake,
        maxAttempts: 1,
      );
      api.csrfToken = 'csrf-1';
      final decided = await AcademicRepository(apiClient: api)
          .decideApplication(
            applicationId: 'app-1',
            decision: 'accepted',
            notes: 'Documents verified.',
          );
      expect(decided.status, 'accepted');
      expect(decided.applicantName, 'Aarav Kumar');
      expect(decided.isDecidable, isFalse);
      final sentBody =
          jsonDecode(fake.requestBodies.first!) as Map<String, dynamic>;
      expect(sentBody['decision'], 'accepted');
    });

    test('approveAssessment posts with no body', () async {
      final fake = FakeHttpClient([
        jsonResponse({
          'id': 'assess-1',
          'structure_id': 'struct-1',
          'subject_id': 'subj-1',
          'kind': 'exam',
          'title': 'Half Yearly',
          'max_marks': 100,
          'held_on': '2026-12-01',
          'status': 'approved',
          'grading_scheme_id': 'scheme-1',
          'tenant_id': 'tenant-1',
          'created_at': '2026-12-01T00:00:00Z',
          'updated_at': '2026-12-06T09:00:00Z',
        }, 200),
      ]);
      final api = ApiClient(
        baseUrl: Uri.parse('http://localhost:8080'),
        httpClient: fake,
        maxAttempts: 1,
      );
      api.csrfToken = 'csrf-1';
      final approved = await AcademicRepository(
        apiClient: api,
      ).approveAssessment('assess-1');
      expect(approved.status, 'approved');
      expect(approved.isModerated, isFalse);
    });
  });

  group('AcademicRepository admission create', () {
    test('fetchAcademicYears parses the year list', () async {
      final api = apiWith([
        jsonResponse(
          pageOf([
            {
              'id': 'year-1',
              'name': '2026-27',
              'starts_on': '2026-04-01',
              'ends_on': '2027-03-31',
              'status': 'active',
              'created_at': '2026-12-01T00:00:00Z',
            },
          ]),
          200,
        ),
      ]);
      final years = await AcademicRepository(
        apiClient: api,
      ).fetchAcademicYears();
      expect(years, hasLength(1));
      expect(years.first.name, '2026-27');
      expect(years.first.startsOn, '2026-04-01');
    });

    test('createApplication posts the application body', () async {
      final fake = FakeHttpClient([
        jsonResponse({
          'id': 'app-1',
          'applicant_first_name': 'Asha',
          'applicant_last_name': 'Smoke',
          'applying_for_structure_id': 'struct-g8',
          'academic_year_id': 'year-1',
          'date_of_birth': '2020-06-15',
          'status': 'submitted',
          'created_at': '2026-12-09T00:00:00Z',
          'updated_at': '2026-12-09T00:00:00Z',
        }, 200),
      ]);
      final api = ApiClient(
        baseUrl: Uri.parse('http://localhost:8080'),
        httpClient: fake,
        maxAttempts: 1,
      );
      api.csrfToken = 'csrf-1';
      final created = await AcademicRepository(apiClient: api)
          .createApplication(
            firstName: 'Asha',
            lastName: 'Smoke',
            dateOfBirth: '2020-06-15',
            structureId: 'struct-g8',
            academicYearId: 'year-1',
          );
      expect(created.status, 'submitted');
      expect(created.applicantName, 'Asha Smoke');
      final sentBody =
          jsonDecode(fake.requestBodies.first!) as Map<String, dynamic>;
      expect(sentBody['applicant_first_name'], 'Asha');
      expect(sentBody['applying_for_structure_id'], 'struct-g8');
      expect(sentBody['academic_year_id'], 'year-1');
      expect(sentBody['date_of_birth'], '2020-06-15');
      expect(fake.requests.first.headers['Idempotency-Key'], isNotEmpty);
    });
  });
}
