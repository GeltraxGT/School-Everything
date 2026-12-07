import 'package:flutter/material.dart';

import '../../core/errors/api_error.dart';
import '../../core/models/models.dart';
import '../../core/network/api_client.dart';
import '../home/screen_states.dart';
import '../home/section_placeholder.dart';
import 'academic_repository.dart';
import 'student_picker.dart';

/// Family results page: report card for one student in one term,
/// plus the transcript for the academic year. Only published
/// assessments appear — the server never exposes unpublished marks
/// here. Absent marks are null, never zero (ADR-012).
class ResultsPage extends StatefulWidget {
  const ResultsPage({super.key, required this.apiClient});

  final ApiClient apiClient;

  @override
  State<ResultsPage> createState() => _ResultsPageState();
}

class _ResultsPageState extends State<ResultsPage> {
  late final AcademicRepository _repo;
  List<StudentRecord> _students = const [];
  String? _selectedStudentId;
  List<TermItem> _terms = const [];
  String? _selectedTermId;
  List<ReportCard> _reportCards = const [];
  Transcript? _transcript;
  ApiError? _error;
  bool _loading = true;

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
      final students = await _repo.fetchMyStudents();
      final selectedId = students.isEmpty
          ? null
          : (_selectedStudentId != null &&
                      students.any((s) => s.id == _selectedStudentId)
                  ? _selectedStudentId
                  : students.first.id);
      List<TermItem> terms = const [];
      String? termId;
      List<ReportCard> cards = const [];
      Transcript? transcript;
      if (selectedId != null) {
        final student = students.firstWhere((s) => s.id == selectedId);
        if (student.academicYearId != null) {
          terms = await _repo.fetchTerms(student.academicYearId!);
          termId = terms
              .where((t) => t.isActive)
              .firstOrNull
              ?.id ??
              (terms.isEmpty ? null : terms.first.id);
          if (termId != null) {
            cards = await _repo.fetchReportCards(
              studentId: selectedId,
              termId: termId,
            );
          }
        }
        transcript = await _repo.fetchTranscript(selectedId);
      }
      if (!mounted) return;
      setState(() {
        _students = students;
        _selectedStudentId = selectedId;
        _terms = terms;
        _selectedTermId = termId;
        _reportCards = cards;
        _transcript = transcript;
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

  Future<void> _selectTerm(String? termId) async {
    if (termId == null || _selectedStudentId == null) return;
    setState(() {
      _selectedTermId = termId;
      _loading = true;
    });
    try {
      final cards = await _repo.fetchReportCards(
        studentId: _selectedStudentId!,
        termId: termId,
      );
      if (!mounted) return;
      setState(() {
        _reportCards = cards;
        _loading = false;
      });
    } on ApiError catch (e) {
      if (!mounted) return;
      setState(() {
        _error = e;
        _loading = false;
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    if (_loading && _students.isEmpty) {
      return ScreenStates.loading();
    }
    if (_error != null && _students.isEmpty) {
      return SectionPlaceholder(
        title: 'Could not load results',
        body: _error!.message,
        state: _error!.code == 'platform.offline'
            ? SectionState.offline
            : SectionState.error,
        onRetry: _load,
      );
    }
    if (_students.isEmpty) {
      return const SectionPlaceholder(
        title: 'No students linked',
        body: 'No student record is visible to this account yet.',
        state: SectionState.empty,
      );
    }
    final card = _reportCards.isEmpty ? null : _reportCards.first;
    return RefreshIndicator(
      onRefresh: _load,
      child: ListView(
        padding: const EdgeInsets.only(bottom: 16),
        children: [
          StudentPicker(
            students: _students,
            selectedId: _selectedStudentId,
            onSelected: (id) {
              if (id == null) return;
              setState(() => _selectedStudentId = id);
              _load();
            },
          ),
          if (_terms.length > 1)
            Padding(
              padding: const EdgeInsets.fromLTRB(16, 8, 16, 4),
              child: DropdownButtonFormField<String>(
                initialValue: _selectedTermId,
                decoration: const InputDecoration(
                  labelText: 'Term',
                  border: OutlineInputBorder(),
                ),
                items: [
                  for (final term in _terms)
                    DropdownMenuItem(
                      value: term.id,
                      child: Text(term.name),
                    ),
                ],
                onChanged: _selectTerm,
              ),
            ),
          if (_error != null)
            Padding(
              padding: const EdgeInsets.all(16),
              child: Text(
                _error!.message,
                style: TextStyle(
                  color: Theme.of(context).colorScheme.error,
                ),
              ),
            ),
          if (card == null)
            const SectionPlaceholder(
              title: 'No published results yet',
              body: 'Only published assessments appear here. Nothing '
                  'has been published for this term yet.',
              state: SectionState.empty,
            )
          else
            Padding(
              padding: const EdgeInsets.all(16),
              child: Card(
                child: Padding(
                  padding: const EdgeInsets.all(16),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        'Report card',
                        style: Theme.of(context).textTheme.titleMedium,
                      ),
                      const SizedBox(height: 8),
                      Text(
                        card.overallPercentage == null
                            ? 'No published marks yet'
                            : '${card.overallPercentage!.toStringAsFixed(1)}%'
                                '${card.overallGrade == null ? '' : ' · Grade ${card.overallGrade}'}'
                                '${card.rank == null ? '' : ' · Rank ${card.rank}'}',
                        style: Theme.of(context).textTheme.headlineSmall,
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
          if (_transcript != null && _transcript!.assessments.isNotEmpty)
            Padding(
              padding: const EdgeInsets.symmetric(horizontal: 16),
              child: Card(
                child: Padding(
                  padding: const EdgeInsets.all(16),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        'Transcript',
                        style: Theme.of(context).textTheme.titleMedium,
                      ),
                      const SizedBox(height: 8),
                      Text(
                        _transcript!.overallPercentage == null
                            ? 'No published marks yet'
                            : '${_transcript!.overallPercentage!.toStringAsFixed(1)}%'
                                '${_transcript!.overallGrade == null ? '' : ' · Grade ${_transcript!.overallGrade}'}',
                      ),
                      const SizedBox(height: 8),
                      for (final entry in _transcript!.assessments)
                        ListTile(
                          contentPadding: EdgeInsets.zero,
                          title: Text(entry.title),
                          subtitle: Text(
                            entry.absent
                                ? 'Absent'
                                : '${entry.marks?.toString() ?? '—'} / ${entry.maxMarks}',
                          ),
                          trailing: entry.grade == null
                              ? null
                              : Text(entry.grade!),
                        ),
                    ],
                  ),
                ),
              ),
            ),
        ],
      ),
    );
  }
}
