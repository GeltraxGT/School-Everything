import 'package:flutter/material.dart';

import '../../core/models/models.dart';
import '../../core/ui/sky.dart';
import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';

/// One weekly period, with names instead of ids. [detail] is the teacher
/// for a parent and the class for a teacher.
class ClassPeriod {
  const ClassPeriod({
    required this.day,
    required this.start,
    required this.end,
    required this.subject,
    this.detail = '',
    this.room = '',
  });

  /// 1 is Monday.
  final int day;
  final String start, end, subject, detail, room;

  String get place => [room, detail].where((s) => s.isNotEmpty).join(' · ');
}

/// The week of one child's class (`GET /timetable/students/{id}`).
class ClassTimetable {
  const ClassTimetable({this.className = '', this.periods = const []});

  factory ClassTimetable.fromJson(Map<String, dynamic> json) {
    String text(Map<String, dynamic> m, String key) =>
        m[key] is String ? m[key] as String : '';
    final data = json['data'];
    return ClassTimetable(
      className: text(json, 'class_name'),
      periods: [
        if (data is List)
          for (final m in data.whereType<Map<String, dynamic>>())
            if (m['day_of_week'] is int &&
                _isTime(m['starts_at'], m['ends_at']))
              ClassPeriod(
                day: m['day_of_week'] as int,
                start: text(m, 'starts_at'),
                end: text(m, 'ends_at'),
                subject: text(m, 'subject_name').isEmpty
                    ? 'Class'
                    : text(m, 'subject_name'),
                detail: text(m, 'teacher_name'),
                room: text(m, 'room'),
              ),
      ],
    );
  }

  final String className;
  final List<ClassPeriod> periods;

  List<ClassPeriod> on(int day) =>
      periods.where((p) => p.day == day).toList()
        ..sort((a, b) => a.start.compareTo(b.start));

  /// The running or next class, looking up to a week ahead: weekends and
  /// free days are skipped. Null when the week is empty.
  UpNext? upNext(DateTime now) {
    final minute = now.hour * 60 + now.minute;
    for (var ahead = 0; ahead <= 7; ahead++) {
      final day = (now.weekday - 1 + ahead) % 7 + 1;
      final periods = on(day);
      final i = ahead > 0
          ? (periods.isEmpty ? -1 : 0)
          : periods.indexWhere((p) => minute < minutesOf(p.end));
      if (i < 0) continue;
      final live = ahead == 0 && minute >= minutesOf(periods[i].start);
      return UpNext(
        day: day,
        isToday: ahead == 0,
        periods: periods,
        index: i,
        live: live,
        when: live
            ? 'Now'
            : ahead == 0
            ? 'Next'
            : ahead == 1
            ? 'Tomorrow'
            : TimetableSlot.dayNames[day]!,
      );
    }
    return null;
  }
}

class UpNext {
  const UpNext({
    required this.day,
    required this.isToday,
    required this.periods,
    required this.index,
    required this.live,
    required this.when,
  });

  final int day, index;
  final bool isToday, live;

  /// All of that day's periods; [index] is the one coming up.
  final List<ClassPeriod> periods;

  /// `Now`, `Next`, `Tomorrow` or a day name.
  final String when;

  ClassPeriod get period => periods[index];

  /// How far through [periods] the day is, for a [StepBar].
  double progress(DateTime now) {
    if (!live) return index.toDouble();
    final start = minutesOf(period.start);
    return index +
        (now.hour * 60 + now.minute - start) / (minutesOf(period.end) - start);
  }
}

bool _isTime(Object? a, Object? b) {
  final time = RegExp(r'^\d\d:\d\d$');
  return a is String && b is String && time.hasMatch(a) && time.hasMatch(b);
}

int minutesOf(String hhmm) =>
    int.parse(hhmm.substring(0, 2)) * 60 + int.parse(hhmm.substring(3));

/// The colour a subject keeps everywhere, by the words in its name.
Color subjectColor(SchoolColors c, String subject) {
  final s = subject.toLowerCase();
  bool has(List<String> words) => words.any(s.contains);
  if (has(['math', 'algebra', 'geometry'])) return c.subjectsMaths;
  if (has(['social', 'history', 'geograph', 'civics'])) return c.subjectsSocial;
  if (has(['computer', 'coding'])) return c.subjectsCs;
  if (has(['science', 'physics', 'chemistry', 'biology', 'evs'])) {
    return c.subjectsScience;
  }
  if (has(['english'])) return c.subjectsEnglish;
  if (has(['hindi', 'sanskrit'])) return c.subjectsHindi;
  if (has(['physical', 'sport', 'games', 'yoga'])) return c.subjectsPe;
  if (has(['art', 'craft', 'music', 'dance'])) return c.subjectsArt;
  return c.brandPrimary;
}

/// One day as cards, with the breaks between them. [next] marks the running
/// or coming class when it is on this day.
class DayPeriods extends StatelessWidget {
  const DayPeriods({super.key, required this.periods, this.next});

  final List<ClassPeriod> periods;
  final UpNext? next;

  @override
  Widget build(BuildContext context) {
    final c = schoolColorsOf(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (final (i, p) in periods.indexed) ...[
          if (i > 0)
            _gap(c, minutesOf(p.start) - minutesOf(periods[i - 1].end)),
          _PeriodCard(
            period: p,
            pill: next != null && next!.index == i
                ? (next!.live ? 'Now' : 'Next')
                : null,
            live: next != null && next!.live && next!.index == i,
            past: next != null && next!.isToday && i < next!.index,
          ),
        ],
      ],
    );
  }

  Widget _gap(SchoolColors c, int minutes) => minutes < 10
      ? const SizedBox(height: SchoolSpacing.sm)
      : Padding(
          padding: const EdgeInsets.symmetric(vertical: SchoolSpacing.sm),
          child: Text(
            'Break · $minutes min',
            textAlign: TextAlign.center,
            style: SchoolType.caption.copyWith(color: c.textTextSecondary),
          ),
        );
}

class _PeriodCard extends StatelessWidget {
  const _PeriodCard({
    required this.period,
    required this.pill,
    required this.live,
    required this.past,
  });

  final ClassPeriod period;
  final String? pill;
  final bool live, past;

  @override
  Widget build(BuildContext context) {
    final c = schoolColorsOf(context);
    return MergeSemantics(
      child: Opacity(
        opacity: past ? 0.6 : 1,
        child: HomeCard(
          child: Row(
            children: [
              ConstrainedBox(
                constraints: const BoxConstraints(minWidth: 48),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      period.start,
                      style: SchoolType.body.copyWith(
                        fontWeight: FontWeight.w600,
                        color: c.textTextPrimary,
                      ),
                    ),
                    Text(
                      period.end,
                      style: SchoolType.caption.copyWith(
                        color: c.textTextSecondary,
                      ),
                    ),
                  ],
                ),
              ),
              const SizedBox(width: SchoolSpacing.md),
              Container(
                width: 4,
                height: 32,
                decoration: BoxDecoration(
                  color: subjectColor(c, period.subject),
                  borderRadius: BorderRadius.circular(SchoolRadius.pill),
                ),
              ),
              const SizedBox(width: SchoolSpacing.md),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      period.subject,
                      style: SchoolType.body.copyWith(
                        fontSize: 16,
                        fontWeight: FontWeight.w600,
                        color: c.textTextPrimary,
                      ),
                    ),
                    if (period.place.isNotEmpty)
                      Text(
                        period.place,
                        style: SchoolType.caption.copyWith(
                          color: c.textTextSecondary,
                        ),
                      ),
                  ],
                ),
              ),
              if (pill != null) ...[
                const SizedBox(width: SchoolSpacing.sm),
                SoftPill(pill!, live: live),
              ],
            ],
          ),
        ),
      ),
    );
  }
}
