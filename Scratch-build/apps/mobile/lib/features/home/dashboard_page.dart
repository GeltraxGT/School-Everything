import 'dart:async';

import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../../core/components/list_row.dart';
import '../../core/errors/api_error.dart';
import '../../core/models/campus_models.dart';
import '../../core/models/models.dart';
import '../../core/network/api_client.dart';
import '../../core/ui/feed_card.dart';
import '../../core/ui/hero_promo_card.dart';
import '../../core/ui/illustrations.dart';
import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import '../academics/academic_repository.dart';
import '../campus/campus_repository.dart';
import '../chat/conversations_repository.dart';
import '../finance/finance_repository.dart';
import '../notifications/inbox_repository.dart';
import 'child_health.dart';
import 'child_home_card.dart';
import 'home_models.dart';
import 'screen_states.dart';

/// Family home dashboard (CHANGES.md §3.2): "My Children".
///
/// One [ChildHomeCard] per child, each with the four health bars
/// (Attendance · Homework · Results · Fees), then a [HeroPromoCard]
/// for the latest notice and [FeedCard]s for the fee due, the next
/// period, the bus, and the class-teacher chat. Every card, bar,
/// and feed row taps through the shell router with a push, so back
/// returns to Home. Cards are built from the same repositories the
/// old bento Home used, plus the existing finance, terms,
/// report-card, timetable, and transport reads — no new endpoints.
///
/// Missing data never hides a card (§3.3 fix 1): a child whose
/// reads fail still renders with "Not yet" bars, and a Home with
/// no feed items shows an empty-state card instead of a blank
/// list. A failed students list is the only load failure, and it
/// renders the shared error state with retry. There is no live
/// trip endpoint and no vehicle position feed, so the bus card
/// shows the assignment pickup state and opens the trip detail,
/// never a fabricated ETA. There is no homework endpoint, so the
/// Homework bar always reads "Not yet".
class DashboardPage extends StatefulWidget {
  const DashboardPage({
    super.key,
    required this.apiClient,
    required this.currentUserId,
    this.initialChildId,
  });

  final ApiClient apiClient;
  final String currentUserId;

  /// The child the route scoped to (`?child=`), adopted by the
  /// router redirect into [NavigationScope]. The scoped child is
  /// listed first; every linked child still gets a card.
  final String? initialChildId;

  @override
  State<DashboardPage> createState() => _DashboardPageState();
}

class _DashboardPageState extends State<DashboardPage> {
  late final AcademicRepository _academics;
  late final ConversationsRepository _conversations;
  late final InboxRepository _inbox;
  late final FinanceRepository _finance;
  late final CampusRepository _campus;

  List<StudentRecord> _students = const [];
  Map<String, ChildHealth> _health = const {};
  NotificationItem? _heroNotice;
  TransportRoute? _route;
  TransportAssignment? _assignment;
  ConversationSummary? _thread;
  int _unreadChatCount = 0;
  ApiError? _error;
  bool _loading = true;

  @override
  void initState() {
    super.initState();
    _academics = AcademicRepository(apiClient: widget.apiClient);
    _conversations = ConversationsRepository(apiClient: widget.apiClient);
    _inbox = InboxRepository(apiClient: widget.apiClient);
    _finance = FinanceRepository(apiClient: widget.apiClient);
    _campus = CampusRepository(apiClient: widget.apiClient);
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    List<StudentRecord> students = const [];
    try {
      students = await _academics.fetchMyStudents();
    } on ApiError catch (e) {
      if (!mounted) return;
      setState(() {
        _error = e;
        _loading = false;
      });
      return;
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
      return;
    }
    final health = <String, ChildHealth>{};
    for (final student in students) {
      health[student.id] = await loadChildHealth(
        academics: _academics,
        finance: _finance,
        student: student,
      );
    }
    // Chat and inbox are best-effort: their failure leaves a feed
    // card out, never a failed dashboard.
    UnreadCounts? unread;
    try {
      unread = await _conversations.fetchUnreadCounts();
    } catch (_) {
      unread = null;
    }
    NotificationItem? notice;
    try {
      final inbox = await _inbox.fetchInbox(pageSize: 3);
      notice = inbox.notImplemented ? null : inbox.items.firstOrNull;
    } catch (_) {
      notice = null;
    }
    ConversationSummary? thread;
    try {
      final threads =
          await _conversations.fetchConversations(pageSize: 5);
      final items = threads.notImplemented ? const [] : threads.items;
      thread = items.where((c) => c.type == 'teacher_parent').firstOrNull ??
          items.where((c) => c.type == 'direct').firstOrNull ??
          items.where((c) => c.type != 'announcement').firstOrNull;
    } catch (_) {
      thread = null;
    }
    TransportRoute? route;
    TransportAssignment? assignment;
    try {
      if (students.isNotEmpty) {
        final scoped = widget.initialChildId;
        final firstId = scoped != null &&
                students.any((s) => s.id == scoped)
            ? scoped
            : students.first.id;
        final assignments = await _campus.fetchAssignments();
        assignment = assignments
            .where((a) => a.studentId == firstId)
            .firstOrNull;
        if (assignment != null) {
          route = await _campus.fetchRoute(assignment.routeId);
        }
      }
    } catch (_) {
      route = null;
      assignment = null;
    }
    if (!mounted) return;
    setState(() {
      _students = students;
      _health = health;
      _heroNotice = notice;
      _route = route;
      _assignment = assignment;
      _thread = thread;
      _unreadChatCount =
          thread == null ? 0 : unread?.forConversation(thread.id) ?? 0;
      _loading = false;
    });
  }

  /// The scoped child first, then the rest in fetched order.
  List<StudentRecord> get _orderedStudents {
    final scoped = widget.initialChildId;
    if (scoped == null || !_students.any((s) => s.id == scoped)) {
      return _students;
    }
    return [
      _students.firstWhere((s) => s.id == scoped),
      for (final s in _students) if (s.id != scoped) s,
    ];
  }

  /// The first outstanding invoice across the children, in card
  /// order, for the fee feed card.
  ChildHealth? get _feeHealth {
    for (final student in _orderedStudents) {
      final health = _health[student.id];
      final invoice = health?.feeInvoice;
      if (invoice != null && invoice.outstanding.minorUnits > 0) {
        return health;
      }
    }
    return null;
  }

  void _push(String destination) {
    unawaited(context.push(destination));
  }

  @override
  Widget build(BuildContext context) {
    if (_loading) return ScreenStates.loading();
    if (_error != null && _students.isEmpty) {
      return ScreenStates.error(_error!, onRetry: _load);
    }
    if (_students.isEmpty) {
      return ScreenStates.empty(
        title: 'Nothing to show yet',
        body:
            'There is nothing on your Home right now. Your school adds attendance, results, fees, and notices here as they become available.',
      );
    }
    final colors = schoolColorsOf(context);
    final ordered = _orderedStudents;
    final firstHealth = _health[ordered.first.id];
    final next = firstHealth?.nextSlot;
    final feeHealth = _feeHealth;
    final feeInvoice = feeHealth?.feeInvoice;
    final feedCards = <Widget>[];
    if (feeInvoice != null) {
      final overdue = isFeeOverdue(
        status: feeInvoice.status,
        dueDate: feeInvoice.dueDate,
        outstandingMinorUnits: feeInvoice.outstanding.minorUnits,
      );
      final dueLabel = feeInvoice.dueDate.isEmpty
          ? ''
          : _shortDate(feeInvoice.dueDate);
      feedCards.add(
        FeedCard(
          title: 'Fee due',
          subtitle:
              '${formatIndianRupees(feeInvoice.outstanding.minorUnits)} · '
              '${overdue ? 'Overdue' : 'Due $dueLabel'}',
          linkLabel: 'Pay now',
          trailingImage: SchoolIllustrations.image(
            SchoolIllustrations.fees,
            semanticsLabel: 'Fee invoice illustration',
          ),
          onTap: () => _push('/fees/invoices/${feeInvoice.id}'),
        ),
      );
    }
    if (next != null) {
      final period = 'P${next.periodIndex}';
      final term = firstHealth?.termName ?? '';
      feedCards.add(
        KeyedSubtree(
          key: const ValueKey('timetable'),
          child: FeedCard(
            title: 'Next period',
            subtitle: '$period · ${next.slot.startsAt}–${next.slot.endsAt}',
            linkLabel: 'View',
            trailingImage: SchoolIllustrations.image(
              SchoolIllustrations.timetable,
              semanticsLabel: 'Timetable illustration',
            ),
            onTap: () => _push(
              '/learning/timetable?child=${Uri.encodeComponent(ordered.first.id)}'
              '&term=${Uri.encodeComponent(term)}'
              '&period=${Uri.encodeComponent(period)}',
            ),
          ),
        ),
      );
    }
    if (_route != null && _assignment != null) {
      feedCards.add(
        KeyedSubtree(
          key: const ValueKey('transport'),
          child: FeedCard(
            title: 'Bus ${_route!.code}',
            subtitle:
                _assignment!.pickupPending ? 'Pickup pending' : 'Picked up',
            linkLabel: 'Track',
            trailingImage: SchoolIllustrations.image(
              SchoolIllustrations.transport,
              semanticsLabel: 'School bus illustration',
            ),
            onTap: () => _push('/campus/transport/trips/${_route!.id}'),
          ),
        ),
      );
    }
    final thread = _thread;
    if (thread != null) {
      feedCards.add(
        KeyedSubtree(
          key: const ValueKey('chat'),
          child: FeedCard(
            title: thread.title,
            subtitle: _unreadChatCount > 0
                ? '$_unreadChatCount unread'
                : 'No unread messages',
            linkLabel: 'Open',
            trailingImage: SchoolIllustrations.image(
              SchoolIllustrations.messages,
              semanticsLabel: 'Messages illustration',
            ),
            onTap: () => _push('/messages/${thread.id}'),
          ),
        ),
      );
    }
    final notice = _heroNotice;
    final heroBanner =
        notice == null ? null : SchoolIllustrations.heroBannerForNotice(notice.title);
    return RefreshIndicator(
      onRefresh: _load,
      child: ListView(
        padding: EdgeInsets.fromLTRB(
          SchoolSpacing.lg,
          SchoolSpacing.lg,
          SchoolSpacing.lg,
          SchoolSpacing.xxxl * 2,
        ),
        children: [
          Text(
            'My Children',
            style: SchoolType.display.copyWith(
              color: colors.textTextPrimary,
            ),
          ),
          SizedBox(height: SchoolSpacing.lg),
          for (var i = 0; i < ordered.length; i++) ...[
            ChildHomeCard(
              health: _health[ordered[i].id] ??
                  ChildHealth(
                    child: HomeChild(
                      id: ordered[i].id,
                      name: ordered[i].displayName,
                    ),
                  ),
              primary: i == 0,
              onNavigate: _push,
              onOpenChild: () => _push('/students/${ordered[i].id}'),
            ),
            SizedBox(height: SchoolSpacing.lg),
          ],
          if (notice != null) ...[
            KeyedSubtree(
              key: const ValueKey('notice'),
              child: HeroPromoCard(
                eyebrow: 'New notice',
                headline: notice.title,
                linkLabel: 'Read',
                trailingImage: heroBanner == null
                    ? null
                    : SchoolIllustrations.image(
                        heroBanner,
                        semanticsLabel: 'Event illustration',
                      ),
                onTap: () => _push('/messages/alerts/${notice.id}'),
              ),
            ),
            SizedBox(height: SchoolSpacing.lg),
          ],
          Text(
            'Updates',
            style: SchoolType.label.copyWith(
              color: colors.textTextSecondary,
            ),
          ),
          SizedBox(height: SchoolSpacing.md),
          if (feedCards.isEmpty)
            ScreenStates.empty(
              title: 'Nothing new yet',
              body:
                  'No fees, classes, bus updates, or messages right now. New items appear here as they arrive.',
            )
          else
            for (var i = 0; i < feedCards.length; i++) ...[
              feedCards[i],
              if (i < feedCards.length - 1)
                SizedBox(height: SchoolSpacing.lg),
            ],
        ],
      ),
    );
  }

  /// `2026-12-20` renders as `20 Dec`; anything unparsable is
  /// shown as-is rather than dropped.
  String _shortDate(String iso) {
    final parsed = DateTime.tryParse(iso);
    if (parsed == null) return iso;
    const months = [
      'Jan',
      'Feb',
      'Mar',
      'Apr',
      'May',
      'Jun',
      'Jul',
      'Aug',
      'Sep',
      'Oct',
      'Nov',
      'Dec',
    ];
    return '${parsed.day} ${months[parsed.month - 1]}';
  }
}
