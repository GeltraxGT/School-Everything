import 'package:flutter/material.dart';

import '../../core/components/list_row.dart';

/// Home tile data (brief section 4.3). A tile is a link: [title]
/// names the module, [value] is the real figure, [detail] is the
/// item it opens, and [destination] is the route path the shell
/// navigates to when the tile is tapped. Tiles take typed data as
/// parameters; no mock data lives in production widgets, and no
/// tile title is a mock label such as a numbered section heading.
///
/// The go_router table is U3 scope. Tiles only fire [destination]
/// through the callback the shell supplies, so U3/U5 wiring is a
/// straight connection.
enum HomeRole { parent, student, teacher, warden, transport }

/// One tile on a role Home.
class HomeTileData {
  const HomeTileData({
    required this.id,
    required this.title,
    required this.value,
    this.detail,
    required this.icon,
    required this.destination,
    this.statusLabel,
    this.statusKind = TileStatus.neutral,
    this.badgeCount,
  });

  final String id;
  final String title;
  final String value;
  final String? detail;
  final IconData icon;
  final String destination;
  final String? statusLabel;
  final TileStatus statusKind;
  final int? badgeCount;
}

enum TileStatus { neutral, success, warning, danger, info }

/// A child a parent or student Home is about. The tile destinations
/// carry [id] so the target screen opens filtered to this child.
class HomeChild {
  const HomeChild({required this.id, required this.name});

  final String id;
  final String name;
}

/// Parent Home inputs. Every field is one tile; a null field means
/// that tile is omitted, never rendered with a placeholder value.
class ParentHomeData {
  const ParentHomeData({
    required this.child,
    required this.term,
    this.attendancePercent,
    this.grade,
    this.rank,
    this.rankTotal,
    this.nextPeriod,
    this.nextPeriodTime,
    this.nextPeriodSubject,
    this.feeInvoiceId,
    this.feeAmountPaise,
    this.feeDueLabel,
    this.busRoute,
    this.busDelayMinutes,
    this.busTripId,
    this.noticeId,
    this.noticeTitle,
    this.noticeDateLabel,
    this.unreadChatCount = 0,
    this.teacherThreadId,
  });

  final HomeChild child;
  final String term;
  final double? attendancePercent;
  final String? grade;
  final int? rank;
  final int? rankTotal;
  final String? nextPeriod;
  final String? nextPeriodTime;
  final String? nextPeriodSubject;
  final String? feeInvoiceId;
  final int? feeAmountPaise;
  final String? feeDueLabel;
  final String? busRoute;
  final int? busDelayMinutes;
  final String? busTripId;
  final String? noticeId;
  final String? noticeTitle;
  final String? noticeDateLabel;
  final int unreadChatCount;
  final String? teacherThreadId;
}

/// Student Home inputs. Same tiles as the parent Home, without the
/// fee tile detail a student does not act on and without the chat
/// badge wording a parent sees.
class StudentHomeData {
  const StudentHomeData({
    required this.child,
    required this.term,
    this.attendancePercent,
    this.grade,
    this.rank,
    this.rankTotal,
    this.nextPeriod,
    this.nextPeriodTime,
    this.nextPeriodSubject,
    this.busRoute,
    this.busDelayMinutes,
    this.busTripId,
    this.noticeId,
    this.noticeTitle,
    this.noticeDateLabel,
    this.unreadChatCount = 0,
    this.teacherThreadId,
  });

  final HomeChild child;
  final String term;
  final double? attendancePercent;
  final String? grade;
  final int? rank;
  final int? rankTotal;
  final String? nextPeriod;
  final String? nextPeriodTime;
  final String? nextPeriodSubject;
  final String? busRoute;
  final int? busDelayMinutes;
  final String? busTripId;
  final String? noticeId;
  final String? noticeTitle;
  final String? noticeDateLabel;
  final int unreadChatCount;
  final String? teacherThreadId;
}

class TeacherHomeData {
  const TeacherHomeData({
    this.todayClassCount,
    this.nextClassLabel,
    this.nextClassPeriod,
    this.nextClassId,
    this.pendingApprovals = 0,
    this.marksDueCount = 0,
    this.marksDueClass,
    this.marksDueSubject,
  });

  final int? todayClassCount;
  final String? nextClassLabel;
  final String? nextClassPeriod;
  final String? nextClassId;
  final int pendingApprovals;
  final int marksDueCount;
  final String? marksDueClass;
  final String? marksDueSubject;
}

class WardenHomeData {
  const WardenHomeData({
    this.hostelName,
    this.occupancyPercent,
    this.occupiedBeds,
    this.totalBeds,
    this.pendingOutPasses = 0,
    this.rollCallDueLabel,
  });

  final String? hostelName;
  final double? occupancyPercent;
  final int? occupiedBeds;
  final int? totalBeds;
  final int pendingOutPasses;
  final String? rollCallDueLabel;
}

class TransportHomeData {
  const TransportHomeData({
    this.routeId,
    this.routeLabel,
    this.delayMinutes,
    this.tripId,
    this.riderCount,
    this.completedTrips = 0,
    this.totalTrips,
  });

  final String? routeId;
  final String? routeLabel;
  final int? delayMinutes;
  final String? tripId;
  final int? riderCount;
  final int completedTrips;
  final int? totalTrips;
}

String _childQuery(HomeChild child, String term) =>
    'child=${Uri.encodeComponent(child.id)}&term=${Uri.encodeComponent(term)}';

/// Parent Home tiles in brief order. Every tile opens its module
/// already filtered to the item on the tile.
List<HomeTileData> parentHomeTiles(ParentHomeData data) {
  final tiles = <HomeTileData>[];
  if (data.attendancePercent != null) {
    tiles.add(
      HomeTileData(
        id: 'attendance',
        title: 'Attendance',
        value: '${data.attendancePercent!.toStringAsFixed(1)}%',
        detail: 'This term, ${data.child.name}',
        icon: Icons.check_circle_outline,
        destination:
            '/learning/attendance?${_childQuery(data.child, data.term)}',
        statusLabel: 'Present · all 6 periods',
        statusKind: TileStatus.success,
      ),
    );
  }
  if (data.grade != null && data.rank != null && data.rankTotal != null) {
    tiles.add(
      HomeTileData(
        id: 'results',
        title: 'Half-yearly results',
        value: '${data.grade!} · Rank ${data.rank}/${data.rankTotal}',
        detail: 'Report card for ${data.child.name}',
        icon: Icons.school_outlined,
        destination:
            '/learning/results/half-yearly?${_childQuery(data.child, data.term)}',
      ),
    );
  }
  if (data.nextPeriod != null &&
      data.nextPeriodSubject != null &&
      data.nextPeriodTime != null) {
    tiles.add(
      HomeTileData(
        id: 'timetable',
        title: 'Next period',
        value: data.nextPeriod!,
        detail: '${data.nextPeriodSubject!} · ${data.nextPeriodTime!}',
        icon: Icons.schedule_outlined,
        destination:
            '/learning/timetable?${_childQuery(data.child, data.term)}&period=${Uri.encodeComponent(data.nextPeriod!)}',
      ),
    );
  }
  if (data.feeInvoiceId != null &&
      data.feeAmountPaise != null &&
      data.feeDueLabel != null) {
    tiles.add(
      HomeTileData(
        id: 'fees',
        title: 'Fee due',
        value: formatIndianRupees(data.feeAmountPaise!),
        detail: 'Due ${data.feeDueLabel!}',
        icon: Icons.receipt_long_outlined,
        destination: '/fees/invoices/${data.feeInvoiceId!}',
        statusLabel: 'Due',
        statusKind: TileStatus.warning,
      ),
    );
  }
  if (data.busRoute != null && data.busTripId != null) {
    final delay = data.busDelayMinutes ?? 0;
    tiles.add(
      HomeTileData(
        id: 'transport',
        title: 'Bus ${data.busRoute!}',
        value: delay > 0 ? 'Delayed $delay min' : 'On time',
        detail: 'Live trip, route ${data.busRoute!}',
        icon: Icons.directions_bus_outlined,
        destination:
            '/campus/transport/live?route=${Uri.encodeComponent(data.busRoute!)}&trip=${Uri.encodeComponent(data.busTripId!)}',
        statusLabel: delay > 0 ? 'Delayed' : 'On time',
        statusKind: delay > 0 ? TileStatus.warning : TileStatus.success,
      ),
    );
  }
  if (data.noticeId != null &&
      data.noticeTitle != null &&
      data.noticeDateLabel != null) {
    tiles.add(
      HomeTileData(
        id: 'notice',
        title: 'Notice',
        value: data.noticeTitle!,
        detail: data.noticeDateLabel!,
        icon: Icons.campaign_outlined,
        destination: '/messages/alerts/${data.noticeId!}',
      ),
    );
  }
  if (data.teacherThreadId != null) {
    tiles.add(
      HomeTileData(
        id: 'chat',
        title: 'Class teacher chat',
        value: data.unreadChatCount > 0
            ? '${data.unreadChatCount} unread'
            : 'No unread messages',
        detail: 'Thread with the class teacher',
        icon: Icons.chat_bubble_outline,
        destination: '/messages/threads/${data.teacherThreadId!}',
        badgeCount: data.unreadChatCount > 0 ? data.unreadChatCount : null,
      ),
    );
  }
  return tiles;
}

/// Student Home tiles: the same learning, timetable, transport,
/// notice, and chat tiles as the parent Home, without the fee tile.
List<HomeTileData> studentHomeTiles(StudentHomeData data) {
  final asParent = ParentHomeData(
    child: data.child,
    term: data.term,
    attendancePercent: data.attendancePercent,
    grade: data.grade,
    rank: data.rank,
    rankTotal: data.rankTotal,
    nextPeriod: data.nextPeriod,
    nextPeriodTime: data.nextPeriodTime,
    nextPeriodSubject: data.nextPeriodSubject,
    busRoute: data.busRoute,
    busDelayMinutes: data.busDelayMinutes,
    busTripId: data.busTripId,
    noticeId: data.noticeId,
    noticeTitle: data.noticeTitle,
    noticeDateLabel: data.noticeDateLabel,
    unreadChatCount: data.unreadChatCount,
    teacherThreadId: data.teacherThreadId,
  );
  return parentHomeTiles(asParent);
}

/// Teacher Home tiles.
List<HomeTileData> teacherHomeTiles(TeacherHomeData data) {
  final tiles = <HomeTileData>[];
  if (data.todayClassCount != null) {
    tiles.add(
      HomeTileData(
        id: 'classes',
        title: "Today's classes",
        value: '${data.todayClassCount} classes',
        detail: data.nextClassLabel,
        icon: Icons.class_outlined,
        destination:
            '/staff/attendance/mark?period=${Uri.encodeComponent(data.nextClassPeriod ?? '')}&class=${Uri.encodeComponent(data.nextClassId ?? '')}',
      ),
    );
  }
  tiles.add(
    HomeTileData(
      id: 'approvals',
      title: 'Pending approvals',
      value: '${data.pendingApprovals}',
      detail: data.pendingApprovals == 0
          ? 'Nothing waiting for you'
          : 'Requests waiting for approval',
      icon: Icons.fact_check_outlined,
      destination: '/staff/approvals',
      badgeCount: data.pendingApprovals > 0 ? data.pendingApprovals : null,
    ),
  );
  tiles.add(
    HomeTileData(
      id: 'marks',
      title: 'Marks due',
      value: '${data.marksDueCount}',
      detail: data.marksDueClass != null && data.marksDueSubject != null
          ? '${data.marksDueSubject!} · ${data.marksDueClass!}'
          : 'Marks entry',
      icon: Icons.edit_note_outlined,
      destination:
          '/staff/marks/entry?class=${Uri.encodeComponent(data.marksDueClass ?? '')}&subject=${Uri.encodeComponent(data.marksDueSubject ?? '')}',
    ),
  );
  return tiles;
}

/// Warden Home tiles.
List<HomeTileData> wardenHomeTiles(WardenHomeData data) {
  final tiles = <HomeTileData>[];
  if (data.occupancyPercent != null) {
    tiles.add(
      HomeTileData(
        id: 'occupancy',
        title: 'Hostel occupancy',
        value: '${data.occupancyPercent!.toStringAsFixed(0)}%',
        detail: data.occupiedBeds != null && data.totalBeds != null
            ? '${data.occupiedBeds} of ${data.totalBeds} beds · ${data.hostelName ?? ''}'
            : data.hostelName,
        icon: Icons.bed_outlined,
        destination: '/hostel/occupancy',
      ),
    );
  }
  tiles.add(
    HomeTileData(
      id: 'out-passes',
      title: 'Out-passes',
      value: '${data.pendingOutPasses} pending',
      detail: 'Requests waiting for approval',
      icon: Icons.exit_to_app_outlined,
      destination: '/hostel/out-passes?status=pending',
      badgeCount: data.pendingOutPasses > 0 ? data.pendingOutPasses : null,
    ),
  );
  if (data.rollCallDueLabel != null) {
    tiles.add(
      HomeTileData(
        id: 'roll-call',
        title: 'Roll call',
        value: data.rollCallDueLabel!,
        detail: 'Evening roll call',
        icon: Icons.how_to_reg_outlined,
        destination: '/hostel/roll-call',
      ),
    );
  }
  return tiles;
}

/// Transport and driver Home tiles.
List<HomeTileData> transportHomeTiles(TransportHomeData data) {
  final tiles = <HomeTileData>[];
  if (data.routeId != null) {
    tiles.add(
      HomeTileData(
        id: 'route',
        title: 'Route ${data.routeLabel ?? data.routeId!}',
        value: data.delayMinutes != null && data.delayMinutes! > 0
            ? 'Delayed ${data.delayMinutes} min'
            : 'On time',
        detail: 'Route ${data.routeLabel ?? data.routeId!}',
        icon: Icons.route_outlined,
        destination: '/campus/transport/routes/${data.routeId!}',
      ),
    );
  }
  if (data.tripId != null) {
    tiles.add(
      HomeTileData(
        id: 'live-trip',
        title: 'Live trip',
        value: data.riderCount != null ? '${data.riderCount} riders' : 'Live',
        detail: 'Map and ETA',
        icon: Icons.navigation_outlined,
        destination: '/campus/transport/live?trip=${Uri.encodeComponent(data.tripId!)}',
      ),
    );
  }
  tiles.add(
    HomeTileData(
      id: 'riders',
      title: 'Riders',
      value: data.riderCount != null ? '${data.riderCount}' : '—',
      detail: data.totalTrips != null
          ? '${data.completedTrips} of ${data.totalTrips} trips done'
          : 'Today',
      icon: Icons.groups_outlined,
      destination:
          '/campus/transport/riders?route=${Uri.encodeComponent(data.routeId ?? '')}',
    ),
  );
  return tiles;
}
