// Direction 02 — Modern Academic Editorial (Flutter).
// Serif display headlines, generous whitespace, small-caps kickers,
// pull-quote accents, one calm green. Covers all nine required flows.
import 'package:flutter/material.dart';
import '../sample_data.dart';

const _ink = Color(0xFF211C15);
const _paper = Color(0xFFFBF8F1);
const _soft = Color(0xFF5C5546);
const _hairline = Color(0xFFDDD3C0);
const _accent = Color(0xFF1F4D3A);
const _gold = Color(0xFF9A6B1F);
const _ok = Color(0xFF1F5C33);
const _warn = Color(0xFF8A5A00);
const _bad = Color(0xFFA31621);
const _panel = Color(0xFFFFFDF8);

ThemeData editorialTheme() {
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
      titleLarge: TextStyle(fontSize: 32, fontWeight: FontWeight.w700, color: _ink, fontStyle: FontStyle.italic, letterSpacing: -0.5),
      titleMedium: TextStyle(fontSize: 20, fontWeight: FontWeight.w700, color: _ink, fontStyle: FontStyle.italic),
      bodyMedium: TextStyle(fontSize: 16, color: _ink, height: 1.6),
      bodySmall: TextStyle(fontSize: 14, color: _soft, height: 1.5),
      labelSmall: TextStyle(fontSize: 12, fontWeight: FontWeight.w700, letterSpacing: 2.0, color: _gold),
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

/// Small-caps gold kicker used above every headline.
class Kicker extends StatelessWidget {
  const Kicker(this.text, {super.key});
  final String text;
  @override
  Widget build(BuildContext context) {
    return Text(text.toUpperCase(), style: Theme.of(context).textTheme.labelSmall);
  }
}

/// One editorial row: soft label left, value right, hairline below.
class EditorialRow extends StatelessWidget {
  const EditorialRow({required this.label, required this.value, this.valueColor, super.key});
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
              SizedBox(width: 132, child: Text(label, style: Theme.of(context).textTheme.bodySmall)),
              Expanded(
                child: Text(value,
                    textAlign: TextAlign.right,
                    style: TextStyle(fontSize: 16, color: valueColor ?? _ink, fontFeatures: const [FontFeature.tabularFigures()])),
              ),
            ],
          ),
        ),
        const Divider(height: 1),
      ],
    );
  }
}

/// Screen shell: kicker, serif headline, generous spacing, scrollable body.
class EditorialScreen extends StatelessWidget {
  const EditorialScreen({required this.kicker, required this.title, required this.child, super.key});
  final String kicker;
  final String title;
  final Widget child;
  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: Text(title)),
      body: SingleChildScrollView(
        padding: const EdgeInsets.fromLTRB(24, 16, 24, 40),
        child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
          Kicker(kicker),
          const SizedBox(height: 10),
          Text(title, style: Theme.of(context).textTheme.titleLarge),
          const SizedBox(height: 20),
          child,
        ]),
      ),
    );
  }
}

/// A large serif number with a soft caption, the editorial stat block.
class HeadlineStat extends StatelessWidget {
  const HeadlineStat({required this.label, required this.value, required this.sub, super.key});
  final String label;
  final String value;
  final String sub;
  @override
  Widget build(BuildContext context) {
    return Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
      Container(height: 3, color: _ink),
      const SizedBox(height: 10),
      Text(label.toUpperCase(), style: Theme.of(context).textTheme.labelSmall?.copyWith(color: _soft)),
      const SizedBox(height: 6),
      Text(value,
          style: const TextStyle(fontSize: 30, fontWeight: FontWeight.w700, fontStyle: FontStyle.italic, color: _ink, fontFeatures: [FontFeature.tabularFigures()])),
      const SizedBox(height: 4),
      Text(sub, style: Theme.of(context).textTheme.bodySmall),
    ]);
  }
}

/// Flow 1: login with biometric re-entry.
class D02LoginScreen extends StatelessWidget {
  const D02LoginScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return EditorialScreen(
      kicker: 'Chapter One',
      title: 'The front door',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        const Text('Greenwood High School', style: TextStyle(fontSize: 22, fontWeight: FontWeight.w700, fontStyle: FontStyle.italic)),
        const Text('Main Campus · Bengaluru · Academic year 2026–27 · Term 2', style: TextStyle(color: _soft)),
        const SizedBox(height: 20),
        Container(
          padding: const EdgeInsets.only(left: 16),
          decoration: const BoxDecoration(border: Border(left: BorderSide(color: _gold, width: 3))),
          child: const Text('“A calm entry sets the tone for the whole day.”',
              style: TextStyle(fontSize: 20, fontStyle: FontStyle.italic, color: _accent, height: 1.4)),
        ),
        const SizedBox(height: 28),
        const Kicker('Parent account'),
        const SizedBox(height: 10),
        TextField(decoration: const InputDecoration(border: OutlineInputBorder(), labelText: 'Phone or email'), controller: TextEditingController(text: '+91 98765 00001')),
        const SizedBox(height: 14),
        TextField(decoration: const InputDecoration(border: OutlineInputBorder(), labelText: 'Password'), obscureText: true, controller: TextEditingController(text: 'password')),
        const SizedBox(height: 18),
        SizedBox(
          width: double.infinity,
          child: FilledButton(
            style: FilledButton.styleFrom(backgroundColor: _accent, foregroundColor: _paper, shape: const RoundedRectangleBorder(borderRadius: BorderRadius.all(Radius.circular(999))), padding: const EdgeInsets.symmetric(vertical: 15)),
            onPressed: () {},
            child: const Text('Sign in  →', style: TextStyle(fontWeight: FontWeight.w700)),
          ),
        ),
        const SizedBox(height: 24),
        const Divider(),
        const SizedBox(height: 14),
        const Kicker('Biometric re-entry'),
        const SizedBox(height: 8),
        const Text('Welcome back, Rajesh Singh. Confirm with your fingerprint to reopen the parent home. No password needed for 30 days on this device.'),
        const SizedBox(height: 14),
        OutlinedButton.icon(
          onPressed: () {},
          icon: const Icon(Icons.fingerprint, color: _accent),
          label: const Text('Unlock with fingerprint', style: TextStyle(color: _ink)),
          style: OutlinedButton.styleFrom(shape: const RoundedRectangleBorder(borderRadius: BorderRadius.all(Radius.circular(999))), padding: const EdgeInsets.symmetric(vertical: 12, horizontal: 18)),
        ),
        const SizedBox(height: 14),
        const Text('✓ Last sign-in 07 Dec 2026, 08:42 IST. Session valid until 15:00 IST.', style: TextStyle(color: _ok)),
      ]),
    );
  }
}

/// Flow 2: student / parent home.
class D02HomeScreen extends StatelessWidget {
  const D02HomeScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return EditorialScreen(
      kicker: 'Monday 07 Dec 2026',
      title: 'Riya Singh',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        Text('Class ${SampleData.studentClass} · Roll ${SampleData.studentRoll} · ${SampleData.studentAdmNo}',
            style: Theme.of(context).textTheme.bodySmall),
        const SizedBox(height: 24),
        const HeadlineStat(label: 'Attendance · Term 2', value: '96.2%', sub: 'Riya Singh · 24 students in 8-A'),
        const SizedBox(height: 20),
        Row(children: const [
          Expanded(child: HeadlineStat(label: 'Half Yearly', value: 'A', sub: '520 / 600 · 86.7%')),
          SizedBox(width: 24),
          Expanded(child: HeadlineStat(label: 'Rank', value: '3 of 24', sub: 'Class 8-A')),
        ]),
        const SizedBox(height: 24),
        const EditorialRow(label: 'Today', value: 'Present · all 6 periods'),
        const EditorialRow(label: 'Next period', value: 'P4 Social Science · 10:30'),
        const EditorialRow(label: 'Fee balance', value: '₹17,625 due 10 Jan 2027', valueColor: _warn),
        const EditorialRow(label: 'Bus Route 7', value: 'Delayed 15 min today', valueColor: _warn),
        const SizedBox(height: 20),
        const Kicker('Notices'),
        const SizedBox(height: 10),
        const Text('PTM on 12 Dec 2026, 10:00–13:00, Class 8-A.'),
        const SizedBox(height: 6),
        const Text('Half Yearly report card published. Grade A, rank 3 of 24.'),
      ]),
    );
  }
}

/// Flow 3: timetable.
class D02TimetableScreen extends StatelessWidget {
  const D02TimetableScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return EditorialScreen(
      kicker: 'Class 8-A · Monday 07 Dec 2026',
      title: 'The shape of a Monday',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        ...SampleData.timetable.map((p) => EditorialRow(
              label: 'P${p.$1} · ${p.$2}',
              value: '${p.$3} — ${p.$4} (${p.$5})',
            )),
        const SizedBox(height: 16),
        const Text('Break 10:15–10:30 · Lunch 12:45–13:30 · School day 08:00–15:00.', style: TextStyle(color: _soft)),
        const SizedBox(height: 14),
        const Text('○ Class 9-C has no timetable published for next week yet.', style: TextStyle(color: _soft)),
      ]),
    );
  }
}

/// Flow 4: attendance.
class D02AttendanceScreen extends StatelessWidget {
  const D02AttendanceScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return EditorialScreen(
      kicker: 'Term 2 · Class 8-A',
      title: 'Who was here',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        const HeadlineStat(label: 'Attendance · Riya Singh', value: '96.2%', sub: '24 students · 21 present today, 2 absent, 1 on leave'),
        const SizedBox(height: 20),
        const EditorialRow(label: 'Mon 30 Nov', value: '91.7%'),
        const EditorialRow(label: 'Tue 01 Dec', value: '95.8%'),
        const EditorialRow(label: 'Wed 02 Dec', value: '87.5%'),
        const EditorialRow(label: 'Thu 03 Dec', value: '95.8%'),
        const EditorialRow(label: 'Fri 04 Dec', value: '91.7%'),
        const EditorialRow(label: 'Sat 05 Dec', value: '100% (half day)'),
        const SizedBox(height: 16),
        const Text('⟳ Period 3 sync in progress — last confirmed copy shown.', style: TextStyle(color: _soft)),
      ]),
    );
  }
}

/// Flow 5: results.
class D02ResultsScreen extends StatelessWidget {
  const D02ResultsScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return EditorialScreen(
      kicker: 'Half Yearly · Term 1',
      title: 'The term, measured',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        const HeadlineStat(label: 'Total', value: '520 / 600', sub: '86.7% · Grade A · Rank 3 of 24'),
        const SizedBox(height: 20),
        ...SampleData.results.map((r) => EditorialRow(label: r.$1, value: '${r.$2} / 100')),
        const SizedBox(height: 16),
        const Text('○ No library fines for Riya Singh — 0 overdue books.', style: TextStyle(color: _soft)),
      ]),
    );
  }
}

/// Flow 6: fee status.
class D02FeesScreen extends StatelessWidget {
  const D02FeesScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return EditorialScreen(
      kicker: 'Academic year 2026-27 · Annual total ₹70,500',
      title: 'The ledger',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        const HeadlineStat(label: 'Balance due · Q4', value: '₹17,625', sub: 'Due 10 Jan 2027 · on track, no overdue instalment'),
        const SizedBox(height: 20),
        const EditorialRow(label: 'Q1 · 05 Apr 2026', value: '₹17,625 paid · UPI · REC-2026-1042'),
        const EditorialRow(label: 'Q2 · 08 Jul 2026', value: '₹17,625 paid · UPI · REC-2026-2088'),
        const EditorialRow(label: 'Q3 · 06 Oct 2026', value: '₹17,625 paid · Card · REC-2026-3310'),
        const EditorialRow(label: 'Q4 · due 10 Jan 2027', value: '₹17,625 unpaid', valueColor: _warn),
        const SizedBox(height: 16),
        const Text('✓ Q3 payment confirmed — receipt REC-2026-3310 issued.', style: TextStyle(color: _ok)),
        const SizedBox(height: 6),
        const Text('✕ A payment attempt on 05 Dec failed (gateway timeout). No money debited; the retry succeeded.', style: TextStyle(color: _bad)),
        const SizedBox(height: 20),
        SizedBox(
          width: double.infinity,
          child: FilledButton(
            style: FilledButton.styleFrom(backgroundColor: _accent, foregroundColor: _paper, shape: const RoundedRectangleBorder(borderRadius: BorderRadius.all(Radius.circular(999))), padding: const EdgeInsets.symmetric(vertical: 15)),
            onPressed: () {},
            child: const Text('Pay Q4 · ₹17,625', style: TextStyle(fontWeight: FontWeight.w700)),
          ),
        ),
      ]),
    );
  }
}

/// Flow 7: notifications.
class D02NotificationsScreen extends StatelessWidget {
  const D02NotificationsScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return EditorialScreen(
      kicker: 'For Rajesh Singh · Parent of Riya Singh',
      title: 'Notices',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: SampleData.notifications
            .map((n) => Padding(
                  padding: const EdgeInsets.only(bottom: 18),
                  child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                    Kicker('${n.$1} · ${n.$2}'),
                    const SizedBox(height: 6),
                    Text(n.$3, style: const TextStyle(fontSize: 17, height: 1.5)),
                    const SizedBox(height: 18),
                    const Divider(height: 1),
                  ]),
                ))
            .toList(),
      ),
    );
  }
}

/// Flow 8: chat.
class D02ChatScreen extends StatelessWidget {
  const D02ChatScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return EditorialScreen(
      kicker: 'Class Teacher · 8-A',
      title: 'Anita Sharma',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        _chatBubble('Riya did very well in the maths quiz today, 19/20.', '06 Dec 16:32 · Read', false),
        _chatBubble('Thank you! We will revise fractions this weekend.', '06 Dec 18:05 · Read', true),
        const SizedBox(height: 16),
        const Divider(),
        const SizedBox(height: 12),
        const Text('○ 1 unread message from the school office, 07 Dec 07:50: “PTM on 12 Dec 2026, 10:00–13:00, Class 8-A.”', style: TextStyle(color: _soft)),
        const SizedBox(height: 12),
        const Text('◐ Offline: messages queue and send when the network returns.', style: TextStyle(color: _warn)),
      ]),
    );
  }

  Widget _chatBubble(String text, String meta, bool mine) {
    return Align(
      alignment: mine ? Alignment.centerRight : Alignment.centerLeft,
      child: Container(
        constraints: const BoxConstraints(maxWidth: 280),
        margin: const EdgeInsets.only(bottom: 14),
        padding: const EdgeInsets.fromLTRB(18, 14, 18, 12),
        decoration: BoxDecoration(
          color: mine ? _accent : _panel,
          border: Border.all(color: _hairline),
          borderRadius: const BorderRadius.all(Radius.circular(20)),
        ),
        child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
          Text(text, style: TextStyle(fontSize: 16, height: 1.5, color: mine ? _paper : _ink)),
          const SizedBox(height: 6),
          Text(meta, style: TextStyle(fontSize: 12, color: mine ? const Color(0xFFD8E4DA) : _soft)),
        ]),
      ),
    );
  }
}

/// Flow 9: profile / security settings.
class D02ProfileScreen extends StatelessWidget {
  const D02ProfileScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return EditorialScreen(
      kicker: 'Parent account',
      title: 'Rajesh Singh',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        Text('Parent of ${SampleData.studentName} · ${SampleData.guardianPhone}', style: Theme.of(context).textTheme.bodySmall),
        const SizedBox(height: 20),
        const EditorialRow(label: 'Biometric unlock', value: 'On · fingerprint'),
        const EditorialRow(label: 'Session timeout', value: '30 days on this device'),
        const EditorialRow(label: 'Notifications', value: 'Attendance, fees, results'),
        const EditorialRow(label: 'Language', value: 'English'),
        const SizedBox(height: 16),
        const Text('⊘ A parent account cannot open the admin audit log. Admin role required.', style: TextStyle(color: _bad)),
        const SizedBox(height: 20),
        SizedBox(
          width: double.infinity,
          child: OutlinedButton(
            onPressed: () {},
            style: OutlinedButton.styleFrom(shape: const RoundedRectangleBorder(borderRadius: BorderRadius.all(Radius.circular(999))), padding: const EdgeInsets.symmetric(vertical: 15)),
            child: const Text('SIGN OUT', style: TextStyle(color: _ink, fontWeight: FontWeight.w700)),
          ),
        ),
      ]),
    );
  }
}

/// All nine flows, in order, for the direction index.
const List<({String label, WidgetBuilder build})> d02Flows = [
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

Widget _login(BuildContext c) => const D02LoginScreen();
Widget _home(BuildContext c) => const D02HomeScreen();
Widget _timetable(BuildContext c) => const D02TimetableScreen();
Widget _attendance(BuildContext c) => const D02AttendanceScreen();
Widget _results(BuildContext c) => const D02ResultsScreen();
Widget _fees(BuildContext c) => const D02FeesScreen();
Widget _notifications(BuildContext c) => const D02NotificationsScreen();
Widget _chat(BuildContext c) => const D02ChatScreen();
Widget _profile(BuildContext c) => const D02ProfileScreen();
