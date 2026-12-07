import 'package:flutter/material.dart';

import '../../core/components/components.dart';
import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import 'home_models.dart';

/// Role-based Home bento grid (brief sections 4.3 and 7).
///
/// The page takes its tiles as typed [HomeTileData] and fires
/// [onNavigate] with the tile destination when a tile is tapped.
/// It owns no routing and no data fetching: the shell supplies the
/// tiles and the callback, and U5 supplies the data. The go_router
/// table is U3 scope and may land after this page.
///
/// States: loading (skeleton bento), empty (explain plus the next
/// action), error (plain message, retry, correlation ID), offline
/// (banner above the last-synced tiles), and no permission. A tile
/// value appears exactly once on the page: the value is the figure,
/// and the detail line names the item, never repeats the figure.
class HomeBentoPage extends StatelessWidget {
  const HomeBentoPage({
    super.key,
    required this.role,
    required this.tiles,
    required this.onNavigate,
    this.greeting,
    this.childSwitcher,
    this.roleSwitcher,
    this.loading = false,
    this.errorMessage,
    this.correlationId,
    this.onRetry,
    this.offline = false,
    this.lastSyncedLabel,
    this.noPermission = false,
    this.emptyActionLabel,
    this.onEmptyAction,
  });

  final HomeRole role;
  final List<HomeTileData> tiles;
  final ValueChanged<String> onNavigate;
  final String? greeting;
  final Widget? childSwitcher;
  final Widget? roleSwitcher;
  final bool loading;
  final String? errorMessage;
  final String? correlationId;
  final VoidCallback? onRetry;
  final bool offline;
  final String? lastSyncedLabel;
  final bool noPermission;
  final String? emptyActionLabel;
  final VoidCallback? onEmptyAction;

  String get _roleLabel => switch (role) {
    HomeRole.parent => 'Parent home',
    HomeRole.student => 'Student home',
    HomeRole.teacher => 'Teacher home',
    HomeRole.warden => 'Warden home',
    HomeRole.transport => 'Transport home',
  };

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    return Scaffold(
      backgroundColor: colors.surfaceBg,
      appBar: TopBar(
        title: greeting ?? _roleLabel,
        subtitle: _roleLabel,
        actions: [
          IconButton(
            icon: const Icon(Icons.notifications_outlined),
            tooltip: 'Alerts',
            onPressed: () => onNavigate('/messages/alerts'),
          ),
        ],
      ),
      body: _body(context),
    );
  }

  Widget _body(BuildContext context) {
    if (loading) {
      return ListView(
        children: [
          if (offline) OfflineBanner(lastSyncedLabel: lastSyncedLabel),
          Padding(
            padding: EdgeInsets.all(SchoolSpacing.lg),
            child: const SkeletonBento(),
          ),
        ],
      );
    }
    if (noPermission) {
      return const PermissionDeniedState(
        title: 'You do not have access to this Home',
        body:
            'Your school account does not include this role. Ask your school admin to check your roles.',
      );
    }
    if (errorMessage != null) {
      return ErrorState(
        title: 'Could not load your Home',
        message: errorMessage!,
        correlationId: correlationId,
        onRetry: onRetry,
      );
    }
    if (tiles.isEmpty) {
      return EmptyState(
        title: 'Nothing to show yet',
        body:
            'There is nothing on your Home right now. Your school adds attendance, results, fees, and notices here as they become available.',
        actionLabel: emptyActionLabel,
        onAction: onEmptyAction,
      );
    }
    return RefreshIndicator(
      onRefresh: () async => onRetry?.call(),
      child: ListView(
        children: [
          if (offline) OfflineBanner(lastSyncedLabel: lastSyncedLabel),
          if (childSwitcher != null || roleSwitcher != null)
            Padding(
              padding: EdgeInsets.fromLTRB(
                SchoolSpacing.lg,
                SchoolSpacing.lg,
                SchoolSpacing.lg,
                0,
              ),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  ?childSwitcher,
                  if (childSwitcher != null && roleSwitcher != null)
                    SizedBox(height: SchoolSpacing.md),
                  ?roleSwitcher,
                ],
              ),
            ),
          HomeBentoGrid(tiles: tiles, onNavigate: onNavigate),
        ],
      ),
    );
  }
}

/// The grid alone, without the scaffold and states, for embedding
/// in the shell tab and for golden tests.
class HomeBentoGrid extends StatelessWidget {
  const HomeBentoGrid({
    super.key,
    required this.tiles,
    required this.onNavigate,
  });

  final List<HomeTileData> tiles;
  final ValueChanged<String> onNavigate;

  @override
  Widget build(BuildContext context) {
    return BentoGrid(
      children: [
        for (final tile in tiles)
          StatTile(
            key: ValueKey(tile.id),
            title: tile.title,
            value: tile.value,
            detail: tile.detail,
            icon: tile.icon,
            badgeCount: tile.badgeCount,
            status: tile.statusLabel == null
                ? null
                : StatusPill(
                    label: tile.statusLabel!,
                    kind: switch (tile.statusKind) {
                      TileStatus.neutral => PillKind.neutral,
                      TileStatus.success => PillKind.success,
                      TileStatus.warning => PillKind.warning,
                      TileStatus.danger => PillKind.danger,
                      TileStatus.info => PillKind.info,
                    },
                  ),
            onTap: () => onNavigate(tile.destination),
          ),
      ],
    );
  }
}
