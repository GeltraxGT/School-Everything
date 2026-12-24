import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import 'glass.dart';

/// Shared motion gate and primitives (phoneUI §3).
///
/// Every animation in the lavender library goes through this file.
/// Durations come from [SchoolMotion] and the easing from the token
/// `motion.easing`; reduced motion (the platform's disable-animations
/// flag) turns every duration into zero and every scale into 1.

/// Token easing `cubic-bezier(0.2, 0, 0, 1)`.
const Curve kMotionEasing = Cubic(0.2, 0, 0, 1);

/// Sheet spring (iOS sheet feel; no overshoot visible).
final SpringDescription kSheetSpring = SpringDescription(
  mass: 1,
  stiffness: 400,
  damping: 34,
);

/// True when the platform asks for reduced motion.
bool reduceMotion(BuildContext c) => MediaQuery.of(c).disableAnimations;

/// [d] under normal settings, [Duration.zero] under reduced motion.
Duration motionDur(BuildContext c, Duration d) =>
    reduceMotion(c) ? Duration.zero : d;

/// Press feedback for any tappable surface.
///
/// Scales to 0.97 at once on press and springs back on release. A quick
/// tap still plays the whole press, so every touch is answered. Under reduced motion there is no scale, but the 0.85
/// opacity feedback stays. Taps fire a selection click. A null
/// [onTap] renders the child with no feedback and no semantics
/// button.
class Pressable extends StatefulWidget {
  const Pressable({
    super.key,
    required this.child,
    required this.onTap,
    this.semanticsLabel,
    this.onLongPress,
  });

  final Widget child;
  final VoidCallback? onTap;
  final String? semanticsLabel;

  /// Optional long press (for example a row's mute and archive menu).
  final VoidCallback? onLongPress;

  @override
  State<Pressable> createState() => _PressableState();
}

class _PressableState extends State<Pressable> {
  static const double _pressedScale = 0.97;
  static const double _pressedOpacity = 0.85;

  static const _down = Duration(milliseconds: 90);
  static const _up = Duration(milliseconds: 260);

  bool _pressed = false;
  bool _held = false;

  /// The press has played to its end.
  bool _landed = false;

  void _press() => setState(() {
    _pressed = _held = true;
    _landed = false;
  });

  void _release() {
    _held = false;
    if (_landed || reduceMotion(context)) setState(() => _pressed = false);
  }

  void _onEnd() {
    if (!_pressed) return;
    _landed = true;
    if (!_held) setState(() => _pressed = false);
  }

  void _handleTap() {
    HapticFeedback.selectionClick();
    widget.onTap?.call();
  }

  @override
  Widget build(BuildContext context) {
    final enabled = widget.onTap != null;
    final pressed = _pressed && enabled;
    final reduce = reduceMotion(context);
    final duration = motionDur(context, pressed ? _down : _up);

    Widget body = widget.child;
    if (!reduce) {
      body = AnimatedScale(
        scale: pressed ? _pressedScale : 1,
        duration: duration,
        curve: pressed ? kMotionEasing : Curves.easeOutBack,
        child: body,
      );
    }
    body = AnimatedOpacity(
      opacity: pressed ? _pressedOpacity : 1,
      duration: duration,
      curve: kMotionEasing,
      onEnd: _onEnd,
      child: body,
    );

    return Semantics(
      button: enabled,
      enabled: enabled,
      label: widget.semanticsLabel,
      child: FocusableActionDetector(
        enabled: enabled,
        mouseCursor: enabled
            ? SystemMouseCursors.click
            : SystemMouseCursors.basic,
        actions: <Type, Action<Intent>>{
          ActivateIntent: CallbackAction<Intent>(
            onInvoke: (_) {
              _handleTap();
              return null;
            },
          ),
        },
        child: GestureDetector(
          behavior: HitTestBehavior.opaque,
          onTapDown: enabled ? (_) => _press() : null,
          onTapUp: enabled ? (_) => _release() : null,
          onTapCancel: enabled ? _release : null,
          onTap: enabled ? _handleTap : null,
          onLongPress: enabled && widget.onLongPress != null
              ? widget.onLongPress
              : null,
          child: body,
        ),
      ),
    );
  }
}

/// Skeleton loading block: a linear 1200 ms sweep from `surface.chip`
/// through `surface.surfaceRaised` and back, across [child]'s box.
///
/// Under reduced motion it is a static `surface.chip` block with no
/// animation ticking.
class Shimmer extends StatefulWidget {
  const Shimmer({super.key, required this.child});

  final Widget child;

  static const Duration period = Duration(milliseconds: 1200);

  @override
  State<Shimmer> createState() => _ShimmerState();
}

class _ShimmerState extends State<Shimmer> with SingleTickerProviderStateMixin {
  AnimationController? _controller;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (reduceMotion(context)) {
      _controller?.dispose();
      _controller = null;
    } else {
      _controller ??= AnimationController(vsync: this, duration: Shimmer.period)
        ..repeat();
    }
  }

  @override
  void dispose() {
    _controller?.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    final controller = _controller;
    if (controller == null) {
      return ColoredBox(color: schoolTrack(colors), child: widget.child);
    }
    return AnimatedBuilder(
      animation: controller,
      child: widget.child,
      builder: (context, child) {
        final shift = controller.value * 2 - 1;
        return ShaderMask(
          blendMode: BlendMode.srcATop,
          shaderCallback: (bounds) => LinearGradient(
            colors: [
              schoolTrack(colors),
              colors.surfaceSurfaceRaised,
              schoolTrack(colors),
            ],
            stops: const [0.35, 0.5, 0.65],
            transform: _SlideGradient(shift),
          ).createShader(bounds),
          child: child,
        );
      },
    );
  }
}

class _SlideGradient extends GradientTransform {
  const _SlideGradient(this.percent);

  final double percent;

  @override
  Matrix4? transform(Rect bounds, {TextDirection? textDirection}) =>
      Matrix4.translationValues(bounds.width * percent, 0, 0);
}
