import 'package:flutter/material.dart';

import '../../core/errors/api_error.dart';
import '../../core/models/campus_models.dart';
import '../../core/network/api_client.dart';
import '../home/screen_states.dart';
import 'campus_repository.dart';
import 'campus_widgets.dart';

/// Route detail for `/routes/:routeId`: the route, its stops in
/// sequence, and its riders (assignments on the route, with
/// pickup/drop status). Assignments are server-scoped to the
/// session, so a parent sees only their own children's
/// assignments and a driver only their route's riders.
class RouteDetailPage extends StatefulWidget {
  const RouteDetailPage({
    super.key,
    required this.apiClient,
    required this.routeId,
  });

  final ApiClient apiClient;
  final String routeId;

  @override
  State<RouteDetailPage> createState() => _RouteDetailPageState();
}

class _RouteDetailPageState extends State<RouteDetailPage> {
  late final CampusRepository _repo;
  TransportRoute? _route;
  List<TransportStop> _stops = const [];
  List<TransportAssignment> _assignments = const [];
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
      final route = await _repo.fetchRoute(widget.routeId);
      final stops = await _repo.fetchRouteStops(route.id);
      final assignments = await _repo.fetchAssignments();
      if (!mounted) return;
      setState(() {
        _route = route;
        _stops = stops;
        _assignments = assignments
            .where((a) => a.routeId == route.id)
            .toList(growable: false);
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
    final route = _route;
    return Scaffold(
      appBar: AppBar(title: Text(route == null ? 'Route' : route.displayName)),
      body: _loading
          ? ScreenStates.loading()
          : _error != null
              ? ScreenStates.error(_error!, onRetry: _load)
              : route == null
                  ? ScreenStates.empty(
                      title: 'Route not found',
                      body: 'This route is not available.',
                    )
                  : RefreshIndicator(
                      onRefresh: _load,
                      child: ListView(
                        padding: const EdgeInsets.all(16),
                        children: [
                          Card(
                            child: Padding(
                              padding: const EdgeInsets.all(16),
                              child: Column(
                                crossAxisAlignment:
                                    CrossAxisAlignment.start,
                                children: [
                                  Text(
                                    route.displayName,
                                    style: Theme.of(
                                      context,
                                    ).textTheme.titleMedium,
                                  ),
                                  const SizedBox(height: 8),
                                  DetailRow(
                                    label: 'From',
                                    value: route.startPoint,
                                  ),
                                  DetailRow(
                                    label: 'To',
                                    value: route.endPoint,
                                  ),
                                  DetailRow(
                                    label: 'Status',
                                    value: route.status,
                                  ),
                                  if (route.estimatedDurationMinutes != null)
                                    DetailRow(
                                      label: 'Estimated duration',
                                      value:
                                          '${route.estimatedDurationMinutes} min',
                                    ),
                                ],
                              ),
                            ),
                          ),
                          const SizedBox(height: 16),
                          Text(
                            'Stops',
                            style: Theme.of(context).textTheme.titleMedium,
                          ),
                          const SizedBox(height: 8),
                          if (_stops.isEmpty)
                            const Text('No stops listed for this route.')
                          else
                            for (final stop in _stops)
                              Card(
                                child: ListTile(
                                  title: Text(stop.name),
                                  subtitle: Text(
                                    'Stop ${stop.sequence}${stop.pickupTime == null ? '' : ' · pickup ${stop.pickupTime}'}',
                                  ),
                                ),
                              ),
                          const SizedBox(height: 16),
                          Text(
                            'Riders (${_assignments.length})',
                            style: Theme.of(context).textTheme.titleMedium,
                          ),
                          const SizedBox(height: 8),
                          if (_assignments.isEmpty)
                            const Text('No riders assigned to this route.')
                          else
                            for (final a in _assignments)
                              Card(
                                child: ListTile(
                                  title: Text(a.studentId),
                                  subtitle: Text(
                                    'Pickup ${a.pickupStatus} · Drop ${a.dropStatus}',
                                  ),
                                ),
                              ),
                        ],
                      ),
                    ),
    );
  }
}
