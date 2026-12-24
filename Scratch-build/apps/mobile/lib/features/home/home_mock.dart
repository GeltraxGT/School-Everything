// ponytail: demo data for the parent Home. The API has no homework,
// grades-by-subject, tests, circulars or events reads yet; swap each
// list for its repository call when those endpoints land.

/// Which subject colour token a row uses.
enum Subject { maths, science, english, hindi, social, cs, art, pe }

class Period {
  const Period(
    this.start,
    this.end,
    this.subject,
    this.name,
    this.teacher,
    this.room,
  );
  final String start, end, name, teacher, room;
  final Subject subject;
}

class Homework {
  const Homework(
    this.subject,
    this.name,
    this.title,
    this.due, {
    this.done = false,
  });
  final Subject subject;
  final String name, title, due;
  final bool done;
}

class Grade {
  const Grade(this.subject, this.name, this.grade, this.trend);
  final Subject subject;
  final String name, grade;

  /// -1 down, 0 flat, 1 up versus last term.
  final int trend;
}

class TestResult {
  const TestResult(
    this.subject,
    this.title,
    this.date,
    this.score,
    this.outOf,
    this.classAvg,
  );
  final Subject subject;
  final String title, date;
  final double score, outOf, classAvg;
}

class Circular {
  const Circular(
    this.title,
    this.date, {
    this.unread = false,
    this.attachment = false,
  });
  final String title, date;
  final bool unread, attachment;
}

class SchoolEvent {
  const SchoolEvent(this.day, this.month, this.title, this.time);
  final String day, month, title, time;
}

class FeeDue {
  const FeeDue(this.amountMinor, this.due, this.label);
  final int amountMinor;
  final String due, label;
}

class ChildMock {
  const ChildMock({
    required this.className,
    required this.attendance,
    required this.today,
    required this.homework,
    required this.grades,
    required this.tests,
    required this.fee,
  });
  final String className;
  final double attendance;
  final List<Period> today;
  final List<Homework> homework;
  final List<Grade> grades;
  final List<TestResult> tests;
  final FeeDue? fee;
}

const _aarav = ChildMock(
  className: 'Class 7-A · Roll 12',
  attendance: 92,
  today: [
    Period(
      '08:30',
      '09:15',
      Subject.maths,
      'Mathematics',
      'Mrs. Rao',
      'Room 204',
    ),
    Period(
      '09:15',
      '10:00',
      Subject.english,
      'English',
      'Mr. Thomas',
      'Room 204',
    ),
    Period('10:20', '11:05', Subject.science, 'Science', 'Dr. Iyer', 'Lab 2'),
    Period('11:05', '11:50', Subject.hindi, 'Hindi', 'Mrs. Verma', 'Room 204'),
    Period('12:30', '13:15', Subject.pe, 'Physical Ed.', 'Mr. Singh', 'Ground'),
  ],
  homework: [
    Homework(
      Subject.maths,
      'Maths',
      'Exercise 6.2, questions 1–14',
      'Tomorrow',
    ),
    Homework(
      Subject.science,
      'Science',
      'Draw and label a plant cell',
      'Mon, 14 Dec',
    ),
    Homework(
      Subject.english,
      'English',
      'Read chapter 5, write a summary',
      'Wed, 16 Dec',
    ),
    Homework(
      Subject.hindi,
      'Hindi',
      'Poem recitation practice',
      'Done',
      done: true,
    ),
  ],
  grades: [
    Grade(Subject.maths, 'Maths', 'A', 1),
    Grade(Subject.science, 'Science', 'A+', 1),
    Grade(Subject.english, 'English', 'B+', 0),
    Grade(Subject.hindi, 'Hindi', 'B', -1),
    Grade(Subject.social, 'Social', 'A', 0),
    Grade(Subject.cs, 'Computers', 'A+', 1),
  ],
  tests: [
    TestResult(Subject.maths, 'Unit test 4 · Algebra', '8 Dec', 18, 20, 14.6),
    TestResult(Subject.science, 'Weekly quiz · Cells', '5 Dec', 9, 10, 7.2),
    TestResult(Subject.english, 'Grammar test', '2 Dec', 31, 40, 29.5),
  ],
  fee: FeeDue(320000, '18 Dec', 'Term 2 tuition'),
);

const _diya = ChildMock(
  className: 'Class 4-B · Roll 7',
  attendance: 98,
  today: [
    Period(
      '08:30',
      '09:10',
      Subject.english,
      'English',
      'Ms. D\'Souza',
      'Room 112',
    ),
    Period(
      '09:10',
      '09:50',
      Subject.maths,
      'Mathematics',
      'Mr. Khan',
      'Room 112',
    ),
    Period(
      '10:10',
      '10:50',
      Subject.art,
      'Art & Craft',
      'Mrs. Bose',
      'Art room',
    ),
    Period('10:50', '11:30', Subject.science, 'EVS', 'Ms. Nair', 'Room 112'),
  ],
  homework: [
    Homework(Subject.maths, 'Maths', 'Tables of 7 and 8', 'Tomorrow'),
    Homework(
      Subject.art,
      'Art',
      'Bring coloured paper and glue',
      'Mon, 14 Dec',
    ),
    Homework(Subject.english, 'English', 'Spelling list 9', 'Done', done: true),
  ],
  grades: [
    Grade(Subject.english, 'English', 'A+', 1),
    Grade(Subject.maths, 'Maths', 'A', 0),
    Grade(Subject.science, 'EVS', 'A', 1),
    Grade(Subject.hindi, 'Hindi', 'B+', 1),
    Grade(Subject.art, 'Art', 'A+', 0),
    Grade(Subject.pe, 'Sports', 'A', 0),
  ],
  tests: [
    TestResult(Subject.english, 'Spelling bee round 2', '9 Dec', 19, 20, 15.1),
    TestResult(Subject.maths, 'Mental maths', '4 Dec', 23, 25, 19.8),
  ],
  fee: FeeDue(180000, '18 Dec', 'Term 2 tuition'),
);

/// Mock for the n-th child, cycling for families with more than two.
ChildMock mockForChild(int index) => index.isEven ? _aarav : _diya;

const circulars = [
  Circular(
    'Winter break: school closed 24 Dec – 2 Jan',
    '10 Dec',
    unread: true,
    attachment: true,
  ),
  Circular('Revised bus timings from Monday', '8 Dec', unread: true),
  Circular('Term 2 exam datesheet', '3 Dec', attachment: true),
  Circular('Parent–teacher meeting slots open', '1 Dec'),
];

const events = [
  SchoolEvent('14', 'Dec', 'Parent–teacher meeting', '9:00 AM'),
  SchoolEvent('19', 'Dec', 'Annual sports day', '8:00 AM'),
  SchoolEvent('22', 'Dec', 'Christmas carnival', '11:00 AM'),
  SchoolEvent('05', 'Jan', 'Term 2 exams begin', 'All day'),
];
