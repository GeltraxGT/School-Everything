import 'dart:math' as math;

import 'package:flutter/material.dart';

import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import 'glass.dart';
import 'motion.dart';

/// EduConnect surfaces: the blue sky, the cards on it, and the small bars
/// and entrances every screen shares.

/// Top corners of a panel over the sky.
const double kSkyPanelRadius = SchoolRadius.sheet;

/// How far the first card of a Home sits up on the blue.
const double _kHeroLift = 72;

/// Strong ease-out for things that arrive.
const Curve kEaseOut = Cubic(0.16, 1, 0.3, 1);

/// Numbers and bars filling up.
const Duration kFillDuration = Duration(milliseconds: 700);

const Duration _kStaggerStep = Duration(milliseconds: 45);
const Duration _kStaggerRise = Duration(milliseconds: 360);

bool _hc(BuildContext c) => schoolModeOf(c) == SchoolThemeMode.highContrast;

/// 1 px edge in high contrast, none elsewhere.
Border? skyEdge(BuildContext c) =>
    _hc(c) ? Border.all(color: schoolColorsOf(c).surfaceBorder) : null;

// ── Sky ────────────────────────────────────────────────────────────

/// The vertical single-hue fade. [full] runs on to the pale end colour;
/// keep white text above 60 % of the height when it is set.
class SkyBackground extends StatelessWidget {
  const SkyBackground({super.key, required this.child, this.full = false});

  final Widget child;
  final bool full;

  @override
  Widget build(BuildContext context) {
    final c = schoolColorsOf(context);
    return DecoratedBox(
      decoration: BoxDecoration(
        gradient: LinearGradient(
          begin: Alignment.topCenter,
          end: Alignment.bottomCenter,
          // The tail eases into the pale end, or a band shows at 60 %.
          colors: [
            c.skyTop,
            c.skyMid,
            c.skyLow,
            if (full)
              for (final t in const [0.06, 0.25, 0.56, 1.0])
                Color.lerp(c.skyLow, c.skyEnd, t)!,
          ],
          stops: full
              ? const [0, 0.3, 0.6, 0.7, 0.8, 0.9, 1]
              : const [0, 0.3, 0.6],
        ),
      ),
      child: child,
    );
  }
}

/// A page-wide panel with round top corners. A Material, so ListTiles
/// inside work.
class SkyPanel extends StatelessWidget {
  const SkyPanel({
    super.key,
    required this.color,
    required this.child,
    this.hug = false,
  });

  final Color color;
  final Widget child;

  /// True when the panel is as tall as its child instead of filling.
  final bool hug;

  @override
  Widget build(BuildContext context) => Material(
    color: color,
    clipBehavior: Clip.antiAlias,
    shape: RoundedRectangleBorder(
      borderRadius: const BorderRadius.vertical(
        top: Radius.circular(kSkyPanelRadius),
      ),
      side: _hc(context)
          ? BorderSide(color: schoolColorsOf(context).surfaceBorder)
          : BorderSide.none,
    ),
    child: hug ? child : SizedBox.expand(child: child),
  );
}

/// A Home: [header] on the blue, [hero] half on it, then [children] on the
/// canvas. One plain scroll, so nothing competes with the finger.
class SkyHomeScroll extends StatelessWidget {
  const SkyHomeScroll({
    super.key,
    required this.header,
    required this.hero,
    required this.children,
    required this.onRefresh,
  });

  final Widget header;
  final Widget hero;
  final List<Widget> children;
  final RefreshCallback onRefresh;

  @override
  Widget build(BuildContext context) {
    final canvas = schoolColorsOf(context).skyCanvas;
    return Stack(
      children: [
        // Under the end of the scroll, so a bounce never shows blue.
        Positioned.fill(
          child: FractionallySizedBox(
            alignment: Alignment.bottomCenter,
            heightFactor: 0.25,
            child: ColoredBox(color: canvas),
          ),
        ),
        RefreshIndicator(
          onRefresh: onRefresh,
          child: CustomScrollView(
            physics: const AlwaysScrollableScrollPhysics(),
            slivers: [
              SliverToBoxAdapter(child: header),
              SliverFillRemaining(
                hasScrollBody: false,
                child: Stack(
                  children: [
                    Positioned.fill(
                      top: _kHeroLift,
                      child: SkyPanel(
                        color: canvas,
                        child: const SizedBox.shrink(),
                      ),
                    ),
                    Padding(
                      padding: const EdgeInsets.fromLTRB(
                        SchoolSpacing.lg,
                        0,
                        SchoolSpacing.lg,
                        120,
                      ),
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.stretch,
                        children: [hero, ...children],
                      ),
                    ),
                  ],
                ),
              ),
            ],
          ),
        ),
      ],
    );
  }
}

/// A Home while it loads or when it has nothing to show.
class SkyHomeNotice extends StatelessWidget {
  const SkyHomeNotice({super.key, required this.child});

  final Widget child;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.only(top: SchoolSpacing.sm),
    child: SkyPanel(color: schoolColorsOf(context).skyCanvas, child: child),
  );
}

/// White line on the blue above the first card: the date and whose day.
class SkyDateLine extends StatelessWidget {
  const SkyDateLine(this.text, {super.key});

  final String text;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.fromLTRB(
      SchoolSpacing.lg,
      SchoolSpacing.xs,
      SchoolSpacing.lg,
      SchoolSpacing.md,
    ),
    child: Text(
      text,
      style: SchoolType.body.copyWith(color: schoolColorsOf(context).skyOn),
    ),
  );
}

// ── Cards ──────────────────────────────────────────────────────────

/// White card. The whole card is the button when [onTap] is set.
class HomeCard extends StatelessWidget {
  const HomeCard({
    super.key,
    required this.child,
    this.onTap,
    this.semanticsLabel,
    this.lifted = false,
    this.color,
    this.padding = const EdgeInsets.all(SchoolSpacing.lg),
  });

  /// Fill, when the card must stand out.
  final Color? color;
  final Widget child;
  final VoidCallback? onTap;

  /// Read instead of the card's own text when set.
  final String? semanticsLabel;

  /// Soft shadow, for the one card that sits on the blue.
  final bool lifted;
  final EdgeInsets padding;

  @override
  Widget build(BuildContext context) {
    final c = schoolColorsOf(context);
    final card = Container(
      padding: padding,
      decoration: BoxDecoration(
        color: color ?? c.surfaceSurface,
        borderRadius: BorderRadius.circular(SchoolRadius.card),
        border: skyEdge(context),
        boxShadow: lifted && !_hc(context)
            ? [
                BoxShadow(
                  color: c.skyTop.withValues(alpha: 0.16),
                  blurRadius: 24,
                  offset: const Offset(0, 8),
                ),
              ]
            : null,
      ),
      child: child,
    );
    if (onTap == null) return card;
    return Pressable(
      onTap: onTap,
      semanticsLabel: semanticsLabel,
      child: ExcludeSemantics(excluding: semanticsLabel != null, child: card),
    );
  }
}

/// One figure with its icon, a line of context and a bar.
class StatCard extends StatelessWidget {
  const StatCard({
    super.key,
    required this.icon,
    required this.label,
    required this.value,
    required this.caption,
    required this.bar,
    required this.onTap,
    required this.semanticsLabel,
  });

  final IconData icon;
  final String label, caption, semanticsLabel;
  final Widget value, bar;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final c = schoolColorsOf(context);
    return HomeCard(
      onTap: onTap,
      semanticsLabel: semanticsLabel,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              IconBadge(icon: icon, color: c.brandPrimary),
              const SizedBox(width: SchoolSpacing.sm),
              Expanded(
                child: Text(
                  label,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: SchoolType.body.copyWith(
                    fontWeight: FontWeight.w600,
                    color: c.textTextPrimary,
                  ),
                ),
              ),
            ],
          ),
          const SizedBox(height: SchoolSpacing.md),
          DefaultTextStyle.merge(
            style: SchoolType.display.copyWith(
              height: 1.1,
              color: c.textTextPrimary,
              fontFeatures: const [FontFeature.tabularFigures()],
            ),
            child: value,
          ),
          const SizedBox(height: SchoolSpacing.xs),
          Text(
            caption,
            maxLines: 1,
            overflow: TextOverflow.ellipsis,
            style: SchoolType.caption.copyWith(color: c.textTextSecondary),
          ),
          const SizedBox(height: SchoolSpacing.md),
          bar,
        ],
      ),
    );
  }
}

/// Two cards side by side, equally tall; stacked when the text is large.
class CardPair extends StatelessWidget {
  const CardPair(this.first, this.second, {super.key});

  final Widget first, second;

  @override
  Widget build(BuildContext context) {
    if (MediaQuery.textScalerOf(context).scale(1) > 1.3) {
      return Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          first,
          const SizedBox(height: SchoolSpacing.sm),
          second,
        ],
      );
    }
    return IntrinsicHeight(
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Expanded(child: first),
          const SizedBox(width: SchoolSpacing.sm),
          Expanded(child: second),
        ],
      ),
    );
  }
}

/// Small tinted label: "Now", "Next", "2 new".
class SoftPill extends StatelessWidget {
  const SoftPill(this.text, {super.key, this.live = false});

  final String text;

  /// A slow breathing dot in front.
  final bool live;

  @override
  Widget build(BuildContext context) {
    final c = schoolColorsOf(context);
    return Container(
      padding: const EdgeInsets.symmetric(
        horizontal: SchoolSpacing.md,
        vertical: SchoolSpacing.xs,
      ),
      decoration: BoxDecoration(
        color: c.skyPressed,
        borderRadius: BorderRadius.circular(SchoolRadius.pill),
      ),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          if (live) ...[
            const _LiveDot(),
            const SizedBox(width: SchoolSpacing.sm),
          ],
          Text(
            text,
            style: SchoolType.caption.copyWith(
              fontWeight: FontWeight.w600,
              color: c.brandPrimary,
            ),
          ),
        ],
      ),
    );
  }
}

/// Three breaths, then still: enough to be seen, never a distraction.
class _LiveDot extends StatelessWidget {
  const _LiveDot();

  @override
  Widget build(BuildContext context) => TweenAnimationBuilder<double>(
    tween: Tween(begin: 0, end: 6 * math.pi),
    duration: motionDur(context, const Duration(milliseconds: 4800)),
    builder: (_, v, child) =>
        Opacity(opacity: 0.65 + 0.35 * math.cos(v), child: child),
    child: Container(
      width: 6,
      height: 6,
      decoration: BoxDecoration(
        color: schoolColorsOf(context).brandPrimary,
        shape: BoxShape.circle,
      ),
    ),
  );
}

/// Solid pale 40 px circle in a 44 px target. No glass, no shadow.
class SkyRoundButton extends StatelessWidget {
  const SkyRoundButton({
    super.key,
    required this.icon,
    required this.label,
    required this.onTap,
  });

  final IconData icon;
  final String label;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final c = schoolColorsOf(context);
    return Pressable(
      onTap: onTap,
      semanticsLabel: label,
      child: SizedBox.square(
        dimension: schoolMinTarget(context),
        child: Center(
          child: Container(
            width: 40,
            height: 40,
            decoration: BoxDecoration(
              shape: BoxShape.circle,
              color: c.skyRow,
              border: skyEdge(context),
            ),
            child: Icon(icon, size: 18, color: c.textTextPrimary),
          ),
        ),
      ),
    );
  }
}

// ── Entrances and figures ──────────────────────────────────────────

/// One-time entrance: fade and a 12 px rise, [index] steps after mount.
class SkyStagger extends StatefulWidget {
  const SkyStagger({super.key, required this.index, required this.child});

  final int index;
  final Widget child;

  @override
  State<SkyStagger> createState() => _SkyStaggerState();
}

class _SkyStaggerState extends State<SkyStagger>
    with SingleTickerProviderStateMixin {
  late final Duration _total =
      _kStaggerStep * widget.index.clamp(0, 8) + _kStaggerRise;
  late final AnimationController _c = AnimationController(
    vsync: this,
    duration: _total,
  );
  // The delay lives inside the curve, so there is no Timer to leak.
  late final Animation<double> _t = CurvedAnimation(
    parent: _c,
    curve: Interval(
      1 - _kStaggerRise.inMilliseconds / _total.inMilliseconds,
      1,
      curve: kEaseOut,
    ),
  );

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (reduceMotion(context)) {
      _c.value = 1;
    } else if (_c.isDismissed) {
      _c.forward();
    }
  }

  @override
  void dispose() {
    _c.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => FadeTransition(
    opacity: _t,
    child: AnimatedBuilder(
      animation: _t,
      builder: (_, child) => Transform.translate(
        offset: Offset(0, 12 * (1 - _t.value)),
        child: child,
      ),
      child: widget.child,
    ),
  );
}

/// A number that counts to [value], and on from there when it changes.
class CountUp extends StatelessWidget {
  const CountUp(this.value, {super.key, this.suffix = '', this.decimals = 0});

  final double value;
  final String suffix;
  final int decimals;

  @override
  Widget build(BuildContext context) => TweenAnimationBuilder<double>(
    tween: Tween(begin: 0, end: value),
    duration: motionDur(context, kFillDuration),
    curve: kEaseOut,
    builder: (_, v, _) => Text('${v.toStringAsFixed(decimals)}$suffix'),
  );
}

/// [total] short bars; the first [value] of them are filled. A fraction
/// fills part of the running one.
class StepBar extends StatelessWidget {
  const StepBar({
    super.key,
    required this.total,
    required this.value,
    this.color,
  });

  final int total;
  final double value;
  final Color? color;

  @override
  Widget build(BuildContext context) => TweenAnimationBuilder<double>(
    tween: Tween(begin: 0, end: value),
    duration: motionDur(context, kFillDuration),
    curve: kEaseOut,
    builder: (context, v, _) => Row(
      children: [
        for (var i = 0; i < total; i++) ...[
          if (i > 0) const SizedBox(width: SchoolSpacing.xs),
          Expanded(
            child: _Track(fill: (v - i).clamp(0, 1), color: color),
          ),
        ],
      ],
    ),
  );
}

/// One bar filled to [value] (0–1), with an optional [marker] line to
/// compare against, such as the class average.
class MeterBar extends StatelessWidget {
  const MeterBar({super.key, required this.value, this.marker, this.color});

  final double value;
  final double? marker;
  final Color? color;

  @override
  Widget build(BuildContext context) => Stack(
    children: [
      TweenAnimationBuilder<double>(
        tween: Tween(begin: 0, end: value.clamp(0, 1)),
        duration: motionDur(context, kFillDuration),
        curve: kEaseOut,
        builder: (_, v, _) => _Track(fill: v, color: color),
      ),
      if (marker != null)
        Positioned.fill(
          child: Align(
            alignment: Alignment(marker!.clamp(0, 1) * 2 - 1, 0),
            child: Container(
              width: 2,
              color: schoolColorsOf(context).textTextPrimary,
            ),
          ),
        ),
    ],
  );
}

class _Track extends StatelessWidget {
  const _Track({required this.fill, this.color});

  final double fill;
  final Color? color;

  @override
  Widget build(BuildContext context) {
    final c = schoolColorsOf(context);
    final radius = BorderRadius.circular(SchoolRadius.pill);
    return Container(
      height: 6,
      decoration: BoxDecoration(
        color: schoolTrack(c),
        borderRadius: radius,
        border: skyEdge(context),
      ),
      alignment: AlignmentDirectional.centerStart,
      child: FractionallySizedBox(
        widthFactor: fill,
        heightFactor: 1,
        child: DecoratedBox(
          decoration: BoxDecoration(
            color: color ?? c.brandPrimary,
            borderRadius: radius,
          ),
        ),
      ),
    );
  }
}

/// One bar split by count, each part in its own colour.
class SplitBar extends StatelessWidget {
  const SplitBar({super.key, required this.parts});

  final List<({int count, Color color})> parts;

  @override
  Widget build(BuildContext context) => ClipRRect(
    borderRadius: BorderRadius.circular(SchoolRadius.control),
    child: SizedBox(
      height: 16,
      child: ColoredBox(
        color: schoolTrack(schoolColorsOf(context)),
        child: TweenAnimationBuilder<double>(
          tween: Tween(begin: 0, end: 1),
          duration: motionDur(context, kFillDuration),
          curve: kEaseOut,
          builder: (_, t, child) => ClipRect(clipper: _Reveal(t), child: child),
          child: Row(
            children: [
              for (final p in parts)
                if (p.count > 0)
                  Expanded(
                    flex: p.count,
                    child: Container(
                      margin: const EdgeInsets.only(right: 2),
                      color: p.color,
                    ),
                  ),
            ],
          ),
        ),
      ),
    ),
  );
}

class _Reveal extends CustomClipper<Rect> {
  const _Reveal(this.t);

  final double t;

  @override
  Rect getClip(Size size) => Rect.fromLTWH(0, 0, size.width * t, size.height);

  @override
  bool shouldReclip(_Reveal old) => old.t != t;
}

/// Bold value over a grey label, up to four across. A [color] draws the
/// dot that ties the figure to its part of a [SplitBar].
class FigureRow extends StatelessWidget {
  const FigureRow({super.key, required this.figures});

  final List<({String value, String label, Color? color})> figures;

  @override
  Widget build(BuildContext context) {
    final c = schoolColorsOf(context);
    return Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        for (final f in figures)
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Row(
                  children: [
                    if (f.color != null) ...[
                      Container(
                        width: 8,
                        height: 8,
                        decoration: BoxDecoration(
                          color: f.color,
                          shape: BoxShape.circle,
                        ),
                      ),
                      const SizedBox(width: SchoolSpacing.sm),
                    ],
                    Flexible(
                      child: FittedBox(
                        fit: BoxFit.scaleDown,
                        child: Text(
                          f.value,
                          style: SchoolType.headline.copyWith(
                            fontWeight: FontWeight.w600,
                            color: c.textTextPrimary,
                            fontFeatures: const [FontFeature.tabularFigures()],
                          ),
                        ),
                      ),
                    ),
                  ],
                ),
                Text(
                  f.label,
                  maxLines: 2,
                  style: SchoolType.caption.copyWith(
                    color: c.textTextSecondary,
                  ),
                ),
              ],
            ),
          ),
      ],
    );
  }
}

// ── Choices ────────────────────────────────────────────────────────

/// Bottom sheet as tall as its [builder] content, scrolling once that
/// outgrows the screen.
Future<T?> showCardSheet<T>(BuildContext context, WidgetBuilder builder) {
  final c = schoolColorsOf(context);
  return showModalBottomSheet<T>(
    context: context,
    useRootNavigator: true,
    useSafeArea: true,
    isScrollControlled: true,
    backgroundColor: c.skyCanvas,
    shape: const RoundedRectangleBorder(
      borderRadius: BorderRadius.vertical(
        top: Radius.circular(SchoolRadius.sheet),
      ),
    ),
    builder: (sheet) => SafeArea(
      top: false,
      // Above the keyboard when the sheet holds a search box.
      minimum: EdgeInsets.only(bottom: MediaQuery.viewInsetsOf(sheet).bottom),
      child: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Center(
            child: Container(
              width: 36,
              height: 4,
              margin: const EdgeInsets.symmetric(vertical: SchoolSpacing.md),
              decoration: BoxDecoration(
                color: schoolTrack(c),
                borderRadius: BorderRadius.circular(SchoolRadius.pill),
              ),
            ),
          ),
          Flexible(
            child: SingleChildScrollView(
              padding: const EdgeInsets.fromLTRB(
                SchoolSpacing.lg,
                SchoolSpacing.xs,
                SchoolSpacing.lg,
                SchoolSpacing.lg,
              ),
              child: builder(sheet),
            ),
          ),
        ],
      ),
    ),
  );
}

/// Bottom sheet of large tiles, within reach of the thumb. Returns the
/// chosen index, or null.
Future<int?> showChoiceSheet(
  BuildContext context, {
  required String title,
  required List<({IconData icon, String label})> options,
}) {
  final c = schoolColorsOf(context);
  return showCardSheet<int>(context, (sheet) {
    Widget tile(int i) => SkyStagger(
      index: i,
      child: HomeCard(
        onTap: () => Navigator.of(sheet).pop(i),
        semanticsLabel: options[i].label,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            IconBadge(icon: options[i].icon, color: c.brandPrimary, size: 44),
            const SizedBox(height: SchoolSpacing.md),
            Text(
              options[i].label,
              style: SchoolType.body.copyWith(
                fontWeight: FontWeight.w600,
                color: c.textTextPrimary,
              ),
            ),
          ],
        ),
      ),
    );
    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Semantics(
          header: true,
          child: Text(
            title,
            style: SchoolType.title.copyWith(
              fontWeight: FontWeight.w600,
              color: c.textTextPrimary,
            ),
          ),
        ),
        const SizedBox(height: SchoolSpacing.lg),
        for (var i = 0; i < options.length; i += 2) ...[
          if (i > 0) const SizedBox(height: SchoolSpacing.sm),
          // An odd last one takes the full width.
          i + 1 < options.length ? CardPair(tile(i), tile(i + 1)) : tile(i),
        ],
      ],
    );
  });
}
