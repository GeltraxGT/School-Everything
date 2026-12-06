import 'dart:async';

import 'package:connectivity_plus/connectivity_plus.dart';

/// Online/offline state, as a single broadcast stream the app
/// subscribes to once. Reconnect is the trigger for outbox replay
/// and inbox/chat reconciliation: nothing polls while offline.
///
/// The underlying plugin reports interface connectivity, not
/// reachability. A captive portal or dead gateway still reports
/// "online"; a failed request is the authority, and [ApiClient]
/// retries cover that case.
class ConnectivityMonitor {
  ConnectivityMonitor({Connectivity? connectivity})
      : _connectivity = connectivity ?? Connectivity();

  final Connectivity _connectivity;
  final StreamController<bool> _controller = StreamController<bool>.broadcast();
  StreamSubscription<List<ConnectivityResult>>? _subscription;
  bool _online = true;

  bool get isOnline => _online;
  Stream<bool> get onConnectivityChanged => _controller.stream;

  Future<void> start() async {
    final results = await _connectivity.checkConnectivity();
    _update(results);
    _subscription = _connectivity.onConnectivityChanged.listen(_update);
  }

  void _update(List<ConnectivityResult> results) {
    final online = !results.contains(ConnectivityResult.none) && results.isNotEmpty;
    if (online != _online) {
      _online = online;
      _controller.add(_online);
    }
  }

  /// Test seam: drive the state without the platform plugin.
  void setOnlineForTest(bool online) {
    if (online != _online) {
      _online = online;
      _controller.add(_online);
    }
  }

  Future<void> dispose() async {
    await _subscription?.cancel();
    await _controller.close();
  }
}
