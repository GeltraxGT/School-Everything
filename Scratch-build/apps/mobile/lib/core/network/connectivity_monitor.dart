import 'dart:async';

import 'package:connectivity_plus/connectivity_plus.dart';

import '../errors/api_error.dart';

/// Online/offline state, as a single broadcast stream the app
/// subscribes to once. Reconnect is the trigger for outbox replay
/// and inbox/chat reconciliation: nothing polls while offline.
///
/// The plugin reports the phone's network interface, not whether the
/// server answers, and it can go on saying "none" after the network is
/// back. So its "none" is only believed when [ping] fails too, and the
/// server is tried again until it answers.
class ConnectivityMonitor {
  ConnectivityMonitor({Connectivity? connectivity, this.ping})
    : _connectivity = connectivity ?? Connectivity();

  /// Any small request to the server. Without one the plugin decides alone.
  final Future<void> Function()? ping;

  static const retryEvery = Duration(seconds: 10);
  static const _pingLimit = Duration(seconds: 5);

  final Connectivity _connectivity;
  final StreamController<bool> _controller = StreamController<bool>.broadcast();
  StreamSubscription<List<ConnectivityResult>>? _subscription;
  Timer? _retry;
  bool _hasInterface = true;
  bool _online = true;

  bool get isOnline => _online;
  Stream<bool> get onConnectivityChanged => _controller.stream;

  Future<void> start() async {
    final results = await _connectivity.checkConnectivity();
    _update(results);
    _subscription = _connectivity.onConnectivityChanged.listen(_update);
  }

  void _update(List<ConnectivityResult> results) {
    _hasInterface =
        !results.contains(ConnectivityResult.none) && results.isNotEmpty;
    _retry?.cancel();
    if (_hasInterface) {
      _setOnline(true);
    } else {
      unawaited(_askServer());
    }
  }

  Future<void> _askServer() async {
    final answered = await _serverAnswers();
    if (_hasInterface || _controller.isClosed) return;
    _setOnline(answered);
    _retry?.cancel();
    if (!answered && ping != null) _retry = Timer(retryEvery, _askServer);
  }

  Future<bool> _serverAnswers() async {
    final ask = ping;
    if (ask == null) return false;
    try {
      await ask().timeout(_pingLimit);
      return true;
    } on ApiError {
      return true; // An error answer is still an answer.
    } catch (_) {
      return false;
    }
  }

  void _setOnline(bool online) {
    if (online == _online) return;
    _online = online;
    _controller.add(online);
  }

  /// Test seam: drive the state without the platform plugin.
  void setOnlineForTest(bool online) => _setOnline(online);

  Future<void> dispose() async {
    _retry?.cancel();
    await _subscription?.cancel();
    await _controller.close();
  }
}
