// Typed models for the API contract (openapi v0.2.0-phase2).
//
// Parsing happens at the boundary: JSON is validated here, and the
// rest of the app only ever sees these types. Unknown or missing
// required fields throw [FormatException] at parse time instead of
// surfacing as nulls deeper in the UI.

/// Authenticated account. Carries no tenant and no roles on its own;
/// roles live on [Membership] and resolve server-side (ADR-011).
class AppUser {
  const AppUser({
    required this.id,
    required this.email,
    required this.displayName,
    required this.status,
    required this.createdAt,
    required this.updatedAt,
  });

  factory AppUser.fromJson(Map<String, dynamic> json) {
    return AppUser(
      id: _string(json, 'id'),
      email: _string(json, 'email'),
      displayName: json['display_name'] is String ? json['display_name'] as String : '',
      status: _string(json, 'status'),
      createdAt: _dateTime(json, 'created_at'),
      updatedAt: _dateTime(json, 'updated_at'),
    );
  }

  final String id;
  final String email;
  final String displayName;
  final String status;
  final DateTime createdAt;
  final DateTime updatedAt;

  bool get isActive => status == 'active';
}

/// One scoped role assignment. Permissions are the unit of
/// authorization; roles are bundles of permissions.
class RoleAssignment {
  const RoleAssignment({
    required this.role,
    required this.scopeType,
    required this.scopeId,
    required this.permissions,
  });

  factory RoleAssignment.fromJson(Map<String, dynamic> json) {
    return RoleAssignment(
      role: _string(json, 'role'),
      scopeType: json['scope_type'] is String ? json['scope_type'] as String : '',
      scopeId: json['scope_id'] is String ? json['scope_id'] as String : '',
      permissions: _stringList(json['permissions']),
    );
  }

  final String role;
  final String scopeType;
  final String scopeId;
  final List<String> permissions;

  bool get hasPermission => permissions.isNotEmpty;
}

/// One user's membership in one tenant. The session's active tenant
/// is exactly one membership.
class Membership {
  const Membership({
    required this.id,
    required this.userId,
    required this.tenantId,
    required this.tenantName,
    required this.roles,
    required this.status,
  });

  factory Membership.fromJson(Map<String, dynamic> json) {
    return Membership(
      id: _string(json, 'id'),
      userId: _string(json, 'user_id'),
      tenantId: _string(json, 'tenant_id'),
      tenantName: json['tenant_name'] is String ? json['tenant_name'] as String : '',
      roles: _list(json['roles']).whereType<Map<String, dynamic>>().map(RoleAssignment.fromJson).toList(growable: false),
      status: json['status'] is String ? json['status'] as String : '',
    );
  }

  final String id;
  final String userId;
  final String tenantId;
  final String tenantName;
  final List<RoleAssignment> roles;
  final String status;

  bool get isActive => status == 'active';

  /// Every permission this membership grants, across its roles.
  Set<String> get permissions =>
      roles.expand((r) => r.permissions).toSet();

  /// Role preset names, for example `teacher`, `parent`,
  /// `institution_administrator`. Role names are configurable per
  /// tenant; navigation treats them as a hint only. The server is
  /// the authority on what the user may do.
  Set<String> get roleNames => roles.map((r) => r.role).toSet();
}

/// One authenticated session. The session identifier here is an
/// identifier, not the session credential; the credential travels
/// only in the HttpOnly session cookie.
class SessionInfo {
  const SessionInfo({
    required this.id,
    required this.userId,
    required this.tenantId,
    required this.createdAt,
    required this.expiresAt,
    this.deviceLabel,
    this.lastSeenAt,
    this.isCurrent = false,
  });

  factory SessionInfo.fromJson(Map<String, dynamic> json) {
    return SessionInfo(
      id: _string(json, 'id'),
      userId: _string(json, 'user_id'),
      tenantId: _string(json, 'tenant_id'),
      createdAt: _dateTime(json, 'created_at'),
      expiresAt: _dateTime(json, 'expires_at'),
      deviceLabel: json['device_label'] is String ? json['device_label'] as String : null,
      lastSeenAt: json['last_seen_at'] is String
          ? DateTime.tryParse(json['last_seen_at'] as String)
          : null,
      isCurrent: json['is_current'] is bool ? json['is_current'] as bool : false,
    );
  }

  final String id;
  final String userId;
  final String tenantId;
  final DateTime createdAt;
  final DateTime expiresAt;
  final String? deviceLabel;
  final DateTime? lastSeenAt;
  final bool isCurrent;

  bool get isExpired => DateTime.now().isAfter(expiresAt);
}

/// Response of GET /api/v1/identity/auth/me and of tenant select.
class MeResponse {
  const MeResponse({
    required this.user,
    required this.memberships,
    required this.rolesInActiveTenant,
    this.activeTenantId,
  });

  factory MeResponse.fromJson(Map<String, dynamic> json) {
    final activeTenantId =
        json['active_tenant_id'] is String ? json['active_tenant_id'] as String : null;
    return MeResponse(
      user: AppUser.fromJson(_map(json, 'user')),
      memberships: _list(json['memberships'])
          .whereType<Map<String, dynamic>>()
          .map(Membership.fromJson)
          .toList(growable: false),
      // The contract says this list is empty when no tenant is
      // active. Enforce it here so a stale or inconsistent payload
      // cannot grant active-tenant permissions without a tenant.
      rolesInActiveTenant: activeTenantId == null
          ? const []
          : _list(json['roles_in_active_tenant'])
              .whereType<Map<String, dynamic>>()
              .map(RoleAssignment.fromJson)
              .toList(growable: false),
      activeTenantId: activeTenantId,
    );
  }

  final AppUser user;
  final List<Membership> memberships;
  final List<RoleAssignment> rolesInActiveTenant;
  final String? activeTenantId;

  Membership? get activeMembership {
    final id = activeTenantId;
    if (id == null) return null;
    for (final m in memberships) {
      if (m.tenantId == id) return m;
    }
    return null;
  }

  /// Every permission the user holds in the active tenant.
  Set<String> get activePermissions =>
      rolesInActiveTenant.expand((r) => r.permissions).toSet();
}

/// Response of POST /api/v1/identity/auth/login.
///
/// Note the contract gap recorded in ADR-015: `LoginResponse`
/// carries no `refresh_token` field. Login sets an HttpOnly
/// `refresh_token` cookie scoped to the refresh path, and the
/// refresh handler accepts the cookie as a fallback. The rotated
/// token is returned in the `RefreshResponse` body, which is what
/// the app stores. The app never invents a refresh token at login.
class LoginResponse {
  const LoginResponse({
    required this.user,
    required this.session,
    required this.memberships,
    required this.csrfToken,
    this.activeTenantId,
  });

  factory LoginResponse.fromJson(Map<String, dynamic> json) {
    return LoginResponse(
      user: AppUser.fromJson(_map(json, 'user')),
      session: SessionInfo.fromJson(_map(json, 'session')),
      memberships: _list(json['memberships'])
          .whereType<Map<String, dynamic>>()
          .map(Membership.fromJson)
          .toList(growable: false),
      csrfToken: json['csrf_token'] is String ? json['csrf_token'] as String : '',
      activeTenantId:
          json['active_tenant_id'] is String ? json['active_tenant_id'] as String : null,
    );
  }

  final AppUser user;
  final SessionInfo session;
  final List<Membership> memberships;
  final String csrfToken;
  final String? activeTenantId;

  /// True when the session already has an active tenant and the user
  /// can go straight to the home shell. False means the tenant
  /// picker must run first.
  bool get hasActiveTenant => activeTenantId != null;
}

/// Response of POST /api/v1/identity/auth/refresh. The rotated
/// refresh token is a credential: store it in secure storage, never
/// log it, never put it in a URL.
class RefreshResponse {
  const RefreshResponse({
    required this.session,
    required this.refreshToken,
    required this.csrfToken,
  });

  factory RefreshResponse.fromJson(Map<String, dynamic> json) {
    return RefreshResponse(
      session: SessionInfo.fromJson(_map(json, 'session')),
      refreshToken: _string(json, 'refresh_token'),
      csrfToken: _string(json, 'csrf_token'),
    );
  }

  final SessionInfo session;
  final String refreshToken;
  final String csrfToken;
}

class PaginationMeta {
  const PaginationMeta({
    required this.page,
    required this.pageSize,
    required this.totalItems,
    required this.totalPages,
  });

  factory PaginationMeta.fromJson(Map<String, dynamic> json) {
    return PaginationMeta(
      page: _int(json, 'page', fallback: 1),
      pageSize: _int(json, 'page_size', fallback: 20),
      totalItems: _int(json, 'total_items', fallback: 0),
      totalPages: _int(json, 'total_pages', fallback: 0),
    );
  }

  final int page;
  final int pageSize;
  final int totalItems;
  final int totalPages;

  bool get hasNextPage => page < totalPages;
}

/// ASSUMED model, not yet contracted.
///
/// GET /api/v1/notifications/inbox and GET
/// /api/v1/communication/conversations are planned-only stubs in
/// openapi v0.2.0-phase2 and return 501 `platform.not_implemented`.
/// No inbox or conversation schemas exist yet. These shapes are the
/// app's working assumption for the Phase 3 contract unit to confirm
/// or replace. Nothing in the app treats them as authoritative, and
/// the inbox/conversations repositories surface the 501 honestly
/// instead of fabricating items.
class NotificationItem {
  const NotificationItem({
    required this.id,
    required this.title,
    required this.body,
    required this.createdAt,
    this.category,
    this.deepLink,
    this.isRead = false,
  });

  factory NotificationItem.fromJson(Map<String, dynamic> json) {
    return NotificationItem(
      id: _string(json, 'id'),
      title: json['title'] is String ? json['title'] as String : '',
      body: json['body'] is String ? json['body'] as String : '',
      createdAt: _dateTime(json, 'created_at'),
      category: json['category'] is String ? json['category'] as String : null,
      deepLink: json['deep_link'] is String ? json['deep_link'] as String : null,
      isRead: json['is_read'] is bool ? json['is_read'] as bool : false,
    );
  }

  final String id;
  final String title;
  final String body;
  final DateTime createdAt;
  final String? category;
  final String? deepLink;
  final bool isRead;
}

/// ASSUMED model, not yet contracted. See [NotificationItem].
class ConversationSummary {
  const ConversationSummary({
    required this.id,
    required this.title,
    required this.updatedAt,
    this.lastMessagePreview,
    this.unreadCount = 0,
  });

  factory ConversationSummary.fromJson(Map<String, dynamic> json) {
    return ConversationSummary(
      id: _string(json, 'id'),
      title: json['title'] is String ? json['title'] as String : '',
      updatedAt: _dateTime(json, 'updated_at'),
      lastMessagePreview: json['last_message_preview'] is String
          ? json['last_message_preview'] as String
          : null,
      unreadCount: _int(json, 'unread_count', fallback: 0),
    );
  }

  final String id;
  final String title;
  final DateTime updatedAt;
  final String? lastMessagePreview;
  final int unreadCount;
}

String _string(Map<String, dynamic> json, String key) {
  final value = json[key];
  if (value is! String || value.isEmpty) {
    throw FormatException('Expected non-empty string for "$key", got: $value');
  }
  return value;
}

DateTime _dateTime(Map<String, dynamic> json, String key) {
  final value = json[key];
  if (value is! String) {
    throw FormatException('Expected date-time string for "$key", got: $value');
  }
  final parsed = DateTime.tryParse(value);
  if (parsed == null) {
    throw FormatException('Invalid date-time for "$key": $value');
  }
  return parsed;
}

int _int(Map<String, dynamic> json, String key, {required int fallback}) {
  final value = json[key];
  if (value is int) return value;
  return fallback;
}

List<dynamic> _list(Object? value) {
  if (value is List) return value;
  return const [];
}

List<String> _stringList(Object? value) {
  if (value is! List) return const [];
  return value.whereType<String>().toList(growable: false);
}

Map<String, dynamic> _map(Map<String, dynamic> json, String key) {
  final value = json[key];
  if (value is! Map<String, dynamic>) {
    throw FormatException('Expected object for "$key", got: $value');
  }
  return value;
}
