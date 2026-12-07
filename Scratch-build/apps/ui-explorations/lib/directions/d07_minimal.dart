// Direction 07 — Minimal Native Productivity (Flutter).
// Platform-native parent app: large type, one primary action per screen,
// generous spacing, bottom-nav feel, soft cards, one blue accent.
// Covers all nine required mobile flows.
import 'package:flutter/material.dart';
import '../sample_data.dart';

const _ink = Color(0xFF1C1C1E);
const _paper = Color(0xFFF7F7F5);
const _card = Color(0xFFFFFFFF);
const _soft = Color(0xFF6B6B70);
const _hairline = Color(0xFFE5E5EA);
const _accent = Color(0xFF0A84FF);
const _ok = Color(0xFF248A3D);
const _warn = Color(0xFF9A6A00);
const _bad = Color(0xFFC92A2A);

ThemeData minimalTheme() {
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
      titleLarge: TextStyle(fontSize: 30, fontWeight: FontWeight.w700, color: _ink, letterSpacing: -0.5),
      titleMedium: TextStyle(fontSize: 18, fontWeight: FontWeight.w700, color: _ink),
      bodyMedium: TextStyle(fontSize: 17, color: _ink),
      bodySmall: TextStyle(fontSize: 15, color: _soft),
      labelSmall: TextStyle(fontSize: 13, fontWeight: FontWeight.w600, letterSpacing: 0.5, color: _soft),
    ).apply(fontFamily: 'Roboto'),
    appBarTheme: const AppBarTheme(
      backgroundColor: _paper,
      foregroundColor: _ink,
      elevation: 0,
      centerTitle: false,
      titleTextStyle: TextStyle(fontSize: 17, fontWeight: FontWeight.w600, color: _ink, fontFamily: 'Roboto'),
    ),
  );
}

/// Soft rounded card used on every screen.
class SoftCard extends StatelessWidget {
  const SoftCard({required this.child, super.key});
  final Widget child;
  @override
  Widget build(BuildContext context) {
    return Container(
      margin: const EdgeInsets.only(bottom: 16),
      padding: const EdgeInsets.all(20),
      decoration: BoxDecoration(
        color: _card,
        borderRadius: BorderRadius.circular(16),
        border: Border.all(color: _hairline),
      ),
      child: child,
    );
  }
}

/// Screen shell: large title, generous padding, one primary action slot.
class MinimalScreen extends StatelessWidget {
  const MinimalScreen({required this.title, required this.subtitle, required this.child, this.action, super.key});
  final String title;
  final String subtitle;
  final Widget child;
  final Widget? action;
  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Greenwood High')),
      body: SingleChildScrollView(
        padding: const EdgeInsets.fromLTRB(20, 8, 20, 32),
        child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
          Text(title, style: Theme.of(context).textTheme.titleLarge),
          const SizedBox(height: 6),
          Text(subtitle, style: Theme.of(context).textTheme.bodySmall),
          const SizedBox(height: 24),
          child,
          if (action != null) ...[const SizedBox(height: 8), action!],
        ]),
      ),
    );
  }
}

Widget _primaryButton(String label, {VoidCallback? onPressed}) {
  return SizedBox(
    width: double.infinity,
    child: FilledButton(
      style: FilledButton.styleFrom(
        backgroundColor: _accent,
        foregroundColor: _card,
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(14)),
        padding: const EdgeInsets.symmetric(vertical: 16),
      ),
      onPressed: onPressed ?? () {},
      child: Text(label, style: const TextStyle(fontSize: 17, fontWeight: FontWeight.w600)),
    ),
  );
}

Widget _softRow(String label, String value, {Color? valueColor}) {
  return Padding(
    padding: const EdgeInsets.symmetric(vertical: 9),
    child: Row(crossAxisAlignment: CrossAxisAlignment.start, children: [
      Expanded(child: Text(label, style: const TextStyle(fontSize: 16))),
      const SizedBox(width: 12),
      Flexible(
        child: Text(value, textAlign: TextAlign.right,
            style: TextStyle(fontSize: 16, fontWeight: FontWeight.w600, color: valueColor ?? _ink)),
      ),
    ]),
  );
}

/// Flow 1: login with biometric re-entry.
class D07LoginScreen extends StatelessWidget {
  const D07LoginScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return MinimalScreen(
      title: 'Welcome back',
      subtitle: 'Signed in as Meera Krishnan, Institution Admin. Last login 07 Dec 2026, 08:42 IST.',
      action: _primaryButton('Sign in'),
      child: Column(children: [
        SoftCard(
          child: Column(children: [
            TextField(decoration: const InputDecoration(border: OutlineInputBorder(), labelText: 'Email'), controller: TextEditingController(text: 'meera.krishnan@greenwoodhigh.edu.in')),
            const SizedBox(height: 14),
            TextField(decoration: const InputDecoration(border: OutlineInputBorder(), labelText: 'Password'), obscureText: true, controller: TextEditingController(text: 'password')),
            const SizedBox(height: 14),
            const Text('Forgot password?', style: TextStyle(color: _accent, fontSize: 16)),
          ]),
        ),
        SoftCard(
          child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
            Text('Biometric re-entry', style: Theme.of(context).textTheme.titleMedium),
            const SizedBox(height: 8),
            const Text('Welcome back, Rajesh Singh. Confirm with your fingerprint to reopen the parent home. No password needed for 30 days on this device.'),
            const SizedBox(height: 14),
            SizedBox(
              width: double.infinity,
              child: OutlinedButton.icon(
                onPressed: () {},
                icon: const Icon(Icons.fingerprint, color: _accent),
                label: const Text('Unlock with fingerprint', style: TextStyle(color: _ink, fontSize: 16)),
                style: OutlinedButton.styleFrom(shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(14)), padding: const EdgeInsets.symmetric(vertical: 14)),
              ),
            ),
            const SizedBox(height: 10),
            const Text('✓ Session valid until 15:00 IST.', style: TextStyle(color: _ok)),
          ]),
        ),
      ]),
    );
  }
}

/// Flow 2: student / parent home.
class D07HomeScreen extends StatelessWidget {
  const D07HomeScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return MinimalScreen(
      title: 'Riya Singh',
      subtitle: 'Monday, 07 Dec 2026 · Class 8-A · Roll 1',
      child: Column(children: [
        SoftCard(
          child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
            Text('Today', style: Theme.of(context).textTheme.titleMedium),
            const SizedBox(height: 10),
            _softRow('Attendance', '96.2%', valueColor: _ok),
            _softRow('Half Yearly', '520 / 600 · Grade A'),
            _softRow('Rank', '3 of 24'),
            _softRow('Now', 'Present · all 6 periods', valueColor: _ok),
            _softRow('Next', 'Social Science · 10:30'),
          ]),
        ),
        SoftCard(
          child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
            Text('Needs you', style: Theme.of(context).textTheme.titleMedium),
            const SizedBox(height: 10),
            _softRow('Fee balance', '₹17,625 due 10 Jan 2027', valueColor: _warn),
            _softRow('Bus Route 7', 'Delayed 15 min', valueColor: _warn),
            const SizedBox(height: 6),
            const Text('PTM on 12 Dec 2026, 10:00–13:00, Class 8-A.', style: TextStyle(color: _soft)),
          ]),
        ),
      ]),
    );
  }
}

/// Flow 3: timetable.
class D07TimetableScreen extends StatelessWidget {
  const D07TimetableScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return MinimalScreen(
      title: 'Monday, 07 Dec',
      subtitle: 'Class 8-A · School day 08:00–15:00',
      child: Column(children: [
        SoftCard(
          child: Column(
            children: SampleData.timetable
                .map((p) => _softRow('P${p.$1} · ${p.$2}', '${p.$3}\n${p.$4} · ${p.$5}'))
                .toList(),
          ),
        ),
        const Text('Break 10:15–10:30 · Lunch 12:45–13:30.', style: TextStyle(color: _soft)),
        const SizedBox(height: 10),
        const Text('○ Class 9-C has no timetable published for next week yet.', style: TextStyle(color: _soft)),
      ]),
    );
  }
}

/// Flow 4: attendance.
class D07AttendanceScreen extends StatelessWidget {
  const D07AttendanceScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return MinimalScreen(
      title: 'Attendance',
      subtitle: 'Term 2 · Class 8-A · Riya Singh',
      action: _primaryButton('Mark all present'),
      child: Column(children: [
        SoftCard(
          child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
            Text('96.2%', style: Theme.of(context).textTheme.titleLarge),
            const Text('21 present today, 2 absent, 1 on leave.', style: TextStyle(color: _soft)),
            const SizedBox(height: 12),
            _softRow('Absent', 'Kabir Das, Dev Patel'),
            _softRow('Leave', 'Sana Sheikh (medical)'),
            _softRow('Term 2 average', '92.4%'),
          ]),
        ),
        SoftCard(
          child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
            Text('This week', style: Theme.of(context).textTheme.titleMedium),
            const SizedBox(height: 8),
            _softRow('Mon 30 Nov', '91.7%'),
            _softRow('Tue 01 Dec', '95.8%'),
            _softRow('Wed 02 Dec', '87.5%'),
            _softRow('Thu 03 Dec', '95.8%'),
            _softRow('Fri 04 Dec', '91.7%'),
            _softRow('Sat 05 Dec', '100% (half day)'),
          ]),
        ),
        const Text('Syncing period 3 — the last confirmed copy is shown.', style: TextStyle(color: _warn)),
      ]),
    );
  }
}

/// Flow 5: results.
class D07ResultsScreen extends StatelessWidget {
  const D07ResultsScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return MinimalScreen(
      title: 'Half Yearly',
      subtitle: 'Term 1 · 520 / 600 · 86.7% · Grade A · Rank 3 of 24',
      child: Column(children: [
        SoftCard(
          child: Column(
            children: SampleData.results.map((r) => _softRow(r.$1, '${r.$2} / 100')).toList(),
          ),
        ),
        const Text('○ No library fines for Riya Singh — 0 overdue books.', style: TextStyle(color: _soft)),
      ]),
    );
  }
}

/// Flow 6: fee status.
class D07FeesScreen extends StatelessWidget {
  const D07FeesScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return MinimalScreen(
      title: 'Fees',
      subtitle: 'Academic year 2026–27 · Annual total ₹70,500',
      action: _primaryButton('Pay Q4 · ₹17,625'),
      child: Column(children: [
        SoftCard(
          child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
            Text('₹${SampleData.feeBalance}', style: Theme.of(context).textTheme.titleLarge),
            const Text('Due 10 Jan 2027 · ₹52,875 paid so far · On track', style: TextStyle(color: _soft)),
            const SizedBox(height: 12),
            _softRow('Q1 · 05 Apr 2026 · UPI', '₹17,625 · REC-2026-1042'),
            _softRow('Q2 · 08 Jul 2026 · UPI', '₹17,625 · REC-2026-2088'),
            _softRow('Q3 · 06 Oct 2026 · Card', '₹17,625 · REC-2026-3310'),
            _softRow('Q4 · due 10 Jan 2027', '₹17,625 unpaid', valueColor: _warn),
          ]),
        ),
        const Text('✓ Q3 payment confirmed — receipt REC-2026-3310 issued.', style: TextStyle(color: _ok)),
        const SizedBox(height: 6),
        const Text('✕ A payment attempt on 05 Dec failed (gateway timeout). No money debited; the retry succeeded.', style: TextStyle(color: _bad)),
      ]),
    );
  }
}

/// Flow 7: notifications.
class D07NotificationsScreen extends StatelessWidget {
  const D07NotificationsScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return MinimalScreen(
      title: 'Notifications',
      subtitle: 'For Riya Singh · newest first',
      child: Column(
        children: SampleData.notifications
            .map((n) => SoftCard(
                  child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                    Text('${n.$1} · ${n.$2}', style: Theme.of(context).textTheme.labelSmall),
                    const SizedBox(height: 6),
                    Text(n.$3, style: const TextStyle(fontSize: 17)),
                  ]),
                ))
            .toList(),
      ),
    );
  }
}

/// Flow 8: chat.
class D07ChatScreen extends StatelessWidget {
  const D07ChatScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return MinimalScreen(
      title: 'Anita Sharma',
      subtitle: 'Class Teacher · 8-A',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        _bubble('Riya did very well in the maths quiz today, 19/20.', '06 Dec 16:32 · Read', false),
        _bubble('Thank you! We will revise fractions this weekend.', '06 Dec 18:05 · Read', true),
        const SizedBox(height: 8),
        const Text('○ 1 unread message from the school office, 07 Dec 07:50: “PTM on 12 Dec 2026, 10:00–13:00, Class 8-A.”', style: TextStyle(color: _soft)),
        const SizedBox(height: 8),
        const Text('◐ Offline: messages queue and send when the network returns.', style: TextStyle(color: _warn)),
      ]),
    );
  }

  Widget _bubble(String text, String meta, bool mine) {
    return Align(
      alignment: mine ? Alignment.centerRight : Alignment.centerLeft,
      child: Container(
        constraints: const BoxConstraints(maxWidth: 280),
        margin: const EdgeInsets.only(bottom: 12),
        padding: const EdgeInsets.symmetric(vertical: 12, horizontal: 16),
        decoration: BoxDecoration(
          color: mine ? _accent : _card,
          borderRadius: BorderRadius.circular(20),
          border: mine ? null : Border.all(color: _hairline),
        ),
        child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
          Text(text, style: TextStyle(fontSize: 16, color: mine ? _card : _ink)),
          const SizedBox(height: 4),
          Text(meta, style: TextStyle(fontSize: 12, color: mine ? const Color(0xFFD6E9FF) : _soft)),
        ]),
      ),
    );
  }
}

/// Flow 9: profile / security settings.
class D07ProfileScreen extends StatelessWidget {
  const D07ProfileScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return MinimalScreen(
      title: 'Rajesh Singh',
      subtitle: 'Parent of Riya Singh · +91 98765 00001',
      child: Column(children: [
        SoftCard(
          child: Column(children: [
            _softRow('Biometric unlock', 'On · fingerprint'),
            _softRow('Session', '30 days on this device'),
            _softRow('Notifications', 'Attendance, fees, results'),
            _softRow('Language', 'English'),
          ]),
        ),
        const Text('⊘ A parent account cannot open the admin audit log. Admin role required.', style: TextStyle(color: _bad)),
        const SizedBox(height: 16),
        SizedBox(
          width: double.infinity,
          child: OutlinedButton(
            onPressed: () {},
            style: OutlinedButton.styleFrom(shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(14)), padding: const EdgeInsets.symmetric(vertical: 15)),
            child: const Text('Sign out', style: TextStyle(color: _bad, fontSize: 17, fontWeight: FontWeight.w600)),
          ),
        ),
      ]),
    );
  }
}

/// All nine flows, in order, for the direction index.
const List<({String label, WidgetBuilder build})> d07Flows = [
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

Widget _login(BuildContext c) => const D07LoginScreen();
Widget _home(BuildContext c) => const D07HomeScreen();
Widget _timetable(BuildContext c) => const D07TimetableScreen();
Widget _attendance(BuildContext c) => const D07AttendanceScreen();
Widget _results(BuildContext c) => const D07ResultsScreen();
Widget _fees(BuildContext c) => const D07FeesScreen();
Widget _notifications(BuildContext c) => const D07NotificationsScreen();
Widget _chat(BuildContext c) => const D07ChatScreen();
Widget _profile(BuildContext c) => const D07ProfileScreen();
