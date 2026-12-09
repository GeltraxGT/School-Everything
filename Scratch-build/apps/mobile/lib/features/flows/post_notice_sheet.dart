import 'package:flutter/material.dart';

import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';

/// Post notice (CHANGES.md §3.1 teacher quick action): a simple
/// sheet form, not a stepper.
///
/// Fields: title, audience (the server's announcement audiences),
/// body. Validation is local: title and body are required, and the
/// Post button stays disabled until both are filled.
///
/// The button stays disabled for a second reason, named on the
/// sheet instead of hidden: posting a notice is creating an
/// announcement conversation, which needs
/// `communication.conversation.manage`, and no preset teacher role
/// holds it (nor `communication.moderate`, which posting into an
/// announcement also accepts); an announcement also needs at least
/// one recipient member id, which the app has no directory to
/// resolve. So the form collects a real, validatable notice and
/// tells the teacher exactly why it cannot be sent yet. When the
/// backend grants the permission, the Post button is where the
/// `POST /api/v1/communication/conversations` call goes.
class PostNoticeSheet extends StatefulWidget {
  const PostNoticeSheet({super.key});

  @override
  State<PostNoticeSheet> createState() => _PostNoticeSheetState();
}

class _PostNoticeSheetState extends State<PostNoticeSheet> {
  final _title = TextEditingController();
  final _body = TextEditingController();
  String _audience = 'all';

  @override
  void dispose() {
    _title.dispose();
    _body.dispose();
    super.dispose();
  }

  bool get _valid =>
      _title.text.trim().isNotEmpty && _body.text.trim().isNotEmpty;

  String get _audienceLabel => switch (_audience) {
        'parents' => 'Parents',
        'students' => 'Students',
        'staff' => 'Staff',
        _ => 'Everyone',
      };

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    return SafeArea(
      child: Padding(
        padding: EdgeInsets.fromLTRB(
          SchoolSpacing.lg,
          SchoolSpacing.sm,
          SchoolSpacing.lg,
          SchoolSpacing.lg,
        ),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Center(
              child: Container(
                width: 36,
                height: 4,
                decoration: BoxDecoration(
                  color: colors.surfaceChip,
                  borderRadius: BorderRadius.circular(SchoolRadius.pill),
                ),
              ),
            ),
            SizedBox(height: SchoolSpacing.sm),
            Text('Post notice', style: SchoolType.title),
            SizedBox(height: SchoolSpacing.md),
            TextField(
              controller: _title,
              textCapitalization: TextCapitalization.sentences,
              decoration: const InputDecoration(
                labelText: 'Title',
                hintText: 'PTM moved to Saturday',
              ),
              onChanged: (_) => setState(() {}),
            ),
            SizedBox(height: SchoolSpacing.md),
            DropdownButtonFormField<String>(
              initialValue: _audience,
              decoration: const InputDecoration(labelText: 'Audience'),
              items: const [
                DropdownMenuItem(value: 'all', child: Text('Everyone')),
                DropdownMenuItem(
                  value: 'parents',
                  child: Text('Parents'),
                ),
                DropdownMenuItem(
                  value: 'students',
                  child: Text('Students'),
                ),
                DropdownMenuItem(value: 'staff', child: Text('Staff')),
              ],
              onChanged: (value) {
                if (value != null) setState(() => _audience = value);
              },
            ),
            SizedBox(height: SchoolSpacing.md),
            TextField(
              controller: _body,
              maxLines: 4,
              textCapitalization: TextCapitalization.sentences,
              decoration: InputDecoration(
                labelText: 'Notice',
                hintText: 'What should ${_audienceLabel.toLowerCase()} know?',
              ),
              onChanged: (_) => setState(() {}),
            ),
            SizedBox(height: SchoolSpacing.md),
            Text(
              'Notices cannot be posted from this account yet: posting needs the communication.conversation.manage permission, which the teacher role does not hold, and an announcement needs a recipient to send to. Your notice above is ready to send once the school enables it.',
              style: SchoolType.body.copyWith(
                color: colors.textTextSecondary,
              ),
            ),
            SizedBox(height: SchoolSpacing.md),
            FilledButton(
              onPressed: null,
              child: Text(
                _valid
                    ? 'Post notice'
                    : 'Post notice — add a title and notice first',
              ),
            ),
          ],
        ),
      ),
    );
  }
}

/// Opens the post-notice sheet from the teacher quick-action menu.
Future<void> showPostNoticeSheet(BuildContext context) {
  final colors = schoolColorsOf(context);
  return showModalBottomSheet<void>(
    context: context,
    isScrollControlled: true,
    backgroundColor: colors.surfaceSurface,
    shape: RoundedRectangleBorder(
      borderRadius: BorderRadius.vertical(
        top: Radius.circular(SchoolRadius.sheet),
      ),
    ),
    builder: (_) => const PostNoticeSheet(),
  );
}
