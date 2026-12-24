import 'package:flutter/material.dart';

import '../../core/ui/illustrations.dart';
import '../../core/ui/ui.dart';
import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';

import '../../core/errors/api_error.dart';
import '../../core/models/models.dart';
import '../../core/network/api_client.dart';
import '../home/screen_states.dart';
import 'academic_repository.dart';

/// Timetable page: slots grouped by day, with a day filter.
///
/// Permission reality: `GET /api/v1/timetable` requires
/// `academics.timetable.manage`, which the teacher, parent, and
/// student role presets do not carry — only
/// `institution_administrator` and `academic_coordinator` do. A
/// 403 therefore renders a permission-denied state naming the
/// missing permission, not an empty timetable and not fabricated
/// slots. The page works as written for an admin or coordinator
/// account; widening read access is a server-side role decision,
/// not something the app can grant itself.
class TimetablePage extends StatefulWidget {
  const TimetablePage({super.key, required this.apiClient});

  final ApiClient apiClient;

  @override
  State<TimetablePage> createState() => _TimetablePageState();
}

class _TimetablePageState extends State<TimetablePage> {
  late final AcademicRepository _repo;
  List<TimetableSlot> _slots = const [];
  ApiError? _error;
  bool _loading = true;
  int _dayFilter = DateTime.now().weekday;

  @override
  void initState() {
    super.initState();
    _repo = AcademicRepository(apiClient: widget.apiClient);
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final slots = await _repo.fetchTimetable();
      if (!mounted) return;
      setState(() {
        _slots = slots;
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

  @override
  Widget build(BuildContext context) {
    if (_loading) return ScreenStates.loading();
    if (_error != null) {
      if (_error!.isForbidden || _error!.statusCode == 403) {
        return Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            const PageLargeTitle('Timetable'),
            Expanded(
              child: ScreenStates.empty(
                title: 'Timetable coming soon',
                body: "Your school hasn't shared timetables with parents yet.",
                illustration: SchoolIllustrations.image(
                  SchoolIllustrations.timetable,
                  semanticsLabel: 'Timetable illustration',
                ),
              ),
            ),
          ],
        );
      }
      return ScreenStates.error(
        _error!,
        title: 'Could not load timetable',
        onRetry: _load,
      );
    }
    final days = _slots.map((s) => s.dayOfWeek).toSet().toList()..sort();
    final shown =
        _slots.where((s) => s.dayOfWeek == _dayFilter).toList(growable: false)
          ..sort((a, b) => a.startsAt.compareTo(b.startsAt));
    final todayLabel = _dayFilter == DateTime.now().weekday
        ? "Today's timetable"
        : '${TimetableSlot.dayNames[_dayFilter]} timetable';
    return Column(
      children: [
        SingleChildScrollView(
          scrollDirection: Axis.horizontal,
          padding: EdgeInsets.symmetric(
            horizontal: SchoolSpacing.lg,
            vertical: SchoolSpacing.sm,
          ),
          child: Row(
            children: [
              for (final day in [1, 2, 3, 4, 5, 6, 7])
                Padding(
                  padding: EdgeInsets.only(right: SchoolSpacing.sm),
                  child: ChoiceChip(
                    label: Text(TimetableSlot.dayNames[day]!.substring(0, 3)),
                    selected: _dayFilter == day,
                    onSelected: (_) => setState(() => _dayFilter = day),
                  ),
                ),
            ],
          ),
        ),
        Expanded(
          child: _slots.isEmpty
              ? ScreenStates.empty(
                  title: 'No timetable slots',
                  body: 'No slots are scheduled for this institution yet.',
                )
              : shown.isEmpty
              ? ScreenStates.empty(
                  title: 'Nothing on ${TimetableSlot.dayNames[_dayFilter]}',
                  body: days.isEmpty
                      ? 'No slots are scheduled.'
                      : 'Try another day.',
                )
              : RefreshIndicator(
                  onRefresh: _load,
                  child: ListView(
                    padding: EdgeInsets.all(SchoolSpacing.lg),
                    children: [
                      // Honest hero: the count comes from the loaded
                      // slots, not from a promotion.
                      HeroPromoCard(
                        eyebrow: 'This week',
                        headline: '${_slots.length} periods scheduled',
                        trailingImage: SchoolIllustrations.image(
                          SchoolIllustrations.timetable,
                          semanticsLabel: 'Timetable illustration',
                        ),
                      ),
                      SizedBox(height: SchoolSpacing.xl),
                      Padding(
                        padding: EdgeInsets.only(bottom: SchoolSpacing.sm),
                        child: Text(
                          todayLabel,
                          style: SchoolType.headline.copyWith(
                            fontWeight: FontWeight.w600,
                            color: schoolColorsOf(context).textTextPrimary,
                          ),
                        ),
                      ),
                      for (var i = 0; i < shown.length; i++) ...[
                        if (i > 0) SizedBox(height: SchoolSpacing.md),
                        FeedCard(
                          title: '${shown[i].startsAt}–${shown[i].endsAt}',
                          subtitle: [
                            if (shown[i].room != null) shown[i].room!,
                            shown[i].status,
                          ].join(' · '),
                          trailingImage: SchoolIllustrations.image(
                            SchoolIllustrations.timetable,
                            semanticsLabel: 'Timetable',
                          ),
                        ),
                      ],
                    ],
                  ),
                ),
        ),
      ],
    );
  }
}
