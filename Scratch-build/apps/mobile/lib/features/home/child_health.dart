import '../../core/models/finance_models.dart';
import '../../core/models/models.dart';
import '../academics/academic_repository.dart';
import '../academics/student_picker.dart';
import '../finance/finance_repository.dart';
import 'home_models.dart';

/// One child's health on the lavender Home (CHANGES.md §3.2).
///
/// A child card shows four health bars: Attendance, Homework,
/// Results, Fees. Each field is nullable because a bar with no
/// data still renders (as "Not yet"), never hides the card
/// (§3.3 fix 1). There is no homework endpoint in the app, so
/// [homeworkPercent] is always null until one exists; the bar
/// says so instead of inventing a figure.
class ChildHealth {
  const ChildHealth({
    required this.child,
    this.subtitle,
    this.attendancePercent,
    this.homeworkPercent,
    this.resultsPercent,
    this.resultsLabel,
    this.feePercent,
    this.feeInvoice,
    this.termId,
    this.termName,
    this.nextSlot,
  });

  /// The child this health is about.
  final HomeChild child;

  /// "Grade 8 (8-A)" from the child's structure, when the
  /// structures read succeeds. Parents hold no
  /// `academics.structure.read`, so this is usually null for a
  /// parent session and the card renders without a subtitle.
  final String? subtitle;

  /// Attendance over the last 30 days, 0..100.
  final double? attendancePercent;

  /// Homework completion, 0..100. Always null: no endpoint.
  final double? homeworkPercent;

  /// Report-card overall percentage, 0..100, drives the Results
  /// bar fill.
  final double? resultsPercent;

  /// Results bar value text: "A · Rank 3", a lone grade, a lone
  /// rank, or the percentage when neither exists.
  final String? resultsLabel;

  /// Paid share of the outstanding invoice, 0..100.
  final double? feePercent;

  /// First outstanding invoice, or the first invoice when all are
  /// paid (so the Fees bar can show 100% paid).
  final Invoice? feeInvoice;

  final String? termId;
  final String? termName;

  /// The next timetable slot for the child, with its period
  /// index, when the timetable read succeeds.
  final ({TimetableSlot slot, int periodIndex})? nextSlot;
}

/// Loads one child's health. Every read is best-effort in its own
/// try/catch: a 403 (the parent preset holds no timetable or
/// structure read) or a failed read leaves that field null, never
/// fails the card. No new endpoints; the same repositories the
/// old bento Home used.
Future<ChildHealth> loadChildHealth({
  required AcademicRepository academics,
  required FinanceRepository finance,
  required StudentRecord student,
}) async {
  final child = HomeChild(id: student.id, name: student.displayName);

  double? attendancePercent;
  try {
    final range = last30Days();
    final summary = await academics.fetchAttendanceSummary(
      studentId: student.id,
      from: range.from,
      to: range.to,
    );
    attendancePercent = summary.attendancePercentage;
  } catch (_) {
    attendancePercent = null;
  }

  String? subtitle;
  try {
    if (student.structureId != null) {
      final structures = await academics.fetchStructures();
      final match = structures
          .where((s) => s.id == student.structureId)
          .firstOrNull;
      subtitle = match?.displayName;
    }
  } catch (_) {
    subtitle = null;
  }

  String? termId;
  String? termName;
  double? resultsPercent;
  String? resultsLabel;
  try {
    if (student.academicYearId != null) {
      final terms = await academics.fetchTerms(student.academicYearId!);
      final term = terms.where((t) => t.isActive).firstOrNull ??
          terms.firstOrNull;
      termId = term?.id;
      termName = term?.name;
      if (term != null) {
        final cards = await academics.fetchReportCards(
          studentId: student.id,
          termId: term.id,
        );
        final card = cards.firstOrNull;
        if (card != null) {
          resultsPercent = card.overallPercentage;
          resultsLabel = _resultsLabel(card);
        }
      }
    }
  } catch (_) {
    termId = null;
    termName = null;
    resultsPercent = null;
    resultsLabel = null;
  }

  ({TimetableSlot slot, int periodIndex})? nextSlot;
  try {
    if (student.structureId != null) {
      final slots = await academics.fetchTimetable(
        structureId: student.structureId,
      );
      nextSlot = nextTimetableSlot(slots);
    }
  } catch (_) {
    nextSlot = null;
  }

  Invoice? feeInvoice;
  double? feePercent;
  try {
    final invoices = await finance.fetchInvoices(studentId: student.id);
    feeInvoice = invoices
            .where((i) => i.outstanding.minorUnits > 0)
            .firstOrNull ??
        invoices.firstOrNull;
    if (feeInvoice != null && feeInvoice.total.minorUnits > 0) {
      feePercent = (feeInvoice.paid.minorUnits /
              feeInvoice.total.minorUnits *
              100)
          .clamp(0, 100)
          .toDouble();
    }
  } catch (_) {
    feeInvoice = null;
    feePercent = null;
  }

  return ChildHealth(
    child: child,
    subtitle: subtitle,
    attendancePercent: attendancePercent,
    resultsPercent: resultsPercent,
    resultsLabel: resultsLabel,
    feePercent: feePercent,
    feeInvoice: feeInvoice,
    termId: termId,
    termName: termName,
    nextSlot: nextSlot,
  );
}

String? _resultsLabel(ReportCard card) {
  final grade = card.overallGrade;
  final rank = card.rank;
  if (grade != null && rank != null) return '$grade · Rank $rank';
  if (grade != null) return grade;
  if (rank != null) return 'Rank $rank';
  if (card.overallPercentage != null) {
    return '${card.overallPercentage!.toStringAsFixed(1)}%';
  }
  return null;
}

/// The next slot from today onward: the first slot today at or
/// after now, else the first slot of the next day that has one.
/// The period index is the slot's position in that day, so the
/// label is stable even though slots carry no period number.
({TimetableSlot slot, int periodIndex})? nextTimetableSlot(
  List<TimetableSlot> slots,
) {
  int minutes(String hhmm) {
    final parts = hhmm.split(':');
    final hours = int.tryParse(parts[0]) ?? 0;
    final mins = parts.length > 1 ? int.tryParse(parts[1]) ?? 0 : 0;
    return hours * 60 + mins;
  }

  final now = DateTime.now();
  final nowMinutes = now.hour * 60 + now.minute;
  final byDay = <int, List<TimetableSlot>>{};
  for (final slot in slots) {
    (byDay[slot.dayOfWeek] ??= []).add(slot);
  }
  for (final day in byDay.values) {
    day.sort((a, b) => a.startsAt.compareTo(b.startsAt));
  }
  for (var offset = 0; offset < 7; offset++) {
    final day = ((now.weekday - 1 + offset) % 7) + 1;
    final daySlots = byDay[day];
    if (daySlots == null) continue;
    for (var i = 0; i < daySlots.length; i++) {
      if (offset == 0 && minutes(daySlots[i].startsAt) < nowMinutes) {
        continue;
      }
      return (slot: daySlots[i], periodIndex: i + 1);
    }
  }
  return null;
}
