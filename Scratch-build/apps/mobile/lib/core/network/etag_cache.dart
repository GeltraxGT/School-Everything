import 'dart:collection';

/// A single cached response body keyed by its ETag.
class CachedResponse {
  const CachedResponse({required this.etag, required this.body, this.contentType});

  final String etag;
  final String body;
  final String? contentType;
}

/// LRU conditional-GET cache (APP.md §4.4).
///
/// Bounded by entry count and total body bytes; `body.length * 2` (UTF-16
/// code units) is used as a cheap size estimate.
class EtagCache {
  EtagCache({this.maxEntries = 200, this.maxBytes = 5 * 1024 * 1024});

  final int maxEntries;
  final int maxBytes;

  // Insertion order is recency order: oldest first, newest last.
  final LinkedHashMap<String, CachedResponse> _entries = LinkedHashMap<String, CachedResponse>();
  int _bytes = 0;

  /// Number of cached entries.
  int get length => _entries.length;

  /// Estimated total size of all cached bodies in bytes.
  int get bytes => _bytes;

  static int _sizeOf(String body) => body.length * 2;

  /// Returns the entry for [key], marking it most-recently-used.
  CachedResponse? get(String key) {
    final entry = _entries.remove(key);
    if (entry == null) return null;
    _entries[key] = entry;
    return entry;
  }

  /// Stores [body] under [key], replacing any previous entry.
  ///
  /// Bodies larger than [maxBytes] are skipped (any stale entry is removed).
  void put(String key, String etag, String body, {String? contentType}) {
    final size = _sizeOf(body);
    if (size > maxBytes) {
      remove(key);
      return;
    }
    remove(key);
    _entries[key] = CachedResponse(etag: etag, body: body, contentType: contentType);
    _bytes += size;
    _evict();
  }

  /// Drops the entry stored under [key], if any.
  void remove(String key) {
    final existing = _entries.remove(key);
    if (existing != null) _bytes -= _sizeOf(existing.body);
  }

  /// Drops every entry.
  void clear() {
    _entries.clear();
    _bytes = 0;
  }

  void _evict() {
    while (_entries.length > maxEntries || _bytes > maxBytes) {
      if (_entries.isEmpty) return;
      final oldestKey = _entries.keys.first;
      final removed = _entries.remove(oldestKey);
      if (removed != null) _bytes -= _sizeOf(removed.body);
    }
  }
}
