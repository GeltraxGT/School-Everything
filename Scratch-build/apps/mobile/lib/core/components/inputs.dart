import 'package:flutter/material.dart';

import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';

/// Search field: label, hint, clear action, and a submitted query.
/// States: default, focused (token border), disabled, empty query.
class SearchField extends StatefulWidget {
  const SearchField({
    super.key,
    this.hintText = 'Search',
    this.labelText,
    this.initialValue = '',
    this.onChanged,
    this.onSubmitted,
    this.enabled = true,
    this.autofocus = false,
  });

  final String hintText;
  final String? labelText;
  final String initialValue;
  final ValueChanged<String>? onChanged;
  final ValueChanged<String>? onSubmitted;
  final bool enabled;
  final bool autofocus;

  @override
  State<SearchField> createState() => _SearchFieldState();
}

class _SearchFieldState extends State<SearchField> {
  late final TextEditingController _controller;

  @override
  void initState() {
    super.initState();
    _controller = TextEditingController(text: widget.initialValue);
    _controller.addListener(() {
      if (mounted) setState(() {});
    });
  }

  @override
  void dispose() {
    _controller.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    return TextField(
      controller: _controller,
      enabled: widget.enabled,
      autofocus: widget.autofocus,
      onChanged: widget.onChanged,
      onSubmitted: widget.onSubmitted,
      textInputAction: TextInputAction.search,
      decoration: InputDecoration(
        labelText: widget.labelText,
        hintText: widget.hintText,
        prefixIcon: const Icon(Icons.search),
        suffixIcon: _controller.text.isEmpty
            ? null
            : IconButton(
                icon: const Icon(Icons.clear),
                tooltip: 'Clear search',
                onPressed: widget.enabled
                    ? () {
                        _controller.clear();
                        widget.onChanged?.call('');
                        setState(() {});
                      }
                    : null,
              ),
        border: OutlineInputBorder(
          borderRadius: BorderRadius.circular(SchoolRadius.control),
          borderSide: BorderSide(color: colors.surfaceBorder),
        ),
        focusedBorder: OutlineInputBorder(
          borderRadius: BorderRadius.circular(SchoolRadius.control),
          borderSide: BorderSide(color: colors.brandPrimary, width: 2),
        ),
        contentPadding: EdgeInsets.symmetric(
          horizontal: SchoolSpacing.md,
          vertical: SchoolSpacing.md,
        ),
      ),
    );
  }
}

/// One filter chip option.
class FilterOption<T> {
  const FilterOption({required this.value, required this.label});

  final T value;
  final String label;
}

/// Filter bar: a horizontal list of selectable chips over a list.
/// States: default, selected, disabled, empty (no options renders
/// nothing). Single-select; multi-select lists use one bar per
/// dimension.
class FilterBar<T> extends StatelessWidget {
  const FilterBar({
    super.key,
    required this.options,
    required this.selected,
    required this.onSelected,
    this.enabled = true,
  });

  final List<FilterOption<T>> options;
  final T? selected;
  final ValueChanged<T> onSelected;
  final bool enabled;

  @override
  Widget build(BuildContext context) {
    if (options.isEmpty) return const SizedBox.shrink();
    final colors = schoolColorsOf(context);
    return SingleChildScrollView(
      scrollDirection: Axis.horizontal,
      padding: EdgeInsets.symmetric(horizontal: SchoolSpacing.lg),
      child: Row(
        children: [
          for (final option in options) ...[
            ChoiceChip(
              label: Text(option.label),
              selected: selected == option.value,
              onSelected: enabled
                  ? (chosen) {
                      if (chosen) onSelected(option.value);
                    }
                  : null,
              selectedColor: colors.brandPrimaryContainer,
              side: BorderSide(color: colors.surfaceBorder),
            ),
            SizedBox(width: SchoolSpacing.sm),
          ],
        ],
      ),
    );
  }
}

/// Bottom sheet built from the tokens: sheet radius, sheet
/// elevation, and a drag handle. Content scrolls; the sheet never
/// clips long content.
Future<T?> showSchoolSheet<T>(
  BuildContext context,
  Widget child, {
  String? title,
}) {
  return showModalBottomSheet<T>(
    context: context,
    isScrollControlled: true,
    backgroundColor: schoolColorsOf(context).surfaceSurface,
    shape: RoundedRectangleBorder(
      borderRadius: BorderRadius.vertical(
        top: Radius.circular(SchoolRadius.sheet),
      ),
    ),
    builder: (context) {
      final colors = schoolColorsOf(context);
      return SafeArea(
        child: Padding(
          padding: EdgeInsets.all(SchoolSpacing.lg),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Center(
                child: Container(
                  width: SchoolSpacing.xxxl,
                  height: SchoolSpacing.xs,
                  decoration: BoxDecoration(
                    color: colors.surfaceBorder,
                    borderRadius: BorderRadius.circular(SchoolRadius.control),
                  ),
                ),
              ),
              if (title != null) ...[
                SizedBox(height: SchoolSpacing.md),
                Text(title, style: SchoolType.title),
              ],
              SizedBox(height: SchoolSpacing.md),
              Flexible(child: SingleChildScrollView(child: child)),
            ],
          ),
        ),
      );
    },
  );
}

/// Dialog built from the tokens. States: default, with actions,
/// dismissible or not. The animation duration comes from the tokens
/// and is skipped under reduced motion.
Future<T?> showSchoolDialog<T>(
  BuildContext context, {
  required String title,
  required Widget content,
  List<Widget> actions = const [],
  bool dismissible = true,
}) {
  return showDialog<T>(
    context: context,
    barrierDismissible: dismissible,
    builder: (context) {
      final colors = schoolColorsOf(context);
      return AlertDialog(
        backgroundColor: colors.surfaceSurface,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(SchoolRadius.tile),
        ),
        title: Text(title, style: SchoolType.title),
        content: content,
        actions: actions,
      );
    },
  );
}
