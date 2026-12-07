import 'package:flutter/material.dart';

import '../../core/errors/api_error.dart';
import '../../core/models/campus_models.dart';
import '../../core/network/api_client.dart';
import '../home/screen_states.dart';
import 'campus_repository.dart';
import 'campus_widgets.dart';

/// Trip detail for `/campus/transport/trips/:tripId`: the route
/// stops with scheduled pickup times and the pickup/drop outcome
/// for the trip's assignments.
///
/// Contract limit, stated on the page when it bites: the API has
/// no live-trip endpoint and no vehicle position feed, so there
/// is no live map or live ETA here. What the page shows is the
/// scheduled trip (stops, pickup times, pickup/drop status) from
/// the transport routes, stops, and assignments endpoints. A
/// live position feed needs a new endpoint; see the report.
class TripDetailPage extends StatefulWidget {
  const TripDetailPage({
    super.key,
    required this.apiClient,
    required this.tripId,
  });

  final ApiClient apiClient;
  final String tripId;

  @override
  State<TripDetailPage> createState() => _TripDetailPageState();
}

class _TripDetailPageState extends State<TripDetailPage> {
  late final CampusRepository _repo;
  TransportRoute? _route;
  List<TransportStop> _stops = const [];
  List<TransportAssignment> _assignments = const [];
  ApiError? _error;
  bool _loading = true;
  bool _tripFound = false;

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
      final routes = await _repo.fetchRoutes();
      final assignments = await _repo.fetchAssignments();
      final match = assignments
          .where((a) => a.id == widget.tripId || a.routeId == widget.tripId)
          .firstOrNull;
      TransportRoute? route;
      List<TransportStop> stops = const [];
      if (match != null) {
        route = routes.where((r) => r.id == match.routeId).firstOrNull;
        if (route != null) stops = await _repo.fetchRouteStops(route.id);
      } else {
        route = routes.where((r) => r.id == widget.tripId).firstOrNull;
        if (route != null) stops = await _repo.fetchRouteStops(route.id);
      }
      if (!mounted) return;
      setState(() {
        _route = route;
        _stops = stops;
        _assignments = match == null
            ? const []
            : assignments
                .where((a) => a.routeId == match.routeId)
                .toList(growable: false);
        _tripFound = match != null || route != null;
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
      appBar: AppBar(title: Text(route == null ? 'Trip' : route.displayName)),
      body: _loading
          ? ScreenStates.loading()
          : _error != null
              ? ScreenStates.error(_error!, onRetry: _load)
              : !_tripFound
                  ? ScreenStates.empty(
                      title: 'Trip not found',
                      body:
                          'No route or assignment matches this trip. The trip may belong to another day, or the link may be out of date.',
                      actionLabel: 'Retry',
                      onAction: _load,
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
                                    'Scheduled trip',
                                    style: Theme.of(
                                      context,
                                    ).textTheme.titleMedium,
                                  ),
                                  const SizedBox(height: 8),
                                  DetailRow(
                                    label: 'Route',
                                    value:
                                        '${route!.startPoint} to ${route.endPoint}',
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
                                  const SizedBox(height: 8),
                                  const Text(
                                    'No live map or live ETA is available: the API has no live-trip or vehicle-position endpoint. Times below are scheduled pickup times.',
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
                            'Riders on this route',
                            style: Theme.of(context).textTheme.titleMedium,
                          ),
                          const SizedBox(height: 8),
                          if (_assignments.isEmpty)
                            const Text(
                              'No rider assignments for this route.',
                            )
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
