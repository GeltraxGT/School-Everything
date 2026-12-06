import 'package:flutter/material.dart';

import '../../core/errors/api_error.dart';
import '../../core/models/campus_models.dart';
import '../../core/network/api_client.dart';
import '../home/section_placeholder.dart';
import 'campus_repository.dart';
import 'campus_widgets.dart';

/// Facilities flows (openapi v0.4.0-phase4): room and lab bookings
/// with the approval lifecycle, and maintenance requests.
///
/// The contract has an approve endpoint for bookings and no reject
/// endpoint: a booking that cannot be approved is cancelled
/// instead, and the page says so on the cancel action. Maintenance
/// resolve is a staff action; the server decides who may resolve.
class FacilitiesPage extends StatefulWidget {
  const FacilitiesPage({super.key, required this.apiClient});

  final ApiClient apiClient;

  @override
  State<FacilitiesPage> createState() => _FacilitiesPageState();
}

class _FacilitiesPageState extends State<FacilitiesPage>
    with SingleTickerProviderStateMixin {
  late final CampusRepository _repo;
  late final TabController _tabs;

  List<Facility> _facilities = const [];
  List<FacilityBooking> _bookings = const [];
  List<FacilityMaintenanceRequest> _maintenance = const [];
  final Map<String, List<FacilityRoom>> _roomsByFacility = {};

  final Map<String, ApiError> _sectionErrors = {};
  bool _loading = true;
  bool _submitting = false;
  String? _roomsFacilityId;

  static const _sections = ['Bookings', 'Maintenance', 'Rooms'];

  @override
  void initState() {
    super.initState();
    _repo = CampusRepository(apiClient: widget.apiClient);
    _tabs = TabController(length: _sections.length, vsync: this);
    _load();
  }

  @override
  void dispose() {
    _tabs.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _sectionErrors.clear();
    });
    await Future.wait([
      _guard('facilities', () async {
        _facilities = await _repo.fetchFacilities();
      }),
      _guard('bookings', () async {
        _bookings = await _repo.fetchBookings();
      }),
      _guard('maintenance', () async {
        _maintenance = await _repo.fetchMaintenance();
      }),
    ]);
    if (!mounted) return;
    setState(() => _loading = false);
    if (_facilities.isNotEmpty) {
      final first = _facilities.first.id;
      _roomsFacilityId ??= first;
      await _loadRooms(first);
    }
  }

  Future<void> _loadRooms(String facilityId) async {
    await _guard('rooms', () async {
      _roomsByFacility[facilityId] = await _repo.fetchFacilityRooms(facilityId);
    });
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

  String _facilityName(String facilityId) {
    for (final facility in _facilities) {
      if (facility.id == facilityId) return facility.name;
    }
    return 'Facility $facilityId';
  }

  String _roomName(String? roomId) {
    if (roomId == null) return 'Any room';
    for (final rooms in _roomsByFacility.values) {
      for (final room in rooms) {
        if (room.id == roomId) return room.name;
      }
    }
    return 'Room $roomId';
  }

  @override
  Widget build(BuildContext context) {
    if (_loading) {
      return const Center(child: CircularProgressIndicator());
    }
    return Column(
      children: [
        TabBar(
          controller: _tabs,
          tabs: [for (final s in _sections) Tab(text: s)],
        ),
        Expanded(
          child: TabBarView(
            controller: _tabs,
            children: [
              _bookingsSection(),
              _maintenanceSection(),
              _roomsSection(),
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
      onRetry: _load,
    );
  }

  // ---- bookings ----

  Widget _bookingsSection() {
    if (_sectionErrors.containsKey('bookings')) {
      return _sectionError('bookings', 'bookings');
    }
    return RefreshIndicator(
      onRefresh: _load,
      child: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          FilledButton.icon(
            onPressed: _submitting ? null : _showBookingDialog,
            icon: const Icon(Icons.add),
            label: const Text('Book a room or lab'),
          ),
          const SizedBox(height: 12),
          if (_bookings.isEmpty)
            const SectionPlaceholder(
              title: 'No bookings',
              body: 'No facility booking exists yet.',
              state: SectionState.empty,
            )
          else
            for (final booking in _bookings) _bookingCard(booking),
        ],
      ),
    );
  }

  Widget _bookingCard(FacilityBooking booking) {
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
                    booking.purpose,
                    style: Theme.of(context).textTheme.titleMedium,
                  ),
                ),
                StatusChip(
                  label: booking.status,
                  tone: toneForStatus(booking.status),
                ),
              ],
            ),
            const SizedBox(height: 8),
            DetailRow(label: 'Facility', value: _facilityName(booking.facilityId)),
            DetailRow(label: 'Room', value: _roomName(booking.roomId)),
            DetailRow(label: 'Starts', value: shortDateTime(booking.startsAt)),
            DetailRow(label: 'Ends', value: shortDateTime(booking.endsAt)),
            const SizedBox(height: 8),
            Wrap(
              spacing: 8,
              children: [
                if (booking.isDecidable)
                  TextButton(
                    onPressed: _submitting
                        ? null
                        : () => _runAction(
                              () => _repo.approveBooking(bookingId: booking.id),
                            ),
                    child: const Text('Approve (staff)'),
                  ),
                if (booking.isCancellable)
                  TextButton(
                    onPressed: _submitting
                        ? null
                        : () => _runAction(
                              () => _repo.cancelBooking(booking.id),
                            ),
                    child: const Text('Cancel booking'),
                  ),
              ],
            ),
          ],
        ),
      ),
    );
  }

  Future<void> _showBookingDialog() async {
    if (_facilities.isEmpty) {
      _showErrorSnack(
        const ApiError(
          code: 'platform.no_facility',
          module: 'platform',
          message: 'No facility is available to book yet.',
        ),
      );
      return;
    }
    String facilityId = _facilities.first.id;
    String? roomId;
    DateTime startsAt = DateTime.now().add(const Duration(hours: 1));
    DateTime endsAt = DateTime.now().add(const Duration(hours: 2));
    final purposeController = TextEditingController();
    final submitted = await showDialog<bool>(
      context: context,
      builder: (context) => StatefulBuilder(
        builder: (context, setDialogState) {
          final rooms = _roomsByFacility[facilityId] ?? const <FacilityRoom>[];
          return AlertDialog(
            title: const Text('Book a room or lab'),
            content: Column(
              mainAxisSize: MainAxisSize.min,
              children: [
                DropdownButtonFormField<String>(
                  initialValue: facilityId,
                  decoration: const InputDecoration(labelText: 'Facility'),
                  items: [
                    for (final f in _facilities)
                      DropdownMenuItem(value: f.id, child: Text(f.name)),
                  ],
                  onChanged: (v) async {
                    if (v == null) return;
                    setDialogState(() {
                      facilityId = v;
                      roomId = null;
                    });
                    await _loadRooms(v);
                  },
                ),
                DropdownButtonFormField<String>(
                  initialValue: roomId,
                  decoration: const InputDecoration(
                    labelText: 'Room (optional)',
                  ),
                  items: [
                    const DropdownMenuItem(
                      value: null,
                      child: Text('Any room'),
                    ),
                    for (final r in rooms)
                      DropdownMenuItem(value: r.id, child: Text(r.name)),
                  ],
                  onChanged: (v) => setDialogState(() => roomId = v),
                ),
                TextField(
                  controller: purposeController,
                  decoration: const InputDecoration(labelText: 'Purpose'),
                ),
                ListTile(
                  title: const Text('Starts at'),
                  subtitle: Text(shortDateTime(startsAt)),
                  onTap: () async {
                    final picked = await pickDateTime(context, startsAt);
                    if (picked != null) setDialogState(() => startsAt = picked);
                  },
                ),
                ListTile(
                  title: const Text('Ends at'),
                  subtitle: Text(shortDateTime(endsAt)),
                  onTap: () async {
                    final picked = await pickDateTime(context, endsAt);
                    if (picked != null) setDialogState(() => endsAt = picked);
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
                child: const Text('Request booking'),
              ),
            ],
          );
        },
      ),
    );
    if (submitted != true) return;
    final purpose = purposeController.text.trim();
    if (purpose.isEmpty) {
      _showErrorSnack(
        const ApiError(
          code: 'platform.validation',
          module: 'platform',
          message: 'A purpose is required for a booking.',
        ),
      );
      return;
    }
    await _runAction(
      () => _repo.createBooking(
        facilityId: facilityId,
        startsAt: startsAt,
        endsAt: endsAt,
        purpose: purpose,
        roomId: roomId,
      ),
    );
  }

  // ---- maintenance ----

  Widget _maintenanceSection() {
    if (_sectionErrors.containsKey('maintenance')) {
      return _sectionError('maintenance', 'maintenance requests');
    }
    return RefreshIndicator(
      onRefresh: _load,
      child: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          FilledButton.icon(
            onPressed: _submitting ? null : _showMaintenanceDialog,
            icon: const Icon(Icons.add),
            label: const Text('Report a maintenance issue'),
          ),
          const SizedBox(height: 12),
          if (_maintenance.isEmpty)
            const SectionPlaceholder(
              title: 'No maintenance requests',
              body: 'No maintenance issue has been reported yet.',
              state: SectionState.empty,
            )
          else
            for (final request in _maintenance) _maintenanceCard(request),
        ],
      ),
    );
  }

  Widget _maintenanceCard(FacilityMaintenanceRequest request) {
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
                    request.title,
                    style: Theme.of(context).textTheme.titleMedium,
                  ),
                ),
                StatusChip(
                  label: request.status,
                  tone: toneForStatus(request.status),
                ),
              ],
            ),
            const SizedBox(height: 8),
            DetailRow(label: 'Facility', value: _facilityName(request.facilityId)),
            DetailRow(label: 'Priority', value: request.priority),
            DetailRow(label: 'Details', value: request.description),
            if (request.isOpen) ...[
              const SizedBox(height: 8),
              TextButton(
                onPressed: _submitting
                    ? null
                    : () => _runAction(
                          () => _repo.resolveMaintenance(request.id),
                        ),
                child: const Text('Resolve (staff)'),
              ),
            ],
          ],
        ),
      ),
    );
  }

  Future<void> _showMaintenanceDialog() async {
    if (_facilities.isEmpty) {
      _showErrorSnack(
        const ApiError(
          code: 'platform.no_facility',
          module: 'platform',
          message: 'No facility is available to report against yet.',
        ),
      );
      return;
    }
    String facilityId = _facilities.first.id;
    String priority = 'medium';
    final titleController = TextEditingController();
    final descriptionController = TextEditingController();
    final submitted = await showDialog<bool>(
      context: context,
      builder: (context) => StatefulBuilder(
        builder: (context, setDialogState) => AlertDialog(
          title: const Text('Report a maintenance issue'),
          content: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              DropdownButtonFormField<String>(
                initialValue: facilityId,
                decoration: const InputDecoration(labelText: 'Facility'),
                items: [
                  for (final f in _facilities)
                    DropdownMenuItem(value: f.id, child: Text(f.name)),
                ],
                onChanged: (v) {
                  if (v != null) setDialogState(() => facilityId = v);
                },
              ),
              DropdownButtonFormField<String>(
                initialValue: priority,
                decoration: const InputDecoration(labelText: 'Priority'),
                items: const [
                  DropdownMenuItem(value: 'low', child: Text('Low')),
                  DropdownMenuItem(value: 'medium', child: Text('Medium')),
                  DropdownMenuItem(value: 'high', child: Text('High')),
                  DropdownMenuItem(value: 'urgent', child: Text('Urgent')),
                ],
                onChanged: (v) {
                  if (v != null) setDialogState(() => priority = v);
                },
              ),
              TextField(
                controller: titleController,
                decoration: const InputDecoration(labelText: 'Title'),
              ),
              TextField(
                controller: descriptionController,
                decoration: const InputDecoration(labelText: 'Description'),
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
    final title = titleController.text.trim();
    final description = descriptionController.text.trim();
    if (title.isEmpty || description.isEmpty) {
      _showErrorSnack(
        const ApiError(
          code: 'platform.validation',
          module: 'platform',
          message: 'A title and description are required.',
        ),
      );
      return;
    }
    await _runAction(
      () => _repo.createMaintenance(
        facilityId: facilityId,
        title: title,
        description: description,
        priority: priority,
      ),
    );
  }

  // ---- rooms ----

  Widget _roomsSection() {
    if (_sectionErrors.containsKey('facilities')) {
      return _sectionError('facilities', 'facilities');
    }
    if (_facilities.isEmpty) {
      return const SectionPlaceholder(
        title: 'No facilities',
        body: 'No facility exists yet.',
        state: SectionState.empty,
      );
    }
    final facilityId = _roomsFacilityId ?? _facilities.first.id;
    final rooms = _roomsByFacility[facilityId] ?? const <FacilityRoom>[];
    final roomError = _sectionErrors['rooms'];
    if (roomError != null) return _sectionError('rooms', 'rooms');
    return RefreshIndicator(
      onRefresh: _load,
      child: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          DropdownButtonFormField<String>(
            initialValue: facilityId,
            decoration: const InputDecoration(labelText: 'Facility'),
            items: [
              for (final f in _facilities)
                DropdownMenuItem(value: f.id, child: Text(f.name)),
            ],
            onChanged: (v) async {
              if (v == null) return;
              setState(() => _roomsFacilityId = v);
              await _loadRooms(v);
            },
          ),
          const SizedBox(height: 12),
          if (rooms.isEmpty)
            const SectionPlaceholder(
              title: 'No rooms',
              body: 'No room or lab is listed for this facility yet.',
              state: SectionState.empty,
            )
          else
            for (final room in rooms)
              Card(
                child: ListTile(
                  title: Text(room.name),
                  subtitle: Text(
                    room.capacity == null
                        ? 'Capacity not listed'
                        : 'Capacity ${room.capacity}',
                  ),
                  trailing: StatusChip(
                    label: room.status,
                    tone: toneForStatus(room.status),
                  ),
                ),
              ),
        ],
      ),
    );
  }
}
