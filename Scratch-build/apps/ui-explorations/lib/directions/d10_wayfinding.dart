// Direction 10 — Campus Wayfinding System (Flutter).
// Every flow starts from a place: a CSS-free schematic campus map built
// from positioned pins, a route line, and the records that live in each
// room. Teal + amber route accent on warm paper.
import 'package:flutter/material.dart';
import '../sample_data.dart';

const _ink = Color(0xFF122B2E);
const _paper = Color(0xFFF7F5EF);
const _soft = Color(0xFF4A6366);
const _hairline = Color(0xFFCFD8D3);
const _accent = Color(0xFF0F766E);
const _route = Color(0xFFD97706);
const _ok = Color(0xFF166534);
const _warn = Color(0xFF92400E);
const _mapBg = Color(0xFFDCEBE4);

ThemeData wayfindingTheme() {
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
      titleLarge: TextStyle(fontSize: 28, fontWeight: FontWeight.w800, color: _ink, letterSpacing: -0.5),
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
class WayLabel extends StatelessWidget {
  const WayLabel(this.text, {super.key});
  final String text;
  @override
  Widget build(BuildContext context) {
    return Text(text.toUpperCase(), style: Theme.of(context).textTheme.labelSmall);
  }
}

/// One ruled row: label left, value right.
class WayRow extends StatelessWidget {
  const WayRow({required this.label, required this.value, this.valueColor, super.key});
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
class WayScreen extends StatelessWidget {
  const WayScreen({required this.number, required this.title, required this.child, super.key});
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
          const Divider(thickness: 3, color: _route),
          const SizedBox(height: 16),
          child,
        ]),
      ),
    );
  }
}

/// Schematic campus map: positioned text pins on a tinted ground, with a
/// dashed amber route from the Main Gate to Room 8-A. No images.
class CampusMap extends StatelessWidget {
  const CampusMap({this.height = 220, super.key});
  final double height;
  @override
  Widget build(BuildContext context) {
    return Container(
      height: height,
      decoration: BoxDecoration(color: _mapBg, border: Border.all(color: _hairline), borderRadius: BorderRadius.circular(12)),
      child: Stack(
        children: [
          Positioned(left: 16, top: 14, child: _pin('Field', false)),
          Positioned(right: 16, top: 52, child: _pin('Lab Block', false)),
          Positioned(left: 110, top: 92, child: _pin('Main Block · 8-A', true)),
          Positioned(right: 20, bottom: 52, child: _pin('Art Room', false)),
          Positioned(left: 16, bottom: 14, child: _pin('Main Gate', false)),
          Positioned(left: 120, bottom: 14, child: _pin('Bus Bay · Route 7', false)),
          Positioned(
            left: 24, bottom: 64, right: 24,
            child: Container(height: 0, decoration: const BoxDecoration(border: Border(top: BorderSide(color: _route, width: 3, style: BorderStyle.solid)))),
          ),
        ],
      ),
    );
  }

  Widget _pin(String label, bool here) {
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 5),
      decoration: BoxDecoration(
        color: Colors.white,
        border: Border.all(color: here ? _route : _accent, width: 2),
        borderRadius: BorderRadius.circular(999),
      ),
      child: Text(label, style: TextStyle(fontSize: 12, fontWeight: FontWeight.w700, color: here ? _route : _ink)),
    );
  }
}

/// Flow 1: login with biometric re-entry.
class D10LoginScreen extends StatelessWidget {
  const D10LoginScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return WayScreen(
      number: '01',
      title: 'Login',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        const Text('GHS', style: TextStyle(fontSize: 48, fontWeight: FontWeight.w800, color: _accent, letterSpacing: -2)),
        Text(SampleData.schoolName, style: Theme.of(context).textTheme.titleMedium),
        const Text('Main Campus · 14 Rosewood Lane, Bengaluru 560001', style: TextStyle(color: _soft)),
        const SizedBox(height: 16),
        const CampusMap(height: 200),
        const SizedBox(height: 6),
        const Text('You are signing in at the Main Gate. Nearest place: Main Block, Ground Floor, 2 min walk.', style: TextStyle(color: _soft)),
        const SizedBox(height: 20),
        const WayLabel('Parent account'),
        const SizedBox(height: 8),
        TextField(decoration: const InputDecoration(border: OutlineInputBorder(), labelText: 'Phone or email'), controller: TextEditingController(text: '+91 98765 00001')),
        const SizedBox(height: 12),
        TextField(decoration: const InputDecoration(border: OutlineInputBorder(), labelText: 'Password'), obscureText: true, controller: TextEditingController(text: 'password')),
        const SizedBox(height: 16),
        SizedBox(
          width: double.infinity,
          child: FilledButton(
            style: FilledButton.styleFrom(backgroundColor: _accent, foregroundColor: _paper, shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(999)), padding: const EdgeInsets.symmetric(vertical: 14)),
            onPressed: () {},
            child: const Text('SIGN IN', style: TextStyle(fontWeight: FontWeight.w700)),
          ),
        ),
        const SizedBox(height: 20),
        const Divider(),
        const SizedBox(height: 12),
        const WayLabel('Biometric re-entry'),
        const SizedBox(height: 8),
        const Text('Welcome back, Rajesh Singh. Confirm with your fingerprint to reopen the parent home. No password needed for 30 days on this device.'),
        const SizedBox(height: 12),
        OutlinedButton.icon(
          onPressed: () {},
          icon: const Icon(Icons.fingerprint, color: _accent),
          label: const Text('Unlock with fingerprint', style: TextStyle(color: _ink)),
          style: OutlinedButton.styleFrom(shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(999)), padding: const EdgeInsets.symmetric(vertical: 12, horizontal: 16)),
        ),
        const SizedBox(height: 12),
        const Text('✓ Last sign-in 07 Dec 2026, 08:42 IST. Session valid until 15:00 IST.', style: TextStyle(color: _ok)),
      ]),
    );
  }
}

/// Flow 2: student / parent home.
class D10HomeScreen extends StatelessWidget {
  const D10HomeScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return WayScreen(
      number: '02',
      title: 'Parent home',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        const WayLabel('Monday 07 Dec 2026 · Room 8-A, Main Block 1st floor'),
        const SizedBox(height: 6),
        Text(SampleData.studentName, style: Theme.of(context).textTheme.titleLarge),
        Text('Class ${SampleData.studentClass} · Roll ${SampleData.studentRoll} · ${SampleData.studentAdmNo}',
            style: Theme.of(context).textTheme.bodySmall),
        const SizedBox(height: 16),
        const CampusMap(height: 180),
        const SizedBox(height: 12),
        const Text('Route today: 8-A → Lab 2 → 8-A → Comp Lab 1 → Field → Art Room. 3 room changes.', style: TextStyle(color: _soft)),
        const SizedBox(height: 16),
        Row(children: [
          Expanded(child: _StatCell(label: 'Attendance', value: '${SampleData.attendancePercent}%')),
          Expanded(child: _StatCell(label: 'Half Yearly', value: SampleData.halfYearlyGrade)),
          Expanded(child: _StatCell(label: 'Rank', value: SampleData.halfYearlyRank)),
        ]),
        const SizedBox(height: 8),
        const Divider(thickness: 3, color: _route),
        const WayRow(label: 'Today', value: 'Present · all 6 periods'),
        const WayRow(label: 'Next period', value: 'P4 Social Science · 10:30 · Room 8-A'),
        const WayRow(label: 'Fee balance', value: '₹17,625 due 10 Jan 2027', valueColor: _warn),
        const WayRow(label: 'Bus Route 7', value: 'Delayed 15 min today', valueColor: _warn),
        const SizedBox(height: 16),
        const WayLabel('Notices'),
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
        Text(value, style: const TextStyle(fontSize: 22, fontWeight: FontWeight.w800, fontFeatures: [FontFeature.tabularFigures()])),
      ]),
    );
  }
}

/// Flow 3: timetable.
class D10TimetableScreen extends StatelessWidget {
  const D10TimetableScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return WayScreen(
      number: '03',
      title: 'Timetable',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        const WayLabel('Class 8-A · Monday 07 Dec 2026'),
        const SizedBox(height: 8),
        const CampusMap(height: 160),
        const SizedBox(height: 12),
        ...SampleData.timetable.map((p) => WayRow(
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
class D10AttendanceScreen extends StatelessWidget {
  const D10AttendanceScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return WayScreen(
      number: '04',
      title: 'Attendance',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        const WayLabel('Term 2 · Class 8-A · Room 8-A'),
        const SizedBox(height: 6),
        Text('${SampleData.attendancePercent}%', style: Theme.of(context).textTheme.titleLarge),
        const Text('Riya Singh · 24 students · 21 present today, 2 absent, 1 on leave.', style: TextStyle(color: _soft)),
        const SizedBox(height: 16),
        const Divider(thickness: 3, color: _route),
        const WayRow(label: 'Mon 30 Nov', value: '91.7%'),
        const WayRow(label: 'Tue 01 Dec', value: '95.8%'),
        const WayRow(label: 'Wed 02 Dec', value: '87.5%'),
        const WayRow(label: 'Thu 03 Dec', value: '95.8%'),
        const WayRow(label: 'Fri 04 Dec', value: '91.7%'),
        const WayRow(label: 'Sat 05 Dec', value: '100% (half day)'),
        const SizedBox(height: 12),
        const Text('⟳ Period 3 sync in progress — marked in Lab 2, last confirmed copy shown.', style: TextStyle(color: _soft)),
      ]),
    );
  }
}

/// Flow 5: results.
class D10ResultsScreen extends StatelessWidget {
  const D10ResultsScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return WayScreen(
      number: '05',
      title: 'Results',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        const WayLabel('Half Yearly · Term 1'),
        const SizedBox(height: 6),
        Text(SampleData.halfYearlyTotal, style: Theme.of(context).textTheme.titleLarge),
        Text('86.7% · Grade ${SampleData.halfYearlyGrade} · Rank ${SampleData.halfYearlyRank}', style: Theme.of(context).textTheme.bodyMedium),
        const SizedBox(height: 16),
        const Divider(thickness: 3, color: _route),
        ...SampleData.results.map((r) => WayRow(label: r.$1, value: '${r.$2} / 100')),
        const SizedBox(height: 12),
        const Text('○ No library fines for Riya Singh — 0 overdue books.', style: TextStyle(color: _soft)),
      ]),
    );
  }
}

/// Flow 6: fee status.
class D10FeesScreen extends StatelessWidget {
  const D10FeesScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return WayScreen(
      number: '06',
      title: 'Fees',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        const WayLabel('Academic year 2026-27 · Annual total ₹70,500'),
        const SizedBox(height: 6),
        Text('₹${SampleData.feeBalance}', style: Theme.of(context).textTheme.titleLarge),
        const Text('Balance due · Q4 · due 10 Jan 2027', style: TextStyle(color: _soft)),
        const SizedBox(height: 8),
        const Text('Fee office: Main Block, Ground Floor. Pay online, or walk in before 15:00.', style: TextStyle(color: _soft)),
        const SizedBox(height: 16),
        const Divider(thickness: 3, color: _route),
        const WayRow(label: 'Q1 · 05 Apr 2026', value: '₹17,625 paid · UPI · REC-2026-1042'),
        const WayRow(label: 'Q2 · 08 Jul 2026', value: '₹17,625 paid · UPI · REC-2026-2088'),
        const WayRow(label: 'Q3 · 06 Oct 2026', value: '₹17,625 paid · Card · REC-2026-3310'),
        const WayRow(label: 'Q4 · due 10 Jan 2027', value: '₹17,625 unpaid', valueColor: _warn),
        const SizedBox(height: 12),
        const Text('✓ Q3 payment confirmed — receipt REC-2026-3310 issued.', style: TextStyle(color: _ok)),
        const SizedBox(height: 4),
        const Text('✕ A payment attempt on 05 Dec failed (gateway timeout). No money debited; the retry succeeded.', style: TextStyle(color: _route)),
        const SizedBox(height: 16),
        SizedBox(
          width: double.infinity,
          child: FilledButton(
            style: FilledButton.styleFrom(backgroundColor: _accent, foregroundColor: _paper, shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(999)), padding: const EdgeInsets.symmetric(vertical: 14)),
            onPressed: () {},
            child: const Text('PAY Q4 · ₹17,625', style: TextStyle(fontWeight: FontWeight.w700)),
          ),
        ),
      ]),
    );
  }
}

/// Flow 7: notifications.
class D10NotificationsScreen extends StatelessWidget {
  const D10NotificationsScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return WayScreen(
      number: '07',
      title: 'Notifications',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: SampleData.notifications
            .map((n) => Padding(
                  padding: const EdgeInsets.only(bottom: 12),
                  child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                    WayLabel('${n.$1} · ${n.$2}'),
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
class D10ChatScreen extends StatelessWidget {
  const D10ChatScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return WayScreen(
      number: '08',
      title: 'Chat — Anita Sharma',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        const WayLabel('Class Teacher · 8-A · Room 8-A'),
        const SizedBox(height: 12),
        _chatBubble('Riya did very well in the maths quiz today, 19/20.', '06 Dec 16:32 · Read', false),
        _chatBubble('Thank you! We will revise fractions this weekend.', '06 Dec 18:05 · Read', true),
        const SizedBox(height: 12),
        const Divider(),
        const SizedBox(height: 8),
        const Text('○ 1 unread message from the school office, 07 Dec 07:50: “PTM on 12 Dec 2026, 10:00–13:00, Class 8-A.”', style: TextStyle(color: _soft)),
        const SizedBox(height: 12),
        const Text('◐ Offline: messages queue and send when the network returns. Cached timetable still shows Room 8-A.', style: TextStyle(color: _warn)),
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
          borderRadius: BorderRadius.circular(16),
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
class D10ProfileScreen extends StatelessWidget {
  const D10ProfileScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return WayScreen(
      number: '09',
      title: 'Profile & security',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        Text(SampleData.guardianName, style: Theme.of(context).textTheme.titleLarge),
        Text('Parent of ${SampleData.studentName} · ${SampleData.guardianPhone}', style: Theme.of(context).textTheme.bodySmall),
        const SizedBox(height: 16),
        const Divider(thickness: 3, color: _route),
        const WayRow(label: 'Biometric unlock', value: 'On · fingerprint'),
        const WayRow(label: 'Session timeout', value: '30 days on this device'),
        const WayRow(label: 'Notifications', value: 'Attendance, fees, results'),
        const WayRow(label: 'Language', value: 'English'),
        const SizedBox(height: 12),
        const Text('⊘ A parent account cannot open the admin audit log. Admin role required.', style: TextStyle(color: _route)),
        const SizedBox(height: 16),
        SizedBox(
          width: double.infinity,
          child: OutlinedButton(
            onPressed: () {},
            style: OutlinedButton.styleFrom(shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(999)), padding: const EdgeInsets.symmetric(vertical: 14)),
            child: const Text('SIGN OUT', style: TextStyle(color: _ink, fontWeight: FontWeight.w700)),
          ),
        ),
      ]),
    );
  }
}

/// All nine flows, in order, for the direction index.
const List<({String label, WidgetBuilder build})> d10Flows = [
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

Widget _login(BuildContext c) => const D10LoginScreen();
Widget _home(BuildContext c) => const D10HomeScreen();
Widget _timetable(BuildContext c) => const D10TimetableScreen();
Widget _attendance(BuildContext c) => const D10AttendanceScreen();
Widget _results(BuildContext c) => const D10ResultsScreen();
Widget _fees(BuildContext c) => const D10FeesScreen();
Widget _notifications(BuildContext c) => const D10NotificationsScreen();
Widget _chat(BuildContext c) => const D10ChatScreen();
Widget _profile(BuildContext c) => const D10ProfileScreen();
