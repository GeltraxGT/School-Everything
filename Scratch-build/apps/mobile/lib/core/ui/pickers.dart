import 'package:flutter/cupertino.dart' show CupertinoIcons;
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import 'illustrations.dart';
import 'motion.dart';
import 'sky.dart';

/// Lists longer than this get a search box in their sheet.
const int kSearchableOptions = 8;

/// One tap to change child. Up to three share the width, with a thumb that
/// slides between them. From four on, the row scrolls sideways and brings
/// the chosen child to the middle, so a name is never squeezed away.
class ChildSwitch extends StatefulWidget {
  const ChildSwitch({
    super.key,
    required this.children,
    required this.selectedId,
    required this.onSelect,
    this.onSky = false,
  });

  final List<({String id, String name})> children;
  final String? selectedId;
  final ValueChanged<String> onSelect;

  /// True on the blue of Home, false on the pale canvas.
  final bool onSky;

  @override
  State<ChildSwitch> createState() => _ChildSwitchState();
}

class _ChildSwitchState extends State<ChildSwitch> {
  final _selectedKey = GlobalKey();

  /// Whole names need the scrolling row too: cut to a third of the width,
  /// two of them can look the same.
  bool get _scrolls =>
      widget.children.length > 3 ||
      widget.children.indexed.any(
        (c) => _label(c.$1) == c.$2.name && c.$2.name.contains(' '),
      );

  @override
  void initState() {
    super.initState();
    _reveal(Duration.zero);
  }

  @override
  void didUpdateWidget(ChildSwitch old) {
    super.didUpdateWidget(old);
    if (old.selectedId != widget.selectedId) {
      _reveal(const Duration(milliseconds: 360));
    }
  }

  void _reveal(Duration duration) {
    WidgetsBinding.instance.addPostFrameCallback((_) {
      final target = _selectedKey.currentContext;
      if (!mounted || !_scrolls || target == null) return;
      Scrollable.ensureVisible(
        target,
        alignment: 0.5,
        duration: motionDur(context, duration),
        curve: kEaseOut,
      );
    });
  }

  /// First names. Children who share one go by the first word only they
  /// have ("Ali" and "Omar" for Mohammed Ali and Mohammed Omar), or by the
  /// whole name when there is none.
  String _label(int i) {
    final words = widget.children[i].name.split(' ');
    final others = [
      for (final (j, x) in widget.children.indexed)
        if (j != i) x.name.split(' '),
    ];
    if (others.every((o) => o.first != words.first)) return words.first;
    return words.where((w) => !others.any((o) => o.contains(w))).firstOrNull ??
        widget.children[i].name;
  }

  Widget _child(BuildContext context, int i) {
    final c = schoolColorsOf(context);
    final child = widget.children[i];
    final selected = child.id == widget.selectedId;
    final ink = widget.onSky
        ? (selected ? c.skyTop : c.skyOn)
        : (selected ? c.brandOnPrimary : c.textTextPrimary);
    return Semantics(
      key: selected ? _selectedKey : null,
      selected: selected,
      button: true,
      label: 'Show ${child.name}',
      excludeSemantics: true,
      onTap: () => _pick(child.id),
      child: GestureDetector(
        behavior: HitTestBehavior.opaque,
        onTap: () => _pick(child.id),
        child: AnimatedContainer(
          duration: motionDur(context, const Duration(milliseconds: 200)),
          padding: const EdgeInsets.symmetric(horizontal: SchoolSpacing.md),
          decoration: BoxDecoration(
            color: _scrolls && selected ? _thumb(c) : Colors.transparent,
            borderRadius: BorderRadius.circular(SchoolRadius.pill),
          ),
          child: Row(
            mainAxisSize: _scrolls ? MainAxisSize.min : MainAxisSize.max,
            mainAxisAlignment: MainAxisAlignment.center,
            children: [
              SchoolIllustrations.avatarImage(child.id, size: 26),
              const SizedBox(width: SchoolSpacing.sm),
              Flexible(
                child: AnimatedDefaultTextStyle(
                  duration: motionDur(
                    context,
                    const Duration(milliseconds: 200),
                  ),
                  style: SchoolType.body.copyWith(
                    fontWeight: selected ? FontWeight.w600 : FontWeight.w500,
                    color: ink,
                  ),
                  child: Text(
                    _label(i),
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                  ),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }

  void _pick(String id) {
    if (id == widget.selectedId) return;
    HapticFeedback.selectionClick();
    widget.onSelect(id);
  }

  Color _thumb(SchoolColors c) => widget.onSky ? c.skyToday : c.brandPrimary;

  @override
  Widget build(BuildContext context) {
    final c = schoolColorsOf(context);
    final n = widget.children.length;
    final index = widget.children
        .indexWhere((x) => x.id == widget.selectedId)
        .clamp(0, n - 1);
    return Container(
      height: 48,
      clipBehavior: Clip.antiAlias,
      decoration: BoxDecoration(
        color: widget.onSky
            ? c.skyTop.withValues(alpha: 0.45)
            : c.surfaceSurface,
        borderRadius: BorderRadius.circular(SchoolRadius.pill),
        border: widget.onSky ? null : skyEdge(context),
      ),
      child: _scrolls
          ? LayoutBuilder(
              builder: (context, box) => SingleChildScrollView(
                scrollDirection: Axis.horizontal,
                padding: const EdgeInsets.all(SchoolSpacing.xs),
                child: ConstrainedBox(
                  constraints: BoxConstraints(
                    minWidth: box.maxWidth - 2 * SchoolSpacing.xs,
                  ),
                  child: Row(
                    mainAxisAlignment: MainAxisAlignment.spaceBetween,
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [for (var i = 0; i < n; i++) _child(context, i)],
                  ),
                ),
              ),
            )
          : Stack(
              children: [
                Padding(
                  padding: const EdgeInsets.all(SchoolSpacing.xs),
                  child: AnimatedAlign(
                    alignment: Alignment(
                      n == 1 ? 0 : -1 + 2 * index / (n - 1),
                      0,
                    ),
                    duration: motionDur(
                      context,
                      const Duration(milliseconds: 360),
                    ),
                    curve: kEaseOut,
                    child: FractionallySizedBox(
                      widthFactor: 1 / n,
                      heightFactor: 1,
                      child: DecoratedBox(
                        decoration: BoxDecoration(
                          color: _thumb(c),
                          borderRadius: BorderRadius.circular(
                            SchoolRadius.pill,
                          ),
                        ),
                      ),
                    ),
                  ),
                ),
                Positioned.fill(
                  child: Row(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      for (var i = 0; i < n; i++)
                        Expanded(child: _child(context, i)),
                    ],
                  ),
                ),
              ],
            ),
    );
  }
}

/// A field that opens its options in a sheet, within reach of the thumb,
/// instead of a menu over the page. The caller holds [value].
class SheetDropdown<T> extends StatelessWidget {
  const SheetDropdown({
    super.key,
    required this.label,
    required this.value,
    required this.options,
    required this.onChanged,
  });

  final String label;
  final T? value;

  /// The value and the words for each option.
  final List<(T, String)> options;
  final ValueChanged<T> onChanged;

  @override
  Widget build(BuildContext context) {
    final c = schoolColorsOf(context);
    final i = options.indexWhere((o) => o.$1 == value);
    final shown = i < 0 ? null : options[i].$2;
    return Pressable(
      onTap: options.isEmpty
          ? null
          : () async {
              final picked = await showOptionSheet(
                context,
                title: label,
                options: [for (final o in options) o.$2],
                selected: i,
              );
              if (picked != null && picked != i && context.mounted) {
                onChanged(options[picked].$1);
              }
            },
      semanticsLabel: '$label: ${shown ?? 'not chosen'}',
      child: ExcludeSemantics(
        child: InputDecorator(
          isEmpty: shown == null,
          decoration: InputDecoration(
            labelText: label,
            suffixIcon: Icon(
              CupertinoIcons.chevron_down,
              size: 18,
              color: c.textTextSecondary,
            ),
          ),
          child: shown == null
              ? null
              : Text(
                  shown,
                  maxLines: 2,
                  overflow: TextOverflow.ellipsis,
                  style: SchoolType.body.copyWith(
                    fontSize: 16,
                    color: c.textTextPrimary,
                  ),
                ),
        ),
      ),
    );
  }
}

/// The options as cards with a tick on the current one. Returns the chosen
/// index, or null when closed.
Future<int?> showOptionSheet(
  BuildContext context, {
  required String title,
  required List<String> options,
  required int selected,
}) => showCardSheet<int>(
  context,
  (_) => _OptionList(title: title, options: options, selected: selected),
);

class _OptionList extends StatefulWidget {
  const _OptionList({
    required this.title,
    required this.options,
    required this.selected,
  });

  final String title;
  final List<String> options;
  final int selected;

  @override
  State<_OptionList> createState() => _OptionListState();
}

class _OptionListState extends State<_OptionList> {
  String _query = '';

  @override
  Widget build(BuildContext context) {
    final c = schoolColorsOf(context);
    final query = _query.trim().toLowerCase();
    final shown = [
      for (var i = 0; i < widget.options.length; i++)
        if (widget.options[i].toLowerCase().contains(query)) i,
    ];
    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Semantics(
          header: true,
          child: Text(
            widget.title,
            style: SchoolType.title.copyWith(
              fontWeight: FontWeight.w600,
              color: c.textTextPrimary,
            ),
          ),
        ),
        const SizedBox(height: SchoolSpacing.lg),
        if (widget.options.length > kSearchableOptions) ...[
          TextField(
            onChanged: (text) => setState(() => _query = text),
            decoration: const InputDecoration(
              hintText: 'Search',
              prefixIcon: Icon(CupertinoIcons.search, size: 20),
            ),
          ),
          const SizedBox(height: SchoolSpacing.md),
        ],
        if (shown.isEmpty)
          Padding(
            padding: const EdgeInsets.symmetric(vertical: SchoolSpacing.xl),
            child: Text(
              'No match for “${_query.trim()}”.',
              textAlign: TextAlign.center,
              style: SchoolType.body.copyWith(color: c.textTextSecondary),
            ),
          ),
        for (final (row, i) in shown.indexed) ...[
          if (row > 0) const SizedBox(height: SchoolSpacing.sm),
          Semantics(
            selected: i == widget.selected,
            child: HomeCard(
              onTap: () => Navigator.of(context).pop(i),
              semanticsLabel: widget.options[i],
              child: Row(
                children: [
                  Expanded(
                    child: Text(
                      widget.options[i],
                      style: SchoolType.body.copyWith(
                        fontSize: 16,
                        fontWeight: i == widget.selected
                            ? FontWeight.w600
                            : FontWeight.w500,
                        color: c.textTextPrimary,
                      ),
                    ),
                  ),
                  if (i == widget.selected)
                    Icon(
                      CupertinoIcons.checkmark_alt,
                      size: 22,
                      color: c.brandPrimary,
                    ),
                ],
              ),
            ),
          ),
        ],
      ],
    );
  }
}
