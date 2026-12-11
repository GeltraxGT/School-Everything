import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:school_platform/core/ui/illustrations.dart';

/// §6 illustration wiring (CHANGES.md §6): the avatar hash is
/// deterministic and must match the web `avatarSrcForId` (same
/// djb2, same 12 files), the notice-to-hero map only matches
/// the five §6.3 events, and every referenced asset file exists
/// on disk in both trees.
void main() {
  test('avatar hash is deterministic and stays in 01..12', () {
    expect(
      SchoolIllustrations.avatarAssetForId('student-123'),
      SchoolIllustrations.avatarAssetForId('student-123'),
    );
    for (final id in ['a', 'b', 'student-1', 'guardian-9', '']) {
      final asset = SchoolIllustrations.avatarAssetForId(id);
      expect(asset, startsWith('assets/illustrations/avatar-'));
      expect(asset, endsWith('.png'));
      final n = int.parse(asset.split('-').last.split('.').first);
      expect(n, inInclusiveRange(1, 12));
    }
  });

  test('avatar hash spreads ids across the set', () {
    final seen = <String>{
      for (var i = 0; i < 200; i++)
        SchoolIllustrations.avatarAssetForId('user-$i'),
    };
    expect(seen.length, greaterThan(6));
  });

  test('hero banner matches only the five §6.3 events', () {
    expect(
      SchoolIllustrations.heroBannerForNotice('Parent-teacher meeting'),
      SchoolIllustrations.heroPtm,
    );
    expect(
      SchoolIllustrations.heroBannerForNotice('Annual Day celebration'),
      SchoolIllustrations.heroAnnualDay,
    );
    expect(
      SchoolIllustrations.heroBannerForNotice('Sports Day finals'),
      SchoolIllustrations.heroSportsDay,
    );
    expect(
      SchoolIllustrations.heroBannerForNotice('Exam week timetable'),
      SchoolIllustrations.heroExamWeek,
    );
    expect(
      SchoolIllustrations.heroBannerForNotice('Fee due reminder'),
      SchoolIllustrations.heroFeeReminder,
    );
    expect(
      SchoolIllustrations.heroBannerForNotice('Bus route changed'),
      isNull,
    );
    expect(SchoolIllustrations.heroBannerForNotice('Holiday list'), isNull);
  });

  test('all 34 §6 asset files exist in the mobile tree', () {
    const files = [
      'obj-fees.png',
      'obj-attendance.png',
      'obj-results.png',
      'obj-homework.png',
      'obj-timetable.png',
      'obj-library.png',
      'obj-transport.png',
      'obj-hostel.png',
      'obj-canteen.png',
      'obj-messages.png',
      'obj-facilities.png',
      'line-onboarding.png',
      'line-link-child.png',
      'line-outpass.png',
      'line-empty-messages.png',
      'line-no-permission.png',
      'line-offline.png',
      'hero-ptm.png',
      'hero-annual-day.png',
      'hero-sports-day.png',
      'hero-exam-week.png',
      'hero-fee-reminder.png',
      'avatar-01.png',
      'avatar-02.png',
      'avatar-03.png',
      'avatar-04.png',
      'avatar-05.png',
      'avatar-06.png',
      'avatar-07.png',
      'avatar-08.png',
      'avatar-09.png',
      'avatar-10.png',
      'avatar-11.png',
      'avatar-12.png',
    ];
    for (final file in files) {
      final f = File('assets/illustrations/$file');
      expect(f.existsSync(), isTrue, reason: 'missing $file');
      expect(f.lengthSync(), greaterThan(0), reason: 'empty $file');
    }
  });
}
