/// Sample data for golden and widget tests ONLY. Never imported by
/// production widgets: tiles and components take typed data as
/// parameters, and this file exists so tests can build a realistic
/// Home without a backend.
library;

import 'package:school_platform/features/home/home_models.dart';

const sampleChild = HomeChild(id: 'child-1', name: 'Aarav Sharma');

ParentHomeData sampleParentData() {
  return const ParentHomeData(
    child: sampleChild,
    term: '2026-27-T2',
    attendancePercent: 96.2,
    grade: 'A',
    rank: 3,
    rankTotal: 24,
    nextPeriod: 'P4',
    nextPeriodTime: '10:30',
    nextPeriodSubject: 'Social Science',
    feeInvoiceId: 'inv-2026-1042',
    feeAmountPaise: 1762500,
    feeDueLabel: '10 Jan',
    busRoute: '7',
    busDelayMinutes: 15,
    busTripId: 'trip-7-morning',
    noticeId: 'notice-ptm-12dec',
    noticeTitle: 'PTM 12 Dec',
    noticeDateLabel: '12 Dec, 9:00 AM',
    unreadChatCount: 2,
    teacherThreadId: 'thread-teacher-8a',
  );
}

StudentHomeData sampleStudentData() {
  return const StudentHomeData(
    child: sampleChild,
    term: '2026-27-T2',
    attendancePercent: 96.2,
    grade: 'A',
    rank: 3,
    rankTotal: 24,
    nextPeriod: 'P4',
    nextPeriodTime: '10:30',
    nextPeriodSubject: 'Social Science',
    busRoute: '7',
    busDelayMinutes: 15,
    busTripId: 'trip-7-morning',
    noticeId: 'notice-ptm-12dec',
    noticeTitle: 'PTM 12 Dec',
    noticeDateLabel: '12 Dec, 9:00 AM',
    unreadChatCount: 2,
    teacherThreadId: 'thread-teacher-8a',
  );
}

const sampleTeacherData = TeacherHomeData(
  todayClassCount: 5,
  nextClassLabel: 'Grade 8-A · Mathematics',
  nextClassPeriod: 'P1',
  nextClassId: '8-A',
  pendingApprovals: 3,
  marksDueCount: 2,
  marksDueClass: '8-A',
  marksDueSubject: 'Mathematics',
);

const sampleWardenData = WardenHomeData(
  hostelName: 'Boys Hostel A',
  occupancyPercent: 87,
  occupiedBeds: 174,
  totalBeds: 200,
  pendingOutPasses: 4,
  rollCallDueLabel: 'Today, 9:00 PM',
);

const sampleTransportData = TransportHomeData(
  routeId: 'route-7',
  routeLabel: '7',
  delayMinutes: 15,
  tripId: 'trip-7-morning',
  riderCount: 32,
  completedTrips: 1,
  totalTrips: 2,
);
