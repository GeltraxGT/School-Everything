import '../../core/ui/pickers.dart';
import '../../core/format/dates.dart';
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

/// Hostel flows (openapi v0.4.0-phase4): applications with
/// warden/parent approval states, room and bed status, out-passes,
/// visitors, and the mess menu with meal attendance.
///
/// The student list comes from `GET /api/v1/students` (parents see
/// only linked children). Each section loads independently: a 403
/// on one section renders the server's reason in that section and
/// never blanks the others. Approval actions (warden decide,
/// visitor check-in/out, out-pass return) call the server and let
/// it decide who may act; a 403 there shows the reason in a
/// SnackBar instead of pretending the action worked.
class HostelPage extends StatefulWidget {
  const HostelPage({super.key, required this.apiClient, this.initialChildId});

  final ApiClient apiClient;
  final String? initialChildId;

  @override
  State<HostelPage> createState() => _HostelPageState();
}

class _HostelPageState extends State<HostelPage>
    with SingleTickerProviderStateMixin {
  late final CampusRepository _repo;
  late final AcademicRepository _academics;
  late final TabController _tabs;

  List<StudentRecord> _students = const [];
  late String? _selectedStudentId = widget.initialChildId;
  List<AcademicYear> _years = const [];
  List<HostelBuilding> _buildings = const [];
  List<HostelApplication> _applications = const [];
  List<HostelAllocation> _allocations = const [];
  List<HostelOutPass> _outPasses = const [];
  List<HostelVisitor> _visitors = const [];
  List<HostelMessMenu> _menus = const [];
  List<HostelMealAttendance> _mealAttendance = const [];
  HostelRoom? _room;
  List<HostelBed> _beds = const [];

  final Map<String, ApiError> _sectionErrors = {};
  bool _loading = true;
  bool _submitting = false;

  static const _sections = [
    'Apply',
    'My room',
    'Out-passes',
    'Visitors',
    'Mess',
  ];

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
      return;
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
      return;
    }
    if (!mounted) return;
    setState(() => _loading = false);
  }

  Future<void> _loadSections() async {
    // One guard per request, in list order: Future.wait issues each
    // guard's request synchronously in order, so the request order
    // here is the order the server sees them. Chaining a second
    // request inside a guard (for example menus then attendance)
    // would issue it after the later guards and scramble ordering.
    await Future.wait([
      _guard('applications', () async {
        _applications = await _repo.fetchApplications();
      }),
      _guard('allocations', () async {
        _allocations = await _repo.fetchAllocations();
      }),
      _guard('out-passes', () async {
        _outPasses = await _repo.fetchOutPasses();
      }),
      _guard('visitors', () async {
        _visitors = await _repo.fetchVisitors();
      }),
      _guard('mess', () async {
        _menus = await _repo.fetchMessMenus();
      }),
      _guard('mess', () async {
        _mealAttendance = await _repo.fetchMealAttendance();
      }),
      _guard('reference', () async {
        _years = await _repo.fetchAcademicYears();
      }),
      _guard('reference', () async {
        _buildings = await _repo.fetchBuildings();
      }),
    ]);
    if (!mounted) return;
    setState(() {});
    // Room detail for the selected student's active allocation.
    final active = _activeAllocation;
    if (active != null) {
      await _guard('room', () async {
        _room = await _repo.fetchRoom(active.roomId);
        _beds = await _repo.fetchRoomBeds(active.roomId);
      });
      if (mounted) setState(() {});
    }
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

  HostelAllocation? get _activeAllocation {
    final id = _studentId;
    if (id == null) return null;
    for (final a in _allocations) {
      if (a.studentId == id && a.isActive) return a;
    }
    return null;
  }

  List<T> _forStudent<T>(List<T> items, String Function(T) studentIdOf) {
    final id = _studentId;
    if (id == null) return items;
    final mine = items.where((i) => studentIdOf(i) == id).toList();
    return mine.isEmpty ? items : mine;
  }

  Future<void> _selectStudent(String? studentId) async {
    if (studentId == null) return;
    setState(() {
      _selectedStudentId = studentId;
      _room = null;
      _beds = const [];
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

  @override
  Widget build(BuildContext context) {
    if (_loading && _students.isEmpty) {
      return ScreenStates.loading();
    }
    final studentError = _sectionErrors['students'];
    if (studentError != null && _students.isEmpty) {
      return ScreenStates.error(
        studentError,
        title: 'Could not load hostel',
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
              _applicationsSection(),
              _roomSection(),
              _outPassesSection(),
              _visitorsSection(),
              _messSection(),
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

  // ---- applications ----

  Widget _applicationsSection() {
    if (_sectionErrors.containsKey('applications')) {
      return _sectionError('applications', 'applications');
    }
    final items = _forStudent(_applications, (a) => a.studentId);
    return RefreshIndicator(
      onRefresh: _load,
      child: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          FilledButton.icon(
            onPressed: _submitting ? null : _showApplyDialog,
            icon: const Icon(CupertinoIcons.add),
            label: const Text('Apply for a hostel'),
          ),
          const SizedBox(height: 16),
          if (items.isEmpty)
            const SectionPlaceholder(
              title: 'No hostel applications',
              body: 'No application has been submitted for this student yet.',
              state: SectionState.empty,
            )
          else
            for (final app in items) _applicationCard(app),
        ],
      ),
    );
  }

  Widget _applicationCard(HostelApplication app) {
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
                    'Application ${shortDate(app.createdAt)}',
                    style: cardTitleStyle(context),
                  ),
                ),
                StatusChip(label: app.status, tone: toneForStatus(app.status)),
              ],
            ),
            const SizedBox(height: 8),
            DetailRow(
              label: 'Room type',
              value: humanizeStatus(app.preferredRoomType ?? 'Any'),
            ),
            if (app.decisionNote != null)
              DetailRow(label: 'Decision note', value: app.decisionNote!),
            if (app.isWithdrawable) ...[
              const SizedBox(height: 12),
              OutlinedButton(
                onPressed: _submitting
                    ? null
                    : () => _runAction(() => _repo.withdrawApplication(app.id)),
                child: const Text('Withdraw application'),
              ),
            ],
            if (app.isDecidable) ...[
              const SizedBox(height: 12),
              Wrap(
                spacing: 8,
                runSpacing: 8,
                children: [
                  OutlinedButton(
                    onPressed: _submitting
                        ? null
                        : () => _runAction(
                            () => _repo.decideApplication(
                              applicationId: app.id,
                              approve: false,
                            ),
                          ),
                    child: const Text('Reject (warden)'),
                  ),
                  FilledButton(
                    onPressed: _submitting
                        ? null
                        : () => _runAction(
                            () => _repo.decideApplication(
                              applicationId: app.id,
                              approve: true,
                            ),
                          ),
                    child: const Text('Approve (warden)'),
                  ),
                ],
              ),
            ],
          ],
        ),
      ),
    );
  }

  Future<void> _showApplyDialog() async {
    if (_years.isEmpty) {
      _showErrorSnack(
        const ApiError(
          code: 'platform.no_academic_year',
          module: 'platform',
          message: 'No academic year is available to apply for yet.',
        ),
      );
      return;
    }
    String yearId = _years
        .firstWhere((y) => y.isActive, orElse: () => _years.first)
        .id;
    String? buildingId;
    String? roomType;
    final applied = await showDialog<bool>(
      context: context,
      builder: (context) => StatefulBuilder(
        builder: (context, setDialogState) => AlertDialog(
          title: const Text('Apply for a hostel'),
          content: Column(
            mainAxisSize: MainAxisSize.min,
            spacing: 12,
            children: [
              SheetDropdown<String>(
                label: 'Academic year',
                value: yearId,
                options: [for (final y in _years) (y.id, y.name)],
                onChanged: (v) => setDialogState(() => yearId = v),
              ),
              SheetDropdown<String?>(
                label: 'Building (optional)',
                value: buildingId,
                options: [
                  (null, 'Any building'),
                  for (final b in _buildings) (b.id, b.name),
                ],
                onChanged: (v) => setDialogState(() => buildingId = v),
              ),
              SheetDropdown<String?>(
                label: 'Preferred room type (optional)',
                value: roomType,
                options: const [
                  (null, 'Any type'),
                  ('single', 'Single'),
                  ('double', 'Double'),
                  ('triple', 'Triple'),
                  ('dormitory', 'Dormitory'),
                  ('suite', 'Suite'),
                ],
                onChanged: (v) => setDialogState(() => roomType = v),
              ),
            ],
          ),
          actions: [
            TextButton(
              onPressed: () => Navigator.of(context).pop(false),
              child: const Text('Cancel'),
            ),
            FilledButton(
              onPressed: () => Navigator.of(context).pop(true),
              child: const Text('Submit application'),
            ),
          ],
        ),
      ),
    );
    if (applied != true || _studentId == null) return;
    await _runAction(
      () => _repo.createApplication(
        studentId: _studentId!,
        academicYearId: yearId,
        buildingId: buildingId,
        preferredRoomType: roomType,
      ),
    );
  }

  // ---- room ----

  Widget _roomSection() {
    if (_sectionErrors.containsKey('allocations')) {
      return _sectionError('allocations', 'allocations');
    }
    final allocation = _activeAllocation;
    if (allocation == null) {
      return const SectionPlaceholder(
        title: 'No room allocated',
        body:
            'This student has no active hostel allocation. '
            'An approved application leads to an allocation by the warden.',
        state: SectionState.empty,
      );
    }
    if (_sectionErrors.containsKey('room')) {
      return _sectionError('room', 'room status');
    }
    final room = _room;
    final occupied = _beds.where((b) => b.isOccupied).length;
    return RefreshIndicator(
      onRefresh: _load,
      child: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          Card(
            child: Padding(
              padding: const EdgeInsets.all(16),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Row(
                    children: [
                      Expanded(
                        child: Text(
                          room == null
                              ? 'Room ${allocation.roomId}'
                              : 'Room ${room.roomNumber}',
                          style: cardTitleStyle(context),
                        ),
                      ),
                      StatusChip(
                        label: allocation.status,
                        tone: toneForStatus(allocation.status),
                      ),
                    ],
                  ),
                  const SizedBox(height: 8),
                  if (room != null) ...[
                    DetailRow(
                      label: 'Room type',
                      value: humanizeStatus(room.roomType),
                    ),
                    DetailRow(label: 'Capacity', value: '${room.capacity}'),
                    DetailRow(
                      label: 'Room status',
                      value: humanizeStatus(room.status),
                    ),
                  ],
                  DetailRow(
                    label: 'Beds occupied',
                    value: _beds.isEmpty
                        ? 'Loading beds…'
                        : '$occupied of ${_beds.length}',
                  ),
                  if (allocation.checkInAt != null)
                    DetailRow(
                      label: 'Checked in',
                      value: shortDateTime(allocation.checkInAt!),
                    ),
                ],
              ),
            ),
          ),
          if (_beds.isNotEmpty) ...[
            const SizedBox(height: 16),
            Text('Beds', style: sectionTitleStyle(context)),
            const SizedBox(height: 8),
            for (final bed in _beds)
              Card(
                child: ListTile(
                  title: Text(
                    'Bed ${bed.bedNumber}',
                    style: cardTitleStyle(context),
                  ),
                  trailing: StatusChip(
                    label: bed.status,
                    tone: toneForStatus(bed.status),
                  ),
                ),
              ),
          ],
        ],
      ),
    );
  }

  // ---- out-passes ----

  Widget _outPassesSection() {
    if (_sectionErrors.containsKey('out-passes')) {
      return _sectionError('out-passes', 'out-passes');
    }
    final items = _forStudent(_outPasses, (p) => p.studentId);
    final allocation = _activeAllocation;
    return RefreshIndicator(
      onRefresh: _load,
      child: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          FilledButton.icon(
            onPressed: (_submitting || allocation == null)
                ? null
                : _showOutPassDialog,
            icon: const Icon(CupertinoIcons.add),
            label: const Text('Request an out-pass'),
          ),
          if (allocation == null)
            const Padding(
              padding: EdgeInsets.only(top: 8),
              child: Text('An out-pass needs an active allocation first.'),
            ),
          const SizedBox(height: 16),
          if (items.isEmpty)
            const SectionPlaceholder(
              title: 'No out-passes',
              body: 'No out-pass has been requested for this student yet.',
              state: SectionState.empty,
            )
          else
            for (final pass in items) _outPassCard(pass),
        ],
      ),
    );
  }

  Widget _outPassCard(HostelOutPass pass) {
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Expanded(
                  child: Text(pass.reason, style: cardTitleStyle(context)),
                ),
                StatusChip(
                  label: pass.status,
                  tone: toneForStatus(pass.status),
                ),
              ],
            ),
            const SizedBox(height: 8),
            DetailRow(label: 'Leave', value: shortDateTime(pass.leaveAt)),
            DetailRow(
              label: 'Expected return',
              value: shortDateTime(pass.expectedReturnAt),
            ),
            if (pass.actualReturnAt != null)
              DetailRow(
                label: 'Returned',
                value: shortDateTime(pass.actualReturnAt!),
              ),
            if (pass.guardianApproved != null)
              DetailRow(
                label: 'Guardian approved',
                value: pass.guardianApproved! ? 'Yes' : 'No',
              ),
            if (pass.isDecidable || pass.isReturnable) ...[
              const SizedBox(height: 12),
              Wrap(
                spacing: 8,
                runSpacing: 8,
                children: [
                  if (pass.isDecidable) ...[
                    OutlinedButton(
                      onPressed: _submitting
                          ? null
                          : () => _runAction(
                              () => _repo.decideOutPass(
                                outPassId: pass.id,
                                approve: false,
                              ),
                            ),
                      child: const Text('Reject (warden)'),
                    ),
                    FilledButton(
                      onPressed: _submitting
                          ? null
                          : () => _runAction(
                              () => _repo.decideOutPass(
                                outPassId: pass.id,
                                approve: true,
                              ),
                            ),
                      child: const Text('Approve (warden)'),
                    ),
                  ],
                  if (pass.isReturnable)
                    FilledButton(
                      onPressed: _submitting
                          ? null
                          : () => _runAction(
                              () => _repo.confirmOutPassReturn(pass.id),
                            ),
                      child: const Text('Confirm return'),
                    ),
                ],
              ),
            ],
          ],
        ),
      ),
    );
  }

  Future<void> _showOutPassDialog() async {
    final allocation = _activeAllocation;
    if (allocation == null || _studentId == null) return;
    DateTime leaveAt = DateTime.now().add(const Duration(hours: 1));
    DateTime returnAt = DateTime.now().add(const Duration(hours: 5));
    final reasonController = TextEditingController();
    final submitted = await showDialog<bool>(
      context: context,
      builder: (context) => StatefulBuilder(
        builder: (context, setDialogState) => AlertDialog(
          title: const Text('Request an out-pass'),
          content: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              TextField(
                controller: reasonController,
                decoration: const InputDecoration(labelText: 'Reason'),
              ),
              const SizedBox(height: 12),
              ListTile(
                title: const Text('Leave at'),
                subtitle: Text(shortDateTime(leaveAt)),
                onTap: () async {
                  final picked = await pickDateTime(context, leaveAt);
                  if (picked != null) setDialogState(() => leaveAt = picked);
                },
              ),
              ListTile(
                title: const Text('Expected return'),
                subtitle: Text(shortDateTime(returnAt)),
                onTap: () async {
                  final picked = await pickDateTime(context, returnAt);
                  if (picked != null) setDialogState(() => returnAt = picked);
                },
              ),
            ],
          ),
          actions: [
            TextButton(
              onPressed: () => Navigator.of(context).pop(false),
              child: const Text('Cancel'),
            ),
            FilledButton(
              onPressed: () => Navigator.of(context).pop(true),
              child: const Text('Submit request'),
            ),
          ],
        ),
      ),
    );
    if (submitted != true) return;
    final reason = reasonController.text.trim();
    if (reason.isEmpty) {
      _showErrorSnack(
        const ApiError(
          code: 'platform.validation',
          module: 'platform',
          message: 'A reason is required for an out-pass.',
        ),
      );
      return;
    }
    await _runAction(
      () => _repo.createOutPass(
        studentId: _studentId!,
        allocationId: allocation.id,
        leaveAt: leaveAt,
        expectedReturnAt: returnAt,
        reason: reason,
      ),
    );
  }

  // ---- visitors ----

  Widget _visitorsSection() {
    if (_sectionErrors.containsKey('visitors')) {
      return _sectionError('visitors', 'visitors');
    }
    final items = _forStudent(_visitors, (v) => v.studentId);
    return RefreshIndicator(
      onRefresh: _load,
      child: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          FilledButton.icon(
            onPressed: _submitting ? null : _showVisitorDialog,
            icon: const Icon(CupertinoIcons.add),
            label: const Text('Register a visitor'),
          ),
          const SizedBox(height: 16),
          if (items.isEmpty)
            const SectionPlaceholder(
              title: 'No visitors',
              body: 'No visitor has been registered for this student yet.',
              state: SectionState.empty,
            )
          else
            for (final visitor in items) _visitorCard(visitor),
        ],
      ),
    );
  }

  Widget _visitorCard(HostelVisitor visitor) {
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
                    visitor.visitorName,
                    style: cardTitleStyle(context),
                  ),
                ),
                StatusChip(
                  label: visitor.status,
                  tone: toneForStatus(visitor.status),
                ),
              ],
            ),
            const SizedBox(height: 8),
            DetailRow(label: 'Purpose', value: visitor.purpose),
            DetailRow(label: 'Visit date', value: visitor.visitDate),
            if (visitor.relation != null)
              DetailRow(label: 'Relation', value: visitor.relation!),
            if (visitor.visitorPhone != null)
              DetailRow(label: 'Phone', value: visitor.visitorPhone!),
            if (visitor.checkedInAt != null)
              DetailRow(
                label: 'Checked in',
                value: shortDateTime(visitor.checkedInAt!),
              ),
            if (visitor.checkedOutAt != null)
              DetailRow(
                label: 'Checked out',
                value: shortDateTime(visitor.checkedOutAt!),
              ),
            if (visitor.isCheckInable || visitor.isCheckOutable)
              const SizedBox(height: 12),
            Wrap(
              spacing: 8,
              runSpacing: 8,
              children: [
                if (visitor.isCheckInable)
                  FilledButton(
                    onPressed: _submitting
                        ? null
                        : () => _runAction(
                            () => _repo.checkInVisitor(visitor.id),
                          ),
                    child: const Text('Check in'),
                  ),
                if (visitor.isCheckOutable)
                  FilledButton(
                    onPressed: _submitting
                        ? null
                        : () => _runAction(
                            () => _repo.checkOutVisitor(visitor.id),
                          ),
                    child: const Text('Check out'),
                  ),
              ],
            ),
          ],
        ),
      ),
    );
  }

  Future<void> _showVisitorDialog() async {
    if (_studentId == null) return;
    final nameController = TextEditingController();
    final purposeController = TextEditingController();
    final relationController = TextEditingController();
    final phoneController = TextEditingController();
    DateTime visitDate = DateTime.now();
    final submitted = await showDialog<bool>(
      context: context,
      builder: (context) => StatefulBuilder(
        builder: (context, setDialogState) => AlertDialog(
          title: const Text('Register a visitor'),
          content: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              TextField(
                controller: nameController,
                decoration: const InputDecoration(labelText: 'Visitor name'),
              ),
              TextField(
                controller: purposeController,
                decoration: const InputDecoration(labelText: 'Purpose'),
              ),
              TextField(
                controller: relationController,
                decoration: const InputDecoration(
                  labelText: 'Relation (optional)',
                ),
              ),
              TextField(
                controller: phoneController,
                decoration: const InputDecoration(
                  labelText: 'Phone (optional)',
                ),
                keyboardType: TextInputType.phone,
              ),
              ListTile(
                title: const Text('Visit date'),
                subtitle: Text(isoDate(visitDate)),
                onTap: () async {
                  final picked = await showDatePicker(
                    context: context,
                    initialDate: visitDate,
                    firstDate: DateTime.now(),
                    lastDate: DateTime.now().add(const Duration(days: 90)),
                  );
                  if (picked != null) setDialogState(() => visitDate = picked);
                },
              ),
            ],
          ),
          actions: [
            TextButton(
              onPressed: () => Navigator.of(context).pop(false),
              child: const Text('Cancel'),
            ),
            FilledButton(
              onPressed: () => Navigator.of(context).pop(true),
              child: const Text('Register visitor'),
            ),
          ],
        ),
      ),
    );
    if (submitted != true) return;
    final name = nameController.text.trim();
    final purpose = purposeController.text.trim();
    if (name.isEmpty || purpose.isEmpty) {
      _showErrorSnack(
        const ApiError(
          code: 'platform.validation',
          module: 'platform',
          message: 'Visitor name and purpose are required.',
        ),
      );
      return;
    }
    await _runAction(
      () => _repo.registerVisitor(
        studentId: _studentId!,
        visitorName: name,
        purpose: purpose,
        visitDate: isoDate(visitDate),
        relation: relationController.text.trim().isEmpty
            ? null
            : relationController.text.trim(),
        visitorPhone: phoneController.text.trim().isEmpty
            ? null
            : phoneController.text.trim(),
      ),
    );
  }

  // ---- mess ----

  Widget _messSection() {
    if (_sectionErrors.containsKey('mess')) {
      return _sectionError('mess', 'mess menu');
    }
    final today = isoDate(DateTime.now());
    final todays = _menus
        .where((m) => m.menuDate == today && m.published)
        .toList(growable: false);
    return RefreshIndicator(
      onRefresh: _load,
      child: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          if (todays.isEmpty)
            const SectionPlaceholder(
              title: 'No mess menu for today',
              body:
                  'No published menu exists for today yet. '
                  'Menus appear here once the mess publishes them.',
              state: SectionState.empty,
            )
          else
            for (final menu in todays) _menuCard(menu),
        ],
      ),
    );
  }

  Widget _menuCard(HostelMessMenu menu) {
    final record = _mealAttendanceFor(menu.id);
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
                    '${menu.meal[0].toUpperCase()}${menu.meal.substring(1)} — ${formatIsoDate(menu.menuDate)}',
                    style: cardTitleStyle(context),
                  ),
                ),
                if (record != null)
                  StatusChip(
                    label: record.attended ? 'Attended' : 'Missed',
                    tone: record.attended ? ChipTone.good : ChipTone.bad,
                  ),
              ],
            ),
            const SizedBox(height: 8),
            for (final item in menu.items) Text('• $item'),
            const SizedBox(height: 12),
            Wrap(
              spacing: 8,
              runSpacing: 8,
              children: [
                FilledButton(
                  onPressed: (_submitting || _studentId == null)
                      ? null
                      : () => _runAction(
                          () => _repo.markMealAttendance(
                            studentId: _studentId!,
                            menuId: menu.id,
                            meal: menu.meal,
                            attended: true,
                          ),
                        ),
                  child: const Text('Mark attended'),
                ),
                OutlinedButton(
                  onPressed: (_submitting || _studentId == null)
                      ? null
                      : () => _runAction(
                          () => _repo.markMealAttendance(
                            studentId: _studentId!,
                            menuId: menu.id,
                            meal: menu.meal,
                            attended: false,
                          ),
                        ),
                  child: const Text('Mark missed'),
                ),
              ],
            ),
          ],
        ),
      ),
    );
  }

  HostelMealAttendance? _mealAttendanceFor(String menuId) {
    final id = _studentId;
    for (final record in _mealAttendance) {
      if (record.menuId == menuId && (id == null || record.studentId == id)) {
        return record;
      }
    }
    return null;
  }
}
