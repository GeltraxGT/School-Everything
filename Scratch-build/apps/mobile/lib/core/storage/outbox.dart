import 'package:uuid/uuid.dart';

/// A write the user attempted while offline, or that failed with a
/// retryable error and must be replayed exactly once.
///
/// The idempotency key is the whole mechanism: the server returns
/// the original result when it sees a replayed key, so replaying a
/// queued write after reconnect cannot perform it twice (spec §7,
/// ADR-006 for chat sends). The key is generated once, at enqueue
/// time, and never regenerated on replay.
class PendingWrite {
  PendingWrite({
    required this.id,
    required this.kind,
    required this.path,
    required this.payload,
    required this.idempotencyKey,
    required this.enqueuedAt,
    this.attempts = 0,
  });

  factory PendingWrite.enqueue({
    required String kind,
    required String path,
    required Map<String, dynamic> payload,
  }) {
    final now = DateTime.now();
    return PendingWrite(
      id: const Uuid().v4(),
      kind: kind,
      path: path,
      payload: Map.unmodifiable(payload),
      idempotencyKey: const Uuid().v4(),
      enqueuedAt: now,
    );
  }

  final String id;

  /// What the write is, for example `communication.message.send`.
  /// The kind routes the replay; the path is the API path.
  final String kind;
  final String path;
  final Map<String, dynamic> payload;

  /// Stable across replays. Never regenerated.
  final String idempotencyKey;
  final DateTime enqueuedAt;
  final int attempts;

  PendingWrite withAttempt() => PendingWrite(
        id: id,
        kind: kind,
        path: path,
        payload: payload,
        idempotencyKey: idempotencyKey,
        enqueuedAt: enqueuedAt,
        attempts: attempts + 1,
      );
}

/// Result of replaying the outbox after reconnect.
class ReplayResult {
  const ReplayResult({required this.succeeded, required this.failed});

  final List<PendingWrite> succeeded;
  final List<PendingWrite> failed;

  bool get allSucceeded => failed.isEmpty;
  bool get hasFailures => failed.isNotEmpty;
}

/// In-memory outbox for pending writes.
///
/// Scope decision: the queue lives in memory for this foundation.
/// A write queued while the app is killed before reconnect is lost,
/// and the UI must say so (the composer keeps its draft). Durable
/// persistence (drift/sqflite) is a named follow-up for the chat
/// unit, which owns the first real queued write (message send).
/// Keeping the queue in memory here avoids shipping a database the
/// foundation does not need yet.
class Outbox {
  Outbox({this.maxAttemptsPerWrite = 3});

  final int maxAttemptsPerWrite;
  final List<PendingWrite> _queue = [];

  List<PendingWrite> get pending => List.unmodifiable(_queue);
  bool get isEmpty => _queue.isEmpty;
  int get length => _queue.length;

  void enqueue(PendingWrite write) {
    if (_queue.any((w) => w.idempotencyKey == write.idempotencyKey)) return;
    _queue.add(write);
  }

  void remove(String id) {
    _queue.removeWhere((w) => w.id == id);
  }

  /// Replays every queued write through [send], oldest first.
  ///
  /// [send] performs one write with its idempotency key and returns
  /// true on success. A write that fails with a retryable error
  /// stays queued with its attempt count bumped; after
  /// [maxAttemptsPerWrite] attempts it is dropped and reported in
  /// [ReplayResult.failed] so the UI can surface it instead of
  /// silently losing the user's action. A non-retryable failure
  /// (validation, 403, 404) drops the write immediately: replaying
  /// it would fail the same way forever.
  Future<ReplayResult> replay(
    Future<bool> Function(PendingWrite write) send, {
    bool Function(Object error)? isRetryable,
  }) async {
    final succeeded = <PendingWrite>[];
    final failed = <PendingWrite>[];
    final snapshot = List<PendingWrite>.of(_queue);
    for (final write in snapshot) {
      try {
        final ok = await send(write);
        if (ok) {
          _queue.removeWhere((w) => w.id == write.id);
          succeeded.add(write);
        } else {
          _handleFailure(write, succeeded, failed);
        }
      } catch (e) {
        final retryable = isRetryable == null ? true : isRetryable(e);
        if (retryable) {
          _handleFailure(write, succeeded, failed);
        } else {
          _queue.removeWhere((w) => w.id == write.id);
          failed.add(write);
        }
      }
    }
    return ReplayResult(succeeded: succeeded, failed: failed);
  }

  void _handleFailure(
    PendingWrite write,
    List<PendingWrite> succeeded,
    List<PendingWrite> failed,
  ) {
    final next = write.withAttempt();
    final index = _queue.indexWhere((w) => w.id == write.id);
    if (next.attempts >= maxAttemptsPerWrite) {
      if (index >= 0) _queue.removeAt(index);
      failed.add(next);
    } else if (index >= 0) {
      _queue[index] = next;
    }
  }

  void clear() => _queue.clear();
}

/// Reconciliation after reconnect.
///
/// Push delivery is not guaranteed (spec §3 H). On reconnect the
/// app must reconcile its local state with the server instead of
/// trusting what push did or did not deliver: re-fetch the
/// notification inbox and the conversation list, and replay the
/// outbox. The order matters: replay first so the server state the
/// fetch returns already includes the replayed writes.
class Reconciler {
  Reconciler({required this.outbox});

  final Outbox outbox;

  Future<ReplayResult> reconcile({
    required Future<bool> Function(PendingWrite write) replayWrite,
    required Future<void> Function() refreshInbox,
    required Future<void> Function() refreshConversations,
  }) async {
    final replay = await outbox.replay(replayWrite);
    await refreshInbox();
    await refreshConversations();
    return replay;
  }
}
