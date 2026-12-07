// Direction 13 — Accessible High-Contrast Utility (Flutter).
// Black on white, 17px base, 3px focus borders, 48px minimum targets,
// text that scales, status always as text plus a symbol. Covers all nine
// required mobile flows.
import 'package:flutter/material.dart';
import '../sample_data.dart';

const _ink = Color(0xFF000000);
const _paper = Color(0xFFFFFFFF);
const _accent = Color(0xFF0033CC);
const _ok = Color(0xFF005C1F);
const _warn = Color(0xFF6B3D00);
const _bad = Color(0xFFA80000);
const _soft = Color(0xFF1A1A1A);
const _yellow = Color(0xFFFFDD00);

ThemeData accessibleTheme() {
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
      titleLarge: TextStyle(fontSize: 28, fontWeight: FontWeight.w700, color: _ink),
      titleMedium: TextStyle(fontSize: 19, fontWeight: FontWeight.w700, color: _ink),
      bodyMedium: TextStyle(fontSize: 17, color: _ink, height: 1.5),
      bodySmall: TextStyle(fontSize: 15, color: _soft, height: 1.5),
      labelSmall: TextStyle(fontSize: 14, fontWeight: FontWeight.w700, letterSpacing: 0.8, color: _soft),
    ).apply(fontFamily: 'Roboto'),
    appBarTheme: const AppBarTheme(
      backgroundColor: _paper,
      foregroundColor: _ink,
      elevation: 0,
      centerTitle: false,
      titleTextStyle: TextStyle(fontSize: 19, fontWeight: FontWeight.w700, color: _ink, fontFamily: 'Roboto'),
    ),
  );
}

/// Uppercase section label.
class A11yLabel extends StatelessWidget {
  const A11yLabel(this.text, {super.key});
  final String text;
  @override
  Widget build(BuildContext context) {
    return Text(text.toUpperCase(), style: Theme.of(context).textTheme.labelSmall);
  }
}

/// High-contrast panel: 3px black border, no shadow, generous padding.
class A11yPanel extends StatelessWidget {
  const A11yPanel({required this.child, this.highlight = false, super.key});
  final Widget child;
  final bool highlight;
  @override
  Widget build(BuildContext context) {
    return Container(
      width: double.infinity,
      padding: const EdgeInsets.all(16),
      decoration: BoxDecoration(
        color: highlight ? _yellow : _paper,
        border: Border.all(color: _ink, width: 3),
      ),
      child: child,
    );
  }
}

/// Label/value row with a hairline divider.
class A11yRow extends StatelessWidget {
  const A11yRow({required this.label, required this.value, this.valueColor, super.key});
  final String label;
  final String value;
  final Color? valueColor;
  @override
  Widget build(BuildContext context) {
    return Column(
      children: [
        Padding(
          padding: const EdgeInsets.symmetric(vertical: 10),
          child: Row(crossAxisAlignment: CrossAxisAlignment.start, children: [
            SizedBox(width: 130, child: Text(label, style: const TextStyle(fontSize: 15, fontWeight: FontWeight.w700))),
            Expanded(
              child: Text(value, textAlign: TextAlign.right, style: TextStyle(fontSize: 17, color: valueColor ?? _ink)),
            ),
          ]),
        ),
        const Divider(height: 1, thickness: 1, color: Color(0xFF595959)),
      ],
    );
  }
}

/// Screen shell: thick top rule, scrollable body.
class A11yScreen extends StatelessWidget {
  const A11yScreen({required this.number, required this.title, required this.child, super.key});
  final String number;
  final String title;
  final Widget child;
  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: Text('$number — $title')),
      body: SingleChildScrollView(
        padding: const EdgeInsets.fromLTRB(16, 8, 16, 32),
        child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
          Container(height: 4, color: _ink),
          const SizedBox(height: 16),
          child,
        ]),
      ),
    );
  }
}

Widget _gap([double h = 14]) => SizedBox(height: h);

Widget _bigButton({required String label, required VoidCallback onPressed, bool primary = true}) {
  return SizedBox(
    width: double.infinity,
    child: FilledButton(
      style: FilledButton.styleFrom(
        backgroundColor: primary ? _ink : _paper,
        foregroundColor: primary ? _paper : _ink,
        side: const BorderSide(color: _ink, width: 3),
        shape: const RoundedRectangleBorder(),
        minimumSize: const Size.fromHeight(56),
      ),
      onPressed: onPressed,
      child: Text(label, style: const TextStyle(fontWeight: FontWeight.w700, fontSize: 17)),
    ),
  );
}

/// Flow 1: login with biometric re-entry.
class D13LoginScreen extends StatelessWidget {
  const D13LoginScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return A11yScreen(
      number: '01',
      title: 'Login',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        const Text('GHS', style: TextStyle(fontSize: 52, fontWeight: FontWeight.w700, color: _ink)),
        Text(SampleData.schoolName, style: Theme.of(context).textTheme.titleMedium),
        const Text('Main Campus · Bengaluru', style: TextStyle(fontSize: 17)),
        _gap(20),
        const A11yLabel('Parent account'),
        _gap(8),
        TextField(decoration: const InputDecoration(border: OutlineInputBorder(borderSide: BorderSide(width: 3)), labelText: 'Phone or email'), controller: TextEditingController(text: '+91 98765 00001')),
        _gap(14),
        TextField(decoration: const InputDecoration(border: OutlineInputBorder(borderSide: BorderSide(width: 3)), labelText: 'Password'), obscureText: true, controller: TextEditingController(text: 'password')),
        _gap(16),
        _bigButton(label: 'SIGN IN', onPressed: () {}),
        _gap(20),
        const Divider(thickness: 3, color: _ink),
        _gap(12),
        const A11yLabel('Biometric re-entry'),
        _gap(8),
        const Text('Welcome back, Rajesh Singh. Confirm with your fingerprint to reopen the parent home. No password needed for 30 days on this device.'),
        _gap(12),
        SizedBox(
          width: double.infinity,
          child: OutlinedButton.icon(
            onPressed: () {},
            icon: const Icon(Icons.fingerprint, color: _ink, size: 28),
            label: const Text('Unlock with fingerprint', style: TextStyle(color: _ink, fontSize: 17, fontWeight: FontWeight.w700)),
            style: OutlinedButton.styleFrom(
              side: const BorderSide(color: _ink, width: 3),
              shape: const RoundedRectangleBorder(),
              minimumSize: const Size.fromHeight(56),
            ),
          ),
        ),
        _gap(12),
        const Text('✓ Last sign-in 07 Dec 2026, 08:42 IST. Session valid until 15:00 IST.', style: TextStyle(color: _ok, fontWeight: FontWeight.w700)),
      ]),
    );
  }
}

/// Flow 2: student / parent home.
class D13HomeScreen extends StatelessWidget {
  const D13HomeScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return A11yScreen(
      number: '02',
      title: 'Parent home',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        const A11yLabel('Monday 07 Dec 2026'),
        _gap(6),
        Text(SampleData.studentName, style: Theme.of(context).textTheme.titleLarge),
        Text('Class ${SampleData.studentClass} · Roll ${SampleData.studentRoll} · ${SampleData.studentAdmNo}', style: Theme.of(context).textTheme.bodySmall),
        _gap(16),
        const A11yPanel(
          highlight: true,
          child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
            A11yLabel('Fee balance — action needed'),
            SizedBox(height: 6),
            Text('₹17,625 due 10 Jan 2027', style: TextStyle(fontSize: 26, fontWeight: FontWeight.w700)),
            Text('Q4 instalment · Paid so far ₹52,875 of ₹70,500', style: TextStyle(fontSize: 17)),
          ]),
        ),
        _gap(),
        Row(children: const [
          Expanded(child: A11yPanel(child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [A11yLabel('Attendance'), Text('96.2%', style: TextStyle(fontSize: 26, fontWeight: FontWeight.w700)), Text('Term 2')] ))),
          SizedBox(width: 14),
          Expanded(child: A11yPanel(child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [A11yLabel('Half Yearly'), Text('Grade A', style: TextStyle(fontSize: 26, fontWeight: FontWeight.w700)), Text('Rank 3 of 24')] ))),
        ]),
        _gap(),
        const A11yPanel(
          child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
            A11yLabel('Today'),
            A11yRow(label: 'Status', value: 'Present · all 6 periods'),
            A11yRow(label: 'Next period', value: 'P4 Social Science · 10:30'),
            A11yRow(label: 'Bus Route 7', value: 'Delayed 15 min', valueColor: _warn),
          ]),
        ),
        _gap(),
        const Text('Notices: PTM on 12 Dec 2026, 10:00–13:00, Class 8-A. Half Yearly report card published. Grade A, rank 3 of 24.'),
      ]),
    );
  }
}

/// Flow 3: timetable.
class D13TimetableScreen extends StatelessWidget {
  const D13TimetableScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return A11yScreen(
      number: '03',
      title: 'Timetable',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        const A11yLabel('Class 8-A · Monday 07 Dec 2026'),
        _gap(8),
        const A11yPanel(
          highlight: true,
          child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
            A11yLabel('Now · 09:00 IST'),
            Text('P3 · Science', style: TextStyle(fontSize: 26, fontWeight: FontWeight.w700)),
            Text('Farah Khan · Lab 2 · Next: P4 Social Science, 10:30', style: TextStyle(fontSize: 17)),
          ]),
        ),
        _gap(),
        A11yPanel(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              const A11yLabel('All periods'),
              _gap(6),
              ...SampleData.timetable.map((p) => A11yRow(label: 'P${p.$1} · ${p.$2}', value: '${p.$3} — ${p.$4} (${p.$5})')),
            ],
          ),
        ),
        _gap(),
        const Text('Break 10:15–10:30 · Lunch 12:45–13:30 · School day 08:00–15:00.'),
        _gap(8),
        const Text('○ Class 9-C has no timetable published for next week yet.', style: TextStyle(fontWeight: FontWeight.w700)),
      ]),
    );
  }
}

/// Flow 4: attendance.
class D13AttendanceScreen extends StatelessWidget {
  const D13AttendanceScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return A11yScreen(
      number: '04',
      title: 'Attendance',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        const A11yLabel('Term 2 · Class 8-A'),
        _gap(6),
        Text('${SampleData.attendancePercent}%', style: Theme.of(context).textTheme.titleLarge),
        const Text('Riya Singh · 24 students · 21 present today, 2 absent, 1 on leave.'),
        _gap(16),
        const A11yPanel(
          child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
            A11yLabel('Week · 30 Nov – 05 Dec'),
            A11yRow(label: 'Mon 30 Nov', value: '91.7%'),
            A11yRow(label: 'Tue 01 Dec', value: '95.8%'),
            A11yRow(label: 'Wed 02 Dec', value: '87.5%'),
            A11yRow(label: 'Thu 03 Dec', value: '95.8%'),
            A11yRow(label: 'Fri 04 Dec', value: '91.7%'),
            A11yRow(label: 'Sat 05 Dec', value: '100% (half day)'),
          ]),
        ),
        _gap(),
        const Text('⟳ Period 3 sync in progress — last confirmed copy shown.', style: TextStyle(fontWeight: FontWeight.w700)),
      ]),
    );
  }
}

/// Flow 5: results.
class D13ResultsScreen extends StatelessWidget {
  const D13ResultsScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return A11yScreen(
      number: '05',
      title: 'Results',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        const A11yLabel('Half Yearly · Term 1'),
        _gap(6),
        Text(SampleData.halfYearlyTotal, style: Theme.of(context).textTheme.titleLarge),
        Text('86.7% · Grade ${SampleData.halfYearlyGrade} · Rank ${SampleData.halfYearlyRank}'),
        _gap(16),
        A11yPanel(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              const A11yLabel('Subject scores'),
              _gap(6),
              ...SampleData.results.map((r) => A11yRow(label: r.$1, value: '${r.$2} / 100')),
            ],
          ),
        ),
        _gap(),
        const Text('○ No library fines for Riya Singh — 0 overdue books.', style: TextStyle(fontWeight: FontWeight.w700)),
      ]),
    );
  }
}

/// Flow 6: fee status.
class D13FeesScreen extends StatelessWidget {
  const D13FeesScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return A11yScreen(
      number: '06',
      title: 'Fees',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        const A11yLabel('Academic year 2026-27 · Annual total ₹70,500'),
        _gap(6),
        const A11yPanel(
          highlight: true,
          child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
            A11yLabel('Balance due'),
            Text('₹17,625', style: TextStyle(fontSize: 28, fontWeight: FontWeight.w700)),
            Text('Q4 · due 10 Jan 2027 · Paid so far ₹52,875', style: TextStyle(fontSize: 17)),
          ]),
        ),
        _gap(),
        const A11yPanel(
          child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
            A11yLabel('Instalments'),
            A11yRow(label: 'Q1 · 05 Apr 2026', value: '₹17,625 paid · UPI · REC-2026-1042'),
            A11yRow(label: 'Q2 · 08 Jul 2026', value: '₹17,625 paid · UPI · REC-2026-2088'),
            A11yRow(label: 'Q3 · 06 Oct 2026', value: '₹17,625 paid · Card · REC-2026-3310'),
            A11yRow(label: 'Q4 · due 10 Jan 2027', value: '₹17,625 unpaid', valueColor: _warn),
          ]),
        ),
        _gap(),
        const Text('✓ Q3 payment confirmed — receipt REC-2026-3310 issued.', style: TextStyle(color: _ok, fontWeight: FontWeight.w700)),
        _gap(6),
        const Text('✕ A payment attempt on 05 Dec failed (gateway timeout). No money debited; the retry succeeded.', style: TextStyle(color: _bad, fontWeight: FontWeight.w700)),
        _gap(16),
        _bigButton(label: 'PAY Q4 · ₹17,625', onPressed: () {}),
      ]),
    );
  }
}

/// Flow 7: notifications.
class D13NotificationsScreen extends StatelessWidget {
  const D13NotificationsScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return A11yScreen(
      number: '07',
      title: 'Notifications',
      child: Column(
        children: SampleData.notifications
            .map((n) => Padding(
                  padding: const EdgeInsets.only(bottom: 14),
                  child: A11yPanel(
                    child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                      A11yLabel('${n.$1} · ${n.$2}'),
                      _gap(4),
                      Text(n.$3),
                    ]),
                  ),
                ))
            .toList(),
      ),
    );
  }
}

/// Flow 8: chat.
class D13ChatScreen extends StatelessWidget {
  const D13ChatScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return A11yScreen(
      number: '08',
      title: 'Chat — Anita Sharma',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        const A11yLabel('Class Teacher · 8-A'),
        _gap(12),
        _chatPanel('Riya did very well in the maths quiz today, 19/20.', '06 Dec 16:32 · Read', false),
        _chatPanel('Thank you! We will revise fractions this weekend.', '06 Dec 18:05 · Read', true),
        _gap(6),
        const Text('○ 1 unread message from the school office, 07 Dec 07:50: “PTM on 12 Dec 2026, 10:00–13:00, Class 8-A.”', style: TextStyle(fontWeight: FontWeight.w700)),
        _gap(10),
        const Text('◐ Offline: messages queue and send when the network returns.', style: TextStyle(color: _warn, fontWeight: FontWeight.w700)),
      ]),
    );
  }

  Widget _chatPanel(String text, String meta, bool mine) {
    return Align(
      alignment: mine ? Alignment.centerRight : Alignment.centerLeft,
      child: Container(
        constraints: const BoxConstraints(maxWidth: 300),
        margin: const EdgeInsets.only(bottom: 12),
        padding: const EdgeInsets.all(14),
        decoration: BoxDecoration(
          color: mine ? _ink : _paper,
          border: Border.all(color: _ink, width: 3),
        ),
        child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
          Text(text, style: TextStyle(color: mine ? _paper : _ink, fontSize: 17)),
          const SizedBox(height: 4),
          Text(meta, style: TextStyle(fontSize: 14, color: mine ? const Color(0xFFCCCCCC) : _soft)),
        ]),
      ),
    );
  }
}

/// Flow 9: profile / security settings.
class D13ProfileScreen extends StatelessWidget {
  const D13ProfileScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return A11yScreen(
      number: '09',
      title: 'Profile & security',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        Text(SampleData.guardianName, style: Theme.of(context).textTheme.titleLarge),
        Text('Parent of ${SampleData.studentName} · ${SampleData.guardianPhone}', style: Theme.of(context).textTheme.bodySmall),
        _gap(16),
        const A11yPanel(
          child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
            A11yLabel('Security'),
            A11yRow(label: 'Biometric unlock', value: 'On · fingerprint'),
            A11yRow(label: 'Session timeout', value: '30 days on this device'),
            A11yRow(label: 'Notifications', value: 'Attendance, fees, results'),
            A11yRow(label: 'Language', value: 'English'),
            A11yRow(label: 'Text size', value: 'Large (17px base)'),
            A11yRow(label: 'Reduce motion', value: 'On'),
          ]),
        ),
        _gap(),
        const Text('⊘ A parent account cannot open the admin audit log. Admin role required.', style: TextStyle(color: _bad, fontWeight: FontWeight.w700)),
        _gap(16),
        _bigButton(label: 'SIGN OUT', onPressed: () {}, primary: false),
      ]),
    );
  }
}

/// All nine flows, in order, for the direction index.
const List<({String label, WidgetBuilder build})> d13Flows = [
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

Widget _login(BuildContext c) => const D13LoginScreen();
Widget _home(BuildContext c) => const D13HomeScreen();
Widget _timetable(BuildContext c) => const D13TimetableScreen();
Widget _attendance(BuildContext c) => const D13AttendanceScreen();
Widget _results(BuildContext c) => const D13ResultsScreen();
Widget _fees(BuildContext c) => const D13FeesScreen();
Widget _notifications(BuildContext c) => const D13NotificationsScreen();
Widget _chat(BuildContext c) => const D13ChatScreen();
Widget _profile(BuildContext c) => const D13ProfileScreen();
