import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../../core/ui/action_dock.dart';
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
              ActionChip(
                label: const Text('+ Add page'),
                onPressed: _addPage,
              ),
              ActionChip(
                label: const Text('Rotate'),
                onPressed: _hasPages ? _rotateCurrent : null,
              ),
              FilterChip(
                label: const Text('Crop'),
                selected: _hasPages && _current.cropFrame,
                onSelected: _hasPages ? (_) => _toggleCrop() : null,
              ),
            ],
          ),
          SizedBox(height: SchoolSpacing.md),
          Expanded(
            child: _hasPages ? _preview(context) : _empty(context),
          ),
          if (_pages.length > 1) ...[
            SizedBox(height: SchoolSpacing.md),
            Row(
              mainAxisAlignment: MainAxisAlignment.center,
              children: [
                RoundIconButton(
                  icon: Icons.chevron_left,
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
                  icon: Icons.chevron_right,
                  onPressed: _currentIndex < _pages.length - 1
                      ? () => setState(() => _currentIndex += 1)
                      : null,
                  tooltip: 'Next page',
                ),
              ],
            ),
          ],
          SizedBox(height: SchoolSpacing.md),
          ActionDock(
            items: [
              ActionDockItem(
                icon: Icons.send_outlined,
                label: 'Submit',
                onTap: null,
                enabled: false,
              ),
              ActionDockItem(
                icon: Icons.share_outlined,
                label: 'Share',
                onTap: null,
                enabled: false,
              ),
              ActionDockItem(
                icon: Icons.picture_as_pdf_outlined,
                label: 'Save PDF',
                onTap: null,
                enabled: false,
              ),
              ActionDockItem(
                icon: Icons.person_outline,
                label: 'Send to teacher',
                onTap: null,
                enabled: false,
              ),
            ],
          ),
          SizedBox(height: SchoolSpacing.sm),
          Text(
            'Document upload is not available yet: the server has '
            'no document endpoint, so these actions stay off and '
            'pages stay on this device.',
            style: SchoolType.caption.copyWith(
              color: colors.textTextSecondary,
            ),
            textAlign: TextAlign.center,
          ),
          SizedBox(height: SchoolSpacing.lg),
        ],
      ),
    );
  }

  Widget _empty(BuildContext context) {
    return ScreenStates.empty(
      title: 'No pages yet',
      body: 'Add a page to review it here. Pages stay on this '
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
                  borderRadius: BorderRadius.circular(SchoolRadius.card),
                  border: Border.all(color: colors.surfaceBorder),
                ),
                child: Column(
                  mainAxisAlignment: MainAxisAlignment.center,
                  children: [
                    Icon(
                      Icons.description_outlined,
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
                      'Placeholder',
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
                  border: Border.all(
                    color: colors.brandPrimary,
                    width: 2,
                  ),
                  borderRadius: BorderRadius.circular(SchoolRadius.card),
                ),
              ),
            ),
          ),
        Positioned(
          top: SchoolSpacing.sm,
          right: SchoolSpacing.sm,
          child: RoundIconButton(
            icon: Icons.more_horiz,
            onPressed: _showOverflowMenu,
            tooltip: 'More actions',
          ),
        ),
      ],
    );
  }
}
