import 'package:flutter/material.dart';

import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';

/// Top bar for a Home screen: a title, an optional subtitle, and
/// trailing actions. States: default, with actions, with a back
/// affordance. The title names the person or the screen, never a
/// mock label.
class TopBar extends StatelessWidget implements PreferredSizeWidget {
  const TopBar({
    super.key,
    required this.title,
    this.subtitle,
    this.actions = const [],
    this.onBack,
  });

  final String title;
  final String? subtitle;
  final List<Widget> actions;
  final VoidCallback? onBack;

  @override
  Size get preferredSize => const Size.fromHeight(kToolbarHeight);

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    return AppBar(
      backgroundColor: colors.surfaceSurface,
      foregroundColor: colors.textTextPrimary,
      elevation: SchoolElevation.row,
      leading: onBack == null
          ? null
          : IconButton(
              icon: const Icon(Icons.arrow_back),
              onPressed: onBack,
              tooltip: 'Back',
            ),
      title: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        mainAxisSize: MainAxisSize.min,
        children: [
          Text(title, style: SchoolType.title),
          if (subtitle != null)
            Text(
              subtitle!,
              style: SchoolType.caption.copyWith(
                color: colors.textTextSecondary,
              ),
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
            ),
        ],
      ),
      actions: actions,
    );
  }
}

/// One selectable option in a switcher (role or child).
class SwitcherOption<T> {
  const SwitcherOption({required this.value, required this.label});

  final T value;
  final String label;
}

/// Role switcher: a segmented control over the roles this account
/// holds. States: default, selected, disabled (a role with no
/// access cannot be selected). The shell supplies the options; the
/// server still decides what each role may load.
class RoleSwitcher<T> extends StatelessWidget {
  const RoleSwitcher({
    super.key,
    required this.options,
    required this.selected,
    required this.onSelected,
    this.enabled = true,
  });

  final List<SwitcherOption<T>> options;
  final T selected;
  final ValueChanged<T> onSelected;
  final bool enabled;

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    return Semantics(
      label: 'Role',
      child: SegmentedButton<T>(
        segments: [
          for (final option in options)
            ButtonSegment<T>(
              value: option.value,
              label: Text(option.label),
              enabled: enabled,
            ),
        ],
        selected: {selected},
        onSelectionChanged: enabled
            ? (selection) {
                if (selection.isNotEmpty) onSelected(selection.first);
              }
            : null,
        style: ButtonStyle(
          backgroundColor: WidgetStateProperty.resolveWith((states) {
            if (states.contains(WidgetState.selected)) {
              return colors.brandPrimary;
            }
            return colors.surfaceSurface;
          }),
          foregroundColor: WidgetStateProperty.resolveWith((states) {
            if (states.contains(WidgetState.selected)) {
              return colors.brandOnPrimary;
            }
            return colors.textTextPrimary;
          }),
          side: WidgetStateProperty.all(
            BorderSide(color: colors.surfaceBorder),
          ),
        ),
      ),
    );
  }
}

/// Child switcher: a parent with several children picks which child
/// the Home tiles describe. A single child renders as plain text,
/// not a control with one option.
class ChildSwitcher extends StatelessWidget {
  const ChildSwitcher({
    super.key,
    required this.children,
    required this.selectedId,
    required this.onSelected,
  });

  final List<SwitcherOption<String>> children;
  final String selectedId;
  final ValueChanged<String> onSelected;

  @override
  Widget build(BuildContext context) {
    if (children.length <= 1) {
      final label = children.isEmpty ? '' : children.first.label;
      return Text(
        label,
        style: SchoolType.headline,
        maxLines: 1,
        overflow: TextOverflow.ellipsis,
      );
    }
    return DropdownButtonFormField<String>(
      initialValue: selectedId,
      decoration: InputDecoration(
        labelText: 'Child',
        border: OutlineInputBorder(
          borderRadius: BorderRadius.circular(SchoolRadius.control),
        ),
        contentPadding: EdgeInsets.symmetric(
          horizontal: SchoolSpacing.md,
          vertical: SchoolSpacing.sm,
        ),
      ),
      items: [
        for (final child in children)
          DropdownMenuItem<String>(
            value: child.value,
            child: Text(child.label, overflow: TextOverflow.ellipsis),
          ),
      ],
      onChanged: (value) {
        if (value != null) onSelected(value);
      },
    );
  }
}

/// Theme-mode selector: the settings-level switch for light, dark,
/// and high contrast. U5 wires it into Me; it is usable anywhere a
/// [ThemeModeController] is in scope.
class ThemeModeSelector extends StatelessWidget {
  const ThemeModeSelector({super.key, required this.controller});

  final ThemeModeController controller;

  @override
  Widget build(BuildContext context) {
    return ListenableBuilder(
      listenable: controller,
      builder: (context, _) {
        return RoleSwitcher<SchoolThemeMode>(
          options: const [
            SwitcherOption(
              value: SchoolThemeMode.lavender,
              label: 'Lavender',
            ),
            SwitcherOption(
              value: SchoolThemeMode.lavenderDark,
              label: 'Lavender dark',
            ),
            SwitcherOption(
              value: SchoolThemeMode.light,
              label: 'Light',
            ),
            SwitcherOption(value: SchoolThemeMode.dark, label: 'Dark'),
            SwitcherOption(
              value: SchoolThemeMode.highContrast,
              label: 'High contrast',
            ),
          ],
          selected: controller.mode,
          onSelected: controller.setMode,
        );
      },
    );
  }
}
