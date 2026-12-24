import 'dart:async';

import 'package:flutter/cupertino.dart' show CupertinoIcons;
import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../../core/errors/api_error.dart';
import '../../core/models/finance_models.dart';
import '../../core/models/models.dart';
import '../../core/network/api_client.dart';
import '../../core/ui/glass.dart';
import '../../core/ui/sky.dart';
import '../../core/ui/large_title.dart';
import '../../core/ui/motion.dart';
import '../../core/ui/pickers.dart';
import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import '../academics/academic_repository.dart';
import '../academics/class_timetable.dart';
import '../finance/fee_notice.dart';
import '../finance/fee_reminder.dart';
import '../finance/finance_repository.dart';
import 'home_mock.dart';
import 'screen_states.dart';

/// Family Home: one calm column per child.
///
/// Children, their class, timetable and unpaid fees come from the API; the cards
/// below read from [home_mock.dart] until the homework, grades, tests,
/// circulars and events endpoints exist. Sections are inset groups
/// Today sits on a white sheet over the sky; each row opens its
/// detail in a sheet. Rows enter once with a short stagger.
class DashboardPage extends StatefulWidget {
  const DashboardPage({
    super.key,
    required this.apiClient,
    required this.currentUserId,
    this.initialChildId,
    this.onSelectChild,
    this.remindLateFees = false,
  });

  /// Cover the app with a reminder on opening while any child's fees are
  /// late. For parents: a student cannot settle them.
  final bool remindLateFees;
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

  late final FinanceRepository _finance = FinanceRepository(
    apiClient: widget.apiClient,
  );

  // Fees paid at the desk while the app was away must not still read unpaid.
  late final AppLifecycleListener _lifecycle;

  List<StudentRecord> _students = const [];
  String? _selectedId;
  ApiError? _error;
  bool _loading = true;

  // ponytail: ticks live on the phone only; no homework write endpoint yet.
  final _homeworkDone = <String, Set<int>>{};

  @override
  void initState() {
    super.initState();
    _lifecycle = AppLifecycleListener(onResume: _checkFees);
    _load();
  }

  @override
  void dispose() {
    _lifecycle.dispose();
    super.dispose();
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
        _timetables.clear();
        _timetableFailed.clear();
        _loading = false;
      });
      unawaited(_checkFees());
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

  @override
  void didUpdateWidget(DashboardPage old) {
    super.didUpdateWidget(old);
    // The child was changed on another page.
    if (old.initialChildId != widget.initialChildId) _selectedId = null;
  }

  // Kept per child, so going back and forth does not load again.
  final Map<String, ClassTimetable> _timetables = {};
  final Set<String> _timetableFailed = {};
  final Set<String> _timetableLoading = {};

  Future<void> _loadTimetable(String id) async {
    if (_timetables.containsKey(id) || _timetableFailed.contains(id)) return;
    if (!_timetableLoading.add(id)) return;
    ClassTimetable? loaded;
    try {
      loaded = await _academics.fetchStudentTimetable(id);
    } catch (_) {
      // The card offers another try; the rest of Home stays.
    }
    _timetableLoading.remove(id);
    if (!mounted) return;
    setState(() {
      loaded == null ? _timetableFailed.add(id) : _timetables[id] = loaded;
    });
  }

  final Map<String, OutstandingBalance> _fees = {};
  DateTime? _remindedAt;

  /// Reads every child's fees, then reminds. Only fees read just now count:
  /// an old answer could name money already paid.
  Future<void> _checkFees() async {
    final late = <LateFees>[];
    await Future.wait([
      for (final s in _students)
        () async {
          final balance = await _loadFees(s.id);
          if (balance != null && balance.overdue.minorUnits > 0) {
            late.add((childId: s.id, name: s.displayName, balance: balance));
          }
        }(),
    ]);
    if (!mounted || late.isEmpty || !widget.remindLateFees) return;
    // A glance at another app is not opening this one again.
    final last = _remindedAt;
    if (last != null &&
        DateTime.now().difference(last) < const Duration(hours: 1)) {
      return;
    }
    if (!_onScreen) return;
    _remindedAt = DateTime.now();
    // In the order the children are listed, whichever answered first.
    final order = [for (final s in _students) s.id];
    late.sort(
      (a, b) => order.indexOf(a.childId).compareTo(order.indexOf(b.childId)),
    );
    final child = await showFeeReminder(context, late);
    if (child == null || !mounted) return;
    widget.onSelectChild?.call(child);
    context.go('/fees?child=${Uri.encodeQueryComponent(child)}');
  }

  /// Home is what the parent is looking at: not another tab, a page over it
  /// or an open sheet, where a reminder would cut into what they are doing.
  bool get _onScreen {
    final shell = Navigator.of(context).context;
    return TickerMode.valuesOf(context).enabled &&
        (ModalRoute.of(context)?.isCurrent ?? true) &&
        (ModalRoute.of(shell)?.isCurrent ?? true);
  }

  Future<OutstandingBalance?> _loadFees(String id) async {
    try {
      final invoices = await _finance.fetchInvoices(studentId: id);
      final balance = OutstandingBalance.fromInvoices(
        studentId: id,
        invoices: [
          for (final i in invoices)
            if (i.studentId == id) i,
        ],
      );
      if (mounted) setState(() => _fees[id] = balance);
      return balance;
    } catch (_) {
      // Unknown is not unpaid: say nothing. The Fees tab shows the error.
      return null;
    }
  }

  int get _index {
    final id = _selectedId ?? widget.initialChildId;
    final i = _students.indexWhere((s) => s.id == id);
    return i < 0 ? 0 : i;
  }

  /// For full pages. A tab is opened with `go`: pushed, it would draw on
  /// Home's blue sky.
  void _push(String location) => unawaited(context.push(location));

  /// From a detail sheet: close the sheet, then open the full page.
  void _pushFromSheet(String location) {
    Navigator.of(context, rootNavigator: true).pop();
    _push(location);
  }

  @override
  Widget build(BuildContext context) {
    if (_loading) return SkyHomeNotice(child: ScreenStates.loading());
    if (_error != null) {
      return SkyHomeNotice(child: ScreenStates.error(_error!, onRetry: _load));
    }
    if (_students.isEmpty) {
      return SkyHomeNotice(
        child: ScreenStates.empty(
          title: 'Nothing to show yet',
          body: 'Link your child from the + menu to see their day here.',
        ),
      );
    }
    final c = schoolColorsOf(context);
    final index = _index;
    final child = _students[index];
    final data = mockForChild(index);
    _loadTimetable(child.id);
    final fees = _fees[child.id];
    final timetable = _timetables[child.id];
    final many = _students.length > 1;
    final now = DateTime.now();
    final next = timetable?.upNext(now);

    final homeworkDone = _homeworkDone.putIfAbsent(
      child.id,
      () => {
        for (final (i, h) in data.homework.indexed)
          if (h.done) i,
      },
    );
    final homework = data.homework.length;
    final due = homework - homeworkDone.length;
    final nextHomework = data.homework.indexed
        .where((h) => !homeworkDone.contains(h.$1))
        .firstOrNull
        ?.$2;
    final unread = circulars.where((n) => n.unread).length;
    final improving = data.grades.where((g) => g.trend > 0).length;
    final grade = _overallGrade(data.grades);
    final latest = data.tests.first;
    final score = _TestsSection._fmt(latest.score);
    final outOf = _TestsSection._fmt(latest.outOf);
    final attendance = data.attendance.round();

    void open(Widget detail) => _openDetail(context, detail);

    // Another child: every card arrives and counts again.
    Widget arrive(int i, Widget card) =>
        SkyStagger(key: ValueKey('${child.id}-$i'), index: i, child: card);

    final owed = fees != null && fees.totalOutstanding.minorUnits > 0;
    final late = owed && fees.overdue.minorUnits > 0;
    final Widget feeNotice = owed
        ? FeeNotice(balance: fees, onTap: () => context.go('/fees'))
        : const SizedBox.shrink();
    final nextClass = _NextClass(
      next: next,
      message: _timetableFailed.contains(child.id)
          ? ('Timetable not loaded', 'Tap to try again.')
          : timetable == null
          ? ('Loading the timetable', 'One moment.')
          : (
              'No timetable yet',
              'The school has not added classes for ${child.firstName}.',
            ),
      onTap: next != null
          ? () => open(
              _TodaySection(
                next: next,
                onAll: () => _pushFromSheet('/learning/timetable'),
              ),
            )
          : _timetableFailed.contains(child.id)
          ? () => setState(() => _timetableFailed.remove(child.id))
          : null,
    );

    return SkyHomeScroll(
      onRefresh: _load,
      header: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (!ShellTitleScope.of(context))
            Padding(
              padding: const EdgeInsets.all(SchoolSpacing.lg),
              child: ShellTitle(greetingFor(now), color: c.skyOn),
            ),
          if (many)
            Padding(
              padding: const EdgeInsets.fromLTRB(16, 4, 16, 8),
              child: ChildSwitch(
                onSky: true,
                children: [
                  for (final s in _students) (id: s.id, name: s.displayName),
                ],
                selectedId: child.id,
                onSelect: (id) {
                  setState(() => _selectedId = id);
                  widget.onSelectChild?.call(id);
                },
              ),
            ),
          SkyDateLine(
            [
              '${now.day} ${_months[now.month - 1]}',
              if (!many) child.displayName,
              if (timetable != null && timetable.className.isNotEmpty)
                timetable.className,
              if (child.rollNumber != null) 'Roll ${child.rollNumber}',
            ].join(' · '),
          ),
        ],
      ),
      // Late fees come before everything else.
      hero: arrive(0, late ? feeNotice : nextClass),
      children: [
        if (owed) ...[
          const SizedBox(height: SchoolSpacing.sm),
          arrive(1, late ? nextClass : feeNotice),
        ],
        const SizedBox(height: SchoolSpacing.sm),
        arrive(
          2,
          CardPair(
            StatCard(
              icon: CupertinoIcons.checkmark_circle,
              label: 'Attendance',
              value: CountUp(data.attendance, suffix: '%'),
              caption: 'Present this term',
              bar: MeterBar(
                value: data.attendance / 100,
                color: c.statusSuccess,
              ),
              semanticsLabel:
                  'Attendance: $attendance percent present. Open details',
              onTap: () => _push('/learning/attendance'),
            ),
            StatCard(
              icon: CupertinoIcons.square_pencil,
              label: 'Homework',
              value: Text(due == 0 ? 'Done' : '$due due'),
              caption: nextHomework == null
                  ? 'Nothing pending'
                  : 'Next: ${nextHomework.name}',
              bar: StepBar(
                total: homework,
                value: homeworkDone.length.toDouble(),
              ),
              semanticsLabel:
                  'Homework: ${due == 0 ? 'All done' : '$due due'}. '
                  '${nextHomework?.title ?? 'Nothing pending'}. Open details',
              onTap: () => open(
                _HomeworkSection(
                  items: data.homework,
                  done: homeworkDone,
                  onChanged: () => setState(() {}),
                ),
              ),
            ),
          ),
        ),
        const SizedBox(height: SchoolSpacing.sm),
        arrive(
          3,
          CardPair(
            StatCard(
              icon: CupertinoIcons.star,
              label: 'Grades',
              value: Text(grade),
              caption: '$improving of ${data.grades.length} improving',
              bar: StepBar(
                total: data.grades.length,
                value: improving.toDouble(),
                color: c.statusSuccess,
              ),
              semanticsLabel:
                  'Grades: $grade. $improving subjects improving. Open details',
              onTap: () => open(
                _GradesSection(
                  grades: data.grades,
                  onAll: () => _pushFromSheet('/learning/results'),
                ),
              ),
            ),
            StatCard(
              icon: CupertinoIcons.chart_bar,
              label: 'Test results',
              value: Text('$score/$outOf'),
              caption: 'Class average ${_TestsSection._fmt(latest.classAvg)}',
              bar: MeterBar(
                value: latest.score / latest.outOf,
                marker: latest.classAvg / latest.outOf,
              ),
              semanticsLabel:
                  'Test results: $score out of $outOf in ${latest.title}. '
                  'Open details',
              onTap: () => open(
                _TestsSection(
                  tests: data.tests,
                  onAll: () => _pushFromSheet('/learning/results'),
                ),
              ),
            ),
          ),
        ),
        const SizedBox(height: SchoolSpacing.xl),
        const _SectionTitle('From school'),
        arrive(
          4,
          _SchoolCard(
            leading: IconBadge(
              icon: CupertinoIcons.doc_text,
              color: c.brandPrimary,
              size: 44,
            ),
            title: 'Circulars',
            caption: circulars.first.title,
            trailing: unread == 0 ? null : SoftPill('$unread new'),
            semanticsLabel:
                'Circulars: ${unread == 0 ? 'All read' : '$unread new'}. '
                '${circulars.first.title}. Open details',
            onTap: () => open(const _CircularsSection()),
          ),
        ),
        const SizedBox(height: SchoolSpacing.sm),
        arrive(
          5,
          _SchoolCard(
            leading: IconBadge(
              icon: CupertinoIcons.calendar,
              color: c.brandPrimary,
              size: 44,
            ),
            title: 'Events',
            caption: events.first.title,
            trailing: SoftPill('${events.first.day} ${events.first.month}'),
            semanticsLabel:
                'Events: ${events.first.day} ${events.first.month}. '
                '${events.first.title}. Open details',
            onTap: () => open(const _EventsList()),
          ),
        ),
      ],
    );
  }
}

/// The running or next class, over the school day as one bar per period.
/// Without one, [message] says why.
class _NextClass extends StatelessWidget {
  const _NextClass({
    required this.next,
    required this.message,
    required this.onTap,
  });

  final UpNext? next;
  final (String, String) message;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final c = schoolColorsOf(context);
    final quiet = SchoolType.caption.copyWith(color: c.textTextSecondary);
    final title = SchoolType.title.copyWith(
      fontWeight: FontWeight.w600,
      color: c.textTextPrimary,
    );
    final line = SchoolType.body.copyWith(color: c.textTextSecondary);
    final next = this.next;
    if (next == null) {
      return Semantics(
        container: true,
        excludeSemantics: true,
        button: onTap != null,
        onTap: onTap,
        label: 'Timetable: ${message.$1}. ${message.$2}',
        child: HomeCard(
          lifted: true,
          onTap: onTap,
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Text(message.$1, style: title),
              const SizedBox(height: SchoolSpacing.xs),
              Text(message.$2, style: line),
            ],
          ),
        ),
      );
    }
    final p = next.period;
    final count = next.periods.length;
    return HomeCard(
      lifted: true,
      onTap: onTap,
      semanticsLabel:
          'Timetable: ${p.subject}. ${next.when}, ${p.start}, ${p.place}. '
          'Open details',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              SoftPill(next.when, live: next.live),
              const SizedBox(width: SchoolSpacing.sm),
              Expanded(
                child: Text(
                  '${p.start} – ${p.end}',
                  textAlign: TextAlign.end,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: quiet.copyWith(fontWeight: FontWeight.w600),
                ),
              ),
            ],
          ),
          const SizedBox(height: SchoolSpacing.md),
          Text(p.subject, style: title),
          if (p.place.isNotEmpty) ...[
            const SizedBox(height: SchoolSpacing.xs),
            Text(p.place, style: line),
          ],
          const SizedBox(height: SchoolSpacing.lg),
          StepBar(total: count, value: next.progress(DateTime.now())),
          const SizedBox(height: SchoolSpacing.sm),
          Text(
            next.isToday
                ? 'Period ${next.index + 1} of $count'
                : '$count ${count == 1 ? 'period' : 'periods'} that day',
            style: quiet,
          ),
        ],
      ),
    );
  }
}

/// A wide card for something the school sent.
class _SchoolCard extends StatelessWidget {
  const _SchoolCard({
    required this.leading,
    required this.title,
    required this.caption,
    required this.semanticsLabel,
    required this.onTap,
    this.trailing,
  });

  final Widget leading;
  final String title, caption, semanticsLabel;
  final Widget? trailing;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final c = schoolColorsOf(context);
    return HomeCard(
      onTap: onTap,
      semanticsLabel: semanticsLabel,
      child: Row(
        children: [
          leading,
          const SizedBox(width: SchoolSpacing.md),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  title,
                  style: SchoolType.body.copyWith(
                    fontWeight: FontWeight.w600,
                    color: c.textTextPrimary,
                  ),
                ),
                Text(
                  caption,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: SchoolType.caption.copyWith(
                    color: c.textTextSecondary,
                  ),
                ),
              ],
            ),
          ),
          const SizedBox(width: SchoolSpacing.sm),
          trailing ??
              Icon(
                CupertinoIcons.chevron_right,
                size: 16,
                color: c.textTextMuted,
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
Future<void> _openDetail(BuildContext context, Widget detail) =>
    showCardSheet(context, (_) => detail);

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
                      padding: const EdgeInsets.symmetric(vertical: 8),
                      decoration: BoxDecoration(
                        color: c.skyRow,
                        borderRadius: BorderRadius.circular(14),
                        border: skyEdge(context),
                      ),
                      child: Column(
                        children: [
                          Text(
                            e.day,
                            style: SchoolType.headline.copyWith(
                              fontWeight: FontWeight.w700,
                              color: c.textTextPrimary,
                              height: 1.1,
                            ),
                          ),
                          Text(
                            e.month,
                            style: SchoolType.caption.copyWith(
                              fontSize: 10,
                              fontWeight: FontWeight.w700,
                              color: c.textTextSecondary,
                            ),
                          ),
                        ],
                      ),
                    ),
                    const SizedBox(width: 12),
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

const _months = [
  'Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', //
  'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec',
];

const _ease = Cubic(0.16, 1, 0.3, 1); // ease-out-expo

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
      padding: const EdgeInsets.only(bottom: SchoolSpacing.sm),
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
                padding: const EdgeInsets.symmetric(vertical: 8, horizontal: 4),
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
                      CupertinoIcons.chevron_right,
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

/// White cards on the canvas, 8 apart.
class _Group extends StatelessWidget {
  const _Group({required this.children});
  final List<Widget> children;

  @override
  Widget build(BuildContext context) {
    final c = schoolColorsOf(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (var i = 0; i < children.length; i++) ...[
          if (i > 0) const SizedBox(height: SchoolSpacing.sm),
          DecoratedBox(
            decoration: BoxDecoration(
              color: c.surfaceSurface,
              borderRadius: BorderRadius.circular(SchoolRadius.card),
              border: skyEdge(context),
            ),
            child: children[i],
          ),
        ],
      ],
    );
  }
}

Widget _dot(Color color, {double size = 8}) => Container(
  width: size,
  height: size,
  decoration: BoxDecoration(color: color, shape: BoxShape.circle),
);

// ── Today ──────────────────────────────────────────────────────────

/// The day of the next class, for the sheet over Home.
class _TodaySection extends StatelessWidget {
  const _TodaySection({required this.next, required this.onAll});
  final UpNext next;
  final VoidCallback onAll;

  @override
  Widget build(BuildContext context) => Column(
    crossAxisAlignment: CrossAxisAlignment.stretch,
    children: [
      _SectionTitle(
        next.isToday ? 'Today' : next.when,
        action: 'Week',
        onAction: onAll,
      ),
      DayPeriods(periods: next.periods, next: next),
    ],
  );
}

// ── Homework ───────────────────────────────────────────────────────

class _HomeworkSection extends StatefulWidget {
  const _HomeworkSection({
    required this.items,
    required this.done,
    required this.onChanged,
  });
  final List<Homework> items;

  /// Indexes ticked off; Home holds it, so its card follows along.
  final Set<int> done;
  final VoidCallback onChanged;

  @override
  State<_HomeworkSection> createState() => _HomeworkSectionState();
}

class _HomeworkSectionState extends State<_HomeworkSection> {
  @override
  Widget build(BuildContext context) {
    final c = schoolColorsOf(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        const _SectionTitle('Homework'),
        _Group(
          children: [
            for (var i = 0; i < widget.items.length; i++)
              _HomeworkRow(
                item: widget.items[i],
                done: widget.done.contains(i),
                color: _subjectColor(c, widget.items[i].subject),
                onToggle: () {
                  setState(() {
                    if (!widget.done.remove(i)) widget.done.add(i);
                  });
                  widget.onChanged();
                },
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
                  color: done ? c.statusSuccess : schoolTrack(c),
                  width: 2,
                ),
              ),
              child: AnimatedScale(
                scale: done ? 1 : 0,
                duration: d,
                curve: kEaseOut,
                child: Icon(
                  CupertinoIcons.checkmark,
                  size: 14,
                  color: c.brandOnPrimary,
                ),
              ),
            ),
            const SizedBox(width: 12),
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
                  const SizedBox(height: 4),
                  Row(
                    children: [
                      _dot(color),
                      const SizedBox(width: 8),
                      Flexible(
                        child: Text(
                          '${item.name} · $due',
                          style: SchoolType.caption.copyWith(
                            color: c.textTextSecondary,
                          ),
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
        1 => (CupertinoIcons.arrow_up, c.statusSuccess),
        -1 => (CupertinoIcons.arrow_down, c.statusDanger),
        _ => (CupertinoIcons.minus, c.textTextMuted),
      };
      return Expanded(
        child: Padding(
          padding: const EdgeInsets.all(SchoolSpacing.lg),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Row(
                children: [
                  Text(
                    g.grade,
                    style: SchoolType.title.copyWith(
                      fontWeight: FontWeight.w700,
                      color: c.textTextPrimary,
                      letterSpacing: -0.4,
                    ),
                  ),
                  const SizedBox(width: 4),
                  Icon(trend.$1, size: 14, color: trend.$2),
                ],
              ),
              Row(
                children: [
                  _dot(_subjectColor(c, g.subject)),
                  const SizedBox(width: 4),
                  Flexible(
                    child: Text(
                      g.name,
                      style: SchoolType.caption.copyWith(
                        color: c.textTextSecondary,
                      ),
                    ),
                  ),
                ],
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
        _Group(children: rows),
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
                padding: const EdgeInsets.all(SchoolSpacing.lg),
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
                              Row(
                                children: [
                                  _dot(_subjectColor(c, t.subject)),
                                  const SizedBox(width: 8),
                                  Flexible(
                                    child: Text(
                                      '${t.date} · class avg ${_fmt(t.classAvg)}',
                                      style: SchoolType.caption.copyWith(
                                        color: c.textTextSecondary,
                                      ),
                                    ),
                                  ),
                                ],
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
                    const SizedBox(height: 8),
                    _ScoreBar(
                      value: t.score / t.outOf,
                      avg: t.classAvg / t.outOf,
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
  const _ScoreBar({required this.value, required this.avg});
  final double value, avg;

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
                  color: c.brandPrimary,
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
            router.go('/messages');
          },
        ),
        _Group(
          children: [
            for (final n in circulars)
              Padding(
                padding: const EdgeInsets.symmetric(
                  horizontal: 16,
                  vertical: 16,
                ),
                child: Row(
                  children: [
                    SizedBox(
                      width: 16,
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
                    const SizedBox(width: 8),
                    if (n.attachment)
                      Padding(
                        padding: const EdgeInsets.only(right: 4),
                        child: Icon(
                          CupertinoIcons.paperclip,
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
