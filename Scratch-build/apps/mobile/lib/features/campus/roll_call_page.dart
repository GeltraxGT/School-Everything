import 'package:flutter/material.dart';

import '../../core/errors/api_error.dart';
import '../../core/models/campus_models.dart';
import '../../core/network/api_client.dart';
import '../home/screen_states.dart';
import 'campus_repository.dart';
import 'campus_widgets.dart';

/// Roll-call for `/hostel/roll-call`: the session's roll-call
/// sessions with present and absent counts, newest first. The
/// tile's "due" label is the latest session's date and session.
class RollCallPage extends StatefulWidget {
  const RollCallPage({super.key, required this.apiClient});

  final ApiClient apiClient;

  @override
  State<RollCallPage> createState() => _RollCallPageState();
}

class _RollCallPageState extends State<RollCallPage> {
  late final CampusRepository _repo;
  List<HostelRollCall> _calls = const [];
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
      final calls = await _repo.fetchRollCalls();
      if (!mounted) return;
      setState(() {
        _calls = calls;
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
      appBar: AppBar(title: const Text('Roll call')),
      body: _loading
          ? ScreenStates.loading()
          : _error != null
              ? ScreenStates.error(_error!, onRetry: _load)
              : _calls.isEmpty
                  ? ScreenStates.empty(
                      title: 'No roll-calls yet',
                      body:
                          'No roll-call sessions have been recorded for this hostel yet.',
                      actionLabel: 'Retry',
                      onAction: _load,
                    )
                  : RefreshIndicator(
                      onRefresh: _load,
                      child: ListView.separated(
                        padding: const EdgeInsets.all(16),
                        itemCount: _calls.length,
                        separatorBuilder: (_, _) =>
                            const SizedBox(height: 8),
                        itemBuilder: (context, index) {
                          final call = _calls[index];
                          return Card(
                            child: Padding(
                              padding: const EdgeInsets.all(16),
                              child: Column(
                                crossAxisAlignment:
                                    CrossAxisAlignment.start,
                                children: [
                                  Row(
                                    children: [
                                      Expanded(
                                        child: Text(
                                          '${call.rollCallDate} · ${call.session}',
                                          style: Theme.of(
                                            context,
                                          ).textTheme.titleMedium,
                                        ),
                                      ),
                                      StatusChip(
                                        label: call.status,
                                        tone: toneForStatus(call.status),
                                      ),
                                    ],
                                  ),
                                  const SizedBox(height: 8),
                                  DetailRow(
                                    label: 'Present',
                                    value: '${call.presentCount}',
                                  ),
                                  DetailRow(
                                    label: 'Absent or on leave',
                                    value: '${call.absentCount}',
                                  ),
                                  if (call.records.isNotEmpty)
                                    DetailRow(
                                      label: 'Records',
                                      value: '${call.records.length}',
                                    ),
                                ],
                              ),
                            ),
                          );
                        },
                      ),
                    ),
    );
  }
}
