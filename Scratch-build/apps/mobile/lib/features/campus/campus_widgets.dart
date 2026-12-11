import '../../core/format/dates.dart';
import 'package:flutter/material.dart';

/// Shared presentation helpers for the campus pages (hostel,
/// library, transport, facilities). Every page renders the same
/// loading, empty, error, and permission-denied states as the
/// Phase 3 pages: a 403 shows the server's reason, never an empty
/// list.

/// Short date for display, for example `6 Dec 2026`.
String shortDate(DateTime value) => formatDate(value);

/// Short date and time for display.
String shortDateTime(DateTime value) {
  final hour = value.hour.toString().padLeft(2, '0');
  final minute = value.minute.toString().padLeft(2, '0');
  return '${shortDate(value)} $hour:$minute';
}

/// Local `yyyy-MM-dd` for a date, used for visit dates and for
/// matching today's mess menu.
String isoDate(DateTime value) {
  final month = value.month.toString().padLeft(2, '0');
  final day = value.day.toString().padLeft(2, '0');
  return '${value.year}-$month-$day';
}

/// A small status chip. Colour comes from the theme only: no
/// invented severity palette.
class StatusChip extends StatelessWidget {
  const StatusChip({super.key, required this.label, this.tone = ChipTone.neutral});

  final String label;
  final ChipTone tone;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final background = switch (tone) {
      ChipTone.good => scheme.primaryContainer,
      ChipTone.warn => scheme.tertiaryContainer,
      ChipTone.bad => scheme.errorContainer,
      ChipTone.neutral => scheme.surfaceContainerHighest,
    };
    final foreground = switch (tone) {
      ChipTone.good => scheme.onPrimaryContainer,
      ChipTone.warn => scheme.onTertiaryContainer,
      ChipTone.bad => scheme.onErrorContainer,
      ChipTone.neutral => scheme.onSurfaceVariant,
    };
    return Chip(
      label: Text(humanizeStatus(label)),
      backgroundColor: background,
      labelStyle: TextStyle(color: foreground),
      visualDensity: VisualDensity.compact,
    );
  }
}

enum ChipTone { neutral, good, warn, bad }

/// Tone for a lifecycle status string. Unknown statuses are neutral:
/// the app never invents a meaning for a status it does not know.
ChipTone toneForStatus(String status) {
  return switch (status) {
    'approved' || 'active' || 'checked_in' || 'paid' || 'fulfilled' ||
    'picked_up' || 'dropped' || 'returned' || 'resolved' || 'available' =>
      ChipTone.good,
    'submitted' || 'under_review' || 'requested' || 'registered' ||
    'pending' || 'open' || 'triaged' || 'in_progress' || 'renewed' =>
      ChipTone.warn,
    'rejected' || 'overdue' || 'unpaid' || 'cancelled' || 'withdrawn' ||
    'expired' || 'absent' || 'closed' || 'maintenance' =>
      ChipTone.bad,
    _ => ChipTone.neutral,
  };
}

/// A labelled row inside a card.
class DetailRow extends StatelessWidget {
  const DetailRow({super.key, required this.label, required this.value});

  final String label;
  final String value;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 2),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          SizedBox(
            width: 140,
            child: Text(
              label,
              style: TextStyle(
                color: Theme.of(context).colorScheme.onSurfaceVariant,
              ),
            ),
          ),
          Expanded(child: Text(value)),
        ],
      ),
    );
  }
}

/// Picks a date, then a time of day, and returns the combined local
/// date-time. Null when the user cancels either picker.
Future<DateTime?> pickDateTime(BuildContext context, DateTime initial) async {
  final date = await showDatePicker(
    context: context,
    initialDate: initial,
    firstDate: DateTime.now().subtract(const Duration(days: 1)),
    lastDate: DateTime.now().add(const Duration(days: 365)),
  );
  if (date == null) return null;
  if (!context.mounted) return null;
  final time = await showTimePicker(
    context: context,
    initialTime: TimeOfDay.fromDateTime(initial),
  );
  if (time == null) return null;
  return DateTime(date.year, date.month, date.day, time.hour, time.minute);
}

/// `overdue` becomes `Overdue`, `under_review` becomes `Under review`.
String humanizeStatus(String status) {
  final words = status.trim().replaceAll('_', ' ');
  if (words.isEmpty) return words;
  return words[0].toUpperCase() + words.substring(1).toLowerCase();
}
