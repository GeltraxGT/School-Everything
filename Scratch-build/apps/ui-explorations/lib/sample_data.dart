// Canonical sample data for the UI explorations.
// Mirrors docs/ui-explorations/_shared/SAMPLE_DATA.md exactly.
// Every direction must use these values, not invent its own.
class SampleData {
  static const String schoolName = 'Greenwood High School';
  static const String academicYear = '2026-27';
  static const String term = 'Term 2';

  static const String studentName = 'Riya Singh';
  static const String studentAdmNo = 'GHS-2021-0114';
  static const String studentClass = '8-A';
  static const int studentRoll = 1;
  static const String guardianName = 'Rajesh Singh';
  static const String guardianPhone = '+91 98765 00001';

  static const double attendancePercent = 96.2;
  static const String halfYearlyTotal = '520 / 600';
  static const String halfYearlyGrade = 'A';
  static const String halfYearlyRank = '3 of 24';

  static const int feeAnnualTotal = 70500;
  static const int feePaid = 52875;
  static const int feeBalance = 17625;
  static const String feeNextDue = '10 Jan 2027';
  static const String feeLastReceipt = 'REC-2026-3310';

  static const List<(String, String, String, String, String)> timetable = [
    ('1', '08:00-08:45', 'Mathematics', 'Anita Sharma', '8-A'),
    ('2', '08:45-09:30', 'English', 'David Thomas', '8-A'),
    ('3', '09:30-10:15', 'Science', 'Farah Khan', 'Lab 2'),
    ('4', '10:30-11:15', 'Social Science', 'Rekha Menon', '8-A'),
    ('5', '11:15-12:00', 'Hindi', 'Sunita Verma', '8-A'),
    ('6', '12:00-12:45', 'Computer Science', 'Arvind Nair', 'Comp Lab 1'),
    ('7', '13:30-14:15', 'Physical Education', 'Ravi Kumar', 'Field'),
    ('8', '14:15-15:00', 'Art', 'Meena Joshi', 'Art Room'),
  ];

  static const List<(String, int)> results = [
    ('Mathematics', 92),
    ('Computer Science', 90),
    ('English', 88),
    ('Science', 85),
    ('Social Science', 84),
    ('Hindi', 81),
  ];

  static const List<(String, String, String)> notifications = [
    ('07 Dec 08:15', 'Attendance',
        'Riya present in all 6 periods yesterday.'),
    ('06 Dec 17:40', 'Fees', 'Q4 instalment of ₹17,625 due 10 Jan 2027.'),
    ('05 Dec 14:20', 'Results', 'Half Yearly report card published. Grade A.'),
    ('04 Dec 11:05', 'Transport', 'Bus Route 7 delayed by 15 minutes today.'),
  ];
}
