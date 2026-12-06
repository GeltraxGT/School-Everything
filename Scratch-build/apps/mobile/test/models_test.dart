import 'package:flutter_test/flutter_test.dart';
import 'package:school_platform/core/auth/auth_state.dart';
import 'package:school_platform/core/models/models.dart';

Map<String, dynamic> userJson({String id = 'u-1'}) => {
      'id': id,
      'email': 'riya@example.school',
      'display_name': 'Riya Singh',
      'status': 'active',
      'created_at': '2026-12-01T00:00:00Z',
      'updated_at': '2026-12-01T00:00:00Z',
    };

Map<String, dynamic> membershipJson({
  String id = 'm-1',
  String tenantId = 't-1',
  String tenantName = 'Greenwood High',
  List<String> roles = const ['parent'],
}) =>
    {
      'id': id,
      'user_id': 'u-1',
      'tenant_id': tenantId,
      'tenant_name': tenantName,
      'roles': [
        for (final role in roles)
          {
            'role': role,
            'scope_type': 'tenant',
            'scope_id': tenantId,
            'permissions': ['students.record.read'],
          },
      ],
      'status': 'active',
    };

Map<String, dynamic> sessionJson({String id = 's-1', String tenantId = 't-1'}) => {
      'id': id,
      'user_id': 'u-1',
      'tenant_id': tenantId,
      'created_at': '2026-12-06T00:00:00Z',
      'expires_at': '2026-12-13T00:00:00Z',
      'device_label': 'Pixel 8',
      'is_current': true,
    };

Map<String, dynamic> loginJson({String? activeTenantId = 't-1'}) => {
      'user': userJson(),
      'session': sessionJson(),
      'memberships': [membershipJson()],
      'csrf_token': 'csrf-1',
      'active_tenant_id': activeTenantId,
    };

Map<String, dynamic> meJson({String? activeTenantId = 't-1'}) => {
      'user': userJson(),
      'memberships': [membershipJson()],
      'roles_in_active_tenant': [
        {
          'role': 'parent',
          'scope_type': 'tenant',
          'scope_id': 't-1',
          'permissions': ['students.record.read'],
        },
      ],
      'active_tenant_id': activeTenantId,
    };

void main() {
  group('LoginResponse', () {
    test('parses a login with an active tenant', () {
      final login = LoginResponse.fromJson(loginJson());
      expect(login.hasActiveTenant, isTrue);
      expect(login.user.email, 'riya@example.school');
      expect(login.csrfToken, 'csrf-1');
      expect(login.memberships, hasLength(1));
      expect(login.memberships.first.tenantName, 'Greenwood High');
    });

    test('a null active tenant means the picker must run', () {
      final login = LoginResponse.fromJson(loginJson(activeTenantId: null));
      expect(login.hasActiveTenant, isFalse);
    });

    test('throws on a missing required field instead of a silent null', () {
      final broken = loginJson()..remove('user');
      expect(() => LoginResponse.fromJson(broken), throwsFormatException);
    });
  });

  group('MeResponse', () {
    test('resolves the active membership and its permissions', () {
      final me = MeResponse.fromJson(meJson());
      expect(me.activeTenantId, 't-1');
      expect(me.activeMembership?.tenantName, 'Greenwood High');
      expect(me.activePermissions, contains('students.record.read'));
    });

    test('a null active tenant resolves no membership', () {
      final me = MeResponse.fromJson(meJson(activeTenantId: null));
      expect(me.activeMembership, isNull);
      expect(me.activePermissions, isEmpty);
    });
  });

  group('Membership', () {
    test('collects role names and permissions across roles', () {
      final membership = Membership.fromJson(membershipJson(roles: ['teacher', 'parent']));
      expect(membership.roleNames, containsAll(['teacher', 'parent']));
      expect(membership.isActive, isTrue);
    });
  });

  group('SessionInfo', () {
    test('reports expiry from expires_at', () {
      final expired = SessionInfo.fromJson(
        sessionJson()..['expires_at'] = '2020-01-01T00:00:00Z',
      );
      expect(expired.isExpired, isTrue);
      final live = SessionInfo.fromJson(sessionJson());
      expect(live.isExpired, isFalse);
    });
  });

  group('audienceFor', () {
    test('parent membership gets the family shell', () {
      final me = MeResponse.fromJson(meJson());
      expect(audienceFor(me), HomeAudience.family);
    });

    test('teacher membership gets the staff shell', () {
      final me = MeResponse.fromJson({
        'user': userJson(),
        'memberships': [membershipJson(roles: ['teacher'])],
        'roles_in_active_tenant': [
          {
            'role': 'teacher',
            'scope_type': 'tenant',
            'scope_id': 't-1',
            'permissions': ['attendance.mark'],
          },
        ],
        'active_tenant_id': 't-1',
      });
      expect(audienceFor(me), HomeAudience.staff);
    });

    test('staff wins when a user holds both family and staff roles', () {
      final me = MeResponse.fromJson({
        'user': userJson(),
        'memberships': [membershipJson(roles: ['parent', 'teacher'])],
        'roles_in_active_tenant': [],
        'active_tenant_id': 't-1',
      });
      expect(audienceFor(me), HomeAudience.staff);
    });
  });
}
