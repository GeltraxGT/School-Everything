import 'dart:convert';

import 'package:flutter_secure_storage/flutter_secure_storage.dart';

import 'outbox.dart';

/// Where the outbox persists pending writes so they survive an app kill.
///
/// The store only moves opaque JSON maps; callers encode/decode
/// [PendingWrite] with [pendingWriteToJson] / [pendingWriteFromJson].
abstract class OutboxStore {
  /// Items ordered oldest first. Returns an empty list when nothing
  /// has been stored yet; a corrupt payload is treated as empty.
  Future<List<Map<String, dynamic>>> load();

  /// Replaces the stored items. Callers pass the full queue, oldest first.
  Future<void> save(List<Map<String, dynamic>> items);
}

/// JSON codec for a queued write. Stable field names: the stored
/// payload is versioned by the storage key (`outbox.v1`), not by the
/// shape of each entry.
Map<String, dynamic> pendingWriteToJson(PendingWrite w) => <String, dynamic>{
      'id': w.id,
      'kind': w.kind,
      'path': w.path,
      'payload': w.payload,
      'idempotencyKey': w.idempotencyKey,
      'enqueuedAt': w.enqueuedAt.toIso8601String(),
      'attempts': w.attempts,
    };

/// Rebuilds a queued write. The idempotency key is preserved verbatim:
/// regenerating it here would let a replay perform the write twice.
PendingWrite pendingWriteFromJson(Map<String, dynamic> j) {
  final payload = j['payload'];
  return PendingWrite(
    id: j['id'] as String,
    kind: j['kind'] as String,
    path: j['path'] as String,
    payload: payload is Map
        ? Map<String, dynamic>.from(payload)
        : <String, dynamic>{},
    idempotencyKey: j['idempotencyKey'] as String,
    enqueuedAt: DateTime.parse(j['enqueuedAt'] as String),
    attempts: (j['attempts'] as num?)?.toInt() ?? 0,
  );
}

/// In-memory store for tests and for platforms where secure storage is
/// unavailable. Nothing survives a restart, which is exactly what the
/// tests want.
class MemoryOutboxStore implements OutboxStore {
  MemoryOutboxStore([List<Map<String, dynamic>>? seed])
      : _items = seed == null ? <Map<String, dynamic>>[] : _copy(seed);

  List<Map<String, dynamic>> _items;

  /// Number of completed saves, for assertions in tests.
  int saveCount = 0;

  @override
  Future<List<Map<String, dynamic>>> load() async => _copy(_items);

  @override
  Future<void> save(List<Map<String, dynamic>> items) async {
    _items = _copy(items);
    saveCount += 1;
  }

  static List<Map<String, dynamic>> _copy(List<Map<String, dynamic>> items) =>
      items.map((e) => Map<String, dynamic>.from(e)).toList();
}

/// Encrypted persistence for the outbox, backed by [FlutterSecureStorage].
///
/// The queue is stored as one JSON array under [key]. The whole array is
/// rewritten on save: the outbox is small (bounded by [maxItems]) and a
/// single atomic write keeps the stored queue consistent with memory.
class SecureOutboxStore implements OutboxStore {
  SecureOutboxStore({
    FlutterSecureStorage? storage,
    this.key = 'outbox.v1',
    this.maxItems = 500,
  }) : storage = storage ?? const FlutterSecureStorage();

  final FlutterSecureStorage storage;
  final String key;

  /// Upper bound on persisted writes. Older entries are trimmed first so
  /// the newest user actions are the ones that survive.
  final int maxItems;

  /// How many writes have been discarded by trimming since construction.
  /// The UI surfaces this so a queue overflow is never silent.
  int droppedCount = 0;

  @override
  Future<List<Map<String, dynamic>>> load() async {
    try {
      final raw = await storage.read(key: key);
      if (raw == null || raw.isEmpty) return <Map<String, dynamic>>[];
      final decoded = jsonDecode(raw);
      if (decoded is! List) return <Map<String, dynamic>>[];
      final items = <Map<String, dynamic>>[];
      for (final entry in decoded) {
        if (entry is Map) items.add(Map<String, dynamic>.from(entry));
      }
      return items;
    } catch (_) {
      // Missing or corrupt data is not an error: the app starts with an
      // empty outbox rather than refusing to boot.
      return <Map<String, dynamic>>[];
    }
  }

  @override
  Future<void> save(List<Map<String, dynamic>> items) async {
    final trimmed = items.length <= maxItems
        ? items
        : items.sublist(items.length - maxItems);
    droppedCount += items.length - trimmed.length;
    await storage.write(key: key, value: jsonEncode(trimmed));
  }
}
