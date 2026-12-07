// Direction 03 — Neo-Brutalist Campus (Flutter).
// Thick black borders, hard shadows, loud flat colours, uppercase
// heavy type, chunky 48px targets. Covers all nine required flows.
import 'package:flutter/material.dart';
import '../sample_data.dart';

const _ink = Color(0xFF111111);
const _paper = Color(0xFFFFF6E5);
const _panel = Color(0xFFFFFFFF);
const _yellow = Color(0xFFFFD400);
const _pink = Color(0xFFFF90E8);
const _blue = Color(0xFF7DF9FF);
const _green = Color(0xFF7BFF9E);
const _warn = Color(0xFF8A5A00);
const _red = Color(0xFFFF6B5E);

ThemeData brutalistTheme() {
  return ThemeData(
    fontFamily: 'Roboto',
    colorScheme: const ColorScheme.light(
      primary: _pink,
      onPrimary: _ink,
      surface: _paper,
      onSurface: _ink,
    ),
    scaffoldBackgroundColor: _paper,
    textTheme: const TextTheme(
      titleLarge: TextStyle(fontSize: 30, fontWeight: FontWeight.w900, color: _ink, letterSpacing: -0.5),
      titleMedium: TextStyle(fontSize: 18, fontWeight: FontWeight.w900, color: _ink),
      bodyMedium: TextStyle(fontSize: 16, color: _ink, fontWeight: FontWeight.w500),
      bodySmall: TextStyle(fontSize: 13, color: _ink, fontWeight: FontWeight.w700),
      labelSmall: TextStyle(fontSize: 12, fontWeight: FontWeight.w900, letterSpacing: 1.0, color: _ink),
    ).apply(fontFamily: 'Roboto'),
    appBarTheme: const AppBarTheme(
      backgroundColor: _yellow,
      foregroundColor: _ink,
      elevation: 0,
      centerTitle: false,
      titleTextStyle: TextStyle(fontSize: 17, fontWeight: FontWeight.w900, color: _ink, fontFamily: 'Roboto'),
    ),
    dividerTheme: const DividerThemeData(color: _ink, thickness: 3, space: 1),
  );
}

/// Hard shadow used by every brutalist surface.
const List<BoxShadow> _hardShadow = [
  BoxShadow(color: _ink, offset: Offset(5, 5)),
];

/// Thick-bordered box with a hard shadow.
class BrutalBox extends StatelessWidget {
  const BrutalBox({required this.child, required this.color, this.padding, super.key});
  final Widget child;
  final Color color;
  final EdgeInsetsGeometry? padding;
  @override
  Widget build(BuildContext context) {
    return Container(
      padding: padding ?? const EdgeInsets.all(16),
      decoration: BoxDecoration(
        color: color,
        border: Border.all(color: _ink, width: 3),
        boxShadow: _hardShadow,
      ),
      child: child,
    );
  }
}

/// Uppercase heavy label.
class BrutalLabel extends StatelessWidget {
  const BrutalLabel(this.text, {super.key});
  final String text;
  @override
  Widget build(BuildContext context) {
    return Text(text.toUpperCase(), style: Theme.of(context).textTheme.labelSmall);
  }
}

/// One brutalist row: bold label left, bold value right, thick rule below.
class BrutalRow extends StatelessWidget {
  const BrutalRow({required this.label, required this.value, this.valueColor, super.key});
  final String label;
  final String value;
  final Color? valueColor;
  @override
  Widget build(BuildContext context) {
    return Column(
      children: [
        Padding(
          padding: const EdgeInsets.symmetric(vertical: 12),
          child: Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              SizedBox(width: 132, child: Text(label.toUpperCase(), style: const TextStyle(fontSize: 13, fontWeight: FontWeight.w700))),
              Expanded(
                child: Text(value,
                    textAlign: TextAlign.right,
                    style: TextStyle(fontSize: 16, fontWeight: FontWeight.w700, color: valueColor ?? _ink, fontFeatures: const [FontFeature.tabularFigures()])),
              ),
            ],
          ),
        ),
        Container(height: 2, color: _ink),
      ],
    );
  }
}

/// Screen shell: yellow app bar title, chunky header box, scrollable body.
class BrutalScreen extends StatelessWidget {
  const BrutalScreen({required this.title, required this.child, super.key});
  final String title;
  final Widget child;
  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: Text(title.toUpperCase())),
      body: SingleChildScrollView(
        padding: const EdgeInsets.fromLTRB(16, 16, 16, 40),
        child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
          BrutalBox(
            color: _yellow,
            child: Text(title.toUpperCase(), style: Theme.of(context).textTheme.titleLarge),
          ),
          const SizedBox(height: 20),
          child,
        ]),
      ),
    );
  }
}

/// A loud colour-block stat: label, huge number, sub-line.
class BrutalStat extends StatelessWidget {
  const BrutalStat({required this.label, required this.value, required this.sub, required this.color, super.key});
  final String label;
  final String value;
  final String sub;
  final Color color;
  @override
  Widget build(BuildContext context) {
    return BrutalBox(
      color: color,
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        Text(label.toUpperCase(), style: const TextStyle(fontSize: 12, fontWeight: FontWeight.w900)),
        const SizedBox(height: 6),
        Text(value,
            style: const TextStyle(fontSize: 32, fontWeight: FontWeight.w900, color: _ink, fontFeatures: [FontFeature.tabularFigures()])),
        const SizedBox(height: 4),
        Text(sub, style: const TextStyle(fontSize: 13, fontWeight: FontWeight.w700)),
      ]),
    );
  }
}

/// Flow 1: login with biometric re-entry.
class D03LoginScreen extends StatelessWidget {
  const D03LoginScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return BrutalScreen(
      title: 'Log in. Get in.',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        const Text('GHS!', style: TextStyle(fontSize: 56, fontWeight: FontWeight.w900, letterSpacing: -2)),
        Text(SampleData.schoolName.toUpperCase(), style: Theme.of(context).textTheme.titleMedium),
        const Text('Main Campus · Bengaluru · 2026–27 · Term 2', style: TextStyle(fontWeight: FontWeight.w700)),
        const SizedBox(height: 20),
        const BrutalLabel('Parent account'),
        const SizedBox(height: 10),
        TextField(decoration: const InputDecoration(border: OutlineInputBorder(borderSide: BorderSide(width: 3)), labelText: 'PHONE OR EMAIL'), controller: TextEditingController(text: '+91 98765 00001')),
        const SizedBox(height: 14),
        TextField(decoration: const InputDecoration(border: OutlineInputBorder(borderSide: BorderSide(width: 3)), labelText: 'PASSWORD'), obscureText: true, controller: TextEditingController(text: 'password')),
        const SizedBox(height: 18),
        SizedBox(
          width: double.infinity,
          child: FilledButton(
            style: FilledButton.styleFrom(backgroundColor: _pink, foregroundColor: _ink, side: const BorderSide(color: _ink, width: 3), shape: const RoundedRectangleBorder(), padding: const EdgeInsets.symmetric(vertical: 16), shadowColor: _ink, elevation: 5),
            onPressed: () {},
            child: const Text('SIGN IN →', style: TextStyle(fontWeight: FontWeight.w900, fontSize: 17)),
          ),
        ),
        const SizedBox(height: 24),
        const BrutalLabel('Biometric re-entry'),
        const SizedBox(height: 10),
        const Text('Welcome back, Rajesh Singh. Confirm with your fingerprint to reopen the parent home. No password needed for 30 days on this device.'),
        const SizedBox(height: 14),
        OutlinedButton.icon(
          onPressed: () {},
          icon: const Icon(Icons.fingerprint, color: _ink),
          label: const Text('UNLOCK WITH FINGERPRINT', style: TextStyle(color: _ink, fontWeight: FontWeight.w900)),
          style: OutlinedButton.styleFrom(side: const BorderSide(color: _ink, width: 3), backgroundColor: _blue, shape: const RoundedRectangleBorder(), padding: const EdgeInsets.symmetric(vertical: 14, horizontal: 18), shadowColor: _ink, elevation: 5),
        ),
        const SizedBox(height: 16),
        const BrutalBox(
          color: _green,
          child: Text('✓ LAST SIGN-IN 07 DEC 2026, 08:42 IST. SESSION VALID UNTIL 15:00 IST.', style: TextStyle(fontWeight: FontWeight.w900)),
        ),
      ]),
    );
  }
}

/// Flow 2: student / parent home.
class D03HomeScreen extends StatelessWidget {
  const D03HomeScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return BrutalScreen(
      title: 'Riya Singh',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        Text('CLASS ${SampleData.studentClass} · ROLL ${SampleData.studentRoll} · ${SampleData.studentAdmNo}',
            style: const TextStyle(fontWeight: FontWeight.w900, fontSize: 13)),
        const SizedBox(height: 20),
        const BrutalStat(label: 'Attendance · Term 2', value: '96.2%', sub: 'Riya Singh · 24 students in 8-A', color: _green),
        const SizedBox(height: 16),
        Row(children: const [
          Expanded(child: BrutalStat(label: 'Half Yearly', value: 'A', sub: '520 / 600 · 86.7%', color: _blue)),
          SizedBox(width: 16),
          Expanded(child: BrutalStat(label: 'Rank', value: '3 of 24', sub: 'Class 8-A', color: _yellow)),
        ]),
        const SizedBox(height: 20),
        const BrutalRow(label: 'Today', value: 'Present · all 6 periods'),
        const BrutalRow(label: 'Next period', value: 'P4 Social Science · 10:30'),
        const BrutalRow(label: 'Fee balance', value: '₹17,625 due 10 Jan 2027', valueColor: _warn),
        const BrutalRow(label: 'Bus Route 7', value: 'Delayed 15 min today', valueColor: _warn),
        const SizedBox(height: 20),
        const BrutalLabel('Notices'),
        const SizedBox(height: 10),
        const Text('PTM on 12 Dec 2026, 10:00–13:00, Class 8-A.'),
        const SizedBox(height: 6),
        const Text('Half Yearly report card published. Grade A, rank 3 of 24.'),
      ]),
    );
  }
}

/// Flow 3: timetable.
class D03TimetableScreen extends StatelessWidget {
  const D03TimetableScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return BrutalScreen(
      title: 'Monday timetable',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        const Text('CLASS 8-A · MONDAY 07 DEC 2026', style: TextStyle(fontWeight: FontWeight.w900, fontSize: 13)),
        const SizedBox(height: 16),
        ...SampleData.timetable.map((p) => BrutalRow(
              label: 'P${p.$1} · ${p.$2}',
              value: '${p.$3} — ${p.$4} (${p.$5})',
            )),
        const SizedBox(height: 16),
        const Text('BREAK 10:15–10:30 · LUNCH 12:45–13:30 · SCHOOL DAY 08:00–15:00.', style: TextStyle(fontWeight: FontWeight.w700)),
        const SizedBox(height: 14),
        const BrutalBox(
          color: _yellow,
          child: Text('○ CLASS 9-C HAS NO TIMETABLE PUBLISHED FOR NEXT WEEK YET.', style: TextStyle(fontWeight: FontWeight.w900)),
        ),
      ]),
    );
  }
}

/// Flow 4: attendance.
class D03AttendanceScreen extends StatelessWidget {
  const D03AttendanceScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return BrutalScreen(
      title: 'Who was here',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        const BrutalStat(label: 'Attendance · Riya Singh', value: '96.2%', sub: '24 students · 21 present today, 2 absent, 1 on leave', color: _green),
        const SizedBox(height: 20),
        const BrutalRow(label: 'Mon 30 Nov', value: '91.7%'),
        const BrutalRow(label: 'Tue 01 Dec', value: '95.8%'),
        const BrutalRow(label: 'Wed 02 Dec', value: '87.5%'),
        const BrutalRow(label: 'Thu 03 Dec', value: '95.8%'),
        const BrutalRow(label: 'Fri 04 Dec', value: '91.7%'),
        const BrutalRow(label: 'Sat 05 Dec', value: '100% (half day)'),
        const SizedBox(height: 16),
        const BrutalBox(
          color: _blue,
          child: Text('⟳ PERIOD 3 SYNC IN PROGRESS — LAST CONFIRMED COPY SHOWN.', style: TextStyle(fontWeight: FontWeight.w900)),
        ),
      ]),
    );
  }
}

/// Flow 5: results.
class D03ResultsScreen extends StatelessWidget {
  const D03ResultsScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return BrutalScreen(
      title: 'Results',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        const BrutalStat(label: 'Total · Half Yearly Term 1', value: '520 / 600', sub: '86.7% · Grade A · Rank 3 of 24', color: _pink),
        const SizedBox(height: 20),
        ...SampleData.results.map((r) => BrutalRow(label: r.$1, value: '${r.$2} / 100')),
        const SizedBox(height: 16),
        const BrutalBox(
          color: _yellow,
          child: Text('○ NO LIBRARY FINES FOR RIYA SINGH — 0 OVERDUE BOOKS.', style: TextStyle(fontWeight: FontWeight.w900)),
        ),
      ]),
    );
  }
}

/// Flow 6: fee status.
class D03FeesScreen extends StatelessWidget {
  const D03FeesScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return BrutalScreen(
      title: 'Fees',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        const BrutalStat(label: 'Balance due · Q4', value: '₹17,625', sub: 'Due 10 Jan 2027 · on track, no overdue instalment', color: _yellow),
        const SizedBox(height: 20),
        const BrutalRow(label: 'Q1 · 05 Apr 2026', value: '₹17,625 paid · UPI · REC-2026-1042'),
        const BrutalRow(label: 'Q2 · 08 Jul 2026', value: '₹17,625 paid · UPI · REC-2026-2088'),
        const BrutalRow(label: 'Q3 · 06 Oct 2026', value: '₹17,625 paid · Card · REC-2026-3310'),
        const BrutalRow(label: 'Q4 · due 10 Jan 2027', value: '₹17,625 unpaid', valueColor: _warn),
        const SizedBox(height: 16),
        const BrutalBox(
          color: _green,
          child: Text('✓ Q3 PAYMENT CONFIRMED — RECEIPT REC-2026-3310 ISSUED.', style: TextStyle(fontWeight: FontWeight.w900)),
        ),
        const SizedBox(height: 12),
        const BrutalBox(
          color: _red,
          child: Text('✕ A PAYMENT ATTEMPT ON 05 DEC FAILED (GATEWAY TIMEOUT). NO MONEY DEBITED; THE RETRY SUCCEEDED.', style: TextStyle(fontWeight: FontWeight.w900)),
        ),
        const SizedBox(height: 20),
        SizedBox(
          width: double.infinity,
          child: FilledButton(
            style: FilledButton.styleFrom(backgroundColor: _pink, foregroundColor: _ink, side: const BorderSide(color: _ink, width: 3), shape: const RoundedRectangleBorder(), padding: const EdgeInsets.symmetric(vertical: 16), shadowColor: _ink, elevation: 5),
            onPressed: () {},
            child: const Text('PAY Q4 · ₹17,625', style: TextStyle(fontWeight: FontWeight.w900, fontSize: 17)),
          ),
        ),
      ]),
    );
  }
}

/// Flow 7: notifications.
class D03NotificationsScreen extends StatelessWidget {
  const D03NotificationsScreen({super.key});
  @override
  Widget build(BuildContext context) {
    final colors = [_yellow, _pink, _blue, _green];
    return BrutalScreen(
      title: 'Notices',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: SampleData.notifications.indexed
            .map((e) => Padding(
                  padding: const EdgeInsets.only(bottom: 16),
                  child: BrutalBox(
                    color: colors[e.$1 % colors.length],
                    child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                      BrutalLabel('${e.$2.$1} · ${e.$2.$2}'),
                      const SizedBox(height: 6),
                      Text(e.$2.$3, style: const TextStyle(fontSize: 16, fontWeight: FontWeight.w700)),
                    ]),
                  ),
                ))
            .toList(),
      ),
    );
  }
}

/// Flow 8: chat.
class D03ChatScreen extends StatelessWidget {
  const D03ChatScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return BrutalScreen(
      title: 'Anita Sharma',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        const Text('CLASS TEACHER · 8-A', style: TextStyle(fontWeight: FontWeight.w900, fontSize: 13)),
        const SizedBox(height: 16),
        _chatBubble('Riya did very well in the maths quiz today, 19/20.', '06 Dec 16:32 · Read', false),
        _chatBubble('Thank you! We will revise fractions this weekend.', '06 Dec 18:05 · Read', true),
        const SizedBox(height: 16),
        const BrutalBox(
          color: _yellow,
          child: Text('○ 1 UNREAD MESSAGE FROM THE SCHOOL OFFICE, 07 DEC 07:50: “PTM ON 12 DEC 2026, 10:00–13:00, CLASS 8-A.”', style: TextStyle(fontWeight: FontWeight.w900)),
        ),
        const SizedBox(height: 12),
        const BrutalBox(
          color: _blue,
          child: Text('◐ OFFLINE: MESSAGES QUEUE AND SEND WHEN THE NETWORK RETURNS.', style: TextStyle(fontWeight: FontWeight.w900)),
        ),
      ]),
    );
  }

  Widget _chatBubble(String text, String meta, bool mine) {
    return Align(
      alignment: mine ? Alignment.centerRight : Alignment.centerLeft,
      child: Container(
        constraints: const BoxConstraints(maxWidth: 280),
        margin: const EdgeInsets.only(bottom: 14),
        padding: const EdgeInsets.all(14),
        decoration: BoxDecoration(
          color: mine ? _ink : _panel,
          border: Border.all(color: _ink, width: 3),
          boxShadow: const [BoxShadow(color: _ink, offset: Offset(4, 4))],
        ),
        child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
          Text(text, style: TextStyle(fontSize: 16, fontWeight: FontWeight.w700, color: mine ? _paper : _ink)),
          const SizedBox(height: 6),
          Text(meta, style: TextStyle(fontSize: 12, fontWeight: FontWeight.w700, color: mine ? const Color(0xFFCCCCCC) : _ink)),
        ]),
      ),
    );
  }
}

/// Flow 9: profile / security settings.
class D03ProfileScreen extends StatelessWidget {
  const D03ProfileScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return BrutalScreen(
      title: 'Rajesh Singh',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        Text('PARENT OF ${SampleData.studentName.toUpperCase()} · ${SampleData.guardianPhone}', style: const TextStyle(fontWeight: FontWeight.w900, fontSize: 13)),
        const SizedBox(height: 20),
        const BrutalRow(label: 'Biometric unlock', value: 'On · fingerprint'),
        const BrutalRow(label: 'Session timeout', value: '30 days on this device'),
        const BrutalRow(label: 'Notifications', value: 'Attendance, fees, results'),
        const BrutalRow(label: 'Language', value: 'English'),
        const SizedBox(height: 16),
        const BrutalBox(
          color: _red,
          child: Text('⊘ A PARENT ACCOUNT CANNOT OPEN THE ADMIN AUDIT LOG. ADMIN ROLE REQUIRED.', style: TextStyle(fontWeight: FontWeight.w900)),
        ),
        const SizedBox(height: 20),
        SizedBox(
          width: double.infinity,
          child: OutlinedButton(
            onPressed: () {},
            style: OutlinedButton.styleFrom(side: const BorderSide(color: _ink, width: 3), shape: const RoundedRectangleBorder(), padding: const EdgeInsets.symmetric(vertical: 16), shadowColor: _ink, elevation: 5),
            child: const Text('SIGN OUT', style: TextStyle(color: _ink, fontWeight: FontWeight.w900, fontSize: 16)),
          ),
        ),
      ]),
    );
  }
}

/// All nine flows, in order, for the direction index.
const List<({String label, WidgetBuilder build})> d03Flows = [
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

Widget _login(BuildContext c) => const D03LoginScreen();
Widget _home(BuildContext c) => const D03HomeScreen();
Widget _timetable(BuildContext c) => const D03TimetableScreen();
Widget _attendance(BuildContext c) => const D03AttendanceScreen();
Widget _results(BuildContext c) => const D03ResultsScreen();
Widget _fees(BuildContext c) => const D03FeesScreen();
Widget _notifications(BuildContext c) => const D03NotificationsScreen();
Widget _chat(BuildContext c) => const D03ChatScreen();
Widget _profile(BuildContext c) => const D03ProfileScreen();
