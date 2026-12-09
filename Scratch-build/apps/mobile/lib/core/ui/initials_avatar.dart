import 'package:flutter/material.dart';

import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import '../components/list_row.dart';

/// Initials avatar (CHANGES.md §2.1, §3.1).
///
/// Children are never photographed in UI chrome, so the default
/// face is initials on the token primary container
/// ([SchoolColors.brandPrimaryContainer]) in the token primary
/// colour. An [image] widget (an illustrated avatar from the §6
/// set, supplied by the caller) replaces the initials; a network
/// image is never loaded here. Composes the shared [Avatar] for
/// the initials case instead of duplicating its initials logic.
///
/// States: default (initials or illustration); pressed/hover (only
/// when [onTap] is set, ink inside the circle); focused (focusable
/// only when [onTap] is set); disabled ([onTap] null renders the
/// same face with no tap affordance); loading (caller shows a
/// [Skeleton] in place of the avatar); empty (an empty or blank
/// [name] renders "?"); error (an image that fails to build is
/// replaced by the initials face; the caller owns the fallback).
class InitialsAvatar extends StatelessWidget {
  const InitialsAvatar({
    super.key,
    required this.name,
    this.image,
    this.size,
    this.onTap,
    this.semanticsLabel,
  });

  final String name;
  final Widget? image;
  final double? size;
  final VoidCallback? onTap;
  final String? semanticsLabel;

  @override
  Widget build(BuildContext context) {
    final diameter = size ?? SchoolSpacing.xxxl;
    final face = image == null
        ? Avatar(name: name, size: diameter)
        : ClipOval(
            child: SizedBox(
              width: diameter,
              height: diameter,
              child: image,
            ),
          );
    if (onTap == null) {
      return Semantics(
        label: semanticsLabel ?? name,
        child: face,
      );
    }
    return Semantics(
      label: semanticsLabel ?? name,
      button: true,
      child: Material(
        color: schoolColorsOf(context).surfaceBg,
        shape: const CircleBorder(),
        clipBehavior: Clip.antiAlias,
        child: InkWell(
          onTap: onTap,
          customBorder: const CircleBorder(),
          child: face,
        ),
      ),
    );
  }
}
