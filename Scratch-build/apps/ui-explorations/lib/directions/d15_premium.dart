// Direction 15 — Premium Institutional Suite (Flutter).
// Ivory + deep navy + restrained gold, serif-style display hierarchy,
// hairline gold rules, polished tables, calm executive tone. Covers all
// nine required mobile flows with the canonical sample data.
import 'package:flutter/material.dart';
import '../sample_data.dart';

const _navy = Color(0xFF14213D);
const _paper = Color(0xFFF7F5F0);
const _soft = Color(0xFF5A6478);
const _card = Color(0xFFFFFFFF);
const _gold = Color(0xFFB08D3C);
const _goldDeep = Color(0xFF8A6D2B);
const _hairline = Color(0xFFDDD5C0);
const _ok = Color(0xFF1F6B4A);
const _bad = Color(0xFF9C2B2B);

ThemeData premiumTheme() {
  return ThemeData(
    fontFamily: 'Roboto',
    colorScheme: const ColorScheme.light(
      primary: _navy,
      onPrimary: _card,
      secondary: _gold,
      surface: _card,
      onSurface: _navy,
    ),
    scaffoldBackgroundColor: _paper,
    textTheme: const TextTheme(
      titleLarge: TextStyle(fontSize: 28, fontWeight: FontWeight.w600, color: _navy, letterSpacing: -0.5, fontFamily: 'Georgia'),
      titleMedium: TextStyle(fontSize: 18, fontWeight: FontWeight.w600, color: _navy, fontFamily: 'Georgia'),
      bodyMedium: TextStyle(fontSize: 15, color: _navy),
      bodySmall: TextStyle(fontSize: 13, color: _soft),
      labelSmall: TextStyle(fontSize: 11, fontWeight: FontWeight.w600, letterSpacing: 1.6, color: _soft),
    ).apply(fontFamily: 'Roboto'),
    appBarTheme: const AppBarTheme(
      backgroundColor: _paper,
      foregroundColor: _navy,
      elevation: 0,
      centerTitle: false,
      titleTextStyle: TextStyle(fontSize: 17, fontWeight: FontWeight.w600, color: _navy, fontFamily: 'Georgia'),
    ),
    dividerTheme: const DividerThemeData(color: _hairline, thickness: 1, space: 1),
  );
}

/// Uppercase letterspaced label used on every screen.
class GoldLabel extends StatelessWidget {
  const GoldLabel(this.text, {super.key});
  final String text;
  @override
  Widget build(BuildContext context) {
    return Text(text.toUpperCase(), style: Theme.of(context).textTheme.labelSmall?.copyWith(color: _goldDeep));
  }
}

/// One hairline-ruled row: label left, value right.
class PremiumRow extends StatelessWidget {
  const PremiumRow({required this.label, required this.value, this.valueColor, super.key});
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
                    style: TextStyle(fontSize: 15, color: valueColor ?? _navy, fontFeatures: const [FontFeature.tabularFigures()])),
              ),
            ],
          ),
        ),
        const Divider(height: 1),
      ],
    );
  }
}

/// Screen shell: serif header, gold rule, scrollable body.
class PremiumScreen extends StatelessWidget {
  const PremiumScreen({required this.number, required this.title, required this.child, super.key});
  final String number;
  final String title;
  final Widget child;
  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: Text('$number — $title')),
      body: SingleChildScrollView(
        padding: const EdgeInsets.fromLTRB(20, 8, 20, 32),
        child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
          const Divider(thickness: 1, color: _gold),
          const SizedBox(height: 16),
          child,
        ]),
      ),
    );
  }
}

/// Flow 1: login with biometric re-entry.
class D15LoginScreen extends StatelessWidget {
  const D15LoginScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return PremiumScreen(
      number: '01',
      title: 'Sign in',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        const Text('Greenwood High', style: TextStyle(fontSize: 30, fontWeight: FontWeight.w600, color: _navy, fontFamily: 'Georgia')),
        const Text('Main Campus · Bengaluru · Est. for the 2026–27 academic year', style: TextStyle(color: _soft, fontStyle: FontStyle.italic)),
        const SizedBox(height: 24),
        const GoldLabel('Parent account'),
        const SizedBox(height: 8),
        TextField(decoration: const InputDecoration(border: OutlineInputBorder(), labelText: 'Phone or email'), controller: TextEditingController(text: '+91 98765 00001')),
        const SizedBox(height: 12),
        TextField(decoration: const InputDecoration(border: OutlineInputBorder(), labelText: 'Password'), obscureText: true, controller: TextEditingController(text: 'password')),
        const SizedBox(height: 16),
        SizedBox(
          width: double.infinity,
          child: FilledButton(
            style: FilledButton.styleFrom(backgroundColor: _navy, foregroundColor: _card, shape: const RoundedRectangleBorder(), padding: const EdgeInsets.symmetric(vertical: 15)),
            onPressed: () {},
            child: const Text('SIGN IN', style: TextStyle(fontWeight: FontWeight.w600, letterSpacing: 1.2)),
          ),
        ),
        const SizedBox(height: 20),
        const Divider(color: _gold),
        const SizedBox(height: 12),
        const GoldLabel('Biometric re-entry'),
        const SizedBox(height: 8),
        const Text('Welcome back, Rajesh Singh. Confirm with your fingerprint to reopen the parent home. No password needed for 30 days on this device.'),
        const SizedBox(height: 12),
        OutlinedButton.icon(
          onPressed: () {},
          icon: const Icon(Icons.fingerprint, color: _goldDeep),
          label: const Text('Unlock with fingerprint', style: TextStyle(color: _navy)),
          style: OutlinedButton.styleFrom(shape: const RoundedRectangleBorder(), padding: const EdgeInsets.symmetric(vertical: 12, horizontal: 16)),
        ),
        const SizedBox(height: 12),
        const Text('Last sign-in 07 Dec 2026, 08:42 IST. Session valid until 15:00 IST.', style: TextStyle(color: _ok)),
      ]),
    );
  }
}

/// Flow 2: student / parent home with an executive summary line.
class D15HomeScreen extends StatelessWidget {
  const D15HomeScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return PremiumScreen(
      number: '02',
      title: 'Parent home',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        const GoldLabel('Monday 07 Dec 2026 · Term 2'),
        const SizedBox(height: 6),
        Text(SampleData.studentName, style: Theme.of(context).textTheme.titleLarge),
        Text('Class ${SampleData.studentClass} · Roll ${SampleData.studentRoll} · ${SampleData.studentAdmNo}', style: Theme.of(context).textTheme.bodySmall),
        const SizedBox(height: 16),
        Container(
          padding: const EdgeInsets.all(18),
          color: _navy,
          child: const Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
            Text('AT A GLANCE', style: TextStyle(color: _gold, fontWeight: FontWeight.w600, letterSpacing: 1.6, fontSize: 11)),
            SizedBox(height: 8),
            Text('Riya is present today, on track with fees, and ranked 3rd of 24 in the Half Yearly. The only item needing attention is the Q4 instalment due 10 Jan 2027.',
                style: TextStyle(color: Colors.white, fontSize: 16, fontFamily: 'Georgia')),
          ]),
        ),
        const SizedBox(height: 16),
        Row(children: [
          Expanded(child: _StatCell(label: 'Attendance', value: '${SampleData.attendancePercent}%')),
          Expanded(child: _StatCell(label: 'Half Yearly', value: SampleData.halfYearlyGrade)),
          Expanded(child: _StatCell(label: 'Rank', value: SampleData.halfYearlyRank)),
        ]),
        const SizedBox(height: 8),
        const Divider(thickness: 1, color: _gold),
        const PremiumRow(label: 'Today', value: 'Present · all 6 periods'),
        const PremiumRow(label: 'Next period', value: 'P4 Social Science · 10:30'),
        const PremiumRow(label: 'Fee balance', value: '₹17,625 due 10 Jan 2027', valueColor: _goldDeep),
        const PremiumRow(label: 'Bus Route 7', value: 'Delayed 15 min today', valueColor: _goldDeep),
        const SizedBox(height: 16),
        const GoldLabel('Notices'),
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
      padding: const EdgeInsets.all(14),
      decoration: const BoxDecoration(border: Border(right: BorderSide(color: _hairline))),
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        Text(label.toUpperCase(), style: Theme.of(context).textTheme.labelSmall),
        const SizedBox(height: 4),
        Text(value, style: const TextStyle(fontSize: 24, fontWeight: FontWeight.w600, fontFamily: 'Georgia', fontFeatures: [FontFeature.tabularFigures()])),
      ]),
    );
  }
}

/// Flow 3: timetable.
class D15TimetableScreen extends StatelessWidget {
  const D15TimetableScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return PremiumScreen(
      number: '03',
      title: 'Timetable',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        const GoldLabel('Class 8-A · Monday 07 Dec 2026'),
        const SizedBox(height: 8),
        ...SampleData.timetable.map((p) => PremiumRow(
              label: 'P${p.$1} · ${p.$2}',
              value: '${p.$3} — ${p.$4} (${p.$5})',
            )),
        const SizedBox(height: 12),
        const Text('Break 10:15–10:30 · Lunch 12:45–13:30 · School day 08:00–15:00.', style: TextStyle(color: _soft, fontStyle: FontStyle.italic)),
        const SizedBox(height: 12),
        const Text('Note: Class 9-C has no timetable published for next week yet.', style: TextStyle(color: _soft)),
      ]),
    );
  }
}

/// Flow 4: attendance.
class D15AttendanceScreen extends StatelessWidget {
  const D15AttendanceScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return PremiumScreen(
      number: '04',
      title: 'Attendance',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        const GoldLabel('Term 2 · Class 8-A'),
        const SizedBox(height: 6),
        Text('${SampleData.attendancePercent}%', style: Theme.of(context).textTheme.titleLarge),
        const Text('Riya Singh · 24 students · 21 present today, 2 absent, 1 on leave.', style: TextStyle(color: _soft)),
        const SizedBox(height: 16),
        const Divider(thickness: 1, color: _gold),
        const PremiumRow(label: 'Mon 30 Nov', value: '91.7%'),
        const PremiumRow(label: 'Tue 01 Dec', value: '95.8%'),
        const PremiumRow(label: 'Wed 02 Dec', value: '87.5%'),
        const PremiumRow(label: 'Thu 03 Dec', value: '95.8%'),
        const PremiumRow(label: 'Fri 04 Dec', value: '91.7%'),
        const PremiumRow(label: 'Sat 05 Dec', value: '100% (half day)'),
        const SizedBox(height: 12),
        const Text('Period 3 sync in progress — last confirmed copy shown.', style: TextStyle(color: _soft)),
      ]),
    );
  }
}

/// Flow 5: results.
class D15ResultsScreen extends StatelessWidget {
  const D15ResultsScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return PremiumScreen(
      number: '05',
      title: 'Results',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        const GoldLabel('Half Yearly · Term 1'),
        const SizedBox(height: 6),
        Text(SampleData.halfYearlyTotal, style: Theme.of(context).textTheme.titleLarge),
        Text('86.7% · Grade ${SampleData.halfYearlyGrade} · Rank ${SampleData.halfYearlyRank}', style: Theme.of(context).textTheme.bodyMedium),
        const SizedBox(height: 16),
        const Divider(thickness: 1, color: _gold),
        ...SampleData.results.map((r) => PremiumRow(label: r.$1, value: '${r.$2} / 100')),
        const SizedBox(height: 12),
        const Text('No library fines for Riya Singh — 0 overdue books.', style: TextStyle(color: _soft)),
      ]),
    );
  }
}

/// Flow 6: fee status.
class D15FeesScreen extends StatelessWidget {
  const D15FeesScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return PremiumScreen(
      number: '06',
      title: 'Fees',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        const GoldLabel('Academic year 2026-27 · Annual total ₹70,500'),
        const SizedBox(height: 6),
        Text('₹${SampleData.feeBalance}', style: Theme.of(context).textTheme.titleLarge),
        const Text('Balance due · Q4 · due 10 Jan 2027', style: TextStyle(color: _soft)),
        const SizedBox(height: 16),
        const Divider(thickness: 1, color: _gold),
        const PremiumRow(label: 'Q1 · 05 Apr 2026', value: '₹17,625 paid · UPI · REC-2026-1042'),
        const PremiumRow(label: 'Q2 · 08 Jul 2026', value: '₹17,625 paid · UPI · REC-2026-2088'),
        const PremiumRow(label: 'Q3 · 06 Oct 2026', value: '₹17,625 paid · Card · REC-2026-3310'),
        const PremiumRow(label: 'Q4 · due 10 Jan 2027', value: '₹17,625 unpaid', valueColor: _goldDeep),
        const SizedBox(height: 8),
        const LinearProgressIndicator(value: 0.75, minHeight: 6, backgroundColor: _hairline, valueColor: AlwaysStoppedAnimation<Color>(_gold)),
        const SizedBox(height: 8),
        const Text('75% collected — ₹52,875 of ₹70,500.', style: TextStyle(color: _soft)),
        const SizedBox(height: 12),
        const Text('Q3 payment confirmed — receipt REC-2026-3310 issued.', style: TextStyle(color: _ok)),
        const SizedBox(height: 4),
        const Text('A payment attempt on 05 Dec failed (gateway timeout). No money debited; the retry succeeded.', style: TextStyle(color: _bad)),
        const SizedBox(height: 16),
        SizedBox(
          width: double.infinity,
          child: FilledButton(
            style: FilledButton.styleFrom(backgroundColor: _navy, foregroundColor: _card, shape: const RoundedRectangleBorder(), padding: const EdgeInsets.symmetric(vertical: 15)),
            onPressed: () {},
            child: const Text('PAY Q4 · ₹17,625', style: TextStyle(fontWeight: FontWeight.w600, letterSpacing: 1.2)),
          ),
        ),
      ]),
    );
  }
}

/// Flow 7: notifications.
class D15NotificationsScreen extends StatelessWidget {
  const D15NotificationsScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return PremiumScreen(
      number: '07',
      title: 'Notifications',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: SampleData.notifications
            .map((n) => Padding(
                  padding: const EdgeInsets.only(bottom: 14),
                  child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                    GoldLabel('${n.$1} · ${n.$2}'),
                    const SizedBox(height: 4),
                    Text(n.$3, style: const TextStyle(fontSize: 15)),
                    const SizedBox(height: 14),
                    const Divider(height: 1),
                  ]),
                ))
            .toList(),
      ),
    );
  }
}

/// Flow 8: chat.
class D15ChatScreen extends StatelessWidget {
  const D15ChatScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return PremiumScreen(
      number: '08',
      title: 'Chat — Anita Sharma',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        const GoldLabel('Class Teacher · 8-A'),
        const SizedBox(height: 14),
        _bubble('Riya did very well in the maths quiz today, 19/20.', '06 Dec 16:32 · Read', false),
        _bubble('Thank you! We will revise fractions this weekend.', '06 Dec 18:05 · Read', true),
        const SizedBox(height: 12),
        const Divider(),
        const SizedBox(height: 8),
        const Text('1 unread message from the school office, 07 Dec 07:50: “PTM on 12 Dec 2026, 10:00–13:00, Class 8-A.”', style: TextStyle(color: _soft)),
        const SizedBox(height: 12),
        const Text('Offline: messages queue and send when the network returns.', style: TextStyle(color: _goldDeep)),
      ]),
    );
  }

  Widget _bubble(String text, String meta, bool mine) {
    return Align(
      alignment: mine ? Alignment.centerRight : Alignment.centerLeft,
      child: Container(
        constraints: const BoxConstraints(maxWidth: 280),
        margin: const EdgeInsets.only(bottom: 10),
        padding: const EdgeInsets.all(14),
        decoration: BoxDecoration(
          color: mine ? _navy : _card,
          border: Border.all(color: _hairline),
        ),
        child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
          Text(text, style: TextStyle(color: mine ? _card : _navy)),
          const SizedBox(height: 4),
          Text(meta, style: TextStyle(fontSize: 11, color: mine ? const Color(0xFFCCCCCC) : _soft)),
        ]),
      ),
    );
  }
}

/// Flow 9: profile / security settings.
class D15ProfileScreen extends StatelessWidget {
  const D15ProfileScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return PremiumScreen(
      number: '09',
      title: 'Profile & security',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        Text(SampleData.guardianName, style: Theme.of(context).textTheme.titleLarge),
        Text('Parent of ${SampleData.studentName} · ${SampleData.guardianPhone}', style: Theme.of(context).textTheme.bodySmall),
        const SizedBox(height: 16),
        const Divider(thickness: 1, color: _gold),
        const PremiumRow(label: 'Biometric unlock', value: 'On · fingerprint'),
        const PremiumRow(label: 'Session timeout', value: '30 days on this device'),
        const PremiumRow(label: 'Notifications', value: 'Attendance, fees, results'),
        const PremiumRow(label: 'Language', value: 'English'),
        const SizedBox(height: 12),
        const Text('A parent account cannot open the admin audit log. Admin role required.', style: TextStyle(color: _bad)),
        const SizedBox(height: 16),
        SizedBox(
          width: double.infinity,
          child: OutlinedButton(
            onPressed: () {},
            style: OutlinedButton.styleFrom(shape: const RoundedRectangleBorder(), padding: const EdgeInsets.symmetric(vertical: 15)),
            child: const Text('SIGN OUT', style: TextStyle(color: _navy, fontWeight: FontWeight.w600, letterSpacing: 1.2)),
          ),
        ),
      ]),
    );
  }
}

/// All nine flows, in order, for the direction index.
const List<({String label, WidgetBuilder build})> d15Flows = [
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

Widget _login(BuildContext c) => const D15LoginScreen();
Widget _home(BuildContext c) => const D15HomeScreen();
Widget _timetable(BuildContext c) => const D15TimetableScreen();
Widget _attendance(BuildContext c) => const D15AttendanceScreen();
Widget _results(BuildContext c) => const D15ResultsScreen();
Widget _fees(BuildContext c) => const D15FeesScreen();
Widget _notifications(BuildContext c) => const D15NotificationsScreen();
Widget _chat(BuildContext c) => const D15ChatScreen();
Widget _profile(BuildContext c) => const D15ProfileScreen();
