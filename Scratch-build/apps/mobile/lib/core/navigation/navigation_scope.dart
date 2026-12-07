import 'package:flutter/foundation.dart';

import '../models/models.dart';
import 'app_role.dart';

/// The navigation scope: which child and which role the shell is
/// currently scoped to. This is navigation state, not session
/// state: it never decides what the user may do, it only decides
/// which `?child=` the child-scoped routes carry and which role
/// shell the router builds.
///
/// The router reads this as a refresh listenable. Changing the
/// child re-runs the redirect, which rewrites the current location
/// with the new child and preserves the other query parameters, so
/// a child or role switch re-scopes every tab without a restart.
class NavigationScope extends ChangeNotifier {
  String? _selectedChildId;
  String? get selectedChildId => _selectedChildId;

  AppRole? _selectedRole;
  AppRole? get selectedRole => _selectedRole;

  /// The role shell in effect: the explicit pick, or the role the
  /// session resolves to when nothing was picked.
  AppRole effectiveRole(MeResponse? me) => _selectedRole ?? roleFor(me);

  void selectChild(String? childId) {
    if (_selectedChildId == childId) return;
    _selectedChildId = childId;
    notifyListeners();
  }

  void selectRole(AppRole? role) {
    if (_selectedRole == role) return;
    _selectedRole = role;
    notifyListeners();
  }

  /// Adopts the child a deep link or typed URL already carries,
  /// without notifying. The navigation that brought the URL in
  /// already rebuilds the shell, so a notification here would only
  /// re-run the redirect and risk clobbering the link's child with
  /// the stale scoped one. Called from the router redirect only.
  void adoptChild(String childId) {
    _selectedChildId = childId;
  }
}
