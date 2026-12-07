import 'package:flutter/material.dart';

import '../../core/errors/api_error.dart';
import '../../core/models/models.dart';
import '../../core/network/api_client.dart';
import '../home/screen_states.dart';
import 'academic_repository.dart';
import 'student_picker.dart';

/// Result detail for `/learning/results/:resultId`. The contract
/// has no report-card-by-id endpoint: a report card is identified
/// by student plus term, so `:resultId` is the term id or the
/// term slug from the Home tile (for example `half-yearly`), and
/// the page loads that term's report card for the scoped child.
/// The child comes from [initialChildId] (the `?child=` query)
/// or from the first linked student; the picker can change it.
class ResultDetailPage extends StatefulWidget {
  const ResultDetailPage({
    super.key,
    required this.apiClient,
    required this.resultId,
    this.initialChildId,
  });

  final ApiClient apiClient;
  final String resultId;
  final String? initialChildId;

  @override
  State<ResultDetailPage> createState() => _ResultDetailPageState();
}

class _ResultDetailPageState extends State<ResultDetailPage> {
  late final AcademicRepository _repo;
  List<StudentRecord> _students = const [];
  String? _selectedStudentId;
  ReportCard? _card;
  String? _termLabel;
  ApiError? _error;
  bool _loading = true;

  @override
  void initState() {
    super.initState();
    _repo = AcademicRepository(apiClient: widget.apiClient);
    _load();
  }

  String _slug(String name) {
    return name.toLowerCase().replaceAll(RegExp(r'[^a-z0-9]+'), '-').replaceAll(
      RegExp(r'^-|-$'),
      '',
    );
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final students = await _repo.fetchMyStudents();
      final selectedId = students.isEmpty
          ? null
          : (_selectedStudentId != null &&
                      students.any((s) => s.id == _selectedStudentId)
                  ? _selectedStudentId
                  : (widget.initialChildId != null &&
                          students.any((s) => s.id == widget.initialChildId)
                      ? widget.initialChildId
                      : students.first.id));
      ReportCard? card;
      String? termLabel;
      if (selectedId != null) {
        final student = students.firstWhere((s) => s.id == selectedId);
        if (student.academicYearId != null) {
          final terms = await _repo.fetchTerms(student.academicYearId!);
          final term = terms
              .where(
                (t) =>
                    t.id == widget.resultId ||
                    _slug(t.name) == widget.resultId.toLowerCase(),
              )
              .firstOrNull;
          if (term == null) {
            throw ApiError(
              code: 'platform.not_found',
              module: 'platform',
              message:
                  'No term matches "${widget.resultId}" for this student.',
            );
          }
          termLabel = term.name;
          final cards = await _repo.fetchReportCards(
            studentId: selectedId,
            termId: term.id,
          );
          card = cards.isEmpty ? null : cards.first;
        }
      }
      if (!mounted) return;
      setState(() {
        _students = students;
        _selectedStudentId = selectedId;
        _card = card;
        _termLabel = termLabel;
        _loading = false;
      });
    } catch (e) {
      if (!mounted) return;
      setState(() {
        _error = toApiError(e);
        _loading = false;
      });
    }
  }

  Future<void> _selectStudent(String? studentId) async {
    if (studentId == null) return;
    setState(() => _selectedStudentId = studentId);
    await _load();
  }

  @override
  Widget build(BuildContext context) {
    final card = _card;
    return Scaffold(
      appBar: AppBar(
        title: Text(
          _termLabel == null ? 'Result' : 'Result · $_termLabel',
        ),
      ),
      body: _loading
          ? ScreenStates.loading()
          : _error != null
              ? ScreenStates.error(_error!, onRetry: _load)
              : _students.isEmpty
                  ? ScreenStates.empty(
                      title: 'No students linked',
                      body:
                          'No student record is visible to this account yet.',
                    )
                  : RefreshIndicator(
                      onRefresh: _load,
                      child: ListView(
                        padding: const EdgeInsets.only(bottom: 16),
                        children: [
                          StudentPicker(
                            students: _students,
                            selectedId: _selectedStudentId,
                            onSelected: _selectStudent,
                          ),
                          if (card == null)
                            ScreenStates.empty(
                              title: 'No published results yet',
                              body:
                                  'Only published assessments appear here. Nothing has been published for ${_termLabel ?? 'this term'} yet.',
                            )
                          else
                            Padding(
                              padding: const EdgeInsets.all(16),
                              child: Card(
                                child: Padding(
                                  padding: const EdgeInsets.all(16),
                                  child: Column(
                                    crossAxisAlignment:
                                        CrossAxisAlignment.start,
                                    children: [
                                      Text(
                                        'Report card',
                                        style: Theme.of(
                                          context,
                                        ).textTheme.titleMedium,
                                      ),
                                      const SizedBox(height: 8),
                                      Text(
                                        card.overallPercentage == null
                                            ? 'No published marks yet'
                                            : '${card.overallPercentage!.toStringAsFixed(1)}%'
                                                '${card.overallGrade == null ? '' : ' · Grade ${card.overallGrade}'}'
                                                '${card.rank == null ? '' : ' · Rank ${card.rank}'}',
                                        style: Theme.of(
                                          context,
                                        ).textTheme.headlineSmall,
                                      ),
                                      const SizedBox(height: 12),
                                      for (final mark in card.assessments)
                                        ListTile(
                                          contentPadding: EdgeInsets.zero,
                                          title: Text(mark.assessmentId),
                                          subtitle: Text(
                                            mark.absent
                                                ? 'Absent'
                                                : 'Marks: ${mark.marks?.toString() ?? '—'}',
                                          ),
                                          trailing: mark.grade == null
                                              ? null
                                              : Text(mark.grade!),
                                        ),
                                    ],
                                  ),
                                ),
                              ),
                            ),
                        ],
                      ),
                    ),
    );
  }
}
