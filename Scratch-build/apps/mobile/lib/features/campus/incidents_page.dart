import 'package:flutter/material.dart';

import '../../core/errors/api_error.dart';
import '../../core/models/campus_models.dart';
import '../../core/network/api_client.dart';
import '../home/screen_states.dart';
import 'campus_repository.dart';
import 'campus_widgets.dart';

/// Incidents for `/incidents` (driver tab) and the warden
/// surface: the session tenant's hostel incidents, newest first.
/// Restricted records are readable only by wardens and
/// administrators; the server enforces that, and a 403 renders
/// as a permission state. This replaces the old inbox stand-in:
/// incident reports are not alerts.
class IncidentsPage extends StatefulWidget {
  const IncidentsPage({super.key, required this.apiClient});

  final ApiClient apiClient;

  @override
  State<IncidentsPage> createState() => _IncidentsPageState();
}

class _IncidentsPageState extends State<IncidentsPage> {
  late final CampusRepository _repo;
  List<HostelIncident> _incidents = const [];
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
      final incidents = await _repo.fetchIncidents();
      if (!mounted) return;
      setState(() {
        _incidents = incidents;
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
    // Only shown as a tab, so the shell header is the title.
    return _loading
        ? ScreenStates.loading()
        : _error != null
        ? ScreenStates.error(_error!, onRetry: _load)
        : _incidents.isEmpty
        ? RefreshIndicator(
            onRefresh: _load,
            child: LayoutBuilder(
              builder: (context, box) => SingleChildScrollView(
                physics: const AlwaysScrollableScrollPhysics(),
                child: SizedBox(
                  height: box.maxHeight,
                  child: ScreenStates.empty(
                    title: 'No incidents reported',
                    body:
                        'No hostel incidents have been reported for this institution yet.',
                  ),
                ),
              ),
            ),
          )
        : RefreshIndicator(
            onRefresh: _load,
            child: ListView.separated(
              padding: const EdgeInsets.fromLTRB(16, 16, 16, 120),
              itemCount: _incidents.length,
              // The card margin gives the 8 gap.
              separatorBuilder: (_, _) => const SizedBox.shrink(),
              itemBuilder: (context, index) {
                final incident = _incidents[index];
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
                                incident.title,
                                style: cardTitleStyle(context),
                              ),
                            ),
                            StatusChip(
                              label: incident.severity,
                              tone: toneForStatus(incident.severity),
                            ),
                          ],
                        ),
                        const SizedBox(height: 8),
                        Text(incident.description),
                        const SizedBox(height: 8),
                        DetailRow(
                          label: 'Status',
                          value: humanizeStatus(incident.status),
                        ),
                        DetailRow(
                          label: 'Reported',
                          value: shortDateTime(incident.createdAt),
                        ),
                        if (incident.restricted)
                          const DetailRow(label: 'Access', value: 'Restricted'),
                      ],
                    ),
                  ),
                );
              },
            ),
          );
  }
}
