import 'dart:async';

import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../../core/components/list_row.dart' show formatIndianRupees;
import '../../core/errors/api_error.dart';
import '../../core/models/models.dart';
import '../../core/network/api_client.dart';
import '../../core/ui/illustrations.dart';
import '../../core/ui/motion.dart';
import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import '../academics/academic_repository.dart';
import 'home_mock.dart';
import 'screen_states.dart';

/// Family Home: one calm column per child.
///
/// Children come from the API; everything below the switcher reads
/// from [home_mock.dart] until the homework, grades, tests,
/// circulars and events endpoints exist. Sections are inset groups
/// on the lavender ground with hairline rows, not stacked cards.
/// The page enters once with a short stagger; switching child
/// cross-fades the column.
class DashboardPage extends StatefulWidget {
  const DashboardPage({
    super.key,
    required this.apiClient,
    required this.currentUserId,
    this.initialChildId,
    this.onSelectChild,
  });

  final ValueChanged<String>? onSelectChild;
  final ApiClient apiClient;
  final String currentUserId;
  final String? initialChildId;

  @override
  State<DashboardPage> createState() => _DashboardPageState();
}

class _DashboardPageState extends State<DashboardPage> {
  late final AcademicRepository _academics = AcademicRepository(
    apiClient: widget.apiClient,
  );

  List<StudentRecord> _students = const [];
  String? _selectedId;
  ApiError? _error;
  bool _loading = true;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final students = await _academics.fetchMyStudents();
      if (!mounted) return;
      setState(() {
        _students = students;
        _loading = false;
      });
    } on ApiError catch (e) {
      if (!mounted) return;
      setState(() {
        _error = e;
        _loading = false;
      });
    } on TransportException catch (e) {
      if (!mounted) return;
      setState(() {
        _error = ApiError(
          code: 'platform.offline',
          module: 'platform',
          message: e.message,
        );
        _loading = false;
      });
    }
  }

  int get _index {
    final id = _selectedId ?? widget.initialChildId;
    final i = _students.indexWhere((s) => s.id == id);
    return i < 0 ? 0 : i;
  }

  void _push(String location) => unawaited(context.push(location));

  /// From a detail sheet: close the sheet, then open the full page.
  void _pushFromSheet(String location) {
    Navigator.of(context, rootNavigator: true).pop();
    _push(location);
  }

  @override
  Widget build(BuildContext context) {
    if (_loading) return ScreenStates.loading();
    if (_error != null) return ScreenStates.error(_error!, onRetry: _load);
    if (_students.isEmpty) {
      return ScreenStates.empty(
        title: 'Nothing to show yet',
        body: 'Link your child from the + menu to see their day here.',
      );
    }
    final index = _index;
    final child = _students[index];
    final data = mockForChild(index);

    final focus = _focusOf(data.today);
    final pending = data.homework.where((h) => !h.done).toList();
    final unread = circulars.where((n) => n.unread).length;
    final improving = data.grades.where((g) => g.trend > 0).length;
    final latest = data.tests.first;
    final period = data.today[focus.index];

    void open(Widget detail) => _openDetail(context, detail);

    final tiles = <Widget>[
      _Tile(
        icon: Icons.schedule_rounded,
        hue: (c) => c.brandPrimary,
        label: focus.afterSchool ? 'Tomorrow' : 'Timetable',
        value: period.name,
        sub: '${period.start} · ${period.room}',
        badge: focus.live ? 'Now' : 'Next',
        onTap: () => open(
          _TodaySection(
            periods: data.today,
            onAll: () => _pushFromSheet('/learning/timetable'),
          ),
        ),
      ),
      _Tile(
        icon: Icons.edit_note_rounded,
        hue: (c) => c.subjectsPe,
        label: 'Homework',
        value: pending.isEmpty ? 'All done' : '${pending.length} due',
        sub: pending.isEmpty ? 'Nothing pending' : pending.first.title,
        onTap: () => open(_HomeworkSection(items: data.homework)),
      ),
      _Tile(
        icon: Icons.workspace_premium_rounded,
        hue: (c) => c.subjectsScience,
        label: 'Grades',
        value: _overallGrade(data.grades),
        sub: '$improving subjects improving',
        onTap: () => open(
          _GradesSection(
            grades: data.grades,
            onAll: () => _pushFromSheet('/learning/results'),
          ),
        ),
      ),
      _Tile(
        icon: Icons.insights_rounded,
        hue: (c) => c.subjectsSocial,
        label: 'Test results',
        value:
            '${_TestsSection._fmt(latest.score)}/${_TestsSection._fmt(latest.outOf)}',
        sub: latest.title.split(' · ').last,
        onTap: () => open(
          _TestsSection(
            tests: data.tests,
            onAll: () => _pushFromSheet('/learning/results'),
          ),
        ),
      ),
      _Tile(
        icon: Icons.campaign_rounded,
        hue: (c) => c.subjectsEnglish,
        label: 'Circulars',
        value: unread == 0 ? 'All read' : '$unread new',
        sub: circulars.first.title,
        onTap: () => open(const _CircularsSection()),
      ),
      _Tile(
        icon: Icons.event_rounded,
        hue: (c) => c.subjectsHindi,
        label: 'Events',
        value: '${events.first.day} ${events.first.month}',
        sub: events.first.title,
        onTap: () => open(const _EventsList()),
      ),
    ];

    // Equal-height pairs that still grow with large text.
    Widget row(int i) => IntrinsicHeight(
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Expanded(
            child: _Reveal(index: i + 2, child: tiles[i]),
          ),
          const SizedBox(width: 12),
          Expanded(
            child: _Reveal(index: i + 3, child: tiles[i + 1]),
          ),
        ],
      ),
    );

    // ponytail: one screen, no feed. Fits a 6.1" phone; a scroll view
    // only so large text sizes still reach the bottom row.
    return RefreshIndicator(
      onRefresh: _load,
      child: ListView(
        padding: const EdgeInsets.fromLTRB(
          SchoolSpacing.lg,
          0,
          SchoolSpacing.lg,
          110,
        ),
        children: [
          _Header(
            students: _students,
            index: index,
            onSelect: (i) {
              setState(() => _selectedId = _students[i].id);
              widget.onSelectChild?.call(_students[i].id);
            },
          ),
          _SwapIn(
            key: ValueKey(child.id),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                _Summary(name: child.displayName, data: data),
                const SizedBox(height: 16),
                if (data.fee != null) ...[
                  _Reveal(
                    index: 1,
                    child: _FeeBand(
                      fee: data.fee!,
                      onPay: () => _push('/fees'),
                    ),
                  ),
                  const SizedBox(height: 16),
                ],
                row(0),
                const SizedBox(height: 12),
                row(2),
                const SizedBox(height: 12),
                row(4),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

String _overallGrade(List<Grade> grades) {
  // ponytail: mode of letter grades; swap for the report card's
  // overall grade when that read is wired in.
  final counts = <String, int>{};
  for (final g in grades) {
    counts[g.grade] = (counts[g.grade] ?? 0) + 1;
  }
  return counts.entries.reduce((a, b) => b.value > a.value ? b : a).key;
}

/// Full detail for a tile, in a draggable sheet over Home.
Future<void> _openDetail(BuildContext context, Widget detail) {
  final c = schoolColorsOf(context);
  return showModalBottomSheet<void>(
    context: context,
    isScrollControlled: true,
    useSafeArea: true,
    useRootNavigator: true,
    backgroundColor: c.surfaceBg,
    shape: const RoundedRectangleBorder(
      borderRadius: BorderRadius.vertical(
        top: Radius.circular(SchoolRadius.sheet),
      ),
    ),
    builder: (_) => DraggableScrollableSheet(
      expand: false,
      initialChildSize: 0.72,
      minChildSize: 0.4,
      maxChildSize: 0.95,
      builder: (context, scroll) => ListView(
        controller: scroll,
        padding: const EdgeInsets.fromLTRB(
          SchoolSpacing.lg,
          10,
          SchoolSpacing.lg,
          40,
        ),
        children: [
          Center(
            child: Container(
              width: 36,
              height: 4,
              margin: const EdgeInsets.only(bottom: 18),
              decoration: BoxDecoration(
                color: c.surfaceChip,
                borderRadius: BorderRadius.circular(SchoolRadius.pill),
              ),
            ),
          ),
          detail,
        ],
      ),
    ),
  );
}

/// Overview tile: tinted icon, label, one big fact, one line of context.
class _Tile extends StatelessWidget {
  const _Tile({
    required this.icon,
    required this.hue,
    required this.label,
    required this.value,
    required this.sub,
    required this.onTap,
    this.badge,
  });
  final IconData icon;
  final Color Function(SchoolColors) hue;
  final String label, value, sub;
  final String? badge;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final c = schoolColorsOf(context);
    final color = hue(c);
    // Soft wash of the tile's own hue: colour without weight.
    final wash = Color.alphaBlend(
      color.withValues(alpha: 0.09),
      c.surfaceSurface,
    );
    return Pressable(
      onTap: onTap,
      semanticsLabel: '$label: $value. $sub. Open details',
      child: Container(
        constraints: const BoxConstraints(minHeight: 118),
        clipBehavior: Clip.antiAlias,
        decoration: BoxDecoration(
          color: wash,
          borderRadius: BorderRadius.circular(22),
          border: Border.all(color: color.withValues(alpha: 0.10)),
        ),
        child: Stack(
          children: [
            Padding(
              padding: const EdgeInsets.fromLTRB(14, 14, 14, 14),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Row(
                    children: [
                      Container(
                        width: 28,
                        height: 28,
                        decoration: BoxDecoration(
                          color: color,
                          borderRadius: BorderRadius.circular(9),
                        ),
                        child: Icon(icon, size: 16, color: c.surfaceSurface),
                      ),
                      const SizedBox(width: 8),
                      Expanded(
                        child: Text(
                          label,
                          maxLines: 1,
                          overflow: TextOverflow.ellipsis,
                          style: SchoolType.caption.copyWith(
                            fontSize: 13.5,
                            fontWeight: FontWeight.w600,
                            color: c.textTextPrimary,
                          ),
                        ),
                      ),
                      if (badge != null) _NowTag(live: badge == 'Now'),
                    ],
                  ),
                  const SizedBox(height: 16),
                  Text(
                    value,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: SchoolType.headline.copyWith(
                      fontSize: 20,
                      fontWeight: FontWeight.w700,
                      letterSpacing: -0.4,
                      color: c.textTextPrimary,
                    ),
                  ),
                  const SizedBox(height: 2),
                  Text(
                    sub,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: SchoolType.caption.copyWith(
                      fontSize: 13,
                      fontWeight: FontWeight.w500,
                      color: c.textTextSecondary,
                    ),
                  ),
                ],
              ),
            ),
          ],
        ),
      ),
    );
  }
}

/// Events as a vertical list, for the detail sheet.
class _EventsList extends StatelessWidget {
  const _EventsList();

  @override
  Widget build(BuildContext context) {
    final c = schoolColorsOf(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        const _SectionTitle('Events'),
        _Group(
          indent: 76,
          children: [
            for (final e in events)
              Padding(
                padding: const EdgeInsets.symmetric(
                  horizontal: 16,
                  vertical: 12,
                ),
                child: Row(
                  children: [
                    Container(
                      width: 46,
                      padding: const EdgeInsets.symmetric(vertical: 6),
                      decoration: BoxDecoration(
                        color: c.brandPrimaryContainer,
                        borderRadius: BorderRadius.circular(12),
                      ),
                      child: Column(
                        children: [
                          Text(
                            e.day,
                            style: SchoolType.headline.copyWith(
                              fontWeight: FontWeight.w700,
                              color: c.brandPrimary,
                              height: 1.1,
                            ),
                          ),
                          Text(
                            e.month.toUpperCase(),
                            style: SchoolType.caption.copyWith(
                              fontSize: 10,
                              fontWeight: FontWeight.w700,
                              color: c.brandPrimary,
                            ),
                          ),
                        ],
                      ),
                    ),
                    const SizedBox(width: 14),
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(
                            e.title,
                            style: SchoolType.body.copyWith(
                              fontWeight: FontWeight.w600,
                              color: c.textTextPrimary,
                            ),
                          ),
                          Text(
                            e.time,
                            style: SchoolType.caption.copyWith(
                              color: c.textTextSecondary,
                            ),
                          ),
                        ],
                      ),
                    ),
                  ],
                ),
              ),
          ],
        ),
      ],
    );
  }
}

// ── Building blocks ────────────────────────────────────────────────

Color _subjectColor(SchoolColors c, Subject s) => switch (s) {
  Subject.maths => c.subjectsMaths,
  Subject.science => c.subjectsScience,
  Subject.english => c.subjectsEnglish,
  Subject.hindi => c.subjectsHindi,
  Subject.social => c.subjectsSocial,
  Subject.cs => c.subjectsCs,
  Subject.art => c.subjectsArt,
  Subject.pe => c.subjectsPe,
};

const _ease = Cubic(0.16, 1, 0.3, 1); // ease-out-expo

/// One-time entrance: fade and a 14px rise, staggered by [index].
class _Reveal extends StatefulWidget {
  const _Reveal({required this.index, required this.child});
  final int index;
  final Widget child;

  @override
  State<_Reveal> createState() => _RevealState();
}

class _RevealState extends State<_Reveal> with SingleTickerProviderStateMixin {
  late final AnimationController _c = AnimationController(
    vsync: this,
    duration: const Duration(milliseconds: 560),
  );

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_c.isAnimating || _c.isCompleted) return;
    if (reduceMotion(context)) {
      _c.value = 1;
      return;
    }
    Future.delayed(Duration(milliseconds: 50 * widget.index), () {
      if (mounted) _c.forward();
    });
  }

  @override
  void dispose() {
    _c.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final t = CurvedAnimation(parent: _c, curve: _ease);
    return FadeTransition(
      opacity: t,
      child: AnimatedBuilder(
        animation: t,
        builder: (_, child) => Transform.translate(
          offset: Offset(0, 14 * (1 - t.value)),
          child: child,
        ),
        child: widget.child,
      ),
    );
  }
}

/// Child switch: the column fades in and settles from 8px.
class _SwapIn extends StatelessWidget {
  const _SwapIn({super.key, required this.child});
  final Widget child;

  @override
  Widget build(BuildContext context) => TweenAnimationBuilder<double>(
    tween: Tween(begin: 0, end: 1),
    duration: motionDur(context, const Duration(milliseconds: 380)),
    curve: _ease,
    builder: (_, t, c) => Opacity(
      opacity: t,
      child: Transform.translate(offset: Offset(0, 8 * (1 - t)), child: c),
    ),
    child: child,
  );
}

/// Section heading with an optional trailing link.
class _SectionTitle extends StatelessWidget {
  const _SectionTitle(this.title, {this.action, this.onAction});
  final String title;
  final String? action;
  final VoidCallback? onAction;

  @override
  Widget build(BuildContext context) {
    final c = schoolColorsOf(context);
    return Padding(
      padding: const EdgeInsets.only(left: 4, bottom: SchoolSpacing.sm),
      child: Row(
        children: [
          Expanded(
            child: Text(
              title,
              style: SchoolType.headline.copyWith(
                fontSize: 18,
                fontWeight: FontWeight.w600,
                color: c.textTextPrimary,
                letterSpacing: -0.2,
              ),
            ),
          ),
          if (action != null)
            Pressable(
              onTap: onAction,
              semanticsLabel: '$action $title',
              child: Padding(
                padding: const EdgeInsets.symmetric(vertical: 6, horizontal: 4),
                child: Row(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Text(
                      action!,
                      style: SchoolType.caption.copyWith(
                        color: c.brandPrimary,
                        fontWeight: FontWeight.w600,
                      ),
                    ),
                    Icon(
                      Icons.chevron_right_rounded,
                      size: 18,
                      color: c.brandPrimary,
                    ),
                  ],
                ),
              ),
            ),
        ],
      ),
    );
  }
}

/// White inset group with hairline dividers between rows.
class _Group extends StatelessWidget {
  const _Group({required this.children, this.indent = 16});
  final List<Widget> children;
  final double indent;

  @override
  Widget build(BuildContext context) {
    final c = schoolColorsOf(context);
    return DecoratedBox(
      decoration: BoxDecoration(
        color: c.surfaceSurface,
        borderRadius: BorderRadius.circular(20),
        boxShadow: [
          BoxShadow(
            color: c.brandPrimary.withValues(alpha: 0.05),
            offset: const Offset(0, 6),
            blurRadius: 18,
          ),
        ],
      ),
      child: Column(
        children: [
          for (var i = 0; i < children.length; i++) ...[
            if (i > 0)
              Divider(
                height: 1,
                thickness: 0.6,
                indent: indent,
                color: c.surfaceDivider,
              ),
            children[i],
          ],
        ],
      ),
    );
  }
}

Widget _dot(Color color, {double size = 8}) => Container(
  width: size,
  height: size,
  decoration: BoxDecoration(color: color, shape: BoxShape.circle),
);

// ── Header and summary ─────────────────────────────────────────────

class _Header extends StatelessWidget {
  const _Header({
    required this.students,
    required this.index,
    required this.onSelect,
  });
  final List<StudentRecord> students;
  final int index;
  final ValueChanged<int> onSelect;

  @override
  Widget build(BuildContext context) {
    final c = schoolColorsOf(context);
    final hour = DateTime.now().hour;
    final greeting = hour < 12
        ? 'Good morning'
        : hour < 17
        ? 'Good afternoon'
        : 'Good evening';
    return Padding(
      padding: const EdgeInsets.only(bottom: 14),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            greeting,
            style: SchoolType.display.copyWith(
              fontSize: 26,
              fontWeight: FontWeight.w700,
              letterSpacing: -0.6,
              color: c.textTextPrimary,
            ),
          ),
          if (students.length > 1) ...[
            const SizedBox(height: SchoolSpacing.md),
            _ChildSwitch(students: students, index: index, onSelect: onSelect),
          ],
        ],
      ),
    );
  }
}

/// Segmented child switcher with a sliding white thumb.
class _ChildSwitch extends StatelessWidget {
  const _ChildSwitch({
    required this.students,
    required this.index,
    required this.onSelect,
  });
  final List<StudentRecord> students;
  final int index;
  final ValueChanged<int> onSelect;

  @override
  Widget build(BuildContext context) {
    final c = schoolColorsOf(context);
    final n = students.length;
    return Container(
      height: 44,
      padding: const EdgeInsets.all(4),
      decoration: BoxDecoration(
        color: c.surfaceSurface.withValues(alpha: 0.6),
        borderRadius: BorderRadius.circular(SchoolRadius.pill),
      ),
      child: Stack(
        children: [
          AnimatedAlign(
            alignment: Alignment(n == 1 ? 0 : -1 + 2 * index / (n - 1), 0),
            duration: motionDur(context, const Duration(milliseconds: 360)),
            curve: _ease,
            child: FractionallySizedBox(
              widthFactor: 1 / n,
              heightFactor: 1,
              child: DecoratedBox(
                decoration: BoxDecoration(
                  color: c.surfaceSurface,
                  borderRadius: BorderRadius.circular(SchoolRadius.pill),
                  boxShadow: [
                    BoxShadow(
                      color: c.textTextPrimary.withValues(alpha: 0.08),
                      offset: const Offset(0, 2),
                      blurRadius: 8,
                    ),
                  ],
                ),
              ),
            ),
          ),
          Row(
            children: [
              for (var i = 0; i < n; i++)
                Expanded(
                  child: Semantics(
                    selected: i == index,
                    button: true,
                    label: 'Show ${students[i].displayName}',
                    child: GestureDetector(
                      behavior: HitTestBehavior.opaque,
                      onTap: () => onSelect(i),
                      child: Row(
                        mainAxisAlignment: MainAxisAlignment.center,
                        children: [
                          SchoolIllustrations.avatarImage(
                            students[i].id,
                            size: 26,
                          ),
                          const SizedBox(width: 8),
                          AnimatedDefaultTextStyle(
                            duration: motionDur(
                              context,
                              const Duration(milliseconds: 200),
                            ),
                            style: SchoolType.body.copyWith(
                              fontWeight: i == index
                                  ? FontWeight.w600
                                  : FontWeight.w500,
                              color: i == index
                                  ? c.textTextPrimary
                                  : c.textTextSecondary,
                            ),
                            child: Text(
                              students[i].displayName.split(' ').first,
                            ),
                          ),
                        ],
                      ),
                    ),
                  ),
                ),
            ],
          ),
        ],
      ),
    );
  }
}

class _Summary extends StatelessWidget {
  const _Summary({required this.name, required this.data});
  final String name;
  final ChildMock data;

  @override
  Widget build(BuildContext context) {
    final c = schoolColorsOf(context);
    final good = data.attendance >= 90;
    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: 4),
      child: Row(
        children: [
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  name,
                  style: SchoolType.headline.copyWith(
                    fontWeight: FontWeight.w600,
                    color: c.textTextPrimary,
                  ),
                ),
                Text(
                  data.className,
                  style: SchoolType.caption.copyWith(
                    color: c.textTextSecondary,
                  ),
                ),
              ],
            ),
          ),
          _Stat(
            icon: Icons.check_circle_rounded,
            color: good ? c.statusSuccess : c.statusWarning,
            text: '${data.attendance.toStringAsFixed(0)}% present',
          ),
        ],
      ),
    );
  }
}

class _Stat extends StatelessWidget {
  const _Stat({required this.icon, required this.color, required this.text});
  final IconData icon;
  final Color color;
  final String text;

  @override
  Widget build(BuildContext context) {
    final c = schoolColorsOf(context);
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        Icon(icon, size: 17, color: color),
        const SizedBox(width: 6),
        Text(
          text,
          style: SchoolType.caption.copyWith(
            fontSize: 14,
            fontWeight: FontWeight.w500,
            color: c.textTextPrimary,
          ),
        ),
      ],
    );
  }
}

// ── Today ──────────────────────────────────────────────────────────

int _minutes(String hhmm) {
  final p = hhmm.split(':');
  return int.parse(p[0]) * 60 + int.parse(p[1]);
}

/// The running period, else the next one; after school the list is
/// tomorrow's and its first period leads.
({int index, bool live, bool afterSchool}) _focusOf(List<Period> periods) {
  final now = TimeOfDay.now();
  final mins = now.hour * 60 + now.minute;
  final afterSchool = mins >= _minutes(periods.last.end);
  var i = afterSchool ? 0 : periods.indexWhere((p) => mins < _minutes(p.end));
  if (i < 0) i = 0;
  final live = !afterSchool && mins >= _minutes(periods[i].start);
  return (index: i, live: live, afterSchool: afterSchool);
}

class _TodaySection extends StatelessWidget {
  const _TodaySection({required this.periods, required this.onAll});
  final List<Period> periods;
  final VoidCallback onAll;

  @override
  Widget build(BuildContext context) {
    final c = schoolColorsOf(context);
    final f = _focusOf(periods);
    final focus = f.index, live = f.live, afterSchool = f.afterSchool;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        _SectionTitle(
          afterSchool ? 'Tomorrow' : 'Today',
          action: 'Week',
          onAction: onAll,
        ),
        _Group(
          indent: 76,
          children: [
            for (var i = 0; i < periods.length; i++)
              _PeriodRow(
                period: periods[i],
                focused: i == focus,
                live: live && i == focus,
                past: !afterSchool && i < focus,
                color: _subjectColor(c, periods[i].subject),
              ),
          ],
        ),
      ],
    );
  }
}

class _PeriodRow extends StatelessWidget {
  const _PeriodRow({
    required this.period,
    required this.focused,
    required this.live,
    required this.past,
    required this.color,
  });
  final Period period;
  final bool focused, live, past;
  final Color color;

  @override
  Widget build(BuildContext context) {
    final c = schoolColorsOf(context);
    final fade = past ? 0.45 : 1.0;
    return Opacity(
      opacity: fade,
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 12),
        child: Row(
          children: [
            SizedBox(
              width: 48,
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    period.start,
                    style: SchoolType.caption.copyWith(
                      fontWeight: FontWeight.w600,
                      color: c.textTextPrimary,
                    ),
                  ),
                  Text(
                    period.end,
                    style: SchoolType.caption.copyWith(
                      fontSize: 11,
                      color: c.textTextMuted,
                    ),
                  ),
                ],
              ),
            ),
            const SizedBox(width: 12),
            Container(
              width: 3,
              height: 34,
              decoration: BoxDecoration(
                color: color,
                borderRadius: BorderRadius.circular(2),
              ),
            ),
            const SizedBox(width: 12),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    period.name,
                    style: SchoolType.body.copyWith(
                      fontWeight: focused ? FontWeight.w600 : FontWeight.w500,
                      color: c.textTextPrimary,
                    ),
                  ),
                  Text(
                    '${period.teacher} · ${period.room}',
                    style: SchoolType.caption.copyWith(
                      color: c.textTextSecondary,
                    ),
                  ),
                ],
              ),
            ),
            if (focused) _NowTag(live: live),
          ],
        ),
      ),
    );
  }
}

/// "Now" with a breathing dot, or a quiet "Next".
class _NowTag extends StatefulWidget {
  const _NowTag({required this.live});
  final bool live;

  @override
  State<_NowTag> createState() => _NowTagState();
}

class _NowTagState extends State<_NowTag> with SingleTickerProviderStateMixin {
  late final AnimationController _c = AnimationController(
    vsync: this,
    duration: const Duration(milliseconds: 1400),
  );

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (widget.live && !reduceMotion(context) && !_c.isAnimating) {
      _c.repeat(reverse: true);
    }
  }

  @override
  void dispose() {
    _c.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final c = schoolColorsOf(context);
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 4),
      decoration: BoxDecoration(
        color: c.brandPrimaryContainer,
        borderRadius: BorderRadius.circular(SchoolRadius.pill),
      ),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          if (widget.live) ...[
            FadeTransition(
              opacity: Tween(begin: 0.35, end: 1.0).animate(_c),
              child: _dot(c.brandPrimary, size: 6),
            ),
            const SizedBox(width: 6),
          ],
          Text(
            widget.live ? 'Now' : 'Next',
            style: SchoolType.caption.copyWith(
              fontSize: 12,
              fontWeight: FontWeight.w600,
              color: c.brandPrimary,
            ),
          ),
        ],
      ),
    );
  }
}

// ── Fees ───────────────────────────────────────────────────────────

class _FeeBand extends StatelessWidget {
  const _FeeBand({required this.fee, required this.onPay});
  final FeeDue fee;
  final VoidCallback onPay;

  @override
  Widget build(BuildContext context) {
    final c = schoolColorsOf(context);
    final hue = c.brandPrimary;
    return Pressable(
      onTap: onPay,
      semanticsLabel:
          'Pay ${formatIndianRupees(fee.amountMinor)}, ${fee.label}, due ${fee.due}',
      child: Container(
        padding: const EdgeInsets.fromLTRB(12, 10, 10, 10),
        decoration: BoxDecoration(
          gradient: LinearGradient(
            colors: [
              Color.alphaBlend(hue.withValues(alpha: 0.16), c.surfaceSurface),
              Color.alphaBlend(
                c.subjectsHindi.withValues(alpha: 0.12),
                c.surfaceSurface,
              ),
            ],
          ),
          borderRadius: BorderRadius.circular(22),
          border: Border.all(color: hue.withValues(alpha: 0.10)),
        ),
        child: Row(
          children: [
            Container(
              width: 40,
              height: 40,
              decoration: BoxDecoration(
                color: c.surfaceSurface,
                borderRadius: BorderRadius.circular(13),
              ),
              child: Icon(
                Icons.account_balance_wallet_rounded,
                size: 20,
                color: hue,
              ),
            ),
            const SizedBox(width: 12),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    formatIndianRupees(fee.amountMinor),
                    style: SchoolType.title.copyWith(
                      color: c.textTextPrimary,
                      fontWeight: FontWeight.w700,
                      fontSize: 18,
                      letterSpacing: -0.3,
                    ),
                  ),
                  Text(
                    '${fee.label} · due ${fee.due}',
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: SchoolType.caption.copyWith(
                      color: c.textTextSecondary,
                    ),
                  ),
                ],
              ),
            ),
            Container(
              padding: const EdgeInsets.symmetric(horizontal: 20, vertical: 10),
              decoration: BoxDecoration(
                color: hue,
                borderRadius: BorderRadius.circular(SchoolRadius.pill),
              ),
              child: Text(
                'Pay',
                style: SchoolType.body.copyWith(
                  fontWeight: FontWeight.w700,
                  color: c.brandOnPrimary,
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}

// ── Homework ───────────────────────────────────────────────────────

class _HomeworkSection extends StatefulWidget {
  const _HomeworkSection({required this.items});
  final List<Homework> items;

  @override
  State<_HomeworkSection> createState() => _HomeworkSectionState();
}

class _HomeworkSectionState extends State<_HomeworkSection> {
  // ponytail: ticks are local only; no homework write endpoint yet.
  late final Set<int> _done = {
    for (var i = 0; i < widget.items.length; i++)
      if (widget.items[i].done) i,
  };

  @override
  Widget build(BuildContext context) {
    final c = schoolColorsOf(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        const _SectionTitle('Homework'),
        _Group(
          indent: 52,
          children: [
            for (var i = 0; i < widget.items.length; i++)
              _HomeworkRow(
                item: widget.items[i],
                done: _done.contains(i),
                color: _subjectColor(c, widget.items[i].subject),
                onToggle: () => setState(
                  () => _done.contains(i) ? _done.remove(i) : _done.add(i),
                ),
              ),
          ],
        ),
      ],
    );
  }
}

class _HomeworkRow extends StatelessWidget {
  const _HomeworkRow({
    required this.item,
    required this.done,
    required this.color,
    required this.onToggle,
  });
  final Homework item;
  final bool done;
  final Color color;
  final VoidCallback onToggle;

  @override
  Widget build(BuildContext context) {
    final c = schoolColorsOf(context);
    final d = motionDur(context, const Duration(milliseconds: 260));
    final due = done
        ? 'Done'
        : 'Due ${item.due.toLowerCase() == 'tomorrow' ? 'tomorrow' : item.due}';
    return Pressable(
      onTap: onToggle,
      semanticsLabel:
          '${item.name}: ${item.title}. ${done ? 'Done' : 'Not done'}',
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 12),
        child: Row(
          children: [
            AnimatedContainer(
              duration: d,
              curve: _ease,
              width: 22,
              height: 22,
              decoration: BoxDecoration(
                shape: BoxShape.circle,
                color: done ? c.statusSuccess : Colors.transparent,
                border: Border.all(
                  color: done ? c.statusSuccess : c.surfaceChip,
                  width: 2,
                ),
              ),
              child: AnimatedScale(
                scale: done ? 1 : 0,
                duration: d,
                curve: Curves.easeOutBack,
                child: Icon(
                  Icons.check_rounded,
                  size: 14,
                  color: c.brandOnPrimary,
                ),
              ),
            ),
            const SizedBox(width: 14),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  AnimatedDefaultTextStyle(
                    duration: d,
                    style: SchoolType.body.copyWith(
                      fontWeight: FontWeight.w500,
                      color: done ? c.textTextMuted : c.textTextPrimary,
                      decoration: done
                          ? TextDecoration.lineThrough
                          : TextDecoration.none,
                      decorationColor: c.textTextMuted,
                    ),
                    child: Text(item.title),
                  ),
                  const SizedBox(height: 2),
                  Row(
                    children: [
                      _dot(color, size: 6),
                      const SizedBox(width: 6),
                      Text(
                        '${item.name} · $due',
                        style: SchoolType.caption.copyWith(
                          color: c.textTextSecondary,
                        ),
                      ),
                    ],
                  ),
                ],
              ),
            ),
          ],
        ),
      ),
    );
  }
}

// ── Grades ─────────────────────────────────────────────────────────

class _GradesSection extends StatelessWidget {
  const _GradesSection({required this.grades, required this.onAll});
  final List<Grade> grades;
  final VoidCallback onAll;

  @override
  Widget build(BuildContext context) {
    final c = schoolColorsOf(context);
    Widget cell(Grade g) {
      final trend = switch (g.trend) {
        1 => (Icons.arrow_upward_rounded, c.statusSuccess),
        -1 => (Icons.arrow_downward_rounded, c.statusDanger),
        _ => (Icons.remove_rounded, c.textTextMuted),
      };
      return Expanded(
        child: Padding(
          padding: const EdgeInsets.symmetric(vertical: 14, horizontal: 16),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Row(
                children: [
                  Text(
                    g.grade,
                    style: SchoolType.title.copyWith(
                      fontWeight: FontWeight.w700,
                      color: _subjectColor(c, g.subject),
                      letterSpacing: -0.4,
                    ),
                  ),
                  const SizedBox(width: 4),
                  Icon(trend.$1, size: 14, color: trend.$2),
                ],
              ),
              Text(
                g.name,
                style: SchoolType.caption.copyWith(color: c.textTextSecondary),
              ),
            ],
          ),
        ),
      );
    }

    final rows = <Widget>[
      for (var i = 0; i < grades.length; i += 3)
        Row(children: [for (final g in grades.skip(i).take(3)) cell(g)]),
    ];
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        _SectionTitle('Grades', action: 'Report card', onAction: onAll),
        _Group(indent: 16, children: rows),
      ],
    );
  }
}

// ── Test results ───────────────────────────────────────────────────

class _TestsSection extends StatelessWidget {
  const _TestsSection({required this.tests, required this.onAll});
  final List<TestResult> tests;
  final VoidCallback onAll;

  @override
  Widget build(BuildContext context) {
    final c = schoolColorsOf(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        _SectionTitle('Test results', action: 'All', onAction: onAll),
        _Group(
          children: [
            for (final t in tests)
              Padding(
                padding: const EdgeInsets.fromLTRB(16, 14, 16, 14),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Row(
                      crossAxisAlignment: CrossAxisAlignment.end,
                      children: [
                        Expanded(
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              Text(
                                t.title,
                                style: SchoolType.body.copyWith(
                                  fontWeight: FontWeight.w500,
                                  color: c.textTextPrimary,
                                ),
                              ),
                              Text(
                                '${t.date} · class avg ${_fmt(t.classAvg)}',
                                style: SchoolType.caption.copyWith(
                                  color: c.textTextSecondary,
                                ),
                              ),
                            ],
                          ),
                        ),
                        Text.rich(
                          TextSpan(
                            children: [
                              TextSpan(
                                text: _fmt(t.score),
                                style: SchoolType.headline.copyWith(
                                  fontWeight: FontWeight.w700,
                                  color: c.textTextPrimary,
                                ),
                              ),
                              TextSpan(
                                text: '/${_fmt(t.outOf)}',
                                style: SchoolType.caption.copyWith(
                                  color: c.textTextMuted,
                                ),
                              ),
                            ],
                          ),
                        ),
                      ],
                    ),
                    const SizedBox(height: 10),
                    _ScoreBar(
                      value: t.score / t.outOf,
                      avg: t.classAvg / t.outOf,
                      color: _subjectColor(c, t.subject),
                    ),
                  ],
                ),
              ),
          ],
        ),
      ],
    );
  }

  static String _fmt(double v) =>
      v == v.roundToDouble() ? v.toStringAsFixed(0) : v.toStringAsFixed(1);
}

/// Score fill that grows in once, with a tick at the class average.
class _ScoreBar extends StatelessWidget {
  const _ScoreBar({
    required this.value,
    required this.avg,
    required this.color,
  });
  final double value, avg;
  final Color color;

  @override
  Widget build(BuildContext context) {
    final c = schoolColorsOf(context);
    return SizedBox(
      height: 10,
      child: LayoutBuilder(
        builder: (context, box) => Stack(
          clipBehavior: Clip.none,
          alignment: Alignment.centerLeft,
          children: [
            Container(
              height: 6,
              decoration: BoxDecoration(
                color: c.surfaceDivider,
                borderRadius: BorderRadius.circular(3),
              ),
            ),
            TweenAnimationBuilder<double>(
              tween: Tween(begin: 0, end: value),
              duration: motionDur(context, const Duration(milliseconds: 900)),
              curve: _ease,
              builder: (_, v, _) => Container(
                width: box.maxWidth * v,
                height: 6,
                decoration: BoxDecoration(
                  color: color,
                  borderRadius: BorderRadius.circular(3),
                ),
              ),
            ),
            Positioned(
              left: box.maxWidth * avg - 1,
              child: Container(
                width: 2,
                height: 10,
                decoration: BoxDecoration(
                  color: c.textTextPrimary.withValues(alpha: 0.55),
                  borderRadius: BorderRadius.circular(1),
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}

// ── Circulars ──────────────────────────────────────────────────────

class _CircularsSection extends StatelessWidget {
  const _CircularsSection();

  @override
  Widget build(BuildContext context) {
    final c = schoolColorsOf(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        _SectionTitle(
          'Circulars',
          action: 'All',
          onAction: () {
            final router = GoRouter.of(context);
            Navigator.of(context).pop();
            unawaited(router.push('/messages'));
          },
        ),
        _Group(
          indent: 36,
          children: [
            for (final n in circulars)
              Padding(
                padding: const EdgeInsets.symmetric(
                  horizontal: 16,
                  vertical: 13,
                ),
                child: Row(
                  children: [
                    SizedBox(
                      width: 20,
                      child: n.unread ? _dot(c.brandPrimary) : null,
                    ),
                    Expanded(
                      child: Text(
                        n.title,
                        maxLines: 2,
                        overflow: TextOverflow.ellipsis,
                        style: SchoolType.body.copyWith(
                          fontWeight: n.unread
                              ? FontWeight.w600
                              : FontWeight.w400,
                          color: c.textTextPrimary,
                        ),
                      ),
                    ),
                    const SizedBox(width: 10),
                    if (n.attachment)
                      Padding(
                        padding: const EdgeInsets.only(right: 6),
                        child: Icon(
                          Icons.attach_file_rounded,
                          size: 15,
                          color: c.textTextMuted,
                        ),
                      ),
                    Text(
                      n.date,
                      style: SchoolType.caption.copyWith(
                        color: c.textTextMuted,
                      ),
                    ),
                  ],
                ),
              ),
          ],
        ),
      ],
    );
  }
}
