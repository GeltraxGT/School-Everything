import 'package:flutter/material.dart';

import '../../core/errors/api_error.dart';
import '../../core/models/models.dart';
import '../../core/network/api_client.dart';
import '../home/section_placeholder.dart';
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
    if (_loading) return const Center(child: CircularProgressIndicator());
    if (_error != null) {
      if (_error!.isForbidden) {
        return const SectionPlaceholder(
          title: 'Timetable is not available for your role',
          body: 'Reading the timetable needs the '
              'academics.timetable.manage permission, which your '
              'account does not have. Only institution administrators '
              'and academic coordinators can read it today. Ask your '
              'institution to grant read access or widen the role.',
          state: SectionState.error,
        );
      }
      return SectionPlaceholder(
        title: 'Could not load timetable',
        body: _error!.message,
        state: _error!.code == 'platform.offline'
            ? SectionState.offline
            : SectionState.error,
        onRetry: _load,
      );
    }
    final days = _slots.map((s) => s.dayOfWeek).toSet().toList()..sort();
    final shown = _slots
        .where((s) => s.dayOfWeek == _dayFilter)
        .toList(growable: false)
      ..sort((a, b) => a.startsAt.compareTo(b.startsAt));
    return Column(
      children: [
        SingleChildScrollView(
          scrollDirection: Axis.horizontal,
          padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 8),
          child: Row(
            children: [
              for (final day in [1, 2, 3, 4, 5, 6, 7])
                Padding(
                  padding: const EdgeInsets.only(right: 8),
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
              ? const SectionPlaceholder(
                  title: 'No timetable slots',
                  body: 'No slots are scheduled for this institution yet.',
                  state: SectionState.empty,
                )
              : shown.isEmpty
                  ? SectionPlaceholder(
                      title:
                          'Nothing on ${TimetableSlot.dayNames[_dayFilter]}',
                      body: days.isEmpty
                          ? 'No slots are scheduled.'
                          : 'Try another day.',
                      state: SectionState.empty,
                    )
                  : RefreshIndicator(
                      onRefresh: _load,
                      child: ListView.separated(
                        padding: const EdgeInsets.all(16),
                        itemCount: shown.length,
                        separatorBuilder: (_, _) =>
                            const SizedBox(height: 8),
                        itemBuilder: (context, index) {
                          final slot = shown[index];
                          return Card(
                            child: ListTile(
                              title: Text(
                                '${slot.startsAt}–${slot.endsAt}',
                              ),
                              subtitle: Text(
                                [
                                  if (slot.room != null) slot.room!,
                                  slot.status,
                                ].join(' · '),
                              ),
                              trailing: slot.status == 'cancelled'
                                  ? const Icon(Icons.cancel_outlined)
                                  : slot.status == 'substituted'
                                      ? const Icon(Icons.swap_horiz_outlined)
                                      : null,
                            ),
                          );
                        },
                      ),
                    ),
        ),
      ],
    );
  }
}
