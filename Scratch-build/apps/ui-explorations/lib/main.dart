// UI explorations index app.
// Lists every design direction; each direction owns one file under
// lib/directions/. Tap a direction to open its flows.
import 'package:flutter/material.dart';
import 'directions/d01_swiss_grid.dart';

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
          for (var i = 2; i <= 15; i++)
            ListTile(
              title: Text('${i.toString().padLeft(2, '0')} — TODO'),
              subtitle: const Text('Not built yet. Copy direction 01 as the template.'),
              trailing: const Text('TODO', style: TextStyle(color: Color(0xFF555555))),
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
