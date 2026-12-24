import 'package:flutter/material.dart';

import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';

ShapeBorder _shape(BuildContext context, SchoolColors c) =>
    RoundedRectangleBorder(
      borderRadius: BorderRadius.circular(SchoolRadius.card),
      side: schoolModeOf(context) == SchoolThemeMode.highContrast
          ? BorderSide(color: c.surfaceBorder)
          : BorderSide.none,
    );

/// One option in a [RadioGroup]: a pale 22-radius row that tints when
/// chosen. Built on [RadioListTile], so semantics and keyboard use hold.
class ChoiceTile<T> extends StatelessWidget {
  const ChoiceTile({
    super.key,
    required this.value,
    required this.title,
    this.subtitle,
  });

  final T value;
  final Widget title;
  final Widget? subtitle;

  @override
  Widget build(BuildContext context) {
    final c = schoolColorsOf(context);
    final chosen = RadioGroup.maybeOf<T>(context)?.groupValue == value;
    return Padding(
      padding: const EdgeInsets.only(bottom: SchoolSpacing.sm),
      child: RadioListTile<T>(
        value: value,
        title: title,
        subtitle: subtitle,
        controlAffinity: ListTileControlAffinity.trailing,
        contentPadding: const EdgeInsets.only(
          left: SchoolSpacing.lg,
          right: SchoolSpacing.sm,
        ),
        activeColor: c.brandPrimary,
        tileColor: chosen ? c.skyPressed : c.skyRow,
        shape: _shape(context, c),
      ),
    );
  }
}

/// A pale 22-radius row on a white card that opens a picker, such as a
/// date. Same look as [ChoiceTile].
class PickerTile extends StatelessWidget {
  const PickerTile({
    super.key,
    required this.title,
    this.subtitle,
    this.trailing,
    this.onTap,
  });

  final Widget title;
  final Widget? subtitle;
  final Widget? trailing;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final c = schoolColorsOf(context);
    return Padding(
      padding: const EdgeInsets.only(bottom: SchoolSpacing.sm),
      child: ListTile(
        title: title,
        subtitle: subtitle,
        trailing: trailing,
        onTap: onTap,
        contentPadding: const EdgeInsets.symmetric(
          horizontal: SchoolSpacing.lg,
        ),
        tileColor: c.skyRow,
        shape: _shape(context, c),
      ),
    );
  }
}
