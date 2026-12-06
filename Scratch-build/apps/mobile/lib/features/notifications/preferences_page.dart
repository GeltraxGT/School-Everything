import 'package:flutter/foundation.dart';
import 'package:flutter/material.dart';
import 'package:uuid/uuid.dart';

import '../../core/auth/biometric_unlock.dart';
import '../../core/errors/api_error.dart';
import '../../core/models/models.dart';
import '../../core/network/api_client.dart';
import '../../core/notifications/notification_service.dart';
import '../home/section_placeholder.dart';
import 'inbox_repository.dart';

/// Notification preference categories the server recognises
/// (openapi `Notification.category`).
const notificationCategories = [
  'message',
  'assessment',
  'attendance',
  'admissions',
  'finance',
  'announcement',
  'system',
];

/// Notification preferences page: quiet hours, per-category
/// opt-outs, channel toggles, lock-screen privacy, and device
/// registrations.
///
/// Device registration wires through the existing FCM setup: the
/// page reads the token from the [NotificationService] the app
/// already runs (real FCM when Firebase config is present at build
/// time, fake otherwise) and registers it with
/// `POST /api/v1/notifications/devices`. The server-side adapter is
/// fake (no real FCM credentials anywhere); registration still
/// records the device so delivery can be traced. The token is
/// write-only and is never shown, logged, or stored by the app.
/// Revoking a device is a high-risk action: when a [biometric]
/// step-up is available the page asks for it first.
class NotificationPreferencesPage extends StatefulWidget {
  const NotificationPreferencesPage({
    super.key,
    required this.apiClient,
    this.notificationService,
    this.biometric,
  });

  final ApiClient apiClient;
  final NotificationService? notificationService;
  final BiometricUnlock? biometric;

  @override
  State<NotificationPreferencesPage> createState() =>
      _NotificationPreferencesPageState();
}

class _NotificationPreferencesPageState
    extends State<NotificationPreferencesPage> {
  late final InboxRepository _repo;
  NotificationPreferences? _prefs;
  List<DeviceRegistration> _devices = const [];
  ApiError? _error;
  bool _loading = true;
  bool _saving = false;
  String? _deviceMessage;

  final _quietStart = TextEditingController();
  final _quietEnd = TextEditingController();
  final _quietTimezone = TextEditingController();

  @override
  void initState() {
    super.initState();
    _repo = InboxRepository(apiClient: widget.apiClient);
    _load();
  }

  @override
  void dispose() {
    _quietStart.dispose();
    _quietEnd.dispose();
    _quietTimezone.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final prefs = await _repo.fetchPreferences();
      final devices = await _repo.fetchDevices();
      if (!mounted) return;
      setState(() {
        _prefs = prefs;
        _devices = devices;
        _quietStart.text = prefs.quietHoursStart ?? '';
        _quietEnd.text = prefs.quietHoursEnd ?? '';
        _quietTimezone.text = prefs.quietHoursTimezone ?? '';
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
        _error = ApiError(
          code: 'platform.offline',
          module: 'platform',
          message: e.message,
        );
        _loading = false;
      });
    }
  }

  Future<void> _save(
    Future<NotificationPreferences> Function() update,
  ) async {
    setState(() => _saving = true);
    try {
      final prefs = await update();
      if (!mounted) return;
      setState(() {
        _prefs = prefs;
        _saving = false;
      });
    } on ApiError catch (e) {
      if (!mounted) return;
      setState(() => _saving = false);
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text(e.message)),
      );
    }
  }

  Future<void> _saveQuietHours() async {
    final start = _quietStart.text.trim();
    final end = _quietEnd.text.trim();
    final timezone = _quietTimezone.text.trim();
    if (start.isEmpty && end.isEmpty) {
      await _save(() => _repo.updatePreferences(clearQuietHours: true));
      return;
    }
    if (start.isEmpty || end.isEmpty) {
      ScaffoldMessenger.of(context).showSnackBar(
        const SnackBar(
          content: Text(
            'Quiet hours need both a start and an end time (HH:MM).',
          ),
        ),
      );
      return;
    }
    await _save(
      () => _repo.updatePreferences(
        quietHoursStart: start,
        quietHoursEnd: end,
        quietHoursTimezone: timezone.isEmpty ? null : timezone,
      ),
    );
  }

  Future<void> _registerThisDevice() async {
    final service = widget.notificationService;
    final token = service?.deviceToken;
    if (token == null || token.isEmpty) {
      setState(() {
        _deviceMessage =
            'No push token on this device yet. Push is off until Firebase is configured at build time; the inbox still works over REST.';
      });
      return;
    }
    setState(() => _deviceMessage = null);
    try {
      // Platform from the runtime target, not a literal: an iOS
      // install must register as ios or the server's push routing
      // (and the one-registration-per-platform rule) is wrong.
      final platform = switch (defaultTargetPlatform) {
        TargetPlatform.iOS => 'ios',
        TargetPlatform.android => 'android',
        _ => 'web',
      };
      final device = await _repo.registerDevice(
        installationId: const Uuid().v4(),
        platform: platform,
        deviceToken: token,
        appVersion: '0.1.0',
      );
      if (!mounted) return;
      setState(() {
        _devices = [..._devices, device];
        _deviceMessage = 'Device registered for push delivery.';
      });
    } on ApiError catch (e) {
      if (!mounted) return;
      setState(() => _deviceMessage = e.message);
    }
  }

  Future<void> _revokeDevice(DeviceRegistration device) async {
    final biometric = widget.biometric;
    if (biometric != null) {
      final ok = await biometric.authenticate(
        reason: 'Confirm it is you before revoking this device.',
      );
      if (!ok) return;
    }
    try {
      await _repo.revokeDevice(device.id);
      if (!mounted) return;
      setState(() {
        _devices = _devices
            .map(
              (d) => d.id == device.id
                  ? DeviceRegistration(
                      id: d.id,
                      userId: d.userId,
                      installationId: d.installationId,
                      platform: d.platform,
                      isRevoked: true,
                      lastSeenAt: d.lastSeenAt,
                      createdAt: d.createdAt,
                      deviceModel: d.deviceModel,
                      appVersion: d.appVersion,
                      revokedAt: DateTime.now(),
                    )
                  : d,
            )
            .toList(growable: false);
        _deviceMessage = 'Device revoked. It will no longer receive push.';
      });
    } on ApiError catch (e) {
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text(e.message)),
        );
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Notification preferences')),
      body: _loading
          ? const Center(child: CircularProgressIndicator())
          : _error != null
              ? SectionPlaceholder(
                  title: 'Could not load preferences',
                  body: _error!.message,
                  state: _error!.code == 'platform.offline'
                      ? SectionState.offline
                      : SectionState.error,
                  onRetry: _load,
                )
              : _prefs == null
                  ? const SectionPlaceholder(
                      title: 'No preferences',
                      body: 'Your notification preferences could not be loaded.',
                      state: SectionState.empty,
                    )
                  : ListView(
                      padding: const EdgeInsets.all(16),
                      children: [
                        const Text(
                          'Channels',
                          style: TextStyle(fontWeight: FontWeight.bold),
                        ),
                        SwitchListTile(
                          title: const Text('Push notifications'),
                          value: _prefs!.pushEnabled,
                          onChanged: _saving
                              ? null
                              : (value) => _save(
                                    () => _repo.updatePreferences(
                                      pushEnabled: value,
                                    ),
                                  ),
                        ),
                        SwitchListTile(
                          title: const Text('Email'),
                          value: _prefs!.emailEnabled,
                          onChanged: _saving
                              ? null
                              : (value) => _save(
                                    () => _repo.updatePreferences(
                                      emailEnabled: value,
                                    ),
                                  ),
                        ),
                        SwitchListTile(
                          title: const Text('SMS'),
                          value: _prefs!.smsEnabled,
                          onChanged: _saving
                              ? null
                              : (value) => _save(
                                    () => _repo.updatePreferences(
                                      smsEnabled: value,
                                    ),
                                  ),
                        ),
                        const SizedBox(height: 8),
                        const Text(
                          'Lock-screen privacy',
                          style: TextStyle(fontWeight: FontWeight.bold),
                        ),
                        RadioGroup<String>(
                          groupValue: _prefs!.lockScreenPrivacy,
                          onChanged: (value) {
                            if (_saving || value == null) return;
                            _save(
                              () => _repo.updatePreferences(
                                lockScreenPrivacy: value,
                              ),
                            );
                          },
                          child: const Column(
                            children: [
                              RadioListTile<String>(
                                title: Text('Minimal'),
                                subtitle: Text(
                                  'Only that a notification arrived.',
                                ),
                                value: 'minimal',
                              ),
                              RadioListTile<String>(
                                title: Text('Full'),
                                subtitle: Text('Title and body on the lock screen.'),
                                value: 'full',
                              ),
                            ],
                          ),
                        ),
                        const SizedBox(height: 8),
                        const Text(
                          'Quiet hours',
                          style: TextStyle(fontWeight: FontWeight.bold),
                        ),
                        const Text(
                          'Notifications are held during quiet hours. '
                          'Leave both times empty to turn quiet hours off.',
                        ),
                        const SizedBox(height: 8),
                        Row(
                          children: [
                            Expanded(
                              child: TextField(
                                controller: _quietStart,
                                decoration: const InputDecoration(
                                  labelText: 'Start (HH:MM)',
                                  border: OutlineInputBorder(),
                                ),
                              ),
                            ),
                            const SizedBox(width: 8),
                            Expanded(
                              child: TextField(
                                controller: _quietEnd,
                                decoration: const InputDecoration(
                                  labelText: 'End (HH:MM)',
                                  border: OutlineInputBorder(),
                                ),
                              ),
                            ),
                          ],
                        ),
                        const SizedBox(height: 8),
                        TextField(
                          controller: _quietTimezone,
                          decoration: const InputDecoration(
                            labelText: 'Timezone (IANA, e.g. Asia/Kolkata)',
                            border: OutlineInputBorder(),
                          ),
                        ),
                        const SizedBox(height: 8),
                        FilledButton(
                          onPressed: _saving ? null : _saveQuietHours,
                          child: const Text('Save quiet hours'),
                        ),
                        const SizedBox(height: 16),
                        const Text(
                          'Categories',
                          style: TextStyle(fontWeight: FontWeight.bold),
                        ),
                        const Text(
                          'Turn a category off to stop its notifications. '
                          'Categories not listed here use the institution default.',
                        ),
                        for (final category in notificationCategories)
                          SwitchListTile(
                            title: Text(category),
                            value: _prefs!.categoryEnabled(category),
                            onChanged: _saving
                                ? null
                                : (value) => _save(
                                      () => _repo.updatePreferences(
                                        categories: {category: value},
                                      ),
                                    ),
                          ),
                        const SizedBox(height: 16),
                        const Text(
                          'Devices',
                          style: TextStyle(fontWeight: FontWeight.bold),
                        ),
                        const Text(
                          'Devices registered for push delivery. '
                          'The server-side push adapter is a fake for now: '
                          'no real FCM credentials exist, so delivery is '
                          'traced but not sent to a real provider.',
                        ),
                        const SizedBox(height: 8),
                        FilledButton(
                          onPressed: _registerThisDevice,
                          child: const Text('Register this device'),
                        ),
                        if (_deviceMessage != null) ...[
                          const SizedBox(height: 8),
                          Text(_deviceMessage!),
                        ],
                        for (final device in _devices)
                          ListTile(
                            title: Text(
                              '${device.platform} — ${device.deviceModel ?? 'unknown model'}',
                            ),
                            subtitle: Text(
                              device.isRevoked
                                  ? 'Revoked'
                                  : 'Active since ${device.createdAt.toLocal()}',
                            ),
                            trailing: device.isRevoked
                                ? null
                                : TextButton(
                                    onPressed: () => _revokeDevice(device),
                                    child: const Text('Revoke'),
                                  ),
                          ),
                        if (_devices.isEmpty)
                          const Text('No devices registered yet.'),
                      ],
                    ),
    );
  }
}
