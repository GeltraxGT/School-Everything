import 'package:flutter/cupertino.dart' show CupertinoIcons;
import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../../core/ui/action_dock.dart';
import '../../core/ui/motion.dart';
import '../../core/ui/round_icon_button.dart';
import '../../core/ui/tint_scaffold.dart';
import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import 'screen_states.dart';

/// One captured page, local only: how far it is rotated and
/// whether the crop frame is showing. Pages are placeholder boxes
/// until the §6 images unit lands the real renders and a capture
/// source exists; the review interactions (add, rotate, crop
/// frame, delete) are real local state.
class _UploadPage {
  int turns = 0;
  bool cropFrame = false;
  String? name;
}

/// Upload document (CHANGES.md §3.2, ref 4): capture review.
///
/// A large preview with pill chips above it (+ Add page, Rotate,
/// Crop), a corner "…" menu (Delete this page, Start over), and
/// an [ActionDock] of Submit, Share, Save PDF, and Send to
/// teacher. There is no document-upload endpoint on the server and
/// no capture, share, or PDF plugin in the app, so the dock stays
/// disabled and says so instead of pretending to send anything:
/// pages stay on this device. Adding a page, rotating it, toggling
/// the crop frame, and deleting it all work locally and are what
/// the tests prove.
///
/// There is no async load here, so there is no loading, error, or
/// offline state to render: the two states are empty (no pages
/// yet) and review (one or more pages).
class UploadDocumentPage extends StatefulWidget {
  const UploadDocumentPage({super.key});

  @override
  State<UploadDocumentPage> createState() => _UploadDocumentPageState();
}

class _UploadDocumentPageState extends State<UploadDocumentPage> {
  final List<_UploadPage> _pages = [];
  int _currentIndex = 0;

  bool get _hasPages => _pages.isNotEmpty;

  _UploadPage get _current => _pages[_currentIndex];

  void _addPage() {
    setState(() {
      _pages.add(_UploadPage());
      _currentIndex = _pages.length - 1;
    });
  }

  void _rotateCurrent() {
    if (!_hasPages) return;
    setState(() => _current.turns = (_current.turns + 1) % 4);
  }

  void _toggleCrop() {
    if (!_hasPages) return;
    setState(() => _current.cropFrame = !_current.cropFrame);
  }

  /// No capture source exists yet, so Retake replaces the current
  /// page with a fresh placeholder.
  void _retake() {
    if (!_hasPages) return;
    setState(() => _pages[_currentIndex] = _UploadPage());
  }

  Future<void> _rename() async {
    if (!_hasPages) return;
    final controller = TextEditingController(text: _current.name ?? '');
    final value = await showDialog<String>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('Rename page'),
        content: TextField(
          controller: controller,
          autofocus: true,
          decoration: const InputDecoration(labelText: 'Name'),
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx),
            child: const Text('Cancel'),
          ),
          TextButton(
            onPressed: () => Navigator.pop(ctx, controller.text.trim()),
            child: const Text('Save'),
          ),
        ],
      ),
    );
    controller.dispose();
    if (!mounted || value == null) return;
    setState(() => _current.name = value.isEmpty ? null : value);
  }

  void _deleteCurrent() {
    if (!_hasPages) return;
    setState(() {
      _pages.removeAt(_currentIndex);
      if (_currentIndex >= _pages.length) {
        _currentIndex = _pages.length - 1;
      }
    });
  }

  void _startOver() {
    setState(() {
      _pages.clear();
      _currentIndex = 0;
    });
  }

  Future<void> _showOverflowMenu() async {
    final choice = await showMenu<String>(
      context: context,
      position: const RelativeRect.fromLTRB(100, 100, 16, 0),
      items: const [
        PopupMenuItem(value: 'delete', child: Text('Delete this page')),
        PopupMenuItem(value: 'start-over', child: Text('Start over')),
      ],
    );
    if (!mounted) return;
    if (choice == 'delete') {
      _deleteCurrent();
    } else if (choice == 'start-over') {
      _startOver();
    }
  }

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    final width = MediaQuery.sizeOf(context).width;
    return TintScaffold(
      title: 'Upload document',
      subtitle: 'Leave note · Medical certificate · Homework photo',
      onBack: () => context.pop(),
      body: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          SizedBox(height: SchoolSpacing.md),
          Wrap(
            spacing: SchoolSpacing.sm,
            children: [
              _OutlineChip(
                icon: CupertinoIcons.add,
                label: '+ Add page',
                onTap: _addPage,
              ),
              _OutlineChip(
                icon: CupertinoIcons.crop_rotate,
                label: 'Rotate',
                onTap: _hasPages ? _rotateCurrent : null,
              ),
            ],
          ),
          SizedBox(height: SchoolSpacing.md),
          Expanded(child: _hasPages ? _preview(context) : _empty(context)),
          if (_pages.length > 1) ...[
            SizedBox(height: SchoolSpacing.md),
            Row(
              mainAxisAlignment: MainAxisAlignment.center,
              children: [
                RoundIconButton(
                  icon: CupertinoIcons.chevron_left,
                  onPressed: _currentIndex > 0
                      ? () => setState(() => _currentIndex -= 1)
                      : null,
                  tooltip: 'Previous page',
                ),
                SizedBox(width: SchoolSpacing.md),
                Text(
                  'Page ${_currentIndex + 1} of ${_pages.length}',
                  style: SchoolType.body.copyWith(
                    color: colors.textTextSecondary,
                  ),
                ),
                SizedBox(width: SchoolSpacing.md),
                RoundIconButton(
                  icon: CupertinoIcons.chevron_right,
                  onPressed: _currentIndex < _pages.length - 1
                      ? () => setState(() => _currentIndex += 1)
                      : null,
                  tooltip: 'Next page',
                ),
              ],
            ),
          ],
          SizedBox(height: SchoolSpacing.sm),
          Text(
            'Document upload is not available yet: the server has '
            'no document endpoint, so Upload stays off and '
            'pages stay on this device.',
            style: SchoolType.caption.copyWith(color: colors.textTextSecondary),
            textAlign: TextAlign.center,
          ),
          SizedBox(height: SchoolSpacing.md),
          // Full-bleed dock: the scaffold pads its body by the
          // gutter, so the dock lets itself out to the screen edge.
          // IntrinsicHeight bounds the OverflowBox, which would
          // otherwise take infinite height inside this Column.
          IntrinsicHeight(
            child: OverflowBox(
              minWidth: width,
              maxWidth: width,
              child: ActionDock(
                items: [
                  ActionDockItem(
                    icon: CupertinoIcons.crop,
                    label: 'Crop',
                    onTap: _hasPages ? _toggleCrop : null,
                  ),
                  ActionDockItem(
                    icon: CupertinoIcons.camera,
                    label: 'Retake',
                    onTap: _hasPages ? _retake : null,
                  ),
                  ActionDockItem(
                    icon: CupertinoIcons.pencil,
                    label: 'Rename',
                    onTap: _hasPages ? _rename : null,
                  ),
                  const ActionDockItem(
                    icon: CupertinoIcons.square_arrow_up,
                    label: 'Upload',
                    onTap: null,
                    enabled: false,
                  ),
                ],
              ),
            ),
          ),
        ],
      ),
    );
  }

  Widget _empty(BuildContext context) {
    return ScreenStates.empty(
      title: 'No pages yet',
      body:
          'Add a page to review it here. Pages stay on this '
          'device until upload is available.',
      actionLabel: 'Add a page',
      onAction: _addPage,
    );
  }

  Widget _preview(BuildContext context) {
    final colors = schoolColorsOf(context);
    return Stack(
      key: const ValueKey('upload-preview'),
      children: [
        Center(
          child: RotatedBox(
            quarterTurns: _current.turns,
            child: AspectRatio(
              aspectRatio: 3 / 4,
              child: Container(
                decoration: BoxDecoration(
                  color: colors.surfaceSurface,
                  borderRadius: BorderRadius.circular(SchoolRadius.tile),
                  border: Border.all(color: colors.surfaceBorder),
                ),
                child: Column(
                  mainAxisAlignment: MainAxisAlignment.center,
                  children: [
                    Icon(
                      CupertinoIcons.doc_text,
                      size: SchoolSpacing.xxxl,
                      color: colors.brandPrimary,
                    ),
                    SizedBox(height: SchoolSpacing.md),
                    Text(
                      'Page ${_currentIndex + 1}',
                      style: SchoolType.title.copyWith(
                        color: colors.textTextPrimary,
                      ),
                    ),
                    SizedBox(height: SchoolSpacing.xs),
                    Text(
                      _current.name ?? 'Placeholder',
                      style: SchoolType.caption.copyWith(
                        color: colors.textTextSecondary,
                      ),
                    ),
                  ],
                ),
              ),
            ),
          ),
        ),
        if (_current.cropFrame)
          Center(
            key: const ValueKey('crop-frame'),
            child: FractionallySizedBox(
              widthFactor: 0.6,
              heightFactor: 0.6,
              child: Container(
                decoration: BoxDecoration(
                  border: Border.all(color: colors.brandPrimary, width: 2),
                  borderRadius: BorderRadius.circular(SchoolRadius.card),
                ),
              ),
            ),
          ),
        Positioned(
          bottom: SchoolSpacing.sm,
          right: SchoolSpacing.sm,
          child: RoundIconButton(
            accent: true,
            icon: CupertinoIcons.ellipsis,
            onPressed: _showOverflowMenu,
            tooltip: 'More actions',
          ),
        ),
      ],
    );
  }
}

/// Outline chip (phoneUI §2.6): 36pt visual inside a 44pt hit
/// area, 1pt border, pill radius, body 15/500.
class _OutlineChip extends StatelessWidget {
  const _OutlineChip({
    required this.icon,
    required this.label,
    required this.onTap,
  });

  final IconData icon;
  final String label;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    final enabled = onTap != null;
    final fg = enabled ? colors.textTextPrimary : colors.textTextMuted;
    return Pressable(
      onTap: onTap,
      semanticsLabel: label,
      child: ConstrainedBox(
        constraints: BoxConstraints(minHeight: schoolMinTarget(context)),
        child: Center(
          widthFactor: 1,
          child: Container(
            height: 36,
            padding: EdgeInsets.symmetric(horizontal: SchoolSpacing.md),
            decoration: BoxDecoration(
              color: colors.surfaceSurfaceRaised,
              border: Border.all(color: colors.surfaceBorder),
              borderRadius: BorderRadius.circular(SchoolRadius.pill),
            ),
            child: Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                Text(
                  label,
                  style: SchoolType.body.copyWith(
                    color: fg,
                    fontWeight: FontWeight.w500,
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}
