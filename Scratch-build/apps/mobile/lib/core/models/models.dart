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
      displayName: json['display_name'] is String
          ? json['display_name'] as String
          : '',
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
      scopeType: json['scope_type'] is String
          ? json['scope_type'] as String
          : '',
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
      tenantName: json['tenant_name'] is String
          ? json['tenant_name'] as String
          : '',
      roles: _list(json['roles'])
          .whereType<Map<String, dynamic>>()
          .map(RoleAssignment.fromJson)
          .toList(growable: false),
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
  Set<String> get permissions => roles.expand((r) => r.permissions).toSet();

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
      deviceLabel: json['device_label'] is String
          ? json['device_label'] as String
          : null,
      lastSeenAt: json['last_seen_at'] is String
          ? DateTime.tryParse(json['last_seen_at'] as String)
          : null,
      isCurrent: json['is_current'] is bool
          ? json['is_current'] as bool
          : false,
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
    final activeTenantId = json['active_tenant_id'] is String
        ? json['active_tenant_id'] as String
        : null;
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
      csrfToken: json['csrf_token'] is String
          ? json['csrf_token'] as String
          : '',
      activeTenantId: json['active_tenant_id'] is String
          ? json['active_tenant_id'] as String
          : null,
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

/// A notification inbox record, per openapi v0.3.0-phase3
/// (`Notification`). Push payloads carry only title/body; the inbox
/// is the source of truth for what the user has seen.
class NotificationItem {
  const NotificationItem({
    required this.id,
    required this.userId,
    required this.title,
    required this.body,
    required this.createdAt,
    this.category,
    this.deliveryStatus,
    this.deepLink,
    this.relatedResourceType,
    this.relatedResourceId,
    this.isRead = false,
    this.readAt,
  });

  factory NotificationItem.fromJson(Map<String, dynamic> json) {
    return NotificationItem(
      id: _string(json, 'id'),
      userId: json['user_id'] is String ? json['user_id'] as String : '',
      title: json['title'] is String ? json['title'] as String : '',
      body: json['body'] is String ? json['body'] as String : '',
      createdAt: _dateTime(json, 'created_at'),
      category: json['category'] is String ? json['category'] as String : null,
      deliveryStatus: json['delivery_status'] is String
          ? json['delivery_status'] as String
          : null,
      deepLink: json['deep_link'] is String
          ? json['deep_link'] as String
          : null,
      relatedResourceType: json['related_resource_type'] is String
          ? json['related_resource_type'] as String
          : null,
      relatedResourceId: json['related_resource_id'] is String
          ? json['related_resource_id'] as String
          : null,
      isRead: json['is_read'] is bool ? json['is_read'] as bool : false,
      readAt: _optDateTime(json['read_at']),
    );
  }

  final String id;
  final String userId;
  final String title;
  final String body;
  final DateTime createdAt;
  final String? category;
  final String? deliveryStatus;
  final String? deepLink;
  final String? relatedResourceType;
  final String? relatedResourceId;
  final bool isRead;
  final DateTime? readAt;
}

/// A conversation, per openapi v0.3.0-phase3 (`Conversation`).
/// `title` is null for direct conversations, which take the other
/// member's display name; the app keeps '' there and renders the
/// type label instead of inventing a name.
class ConversationSummary {
  const ConversationSummary({
    required this.id,
    required this.type,
    required this.title,
    required this.createdAt,
    this.audienceType,
    this.structureId,
    this.createdByUserId,
    this.lastMessageAt,
    this.lastMessagePreview,
    this.memberCount = 0,
    this.isMuted = false,
    this.muteUntil,
    this.isArchived = false,
  });

  factory ConversationSummary.fromJson(Map<String, dynamic> json) {
    return ConversationSummary(
      id: _string(json, 'id'),
      type: json['type'] is String ? json['type'] as String : '',
      title: json['title'] is String ? json['title'] as String : '',
      createdAt: _dateTime(json, 'created_at'),
      audienceType: json['audience_type'] is String
          ? json['audience_type'] as String
          : null,
      structureId: json['structure_id'] is String
          ? json['structure_id'] as String
          : null,
      createdByUserId: json['created_by_user_id'] is String
          ? json['created_by_user_id'] as String
          : null,
      lastMessageAt: _optDateTime(json['last_message_at']),
      lastMessagePreview: json['last_message_preview'] is String
          ? json['last_message_preview'] as String
          : null,
      memberCount: _int(json, 'member_count', fallback: 0),
      isMuted: json['is_muted'] is bool ? json['is_muted'] as bool : false,
      muteUntil: _optDateTime(json['mute_until']),
      isArchived: json['is_archived'] is bool
          ? json['is_archived'] as bool
          : false,
    );
  }

  final String id;
  final String type;
  final String title;
  final DateTime createdAt;
  final String? audienceType;
  final String? structureId;
  final String? createdByUserId;
  final DateTime? lastMessageAt;
  final String? lastMessagePreview;
  final int memberCount;
  final bool isMuted;
  final DateTime? muteUntil;
  final bool isArchived;

  /// Last activity, for list ordering/display. Falls back to
  /// creation when no message has been sent yet.
  DateTime get updatedAt => lastMessageAt ?? createdAt;

  /// Display title. Direct conversations have no server title;
  /// callers that know the other member's name pass it in.
  String displayTitle([String? otherMemberName]) {
    if (title.isNotEmpty) return title;
    if (otherMemberName != null && otherMemberName.isNotEmpty) {
      return otherMemberName;
    }
    return switch (type) {
      'direct' => 'Direct message',
      'class' => 'Class chat',
      'teacher_parent' => 'Teacher–parent chat',
      'announcement' => 'Announcement',
      'group' => 'Group chat',
      _ => 'Conversation',
    };
  }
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

DateTime? _optDateTime(Object? value) {
  if (value is! String) return null;
  return DateTime.tryParse(value);
}

double? _optDouble(Map<String, dynamic> json, String key) {
  final value = json[key];
  if (value is num) return value.toDouble();
  return null;
}

bool _bool(Map<String, dynamic> json, String key, {bool fallback = false}) {
  final value = json[key];
  if (value is bool) return value;
  return fallback;
}

/// One emoji reaction on a message (openapi `Reaction`).
class ReactionItem {
  const ReactionItem({
    required this.emoji,
    required this.userId,
    required this.createdAt,
  });

  factory ReactionItem.fromJson(Map<String, dynamic> json) {
    return ReactionItem(
      emoji: json['emoji'] is String ? json['emoji'] as String : '',
      userId: json['user_id'] is String ? json['user_id'] as String : '',
      createdAt: json['created_at'] is String
          ? DateTime.tryParse(json['created_at'] as String) ??
                DateTime.fromMillisecondsSinceEpoch(0)
          : DateTime.fromMillisecondsSinceEpoch(0),
    );
  }

  final String emoji;
  final String userId;
  final DateTime createdAt;
}

/// A persisted chat message (openapi `Message`). Messages are
/// stored in PostgreSQL before any live delivery (ADR-006); the
/// WebSocket is delivery only, never the source of truth. A deleted
/// message keeps its id and audit history; its body is no longer
/// returned, so the UI renders a tombstone instead of the text.
class ChatMessage {
  const ChatMessage({
    required this.id,
    required this.conversationId,
    required this.senderUserId,
    required this.body,
    required this.createdAt,
    this.status,
    this.replyToMessageId,
    this.clientIdempotencyKey,
    this.attachmentIds = const [],
    this.reactions = const [],
    this.isEdited = false,
    this.editedAt,
    this.isDeleted = false,
    this.deletedAt,
    this.isPinned = false,
  });

  factory ChatMessage.fromJson(Map<String, dynamic> json) {
    return ChatMessage(
      id: _string(json, 'id'),
      conversationId: _string(json, 'conversation_id'),
      senderUserId: _string(json, 'sender_user_id'),
      body: json['body'] is String ? json['body'] as String : '',
      createdAt: _dateTime(json, 'created_at'),
      status: json['status'] is String ? json['status'] as String : null,
      replyToMessageId: json['reply_to_message_id'] is String
          ? json['reply_to_message_id'] as String
          : null,
      clientIdempotencyKey: json['client_idempotency_key'] is String
          ? json['client_idempotency_key'] as String
          : null,
      attachmentIds: _stringList(json['attachment_ids']),
      reactions: _list(json['reactions'])
          .whereType<Map<String, dynamic>>()
          .map(ReactionItem.fromJson)
          .toList(growable: false),
      isEdited: _bool(json, 'is_edited'),
      editedAt: _optDateTime(json['edited_at']),
      isDeleted: _bool(json, 'is_deleted'),
      deletedAt: _optDateTime(json['deleted_at']),
      isPinned: _bool(json, 'is_pinned'),
    );
  }

  final String id;
  final String conversationId;
  final String senderUserId;
  final String body;
  final DateTime createdAt;
  final String? status;
  final String? replyToMessageId;
  final String? clientIdempotencyKey;
  final List<String> attachmentIds;
  final List<ReactionItem> reactions;
  final bool isEdited;
  final DateTime? editedAt;
  final bool isDeleted;
  final DateTime? deletedAt;
  final bool isPinned;

  /// What the UI shows for the body. Deleted messages show a
  /// tombstone, never a stale or invented body.
  String get displayBody => isDeleted ? 'This message was deleted.' : body;

  /// Distinct emoji on this message, in first-seen order.
  List<String> get distinctEmojis {
    final seen = <String>[];
    for (final r in reactions) {
      if (!seen.contains(r.emoji)) seen.add(r.emoji);
    }
    return seen;
  }

  int reactionCount(String emoji) =>
      reactions.where((r) => r.emoji == emoji).length;
}

/// Per-conversation unread counts (openapi `UnreadCountsResponse`).
class UnreadCounts {
  const UnreadCounts({required this.totalUnread, required this.byConversation});

  factory UnreadCounts.fromJson(Map<String, dynamic> json) {
    final byConversation = <String, int>{};
    final data = json['data'];
    if (data is List) {
      for (final entry in data.whereType<Map<String, dynamic>>()) {
        final id = entry['conversation_id'];
        final count = entry['unread_count'];
        if (id is String && count is int) byConversation[id] = count;
      }
    }
    return UnreadCounts(
      totalUnread: _int(json, 'total_unread', fallback: 0),
      byConversation: Map.unmodifiable(byConversation),
    );
  }

  final int totalUnread;
  final Map<String, int> byConversation;

  int forConversation(String conversationId) =>
      byConversation[conversationId] ?? 0;
}

/// Read state of one conversation for the requesting user
/// (openapi `ConversationReadState`).
class ConversationReadState {
  const ConversationReadState({
    required this.conversationId,
    required this.userId,
    required this.unreadCount,
    this.lastReadMessageId,
    this.lastReadAt,
  });

  factory ConversationReadState.fromJson(Map<String, dynamic> json) {
    return ConversationReadState(
      conversationId: _string(json, 'conversation_id'),
      userId: json['user_id'] is String ? json['user_id'] as String : '',
      unreadCount: _int(json, 'unread_count', fallback: 0),
      lastReadMessageId: json['last_read_message_id'] is String
          ? json['last_read_message_id'] as String
          : null,
      lastReadAt: _optDateTime(json['last_read_at']),
    );
  }

  final String conversationId;
  final String userId;
  final int unreadCount;
  final String? lastReadMessageId;
  final DateTime? lastReadAt;
}

/// A member of a conversation (openapi `ConversationMember`).
class ConversationMember {
  const ConversationMember({
    required this.userId,
    required this.role,
    required this.joinedAt,
    this.isRestricted = false,
    this.restrictedUntil,
    this.restrictedReason,
  });

  factory ConversationMember.fromJson(Map<String, dynamic> json) {
    return ConversationMember(
      userId: _string(json, 'user_id'),
      role: json['role'] is String ? json['role'] as String : 'member',
      joinedAt: _dateTime(json, 'joined_at'),
      isRestricted: _bool(json, 'is_restricted'),
      restrictedUntil: _optDateTime(json['restricted_until']),
      restrictedReason: json['restricted_reason'] is String
          ? json['restricted_reason'] as String
          : null,
    );
  }

  final String userId;
  final String role;
  final DateTime joinedAt;
  final bool isRestricted;
  final DateTime? restrictedUntil;
  final String? restrictedReason;
}

/// Notification preferences (openapi `NotificationPreferences`).
/// Quiet hours are local HH:MM in the user's timezone; null start
/// and end mean quiet hours are off.
class NotificationPreferences {
  const NotificationPreferences({
    required this.userId,
    required this.pushEnabled,
    required this.emailEnabled,
    required this.smsEnabled,
    required this.lockScreenPrivacy,
    required this.categories,
    required this.updatedAt,
    this.quietHoursStart,
    this.quietHoursEnd,
    this.quietHoursTimezone,
  });

  factory NotificationPreferences.fromJson(Map<String, dynamic> json) {
    final categories = <String, bool>{};
    final raw = json['categories'];
    if (raw is Map<String, dynamic>) {
      raw.forEach((key, value) {
        if (value is bool) categories[key] = value;
      });
    }
    return NotificationPreferences(
      userId: _string(json, 'user_id'),
      pushEnabled: _bool(json, 'push_enabled'),
      emailEnabled: _bool(json, 'email_enabled'),
      smsEnabled: _bool(json, 'sms_enabled'),
      lockScreenPrivacy: json['lock_screen_privacy'] is String
          ? json['lock_screen_privacy'] as String
          : 'minimal',
      categories: Map.unmodifiable(categories),
      updatedAt: _dateTime(json, 'updated_at'),
      quietHoursStart: json['quiet_hours_start'] is String
          ? json['quiet_hours_start'] as String
          : null,
      quietHoursEnd: json['quiet_hours_end'] is String
          ? json['quiet_hours_end'] as String
          : null,
      quietHoursTimezone: json['quiet_hours_timezone'] is String
          ? json['quiet_hours_timezone'] as String
          : null,
    );
  }

  final String userId;
  final bool pushEnabled;
  final bool emailEnabled;
  final bool smsEnabled;
  final String lockScreenPrivacy;
  final Map<String, bool> categories;
  final DateTime updatedAt;
  final String? quietHoursStart;
  final String? quietHoursEnd;
  final String? quietHoursTimezone;

  bool get quietHoursOn => quietHoursStart != null && quietHoursEnd != null;

  bool categoryEnabled(String category) => categories[category] ?? true;
}

/// One device registration (openapi `DeviceRegistration`). The push
/// token is write-only: accepted on registration, never returned,
/// never logged, never stored in the app.
class DeviceRegistration {
  const DeviceRegistration({
    required this.id,
    required this.userId,
    required this.installationId,
    required this.platform,
    required this.isRevoked,
    required this.lastSeenAt,
    required this.createdAt,
    this.deviceModel,
    this.appVersion,
    this.revokedAt,
  });

  factory DeviceRegistration.fromJson(Map<String, dynamic> json) {
    return DeviceRegistration(
      id: _string(json, 'id'),
      userId: _string(json, 'user_id'),
      installationId: _string(json, 'installation_id'),
      platform: json['platform'] is String ? json['platform'] as String : '',
      isRevoked: _bool(json, 'is_revoked'),
      lastSeenAt: _dateTime(json, 'last_seen_at'),
      createdAt: _dateTime(json, 'created_at'),
      deviceModel: json['device_model'] is String
          ? json['device_model'] as String
          : null,
      appVersion: json['app_version'] is String
          ? json['app_version'] as String
          : null,
      revokedAt: _optDateTime(json['revoked_at']),
    );
  }

  final String id;
  final String userId;
  final String installationId;
  final String platform;
  final bool isRevoked;
  final DateTime lastSeenAt;
  final DateTime createdAt;
  final String? deviceModel;
  final String? appVersion;
  final DateTime? revokedAt;
}

/// A student record, minimal fields for the family/staff flows
/// (openapi `Student`).
class StudentRecord {
  const StudentRecord({
    required this.id,
    required this.firstName,
    required this.lastName,
    required this.enrollmentStatus,
    this.admissionNumber,
    this.rollNumber,
    this.structureId,
    this.academicYearId,
    this.campusId,
    this.dateOfBirth,
  });

  factory StudentRecord.fromJson(Map<String, dynamic> json) {
    return StudentRecord(
      id: _string(json, 'id'),
      firstName: json['first_name'] is String
          ? json['first_name'] as String
          : '',
      lastName: json['last_name'] is String ? json['last_name'] as String : '',
      enrollmentStatus: json['enrollment_status'] is String
          ? json['enrollment_status'] as String
          : '',
      admissionNumber: json['admission_number'] is String
          ? json['admission_number'] as String
          : null,
      rollNumber: json['roll_number'] is String
          ? json['roll_number'] as String
          : null,
      structureId: json['structure_id'] is String
          ? json['structure_id'] as String
          : null,
      academicYearId: json['academic_year_id'] is String
          ? json['academic_year_id'] as String
          : null,
      campusId: json['campus_id'] is String
          ? json['campus_id'] as String
          : null,
      dateOfBirth: json['date_of_birth'] is String
          ? json['date_of_birth'] as String
          : null,
    );
  }

  final String id;
  final String firstName;
  final String lastName;
  final String enrollmentStatus;
  final String? admissionNumber;
  final String? rollNumber;
  final String? structureId;
  final String? academicYearId;
  final String? campusId;
  final String? dateOfBirth;

  String get displayName {
    final name = '$firstName $lastName'.trim();
    return name.isEmpty ? (admissionNumber ?? id) : name;
  }
}

/// Attendance summary for one student over a date range (openapi
/// `AttendanceSummary`). Percentages are derived from records,
/// never stored separately.
class AttendanceSummary {
  const AttendanceSummary({
    required this.studentId,
    required this.from,
    required this.to,
    required this.totalSessions,
    required this.present,
    required this.absent,
    required this.late,
    required this.excused,
    this.attendancePercentage,
  });

  factory AttendanceSummary.fromJson(Map<String, dynamic> json) {
    return AttendanceSummary(
      studentId: _string(json, 'student_id'),
      from: json['from'] is String ? json['from'] as String : '',
      to: json['to'] is String ? json['to'] as String : '',
      totalSessions: _int(json, 'total_sessions', fallback: 0),
      present: _int(json, 'present', fallback: 0),
      absent: _int(json, 'absent', fallback: 0),
      late: _int(json, 'late', fallback: 0),
      excused: _int(json, 'excused', fallback: 0),
      attendancePercentage: _optDouble(json, 'attendance_percentage'),
    );
  }

  final String studentId;
  final String from;
  final String to;
  final int totalSessions;
  final int present;
  final int absent;
  final int late;
  final int excused;
  final double? attendancePercentage;
}

/// An attendance session (openapi `AttendanceSession`).
class AttendanceSession {
  const AttendanceSession({
    required this.id,
    required this.structureId,
    required this.date,
    required this.startsAt,
    required this.status,
    this.timetableSlotId,
    this.markedByUserId,
  });

  factory AttendanceSession.fromJson(Map<String, dynamic> json) {
    return AttendanceSession(
      id: _string(json, 'id'),
      structureId: _string(json, 'structure_id'),
      date: json['date'] is String ? json['date'] as String : '',
      startsAt: json['starts_at'] is String ? json['starts_at'] as String : '',
      status: json['status'] is String ? json['status'] as String : '',
      timetableSlotId: json['timetable_slot_id'] is String
          ? json['timetable_slot_id'] as String
          : null,
      markedByUserId: json['marked_by_user_id'] is String
          ? json['marked_by_user_id'] as String
          : null,
    );
  }

  final String id;
  final String structureId;
  final String date;
  final String startsAt;
  final String status;
  final String? timetableSlotId;
  final String? markedByUserId;

  bool get isOpen => status == 'open';
  bool get isClosed => status == 'closed';
}

/// One marked attendance record (openapi `AttendanceRecord`).
/// Absent is distinct from excused and from a missing record.
class AttendanceRecord {
  const AttendanceRecord({
    required this.id,
    required this.sessionId,
    required this.studentId,
    required this.status,
    this.note,
    this.markedByUserId,
  });

  factory AttendanceRecord.fromJson(Map<String, dynamic> json) {
    return AttendanceRecord(
      id: _string(json, 'id'),
      sessionId: _string(json, 'session_id'),
      studentId: _string(json, 'student_id'),
      status: json['status'] is String ? json['status'] as String : '',
      note: json['note'] is String ? json['note'] as String : null,
      markedByUserId: json['marked_by_user_id'] is String
          ? json['marked_by_user_id'] as String
          : null,
    );
  }

  final String id;
  final String sessionId;
  final String studentId;
  final String status;
  final String? note;
  final String? markedByUserId;
}

/// A timetable slot (openapi `TimetableSlot`). `dayOfWeek` is
/// 1 = Monday through 7 = Sunday; times are HH:MM in the campus
/// timezone.
class TimetableSlot {
  const TimetableSlot({
    required this.id,
    required this.structureId,
    required this.subjectId,
    required this.staffUserId,
    required this.dayOfWeek,
    required this.startsAt,
    required this.endsAt,
    required this.status,
    this.room,
    this.academicYearId,
    this.termId,
  });

  factory TimetableSlot.fromJson(Map<String, dynamic> json) {
    return TimetableSlot(
      id: _string(json, 'id'),
      structureId: _string(json, 'structure_id'),
      subjectId: _string(json, 'subject_id'),
      staffUserId: _string(json, 'staff_user_id'),
      dayOfWeek: _int(json, 'day_of_week', fallback: 1),
      startsAt: json['starts_at'] is String ? json['starts_at'] as String : '',
      endsAt: json['ends_at'] is String ? json['ends_at'] as String : '',
      status: json['status'] is String ? json['status'] as String : '',
      room: json['room'] is String ? json['room'] as String : null,
      academicYearId: json['academic_year_id'] is String
          ? json['academic_year_id'] as String
          : null,
      termId: json['term_id'] is String ? json['term_id'] as String : null,
    );
  }

  final String id;
  final String structureId;
  final String subjectId;
  final String staffUserId;
  final int dayOfWeek;
  final String startsAt;
  final String endsAt;
  final String status;
  final String? room;
  final String? academicYearId;
  final String? termId;

  static const dayNames = <int, String>{
    1: 'Monday',
    2: 'Tuesday',
    3: 'Wednesday',
    4: 'Thursday',
    5: 'Friday',
    6: 'Saturday',
    7: 'Sunday',
  };

  String get dayName => dayNames[dayOfWeek] ?? 'Day $dayOfWeek';
}

/// One published mark on a report card (openapi `Mark`). Absent
/// marks are null, never zero (ADR-012).
class ReportMark {
  const ReportMark({
    required this.id,
    required this.assessmentId,
    required this.studentId,
    required this.absent,
    required this.corrected,
    this.marks,
    this.grade,
  });

  factory ReportMark.fromJson(Map<String, dynamic> json) {
    return ReportMark(
      id: _string(json, 'id'),
      assessmentId: _string(json, 'assessment_id'),
      studentId: _string(json, 'student_id'),
      absent: _bool(json, 'absent'),
      corrected: _bool(json, 'corrected'),
      marks: _optDouble(json, 'marks'),
      grade: json['grade'] is String ? json['grade'] as String : null,
    );
  }

  final String id;
  final String assessmentId;
  final String studentId;
  final bool absent;
  final bool corrected;
  final double? marks;
  final String? grade;
}

/// A report card for one student in one term (openapi
/// `ReportCard`). Only published assessments appear.
class ReportCard {
  const ReportCard({
    required this.studentId,
    required this.termId,
    required this.assessments,
    this.overallPercentage,
    this.overallGrade,
    this.rank,
  });

  factory ReportCard.fromJson(Map<String, dynamic> json) {
    return ReportCard(
      studentId: _string(json, 'student_id'),
      termId: _string(json, 'term_id'),
      assessments: _list(json['assessments'])
          .whereType<Map<String, dynamic>>()
          .map(ReportMark.fromJson)
          .toList(growable: false),
      overallPercentage: _optDouble(json, 'overall_percentage'),
      overallGrade: json['overall_grade'] is String
          ? json['overall_grade'] as String
          : null,
      rank: json['rank'] is int ? json['rank'] as int : null,
    );
  }

  final String studentId;
  final String termId;
  final List<ReportMark> assessments;
  final double? overallPercentage;
  final String? overallGrade;
  final int? rank;
}

/// One published assessment row on a transcript (openapi
/// `Transcript` entry).
class TranscriptEntry {
  const TranscriptEntry({
    required this.assessmentId,
    required this.subjectId,
    required this.title,
    required this.maxMarks,
    required this.absent,
    this.marks,
    this.grade,
  });

  factory TranscriptEntry.fromJson(Map<String, dynamic> json) {
    return TranscriptEntry(
      assessmentId: _string(json, 'assessment_id'),
      subjectId: _string(json, 'subject_id'),
      title: json['title'] is String ? json['title'] as String : '',
      maxMarks: _optDouble(json, 'max_marks') ?? 0,
      absent: _bool(json, 'absent'),
      marks: _optDouble(json, 'marks'),
      grade: json['grade'] is String ? json['grade'] as String : null,
    );
  }

  final String assessmentId;
  final String subjectId;
  final String title;
  final double maxMarks;
  final bool absent;
  final double? marks;
  final String? grade;
}

/// A transcript for one student (openapi `Transcript`). Only
/// published assessments appear; unpublished marks are never
/// exposed here.
class Transcript {
  const Transcript({
    required this.studentId,
    required this.academicYearId,
    required this.assessments,
    this.overallPercentage,
    this.overallGrade,
  });

  factory Transcript.fromJson(Map<String, dynamic> json) {
    return Transcript(
      studentId: _string(json, 'student_id'),
      academicYearId: _string(json, 'academic_year_id'),
      assessments: _list(json['assessments'])
          .whereType<Map<String, dynamic>>()
          .map(TranscriptEntry.fromJson)
          .toList(growable: false),
      overallPercentage: _optDouble(json, 'overall_percentage'),
      overallGrade: json['overall_grade'] is String
          ? json['overall_grade'] as String
          : null,
    );
  }

  final String studentId;
  final String academicYearId;
  final List<TranscriptEntry> assessments;
  final double? overallPercentage;
  final String? overallGrade;
}

/// The report card carries ids only; the transcript has the titles.
extension TranscriptTitles on Transcript? {
  String titleOf(String assessmentId) =>
      this?.assessments
          .where((e) => e.assessmentId == assessmentId && e.title.isNotEmpty)
          .firstOrNull
          ?.title ??
      'Assessment';
}

/// An academic structure: grade, section, programme, course,
/// semester, or batch (openapi `AcademicStructure`).
class AcademicStructure {
  const AcademicStructure({
    required this.id,
    required this.name,
    required this.kind,
    this.code,
    this.parentId,
    this.academicYearId,
    this.campusId,
  });

  factory AcademicStructure.fromJson(Map<String, dynamic> json) {
    return AcademicStructure(
      id: _string(json, 'id'),
      name: json['name'] is String ? json['name'] as String : '',
      kind: json['kind'] is String ? json['kind'] as String : '',
      code: json['code'] is String ? json['code'] as String : null,
      parentId: json['parent_id'] is String
          ? json['parent_id'] as String
          : null,
      academicYearId: json['academic_year_id'] is String
          ? json['academic_year_id'] as String
          : null,
      campusId: json['campus_id'] is String
          ? json['campus_id'] as String
          : null,
    );
  }

  final String id;
  final String name;
  final String kind;
  final String? code;
  final String? parentId;
  final String? academicYearId;
  final String? campusId;

  String get displayName =>
      code != null && code!.isNotEmpty ? '$name ($code)' : name;
}

/// One roster entry: a student on a structure (openapi
/// `RosterEntry`). Only `active` members appear on attendance and
/// assessment candidate lists.
class RosterEntry {
  const RosterEntry({
    required this.id,
    required this.structureId,
    required this.studentId,
    required this.academicYearId,
    required this.status,
  });

  factory RosterEntry.fromJson(Map<String, dynamic> json) {
    return RosterEntry(
      id: _string(json, 'id'),
      structureId: _string(json, 'structure_id'),
      studentId: _string(json, 'student_id'),
      academicYearId: _string(json, 'academic_year_id'),
      status: json['status'] is String ? json['status'] as String : '',
    );
  }

  final String id;
  final String structureId;
  final String studentId;
  final String academicYearId;
  final String status;

  bool get isActive => status == 'active';
}

/// A term inside an academic year (openapi `Term`).
class TermItem {
  const TermItem({
    required this.id,
    required this.academicYearId,
    required this.name,
    required this.startsOn,
    required this.endsOn,
    required this.status,
  });

  factory TermItem.fromJson(Map<String, dynamic> json) {
    return TermItem(
      id: _string(json, 'id'),
      academicYearId: _string(json, 'academic_year_id'),
      name: json['name'] is String ? json['name'] as String : '',
      startsOn: json['starts_on'] is String ? json['starts_on'] as String : '',
      endsOn: json['ends_on'] is String ? json['ends_on'] as String : '',
      status: json['status'] is String ? json['status'] as String : '',
    );
  }

  final String id;
  final String academicYearId;
  final String name;
  final String startsOn;
  final String endsOn;
  final String status;

  bool get isActive => status == 'active';
}

/// An assessment (openapi `Assessment`). Teacher-created tests and
/// formal exams share this one marks model (ADR-012).
class AssessmentItem {
  const AssessmentItem({
    required this.id,
    required this.structureId,
    required this.subjectId,
    required this.kind,
    required this.status,
    required this.maxMarks,
    required this.heldOn,
    this.title,
    this.gradingSchemeId,
  });

  factory AssessmentItem.fromJson(Map<String, dynamic> json) {
    return AssessmentItem(
      id: _string(json, 'id'),
      structureId: _string(json, 'structure_id'),
      subjectId: _string(json, 'subject_id'),
      kind: json['kind'] is String ? json['kind'] as String : '',
      status: json['status'] is String ? json['status'] as String : '',
      maxMarks: _optDouble(json, 'max_marks') ?? 0,
      heldOn: json['held_on'] is String ? json['held_on'] as String : '',
      title: json['title'] is String ? json['title'] as String : null,
      gradingSchemeId: json['grading_scheme_id'] is String
          ? json['grading_scheme_id'] as String
          : null,
    );
  }

  final String id;
  final String structureId;
  final String subjectId;
  final String kind;
  final String status;
  final double maxMarks;
  final String heldOn;
  final String? title;
  final String? gradingSchemeId;

  bool get isModerated => status == 'moderated';
}

/// An attendance correction request (openapi
/// `AttendanceCorrection`). `requested` awaits approval; approving
/// applies the requested status to the record.
class AttendanceCorrection {
  const AttendanceCorrection({
    required this.id,
    required this.sessionId,
    required this.studentId,
    required this.requestedStatus,
    required this.status,
    this.reason,
    this.requestedByUserId,
    this.decidedByUserId,
  });

  factory AttendanceCorrection.fromJson(Map<String, dynamic> json) {
    return AttendanceCorrection(
      id: _string(json, 'id'),
      sessionId: _string(json, 'session_id'),
      studentId: _string(json, 'student_id'),
      requestedStatus: json['requested_status'] is String
          ? json['requested_status'] as String
          : '',
      status: json['status'] is String ? json['status'] as String : '',
      reason: json['reason'] is String ? json['reason'] as String : null,
      requestedByUserId: json['requested_by_user_id'] is String
          ? json['requested_by_user_id'] as String
          : null,
      decidedByUserId: json['decided_by_user_id'] is String
          ? json['decided_by_user_id'] as String
          : null,
    );
  }

  final String id;
  final String sessionId;
  final String studentId;
  final String requestedStatus;
  final String status;
  final String? reason;
  final String? requestedByUserId;
  final String? decidedByUserId;

  bool get isRequested => status == 'requested';
}

/// A timetable substitution request (openapi `Substitution`).
class SubstitutionItem {
  const SubstitutionItem({
    required this.id,
    required this.slotId,
    required this.absentStaffUserId,
    required this.substituteStaffUserId,
    required this.date,
    required this.status,
    this.approvedByUserId,
  });

  factory SubstitutionItem.fromJson(Map<String, dynamic> json) {
    return SubstitutionItem(
      id: _string(json, 'id'),
      slotId: _string(json, 'slot_id'),
      absentStaffUserId: _string(json, 'absent_staff_user_id'),
      substituteStaffUserId: _string(json, 'substitute_staff_user_id'),
      date: json['date'] is String ? json['date'] as String : '',
      status: json['status'] is String ? json['status'] as String : '',
      approvedByUserId: json['approved_by_user_id'] is String
          ? json['approved_by_user_id'] as String
          : null,
    );
  }

  final String id;
  final String slotId;
  final String absentStaffUserId;
  final String substituteStaffUserId;
  final String date;
  final String status;
  final String? approvedByUserId;

  bool get isRequested => status == 'requested';
}

/// An admissions application (openapi `Application`). Only
/// `submitted` or `under_review` applications may be decided.
class AdmissionApplication {
  const AdmissionApplication({
    required this.id,
    required this.applicantFirstName,
    required this.applicantLastName,
    required this.applyingForStructureId,
    required this.academicYearId,
    required this.dateOfBirth,
    required this.status,
    this.decidedAt,
    this.decidedByUserId,
  });

  factory AdmissionApplication.fromJson(Map<String, dynamic> json) {
    return AdmissionApplication(
      id: _string(json, 'id'),
      applicantFirstName: json['applicant_first_name'] is String
          ? json['applicant_first_name'] as String
          : '',
      applicantLastName: json['applicant_last_name'] is String
          ? json['applicant_last_name'] as String
          : '',
      applyingForStructureId: _string(json, 'applying_for_structure_id'),
      academicYearId: _string(json, 'academic_year_id'),
      dateOfBirth: json['date_of_birth'] is String
          ? json['date_of_birth'] as String
          : '',
      status: json['status'] is String ? json['status'] as String : '',
      decidedAt: _optDateTime(json['decided_at']),
      decidedByUserId: json['decided_by_user_id'] is String
          ? json['decided_by_user_id'] as String
          : null,
    );
  }

  final String id;
  final String applicantFirstName;
  final String applicantLastName;
  final String applyingForStructureId;
  final String academicYearId;
  final String dateOfBirth;
  final String status;
  final DateTime? decidedAt;
  final String? decidedByUserId;

  String get applicantName => '$applicantFirstName $applicantLastName'.trim();

  bool get isDecidable => status == 'submitted' || status == 'under_review';
}

/// A guardian record (`GET /api/v1/guardians`). The link-child
/// flow shows the caller's own record; the server scopes the list
/// to the guardians the caller may see.
class GuardianRecord {
  const GuardianRecord({
    required this.id,
    required this.firstName,
    required this.lastName,
    this.email,
    this.phone,
    this.userId,
  });

  factory GuardianRecord.fromJson(Map<String, dynamic> json) {
    return GuardianRecord(
      id: _string(json, 'id'),
      firstName: json['first_name'] is String
          ? json['first_name'] as String
          : '',
      lastName: json['last_name'] is String ? json['last_name'] as String : '',
      email: json['email'] is String ? json['email'] as String : null,
      phone: json['phone'] is String ? json['phone'] as String : null,
      userId: json['user_id'] is String ? json['user_id'] as String : null,
    );
  }

  final String id;
  final String firstName;
  final String lastName;
  final String? email;
  final String? phone;
  final String? userId;

  String get displayName => '$firstName $lastName'.trim();
}
