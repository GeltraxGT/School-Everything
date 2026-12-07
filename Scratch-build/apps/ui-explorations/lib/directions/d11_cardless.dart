// Direction 11 — Cardless Information Architecture (Flutter).
// No cards anywhere. Ruled rows, dividers, zebra tables, and a large
// typographic scale carry every flow. Indigo accent on plain white.
import 'package:flutter/material.dart';
import '../sample_data.dart';

const _ink = Color(0xFF1A1A2E);
const _paper = Color(0xFFFFFFFF);
const _soft = Color(0xFF55556A);
const _hairline = Color(0xFFD8D8E0);
const _accent = Color(0xFF1E40AF);
const _rule = Color(0xFF1E40AF);
const _ok = Color(0xFF166534);
const _warn = Color(0xFF92400E);

ThemeData cardlessTheme() {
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

/// Uppercase micro-label used on every screen.
class CardlessLabel extends StatelessWidget {
  const CardlessLabel(this.text, {super.key});
  final String text;
  @override
  Widget build(BuildContext context) {
    return Text(text.toUpperCase(), style: Theme.of(context).textTheme.labelSmall);
  }
}

/// One ruled row: label left, value right.
class CardlessRow extends StatelessWidget {
  const CardlessRow({required this.label, required this.value, this.valueColor, super.key});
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

/// Screen shell: numbered header, route rule, scrollable body.
class CardlessScreen extends StatelessWidget {
  const CardlessScreen({required this.number, required this.title, required this.child, super.key});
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
          const Divider(thickness: 3, color: _rule),
          const SizedBox(height: 16),
          child,
        ]),
      ),
    );
  }
}

/// Flow 1: login with biometric re-entry.
class D11LoginScreen extends StatelessWidget {
  const D11LoginScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return CardlessScreen(
      number: '01',
      title: 'Login',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        const Text('GHS', style: TextStyle(fontSize: 48, fontWeight: FontWeight.w700, color: _accent, letterSpacing: -2)),
        Text(SampleData.schoolName, style: Theme.of(context).textTheme.titleMedium),
        const Text('Main Campus · 14 Rosewood Lane, Bengaluru 560001', style: TextStyle(color: _soft)),
        const SizedBox(height: 16),
        const Divider(thickness: 3, color: _ink),
        const CardlessRow(label: 'Campus', value: 'Main Campus · Bengaluru 560001'),
        const CardlessRow(label: 'Year', value: '2026-27 · Term 2'),
        const CardlessRow(label: 'Sections', value: '32 · Nursery to 12'),
        const SizedBox(height: 20),
        const CardlessLabel('Parent account'),
        const SizedBox(height: 8),
        TextField(decoration: const InputDecoration(border: OutlineInputBorder(), labelText: 'Phone or email'), controller: TextEditingController(text: '+91 98765 00001')),
        const SizedBox(height: 12),
        TextField(decoration: const InputDecoration(border: OutlineInputBorder(), labelText: 'Password'), obscureText: true, controller: TextEditingController(text: 'password')),
        const SizedBox(height: 16),
        SizedBox(
          width: double.infinity,
          child: FilledButton(
            style: FilledButton.styleFrom(backgroundColor: _accent, foregroundColor: _paper, shape: RoundedRectangleBorder(borderRadius: BorderRadius.zero), padding: const EdgeInsets.symmetric(vertical: 14)),
            onPressed: () {},
            child: const Text('SIGN IN', style: TextStyle(fontWeight: FontWeight.w700)),
          ),
        ),
        const SizedBox(height: 20),
        const Divider(),
        const SizedBox(height: 12),
        const CardlessLabel('Biometric re-entry'),
        const SizedBox(height: 8),
        const Text('Welcome back, Rajesh Singh. Confirm with your fingerprint to reopen the parent home. No password needed for 30 days on this device.'),
        const SizedBox(height: 12),
        OutlinedButton.icon(
          onPressed: () {},
          icon: const Icon(Icons.fingerprint, color: _accent),
          label: const Text('Unlock with fingerprint', style: TextStyle(color: _ink)),
          style: OutlinedButton.styleFrom(shape: RoundedRectangleBorder(borderRadius: BorderRadius.zero), padding: const EdgeInsets.symmetric(vertical: 12, horizontal: 16)),
        ),
        const SizedBox(height: 12),
        const Text('✓ Last sign-in 07 Dec 2026, 08:42 IST. Session valid until 15:00 IST.', style: TextStyle(color: _ok)),
      ]),
    );
  }
}

/// Flow 2: student / parent home.
class D11HomeScreen extends StatelessWidget {
  const D11HomeScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return CardlessScreen(
      number: '02',
      title: 'Parent home',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        const CardlessLabel('Monday 07 Dec 2026 · Room 8-A, Main Block 1st floor'),
        const SizedBox(height: 6),
        Text(SampleData.studentName, style: Theme.of(context).textTheme.titleLarge),
        Text('Class ${SampleData.studentClass} · Roll ${SampleData.studentRoll} · ${SampleData.studentAdmNo}',
            style: Theme.of(context).textTheme.bodySmall),
        const SizedBox(height: 16),
        const Divider(thickness: 3, color: _ink),
        const CardlessRow(label: 'Room', value: '8-A · Main Block, 1st floor'),
        const CardlessRow(label: 'Lab', value: 'Lab 2 · Science P3'),
        const CardlessRow(label: 'Comp Lab', value: 'Comp Lab 1 · P6'),
        const CardlessRow(label: 'Field', value: 'Physical Education · P7'),
        const CardlessRow(label: 'Art Room', value: 'Art · P8'),
        const SizedBox(height: 16),
        Row(children: [
          Expanded(child: _StatCell(label: 'Attendance', value: '${SampleData.attendancePercent}%')),
          Expanded(child: _StatCell(label: 'Half Yearly', value: SampleData.halfYearlyGrade)),
          Expanded(child: _StatCell(label: 'Rank', value: SampleData.halfYearlyRank)),
        ]),
        const SizedBox(height: 8),
        const Divider(thickness: 3, color: _rule),
        const CardlessRow(label: 'Today', value: 'Present · all 6 periods'),
        const CardlessRow(label: 'Next period', value: 'P4 Social Science · 10:30 · Room 8-A'),
        const CardlessRow(label: 'Fee balance', value: '₹17,625 due 10 Jan 2027', valueColor: _warn),
        const CardlessRow(label: 'Bus Route 7', value: 'Delayed 15 min today', valueColor: _warn),
        const SizedBox(height: 16),
        const CardlessLabel('Notices'),
        const SizedBox(height: 8),
        const Text('PTM on 12 Dec 2026, 10:00–13:00, Class 8-A.'),
        const SizedBox(height: 4),
        const Text('Half Yearly report card published. Grade A, rank 3 of 24.'),
      ]),
    );
  }
}

class _StatCell extends StatelessWidget {
  const _StatCell({required this.label, required this.value});
  final String label;
  final String value;
  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.all(12),
      decoration: const BoxDecoration(border: Border(right: BorderSide(color: _hairline))),
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        Text(label.toUpperCase(), style: Theme.of(context).textTheme.labelSmall),
        const SizedBox(height: 4),
        Text(value, style: const TextStyle(fontSize: 22, fontWeight: FontWeight.w700, fontFeatures: [FontFeature.tabularFigures()])),
      ]),
    );
  }
}

/// Flow 3: timetable.
class D11TimetableScreen extends StatelessWidget {
  const D11TimetableScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return CardlessScreen(
      number: '03',
      title: 'Timetable',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        const CardlessLabel('Class 8-A · Monday 07 Dec 2026'),
        const SizedBox(height: 8),
        const Divider(thickness: 3, color: _ink),
        ...SampleData.timetable.map((p) => CardlessRow(
              label: 'P${p.$1} · ${p.$2}',
              value: '${p.$3} — ${p.$4} (${p.$5})',
            )),
        const SizedBox(height: 12),
        const Text('Break 10:15–10:30 · Lunch 12:45–13:30 · School day 08:00–15:00.', style: TextStyle(color: _soft)),
        const SizedBox(height: 12),
        const Text('○ Class 9-C has no timetable published for next week yet.', style: TextStyle(color: _soft)),
      ]),
    );
  }
}

/// Flow 4: attendance.
class D11AttendanceScreen extends StatelessWidget {
  const D11AttendanceScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return CardlessScreen(
      number: '04',
      title: 'Attendance',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        const CardlessLabel('Term 2 · Class 8-A · Room 8-A'),
        const SizedBox(height: 6),
        Text('${SampleData.attendancePercent}%', style: Theme.of(context).textTheme.titleLarge),
        const Text('Riya Singh · 24 students · 21 present today, 2 absent, 1 on leave.', style: TextStyle(color: _soft)),
        const SizedBox(height: 16),
        const Divider(thickness: 3, color: _rule),
        const CardlessRow(label: 'Mon 30 Nov', value: '91.7%'),
        const CardlessRow(label: 'Tue 01 Dec', value: '95.8%'),
        const CardlessRow(label: 'Wed 02 Dec', value: '87.5%'),
        const CardlessRow(label: 'Thu 03 Dec', value: '95.8%'),
        const CardlessRow(label: 'Fri 04 Dec', value: '91.7%'),
        const CardlessRow(label: 'Sat 05 Dec', value: '100% (half day)'),
        const SizedBox(height: 12),
        const Text('⟳ Period 3 sync in progress — marked in Lab 2, last confirmed copy shown.', style: TextStyle(color: _soft)),
      ]),
    );
  }
}

/// Flow 5: results.
class D11ResultsScreen extends StatelessWidget {
  const D11ResultsScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return CardlessScreen(
      number: '05',
      title: 'Results',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        const CardlessLabel('Half Yearly · Term 1'),
        const SizedBox(height: 6),
        Text(SampleData.halfYearlyTotal, style: Theme.of(context).textTheme.titleLarge),
        Text('86.7% · Grade ${SampleData.halfYearlyGrade} · Rank ${SampleData.halfYearlyRank}', style: Theme.of(context).textTheme.bodyMedium),
        const SizedBox(height: 16),
        const Divider(thickness: 3, color: _rule),
        ...SampleData.results.map((r) => CardlessRow(label: r.$1, value: '${r.$2} / 100')),
        const SizedBox(height: 12),
        const Text('○ No library fines for Riya Singh — 0 overdue books.', style: TextStyle(color: _soft)),
      ]),
    );
  }
}

/// Flow 6: fee status.
class D11FeesScreen extends StatelessWidget {
  const D11FeesScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return CardlessScreen(
      number: '06',
      title: 'Fees',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        const CardlessLabel('Academic year 2026-27 · Annual total ₹70,500'),
        const SizedBox(height: 6),
        Text('₹${SampleData.feeBalance}', style: Theme.of(context).textTheme.titleLarge),
        const Text('Balance due · Q4 · due 10 Jan 2027', style: TextStyle(color: _soft)),
        const SizedBox(height: 8),
        const SizedBox(height: 16),
        const Divider(thickness: 3, color: _rule),
        const CardlessRow(label: 'Q1 · 05 Apr 2026', value: '₹17,625 paid · UPI · REC-2026-1042'),
        const CardlessRow(label: 'Q2 · 08 Jul 2026', value: '₹17,625 paid · UPI · REC-2026-2088'),
        const CardlessRow(label: 'Q3 · 06 Oct 2026', value: '₹17,625 paid · Card · REC-2026-3310'),
        const CardlessRow(label: 'Q4 · due 10 Jan 2027', value: '₹17,625 unpaid', valueColor: _warn),
        const SizedBox(height: 12),
        const Text('✓ Q3 payment confirmed — receipt REC-2026-3310 issued.', style: TextStyle(color: _ok)),
        const SizedBox(height: 4),
        const Text('✕ A payment attempt on 05 Dec failed (gateway timeout). No money debited; the retry succeeded.', style: TextStyle(color: _rule)),
        const SizedBox(height: 16),
        SizedBox(
          width: double.infinity,
          child: FilledButton(
            style: FilledButton.styleFrom(backgroundColor: _accent, foregroundColor: _paper, shape: RoundedRectangleBorder(borderRadius: BorderRadius.zero), padding: const EdgeInsets.symmetric(vertical: 14)),
            onPressed: () {},
            child: const Text('PAY Q4 · ₹17,625', style: TextStyle(fontWeight: FontWeight.w700)),
          ),
        ),
      ]),
    );
  }
}

/// Flow 7: notifications.
class D11NotificationsScreen extends StatelessWidget {
  const D11NotificationsScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return CardlessScreen(
      number: '07',
      title: 'Notifications',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: SampleData.notifications
            .map((n) => Padding(
                  padding: const EdgeInsets.only(bottom: 12),
                  child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                    CardlessLabel('${n.$1} · ${n.$2}'),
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

/// Flow 8: chat.
class D11ChatScreen extends StatelessWidget {
  const D11ChatScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return CardlessScreen(
      number: '08',
      title: 'Chat — Anita Sharma',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        const CardlessLabel('Class Teacher · 8-A · Room 8-A'),
        const SizedBox(height: 12),
        _chatBubble('Riya did very well in the maths quiz today, 19/20.', '06 Dec 16:32 · Read', false),
        _chatBubble('Thank you! We will revise fractions this weekend.', '06 Dec 18:05 · Read', true),
        const SizedBox(height: 12),
        const Divider(),
        const SizedBox(height: 8),
        const Text('○ 1 unread message from the school office, 07 Dec 07:50: “PTM on 12 Dec 2026, 10:00–13:00, Class 8-A.”', style: TextStyle(color: _soft)),
        const SizedBox(height: 12),
        const Text('◐ Offline: messages queue and send when the network returns. Cached timetable still visible.', style: TextStyle(color: _warn)),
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
          color: mine ? _accent : Colors.white,
          borderRadius: BorderRadius.zero,
          border: Border.all(color: _accent),
        ),
        child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
          Text(text, style: TextStyle(color: mine ? _paper : _ink)),
          const SizedBox(height: 4),
          Text(meta, style: TextStyle(fontSize: 11, color: mine ? const Color(0xFFDCEBE4) : _soft)),
        ]),
      ),
    );
  }
}

/// Flow 9: profile / security settings.
class D11ProfileScreen extends StatelessWidget {
  const D11ProfileScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return CardlessScreen(
      number: '09',
      title: 'Profile & security',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        Text(SampleData.guardianName, style: Theme.of(context).textTheme.titleLarge),
        Text('Parent of ${SampleData.studentName} · ${SampleData.guardianPhone}', style: Theme.of(context).textTheme.bodySmall),
        const SizedBox(height: 16),
        const Divider(thickness: 3, color: _rule),
        const CardlessRow(label: 'Biometric unlock', value: 'On · fingerprint'),
        const CardlessRow(label: 'Session timeout', value: '30 days on this device'),
        const CardlessRow(label: 'Notifications', value: 'Attendance, fees, results'),
        const CardlessRow(label: 'Language', value: 'English'),
        const SizedBox(height: 12),
        const Text('⊘ A parent account cannot open the admin audit log. Admin role required.', style: TextStyle(color: _rule)),
        const SizedBox(height: 16),
        SizedBox(
          width: double.infinity,
          child: OutlinedButton(
            onPressed: () {},
            style: OutlinedButton.styleFrom(shape: RoundedRectangleBorder(borderRadius: BorderRadius.zero), padding: const EdgeInsets.symmetric(vertical: 14)),
            child: const Text('SIGN OUT', style: TextStyle(color: _ink, fontWeight: FontWeight.w700)),
          ),
        ),
      ]),
    );
  }
}

/// All nine flows, in order, for the direction index.
const List<({String label, WidgetBuilder build})> d11Flows = [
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

Widget _login(BuildContext c) => const D11LoginScreen();
Widget _home(BuildContext c) => const D11HomeScreen();
Widget _timetable(BuildContext c) => const D11TimetableScreen();
Widget _attendance(BuildContext c) => const D11AttendanceScreen();
Widget _results(BuildContext c) => const D11ResultsScreen();
Widget _fees(BuildContext c) => const D11FeesScreen();
Widget _notifications(BuildContext c) => const D11NotificationsScreen();
Widget _chat(BuildContext c) => const D11ChatScreen();
Widget _profile(BuildContext c) => const D11ProfileScreen();
