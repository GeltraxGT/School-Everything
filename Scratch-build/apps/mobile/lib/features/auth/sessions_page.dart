import 'package:flutter/material.dart';

import '../../core/auth/auth_repository.dart';
import '../../core/errors/api_error.dart';
import '../../core/models/models.dart';

/// Device / session list with revoke (addendum §3 item 9).
///
/// Lists the user's own sessions in the active tenant, most recent
/// first, with the current session marked. Revoking a session signs
/// that device out; a server logout or administrator revocation
/// invalidates future refreshes even if local biometric unlock
/// still succeeds on that device. Revoking the current session
/// signs this device out too.
class SessionsPage extends StatefulWidget {
  const SessionsPage({super.key, required this.repository, required this.onSignedOut});

  final AuthRepository repository;
  final VoidCallback onSignedOut;

  @override
  State<SessionsPage> createState() => _SessionsPageState();
}

class _SessionsPageState extends State<SessionsPage> {
  List<SessionInfo>? _sessions;
  ApiError? _error;
  bool _loading = true;
  String? _revokingId;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final sessions = await widget.repository.sessions();
      if (!mounted) return;
      setState(() {
        _sessions = sessions;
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
        _error = ApiError(code: 'platform.offline', module: 'platform', message: e.message);
        _loading = false;
      });
    }
  }

  Future<void> _revoke(SessionInfo session) async {
    final confirm = await showDialog<bool>(
      context: context,
      builder: (context) => AlertDialog(
        title: const Text('Revoke this session?'),
        content: Text(
          session.isCurrent
              ? 'This is the session on this device. Revoking it signs you out here.'
              : 'The device using this session will be signed out.',
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(context).pop(false),
            child: const Text('Cancel'),
          ),
          FilledButton(
            onPressed: () => Navigator.of(context).pop(true),
            child: const Text('Revoke'),
          ),
        ],
      ),
    );
    if (confirm != true) return;
    setState(() => _revokingId = session.id);
    try {
      await widget.repository.revokeSession(session.id);
      if (!mounted) return;
      if (session.isCurrent) {
        widget.onSignedOut();
        return;
      }
      await _load();
    } on ApiError catch (e) {
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(e.message)));
    } finally {
      if (mounted) setState(() => _revokingId = null);
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Devices and sessions')),
      body: _loading
          ? const Center(child: CircularProgressIndicator())
          : _error != null
              ? _SessionsError(error: _error!, onRetry: _load)
              : _sessions == null || _sessions!.isEmpty
                  ? const Center(
                      child: Padding(
                        padding: EdgeInsets.all(24),
                        child: Text('No sessions found.'),
                      ),
                    )
                  : RefreshIndicator(
                      onRefresh: _load,
                      child: ListView.separated(
                        padding: const EdgeInsets.all(16),
                        itemCount: _sessions!.length,
                        separatorBuilder: (_, _) => const SizedBox(height: 8),
                        itemBuilder: (context, index) {
                          final session = _sessions![index];
                          final revoking = _revokingId == session.id;
                          return Card(
                            child: ListTile(
                              title: Text(
                                session.deviceLabel ?? 'Unnamed device',
                              ),
                              subtitle: Text(
                                session.isCurrent
                                    ? 'This device'
                                    : 'Last seen ${_format(session.lastSeenAt ?? session.createdAt)}',
                              ),
                              trailing: revoking
                                  ? const SizedBox(
                                      width: 20,
                                      height: 20,
                                      child: CircularProgressIndicator(strokeWidth: 2),
                                    )
                                  : TextButton(
                                      onPressed: () => _revoke(session),
                                      child: const Text('Revoke'),
                                    ),
                            ),
                          );
                        },
                      ),
                    ),
    );
  }

  String _format(DateTime when) {
    final local = when.toLocal();
    return '${local.year}-${local.month.toString().padLeft(2, '0')}-'
        '${local.day.toString().padLeft(2, '0')} '
        '${local.hour.toString().padLeft(2, '0')}:${local.minute.toString().padLeft(2, '0')}';
  }
}

class _SessionsError extends StatelessWidget {
  const _SessionsError({required this.error, required this.onRetry});

  final ApiError error;
  final VoidCallback onRetry;

  @override
  Widget build(BuildContext context) {
    return Center(
      child: Padding(
        padding: const EdgeInsets.all(24),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Text(error.message, textAlign: TextAlign.center),
            const SizedBox(height: 16),
            FilledButton(onPressed: onRetry, child: const Text('Retry')),
          ],
        ),
      ),
    );
  }
}
