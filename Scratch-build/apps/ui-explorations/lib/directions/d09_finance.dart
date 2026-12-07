// Direction 09 — Modern Financial Operations (Flutter).
// Money first, in a strict hierarchy: balance, ledger, receipts, audit.
// Every paid row carries a receipt number and a reconciliation state.
// Covers all nine required mobile flows.
import 'package:flutter/material.dart';
import '../sample_data.dart';

const _ink = Color(0xFF14201A);
const _paper = Color(0xFFFAF8F2);
const _soft = Color(0xFF4D5A52);
const _hairline = Color(0xFFD8D2C4);
const _accent = Color(0xFF0B6B3A);
const _gold = Color(0xFF8A6D1B);
const _ok = Color(0xFF0B6B3A);
const _warn = Color(0xFF8A5A00);
const _bad = Color(0xFFB3261E);

ThemeData financeTheme() {
  return ThemeData(
    fontFamily: 'Roboto',
    colorScheme: const ColorScheme.light(
      primary: _accent,
      onPrimary: Colors.white,
      surface: Colors.white,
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

/// Money figure: right-aligned tabular numerals.
class MoneyText extends StatelessWidget {
  const MoneyText(this.text, {this.size = 15, this.color, this.bold = false, super.key});
  final String text;
  final double size;
  final Color? color;
  final bool bold;
  @override
  Widget build(BuildContext context) {
    return Text(text,
        textAlign: TextAlign.right,
        style: TextStyle(
            fontSize: size,
            fontWeight: bold ? FontWeight.w700 : FontWeight.w400,
            color: color ?? _ink,
            fontFeatures: const [FontFeature.tabularFigures()]));
  }
}

/// Small status tag, one pattern for paid / due / overdue / matched.
class MoneyTag extends StatelessWidget {
  const MoneyTag(this.text, {required this.color, super.key});
  final String text;
  final Color color;
  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 2),
      decoration: BoxDecoration(border: Border.all(color: color)),
      child: Text(text, style: TextStyle(fontSize: 12, fontWeight: FontWeight.w700, color: color)),
    );
  }
}

/// Screen shell: gold top rule, numbered header, scrollable body.
class FinanceScreen extends StatelessWidget {
  const FinanceScreen({required this.number, required this.title, required this.child, super.key});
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
          Container(height: 4, color: _gold),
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
class D09LoginScreen extends StatelessWidget {
  const D09LoginScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return FinanceScreen(
      number: '01',
      title: 'Login',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        const Text('₹', style: TextStyle(fontSize: 48, fontWeight: FontWeight.w700, color: _accent)),
        Text(SampleData.schoolName, style: Theme.of(context).textTheme.titleMedium),
        const Text('Main Campus · Bengaluru', style: TextStyle(color: _soft)),
        const SizedBox(height: 24),
        Text('Parent account'.toUpperCase(), style: Theme.of(context).textTheme.labelSmall),
        const SizedBox(height: 8),
        TextField(decoration: const InputDecoration(border: OutlineInputBorder(), labelText: 'Phone or email'), controller: TextEditingController(text: '+91 98765 00001')),
        const SizedBox(height: 12),
        TextField(decoration: const InputDecoration(border: OutlineInputBorder(), labelText: 'Password'), obscureText: true, controller: TextEditingController(text: 'password')),
        const SizedBox(height: 16),
        SizedBox(
          width: double.infinity,
          child: FilledButton(
            style: FilledButton.styleFrom(backgroundColor: _accent, foregroundColor: Colors.white, shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(8)), padding: const EdgeInsets.symmetric(vertical: 14)),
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
        const Text('Last sign-in 07 Dec 2026, 08:42 IST. Session valid until 15:00 IST.', style: TextStyle(color: _ok)),
      ]),
    );
  }
}

/// Flow 2: student / parent home, balance-first.
class D09HomeScreen extends StatelessWidget {
  const D09HomeScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return FinanceScreen(
      number: '02',
      title: 'Parent home',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        Text('Monday 07 Dec 2026'.toUpperCase(), style: Theme.of(context).textTheme.labelSmall),
        const SizedBox(height: 6),
        Text(SampleData.studentName, style: Theme.of(context).textTheme.titleLarge),
        Text('Class ${SampleData.studentClass} · Roll ${SampleData.studentRoll} · ${SampleData.studentAdmNo}',
            style: Theme.of(context).textTheme.bodySmall),
        const SizedBox(height: 16),
        Container(
          width: double.infinity,
          padding: const EdgeInsets.all(16),
          decoration: const BoxDecoration(
            color: Colors.white,
            border: Border(
              left: BorderSide(color: _hairline),
              right: BorderSide(color: _hairline),
              bottom: BorderSide(color: _hairline),
              top: BorderSide(color: _gold, width: 3),
            ),
          ),
          child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: const [
            Text('BALANCE DUE', style: TextStyle(fontSize: 11, fontWeight: FontWeight.w600, letterSpacing: 1.2, color: _soft)),
            SizedBox(height: 4),
            MoneyText('₹17,625', size: 32, bold: true, color: _warn),
            Text('Q4 · due 10 Jan 2027 · Status: on track', style: TextStyle(color: _soft)),
            SizedBox(height: 8),
            Text('Paid so far ₹52,875 of ₹70,500', style: TextStyle(fontFeatures: [FontFeature.tabularFigures()])),
          ]),
        ),
        const SizedBox(height: 16),
        Row(children: [
          Expanded(child: _HomeStat(label: 'Attendance', value: '${SampleData.attendancePercent}%')),
          Expanded(child: _HomeStat(label: 'Half Yearly', value: SampleData.halfYearlyGrade)),
          Expanded(child: _HomeStat(label: 'Rank', value: SampleData.halfYearlyRank)),
        ]),
        const SizedBox(height: 8),
        const Divider(thickness: 2, color: _ink),
        const _KvRow(label: 'Today', value: 'Present · all 6 periods'),
        const _KvRow(label: 'Next period', value: 'P4 Social Science · 10:30'),
        const _KvRow(label: 'Bus Route 7', value: 'Delayed 15 min today', valueColor: _warn),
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

class _HomeStat extends StatelessWidget {
  const _HomeStat({required this.label, required this.value});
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
class D09TimetableScreen extends StatelessWidget {
  const D09TimetableScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return FinanceScreen(
      number: '03',
      title: 'Timetable',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        Text('Class 8-A · Monday 07 Dec 2026'.toUpperCase(), style: Theme.of(context).textTheme.labelSmall),
        const SizedBox(height: 8),
        ...SampleData.timetable.map((p) => _KvRow(
              label: 'P${p.$1} · ${p.$2}',
              value: '${p.$3} — ${p.$4} (${p.$5})',
            )),
        const SizedBox(height: 12),
        const Text('Break 10:15–10:30 · Lunch 12:45–13:30 · School day 08:00–15:00.', style: TextStyle(color: _soft)),
        const SizedBox(height: 12),
        const Text('Class 9-C has no timetable published for next week yet.', style: TextStyle(color: _soft)),
      ]),
    );
  }
}

/// Flow 4: attendance.
class D09AttendanceScreen extends StatelessWidget {
  const D09AttendanceScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return FinanceScreen(
      number: '04',
      title: 'Attendance',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        Text('Term 2 · Class 8-A'.toUpperCase(), style: Theme.of(context).textTheme.labelSmall),
        const SizedBox(height: 6),
        Text('${SampleData.attendancePercent}%', style: Theme.of(context).textTheme.titleLarge),
        const Text('Riya Singh · 24 students · 21 present today, 2 absent, 1 on leave.', style: TextStyle(color: _soft)),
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

/// Flow 5: results.
class D09ResultsScreen extends StatelessWidget {
  const D09ResultsScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return FinanceScreen(
      number: '05',
      title: 'Results',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        Text('Half Yearly · Term 1'.toUpperCase(), style: Theme.of(context).textTheme.labelSmall),
        const SizedBox(height: 6),
        Text(SampleData.halfYearlyTotal, style: Theme.of(context).textTheme.titleLarge),
        Text('86.7% · Grade ${SampleData.halfYearlyGrade} · Rank ${SampleData.halfYearlyRank}', style: Theme.of(context).textTheme.bodyMedium),
        const SizedBox(height: 16),
        const Divider(thickness: 2, color: _ink),
        ...SampleData.results.map((r) => _KvRow(label: r.$1, value: '${r.$2} / 100')),
        const SizedBox(height: 12),
        const Text('No library fines for Riya Singh — 0 overdue books.', style: TextStyle(color: _soft)),
      ]),
    );
  }
}

/// Flow 6: fee status — the hero flow. Balance, ledger, receipts.
class D09FeesScreen extends StatelessWidget {
  const D09FeesScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return FinanceScreen(
      number: '06',
      title: 'Fees',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        Text('Academic year 2026-27 · Annual total ₹70,500'.toUpperCase(), style: Theme.of(context).textTheme.labelSmall),
        const SizedBox(height: 6),
        const MoneyText('₹17,625', size: 34, bold: true, color: _warn),
        const Text('Balance due · Q4 · due 10 Jan 2027 · Status: on track', style: TextStyle(color: _soft)),
        const SizedBox(height: 8),
        const MoneyText('Paid so far ₹52,875', size: 15, color: _ok),
        const SizedBox(height: 16),
        const Divider(thickness: 2, color: _ink),
        const _LedgerRow(instalment: 'Q1', paidOn: '05 Apr 2026', method: 'UPI', receipt: 'REC-2026-1042', amount: '₹17,625', paid: true),
        const _LedgerRow(instalment: 'Q2', paidOn: '08 Jul 2026', method: 'UPI', receipt: 'REC-2026-2088', amount: '₹17,625', paid: true),
        const _LedgerRow(instalment: 'Q3', paidOn: '06 Oct 2026', method: 'Card', receipt: 'REC-2026-3310', amount: '₹17,625', paid: true),
        const _LedgerRow(instalment: 'Q4', paidOn: 'due 10 Jan 2027', method: '—', receipt: '—', amount: '₹17,625', paid: false),
        const SizedBox(height: 12),
        const Text('Q3 payment confirmed — receipt REC-2026-3310 issued and reconciled.', style: TextStyle(color: _ok)),
        const SizedBox(height: 4),
        const Text('A payment attempt on 05 Dec failed (gateway timeout). No money debited; the retry succeeded.', style: TextStyle(color: _bad)),
        const SizedBox(height: 16),
        SizedBox(
          width: double.infinity,
          child: FilledButton(
            style: FilledButton.styleFrom(backgroundColor: _accent, foregroundColor: Colors.white, shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(8)), padding: const EdgeInsets.symmetric(vertical: 14)),
            onPressed: () {},
            child: const Text('PAY Q4 · ₹17,625', style: TextStyle(fontWeight: FontWeight.w700)),
          ),
        ),
      ]),
    );
  }
}

/// One ledger row: instalment, date, method, receipt, amount, reconciliation.
class _LedgerRow extends StatelessWidget {
  const _LedgerRow({required this.instalment, required this.paidOn, required this.method, required this.receipt, required this.amount, required this.paid});
  final String instalment;
  final String paidOn;
  final String method;
  final String receipt;
  final String amount;
  final bool paid;
  @override
  Widget build(BuildContext context) {
    return Column(
      children: [
        Padding(
          padding: const EdgeInsets.symmetric(vertical: 10),
          child: Row(children: [
            SizedBox(width: 32, child: Text(instalment, style: const TextStyle(fontWeight: FontWeight.w700))),
            Expanded(
              child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                Text('$paidOn · $method', style: Theme.of(context).textTheme.bodySmall),
                Text(receipt, style: const TextStyle(fontSize: 14, fontFeatures: [FontFeature.tabularFigures()])),
              ]),
            ),
            Column(crossAxisAlignment: CrossAxisAlignment.end, children: [
              MoneyText(amount, bold: true, color: paid ? _ink : _warn),
              const SizedBox(height: 2),
              MoneyTag(paid ? 'Matched' : 'Due', color: paid ? _ok : _warn),
            ]),
          ]),
        ),
        const Divider(height: 1),
      ],
    );
  }
}

/// Flow 7: notifications.
class D09NotificationsScreen extends StatelessWidget {
  const D09NotificationsScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return FinanceScreen(
      number: '07',
      title: 'Notifications',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: SampleData.notifications
            .map((n) => Padding(
                  padding: const EdgeInsets.only(bottom: 12),
                  child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                    Row(children: [
                      MoneyTag(n.$2, color: n.$2 == 'Fees' ? _accent : _ink),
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

/// Flow 8: chat.
class D09ChatScreen extends StatelessWidget {
  const D09ChatScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return FinanceScreen(
      number: '08',
      title: 'Chat — Anita Sharma',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        Text('Class Teacher · 8-A'.toUpperCase(), style: Theme.of(context).textTheme.labelSmall),
        const SizedBox(height: 12),
        _chatBubble('Riya did very well in the maths quiz today, 19/20.', '06 Dec 16:32 · Read', false),
        _chatBubble('Thank you! We will revise fractions this weekend.', '06 Dec 18:05 · Read', true),
        const SizedBox(height: 12),
        const Divider(),
        const SizedBox(height: 8),
        const Text('1 unread message from the school office, 07 Dec 07:50: “PTM on 12 Dec 2026, 10:00–13:00, Class 8-A.”', style: TextStyle(color: _soft)),
        const SizedBox(height: 12),
        const Text('Offline: messages queue and send when the network returns.', style: TextStyle(color: _warn)),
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
class D09ProfileScreen extends StatelessWidget {
  const D09ProfileScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return FinanceScreen(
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
        const Text('A parent account cannot open the admin audit log. Admin role required.', style: TextStyle(color: _bad)),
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
const List<({String label, WidgetBuilder build})> d09Flows = [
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

Widget _login(BuildContext c) => const D09LoginScreen();
Widget _home(BuildContext c) => const D09HomeScreen();
Widget _timetable(BuildContext c) => const D09TimetableScreen();
Widget _attendance(BuildContext c) => const D09AttendanceScreen();
Widget _results(BuildContext c) => const D09ResultsScreen();
Widget _fees(BuildContext c) => const D09FeesScreen();
Widget _notifications(BuildContext c) => const D09NotificationsScreen();
Widget _chat(BuildContext c) => const D09ChatScreen();
Widget _profile(BuildContext c) => const D09ProfileScreen();
