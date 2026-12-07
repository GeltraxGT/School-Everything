// Direction 08 — Color-Coded Academic Atlas (Flutter).
// One colour per entity, used identically on web and mobile: subjects,
// fee states, attendance states, terms. Colour is never the only signal;
// every chip and dot pairs with text. Covers all nine required flows.
import 'package:flutter/material.dart';
import '../sample_data.dart';

const _ink = Color(0xFF1A1A18);
const _paper = Color(0xFFFBFAF7);
const _soft = Color(0xFF4C4C46);
const _hairline = Color(0xFFDCD8CF);
const _accent = Color(0xFF5B4DBC);
const _paid = Color(0xFF1B7A3D);
const _partial = Color(0xFF9A6B0F);
const _overdue = Color(0xFFB3261E);

/// Subject colours: the atlas vocabulary. Must match web/styles.css.
const Map<String, Color> subjectColors = {
  'Mathematics': Color(0xFF5B4DBC),
  'English': Color(0xFF0E7C86),
  'Science': Color(0xFF2E7D32),
  'Social Science': Color(0xFF9A6B0F),
  'Hindi': Color(0xFFB51F5C),
  'Computer Science': Color(0xFF1565C0),
  'Physical Education': Color(0xFFC2500A),
  'Art': Color(0xFF8E2470),
};

ThemeData atlasTheme() {
  return ThemeData(
    fontFamily: 'Roboto',
    colorScheme: const ColorScheme.light(
      primary: _accent,
      onPrimary: _paper,
      surface: _paper,
      onSurface: _ink,
    ),
    scaffoldBackgroundColor: _paper,
    textTheme: const TextTheme(
      titleLarge: TextStyle(fontSize: 28, fontWeight: FontWeight.w700, color: _ink, letterSpacing: -0.5),
      titleMedium: TextStyle(fontSize: 17, fontWeight: FontWeight.w700, color: _ink),
      bodyMedium: TextStyle(fontSize: 15, color: _ink),
      bodySmall: TextStyle(fontSize: 13, color: _soft),
      labelSmall: TextStyle(fontSize: 11, fontWeight: FontWeight.w600, letterSpacing: 1.2, color: _soft),
    ).apply(fontFamily: 'Roboto'),
    appBarTheme: const AppBarTheme(
      backgroundColor: _paper,
      foregroundColor: _ink,
      elevation: 0,
      centerTitle: false,
      titleTextStyle: TextStyle(fontSize: 17, fontWeight: FontWeight.w700, color: _ink, fontFamily: 'Roboto'),
    ),
    dividerTheme: const DividerThemeData(color: _hairline, thickness: 1, space: 1),
  );
}

/// Pill chip with a coloured border and label.
class SubjectChip extends StatelessWidget {
  const SubjectChip(this.text, {required this.color, super.key});
  final String text;
  final Color color;
  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 9, vertical: 2),
      decoration: BoxDecoration(
        border: Border.all(color: color, width: 1.5),
        borderRadius: BorderRadius.circular(999),
      ),
      child: Text(text, style: TextStyle(fontSize: 12, fontWeight: FontWeight.w700, color: color)),
    );
  }
}

/// Coloured state dot, always paired with adjacent text.
class StateDot extends StatelessWidget {
  const StateDot(this.color, {super.key});
  final Color color;
  @override
  Widget build(BuildContext context) {
    return Container(
      width: 12,
      height: 12,
      decoration: BoxDecoration(color: color, shape: BoxShape.circle),
    );
  }
}

/// Screen shell: coloured top rule, numbered header, scrollable body.
class AtlasScreen extends StatelessWidget {
  const AtlasScreen({required this.number, required this.title, required this.child, this.accent = _accent, super.key});
  final String number;
  final String title;
  final Widget child;
  final Color accent;
  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: Text('$number — $title')),
      body: SingleChildScrollView(
        padding: const EdgeInsets.fromLTRB(16, 8, 16, 32),
        child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
          Container(height: 4, color: accent),
          const SizedBox(height: 16),
          child,
        ]),
      ),
    );
  }
}

class _KvRow extends StatelessWidget {
  const _KvRow({required this.label, required this.value, this.valueColor});
  final String label;
  final String value;
  final Color? valueColor;
  @override
  Widget build(BuildContext context) {
    return Column(
      children: [
        Padding(
          padding: const EdgeInsets.symmetric(vertical: 10),
          child: Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              SizedBox(width: 132, child: Text(label, style: Theme.of(context).textTheme.bodySmall)),
              Expanded(
                child: Text(value,
                    textAlign: TextAlign.right,
                    style: TextStyle(fontSize: 15, color: valueColor ?? _ink, fontFeatures: const [FontFeature.tabularFigures()])),
              ),
            ],
          ),
        ),
        const Divider(height: 1),
      ],
    );
  }
}

/// Flow 1: login with biometric re-entry.
class D08LoginScreen extends StatelessWidget {
  const D08LoginScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return AtlasScreen(
      number: '01',
      title: 'Login',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        Row(children: const [
          StateDot(Color(0xFF1B7A3D)),
          SizedBox(width: 6),
          StateDot(Color(0xFF5B4DBC)),
          SizedBox(width: 6),
          StateDot(Color(0xFF0E7C86)),
        ]),
        const SizedBox(height: 12),
        Text(SampleData.schoolName, style: Theme.of(context).textTheme.titleLarge),
        const Text('Main Campus · Bengaluru', style: TextStyle(color: _soft)),
        const SizedBox(height: 8),
        const SubjectChip('Term 2', color: Color(0xFF5B4DBC)),
        const SizedBox(height: 24),
        TextField(decoration: const InputDecoration(border: OutlineInputBorder(), labelText: 'Phone or email'), controller: TextEditingController(text: '+91 98765 00001')),
        const SizedBox(height: 12),
        TextField(decoration: const InputDecoration(border: OutlineInputBorder(), labelText: 'Password'), obscureText: true, controller: TextEditingController(text: 'password')),
        const SizedBox(height: 16),
        SizedBox(
          width: double.infinity,
          child: FilledButton(
            style: FilledButton.styleFrom(backgroundColor: _accent, foregroundColor: _paper, shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(8)), padding: const EdgeInsets.symmetric(vertical: 14)),
            onPressed: () {},
            child: const Text('SIGN IN', style: TextStyle(fontWeight: FontWeight.w700)),
          ),
        ),
        const SizedBox(height: 20),
        const Divider(),
        const SizedBox(height: 12),
        Text('Biometric re-entry'.toUpperCase(), style: Theme.of(context).textTheme.labelSmall),
        const SizedBox(height: 8),
        const Text('Welcome back, Rajesh Singh. Confirm with your fingerprint to reopen the parent home. No password needed for 30 days on this device.'),
        const SizedBox(height: 12),
        OutlinedButton.icon(
          onPressed: () {},
          icon: const Icon(Icons.fingerprint, color: _accent),
          label: const Text('Unlock with fingerprint', style: TextStyle(color: _ink)),
          style: OutlinedButton.styleFrom(shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(8)), padding: const EdgeInsets.symmetric(vertical: 12, horizontal: 16)),
        ),
        const SizedBox(height: 12),
        const Text('Last sign-in 07 Dec 2026, 08:42 IST. Session valid until 15:00 IST.', style: TextStyle(color: _paid)),
      ]),
    );
  }
}

/// Flow 2: student / parent home.
class D08HomeScreen extends StatelessWidget {
  const D08HomeScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return AtlasScreen(
      number: '02',
      title: 'Parent home',
      accent: const Color(0xFF5B4DBC),
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        Text('Monday 07 Dec 2026'.toUpperCase(), style: Theme.of(context).textTheme.labelSmall),
        const SizedBox(height: 6),
        Text(SampleData.studentName, style: Theme.of(context).textTheme.titleLarge),
        Text('Class ${SampleData.studentClass} · Roll ${SampleData.studentRoll} · ${SampleData.studentAdmNo}',
            style: Theme.of(context).textTheme.bodySmall),
        const SizedBox(height: 16),
        Row(children: [
          Expanded(child: _AtlasStat(label: 'Attendance', value: '${SampleData.attendancePercent}%', color: const Color(0xFF0E7C86))),
          Expanded(child: _AtlasStat(label: 'Half Yearly', value: SampleData.halfYearlyGrade, color: _paid)),
          Expanded(child: _AtlasStat(label: 'Rank', value: SampleData.halfYearlyRank, color: const Color(0xFF5B4DBC))),
        ]),
        const SizedBox(height: 16),
        Row(children: const [
          StateDot(Color(0xFF1B7A3D)),
          SizedBox(width: 6),
          Text('Present today · all 6 periods'),
        ]),
        const SizedBox(height: 8),
        Row(children: const [
          SubjectChip('P4 Social Science', color: Color(0xFF9A6B0F)),
          SizedBox(width: 8),
          Text('next · 10:30'),
        ]),
        const SizedBox(height: 8),
        Row(children: const [
          SubjectChip('Fee: ₹17,625 due 10 Jan 2027', color: Color(0xFF9A6B0F)),
        ]),
        const SizedBox(height: 8),
        Row(children: const [
          StateDot(Color(0xFF9A6B0F)),
          SizedBox(width: 6),
          Text('Bus Route 7 delayed 15 min today'),
        ]),
        const SizedBox(height: 16),
        const Divider(thickness: 2, color: _ink),
        const _KvRow(label: 'Fee balance', value: '₹17,625 due 10 Jan 2027', valueColor: _partial),
        const _KvRow(label: 'Bus Route 7', value: 'Delayed 15 min today', valueColor: _partial),
        const SizedBox(height: 16),
        Text('Notices'.toUpperCase(), style: Theme.of(context).textTheme.labelSmall),
        const SizedBox(height: 8),
        const Text('PTM on 12 Dec 2026, 10:00–13:00, Class 8-A.'),
        const SizedBox(height: 4),
        const Text('Half Yearly report card published. Grade A, rank 3 of 24.'),
      ]),
    );
  }
}

class _AtlasStat extends StatelessWidget {
  const _AtlasStat({required this.label, required this.value, required this.color});
  final String label;
  final String value;
  final Color color;
  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.all(12),
      decoration: BoxDecoration(
        border: Border(
          right: const BorderSide(color: _hairline),
          top: BorderSide(color: color, width: 4),
        ),
      ),
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        Text(label.toUpperCase(), style: Theme.of(context).textTheme.labelSmall),
        const SizedBox(height: 4),
        Text(value, style: const TextStyle(fontSize: 22, fontWeight: FontWeight.w700, fontFeatures: [FontFeature.tabularFigures()])),
      ]),
    );
  }
}

/// Flow 3: timetable, one colour per subject.
class D08TimetableScreen extends StatelessWidget {
  const D08TimetableScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return AtlasScreen(
      number: '03',
      title: 'Timetable',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        Text('Class 8-A · Monday 07 Dec 2026'.toUpperCase(), style: Theme.of(context).textTheme.labelSmall),
        const SizedBox(height: 12),
        ...SampleData.timetable.map((p) {
          final color = subjectColors[p.$3] ?? _ink;
          return Container(
            margin: const EdgeInsets.only(bottom: 8),
            padding: const EdgeInsets.all(12),
            decoration: BoxDecoration(
              border: Border(
                left: BorderSide(color: color, width: 6),
                top: const BorderSide(color: _hairline),
                right: const BorderSide(color: _hairline),
                bottom: const BorderSide(color: _hairline),
              ),
              color: Colors.white,
            ),
            child: Row(children: [
              SizedBox(width: 36, child: Text('P${p.$1}', style: const TextStyle(fontWeight: FontWeight.w700))),
              Expanded(
                child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                  Text(p.$3, style: TextStyle(fontWeight: FontWeight.w700, color: color)),
                  Text('${p.$4} · ${p.$5}', style: const TextStyle(color: _soft, fontSize: 13)),
                ]),
              ),
              Text(p.$2, style: const TextStyle(fontSize: 13, fontFeatures: [FontFeature.tabularFigures()])),
            ]),
          );
        }),
        const SizedBox(height: 8),
        const Text('Break 10:15–10:30 · Lunch 12:45–13:30 · School day 08:00–15:00.', style: TextStyle(color: _soft)),
        const SizedBox(height: 12),
        const Text('Class 9-C has no timetable published for next week yet.', style: TextStyle(color: _soft)),
      ]),
    );
  }
}

/// Flow 4: attendance with state dots and a week heat strip.
class D08AttendanceScreen extends StatelessWidget {
  const D08AttendanceScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return AtlasScreen(
      number: '04',
      title: 'Attendance',
      accent: const Color(0xFF0E7C86),
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        Text('Term 2 · Class 8-A'.toUpperCase(), style: Theme.of(context).textTheme.labelSmall),
        const SizedBox(height: 6),
        Text('${SampleData.attendancePercent}%', style: Theme.of(context).textTheme.titleLarge),
        const Text('Riya Singh · 24 students · 21 present today, 2 absent, 1 on leave.', style: TextStyle(color: _soft)),
        const SizedBox(height: 16),
        Row(children: const [
          Expanded(child: _HeatCell(day: 'Mon', value: '91.7%', color: Color(0xFF9A6B0F))),
          Expanded(child: _HeatCell(day: 'Tue', value: '95.8%', color: Color(0xFF1B7A3D))),
          Expanded(child: _HeatCell(day: 'Wed', value: '87.5%', color: Color(0xFFB3261E))),
          Expanded(child: _HeatCell(day: 'Thu', value: '95.8%', color: Color(0xFF1B7A3D))),
          Expanded(child: _HeatCell(day: 'Fri', value: '91.7%', color: Color(0xFF9A6B0F))),
          Expanded(child: _HeatCell(day: 'Sat', value: '100%', color: Color(0xFF1B7A3D))),
        ]),
        const SizedBox(height: 16),
        const Divider(thickness: 2, color: _ink),
        const _KvRow(label: 'Mon 30 Nov', value: '91.7%'),
        const _KvRow(label: 'Tue 01 Dec', value: '95.8%'),
        const _KvRow(label: 'Wed 02 Dec', value: '87.5%'),
        const _KvRow(label: 'Thu 03 Dec', value: '95.8%'),
        const _KvRow(label: 'Fri 04 Dec', value: '91.7%'),
        const _KvRow(label: 'Sat 05 Dec', value: '100% (half day)'),
        const SizedBox(height: 12),
        const Text('Period 3 sync in progress — last confirmed copy shown.', style: TextStyle(color: _soft)),
      ]),
    );
  }
}

class _HeatCell extends StatelessWidget {
  const _HeatCell({required this.day, required this.value, required this.color});
  final String day;
  final String value;
  final Color color;
  @override
  Widget build(BuildContext context) {
    return Container(
      margin: const EdgeInsets.only(right: 4),
      padding: const EdgeInsets.symmetric(vertical: 10),
      color: color,
      child: Column(children: [
        Text(day, style: const TextStyle(color: Colors.white, fontSize: 12)),
        Text(value, style: const TextStyle(color: Colors.white, fontWeight: FontWeight.w700, fontSize: 13)),
      ]),
    );
  }
}

/// Flow 5: results with subject-coloured bars.
class D08ResultsScreen extends StatelessWidget {
  const D08ResultsScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return AtlasScreen(
      number: '05',
      title: 'Results',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        Row(children: const [
          Text('Half Yearly · '),
          SubjectChip('Term 1', color: Color(0xFF1565C0)),
        ]),
        const SizedBox(height: 6),
        Text(SampleData.halfYearlyTotal, style: Theme.of(context).textTheme.titleLarge),
        Text('86.7% · Grade ${SampleData.halfYearlyGrade} · Rank ${SampleData.halfYearlyRank}', style: Theme.of(context).textTheme.bodyMedium),
        const SizedBox(height: 16),
        const Divider(thickness: 2, color: _ink),
        ...SampleData.results.map((r) {
          final color = subjectColors[r.$1] ?? _ink;
          return Padding(
            padding: const EdgeInsets.symmetric(vertical: 6),
            child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
              Row(children: [
                Expanded(child: Text(r.$1, style: const TextStyle(fontWeight: FontWeight.w600))),
                Text('${r.$2} / 100', style: const TextStyle(fontFeatures: [FontFeature.tabularFigures()])),
              ]),
              const SizedBox(height: 4),
              LinearProgressIndicator(value: r.$2 / 100, backgroundColor: _hairline, valueColor: AlwaysStoppedAnimation<Color>(color), minHeight: 8),
            ]),
          );
        }),
        const SizedBox(height: 12),
        const Text('No library fines for Riya Singh — 0 overdue books.', style: TextStyle(color: _soft)),
      ]),
    );
  }
}

/// Flow 6: fee status with the same three state chips as the web.
class D08FeesScreen extends StatelessWidget {
  const D08FeesScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return AtlasScreen(
      number: '06',
      title: 'Fees',
      accent: _paid,
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        Text('Academic year 2026-27 · Annual total ₹70,500'.toUpperCase(), style: Theme.of(context).textTheme.labelSmall),
        const SizedBox(height: 6),
        Text('₹${SampleData.feeBalance}', style: Theme.of(context).textTheme.titleLarge),
        const Text('Balance due · Q4 · due 10 Jan 2027', style: TextStyle(color: _soft)),
        const SizedBox(height: 12),
        const SubjectChip('On track — no overdue instalment', color: _paid),
        const SizedBox(height: 16),
        const Divider(thickness: 2, color: _ink),
        const _FeeRow(label: 'Q1 · 05 Apr 2026', value: '₹17,625 paid · UPI · REC-2026-1042', state: _paid, stateText: 'Paid'),
        const _FeeRow(label: 'Q2 · 08 Jul 2026', value: '₹17,625 paid · UPI · REC-2026-2088', state: _paid, stateText: 'Paid'),
        const _FeeRow(label: 'Q3 · 06 Oct 2026', value: '₹17,625 paid · Card · REC-2026-3310', state: _paid, stateText: 'Paid'),
        const _FeeRow(label: 'Q4 · due 10 Jan 2027', value: '₹17,625 unpaid', state: _partial, stateText: 'Due'),
        const SizedBox(height: 12),
        const Text('Q3 payment confirmed — receipt REC-2026-3310 issued.', style: TextStyle(color: _paid)),
        const SizedBox(height: 4),
        const Text('A payment attempt on 05 Dec failed (gateway timeout). No money debited; the retry succeeded.', style: TextStyle(color: _overdue)),
        const SizedBox(height: 16),
        SizedBox(
          width: double.infinity,
          child: FilledButton(
            style: FilledButton.styleFrom(backgroundColor: _accent, foregroundColor: _paper, shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(8)), padding: const EdgeInsets.symmetric(vertical: 14)),
            onPressed: () {},
            child: const Text('PAY Q4 · ₹17,625', style: TextStyle(fontWeight: FontWeight.w700)),
          ),
        ),
      ]),
    );
  }
}

class _FeeRow extends StatelessWidget {
  const _FeeRow({required this.label, required this.value, required this.state, required this.stateText});
  final String label;
  final String value;
  final Color state;
  final String stateText;
  @override
  Widget build(BuildContext context) {
    return Column(
      children: [
        Padding(
          padding: const EdgeInsets.symmetric(vertical: 10),
          child: Row(children: [
            StateDot(state),
            const SizedBox(width: 8),
            Expanded(
              child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                Text(label, style: Theme.of(context).textTheme.bodySmall),
                Text(value, style: const TextStyle(fontSize: 14, fontFeatures: [FontFeature.tabularFigures()])),
              ]),
            ),
            SubjectChip(stateText, color: state),
          ]),
        ),
        const Divider(height: 1),
      ],
    );
  }
}

/// Flow 7: notifications, one chip per category colour.
class D08NotificationsScreen extends StatelessWidget {
  const D08NotificationsScreen({super.key});
  @override
  Widget build(BuildContext context) {
    const categoryColors = {
      'Attendance': Color(0xFF0E7C86),
      'Fees': Color(0xFF1B7A3D),
      'Results': Color(0xFF5B4DBC),
      'Transport': Color(0xFFC2500A),
    };
    return AtlasScreen(
      number: '07',
      title: 'Notifications',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: SampleData.notifications
            .map((n) => Padding(
                  padding: const EdgeInsets.only(bottom: 12),
                  child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                    Row(children: [
                      SubjectChip(n.$2, color: categoryColors[n.$2] ?? _ink),
                      const SizedBox(width: 8),
                      Text(n.$1, style: Theme.of(context).textTheme.bodySmall),
                    ]),
                    const SizedBox(height: 4),
                    Text(n.$3),
                    const SizedBox(height: 12),
                    const Divider(height: 1),
                  ]),
                ))
            .toList(),
      ),
    );
  }
}

/// Flow 8: chat, subject-coloured teacher chip.
class D08ChatScreen extends StatelessWidget {
  const D08ChatScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return AtlasScreen(
      number: '08',
      title: 'Chat — Anita Sharma',
      accent: const Color(0xFF5B4DBC),
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        Row(children: const [
          SubjectChip('Mathematics', color: Color(0xFF5B4DBC)),
          SizedBox(width: 8),
          Text('Class Teacher · 8-A', style: TextStyle(color: _soft)),
        ]),
        const SizedBox(height: 12),
        _chatBubble('Riya did very well in the maths quiz today, 19/20.', '06 Dec 16:32 · Read', false),
        _chatBubble('Thank you! We will revise fractions this weekend.', '06 Dec 18:05 · Read', true),
        const SizedBox(height: 12),
        const Divider(),
        const SizedBox(height: 8),
        const Text('1 unread message from the school office, 07 Dec 07:50: “PTM on 12 Dec 2026, 10:00–13:00, Class 8-A.”', style: TextStyle(color: _soft)),
        const SizedBox(height: 12),
        const Text('Offline: messages queue and send when the network returns.', style: TextStyle(color: _partial)),
      ]),
    );
  }

  Widget _chatBubble(String text, String meta, bool mine) {
    return Align(
      alignment: mine ? Alignment.centerRight : Alignment.centerLeft,
      child: Container(
        constraints: const BoxConstraints(maxWidth: 280),
        margin: const EdgeInsets.only(bottom: 10),
        padding: const EdgeInsets.all(12),
        decoration: BoxDecoration(
          color: mine ? _ink : Colors.white,
          border: Border.all(color: _ink),
          borderRadius: BorderRadius.circular(8),
        ),
        child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
          Text(text, style: TextStyle(color: mine ? _paper : _ink)),
          const SizedBox(height: 4),
          Text(meta, style: TextStyle(fontSize: 11, color: mine ? const Color(0xFFCCCCCC) : _soft)),
        ]),
      ),
    );
  }
}

/// Flow 9: profile / security settings.
class D08ProfileScreen extends StatelessWidget {
  const D08ProfileScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return AtlasScreen(
      number: '09',
      title: 'Profile & security',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        Text(SampleData.guardianName, style: Theme.of(context).textTheme.titleLarge),
        Text('Parent of ${SampleData.studentName} · ${SampleData.guardianPhone}', style: Theme.of(context).textTheme.bodySmall),
        const SizedBox(height: 16),
        const Divider(thickness: 2, color: _ink),
        const _KvRow(label: 'Biometric unlock', value: 'On · fingerprint'),
        const _KvRow(label: 'Session timeout', value: '30 days on this device'),
        const _KvRow(label: 'Notifications', value: 'Attendance, fees, results'),
        const _KvRow(label: 'Language', value: 'English'),
        const SizedBox(height: 12),
        const Text('A parent account cannot open the admin audit log. Admin role required.', style: TextStyle(color: _overdue)),
        const SizedBox(height: 16),
        SizedBox(
          width: double.infinity,
          child: OutlinedButton(
            onPressed: () {},
            style: OutlinedButton.styleFrom(shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(8)), padding: const EdgeInsets.symmetric(vertical: 14)),
            child: const Text('SIGN OUT', style: TextStyle(color: _ink, fontWeight: FontWeight.w700)),
          ),
        ),
      ]),
    );
  }
}

/// All nine flows, in order, for the direction index.
const List<({String label, WidgetBuilder build})> d08Flows = [
  (label: '01 Login / biometric', build: _login),
  (label: '02 Parent home', build: _home),
  (label: '03 Timetable', build: _timetable),
  (label: '04 Attendance', build: _attendance),
  (label: '05 Results', build: _results),
  (label: '06 Fees', build: _fees),
  (label: '07 Notifications', build: _notifications),
  (label: '08 Chat', build: _chat),
  (label: '09 Profile & security', build: _profile),
];

Widget _login(BuildContext c) => const D08LoginScreen();
Widget _home(BuildContext c) => const D08HomeScreen();
Widget _timetable(BuildContext c) => const D08TimetableScreen();
Widget _attendance(BuildContext c) => const D08AttendanceScreen();
Widget _results(BuildContext c) => const D08ResultsScreen();
Widget _fees(BuildContext c) => const D08FeesScreen();
Widget _notifications(BuildContext c) => const D08NotificationsScreen();
Widget _chat(BuildContext c) => const D08ChatScreen();
Widget _profile(BuildContext c) => const D08ProfileScreen();
