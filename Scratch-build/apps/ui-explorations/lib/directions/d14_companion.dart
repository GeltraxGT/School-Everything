// Direction 14 — Playful Student Companion (Flutter).
// Warm cream, coral + teal + amber, big rounded cards, progress ring,
// achievement badges, chunky touch targets. Covers all nine required
// mobile flows. Student-facing tone, same canonical sample data.
import 'package:flutter/material.dart';
import '../sample_data.dart';

const _ink = Color(0xFF2B2118);
const _paper = Color(0xFFFFF7EC);
const _soft = Color(0xFF6B5A49);
const _card = Color(0xFFFFFFFF);
const _coral = Color(0xFFE85D3D);
const _teal = Color(0xFF0E7C6B);
const _amber = Color(0xFFB97D0A);
const _bad = Color(0xFFC22E2E);

ThemeData companionTheme() {
  return ThemeData(
    fontFamily: 'Roboto',
    colorScheme: const ColorScheme.light(
      primary: _coral,
      onPrimary: _card,
      secondary: _teal,
      surface: _card,
      onSurface: _ink,
    ),
    scaffoldBackgroundColor: _paper,
    textTheme: const TextTheme(
      titleLarge: TextStyle(fontSize: 28, fontWeight: FontWeight.w800, color: _ink, letterSpacing: -0.5),
      titleMedium: TextStyle(fontSize: 18, fontWeight: FontWeight.w800, color: _ink),
      bodyMedium: TextStyle(fontSize: 15, color: _ink),
      bodySmall: TextStyle(fontSize: 13, color: _soft),
      labelSmall: TextStyle(fontSize: 12, fontWeight: FontWeight.w700, letterSpacing: 0.8, color: _soft),
    ).apply(fontFamily: 'Roboto'),
    appBarTheme: const AppBarTheme(
      backgroundColor: _paper,
      foregroundColor: _ink,
      elevation: 0,
      centerTitle: false,
      titleTextStyle: TextStyle(fontSize: 17, fontWeight: FontWeight.w800, color: _ink, fontFamily: 'Roboto'),
    ),
    cardTheme: const CardThemeData(
      color: _card,
      elevation: 2,
      shape: RoundedRectangleBorder(borderRadius: BorderRadius.all(Radius.circular(20))),
    ),
  );
}

/// Rounded card shell used on every screen.
class BuddyCard extends StatelessWidget {
  const BuddyCard({required this.child, this.color, super.key});
  final Widget child;
  final Color? color;
  @override
  Widget build(BuildContext context) {
    return Card(
      color: color,
      margin: const EdgeInsets.only(bottom: 14),
      child: Padding(padding: const EdgeInsets.all(18), child: child),
    );
  }
}

/// Screen shell: friendly header, rounded cards, scrollable body.
class BuddyScreen extends StatelessWidget {
  const BuddyScreen({required this.number, required this.title, required this.child, super.key});
  final String number;
  final String title;
  final Widget child;
  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: Text('$number — $title')),
      body: SingleChildScrollView(
        padding: const EdgeInsets.fromLTRB(16, 8, 16, 32),
        child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [child]),
      ),
    );
  }
}

/// Small pill badge for achievements and statuses.
class BuddyBadge extends StatelessWidget {
  const BuddyBadge(this.text, {this.color = _amber, super.key});
  final String text;
  final Color color;
  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
      decoration: BoxDecoration(color: color, borderRadius: BorderRadius.circular(999)),
      child: Text(text, style: const TextStyle(color: Colors.white, fontWeight: FontWeight.w700, fontSize: 13)),
    );
  }
}

/// Flow 1: login with biometric re-entry.
class D14LoginScreen extends StatelessWidget {
  const D14LoginScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return BuddyScreen(
      number: '01',
      title: 'Welcome back',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        const Text('Hi, Rajesh!', style: TextStyle(fontSize: 32, fontWeight: FontWeight.w800, color: _coral)),
        Text(SampleData.schoolName, style: Theme.of(context).textTheme.titleMedium),
        const Text('Main Campus · Bengaluru · 2026-27, Term 2', style: TextStyle(color: _soft)),
        const SizedBox(height: 20),
        BuddyCard(
          child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
            const Text('Parent account', style: TextStyle(fontWeight: FontWeight.w700)),
            const SizedBox(height: 10),
            TextField(decoration: const InputDecoration(border: OutlineInputBorder(borderRadius: BorderRadius.all(Radius.circular(12))), labelText: 'Phone or email'), controller: TextEditingController(text: '+91 98765 00001')),
            const SizedBox(height: 12),
            TextField(decoration: const InputDecoration(border: OutlineInputBorder(borderRadius: BorderRadius.all(Radius.circular(12))), labelText: 'Password'), obscureText: true, controller: TextEditingController(text: 'password')),
            const SizedBox(height: 16),
            SizedBox(
              width: double.infinity,
              child: FilledButton(
                style: FilledButton.styleFrom(backgroundColor: _coral, foregroundColor: _card, shape: const RoundedRectangleBorder(borderRadius: BorderRadius.all(Radius.circular(999))), padding: const EdgeInsets.symmetric(vertical: 16)),
                onPressed: () {},
                child: const Text('SIGN IN', style: TextStyle(fontWeight: FontWeight.w800)),
              ),
            ),
          ]),
        ),
        BuddyCard(
          color: const Color(0xFFFFEDD6),
          child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
            const Text('Quick unlock', style: TextStyle(fontWeight: FontWeight.w800, fontSize: 16)),
            const SizedBox(height: 6),
            const Text('No password needed for 30 days on this device. Just confirm with your fingerprint.'),
            const SizedBox(height: 12),
            OutlinedButton.icon(
              onPressed: () {},
              icon: const Icon(Icons.fingerprint, color: _coral),
              label: const Text('Unlock with fingerprint', style: TextStyle(color: _ink, fontWeight: FontWeight.w700)),
              style: OutlinedButton.styleFrom(shape: const RoundedRectangleBorder(borderRadius: BorderRadius.all(Radius.circular(999))), padding: const EdgeInsets.symmetric(vertical: 12, horizontal: 16)),
            ),
          ]),
        ),
        const Text('Last sign-in 07 Dec 2026, 08:42 IST. Session valid until 15:00 IST.', style: TextStyle(color: _teal, fontWeight: FontWeight.w600)),
      ]),
    );
  }
}

/// Flow 2: student / parent home with streak and badges.
class D14HomeScreen extends StatelessWidget {
  const D14HomeScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return BuddyScreen(
      number: '02',
      title: 'Home',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        const Text('Monday 07 Dec 2026', style: TextStyle(color: _soft, fontWeight: FontWeight.w700)),
        const SizedBox(height: 4),
        Text(SampleData.studentName, style: Theme.of(context).textTheme.titleLarge),
        Text('Class ${SampleData.studentClass} · Roll ${SampleData.studentRoll} · ${SampleData.studentAdmNo}', style: Theme.of(context).textTheme.bodySmall),
        const SizedBox(height: 16),
        BuddyCard(
          color: _coral,
          child: Row(children: [
            const Expanded(child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
              Text('12-DAY STREAK', style: TextStyle(color: Colors.white, fontWeight: FontWeight.w800, letterSpacing: 1)),
              SizedBox(height: 6),
              Text('Riya is on a roll!', style: TextStyle(color: Colors.white, fontSize: 20, fontWeight: FontWeight.w800)),
              SizedBox(height: 4),
              Text('One more day unlocks the Explorer badge.', style: TextStyle(color: Colors.white)),
            ])),
            const SizedBox(width: 12),
            Stack(alignment: Alignment.center, children: [
              SizedBox(
                width: 76,
                height: 76,
                child: CircularProgressIndicator(value: 0.962, strokeWidth: 8, backgroundColor: Colors.white30, valueColor: const AlwaysStoppedAnimation<Color>(Colors.white)),
              ),
              const Text('96.2%', style: TextStyle(color: Colors.white, fontWeight: FontWeight.w800)),
            ]),
          ]),
        ),
        const Wrap(spacing: 8, runSpacing: 8, children: [
          BuddyBadge('Maths Whiz · 19/20 quiz', color: _teal),
          BuddyBadge('Perfect Week · Sat 100%', color: _amber),
          BuddyBadge('Explorer · 1 day away', color: _soft),
        ]),
        const SizedBox(height: 14),
        BuddyCard(
          child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
            const Text('Today at a glance', style: TextStyle(fontWeight: FontWeight.w800, fontSize: 16)),
            const SizedBox(height: 8),
            _row('Today', 'Present · all 6 periods'),
            _row('Next period', 'P4 Social Science · 10:30'),
            _row('Fee balance', '₹17,625 due 10 Jan 2027'),
            _row('Bus Route 7', 'Delayed 15 min today'),
          ]),
        ),
        BuddyCard(
          child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
            const Text('Notices', style: TextStyle(fontWeight: FontWeight.w800, fontSize: 16)),
            const SizedBox(height: 8),
            const Text('PTM on 12 Dec 2026, 10:00–13:00, Class 8-A.'),
            const SizedBox(height: 4),
            const Text('Half Yearly report card published. Grade A, rank 3 of 24.'),
          ]),
        ),
      ]),
    );
  }

  Widget _row(String label, String value) {
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 5),
      child: Row(children: [
        SizedBox(width: 110, child: Text(label, style: const TextStyle(color: _soft))),
        Expanded(child: Text(value, style: const TextStyle(fontWeight: FontWeight.w600))),
      ]),
    );
  }
}

/// Flow 3: timetable as friendly period cards.
class D14TimetableScreen extends StatelessWidget {
  const D14TimetableScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return BuddyScreen(
      number: '03',
      title: 'Timetable',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        const Text('Class 8-A · Monday 07 Dec 2026', style: TextStyle(color: _soft, fontWeight: FontWeight.w700)),
        const SizedBox(height: 12),
        ...SampleData.timetable.map((p) => BuddyCard(
              child: Row(children: [
                CircleAvatar(backgroundColor: _teal, child: Text(p.$1, style: const TextStyle(color: Colors.white, fontWeight: FontWeight.w800))),
                const SizedBox(width: 14),
                Expanded(child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                  Text(p.$3, style: const TextStyle(fontWeight: FontWeight.w800, fontSize: 16)),
                  Text('${p.$4} · ${p.$5}', style: const TextStyle(color: _soft)),
                ])),
                Text(p.$2, style: const TextStyle(fontWeight: FontWeight.w700, fontFeatures: [FontFeature.tabularFigures()])),
              ]),
            )),
        const Text('Break 10:15–10:30 · Lunch 12:45–13:30 · School day 08:00–15:00.', style: TextStyle(color: _soft)),
        const SizedBox(height: 10),
        const Text('Note: Class 9-C has no timetable published for next week yet.', style: TextStyle(color: _soft)),
      ]),
    );
  }
}

/// Flow 4: attendance with a big friendly percent.
class D14AttendanceScreen extends StatelessWidget {
  const D14AttendanceScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return BuddyScreen(
      number: '04',
      title: 'Attendance',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        BuddyCard(
          color: _teal,
          child: Row(children: [
            const Expanded(child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
              Text('TERM 2 · CLASS 8-A', style: TextStyle(color: Colors.white, fontWeight: FontWeight.w800, letterSpacing: 1)),
              SizedBox(height: 6),
              Text('96.2%', style: TextStyle(color: Colors.white, fontSize: 40, fontWeight: FontWeight.w800)),
              Text('Riya Singh · 21 present today, 2 absent, 1 on leave.', style: TextStyle(color: Colors.white)),
            ])),
            const SizedBox(width: 12),
            Stack(alignment: Alignment.center, children: [
              const SizedBox(width: 76, height: 76, child: CircularProgressIndicator(value: 0.962, strokeWidth: 8, backgroundColor: Colors.white30, valueColor: AlwaysStoppedAnimation<Color>(Colors.white))),
              const Text('96.2%', style: TextStyle(color: Colors.white, fontWeight: FontWeight.w800)),
            ]),
          ]),
        ),
        BuddyCard(
          child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
            const Text('This week (30 Nov – 05 Dec)', style: TextStyle(fontWeight: FontWeight.w800, fontSize: 16)),
            const SizedBox(height: 8),
            _row('Mon 30 Nov', '91.7%'),
            _row('Tue 01 Dec', '95.8%'),
            _row('Wed 02 Dec', '87.5%'),
            _row('Thu 03 Dec', '95.8%'),
            _row('Fri 04 Dec', '91.7%'),
            _row('Sat 05 Dec', '100% (half day)'),
          ]),
        ),
        const Text('Period 3 sync in progress — last confirmed copy shown.', style: TextStyle(color: _soft)),
      ]),
    );
  }

  Widget _row(String label, String value) {
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 5),
      child: Row(children: [
        SizedBox(width: 110, child: Text(label, style: const TextStyle(color: _soft))),
        Expanded(child: Text(value, style: const TextStyle(fontWeight: FontWeight.w600, fontFeatures: [FontFeature.tabularFigures()]))),
      ]),
    );
  }
}

/// Flow 5: results with subject bars and a celebration.
class D14ResultsScreen extends StatelessWidget {
  const D14ResultsScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return BuddyScreen(
      number: '05',
      title: 'Results',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        BuddyCard(
          color: _amber,
          child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
            const Text('HALF YEARLY · TERM 1', style: TextStyle(color: Colors.white, fontWeight: FontWeight.w800, letterSpacing: 1)),
            const SizedBox(height: 6),
            Text(SampleData.halfYearlyTotal, style: const TextStyle(color: Colors.white, fontSize: 32, fontWeight: FontWeight.w800)),
            Text('86.7% · Grade ${SampleData.halfYearlyGrade} · Rank ${SampleData.halfYearlyRank}', style: const TextStyle(color: Colors.white, fontWeight: FontWeight.w600)),
            const SizedBox(height: 8),
            const BuddyBadge('Maths Whiz · 92 in Mathematics', color: _teal),
          ]),
        ),
        BuddyCard(
          child: Column(
            children: SampleData.results.map((r) => Padding(
              padding: const EdgeInsets.symmetric(vertical: 6),
              child: Row(children: [
                SizedBox(width: 130, child: Text(r.$1)),
                Expanded(child: ClipRRect(borderRadius: BorderRadius.circular(999), child: LinearProgressIndicator(value: r.$2 / 100, minHeight: 10, backgroundColor: const Color(0xFFF3E3CB), valueColor: const AlwaysStoppedAnimation<Color>(_teal)))),
                const SizedBox(width: 10),
                SizedBox(width: 28, child: Text('${r.$2}', style: const TextStyle(fontWeight: FontWeight.w800))),
              ]),
            )).toList(),
          ),
        ),
        const Text('No library fines for Riya Singh — 0 overdue books.', style: TextStyle(color: _soft)),
      ]),
    );
  }
}

/// Flow 6: fee status with a progress ring.
class D14FeesScreen extends StatelessWidget {
  const D14FeesScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return BuddyScreen(
      number: '06',
      title: 'Fees',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        BuddyCard(
          child: Row(children: [
            Stack(alignment: Alignment.center, children: [
              const SizedBox(width: 84, height: 84, child: CircularProgressIndicator(value: 0.75, strokeWidth: 9, backgroundColor: Color(0xFFF3E3CB), valueColor: AlwaysStoppedAnimation<Color>(_teal))),
              const Text('75%', style: TextStyle(fontWeight: FontWeight.w800, fontSize: 18)),
            ]),
            const SizedBox(width: 16),
            const Expanded(child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
              Text('₹17,625', style: TextStyle(fontSize: 28, fontWeight: FontWeight.w800)),
              Text('Balance due · Q4 · due 10 Jan 2027', style: TextStyle(color: _soft)),
              SizedBox(height: 4),
              Text('₹52,875 of ₹70,500 paid so far.', style: TextStyle(fontWeight: FontWeight.w600)),
            ])),
          ]),
        ),
        BuddyCard(
          child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
            const Text('Instalments', style: TextStyle(fontWeight: FontWeight.w800, fontSize: 16)),
            const SizedBox(height: 8),
            _row('Q1 · 05 Apr 2026', '₹17,625 paid · UPI · REC-2026-1042'),
            _row('Q2 · 08 Jul 2026', '₹17,625 paid · UPI · REC-2026-2088'),
            _row('Q3 · 06 Oct 2026', '₹17,625 paid · Card · REC-2026-3310'),
            _row('Q4 · due 10 Jan 2027', '₹17,625 unpaid'),
          ]),
        ),
        const Text('Q3 payment confirmed — receipt REC-2026-3310 issued.', style: TextStyle(color: _teal, fontWeight: FontWeight.w600)),
        const SizedBox(height: 4),
        const Text('A payment attempt on 05 Dec failed (gateway timeout). No money debited; the retry succeeded.', style: TextStyle(color: _bad)),
        const SizedBox(height: 16),
        SizedBox(
          width: double.infinity,
          child: FilledButton(
            style: FilledButton.styleFrom(backgroundColor: _coral, foregroundColor: _card, shape: const RoundedRectangleBorder(borderRadius: BorderRadius.all(Radius.circular(999))), padding: const EdgeInsets.symmetric(vertical: 16)),
            onPressed: () {},
            child: const Text('PAY Q4 · ₹17,625', style: TextStyle(fontWeight: FontWeight.w800)),
          ),
        ),
        const SizedBox(height: 10),
        const Text('Paying early earns the Early Bird badge.', style: TextStyle(color: _soft)),
      ]),
    );
  }

  Widget _row(String label, String value) {
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 5),
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        Text(label, style: const TextStyle(color: _soft, fontSize: 13)),
        Text(value, style: const TextStyle(fontWeight: FontWeight.w600)),
      ]),
    );
  }
}

/// Flow 7: notifications as friendly cards.
class D14NotificationsScreen extends StatelessWidget {
  const D14NotificationsScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return BuddyScreen(
      number: '07',
      title: 'Notifications',
      child: Column(
        children: SampleData.notifications
            .map((n) => BuddyCard(
                  child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                    Text('${n.$1} · ${n.$2}', style: const TextStyle(color: _soft, fontWeight: FontWeight.w700, fontSize: 12)),
                    const SizedBox(height: 4),
                    Text(n.$3, style: const TextStyle(fontSize: 15)),
                  ]),
                ))
            .toList(),
      ),
    );
  }
}

/// Flow 8: chat with rounded bubbles.
class D14ChatScreen extends StatelessWidget {
  const D14ChatScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return BuddyScreen(
      number: '08',
      title: 'Chat — Anita Sharma',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        const Text('Class Teacher · 8-A', style: TextStyle(color: _soft, fontWeight: FontWeight.w700)),
        const SizedBox(height: 14),
        _bubble('Riya did very well in the maths quiz today, 19/20.', '06 Dec 16:32 · Read', false),
        _bubble('Thank you! We will revise fractions this weekend.', '06 Dec 18:05 · Read', true),
        const SizedBox(height: 8),
        BuddyCard(
          child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
            const Text('1 unread message from the school office, 07 Dec 07:50:', style: TextStyle(fontWeight: FontWeight.w600)),
            const Text('“PTM on 12 Dec 2026, 10:00–13:00, Class 8-A.”'),
          ]),
        ),
        const Text('Offline: messages queue and send when the network returns.', style: TextStyle(color: _amber, fontWeight: FontWeight.w600)),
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
          color: mine ? _teal : _card,
          borderRadius: BorderRadius.circular(20),
        ),
        child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
          Text(text, style: TextStyle(color: mine ? Colors.white : _ink)),
          const SizedBox(height: 4),
          Text(meta, style: TextStyle(fontSize: 11, color: mine ? Colors.white70 : _soft)),
        ]),
      ),
    );
  }
}

/// Flow 9: profile / security settings.
class D14ProfileScreen extends StatelessWidget {
  const D14ProfileScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return BuddyScreen(
      number: '09',
      title: 'Profile & security',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        BuddyCard(
          color: _coral,
          child: Row(children: [
            const CircleAvatar(backgroundColor: Colors.white, radius: 28, child: Text('RS', style: TextStyle(color: _coral, fontWeight: FontWeight.w800, fontSize: 20))),
            const SizedBox(width: 14),
            Expanded(child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
              Text(SampleData.guardianName, style: const TextStyle(color: Colors.white, fontSize: 20, fontWeight: FontWeight.w800)),
              Text('Parent of ${SampleData.studentName} · ${SampleData.guardianPhone}', style: const TextStyle(color: Colors.white)),
            ])),
          ]),
        ),
        BuddyCard(
          child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
            _row('Biometric unlock', 'On · fingerprint'),
            _row('Session timeout', '30 days on this device'),
            _row('Notifications', 'Attendance, fees, results'),
            _row('Language', 'English'),
          ]),
        ),
        const Text('A parent account cannot open the admin audit log. Admin role required.', style: TextStyle(color: _bad, fontWeight: FontWeight.w600)),
        const SizedBox(height: 16),
        SizedBox(
          width: double.infinity,
          child: OutlinedButton(
            onPressed: () {},
            style: OutlinedButton.styleFrom(shape: const RoundedRectangleBorder(borderRadius: BorderRadius.all(Radius.circular(999))), padding: const EdgeInsets.symmetric(vertical: 16)),
            child: const Text('SIGN OUT', style: TextStyle(color: _ink, fontWeight: FontWeight.w800)),
          ),
        ),
      ]),
    );
  }

  Widget _row(String label, String value) {
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 6),
      child: Row(children: [
        SizedBox(width: 140, child: Text(label, style: const TextStyle(color: _soft))),
        Expanded(child: Text(value, style: const TextStyle(fontWeight: FontWeight.w600))),
      ]),
    );
  }
}

/// All nine flows, in order, for the direction index.
const List<({String label, WidgetBuilder build})> d14Flows = [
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

Widget _login(BuildContext c) => const D14LoginScreen();
Widget _home(BuildContext c) => const D14HomeScreen();
Widget _timetable(BuildContext c) => const D14TimetableScreen();
Widget _attendance(BuildContext c) => const D14AttendanceScreen();
Widget _results(BuildContext c) => const D14ResultsScreen();
Widget _fees(BuildContext c) => const D14FeesScreen();
Widget _notifications(BuildContext c) => const D14NotificationsScreen();
Widget _chat(BuildContext c) => const D14ChatScreen();
Widget _profile(BuildContext c) => const D14ProfileScreen();
