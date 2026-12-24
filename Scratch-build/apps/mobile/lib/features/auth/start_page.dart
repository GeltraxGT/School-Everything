import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../core/ui/sky.dart';
import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';

/// Shown while the session is restored: the sign-in sky and name, so
/// the first real screen does not jump.
class StartPage extends StatelessWidget {
  const StartPage({super.key});

  @override
  Widget build(BuildContext context) => AnnotatedRegion<SystemUiOverlayStyle>(
    // White clock and battery: there is no app bar here to set them.
    value: SystemUiOverlayStyle.light,
    child: SkyBackground(
      full: true,
      child: Scaffold(
        backgroundColor: Colors.transparent,
        // About where sign-in puts the name, so it does not jump.
        body: Align(
          alignment: const Alignment(0, -0.32),
          child: Text(
            'EduConnect',
            style: SchoolType.display.copyWith(
              color: schoolColorsOf(context).skyOn,
            ),
          ),
        ),
      ),
    ),
  );
}
