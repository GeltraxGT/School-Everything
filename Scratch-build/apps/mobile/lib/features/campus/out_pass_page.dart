import 'package:flutter/cupertino.dart' show CupertinoIcons;
import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../../core/errors/api_error.dart';
import '../../core/models/campus_models.dart';
import '../../core/network/api_client.dart';
import '../home/screen_states.dart';
import 'campus_repository.dart';
import 'campus_widgets.dart';

/// Out-passes for `/hostel/out-pass`: the session's out-passes,
/// optionally filtered by `?status=`. Warden decisions (approve,
/// reject, confirm return) use the existing repository calls and
/// the server decides whether the caller may take them.
class OutPassPage extends StatefulWidget {
  const OutPassPage({super.key, required this.apiClient, this.initialStatus});

  final ApiClient apiClient;
  final String? initialStatus;

  @override
  State<OutPassPage> createState() => _OutPassPageState();
}

class _OutPassPageState extends State<OutPassPage> {
  late final CampusRepository _repo;
  List<HostelOutPass> _passes = const [];
  ApiError? _error;
  bool _loading = true;
  String? _filter;
  String? _actionError;

  @override
  void initState() {
    super.initState();
    _repo = CampusRepository(apiClient: widget.apiClient);
    _filter = widget.initialStatus;
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final passes = await _repo.fetchOutPasses();
      if (!mounted) return;
      setState(() {
        _passes = passes;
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

  Future<void> _decide(HostelOutPass pass, bool approve) async {
    try {
      await _repo.decideOutPass(outPassId: pass.id, approve: approve);
      await _load();
    } catch (e) {
      if (mounted) {
        setState(() => _actionError = toApiError(e).message);
      }
    }
  }

  Future<void> _confirmReturn(HostelOutPass pass) async {
    try {
      await _repo.confirmOutPassReturn(pass.id);
      await _load();
    } catch (e) {
      if (mounted) {
        setState(() => _actionError = toApiError(e).message);
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final shown = _filter == null
        ? _passes
        : _passes.where((p) => p.status == _filter).toList(growable: false);
    return Scaffold(
      appBar: AppBar(
        title: const Text('Out-passes'),
        actions: [
          IconButton(
            icon: const Icon(CupertinoIcons.add),
            tooltip: 'Request out-pass',
            onPressed: () => context.push('/out-pass/new'),
          ),
        ],
      ),
      body: _loading
          ? ScreenStates.loading()
          : _error != null
          ? ScreenStates.error(_error!, onRetry: _load)
          : RefreshIndicator(
              onRefresh: _load,
              child: ListView(
                // The chip's tap area adds 8 above the pill.
                padding: const EdgeInsets.fromLTRB(16, 8, 16, 16),
                children: [
                  Wrap(
                    spacing: 8,
                    children: [
                      for (final status in <String?>[
                        null,
                        'requested',
                        'approved',
                        'rejected',
                        'returned',
                      ])
                        ChoiceChip(
                          label: Text(humanizeStatus(status ?? 'All')),
                          selected: _filter == status,
                          onSelected: (_) => setState(() => _filter = status),
                        ),
                    ],
                  ),
                  if (_actionError != null) ...[
                    const SizedBox(height: 12),
                    Text(
                      _actionError!,
                      style: TextStyle(
                        color: Theme.of(context).colorScheme.error,
                      ),
                    ),
                  ],
                  const SizedBox(height: 8),
                  if (shown.isEmpty)
                    ScreenStates.empty(
                      title: 'No out-passes',
                      body: _filter == null
                          ? 'No out-passes exist for this session yet.'
                          : 'No out-passes with status "${humanizeStatus(_filter!)}".',
                    )
                  else
                    for (final pass in shown)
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
                                      pass.reason,
                                      style: cardTitleStyle(context),
                                    ),
                                  ),
                                  StatusChip(
                                    label: pass.status,
                                    tone: toneForStatus(pass.status),
                                  ),
                                ],
                              ),
                              const SizedBox(height: 8),
                              Text(
                                'Leave ${shortDateTime(pass.leaveAt)} · return by ${shortDateTime(pass.expectedReturnAt)}',
                              ),
                              if (pass.isDecidable || pass.isReturnable) ...[
                                const SizedBox(height: 12),
                                Wrap(
                                  spacing: 8,
                                  runSpacing: 8,
                                  children: [
                                    if (pass.isDecidable) ...[
                                      OutlinedButton(
                                        onPressed: () => _decide(pass, false),
                                        child: const Text('Reject'),
                                      ),
                                      FilledButton(
                                        onPressed: () => _decide(pass, true),
                                        child: const Text('Approve'),
                                      ),
                                    ],
                                    if (pass.isReturnable)
                                      FilledButton(
                                        onPressed: () => _confirmReturn(pass),
                                        child: const Text('Confirm return'),
                                      ),
                                  ],
                                ),
                              ],
                            ],
                          ),
                        ),
                      ),
                ],
              ),
            ),
    );
  }
}
