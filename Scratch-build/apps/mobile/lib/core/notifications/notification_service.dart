import 'dart:async';

import 'package:firebase_core/firebase_core.dart';
import 'package:firebase_messaging/firebase_messaging.dart';
import 'package:flutter_local_notifications/flutter_local_notifications.dart';

/// Push and local notification wiring (spec §3 H, ADR-007).
///
/// Boundaries, stated plainly:
/// - No Firebase credentials live in this repo. `google-services.json`
///   (Android) and `GoogleService-Info.plist` (iOS) are added at
///   build time from the deployment secret store and are gitignored.
///   Without them, [RealNotificationService.initialise] throws and
///   the app runs with [FakeNotificationService]: inbox
///   reconciliation over REST still works, push does not.
/// - Service-account and APNs credentials are server-side only. The
///   app never sees them.
/// - Push bodies carry minimal sensitive content. The app fetches
///   the full record through the authorised inbox endpoint after a
///   tap, and reconciles on reconnect because push delivery is not
///   guaranteed.
/// - Device registration (token upload, rotation, revocation) has
///   no contracted endpoint yet in openapi v0.2.0-phase2. The token
///   is exposed through [deviceToken] so the Phase 3 unit can wire
///   registration the moment the contract lands. Until then the
///   token is held in memory and never sent anywhere.
abstract class NotificationService {
  /// The current FCM token, if push is initialised. Null otherwise.
  String? get deviceToken;

  Stream<RemoteMessage> get onMessageOpened;
  Stream<RemoteMessage> get onForegroundMessage;

  Future<void> initialise();
  Future<bool> requestPermission();
  Future<void> showLocal({
    required String title,
    required String body,
    String? deepLink,
  });
  Future<void> dispose();
}

/// Production implementation. Firebase initialisation needs the
/// platform config files described above; without them
/// `Firebase.initializeApp` throws, and the caller falls back to
/// the fake.
class RealNotificationService implements NotificationService {
  RealNotificationService({FirebaseMessaging? messaging})
      : _messaging = messaging ?? FirebaseMessaging.instance;

  final FirebaseMessaging _messaging;
  final FlutterLocalNotificationsPlugin _local =
      FlutterLocalNotificationsPlugin();
  final StreamController<RemoteMessage> _openedController =
      StreamController<RemoteMessage>.broadcast();
  final StreamController<RemoteMessage> _foregroundController =
      StreamController<RemoteMessage>.broadcast();
  StreamSubscription<RemoteMessage>? _openedSub;
  StreamSubscription<RemoteMessage>? _foregroundSub;

  @override
  String? deviceToken;

  @override
  Stream<RemoteMessage> get onMessageOpened => _openedController.stream;

  @override
  Stream<RemoteMessage> get onForegroundMessage => _foregroundController.stream;

  @override
  Future<void> initialise() async {
    await Firebase.initializeApp();
    await _local.initialize(
      settings: const InitializationSettings(
        android: AndroidInitializationSettings('@mipmap/ic_launcher'),
        iOS: DarwinInitializationSettings(),
      ),
      onDidReceiveNotificationResponse: (response) {
        final payload = response.payload;
        if (payload != null && payload.isNotEmpty) {
          _openedController.add(
            RemoteMessage(data: {'deep_link': payload}),
          );
        }
      },
    );
    await _messaging.register();
    _messaging.onRegistered.listen((token) {
      deviceToken = token;
    });
    _openedSub = FirebaseMessaging.onMessageOpenedApp.listen(_openedController.add);
    _foregroundSub = FirebaseMessaging.onMessage.listen((message) {
      _foregroundController.add(message);
      showLocal(
        title: message.notification?.title ?? '',
        body: message.notification?.body ?? '',
        deepLink: message.data['deep_link'] as String?,
      );
    });
  }

  @override
  Future<bool> requestPermission() async {
    final settings = await _messaging.requestPermission(
      alert: true,
      badge: true,
      sound: true,
    );
    return settings.authorizationStatus == AuthorizationStatus.authorized ||
        settings.authorizationStatus == AuthorizationStatus.provisional;
  }

  @override
  Future<void> showLocal({
    required String title,
    required String body,
    String? deepLink,
  }) async {
    await _local.show(
      id: DateTime.now().millisecondsSinceEpoch ~/ 1000,
      title: title,
      body: body,
      notificationDetails: const NotificationDetails(
        android: AndroidNotificationDetails(
          'school_platform_default',
          'School updates',
          importance: Importance.defaultImportance,
        ),
        iOS: DarwinNotificationDetails(),
      ),
      payload: deepLink,
    );
  }

  @override
  Future<void> dispose() async {
    await _openedSub?.cancel();
    await _foregroundSub?.cancel();
    await _openedController.close();
    await _foregroundController.close();
  }
}

/// Stand-in for tests, previews, and builds without Firebase
/// config. Records what the app asked it to show and lets tests
/// drive message taps without a device or a Firebase project.
class FakeNotificationService implements NotificationService {
  final StreamController<RemoteMessage> _openedController =
      StreamController<RemoteMessage>.broadcast();
  final StreamController<RemoteMessage> _foregroundController =
      StreamController<RemoteMessage>.broadcast();

  final List<({String title, String body, String? deepLink})> shown = [];

  @override
  String? deviceToken = 'fake-device-token';

  @override
  Stream<RemoteMessage> get onMessageOpened => _openedController.stream;

  @override
  Stream<RemoteMessage> get onForegroundMessage => _foregroundController.stream;

  @override
  Future<void> initialise() async {}

  @override
  Future<bool> requestPermission() async => true;

  @override
  Future<void> showLocal({
    required String title,
    required String body,
    String? deepLink,
  }) async {
    shown.add((title: title, body: body, deepLink: deepLink));
  }

  void simulateOpened(RemoteMessage message) => _openedController.add(message);
  void simulateForeground(RemoteMessage message) => _foregroundController.add(message);

  @override
  Future<void> dispose() async {
    await _openedController.close();
    await _foregroundController.close();
  }
}
