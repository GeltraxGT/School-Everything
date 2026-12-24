import 'package:flutter/cupertino.dart' show CupertinoIcons;
import 'package:flutter/material.dart';

import '../../core/errors/api_error.dart';
import '../../core/models/campus_models.dart';
import '../../core/models/models.dart';
import '../../core/network/api_client.dart';
import '../academics/academic_repository.dart';
import '../academics/student_picker.dart';
import '../home/section_placeholder.dart';
import '../home/screen_states.dart';
import 'campus_repository.dart';
import 'campus_widgets.dart';

/// Library flows (openapi v0.4.0-phase4): catalogue search,
/// issue/return status, reservations, overdue loans, and fines.
///
/// Search is client-side: the contract has no server-side search
/// query on the catalogue, so the page filters the fetched page by
/// title, author, and ISBN. Loans are the issue record: an active
/// loan is an issued book, and return/renew act on it. Fines show
/// the real amount and status; a fine charged onto an invoice is
/// paid from the Fees tab (openapi v0.5.0-phase5), and no pay
/// action lives on this page.
class LibraryPage extends StatefulWidget {
  const LibraryPage({super.key, required this.apiClient, this.initialChildId});

  final ApiClient apiClient;
  final String? initialChildId;

  @override
  State<LibraryPage> createState() => _LibraryPageState();
}

class _LibraryPageState extends State<LibraryPage>
    with SingleTickerProviderStateMixin {
  late final CampusRepository _repo;
  late final AcademicRepository _academics;
  late final TabController _tabs;
  final TextEditingController _searchController = TextEditingController();

  List<StudentRecord> _students = const [];
  late String? _selectedStudentId = widget.initialChildId;
  List<LibraryCatalogueItem> _catalogue = const [];
  List<LibraryLoan> _loans = const [];
  List<LibraryLoan> _overdue = const [];
  List<LibraryReservation> _reservations = const [];
  List<LibraryFine> _fines = const [];

  final Map<String, ApiError> _sectionErrors = {};
  bool _loading = true;
  bool _submitting = false;
  String _query = '';

  static const _sections = ['Catalogue', 'My loans', 'Reservations', 'Fines'];

  @override
  void initState() {
    super.initState();
    _repo = CampusRepository(apiClient: widget.apiClient);
    _academics = AcademicRepository(apiClient: widget.apiClient);
    _tabs = TabController(length: _sections.length, vsync: this);
    _load();
  }

  @override
  void dispose() {
    _tabs.dispose();
    _searchController.dispose();
    super.dispose();
  }

  String? get _studentId => _selectedStudentId;

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _sectionErrors.clear();
    });
    try {
      final students = await _academics.fetchMyStudents();
      final selectedId = students.isEmpty
          ? null
          : (_selectedStudentId != null &&
                    students.any((s) => s.id == _selectedStudentId)
                ? _selectedStudentId
                : students.first.id);
      if (!mounted) return;
      setState(() {
        _students = students;
        _selectedStudentId = selectedId;
      });
      await _loadSections();
    } on ApiError catch (e) {
      if (!mounted) return;
      setState(() {
        _sectionErrors['students'] = e;
        _loading = false;
      });
    } on TransportException catch (e) {
      if (!mounted) return;
      setState(() {
        _sectionErrors['students'] = ApiError(
          code: 'platform.offline',
          module: 'platform',
          message: e.message,
        );
        _loading = false;
      });
    }
    if (mounted) setState(() => _loading = false);
  }

  Future<void> _loadSections() async {
    // One guard per request, in list order: Future.wait issues each
    // guard's request synchronously in order. Loans and overdue
    // share the 'loans' section key, so a failure in either shows
    // in the loans tab.
    await Future.wait([
      _guard('catalogue', () async {
        _catalogue = await _repo.fetchCatalogue();
      }),
      _guard('loans', () async {
        _loans = await _repo.fetchLoans();
      }),
      _guard('loans', () async {
        _overdue = await _repo.fetchOverdue();
      }),
      _guard('reservations', () async {
        _reservations = await _repo.fetchReservations();
      }),
      _guard('fines', () async {
        _fines = await _repo.fetchFines();
      }),
    ]);
    if (mounted) setState(() {});
  }

  Future<void> _guard(String key, Future<void> Function() run) async {
    try {
      await run();
      _sectionErrors.remove(key);
    } on ApiError catch (e) {
      _sectionErrors[key] = e;
    } on TransportException catch (e) {
      _sectionErrors[key] = ApiError(
        code: 'platform.offline',
        module: 'platform',
        message: e.message,
      );
    }
  }

  Future<void> _selectStudent(String? studentId) async {
    if (studentId == null) return;
    setState(() {
      _selectedStudentId = studentId;
      _loading = true;
    });
    await _loadSections();
    if (mounted) setState(() => _loading = false);
  }

  void _showErrorSnack(Object e) {
    final message = e is ApiError ? e.message : e.toString();
    ScaffoldMessenger.of(
      context,
    ).showSnackBar(SnackBar(content: Text(message)));
  }

  Future<void> _runAction(Future<void> Function() action) async {
    setState(() => _submitting = true);
    try {
      await action();
      await _loadSections();
    } on ApiError catch (e) {
      _showErrorSnack(e);
    } on TransportException catch (e) {
      _showErrorSnack(e);
    } finally {
      if (mounted) setState(() => _submitting = false);
    }
  }

  List<T> _forStudent<T>(List<T> items, String Function(T) studentIdOf) {
    final id = _studentId;
    if (id == null) return items;
    final mine = items.where((i) => studentIdOf(i) == id).toList();
    return mine.isEmpty ? items : mine;
  }

  @override
  Widget build(BuildContext context) {
    if (_loading && _students.isEmpty) {
      return ScreenStates.loading();
    }
    final studentError = _sectionErrors['students'];
    if (studentError != null && _students.isEmpty) {
      return ScreenStates.error(
        studentError,
        title: 'Could not load library',
        onRetry: _load,
      );
    }
    if (_students.isEmpty) {
      return ScreenStates.empty(
        title: 'No students linked',
        body:
            'No student record is visible to this account yet. '
            'Ask your institution to link a student to this account.',
      );
    }
    return Column(
      children: [
        StudentPicker(
          students: _students,
          selectedId: _selectedStudentId,
          onSelected: _selectStudent,
        ),
        SizedBox(height: _students.length > 1 ? 8 : 16),
        TabBar(
          controller: _tabs,
          padding: const EdgeInsets.symmetric(horizontal: 16),
          isScrollable: true,
          tabAlignment: TabAlignment.start,
          tabs: [for (final s in _sections) Tab(text: s)],
        ),
        Expanded(
          child: TabBarView(
            controller: _tabs,
            children: [
              _catalogueSection(),
              _loansSection(),
              _reservationsSection(),
              _finesSection(),
            ],
          ),
        ),
      ],
    );
  }

  Widget _sectionError(String key, String title) {
    final error = _sectionErrors[key];
    if (error == null) return const SizedBox.shrink();
    final denied = error.statusCode == 403 || error.isForbidden;
    return SectionPlaceholder(
      title: denied ? 'Not allowed: $title' : 'Could not load $title',
      body: error.message,
      state: error.code == 'platform.offline'
          ? SectionState.offline
          : SectionState.error,
      correlationId: error.correlationId,
      onRetry: _load,
    );
  }

  // ---- catalogue ----

  Widget _catalogueSection() {
    if (_sectionErrors.containsKey('catalogue')) {
      return _sectionError('catalogue', 'catalogue');
    }
    final items = _catalogue
        .where((item) => item.matchesQuery(_query))
        .toList();
    return RefreshIndicator(
      onRefresh: _load,
      child: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          TextField(
            controller: _searchController,
            decoration: const InputDecoration(
              labelText: 'Search by title, author, or ISBN',
              prefixIcon: Icon(CupertinoIcons.search),
            ),
            onChanged: (value) => setState(() => _query = value),
          ),
          const SizedBox(height: 16),
          if (items.isEmpty)
            SectionPlaceholder(
              title: _query.isEmpty
                  ? 'Catalogue is empty'
                  : 'No books match "$_query"',
              body: _query.isEmpty
                  ? 'No catalogue items exist yet.'
                  : 'Try a different title, author, or ISBN.',
              state: SectionState.empty,
            )
          else
            for (final item in items) _catalogueCard(item),
        ],
      ),
    );
  }

  Widget _catalogueCard(LibraryCatalogueItem item) {
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Expanded(
                  child: Text(item.title, style: cardTitleStyle(context)),
                ),
                StatusChip(
                  label: item.isAvailable ? 'Available' : item.status,
                  tone: item.isAvailable ? ChipTone.good : ChipTone.neutral,
                ),
              ],
            ),
            const SizedBox(height: 8),
            if (item.author != null)
              DetailRow(label: 'Author', value: item.author!),
            DetailRow(label: 'Category', value: humanizeStatus(item.category)),
            if (item.isbn != null) DetailRow(label: 'ISBN', value: item.isbn!),
            DetailRow(
              label: 'Copies',
              value: '${item.availableCopies} of ${item.totalCopies} available',
            ),
            const SizedBox(height: 12),
            OutlinedButton(
              onPressed: (_submitting || _studentId == null)
                  ? null
                  : () => _runAction(
                      () => _repo.createReservation(
                        studentId: _studentId!,
                        catalogueItemId: item.id,
                      ),
                    ),
              child: const Text('Reserve this book'),
            ),
          ],
        ),
      ),
    );
  }

  // ---- loans ----

  Widget _loansSection() {
    if (_sectionErrors.containsKey('loans')) {
      return _sectionError('loans', 'loans');
    }
    final items = _forStudent(_loans, (l) => l.studentId);
    final overdueIds = _overdue.map((l) => l.id).toSet();
    return RefreshIndicator(
      onRefresh: _load,
      child: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          if (overdueIds.isNotEmpty)
            Card(
              child: Padding(
                padding: const EdgeInsets.all(16),
                child: Text(
                  '${overdueIds.length} loan${overdueIds.length == 1 ? ' is' : 's are'} overdue. '
                  'Overdue loans may carry fines — see the Fines tab.',
                ),
              ),
            ),
          if (items.isEmpty)
            const SectionPlaceholder(
              title: 'No loans',
              body: 'No book is currently issued to this student.',
              state: SectionState.empty,
            )
          else
            for (final loan in items)
              _loanCard(loan, overdueIds.contains(loan.id)),
        ],
      ),
    );
  }

  Widget _loanCard(LibraryLoan loan, bool overdue) {
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Expanded(
                  child: Text(
                    'Loan due ${shortDate(loan.dueAt)}',
                    style: cardTitleStyle(context),
                  ),
                ),
                StatusChip(
                  label: overdue ? 'overdue' : loan.status,
                  tone: overdue ? ChipTone.bad : toneForStatus(loan.status),
                ),
              ],
            ),
            const SizedBox(height: 8),
            DetailRow(label: 'Issued', value: shortDate(loan.issuedAt)),
            DetailRow(label: 'Renewals', value: '${loan.renewedCount}'),
            if (loan.returnedAt != null)
              DetailRow(label: 'Returned', value: shortDate(loan.returnedAt!)),
            if (loan.isActive) ...[
              const SizedBox(height: 12),
              Wrap(
                spacing: 8,
                runSpacing: 8,
                children: [
                  FilledButton(
                    onPressed: _submitting
                        ? null
                        : () => _runAction(() => _repo.returnLoan(loan.id)),
                    child: const Text('Return book'),
                  ),
                  OutlinedButton(
                    onPressed: _submitting
                        ? null
                        : () => _runAction(
                            () => _repo.renewLoan(
                              loanId: loan.id,
                              dueAt: loan.dueAt.add(const Duration(days: 14)),
                            ),
                          ),
                    child: const Text('Renew 14 days'),
                  ),
                ],
              ),
            ],
          ],
        ),
      ),
    );
  }

  // ---- reservations ----

  Widget _reservationsSection() {
    if (_sectionErrors.containsKey('reservations')) {
      return _sectionError('reservations', 'reservations');
    }
    final items = _forStudent(_reservations, (r) => r.studentId);
    return RefreshIndicator(
      onRefresh: _load,
      child: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          if (items.isEmpty)
            const SectionPlaceholder(
              title: 'No reservations',
              body:
                  'No book is reserved for this student. '
                  'Reserve a book from the Catalogue tab.',
              state: SectionState.empty,
            )
          else
            for (final reservation in items) _reservationCard(reservation),
        ],
      ),
    );
  }

  Widget _reservationCard(LibraryReservation reservation) {
    final title = _catalogue
        .where((item) => item.id == reservation.catalogueItemId)
        .map((item) => item.title)
        .firstOrNull;
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Expanded(
                  child: Text(
                    title ?? 'Reserved book',
                    style: cardTitleStyle(context),
                  ),
                ),
                StatusChip(
                  label: reservation.status,
                  tone: toneForStatus(reservation.status),
                ),
              ],
            ),
            const SizedBox(height: 8),
            DetailRow(
              label: 'Queue position',
              value: '${reservation.queuePosition}',
            ),
            if (reservation.expiresAt != null)
              DetailRow(
                label: 'Expires',
                value: shortDateTime(reservation.expiresAt!),
              ),
            if (reservation.isActive) ...[
              const SizedBox(height: 12),
              OutlinedButton(
                onPressed: _submitting
                    ? null
                    : () => _runAction(
                        () => _repo.cancelReservation(reservation.id),
                      ),
                child: const Text('Cancel reservation'),
              ),
            ],
          ],
        ),
      ),
    );
  }

  // ---- fines ----

  Widget _finesSection() {
    if (_sectionErrors.containsKey('fines')) {
      return _sectionError('fines', 'fines');
    }
    final items = _forStudent(_fines, (f) => f.studentId);
    final unpaid = items.where((f) => f.isUnpaid).toList();
    return RefreshIndicator(
      onRefresh: _load,
      child: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          const Card(
            child: Padding(
              padding: EdgeInsets.all(16),
              child: Text(
                'A fine charged onto an invoice is paid from the '
                'Fees tab, against that invoice. No payment action '
                'is offered here.',
              ),
            ),
          ),
          const SizedBox(height: 8),
          if (items.isEmpty)
            const SectionPlaceholder(
              title: 'No fines',
              body: 'No library fine exists for this student.',
              state: SectionState.empty,
            )
          else ...[
            if (unpaid.isNotEmpty)
              Padding(
                padding: const EdgeInsets.only(bottom: 8),
                child: Text(
                  'Unpaid: ${unpaid.length} fine${unpaid.length == 1 ? '' : 's'}',
                  style: cardTitleStyle(context),
                ),
              ),
            for (final fine in items) _fineCard(fine),
          ],
        ],
      ),
    );
  }

  Widget _fineCard(LibraryFine fine) {
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Expanded(
                  child: Text(
                    '${fine.currency} ${fine.amount.toStringAsFixed(2)}',
                    style: cardTitleStyle(context),
                  ),
                ),
                StatusChip(
                  label: fine.status,
                  tone: toneForStatus(fine.status),
                ),
              ],
            ),
            const SizedBox(height: 8),
            DetailRow(label: 'Reason', value: humanizeStatus(fine.reason)),
            DetailRow(label: 'Recorded', value: shortDate(fine.createdAt)),
          ],
        ),
      ),
    );
  }
}
