import 'dart:ui';

import 'package:flutter/cupertino.dart'
    show CupertinoIcons, CupertinoPageTransitionsBuilder;
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';

/// Glass material and the control themes built from it.
///
/// Glass is for controls that float over content: the tab bar, round
/// buttons, and sheets. Content itself sits on plain white cards with
/// [cardShadow]. High contrast and reduced motion get a solid surface
/// with no blur.

/// Neutral grey for disabled buttons and empty bar tracks, mixed from the
/// mode's own ink so it never brings a second hue.
Color schoolTrack(SchoolColors c) => Color.alphaBlend(
  c.textTextPrimary.withValues(alpha: 0.1),
  c.surfaceSurface,
);

/// Soft shadow under a white card on the grey canvas.
List<BoxShadow> cardShadow(BuildContext context) => const [];

/// Blur plus a saturation lift, so colour under the glass stays vivid.
final ImageFilter _glassFilter = ImageFilter.compose(
  outer: const ColorFilter.matrix(<double>[
    1.63, -0.57, -0.06, 0, 0, //
    -0.17, 1.23, -0.06, 0, 0, //
    -0.17, -0.57, 1.74, 0, 0, //
    0, 0, 0, 1, 0, //
  ]),
  inner: ImageFilter.blur(sigmaX: 18, sigmaY: 18, tileMode: TileMode.mirror),
);

/// A floating glass surface: blurred backdrop, translucent fill, and a
/// rim that is bright where light would catch the edge.
class Glass extends StatelessWidget {
  const Glass({
    super.key,
    required this.child,
    this.shape = const StadiumBorder(),
    this.tint,
    this.fillAlpha,
  });

  final Widget child;
  final OutlinedBorder shape;

  /// Coloured glass for the one primary control on a surface.
  final Color? tint;

  /// Overrides the fill opacity; larger surfaces read as thicker.
  final double? fillAlpha;

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    final highContrast = schoolModeOf(context) == SchoolThemeMode.highContrast;
    final dark = Theme.of(context).brightness == Brightness.dark;
    final solid = highContrast || MediaQuery.disableAnimationsOf(context);

    if (solid) {
      return Material(
        color: tint ?? colors.surfaceSurfaceRaised,
        shape: shape.copyWith(side: BorderSide(color: colors.surfaceBorder)),
        clipBehavior: Clip.antiAlias,
        child: child,
      );
    }
    final fill = (tint ?? (dark ? colors.surfaceSurfaceRaised : Colors.white))
        .withValues(alpha: fillAlpha ?? (tint == null ? 0.58 : 0.88));
    return CustomPaint(
      painter: _GlassShadow(shape: shape, strength: dark ? 3 : 1),
      child: ClipPath(
        clipper: ShapeBorderClipper(shape: shape),
        child: BackdropFilter(
          filter: _glassFilter,
          child: CustomPaint(
            foregroundPainter: GlassRim(
              shape: shape,
              strength: dark ? 0.35 : 1,
            ),
            child: ColoredBox(
              color: fill,
              child: Material(type: MaterialType.transparency, child: child),
            ),
          ),
        ),
      ),
    );
  }
}

/// Drop shadow with the shape itself cut out, so it never greys the
/// glass from behind.
class _GlassShadow extends CustomPainter {
  const _GlassShadow({required this.shape, required this.strength});

  final OutlinedBorder shape;
  final double strength;

  @override
  void paint(Canvas canvas, Size size) {
    if (size.isEmpty) return;
    final rect = Offset.zero & size;
    final path = shape.getOuterPath(rect);
    void shadow(double alpha, double dy, double sigma) => canvas.drawPath(
      path.shift(Offset(0, dy)),
      Paint()
        ..color = Colors.black.withValues(alpha: alpha * strength)
        ..maskFilter = MaskFilter.blur(BlurStyle.normal, sigma),
    );
    canvas.save();
    canvas.clipPath(
      Path.combine(
        PathOperation.difference,
        Path()..addRect(rect.inflate(40)),
        path,
      ),
    );
    shadow(0.12, 3, 6);
    shadow(0.08, 0.5, 1);
    canvas.restore();
  }

  @override
  bool shouldRepaint(_GlassShadow old) =>
      old.shape != shape || old.strength != strength;
}

/// The lit edge of a glass shape: brightest top-left, a softer return
/// bottom-right, and a faint inner glow along the top.
class GlassRim extends CustomPainter {
  const GlassRim({required this.shape, this.strength = 1});

  final OutlinedBorder shape;
  final double strength;

  @override
  void paint(Canvas canvas, Size size) {
    if (size.isEmpty) return;
    final rect = Offset.zero & size;
    Color white(double a) => Colors.white.withValues(alpha: a * strength);
    final path = shape.getOuterPath(rect.deflate(0.75));
    canvas.save();
    canvas.clipPath(shape.getOuterPath(rect));
    canvas.drawPath(
      path.shift(const Offset(0, 1.5)),
      Paint()
        ..style = PaintingStyle.stroke
        ..strokeWidth = 3
        ..maskFilter = const MaskFilter.blur(BlurStyle.normal, 2)
        ..color = white(0.35),
    );
    canvas.drawPath(
      path,
      Paint()
        ..style = PaintingStyle.stroke
        ..strokeWidth = 1.2
        ..shader = LinearGradient(
          begin: Alignment.topLeft,
          end: Alignment.bottomRight,
          colors: [white(0.95), white(0.15), white(0.10), white(0.7)],
          stops: const [0, 0.4, 0.6, 1],
        ).createShader(rect),
    );
    canvas.restore();
  }

  @override
  bool shouldRepaint(GlassRim old) =>
      old.shape != shape || old.strength != strength;
}

/// Pale-blue rounded square with a brand glyph. [color] is ignored (one
/// accent for every icon); it stays so callers compile.
class IconBadge extends StatelessWidget {
  const IconBadge({
    super.key,
    required this.icon,
    required this.color,
    this.size = 32,
  });

  final IconData icon;
  final Color color;
  final double size;

  @override
  Widget build(BuildContext context) {
    final c = schoolColorsOf(context);
    return Container(
      width: size,
      height: size,
      decoration: ShapeDecoration(
        color: c.skyPressed,
        shape: RoundedSuperellipseBorder(
          borderRadius: BorderRadius.circular(size * 0.3),
          side: schoolModeOf(context) == SchoolThemeMode.highContrast
              ? BorderSide(color: c.surfaceBorder)
              : BorderSide.none,
        ),
      ),
      child: Icon(icon, size: size * 0.56, color: c.brandPrimary),
    );
  }
}

/// Buttons, fields, cards, tabs, and sheets for one token mode, so
/// every screen picks them up from [ThemeData].
ThemeData withGlassControls(
  ThemeData base,
  SchoolThemeMode mode,
  SchoolColors c,
) {
  final highContrast = mode == SchoolThemeMode.highContrast;
  const pill = StadiumBorder();
  final label = SchoolType.body.copyWith(
    fontSize: 16,
    height: 1.25,
    fontWeight: FontWeight.w600,
  );

  Color pressed(Color base, Set<WidgetState> states) =>
      states.contains(WidgetState.pressed)
      ? Color.alphaBlend(Colors.black.withValues(alpha: 0.12), base)
      : base;

  final field = OutlineInputBorder(
    borderRadius: BorderRadius.circular(SchoolRadius.tile),
    borderSide: BorderSide(color: c.surfaceBorder),
  );

  return base.copyWith(
    splashFactory: NoSplash.splashFactory,
    scaffoldBackgroundColor: c.skyCanvas,
    pageTransitionsTheme: const PageTransitionsTheme(
      builders: {
        TargetPlatform.android: CupertinoPageTransitionsBuilder(),
        TargetPlatform.iOS: CupertinoPageTransitionsBuilder(),
      },
    ),
    filledButtonTheme: FilledButtonThemeData(
      style: ButtonStyle(
        shape: const WidgetStatePropertyAll(pill),
        minimumSize: const WidgetStatePropertyAll(Size(64, 48)),
        padding: const WidgetStatePropertyAll(
          EdgeInsets.symmetric(horizontal: 22, vertical: 12),
        ),
        textStyle: WidgetStatePropertyAll(label),
        backgroundColor: WidgetStateProperty.resolveWith(
          (s) => s.contains(WidgetState.disabled)
              ? schoolTrack(c)
              : pressed(c.brandPrimary, s),
        ),
        foregroundColor: WidgetStateProperty.resolveWith(
          (s) => s.contains(WidgetState.disabled)
              ? c.textTextMuted
              : c.brandOnPrimary,
        ),
      ),
    ),
    outlinedButtonTheme: OutlinedButtonThemeData(
      style: ButtonStyle(
        shape: const WidgetStatePropertyAll(pill),
        minimumSize: const WidgetStatePropertyAll(Size(64, 48)),
        padding: const WidgetStatePropertyAll(
          EdgeInsets.symmetric(horizontal: 22, vertical: 12),
        ),
        textStyle: WidgetStatePropertyAll(label),
        side: WidgetStatePropertyAll(
          highContrast ? BorderSide(color: c.surfaceBorder) : BorderSide.none,
        ),
        backgroundColor: WidgetStateProperty.resolveWith(
          (s) => pressed(c.skyRow, s),
        ),
        foregroundColor: WidgetStateProperty.resolveWith(
          (s) => s.contains(WidgetState.disabled)
              ? c.textTextMuted
              : c.textTextPrimary,
        ),
      ),
    ),
    textButtonTheme: TextButtonThemeData(
      style: ButtonStyle(
        shape: const WidgetStatePropertyAll(pill),
        textStyle: WidgetStatePropertyAll(label.copyWith(fontSize: 15)),
        foregroundColor: WidgetStateProperty.resolveWith(
          (s) =>
              s.contains(WidgetState.disabled) ? c.textTextMuted : c.textLink,
        ),
      ),
    ),
    actionIconTheme: ActionIconThemeData(
      backButtonIconBuilder: (_) => const GlassBackIcon(),
    ),
    appBarTheme: AppBarTheme(
      backgroundColor: c.surfaceSurface,
      centerTitle: true,
      foregroundColor: c.textTextPrimary,
      surfaceTintColor: Colors.transparent,
      systemOverlayStyle: c.surfaceSurface.computeLuminance() < 0.3
          ? SystemUiOverlayStyle.light
          : SystemUiOverlayStyle.dark,
      elevation: 0,
      scrolledUnderElevation: 0,
      titleTextStyle: SchoolType.headline.copyWith(
        fontSize: 18,
        fontWeight: FontWeight.w600,
        color: c.textTextPrimary,
      ),
    ),
    cardTheme: CardThemeData(
      color: c.surfaceSurface,
      surfaceTintColor: Colors.transparent,
      shadowColor: Colors.black.withValues(alpha: 0.35),
      elevation: 0,
      // The gap to the next card; the first card sits on the page padding.
      margin: const EdgeInsets.only(bottom: SchoolSpacing.sm),
      clipBehavior: Clip.antiAlias,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(SchoolRadius.card),
        side: highContrast
            ? BorderSide(color: c.surfaceBorder)
            : BorderSide.none,
      ),
    ),
    listTileTheme: ListTileThemeData(
      iconColor: c.textTextSecondary,
      titleTextStyle: SchoolType.body.copyWith(
        fontSize: 16,
        fontWeight: FontWeight.w600,
        color: c.textTextPrimary,
      ),
      subtitleTextStyle: SchoolType.caption.copyWith(
        color: c.textTextSecondary,
      ),
    ),
    dividerTheme: DividerThemeData(color: c.surfaceDivider, thickness: 1),
    inputDecorationTheme: InputDecorationTheme(
      filled: true,
      fillColor: c.surfaceSurface,
      contentPadding: const EdgeInsets.symmetric(horizontal: 16, vertical: 15),
      hintStyle: SchoolType.body.copyWith(color: c.textTextMuted),
      labelStyle: SchoolType.body.copyWith(color: c.textTextSecondary),
      prefixIconColor: c.textTextMuted,
      suffixIconColor: c.textTextMuted,
      border: field,
      enabledBorder: field,
      disabledBorder: field,
      focusedBorder: field.copyWith(
        borderSide: BorderSide(color: c.brandPrimary, width: 2),
      ),
    ),
    chipTheme: ChipThemeData(
      backgroundColor: c.surfaceSurface,
      selectedColor: c.brandPrimary,
      showCheckmark: false,
      shape: const StadiumBorder(),
      side: highContrast ? BorderSide(color: c.surfaceBorder) : BorderSide.none,
      padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 6),
      labelStyle: SchoolType.caption.copyWith(
        fontWeight: FontWeight.w600,
        color: WidgetStateColor.resolveWith(
          (s) => s.contains(WidgetState.selected)
              ? c.brandOnPrimary
              : c.textTextPrimary,
        ),
      ),
    ),
    tabBarTheme: TabBarThemeData(
      indicator: ShapeDecoration(color: c.brandPrimary, shape: pill),
      indicatorSize: TabBarIndicatorSize.tab,
      dividerColor: Colors.transparent,
      labelColor: c.brandOnPrimary,
      unselectedLabelColor: c.textTextSecondary,
      labelStyle: SchoolType.caption.copyWith(
        fontSize: 14,
        fontWeight: FontWeight.w600,
      ),
      unselectedLabelStyle: SchoolType.caption.copyWith(
        fontSize: 14,
        fontWeight: FontWeight.w500,
      ),
      overlayColor: const WidgetStatePropertyAll(Colors.transparent),
      splashFactory: NoSplash.splashFactory,
    ),
    bottomSheetTheme: BottomSheetThemeData(
      backgroundColor: c.skyCanvas,
      surfaceTintColor: Colors.transparent,
      shape: const RoundedRectangleBorder(
        borderRadius: BorderRadius.vertical(
          top: Radius.circular(SchoolRadius.sheet),
        ),
      ),
    ),
    dialogTheme: DialogThemeData(
      backgroundColor: c.surfaceSurface,
      surfaceTintColor: Colors.transparent,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(SchoolRadius.sheet),
      ),
    ),
  );
}

/// The thin back arrow, used by every app bar.
class GlassBackIcon extends StatelessWidget {
  const GlassBackIcon({super.key});

  @override
  Widget build(BuildContext context) => Icon(
    CupertinoIcons.arrow_left,
    size: 22,
    color: schoolColorsOf(context).textTextPrimary,
  );
}
