import 'package:flutter/material.dart';

import '../../core/ui/ui.dart';
import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';

import '../../core/errors/api_error.dart';
import '../../core/models/models.dart';
import '../../core/network/api_client.dart';
import '../home/screen_states.dart';
import 'academic_repository.dart';
import 'student_picker.dart';

/// Family results page: report card for one student in one term,
/// plus the transcript for the academic year. Only published
/// assessments appear — the server never exposes unpublished marks
/// here. Absent marks are null, never zero (ADR-012).
class ResultsPage extends StatefulWidget {
  const ResultsPage({super.key, required this.apiClient, this.initialChildId});

  final ApiClient apiClient;

  /// The child picked on Home, so both screens talk about the same one.
  final String? initialChildId;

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
    _selectedStudentId = widget.initialChildId;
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
          termId =
              terms.where((t) => t.isActive).firstOrNull?.id ??
              (terms.isEmpty ? null : terms.first.id);
          if (termId != null) {
            cards = await _repo.fetchReportCards(
              studentId: selectedId,
              termId: termId,
            );
          }
          try {
            transcript = await _repo.fetchTranscript(
              studentId: selectedId,
              academicYearId: student.academicYearId!,
            );
          } catch (_) {
            // The report card still shows without the transcript.
          }
        }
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
      return ScreenStates.error(
        _error!,
        title: 'Could not load results',
        onRetry: _load,
      );
    }
    if (_students.isEmpty) {
      return ScreenStates.empty(
        title: 'No students linked',
        body: 'No student record is visible to this account yet.',
      );
    }
    final card = _reportCards.isEmpty ? null : _reportCards.first;
    return RefreshIndicator(
      onRefresh: _load,
      child: ListView(
        padding: const EdgeInsets.only(bottom: SchoolSpacing.xl),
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
              padding: EdgeInsets.fromLTRB(
                16,
                _students.length > 1 ? 8 : 16,
                16,
                0,
              ),
              child: SheetDropdown<String>(
                label: 'Term',
                value: _selectedTermId,
                options: [for (final term in _terms) (term.id, term.name)],
                onChanged: _selectTerm,
              ),
            ),
          if (_error != null)
            Padding(
              padding: const EdgeInsets.all(SchoolSpacing.lg),
              child: Text(
                _error!.message,
                style: TextStyle(color: Theme.of(context).colorScheme.error),
              ),
            ),
          if (card == null)
            ScreenStates.empty(
              title: 'No published results yet',
              body:
                  'Only published assessments appear here. Nothing '
                  'has been published for this term yet.',
            )
          else
            Padding(
              padding: EdgeInsets.fromLTRB(
                SchoolSpacing.lg,
                _students.length > 1 || _terms.length > 1
                    ? SchoolSpacing.sm
                    : SchoolSpacing.lg,
                SchoolSpacing.lg,
                0,
              ),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  HeroPromoCard(
                    eyebrow: [
                      'Report card',
                      if (card.overallGrade != null)
                        'Grade ${card.overallGrade}',
                      if (card.rank != null) 'Rank ${card.rank}',
                    ].join(' · '),
                    headline: card.overallPercentage == null
                        ? 'No published marks yet'
                        : '${formatMarks(card.overallPercentage!)}%',
                  ),
                  const SizedBox(height: SchoolSpacing.sm),
                  for (final mark in card.assessments)
                    _markRow(
                      title: _transcript.titleOf(mark.assessmentId),
                      grade: mark.grade,
                      mark: reportMarkText(mark, _transcript),
                    ),
                ],
              ),
            ),
          if (_transcript != null && _transcript!.assessments.isNotEmpty)
            Padding(
              padding: EdgeInsets.fromLTRB(
                SchoolSpacing.lg,
                SchoolSpacing.lg,
                SchoolSpacing.lg,
                0,
              ),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  Padding(
                    padding: EdgeInsets.only(bottom: SchoolSpacing.sm),
                    child: Text(
                      _transcript!.overallPercentage == null
                          ? 'Transcript'
                          : 'Transcript · '
                                '${formatMarks(_transcript!.overallPercentage!)}%'
                                '${_transcript!.overallGrade == null ? '' : ' · Grade ${_transcript!.overallGrade}'}',
                      style: SchoolType.headline.copyWith(
                        fontSize: 18,
                        fontWeight: FontWeight.w600,
                        letterSpacing: 0,
                        color: schoolColorsOf(context).textTextPrimary,
                      ),
                    ),
                  ),
                  for (final entry in _transcript!.assessments)
                    _markRow(
                      title: entry.title,
                      grade: entry.grade,
                      mark: entry.absent
                          ? 'Absent'
                          : '${entry.marks == null ? '—' : formatMarks(entry.marks!)}'
                                ' / ${formatMarks(entry.maxMarks)}',
                    ),
                ],
              ),
            ),
        ],
      ),
    );
  }

  /// One assessment: name and grade on the left, mark on the right.
  Widget _markRow({
    required String title,
    required String? grade,
    required String mark,
  }) {
    final colors = schoolColorsOf(context);
    return Card(
      child: ListTile(
        minTileHeight: 56,
        title: Text(title),
        subtitle: grade == null ? null : Text(grade),
        trailing: Text(
          mark,
          style: SchoolType.body.copyWith(
            color: colors.textTextPrimary,
            fontWeight: FontWeight.w600,
          ),
        ),
      ),
    );
  }
}
