// Direction 06 — Data Command Center (Flutter).
// Dense operational mobile view of the desktop console: status dots first,
// monospace tabular figures, compact rows, one signal per line, no decoration.
// Covers all nine required mobile flows.
import 'package:flutter/material.dart';
import '../sample_data.dart';

const _ink = Color(0xFF101418);
const _paper = Color(0xFFF2F3F5);
const _card = Color(0xFFFFFFFF);
const _soft = Color(0xFF4A5560);
const _hairline = Color(0xFFD3D8DE);
const _accent = Color(0xFF0B6E5D);
const _ok = Color(0xFF0A6B2E);
const _warn = Color(0xFF8A5A00);
const _bad = Color(0xFFB3261E);

ThemeData commandTheme() {
  return ThemeData(
    fontFamily: 'Roboto',
    colorScheme: const ColorScheme.light(
      primary: _accent,
      onPrimary: _card,
      surface: _card,
      onSurface: _ink,
    ),
    scaffoldBackgroundColor: _paper,
    textTheme: const TextTheme(
      titleLarge: TextStyle(fontSize: 26, fontWeight: FontWeight.w700, color: _ink, letterSpacing: -0.5),
      titleMedium: TextStyle(fontSize: 16, fontWeight: FontWeight.w700, color: _ink),
      bodyMedium: TextStyle(fontSize: 14, color: _ink),
      bodySmall: TextStyle(fontSize: 12, color: _soft),
      labelSmall: TextStyle(fontSize: 10, fontWeight: FontWeight.w700, letterSpacing: 1.0, color: _soft),
    ).apply(fontFamily: 'Roboto'),
    appBarTheme: const AppBarTheme(
      backgroundColor: _ink,
      foregroundColor: _paper,
      elevation: 0,
      centerTitle: false,
      titleTextStyle: TextStyle(fontSize: 13, fontWeight: FontWeight.w700, color: _paper, fontFamily: 'Roboto'),
    ),
    dividerTheme: const DividerThemeData(color: _hairline, thickness: 1, space: 1),
  );
}

/// Coloured status dot; status is always paired with text, never colour alone.
class StatusDot extends StatelessWidget {
  const StatusDot(this.color, {super.key});
  final Color color;
  @override
  Widget build(BuildContext context) {
    return Container(width: 8, height: 8, decoration: BoxDecoration(color: color, shape: BoxShape.circle));
  }
}

/// One dense command row: label left, monospace value right, optional dot.
class DenseRow extends StatelessWidget {
  const DenseRow({required this.label, required this.value, this.dot, this.valueColor, super.key});
  final String label;
  final String value;
  final Color? dot;
  final Color? valueColor;
  @override
  Widget build(BuildContext context) {
    return Column(children: [
      Padding(
        padding: const EdgeInsets.symmetric(vertical: 9),
        child: Row(children: [
          if (dot != null) ...[StatusDot(dot!), const SizedBox(width: 8)],
          Expanded(child: Text(label, style: Theme.of(context).textTheme.bodyMedium)),
          Text(value,
              textAlign: TextAlign.right,
              style: TextStyle(fontSize: 13, fontWeight: FontWeight.w600, color: valueColor ?? _ink, fontFeatures: const [FontFeature.tabularFigures()])),
        ]),
      ),
      const Divider(height: 1),
    ]);
  }
}

/// Screen shell: dark command bar, compact card body.
class CommandScreen extends StatelessWidget {
  const CommandScreen({required this.number, required this.title, required this.child, super.key});
  final String number;
  final String title;
  final Widget child;
  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: Text('GHS / COMMAND · $number — $title'.toUpperCase())),
      body: SingleChildScrollView(
        padding: const EdgeInsets.fromLTRB(12, 12, 12, 32),
        child: child,
      ),
    );
  }
}

class _Card extends StatelessWidget {
  const _Card({required this.child});
  final Widget child;
  @override
  Widget build(BuildContext context) {
    return Container(
      margin: const EdgeInsets.only(bottom: 12),
      padding: const EdgeInsets.all(14),
      decoration: BoxDecoration(color: _card, border: Border.all(color: _hairline)),
      child: child,
    );
  }
}

Widget _sectionLabel(BuildContext context, String text) {
  return Padding(
    padding: const EdgeInsets.only(bottom: 8),
    child: Text(text.toUpperCase(), style: Theme.of(context).textTheme.labelSmall),
  );
}

/// Flow 1: login with biometric re-entry.
class D06LoginScreen extends StatelessWidget {
  const D06LoginScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return CommandScreen(
      number: '01',
      title: 'Login',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        _Card(
          child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
            _sectionLabel(context, 'Console sign-in'),
            TextField(decoration: const InputDecoration(border: OutlineInputBorder(), labelText: 'Work email'), controller: TextEditingController(text: 'meera.krishnan@greenwoodhigh.edu.in')),
            const SizedBox(height: 10),
            TextField(decoration: const InputDecoration(border: OutlineInputBorder(), labelText: 'Password'), obscureText: true, controller: TextEditingController(text: 'password')),
            const SizedBox(height: 12),
            SizedBox(
              width: double.infinity,
              child: FilledButton(
                style: FilledButton.styleFrom(backgroundColor: _accent, foregroundColor: _card, shape: const RoundedRectangleBorder(), padding: const EdgeInsets.symmetric(vertical: 13)),
                onPressed: () {},
                child: const Text('SIGN IN', style: TextStyle(fontWeight: FontWeight.w700)),
              ),
            ),
            const SizedBox(height: 10),
            const Text('Last login 07 Dec 2026, 08:42 IST. Session valid until 15:00 IST.', style: TextStyle(color: _soft, fontSize: 12)),
          ]),
        ),
        _Card(
          child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
            _sectionLabel(context, 'Biometric re-entry'),
            const Text('Welcome back, Rajesh Singh. Confirm with your fingerprint to reopen the parent home. No password needed for 30 days on this device.'),
            const SizedBox(height: 10),
            OutlinedButton.icon(
              onPressed: () {},
              icon: const Icon(Icons.fingerprint, color: _accent),
              label: const Text('Unlock with fingerprint', style: TextStyle(color: _ink)),
              style: OutlinedButton.styleFrom(shape: const RoundedRectangleBorder(), padding: const EdgeInsets.symmetric(vertical: 11, horizontal: 14)),
            ),
          ]),
        ),
        _Card(
          child: Column(children: [
            _sectionLabel(context, 'Session telemetry'),
            const DenseRow(label: 'Active sessions', value: '312', dot: _ok),
            const DenseRow(label: 'Failed logins (24 h)', value: '17', dot: _warn),
            const DenseRow(label: 'Lockouts', value: '0', dot: _ok),
            const Text('✓ No lockouts. No anomalous logins in the last 24 hours.', style: TextStyle(color: _ok, fontSize: 12)),
          ]),
        ),
      ]),
    );
  }
}

/// Flow 2: student / parent home as an ops board.
class D06HomeScreen extends StatelessWidget {
  const D06HomeScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return CommandScreen(
      number: '02',
      title: 'Parent home',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        _Card(
          child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
            _sectionLabel(context, 'Mon 07 Dec 2026 · 09:00 IST'),
            Text(SampleData.studentName, style: Theme.of(context).textTheme.titleLarge),
            Text('Class ${SampleData.studentClass} · Roll ${SampleData.studentRoll} · ${SampleData.studentAdmNo}', style: Theme.of(context).textTheme.bodySmall),
            const SizedBox(height: 12),
            const DenseRow(label: 'Attendance (Term 2)', value: '96.2%', dot: _ok),
            const DenseRow(label: 'Half Yearly', value: '520 / 600 · A', dot: _ok),
            const DenseRow(label: 'Rank', value: '3 of 24'),
            const DenseRow(label: 'Today', value: 'Present · all 6 periods', dot: _ok),
            const DenseRow(label: 'Next period', value: 'P4 Social Science · 10:30'),
            const DenseRow(label: 'Fee balance', value: '₹17,625 due 10 Jan 2027', dot: _warn, valueColor: _warn),
            const DenseRow(label: 'Bus Route 7', value: 'Delayed 15 min', dot: _warn, valueColor: _warn),
          ]),
        ),
        _Card(
          child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
            _sectionLabel(context, 'Alert queue'),
            const DenseRow(label: 'P1 · Class 9-C attendance 88.4%', value: '3 days < 90%', dot: _bad),
            const DenseRow(label: 'P2 · Bus Route 7 delayed', value: '612 riders', dot: _warn),
            const DenseRow(label: 'P2 · 214 fee accounts overdue', value: '₹31,80,000', dot: _warn),
            const DenseRow(label: 'P3 · Backup 03:00 IST', value: 'OK · 42 MB', dot: _ok),
          ]),
        ),
        const Text('PTM on 12 Dec 2026, 10:00–13:00, Class 8-A. Half Yearly report card published. Grade A, rank 3 of 24.', style: TextStyle(color: _soft)),
      ]),
    );
  }
}

/// Flow 3: timetable.
class D06TimetableScreen extends StatelessWidget {
  const D06TimetableScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return CommandScreen(
      number: '03',
      title: 'Timetable',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        _Card(
          child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
            _sectionLabel(context, 'Class 8-A · Mon 07 Dec 2026'),
            ...SampleData.timetable.map((p) => DenseRow(
                  label: 'P${p.$1} · ${p.$2}',
                  value: '${p.$3} — ${p.$4} (${p.$5})',
                  dot: p.$1 == '1' ? _ok : null,
                )),
            const SizedBox(height: 8),
            const Text('Break 10:15–10:30 · Lunch 12:45–13:30 · School day 08:00–15:00.', style: TextStyle(color: _soft, fontSize: 12)),
          ]),
        ),
        const Text('○ Class 9-C has no timetable published for next week yet.', style: TextStyle(color: _soft)),
      ]),
    );
  }
}

/// Flow 4: attendance.
class D06AttendanceScreen extends StatelessWidget {
  const D06AttendanceScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return CommandScreen(
      number: '04',
      title: 'Attendance',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        _Card(
          child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
            _sectionLabel(context, 'Term 2 · Class 8-A · 24 students'),
            Text('96.2%', style: Theme.of(context).textTheme.titleLarge),
            const Text('Riya Singh · 21 present today, 2 absent, 1 on leave.', style: TextStyle(color: _soft)),
            const SizedBox(height: 12),
            const DenseRow(label: 'Present', value: '21 / 24', dot: _ok),
            const DenseRow(label: 'Absent', value: 'Kabir Das, Dev Patel', dot: _bad),
            const DenseRow(label: 'Leave', value: 'Sana Sheikh (medical)', dot: _warn),
            const DenseRow(label: 'Term 2 average', value: '92.4%'),
          ]),
        ),
        _Card(
          child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
            _sectionLabel(context, 'Week trend · 30 Nov – 05 Dec'),
            const DenseRow(label: 'Mon 30 Nov', value: '91.7%'),
            const DenseRow(label: 'Tue 01 Dec', value: '95.8%'),
            const DenseRow(label: 'Wed 02 Dec', value: '87.5%', dot: _warn),
            const DenseRow(label: 'Thu 03 Dec', value: '95.8%'),
            const DenseRow(label: 'Fri 04 Dec', value: '91.7%'),
            const DenseRow(label: 'Sat 05 Dec', value: '100% (half day)', dot: _ok),
          ]),
        ),
        const Text('◌ Period 3 sync in progress — last confirmed copy shown.', style: TextStyle(color: _warn)),
      ]),
    );
  }
}

/// Flow 5: results.
class D06ResultsScreen extends StatelessWidget {
  const D06ResultsScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return CommandScreen(
      number: '05',
      title: 'Results',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        _Card(
          child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
            _sectionLabel(context, 'Half Yearly · Term 1'),
            Text(SampleData.halfYearlyTotal, style: Theme.of(context).textTheme.titleLarge),
            Text('86.7% · Grade ${SampleData.halfYearlyGrade} · Rank ${SampleData.halfYearlyRank}', style: Theme.of(context).textTheme.bodyMedium),
            const SizedBox(height: 12),
            ...SampleData.results.map((r) => DenseRow(label: r.$1, value: '${r.$2} / 100')),
          ]),
        ),
        const Text('○ No library fines for Riya Singh — 0 overdue books.', style: TextStyle(color: _soft)),
      ]),
    );
  }
}

/// Flow 6: fee status.
class D06FeesScreen extends StatelessWidget {
  const D06FeesScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return CommandScreen(
      number: '06',
      title: 'Fees',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        _Card(
          child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
            _sectionLabel(context, 'Academic year 2026-27 · Annual total ₹70,500'),
            Text('₹${SampleData.feeBalance}', style: Theme.of(context).textTheme.titleLarge),
            const Text('Balance due · Q4 · due 10 Jan 2027 · On track', style: TextStyle(color: _soft)),
            const SizedBox(height: 12),
            const DenseRow(label: 'Q1 · 05 Apr 2026 · UPI', value: '₹17,625 · REC-2026-1042', dot: _ok),
            const DenseRow(label: 'Q2 · 08 Jul 2026 · UPI', value: '₹17,625 · REC-2026-2088', dot: _ok),
            const DenseRow(label: 'Q3 · 06 Oct 2026 · Card', value: '₹17,625 · REC-2026-3310', dot: _ok),
            const DenseRow(label: 'Q4 · due 10 Jan 2027', value: '₹17,625 unpaid', dot: _warn, valueColor: _warn),
            const SizedBox(height: 8),
            const Text('✓ Q3 payment confirmed — receipt REC-2026-3310 issued.', style: TextStyle(color: _ok, fontSize: 12)),
            const Text('✕ A payment attempt on 05 Dec failed (gateway timeout). No money debited; the retry succeeded.', style: TextStyle(color: _bad, fontSize: 12)),
          ]),
        ),
        SizedBox(
          width: double.infinity,
          child: FilledButton(
            style: FilledButton.styleFrom(backgroundColor: _accent, foregroundColor: _card, shape: const RoundedRectangleBorder(), padding: const EdgeInsets.symmetric(vertical: 13)),
            onPressed: () {},
            child: const Text('PAY Q4 · ₹17,625', style: TextStyle(fontWeight: FontWeight.w700)),
          ),
        ),
      ]),
    );
  }
}

/// Flow 7: notifications.
class D06NotificationsScreen extends StatelessWidget {
  const D06NotificationsScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return CommandScreen(
      number: '07',
      title: 'Notifications',
      child: _Card(
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: SampleData.notifications
              .map((n) => Padding(
                    padding: const EdgeInsets.only(bottom: 12),
                    child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                      Text('${n.$1} · ${n.$2}'.toUpperCase(), style: Theme.of(context).textTheme.labelSmall),
                      const SizedBox(height: 4),
                      Text(n.$3),
                      const SizedBox(height: 12),
                      const Divider(height: 1),
                    ]),
                  ))
              .toList(),
        ),
      ),
    );
  }
}

/// Flow 8: chat.
class D06ChatScreen extends StatelessWidget {
  const D06ChatScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return CommandScreen(
      number: '08',
      title: 'Chat — Anita Sharma',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        _Card(
          child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
            _sectionLabel(context, 'Class Teacher · 8-A'),
            _chatBubble('Riya did very well in the maths quiz today, 19/20.', '06 Dec 16:32 · Read', false),
            _chatBubble('Thank you! We will revise fractions this weekend.', '06 Dec 18:05 · Read', true),
            const SizedBox(height: 8),
            const Text('○ 1 unread message from the school office, 07 Dec 07:50: “PTM on 12 Dec 2026, 10:00–13:00, Class 8-A.”', style: TextStyle(color: _soft, fontSize: 12)),
          ]),
        ),
        const Text('◐ Offline: messages queue and send when the network returns.', style: TextStyle(color: _warn)),
      ]),
    );
  }

  Widget _chatBubble(String text, String meta, bool mine) {
    return Align(
      alignment: mine ? Alignment.centerRight : Alignment.centerLeft,
      child: Container(
        constraints: const BoxConstraints(maxWidth: 280),
        margin: const EdgeInsets.only(bottom: 10),
        padding: const EdgeInsets.all(11),
        decoration: BoxDecoration(
          color: mine ? _ink : _card,
          border: Border.all(color: _ink),
        ),
        child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
          Text(text, style: TextStyle(fontSize: 13, color: mine ? _card : _ink)),
          const SizedBox(height: 4),
          Text(meta, style: TextStyle(fontSize: 11, color: mine ? const Color(0xFFCCCCCC) : _soft)),
        ]),
      ),
    );
  }
}

/// Flow 9: profile / security settings.
class D06ProfileScreen extends StatelessWidget {
  const D06ProfileScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return CommandScreen(
      number: '09',
      title: 'Profile & security',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        _Card(
          child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
            Text(SampleData.guardianName, style: Theme.of(context).textTheme.titleLarge),
            Text('Parent of ${SampleData.studentName} · ${SampleData.guardianPhone}', style: Theme.of(context).textTheme.bodySmall),
            const SizedBox(height: 12),
            const DenseRow(label: 'Biometric unlock', value: 'On · fingerprint', dot: _ok),
            const DenseRow(label: 'Session timeout', value: '30 days on this device'),
            const DenseRow(label: 'Notifications', value: 'Attendance, fees, results'),
            const DenseRow(label: 'Language', value: 'English'),
            const SizedBox(height: 8),
            const Text('⊘ A parent account cannot open the admin audit log. Admin role required.', style: TextStyle(color: _bad, fontSize: 12)),
          ]),
        ),
        SizedBox(
          width: double.infinity,
          child: OutlinedButton(
            onPressed: () {},
            style: OutlinedButton.styleFrom(shape: const RoundedRectangleBorder(), padding: const EdgeInsets.symmetric(vertical: 13)),
            child: const Text('SIGN OUT', style: TextStyle(color: _ink, fontWeight: FontWeight.w700)),
          ),
        ),
      ]),
    );
  }
}

/// All nine flows, in order, for the direction index.
const List<({String label, WidgetBuilder build})> d06Flows = [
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

Widget _login(BuildContext c) => const D06LoginScreen();
Widget _home(BuildContext c) => const D06HomeScreen();
Widget _timetable(BuildContext c) => const D06TimetableScreen();
Widget _attendance(BuildContext c) => const D06AttendanceScreen();
Widget _results(BuildContext c) => const D06ResultsScreen();
Widget _fees(BuildContext c) => const D06FeesScreen();
Widget _notifications(BuildContext c) => const D06NotificationsScreen();
Widget _chat(BuildContext c) => const D06ChatScreen();
Widget _profile(BuildContext c) => const D06ProfileScreen();
