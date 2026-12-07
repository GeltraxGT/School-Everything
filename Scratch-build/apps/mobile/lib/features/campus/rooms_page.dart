import 'package:flutter/material.dart';

import '../../core/errors/api_error.dart';
import '../../core/models/campus_models.dart';
import '../../core/network/api_client.dart';
import '../home/screen_states.dart';
import 'campus_repository.dart';
import 'campus_widgets.dart';

/// Rooms for `/hostel/rooms`: buildings, allocations, and the
/// beds in each allocated room, with the occupancy the warden
/// tile shows.
///
/// Contract limit, stated on the page: there is no
/// `GET /hostel/rooms` list endpoint, so rooms are derived from
/// the session's allocations (each allocation names its room),
/// and beds are fetched per room. A room with no allocation in
/// the session is not listed.
class RoomsPage extends StatefulWidget {
  const RoomsPage({super.key, required this.apiClient});

  final ApiClient apiClient;

  @override
  State<RoomsPage> createState() => _RoomsPageState();
}

class _RoomsPageState extends State<RoomsPage> {
  late final CampusRepository _repo;
  List<HostelBuilding> _buildings = const [];
  List<({HostelRoom room, List<HostelBed> beds})> _rooms = const [];
  int _occupiedBeds = 0;
  int _totalBeds = 0;
  ApiError? _error;
  bool _loading = true;

  @override
  void initState() {
    super.initState();
    _repo = CampusRepository(apiClient: widget.apiClient);
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final buildings = await _repo.fetchBuildings();
      final allocations = await _repo.fetchAllocations();
      final roomIds = <String>{
        for (final a in allocations) a.roomId,
      };
      final rooms = <({HostelRoom room, List<HostelBed> beds})>[];
      var occupied = 0;
      var total = 0;
      for (final roomId in roomIds) {
        try {
          final room = await _repo.fetchRoom(roomId);
          final beds = await _repo.fetchRoomBeds(roomId);
          rooms.add((room: room, beds: beds));
          total += beds.length;
          occupied += beds.where((b) => b.isOccupied).length;
        } on ApiError {
          continue;
        } on TransportException {
          continue;
        }
      }
      if (!mounted) return;
      setState(() {
        _buildings = buildings;
        _rooms = rooms;
        _occupiedBeds = occupied;
        _totalBeds = total;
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

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Rooms')),
      body: _loading
          ? ScreenStates.loading()
          : _error != null
              ? ScreenStates.error(_error!, onRetry: _load)
              : RefreshIndicator(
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
                              Text(
                                'Occupancy',
                                style: Theme.of(
                                  context,
                                ).textTheme.titleMedium,
                              ),
                              const SizedBox(height: 8),
                              DetailRow(
                                label: 'Occupied beds',
                                value: '$_occupiedBeds of $_totalBeds',
                              ),
                              DetailRow(
                                label: 'Buildings',
                                value: _buildings.isEmpty
                                    ? 'None listed'
                                    : _buildings.map((b) => b.name).join(', '),
                              ),
                              const SizedBox(height: 8),
                              const Text(
                                'Rooms are listed from the session\'s allocations: there is no rooms list endpoint, so a room with no allocation here is not shown.',
                              ),
                            ],
                          ),
                        ),
                      ),
                      const SizedBox(height: 16),
                      if (_rooms.isEmpty)
                        ScreenStates.empty(
                          title: 'No rooms yet',
                          body:
                              'No allocations exist for this session, so no rooms can be listed.',
                        )
                      else
                        for (final entry in _rooms)
                          Card(
                            child: ListTile(
                              title: Text(
                                'Room ${entry.room.roomNumber} · ${entry.room.roomType}',
                              ),
                              subtitle: Text(
                                'Capacity ${entry.room.capacity} · ${entry.beds.where((b) => b.isOccupied).length} of ${entry.beds.length} beds occupied · ${entry.room.status}',
                              ),
                            ),
                          ),
                    ],
                  ),
                ),
    );
  }
}
