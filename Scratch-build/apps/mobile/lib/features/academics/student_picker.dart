import 'package:flutter/material.dart';

import '../../core/models/models.dart';

/// Picks one of the students visible to the caller (linked
/// children for a parent, the caller's own record for a student).
/// A single student is auto-selected; the picker hides itself.
/// The list comes from `GET /api/v1/students`, never from a
/// client-supplied id.
class StudentPicker extends StatelessWidget {
  const StudentPicker({
    super.key,
    required this.students,
    required this.selectedId,
    required this.onSelected,
  });

  final List<StudentRecord> students;
  final String? selectedId;
  final ValueChanged<String?> onSelected;

  @override
  Widget build(BuildContext context) {
    if (students.length <= 1) return const SizedBox.shrink();
    return Padding(
      padding: const EdgeInsets.fromLTRB(16, 12, 16, 4),
      child: DropdownButtonFormField<String>(
        initialValue: selectedId,
        decoration: const InputDecoration(
          labelText: 'Student',
          border: OutlineInputBorder(),
        ),
        items: [
          for (final student in students)
            DropdownMenuItem(
              value: student.id,
              child: Text(student.displayName),
            ),
        ],
        onChanged: onSelected,
      ),
    );
  }
}

/// Formats a `YYYY-MM-DD` date range for the attendance summary:
/// the last 30 days ending today.
({String from, String to}) last30Days() {
  final now = DateTime.now();
  final from = now.subtract(const Duration(days: 30));
  String day(DateTime date) =>
      '${date.year.toString().padLeft(4, '0')}-'
      '${date.month.toString().padLeft(2, '0')}-'
      '${date.day.toString().padLeft(2, '0')}';
  return (from: day(from), to: day(now));
}
