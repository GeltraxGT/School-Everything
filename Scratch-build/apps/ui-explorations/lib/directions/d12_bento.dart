// Direction 12 — Modular Bento Workspace (Flutter).
// Role-based bento tiles of varied sizes: the big tile is the next action,
// small tiles are glanceable facts. Covers all nine required mobile flows.
import 'package:flutter/material.dart';
import '../sample_data.dart';

const _ink = Color(0xFF1C1A17);
const _paper = Color(0xFFF3F1EC);
const _tile = Color(0xFFFFFFFF);
const _green = Color(0xFFEEF3F0);
const _amber = Color(0xFFFDF3E3);
const _blue = Color(0xFFEEF0F7);
const _rose = Color(0xFFFDEEEE);
const _accent = Color(0xFF2F5D8A);
const _ok = Color(0xFF1E6B3A);
const _warn = Color(0xFF8A5A00);
const _bad = Color(0xFF9C2B2E);
const _soft = Color(0xFF5C564E);
const _line = Color(0xFFDDD8CF);

ThemeData bentoTheme() {
  return ThemeData(
    fontFamily: 'Roboto',
    colorScheme: const ColorScheme.light(
      primary: _accent,
      onPrimary: _tile,
      surface: _tile,
      onSurface: _ink,
    ),
    scaffoldBackgroundColor: _paper,
    textTheme: const TextTheme(
      titleLarge: TextStyle(fontSize: 26, fontWeight: FontWeight.w700, color: _ink, letterSpacing: -0.5),
      titleMedium: TextStyle(fontSize: 17, fontWeight: FontWeight.w700, color: _ink),
      bodyMedium: TextStyle(fontSize: 15, color: _ink),
      bodySmall: TextStyle(fontSize: 13, color: _soft),
      labelSmall: TextStyle(fontSize: 11, fontWeight: FontWeight.w600, letterSpacing: 1.0, color: _soft),
    ).apply(fontFamily: 'Roboto'),
    appBarTheme: const AppBarTheme(
      backgroundColor: _paper,
      foregroundColor: _ink,
      elevation: 0,
      centerTitle: false,
      titleTextStyle: TextStyle(fontSize: 17, fontWeight: FontWeight.w700, color: _ink, fontFamily: 'Roboto'),
    ),
  );
}

/// One bento tile. [flex] sets its width share inside a row.
class BentoTile extends StatelessWidget {
  const BentoTile({required this.child, this.color = _tile, this.flex = 1, super.key});
  final Widget child;
  final Color color;
  final int flex;
  @override
  Widget build(BuildContext context) {
    return Expanded(
      flex: flex,
      child: Container(
        padding: const EdgeInsets.all(16),
        decoration: BoxDecoration(
          color: color,
          borderRadius: BorderRadius.circular(16),
          border: Border.all(color: _line),
          boxShadow: const [BoxShadow(color: Color(0x14000000), blurRadius: 8, offset: Offset(0, 2))],
        ),
        child: child,
      ),
    );
  }
}

/// Kicker label above a tile's big value.
class TileKicker extends StatelessWidget {
  const TileKicker(this.text, {super.key});
  final String text;
  @override
  Widget build(BuildContext context) {
    return Text(text.toUpperCase(), style: Theme.of(context).textTheme.labelSmall);
  }
}

/// Big number inside a tile.
class TileBig extends StatelessWidget {
  const TileBig(this.text, {this.color, super.key});
  final String text;
  final Color? color;
  @override
  Widget build(BuildContext context) {
    return Text(text,
        style: TextStyle(fontSize: 28, fontWeight: FontWeight.w700, color: color ?? _ink, fontFeatures: const [FontFeature.tabularFigures()]));
  }
}

/// Label/value row inside a tile.
class TileRow extends StatelessWidget {
  const TileRow({required this.label, required this.value, this.valueColor, super.key});
  final String label;
  final String value;
  final Color? valueColor;
  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 5),
      child: Row(crossAxisAlignment: CrossAxisAlignment.start, children: [
        SizedBox(width: 110, child: Text(label, style: Theme.of(context).textTheme.bodySmall)),
        Expanded(child: Text(value, textAlign: TextAlign.right, style: TextStyle(fontSize: 15, color: valueColor ?? _ink))),
      ]),
    );
  }
}

/// Screen shell: rounded header chip, scrollable bento column.
class BentoScreen extends StatelessWidget {
  const BentoScreen({required this.number, required this.title, required this.child, super.key});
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
          Container(
            padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 4),
            decoration: BoxDecoration(color: _ink, borderRadius: BorderRadius.circular(999)),
            child: Text('BENTO · $number', style: const TextStyle(color: _tile, fontSize: 11, fontWeight: FontWeight.w700)),
          ),
          const SizedBox(height: 16),
          child,
        ]),
      ),
    );
  }
}

Widget _gap([double h = 12]) => SizedBox(height: h);

/// Flow 1: login with biometric re-entry.
class D12LoginScreen extends StatelessWidget {
  const D12LoginScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return BentoScreen(
      number: '01',
      title: 'Login',
      child: Column(children: [
        Row(children: [
          BentoTile(
            flex: 2,
            color: _blue,
            child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
              const Text('GHS', style: TextStyle(fontSize: 44, fontWeight: FontWeight.w700, color: _accent)),
              Text(SampleData.schoolName, style: Theme.of(context).textTheme.titleMedium),
              const Text('Main Campus · Bengaluru', style: TextStyle(color: _soft)),
            ]),
          ),
        ]),
        _gap(),
        Row(children: [
          BentoTile(
            child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
              const TileKicker('Parent account'),
              _gap(8),
              TextField(decoration: const InputDecoration(border: OutlineInputBorder(), labelText: 'Phone or email'), controller: TextEditingController(text: '+91 98765 00001')),
              _gap(12),
              TextField(decoration: const InputDecoration(border: OutlineInputBorder(), labelText: 'Password'), obscureText: true, controller: TextEditingController(text: 'password')),
              _gap(14),
              SizedBox(
                width: double.infinity,
                child: FilledButton(
                  style: FilledButton.styleFrom(backgroundColor: _accent, foregroundColor: _tile, shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(999)), padding: const EdgeInsets.symmetric(vertical: 14)),
                  onPressed: () {},
                  child: const Text('SIGN IN', style: TextStyle(fontWeight: FontWeight.w700)),
                ),
              ),
            ]),
          ),
        ]),
        _gap(),
        Row(children: [
          BentoTile(
            color: _green,
            child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
              const TileKicker('Biometric re-entry'),
              _gap(6),
              const Text('Welcome back, Rajesh Singh. Confirm with your fingerprint to reopen the parent home.'),
              _gap(10),
              OutlinedButton.icon(
                onPressed: () {},
                icon: const Icon(Icons.fingerprint, color: _accent),
                label: const Text('Unlock with fingerprint', style: TextStyle(color: _ink)),
                style: OutlinedButton.styleFrom(shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(999)), padding: const EdgeInsets.symmetric(vertical: 12, horizontal: 16)),
              ),
              _gap(8),
              const Text('✓ Last sign-in 07 Dec 2026, 08:42 IST.', style: TextStyle(color: _ok)),
            ]),
          ),
        ]),
      ]),
    );
  }
}

/// Flow 2: student / parent home — bento tiles per role.
class D12HomeScreen extends StatelessWidget {
  const D12HomeScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return BentoScreen(
      number: '02',
      title: 'Parent home',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        const TileKicker('Monday 07 Dec 2026 · Parent workspace'),
        _gap(6),
        Text(SampleData.studentName, style: Theme.of(context).textTheme.titleLarge),
        Text('Class ${SampleData.studentClass} · Roll ${SampleData.studentRoll} · ${SampleData.studentAdmNo}', style: Theme.of(context).textTheme.bodySmall),
        _gap(14),
        Row(children: const [
          BentoTile(color: _green, flex: 2, child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [TileKicker('Attendance'), TileBig('96.2%'), Text('Term 2', style: TextStyle(color: _soft))])),
          SizedBox(width: 12),
          BentoTile(flex: 1, child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [TileKicker('Grade'), TileBig('A'), Text('Half Yearly', style: TextStyle(color: _soft))])),
          SizedBox(width: 12),
          BentoTile(flex: 1, child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [TileKicker('Rank'), TileBig('3'), Text('of 24', style: TextStyle(color: _soft))])),
        ]),
        _gap(),
        Row(children: const [
          BentoTile(color: _amber, flex: 2, child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [TileKicker('Fee balance'), TileBig('₹17,625', color: _warn), Text('Q4 · due 10 Jan 2027', style: TextStyle(color: _soft))])),
          SizedBox(width: 12),
          BentoTile(flex: 1, child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [TileKicker('Today'), Text('Present', style: TextStyle(fontSize: 20, fontWeight: FontWeight.w700)), Text('all 6 periods', style: TextStyle(color: _soft))])),
        ]),
        _gap(),
        Row(children: const [
          BentoTile(
            child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
              TileKicker('Next up'),
              TileRow(label: 'Next period', value: 'P4 Social Science · 10:30'),
              TileRow(label: 'Bus Route 7', value: 'Delayed 15 min', valueColor: _warn),
              TileRow(label: 'PTM', value: '12 Dec 10:00–13:00'),
            ]),
          ),
        ]),
      ]),
    );
  }
}

/// Flow 3: timetable.
class D12TimetableScreen extends StatelessWidget {
  const D12TimetableScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return BentoScreen(
      number: '03',
      title: 'Timetable',
      child: Column(children: [
        Row(children: const [
          BentoTile(color: _blue, flex: 2, child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [TileKicker('Now · 09:00 IST'), TileBig('P3 Science'), Text('Farah Khan · Lab 2', style: TextStyle(color: _soft))])),
          SizedBox(width: 12),
          BentoTile(flex: 1, child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [TileKicker('Next'), TileBig('P4'), Text('10:30', style: TextStyle(color: _soft))])),
        ]),
        _gap(),
        Row(children: [
          BentoTile(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                const TileKicker('Class 8-A · Monday 07 Dec 2026'),
                _gap(6),
                ...SampleData.timetable.map((p) => TileRow(label: 'P${p.$1} · ${p.$2}', value: '${p.$3} — ${p.$4}')),
                const Text('Break 10:15–10:30 · Lunch 12:45–13:30 · School day 08:00–15:00.', style: TextStyle(color: _soft)),
              ],
            ),
          ),
        ]),
        _gap(),
        const Row(children: [
          BentoTile(color: _amber, child: Text('○ Class 9-C has no timetable published for next week yet.', style: TextStyle(color: _soft))),
        ]),
      ]),
    );
  }
}

/// Flow 4: attendance.
class D12AttendanceScreen extends StatelessWidget {
  const D12AttendanceScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return BentoScreen(
      number: '04',
      title: 'Attendance',
      child: Column(children: [
        Row(children: const [
          BentoTile(color: _green, child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [TileKicker('Riya · Term 2'), TileBig('96.2%')])),
          SizedBox(width: 12),
          BentoTile(child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [TileKicker('Class 8-A today'), TileBig('21 / 24'), Text('2 absent · 1 leave', style: TextStyle(color: _soft))])),
        ]),
        _gap(),
        Row(children: const [
          BentoTile(
            child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
              TileKicker('Week · 30 Nov – 05 Dec'),
              TileRow(label: 'Mon 30 Nov', value: '91.7%'),
              TileRow(label: 'Tue 01 Dec', value: '95.8%'),
              TileRow(label: 'Wed 02 Dec', value: '87.5%'),
              TileRow(label: 'Thu 03 Dec', value: '95.8%'),
              TileRow(label: 'Fri 04 Dec', value: '91.7%'),
              TileRow(label: 'Sat 05 Dec', value: '100% (half day)'),
            ]),
          ),
        ]),
        _gap(),
        const Row(children: [
          BentoTile(color: _amber, child: Text('⟳ Period 3 sync in progress — last confirmed copy shown.', style: TextStyle(color: _soft))),
        ]),
      ]),
    );
  }
}

/// Flow 5: results.
class D12ResultsScreen extends StatelessWidget {
  const D12ResultsScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return BentoScreen(
      number: '05',
      title: 'Results',
      child: Column(children: [
        Row(children: const [
          BentoTile(color: _green, flex: 2, child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [TileKicker('Half Yearly · Term 1'), TileBig('520 / 600'), Text('86.7% · Grade A · Rank 3 of 24', style: TextStyle(color: _soft))])),
        ]),
        _gap(),
        Row(children: [
          BentoTile(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                const TileKicker('Subject scores'),
                _gap(6),
                ...SampleData.results.map((r) => TileRow(label: r.$1, value: '${r.$2} / 100')),
              ],
            ),
          ),
        ]),
        _gap(),
        const Row(children: [
          BentoTile(child: Text('○ No library fines for Riya Singh — 0 overdue books.', style: TextStyle(color: _soft))),
        ]),
      ]),
    );
  }
}

/// Flow 6: fee status.
class D12FeesScreen extends StatelessWidget {
  const D12FeesScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return BentoScreen(
      number: '06',
      title: 'Fees',
      child: Column(children: [
        Row(children: const [
          BentoTile(color: _amber, flex: 2, child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [TileKicker('Balance due'), TileBig('₹17,625', color: _warn), Text('Q4 · due 10 Jan 2027', style: TextStyle(color: _soft))])),
          SizedBox(width: 12),
          BentoTile(flex: 1, child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [TileKicker('Paid'), TileBig('₹52,875'), Text('3 of 4', style: TextStyle(color: _soft))])),
        ]),
        _gap(),
        Row(children: const [
          BentoTile(
            child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
              TileKicker('Instalments · Annual total ₹70,500'),
              TileRow(label: 'Q1 · 05 Apr 2026', value: '₹17,625 paid · UPI · REC-2026-1042'),
              TileRow(label: 'Q2 · 08 Jul 2026', value: '₹17,625 paid · UPI · REC-2026-2088'),
              TileRow(label: 'Q3 · 06 Oct 2026', value: '₹17,625 paid · Card · REC-2026-3310'),
              TileRow(label: 'Q4 · due 10 Jan 2027', value: '₹17,625 unpaid', valueColor: _warn),
            ]),
          ),
        ]),
        _gap(),
        Row(children: const [
          BentoTile(color: _green, child: Text('✓ Q3 payment confirmed — receipt REC-2026-3310 issued.', style: TextStyle(color: _ok))),
        ]),
        _gap(),
        Row(children: const [
          BentoTile(color: _rose, child: Text('✕ A payment attempt on 05 Dec failed (gateway timeout). No money debited; the retry succeeded.', style: TextStyle(color: _bad))),
        ]),
        _gap(),
        SizedBox(
          width: double.infinity,
          child: FilledButton(
            style: FilledButton.styleFrom(backgroundColor: _accent, foregroundColor: _tile, shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(999)), padding: const EdgeInsets.symmetric(vertical: 14)),
            onPressed: () {},
            child: const Text('PAY Q4 · ₹17,625', style: TextStyle(fontWeight: FontWeight.w700)),
          ),
        ),
      ]),
    );
  }
}

/// Flow 7: notifications.
class D12NotificationsScreen extends StatelessWidget {
  const D12NotificationsScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return BentoScreen(
      number: '07',
      title: 'Notifications',
      child: Column(
        children: SampleData.notifications
            .map((n) => Padding(
                  padding: const EdgeInsets.only(bottom: 12),
                  child: Row(children: [
                    BentoTile(
                      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                        TileKicker('${n.$1} · ${n.$2}'),
                        _gap(4),
                        Text(n.$3),
                      ]),
                    ),
                  ]),
                ))
            .toList(),
      ),
    );
  }
}

/// Flow 8: chat.
class D12ChatScreen extends StatelessWidget {
  const D12ChatScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return BentoScreen(
      number: '08',
      title: 'Chat — Anita Sharma',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        const TileKicker('Class Teacher · 8-A'),
        _gap(10),
        _chatTile('Riya did very well in the maths quiz today, 19/20.', '06 Dec 16:32 · Read', false),
        _chatTile('Thank you! We will revise fractions this weekend.', '06 Dec 18:05 · Read', true),
        _gap(6),
        const Row(children: [
          BentoTile(color: _amber, child: Text('○ 1 unread message from the school office, 07 Dec 07:50: “PTM on 12 Dec 2026, 10:00–13:00, Class 8-A.”', style: TextStyle(color: _soft))),
        ]),
        _gap(),
        const Row(children: [
          BentoTile(child: Text('◐ Offline: messages queue and send when the network returns.', style: TextStyle(color: _warn))),
        ]),
      ]),
    );
  }

  Widget _chatTile(String text, String meta, bool mine) {
    return Align(
      alignment: mine ? Alignment.centerRight : Alignment.centerLeft,
      child: Container(
        constraints: const BoxConstraints(maxWidth: 300),
        margin: const EdgeInsets.only(bottom: 10),
        padding: const EdgeInsets.all(14),
        decoration: BoxDecoration(
          color: mine ? _accent : _tile,
          borderRadius: BorderRadius.circular(16),
          border: Border.all(color: _line),
        ),
        child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
          Text(text, style: TextStyle(color: mine ? _tile : _ink)),
          const SizedBox(height: 4),
          Text(meta, style: TextStyle(fontSize: 11, color: mine ? const Color(0xFFD6E4F0) : _soft)),
        ]),
      ),
    );
  }
}

/// Flow 9: profile / security settings.
class D12ProfileScreen extends StatelessWidget {
  const D12ProfileScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return BentoScreen(
      number: '09',
      title: 'Profile & security',
      child: Column(children: [
        Row(children: [
          BentoTile(
            color: _blue,
            child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
              Text(SampleData.guardianName, style: Theme.of(context).textTheme.titleLarge),
              Text('Parent of ${SampleData.studentName} · ${SampleData.guardianPhone}', style: Theme.of(context).textTheme.bodySmall),
            ]),
          ),
        ]),
        _gap(),
        Row(children: const [
          BentoTile(
            child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
              TileKicker('Security'),
              TileRow(label: 'Biometric unlock', value: 'On · fingerprint'),
              TileRow(label: 'Session timeout', value: '30 days on this device'),
              TileRow(label: 'Notifications', value: 'Attendance, fees, results'),
              TileRow(label: 'Language', value: 'English'),
            ]),
          ),
        ]),
        _gap(),
        Row(children: const [
          BentoTile(color: _rose, child: Text('⊘ A parent account cannot open the admin audit log. Admin role required.', style: TextStyle(color: _bad))),
        ]),
        _gap(),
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
const List<({String label, WidgetBuilder build})> d12Flows = [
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

Widget _login(BuildContext c) => const D12LoginScreen();
Widget _home(BuildContext c) => const D12HomeScreen();
Widget _timetable(BuildContext c) => const D12TimetableScreen();
Widget _attendance(BuildContext c) => const D12AttendanceScreen();
Widget _results(BuildContext c) => const D12ResultsScreen();
Widget _fees(BuildContext c) => const D12FeesScreen();
Widget _notifications(BuildContext c) => const D12NotificationsScreen();
Widget _chat(BuildContext c) => const D12ChatScreen();
Widget _profile(BuildContext c) => const D12ProfileScreen();
