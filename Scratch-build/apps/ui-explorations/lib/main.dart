// UI explorations index app.
// Lists every design direction; each direction owns one file under
// lib/directions/. Tap a direction to open its flows.
import 'package:flutter/material.dart';
import 'directions/d01_swiss_grid.dart';
import 'directions/d02_editorial.dart';
import 'directions/d03_brutalist.dart';
import 'directions/d04_glass.dart';
import 'directions/d05_warm.dart';
import 'directions/d06_command.dart';
import 'directions/d07_minimal.dart';
import 'directions/d08_atlas.dart';
import 'directions/d09_finance.dart';
import 'directions/d10_wayfinding.dart';
import 'directions/d11_cardless.dart';
import 'directions/d12_bento.dart';
import 'directions/d13_accessible.dart';
import 'directions/d14_companion.dart';
import 'directions/d15_premium.dart';

void main() => runApp(const UiExplorationsApp());

class UiExplorationsApp extends StatelessWidget {
  const UiExplorationsApp({super.key});
  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'UI Explorations — Greenwood High',
      theme: swissTheme(),
      home: const DirectionIndexScreen(),
    );
  }
}

class DirectionIndexScreen extends StatelessWidget {
  const DirectionIndexScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('UI Explorations — 15 directions')),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          const Text('GREENWOOD HIGH SCHOOL', style: TextStyle(fontSize: 11, fontWeight: FontWeight.w600, letterSpacing: 1.2, color: Color(0xFF555555))),
          const SizedBox(height: 6),
          const Text('Fifteen completely scratch-built UI design directions', style: TextStyle(fontSize: 22, fontWeight: FontWeight.w700)),
          const SizedBox(height: 16),
          const Divider(thickness: 3, color: Color(0xFF111111)),
          ListTile(
            title: const Text('01 — Institutional Swiss Grid'),
            subtitle: const Text('Precise typography, strict alignment, restrained colour.'),
            trailing: const Text('DONE', style: TextStyle(color: Color(0xFF0A6B2E), fontWeight: FontWeight.w700)),
            onTap: () => Navigator.of(context).push(
              MaterialPageRoute(builder: (_) => const D01FlowIndexScreen()),
            ),
          ),
          const Divider(),
          ListTile(
            title: const Text('02 — Modern Academic Editorial'),
            subtitle: const Text('Editorial hierarchy, generous whitespace, calm character.'),
            trailing: const Text('DONE', style: TextStyle(color: Color(0xFF0A6B2E), fontWeight: FontWeight.w700)),
            onTap: () => Navigator.of(context).push(
              MaterialPageRoute(builder: (_) => const FlowIndexScreen(title: '02 — Modern Academic Editorial', flows: d02Flows)),
            ),
          ),
          const Divider(),
          ListTile(
            title: const Text('03 — Neo-Brutalist Campus'),
            subtitle: const Text('Bold geometry, confident borders, expressive type.'),
            trailing: const Text('DONE', style: TextStyle(color: Color(0xFF0A6B2E), fontWeight: FontWeight.w700)),
            onTap: () => Navigator.of(context).push(
              MaterialPageRoute(builder: (_) => const FlowIndexScreen(title: '03 — Neo-Brutalist Campus', flows: d03Flows)),
            ),
          ),
          const Divider(),
          ListTile(
            title: const Text('04 — Soft Spatial / Glass'),
            subtitle: const Text('Layered surfaces, depth, translucent panels.'),
            trailing: const Text('DONE', style: TextStyle(color: Color(0xFF0A6B2E), fontWeight: FontWeight.w700)),
            onTap: () => Navigator.of(context).push(
              MaterialPageRoute(builder: (_) => const FlowIndexScreen(title: '04 — Soft Spatial / Glass', flows: d04Flows)),
            ),
          ),
          const Divider(),
          ListTile(
            title: const Text('05 — Warm Human-Centered'),
            subtitle: const Text('Warm neutrals, friendly shapes, approachable flows.'),
            trailing: const Text('DONE', style: TextStyle(color: Color(0xFF0A6B2E), fontWeight: FontWeight.w700)),
            onTap: () => Navigator.of(context).push(
              MaterialPageRoute(builder: (_) => const FlowIndexScreen(title: '05 — Warm Human-Centered', flows: d05Flows)),
            ),
          ),
          const Divider(),
          ListTile(
            title: const Text('06 — Data Command Center'),
            subtitle: const Text('Dense operational dashboards, live status, tables.'),
            trailing: const Text('DONE', style: TextStyle(color: Color(0xFF0A6B2E), fontWeight: FontWeight.w700)),
            onTap: () => Navigator.of(context).push(
              MaterialPageRoute(builder: (_) => const FlowIndexScreen(title: '06 — Data Command Center', flows: d06Flows)),
            ),
          ),
          const Divider(),
          ListTile(
            title: const Text('07 — Minimal Native Productivity'),
            subtitle: const Text('Platform-aware patterns, fast tasks, low noise.'),
            trailing: const Text('DONE', style: TextStyle(color: Color(0xFF0A6B2E), fontWeight: FontWeight.w700)),
            onTap: () => Navigator.of(context).push(
              MaterialPageRoute(builder: (_) => const FlowIndexScreen(title: '07 — Minimal Native Productivity', flows: d07Flows)),
            ),
          ),
          const Divider(),
          ListTile(
            title: const Text('08 — Color-Coded Academic Atlas'),
            subtitle: const Text('Visual identities for schools, subjects, states.'),
            trailing: const Text('DONE', style: TextStyle(color: Color(0xFF0A6B2E), fontWeight: FontWeight.w700)),
            onTap: () => Navigator.of(context).push(
              MaterialPageRoute(builder: (_) => const FlowIndexScreen(title: '08 — Color-Coded Academic Atlas', flows: d08Flows)),
            ),
          ),
          const Divider(),
          ListTile(
            title: const Text('09 — Modern Financial Operations'),
            subtitle: const Text('Money hierarchy, reconciliation, fees, audit.'),
            trailing: const Text('DONE', style: TextStyle(color: Color(0xFF0A6B2E), fontWeight: FontWeight.w700)),
            onTap: () => Navigator.of(context).push(
              MaterialPageRoute(builder: (_) => const FlowIndexScreen(title: '09 — Modern Financial Operations', flows: d09Flows)),
            ),
          ),
          const Divider(),
          ListTile(
            title: const Text('10 — Campus Wayfinding System'),
            subtitle: const Text('Maps, locations, hostel and campus navigation.'),
            trailing: const Text('DONE', style: TextStyle(color: Color(0xFF0A6B2E), fontWeight: FontWeight.w700)),
            onTap: () => Navigator.of(context).push(
              MaterialPageRoute(builder: (_) => const FlowIndexScreen(title: '10 — Campus Wayfinding System', flows: d10Flows)),
            ),
          ),
          const Divider(),
          ListTile(
            title: const Text('11 — Cardless Information Architecture'),
            subtitle: const Text('Grids, rows, dividers, tables, no cards.'),
            trailing: const Text('DONE', style: TextStyle(color: Color(0xFF0A6B2E), fontWeight: FontWeight.w700)),
            onTap: () => Navigator.of(context).push(
              MaterialPageRoute(builder: (_) => const FlowIndexScreen(title: '11 — Cardless Information Architecture', flows: d11Flows)),
            ),
          ),
          const Divider(),
          ListTile(
            title: const Text('12 — Modular Bento Workspace'),
            subtitle: const Text('Configurable role-based workspaces.'),
            trailing: const Text('DONE', style: TextStyle(color: Color(0xFF0A6B2E), fontWeight: FontWeight.w700)),
            onTap: () => Navigator.of(context).push(
              MaterialPageRoute(builder: (_) => const FlowIndexScreen(title: '12 — Modular Bento Workspace', flows: d12Flows)),
            ),
          ),
          const Divider(),
          ListTile(
            title: const Text('13 — Accessible High-Contrast Utility'),
            subtitle: const Text('Robust contrast, scalable type, visible focus.'),
            trailing: const Text('DONE', style: TextStyle(color: Color(0xFF0A6B2E), fontWeight: FontWeight.w700)),
            onTap: () => Navigator.of(context).push(
              MaterialPageRoute(builder: (_) => const FlowIndexScreen(title: '13 — Accessible High-Contrast Utility', flows: d13Flows)),
            ),
          ),
          const Divider(),
          ListTile(
            title: const Text('14 — Playful Student Companion'),
            subtitle: const Text('Expressive student experience, progress, notices.'),
            trailing: const Text('DONE', style: TextStyle(color: Color(0xFF0A6B2E), fontWeight: FontWeight.w700)),
            onTap: () => Navigator.of(context).push(
              MaterialPageRoute(builder: (_) => const FlowIndexScreen(title: '14 — Playful Student Companion', flows: d14Flows)),
            ),
          ),
          const Divider(),
          ListTile(
            title: const Text('15 — Premium Institutional Suite'),
            subtitle: const Text('Refined enterprise identity, polished tables.'),
            trailing: const Text('DONE', style: TextStyle(color: Color(0xFF0A6B2E), fontWeight: FontWeight.w700)),
            onTap: () => Navigator.of(context).push(
              MaterialPageRoute(builder: (_) => const FlowIndexScreen(title: '15 — Premium Institutional Suite', flows: d15Flows)),
            ),
          ),
        ],
      ),
    );
  }
}

class D01FlowIndexScreen extends StatelessWidget {
  const D01FlowIndexScreen({super.key});
  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('01 — Institutional Swiss Grid')),
      body: ListView.separated(
        padding: const EdgeInsets.all(16),
        itemCount: d01Flows.length,
        separatorBuilder: (context, index) => const Divider(),
        itemBuilder: (context, i) {
          final flow = d01Flows[i];
          return ListTile(
            title: Text(flow.label),
            trailing: const Icon(Icons.chevron_right),
            onTap: () => Navigator.of(context).push(
              MaterialPageRoute(builder: flow.build),
            ),
          );
        },
      ),
    );
  }
}

const List<({String label, WidgetBuilder build})> d04Flows = [
  (label: '01 Login / biometric', build: _d04Login),
  (label: '02 Parent home', build: _d04Home),
  (label: '03 Timetable', build: _d04Timetable),
  (label: '04 Attendance', build: _d04Attendance),
  (label: '05 Results', build: _d04Results),
  (label: '06 Fees', build: _d04Fees),
  (label: '07 Notifications', build: _d04Notifications),
  (label: '08 Chat', build: _d04Chat),
  (label: '09 Profile & security', build: _d04Profile),
];

Widget _d04Login(BuildContext c) => const D04LoginScreen();
Widget _d04Home(BuildContext c) => const D04HomeScreen();
Widget _d04Timetable(BuildContext c) => const D04TimetableScreen();
Widget _d04Attendance(BuildContext c) => const D04AttendanceScreen();
Widget _d04Results(BuildContext c) => const D04ResultsScreen();
Widget _d04Fees(BuildContext c) => const D04FeesScreen();
Widget _d04Notifications(BuildContext c) => const D04NotificationsScreen();
Widget _d04Chat(BuildContext c) => const D04ChatScreen();
Widget _d04Profile(BuildContext c) => const D04ProfileScreen();

const List<({String label, WidgetBuilder build})> d05Flows = [
  (label: '01 Login / biometric', build: _d05Login),
  (label: '02 Parent home', build: _d05Home),
  (label: '03 Timetable', build: _d05Timetable),
  (label: '04 Attendance', build: _d05Attendance),
  (label: '05 Results', build: _d05Results),
  (label: '06 Fees', build: _d05Fees),
  (label: '07 Notifications', build: _d05Notifications),
  (label: '08 Chat', build: _d05Chat),
  (label: '09 Profile & security', build: _d05Profile),
];

Widget _d05Login(BuildContext c) => const D05LoginScreen();
Widget _d05Home(BuildContext c) => const D05HomeScreen();
Widget _d05Timetable(BuildContext c) => const D05TimetableScreen();
Widget _d05Attendance(BuildContext c) => const D05AttendanceScreen();
Widget _d05Results(BuildContext c) => const D05ResultsScreen();
Widget _d05Fees(BuildContext c) => const D05FeesScreen();
Widget _d05Notifications(BuildContext c) => const D05NotificationsScreen();
Widget _d05Chat(BuildContext c) => const D05ChatScreen();
Widget _d05Profile(BuildContext c) => const D05ProfileScreen();

class FlowIndexScreen extends StatelessWidget {
  const FlowIndexScreen({super.key, required this.title, required this.flows});
  final String title;
  final List<({String label, WidgetBuilder build})> flows;
  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: Text(title)),
      body: ListView.separated(
        padding: const EdgeInsets.all(16),
        itemCount: flows.length,
        separatorBuilder: (context, index) => const Divider(),
        itemBuilder: (context, i) {
          final flow = flows[i];
          return ListTile(
            title: Text(flow.label),
            trailing: const Icon(Icons.chevron_right),
            onTap: () => Navigator.of(context).push(
              MaterialPageRoute(builder: flow.build),
            ),
          );
        },
      ),
    );
  }
}
