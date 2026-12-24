import 'dart:async';

import 'package:connectivity_plus/connectivity_plus.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:school_platform/core/errors/api_error.dart';
import 'package:school_platform/core/network/connectivity_monitor.dart';
import 'package:school_platform/theme/theme_mode.dart';

import 'bento_live_test.dart' show routerWithBento;

/// A phone whose network signal the test sends by hand.
class _Phone implements Connectivity {
  final signal = StreamController<List<ConnectivityResult>>.broadcast();

  @override
  Future<List<ConnectivityResult>> checkConnectivity() async => [
    ConnectivityResult.wifi,
  ];

  @override
  Stream<List<ConnectivityResult>> get onConnectivityChanged => signal.stream;

  @override
  dynamic noSuchMethod(Invocation invocation) => super.noSuchMethod(invocation);
}

void main() {
  const none = [ConnectivityResult.none];

  Future<(ConnectivityMonitor, _Phone)> start(
    Future<void> Function() ping,
  ) async {
    final phone = _Phone();
    final monitor = ConnectivityMonitor(connectivity: phone, ping: ping);
    await monitor.start();
    return (monitor, phone);
  }

  testWidgets('comes back by itself when the phone never says so', (t) async {
    var up = false;
    final (monitor, phone) = await start(() async {
      if (!up) throw const TransportException('down');
    });
    phone.signal.add(none);
    await t.pump();
    expect(monitor.isOnline, isFalse);
    up = true;
    await t.pump(ConnectivityMonitor.retryEvery);
    await t.pump();
    expect(monitor.isOnline, isTrue);
    unawaited(monitor.dispose());
  });

  testWidgets('stays online while the server answers, even with an error', (
    t,
  ) async {
    final (monitor, phone) = await start(
      () async => throw const ApiError(
        code: 'platform.degraded',
        module: 'platform',
        message: 'busy',
      ),
    );
    phone.signal.add(none);
    await t.pump();
    expect(monitor.isOnline, isTrue);
    unawaited(monitor.dispose());
  });

  testWidgets('a server that never answers counts as offline', (t) async {
    final (monitor, phone) = await start(() => Completer<void>().future);
    phone.signal.add(none);
    await t.pump(const Duration(seconds: 6));
    expect(monitor.isOnline, isFalse);
    phone.signal.add([ConnectivityResult.wifi]);
    await t.pump();
    expect(monitor.isOnline, isTrue);
    unawaited(monitor.dispose());
  });

  testWidgets('the note comes and goes, and is not red', (t) async {
    t.view.physicalSize = const Size(375, 667);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final monitor = ConnectivityMonitor(connectivity: _Phone());
    final router = await routerWithBento(
      ThemeModeController(),
      connectivity: monitor,
    );
    await t.pumpWidget(MaterialApp.router(routerConfig: router));
    await t.pumpAndSettle();
    final note = find.textContaining('No internet');
    expect(note, findsNothing);
    monitor.setOnlineForTest(false);
    await t.pumpAndSettle();
    expect(note, findsOneWidget);
    final box = t.widget<Container>(
      find.ancestor(of: note, matching: find.byType(Container)).first,
    );
    final colors = schoolColorsOf(t.element(note));
    expect(
      (box.decoration! as BoxDecoration).color!.withValues(alpha: 1),
      colors.skyOn,
    );
    monitor.setOnlineForTest(true);
    await t.pumpAndSettle();
    expect(note, findsNothing);
  });
}
