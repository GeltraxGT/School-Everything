/// Deep-link routing for notification taps and shared links.
///
/// Link forms (design, to be confirmed against the Phase 3
/// contract and the web routes when they land):
/// - `schoolapp://notifications` — notification inbox
/// - `schoolapp://notifications/<id>` — one notification
/// - `schoolapp://chat` — conversation list
/// - `schoolapp://chat/<conversationId>` — one conversation
/// - `schoolapp://timetable`, `schoolapp://attendance`,
///   `schoolapp://results`, `schoolapp://fees`, `schoolapp://profile`
/// - `schoolapp://finance/invoices/<id>` and
///   `schoolapp://fees/invoices/<id>` — one invoice
///   (the web nouns are `finance/invoices`, the mobile route is
///   `/fees/invoices/:invoiceId`; both carry the same id)
///
/// The router parses a raw link into a [DeepLink] the app shell can
/// navigate to. Unknown links resolve to [DeepLink.unknown] and the
/// shell falls back to the home tab instead of crashing or opening
/// an arbitrary route. No link ever carries credentials, tokens, or
/// a tenant: the tenant comes from the session (ADR-011).
enum DeepLinkKind {
  notifications,
  notificationDetail,
  chat,
  conversation,
  timetable,
  attendance,
  results,
  fees,
  invoiceDetail,
  profile,
  home,
  unknown,
}

class DeepLink {
  const DeepLink({required this.kind, this.id});

  /// Parses a raw deep link. Accepts both the custom scheme
  /// (`schoolapp://chat/abc`) and an https app link
  /// (`https://app.example/chat/abc`). Parsing is forgiving about
  /// trailing slashes and empty segments.
  factory DeepLink.parse(String raw) {
    final uri = Uri.tryParse(raw.trim());
    if (uri == null) return const DeepLink(kind: DeepLinkKind.unknown);
    // Custom schemes put the first segment in the host
    // (`schoolapp://chat/abc` has host `chat`, path `/abc`). For
    // https app links the host is the domain, not a segment.
    final segments = <String>[
      if (uri.scheme != 'http' && uri.scheme != 'https' && uri.host.isNotEmpty)
        uri.host,
      ...uri.pathSegments,
    ].where((s) => s.isNotEmpty).toList();
    if (segments.isEmpty) return const DeepLink(kind: DeepLinkKind.home);
    final first = segments.first;
    final id = segments.length > 1 ? segments[1] : null;
    // Invoice links carry the id in a third segment
    // (`finance/invoices/:id`, `fees/invoices/:id`), while the
    // two-segment links above carry it in the second.
    final invoiceId = segments.length > 2 && segments[1] == 'invoices'
        ? segments[2]
        : null;
    switch (first) {
      case 'finance':
        return invoiceId == null
            ? const DeepLink(kind: DeepLinkKind.unknown)
            : DeepLink(kind: DeepLinkKind.invoiceDetail, id: invoiceId);
      case 'notifications':
        return id == null
            ? const DeepLink(kind: DeepLinkKind.notifications)
            : DeepLink(kind: DeepLinkKind.notificationDetail, id: id);
      case 'chat':
        return id == null
            ? const DeepLink(kind: DeepLinkKind.chat)
            : DeepLink(kind: DeepLinkKind.conversation, id: id);
      case 'timetable':
        return const DeepLink(kind: DeepLinkKind.timetable);
      case 'attendance':
        return const DeepLink(kind: DeepLinkKind.attendance);
      case 'results':
        return const DeepLink(kind: DeepLinkKind.results);
      case 'fees':
        return invoiceId == null
            ? const DeepLink(kind: DeepLinkKind.fees)
            : DeepLink(kind: DeepLinkKind.invoiceDetail, id: invoiceId);
      case 'profile':
        return const DeepLink(kind: DeepLinkKind.profile);
      default:
        return const DeepLink(kind: DeepLinkKind.unknown);
    }
  }

  /// Extracts the deep link from an FCM message data payload.
  /// The server sends `deep_link` in the data payload, never in
  /// the visible notification body.
  static DeepLink? fromMessageData(Map<String, dynamic> data) {
    final raw = data['deep_link'];
    if (raw is! String || raw.isEmpty) return null;
    return DeepLink.parse(raw);
  }

  final DeepLinkKind kind;

  /// The resource id for detail links, for example a conversation
  /// id. Null for list and tab links.
  final String? id;

  bool get isUnknown => kind == DeepLinkKind.unknown;
}
