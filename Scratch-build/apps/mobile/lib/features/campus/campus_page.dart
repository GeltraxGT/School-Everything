import 'package:flutter/cupertino.dart' show CupertinoIcons;
import 'package:flutter/material.dart';

import '../../core/network/api_client.dart';
import 'campus_widgets.dart';
import 'facilities_page.dart';
import 'hostel_page.dart';
import 'library_page.dart';
import 'transport_page.dart';

/// Campus hub: one entry point for the four Phase 4 areas. Each
/// card opens its own page, which loads from the live contract.
/// The hub itself loads nothing, so a failure in one area never
/// blocks the others.
class CampusPage extends StatelessWidget {
  const CampusPage({super.key, required this.apiClient});

  final ApiClient apiClient;

  @override
  Widget build(BuildContext context) {
    return ListView(
      padding: const EdgeInsets.all(16),
      children: [
        _card(
          context,
          icon: CupertinoIcons.bed_double,
          title: 'Hostel',
          body:
              'Applications, your room and bed, out-passes, '
              'visitors, and the mess menu.',
          page: HostelPage(apiClient: apiClient),
        ),
        _card(
          context,
          icon: CupertinoIcons.book,
          title: 'Library',
          body:
              'Catalogue search, issued books and returns, '
              'reservations, overdue loans, and fines.',
          page: LibraryPage(apiClient: apiClient),
        ),
        _card(
          context,
          icon: CupertinoIcons.bus,
          title: 'Transport',
          body:
              'Your route and stop assignment, and the pickup '
              'and drop status of the trip.',
          page: TransportPage(apiClient: apiClient),
        ),
        _card(
          context,
          icon: CupertinoIcons.square_grid_2x2,
          title: 'Facilities',
          body:
              'Room and lab bookings, maintenance requests, '
              'and the rooms in each facility.',
          page: FacilitiesPage(apiClient: apiClient),
        ),
      ],
    );
  }

  Widget _card(
    BuildContext context, {
    required IconData icon,
    required String title,
    required String body,
    required Widget page,
  }) {
    return Card(
      child: ListTile(
        leading: Icon(icon),
        title: Text(title, style: cardTitleStyle(context)),
        subtitle: Text(body),
        trailing: const Icon(CupertinoIcons.chevron_right),
        onTap: () => Navigator.of(context, rootNavigator: true).push(
          MaterialPageRoute(
            builder: (_) => Scaffold(
              appBar: AppBar(title: Text(title)),
              body: page,
            ),
          ),
        ),
      ),
    );
  }
}
