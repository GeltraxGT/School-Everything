import 'package:flutter/material.dart';

import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';

/// Generated §6 illustrations (CHANGES.md §6, "Soft Lavender
/// Campus").
///
/// All 34 images live in `assets/illustrations/` (mobile) and
/// `public/illustrations/` (web) under identical filenames.
/// The images were generated with the §6 style blocks; the tool
/// cannot output true transparency, so the object renders and
/// line illustrations sit on a plain very light lavender / white
/// background instead of alpha. That background blends with the
/// lavender canvas and the white cards, so no card needs a
/// special backdrop for them.
///
/// Avatars are fresh illustrations from the §6.4 prompt, never
/// generated from a real child's photo. They are assigned by a
/// deterministic hash of the user id, so the same id gets the
/// same avatar on both surfaces. The hash here must stay in sync
/// with `avatarSrcForId` in
/// `apps/web/src/components/ui-lavender/illustrations.tsx`:
/// djb2 over the UTF-16 code units, modulo 12, plus one.
class SchoolIllustrations {
  const SchoolIllustrations._();

  static const String _dir = 'assets/illustrations';

  static const String fees = '$_dir/obj-fees.png';
  static const String attendance = '$_dir/obj-attendance.png';
  static const String results = '$_dir/obj-results.png';
  static const String homework = '$_dir/obj-homework.png';
  static const String timetable = '$_dir/obj-timetable.png';
  static const String library = '$_dir/obj-library.png';
  static const String transport = '$_dir/obj-transport.png';
  static const String hostel = '$_dir/obj-hostel.png';
  static const String canteen = '$_dir/obj-canteen.png';
  static const String messages = '$_dir/obj-messages.png';
  static const String facilities = '$_dir/obj-facilities.png';

  static const String onboarding = '$_dir/line-onboarding.png';
  static const String linkChild = '$_dir/line-link-child.png';
  static const String outPass = '$_dir/line-outpass.png';
  static const String emptyMessages = '$_dir/line-empty-messages.png';
  static const String noPermission = '$_dir/line-no-permission.png';
  static const String offline = '$_dir/line-offline.png';

  static const String heroPtm = '$_dir/hero-ptm.png';
  static const String heroAnnualDay = '$_dir/hero-annual-day.png';
  static const String heroSportsDay = '$_dir/hero-sports-day.png';
  static const String heroExamWeek = '$_dir/hero-exam-week.png';
  static const String heroFeeReminder = '$_dir/hero-fee-reminder.png';

  /// The avatar asset for a user id, `avatar-01.png` through
  /// `avatar-12.png`. An empty id maps to avatar-01 so the
  /// result is always a valid asset.
  static String avatarAssetForId(String id) {
    var hash = 5381;
    for (final unit in id.codeUnits) {
      hash = ((hash << 5) + hash + unit) & 0x7fffffff;
    }
    final index = (hash % 12) + 1;
    return '$_dir/avatar-${index.toString().padLeft(2, '0')}.png';
  }

  /// A hero banner matching a notice title, by keyword, or null
  /// when the notice is not about one of the five §6.3 events.
  /// A null return means the hero renders with text only; a
  /// notice is never forced onto the wrong event's banner.
  static String? heroBannerForNotice(String title) {
    final lower = title.toLowerCase();
    if (lower.contains('parent') ||
        lower.contains('ptm') ||
        lower.contains('teacher meeting')) {
      return heroPtm;
    }
    if (lower.contains('annual day') || lower.contains('annual-day')) {
      return heroAnnualDay;
    }
    if (lower.contains('sports day') || lower.contains('sports-day')) {
      return heroSportsDay;
    }
    if (lower.contains('exam')) return heroExamWeek;
    if (lower.contains('fee')) return heroFeeReminder;
    return null;
  }

  /// An illustration image. A failed asset falls back to the
  /// plain primary-container box the placeholder slots used, so
  /// a missing file degrades to the old look instead of a red
  /// error box.
  static Widget image(
    String asset, {
    double? width,
    double? height,
    String? semanticsLabel,
  }) {
    final picture = Image.asset(
      asset,
      width: width,
      height: height,
      fit: BoxFit.contain,
      semanticLabel: semanticsLabel,
      errorBuilder: (context, _, _) {
        final colors = schoolColorsOf(context);
        return Container(
          width: width,
          height: height,
          decoration: BoxDecoration(
            color: colors.brandPrimaryContainer,
            borderRadius: BorderRadius.circular(SchoolRadius.card),
          ),
        );
      },
    );
    // The artwork has an opaque pale ground; rounded, it reads as a tile.
    return ClipRRect(
      borderRadius: BorderRadius.circular(SchoolRadius.tile),
      child: picture,
    );
  }

  /// The illustrated avatar for a user id, clipped to a circle
  /// for use as an [InitialsAvatar] image. A failed asset falls
  /// back to an empty circle; the caller keeps initials as the
  /// fallback where no user id exists.
  static Widget avatarImage(String id, {double? size}) {
    return ClipOval(
      child: image(
        avatarAssetForId(id),
        width: size,
        height: size,
        semanticsLabel: 'Illustrated avatar',
      ),
    );
  }
}
