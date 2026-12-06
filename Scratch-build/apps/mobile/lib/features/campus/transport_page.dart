import 'package:flutter/material.dart';

import '../../core/errors/api_error.dart';
import '../../core/models/campus_models.dart';
import '../../core/models/models.dart';
import '../../core/network/api_client.dart';
import '../academics/academic_repository.dart';
import '../academics/student_picker.dart';
import '../home/section_placeholder.dart';
import 'campus_repository.dart';
import 'campus_widgets.dart';

/// Transport flows (openapi v0.4.0-phase4): the student's route and
/// stop assignment, and the pickup/drop status of the trip.
///
/// Route and stop names are resolved from the route and stop lists:
/// assignments carry ids only. Pickup and drop recording is a trip
/// staff action (transport.trip.manage); the page offers the record
/// buttons and lets the server decide, showing a 403 reason when
/// the account may not record.
class TransportPage extends StatefulWidget {
  const TransportPage({super.key, required this.apiClient});

  final ApiClient apiClient;

  @override
  State<TransportPage> createState() => _TransportPageState();
}

class _TransportPageState extends State<TransportPage> {
  late final CampusRepository _repo;
  late final AcademicRepository _academics;

  List<StudentRecord> _students = const [];
  String? _selectedStudentId;
  List<AcademicYear> _years = const [];
  List<TransportRoute> _routes = const [];
  final Map<String, List<TransportStop>> _stopsByRoute = {};
  List<TransportAssignment> _assignments = const [];

  ApiError? _error;
  bool _loading = true;
  bool _submitting = false;

  @override
  void initState() {
    super.initState();
    _repo = CampusRepository(apiClient: widget.apiClient);
    _academics = AcademicRepository(apiClient: widget.apiClient);
    _load();
  }

  String? get _studentId => _selectedStudentId;

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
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
      final results = await Future.wait([
        _repo.fetchAssignments(),
        _repo.fetchRoutes(),
        _repo.fetchAcademicYears(),
      ]);
      final assignments = results[0] as List<TransportAssignment>;
      final routes = results[1] as List<TransportRoute>;
      final years = results[2] as List<AcademicYear>;
      for (final route in routes) {
        try {
          _stopsByRoute[route.id] = await _repo.fetchRouteStops(route.id);
        } on ApiError {
          _stopsByRoute[route.id] = const [];
        }
      }
      if (!mounted) return;
      setState(() {
        _assignments = assignments;
        _routes = routes;
        _years = years;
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

  Future<void> _selectStudent(String? studentId) async {
    if (studentId == null) return;
    setState(() {
      _selectedStudentId = studentId;
      _loading = true;
    });
    await _load();
  }

  void _showErrorSnack(Object e) {
    final message = e is ApiError ? e.message : e.toString();
    ScaffoldMessenger.of(context).showSnackBar(
      SnackBar(content: Text(message)),
    );
  }

  Future<void> _runAction(Future<void> Function() action) async {
    setState(() => _submitting = true);
    try {
      await action();
      await _load();
    } on ApiError catch (e) {
      _showErrorSnack(e);
    } on TransportException catch (e) {
      _showErrorSnack(e);
    } finally {
      if (mounted) setState(() => _submitting = false);
    }
  }

  List<TransportAssignment> get _mine {
    final id = _studentId;
    if (id == null) return _assignments;
    final mine = _assignments.where((a) => a.studentId == id).toList();
    return mine.isEmpty ? _assignments : mine;
  }

  TransportRoute? _routeFor(String routeId) {
    for (final route in _routes) {
      if (route.id == routeId) return route;
    }
    return null;
  }

  TransportStop? _stopFor(String routeId, String stopId) {
    for (final stop in _stopsByRoute[routeId] ?? const <TransportStop>[]) {
      if (stop.id == stopId) return stop;
    }
    return null;
  }

  @override
  Widget build(BuildContext context) {
    if (_loading && _students.isEmpty) {
      return const Center(child: CircularProgressIndicator());
    }
    if (_error != null && _students.isEmpty) {
      final denied = _error!.statusCode == 403 || _error!.isForbidden;
      return SectionPlaceholder(
        title: denied ? 'Not allowed: transport' : 'Could not load transport',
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
        body: 'No student record is visible to this account yet. '
            'Ask your institution to link a student to this account.',
        state: SectionState.empty,
      );
    }
    final items = _mine;
    return RefreshIndicator(
      onRefresh: _load,
      child: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          StudentPicker(
            students: _students,
            selectedId: _selectedStudentId,
            onSelected: _selectStudent,
          ),
          const SizedBox(height: 12),
          FilledButton.icon(
            onPressed: _submitting ? null : _showRequestDialog,
            icon: const Icon(Icons.add),
            label: const Text('Request a route assignment'),
          ),
          const SizedBox(height: 12),
          if (_error != null)
            Padding(
              padding: const EdgeInsets.only(bottom: 12),
              child: Text(
                _error!.message,
                style: TextStyle(color: Theme.of(context).colorScheme.error),
              ),
            ),
          if (items.isEmpty)
            const SectionPlaceholder(
              title: 'No transport assignment',
              body: 'No route is assigned to this student yet.',
              state: SectionState.empty,
            )
          else
            for (final assignment in items) _assignmentCard(assignment),
        ],
      ),
    );
  }

  Widget _assignmentCard(TransportAssignment assignment) {
    final route = _routeFor(assignment.routeId);
    final stop = _stopFor(assignment.routeId, assignment.stopId);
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
                    route?.displayName ?? 'Route ${assignment.routeId}',
                    style: Theme.of(context).textTheme.titleMedium,
                  ),
                ),
                StatusChip(
                  label: assignment.status,
                  tone: toneForStatus(assignment.status),
                ),
              ],
            ),
            const SizedBox(height: 8),
            if (route != null) ...[
              DetailRow(label: 'From', value: route.startPoint),
              DetailRow(label: 'To', value: route.endPoint),
            ],
            DetailRow(
              label: 'Stop',
              value: stop == null
                  ? 'Stop ${assignment.stopId}'
                  : '${stop.name} (#${stop.sequence})'
                      '${stop.pickupTime == null ? '' : ' at ${stop.pickupTime}'}',
            ),
            DetailRow(label: 'Pickup', value: assignment.pickupStatus),
            DetailRow(label: 'Drop', value: assignment.dropStatus),
            if (assignment.isActive) ...[
              const SizedBox(height: 8),
              Wrap(
                spacing: 8,
                children: [
                  if (assignment.pickupPending)
                    FilledButton(
                      onPressed: _submitting
                          ? null
                          : () => _runAction(
                                () => _repo.recordPickup(
                                  assignmentId: assignment.id,
                                  status: 'picked_up',
                                  recordedAt: DateTime.now(),
                                ),
                              ),
                      child: const Text('Record pickup'),
                    ),
                  if (assignment.dropPending)
                    FilledButton(
                      onPressed: _submitting
                          ? null
                          : () => _runAction(
                                () => _repo.recordDrop(
                                  assignmentId: assignment.id,
                                  status: 'dropped',
                                  recordedAt: DateTime.now(),
                                ),
                              ),
                      child: const Text('Record drop'),
                    ),
                  TextButton(
                    onPressed: _submitting
                        ? null
                        : () => _runAction(
                              () => _repo.cancelAssignment(assignment.id),
                            ),
                    child: const Text('Cancel assignment'),
                  ),
                ],
              ),
            ],
          ],
        ),
      ),
    );
  }

  Future<void> _showRequestDialog() async {
    if (_studentId == null) return;
    if (_years.isEmpty || _routes.isEmpty) {
      _showErrorSnack(
        const ApiError(
          code: 'platform.no_route',
          module: 'platform',
          message: 'No academic year or route is available to request yet.',
        ),
      );
      return;
    }
    String yearId =
        _years.firstWhere((y) => y.isActive, orElse: () => _years.first).id;
    String routeId = _routes.first.id;
    String? stopId;
    final submitted = await showDialog<bool>(
      context: context,
      builder: (context) => StatefulBuilder(
        builder: (context, setDialogState) {
          final stops = _stopsByRoute[routeId] ?? const <TransportStop>[];
          return AlertDialog(
            title: const Text('Request a route assignment'),
            content: Column(
              mainAxisSize: MainAxisSize.min,
              children: [
                DropdownButtonFormField<String>(
                  initialValue: yearId,
                  decoration:
                      const InputDecoration(labelText: 'Academic year'),
                  items: [
                    for (final y in _years)
                      DropdownMenuItem(value: y.id, child: Text(y.name)),
                  ],
                  onChanged: (v) {
                    if (v != null) setDialogState(() => yearId = v);
                  },
                ),
                DropdownButtonFormField<String>(
                  initialValue: routeId,
                  decoration: const InputDecoration(labelText: 'Route'),
                  items: [
                    for (final r in _routes)
                      DropdownMenuItem(
                        value: r.id,
                        child: Text(r.displayName),
                      ),
                  ],
                  onChanged: (v) {
                    if (v != null) {
                      setDialogState(() {
                        routeId = v;
                        stopId = null;
                      });
                    }
                  },
                ),
                DropdownButtonFormField<String>(
                  initialValue: stopId,
                  decoration: const InputDecoration(labelText: 'Stop'),
                  items: [
                    for (final s in stops)
                      DropdownMenuItem(value: s.id, child: Text(s.name)),
                  ],
                  onChanged: (v) => setDialogState(() => stopId = v),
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
                child: const Text('Request assignment'),
              ),
            ],
          );
        },
      ),
    );
    if (submitted != true || stopId == null) return;
    await _runAction(
      () => _repo.createAssignment(
        studentId: _studentId!,
        academicYearId: yearId,
        routeId: routeId,
        stopId: stopId!,
      ),
    );
  }
}
