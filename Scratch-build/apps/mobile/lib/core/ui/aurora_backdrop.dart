import 'package:flutter/material.dart';

import '../../theme/theme_mode.dart';

/// Soft colour-blend canvas: radial glows in the tile hues over the
/// token background, so the page and its coloured tiles read as one.
// ponytail: static glows; animate the centres if the page wants drift.
class AuroraBackdrop extends StatelessWidget {
  const AuroraBackdrop({super.key, required this.child});
  final Widget child;

  @override
  Widget build(BuildContext context) {
    final c = schoolColorsOf(context);
    final dark = Theme.of(context).brightness == Brightness.dark;
    final k = dark ? 0.55 : 1.0;

    Widget glow(Alignment at, Color color, double alpha, double radius) =>
        Positioned.fill(
          child: DecoratedBox(
            decoration: BoxDecoration(
              gradient: RadialGradient(
                center: at,
                radius: radius,
                colors: [
                  color.withValues(alpha: alpha * k),
                  color.withValues(alpha: 0),
                ],
              ),
            ),
          ),
        );

    return Stack(
      children: [
        Positioned.fill(child: ColoredBox(color: c.surfaceBg)),
        Positioned.fill(
          child: IgnorePointer(
            child: RepaintBoundary(
              child: Stack(
                children: [
                  glow(const Alignment(-1.1, -1.0), c.brandPrimary, 0.22, 1.0),
                  glow(const Alignment(1.2, -0.75), c.subjectsHindi, 0.16, 0.9),
                  glow(
                    const Alignment(-1.2, 0.25),
                    c.subjectsEnglish,
                    0.13,
                    0.85,
                  ),
                  glow(const Alignment(1.2, 0.55), c.subjectsPe, 0.13, 0.85),
                  glow(
                    const Alignment(-0.4, 1.25),
                    c.subjectsScience,
                    0.10,
                    0.9,
                  ),
                ],
              ),
            ),
          ),
        ),
        child,
      ],
    );
  }
}
