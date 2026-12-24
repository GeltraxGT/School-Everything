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
  const OutPassPage({
    super.key,
    required this.apiClient,
    this.initialStatus,
  });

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
                    padding: const EdgeInsets.all(16),
                    children: [
                      Wrap(
                        spacing: 8,
                        children: [
                          for (final status in <String?>[null, 'requested', 'approved', 'rejected', 'returned'])
                            ChoiceChip(
                              label: Text(status ?? 'All'),
                              selected: _filter == status,
                              onSelected: (_) =>
                                  setState(() => _filter = status),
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
                      const SizedBox(height: 12),
                      if (shown.isEmpty)
                        ScreenStates.empty(
                          title: 'No out-passes',
                          body: _filter == null
                              ? 'No out-passes exist for this session yet.'
                              : 'No out-passes with status "$_filter".',
                        )
                      else
                        for (final pass in shown)
                          Card(
                            child: Padding(
                              padding: const EdgeInsets.all(12),
                              child: Column(
                                crossAxisAlignment:
                                    CrossAxisAlignment.start,
                                children: [
                                  ListTile(
                                    contentPadding: EdgeInsets.zero,
                                    title: Text(pass.reason),
                                    subtitle: Text(
                                      'Leave ${shortDateTime(pass.leaveAt)} · return by ${shortDateTime(pass.expectedReturnAt)}',
                                    ),
                                    trailing: StatusChip(
                                      label: pass.status,
                                      tone: toneForStatus(pass.status),
                                    ),
                                  ),
                                  if (pass.isDecidable)
                                    Row(
                                      children: [
                                        TextButton(
                                          onPressed: () =>
                                              _decide(pass, true),
                                          child: const Text('Approve'),
                                        ),
                                        TextButton(
                                          onPressed: () =>
                                              _decide(pass, false),
                                          child: const Text('Reject'),
                                        ),
                                      ],
                                    ),
                                  if (pass.isReturnable)
                                    TextButton(
                                      onPressed: () =>
                                          _confirmReturn(pass),
                                      child: const Text('Confirm return'),
                                    ),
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
