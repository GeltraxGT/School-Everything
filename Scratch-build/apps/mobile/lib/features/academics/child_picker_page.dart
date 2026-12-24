import 'package:flutter/cupertino.dart' show CupertinoIcons;
import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../../core/errors/api_error.dart';
import '../../core/models/models.dart';
import '../../core/navigation/navigation_scope.dart';
import '../../core/network/api_client.dart';
import '../academics/academic_repository.dart';
import '../home/screen_states.dart';

/// Standalone child picker for `/child`. Children come from
/// `GET /api/v1/students` (linked children only, server-scoped),
/// never from a typed id. Picking a child re-scopes the shell
/// through [NavigationScope] and returns Home scoped to that
/// child. This replaces the old home-page stand-in.
class ChildPickerPage extends StatefulWidget {
  const ChildPickerPage({
    super.key,
    required this.apiClient,
    required this.scope,
  });

  final ApiClient apiClient;
  final NavigationScope scope;

  @override
  State<ChildPickerPage> createState() => _ChildPickerPageState();
}

class _ChildPickerPageState extends State<ChildPickerPage> {
  late final AcademicRepository _repo;
  List<StudentRecord> _students = const [];
  ApiError? _error;
  bool _loading = true;

  @override
  void initState() {
    super.initState();
    _repo = AcademicRepository(apiClient: widget.apiClient);
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final students = await _repo.fetchMyStudents();
      if (!mounted) return;
      setState(() {
        _students = students;
        _loading = false;
      });
    } catch (e) {
      if (!mounted) return;
      setState(() {
        _error = toApiError(e);
        _loading = false;
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Choose a child')),
      body: _loading
          ? ScreenStates.loading()
          : _error != null
              ? ScreenStates.error(_error!, onRetry: _load)
              : _students.isEmpty
                  ? ScreenStates.empty(
                      title: 'No children linked',
                      body:
                          'No student record is visible to this account yet. Ask your institution to link a student to this account.',
                      actionLabel: 'Get set up',
                      onAction: () => context.push('/onboarding'),
                    )
                  : ListView.separated(
                      padding: const EdgeInsets.all(16),
                      itemCount: _students.length,
                      separatorBuilder: (_, _) => const SizedBox(height: 8),
                      itemBuilder: (context, index) {
                        final student = _students[index];
                        final selected =
                            widget.scope.selectedChildId == student.id;
                        return Card(
                          child: ListTile(
                            title: Text(student.displayName),
                            subtitle: Text(
                              [
                                if (student.admissionNumber != null)
                                  'Admission ${student.admissionNumber}',
                                student.enrollmentStatus,
                              ].join(' · '),
                            ),
                            trailing: selected
                                ? const Icon(CupertinoIcons.checkmark_circle)
                                : const Icon(CupertinoIcons.chevron_right),
                            onTap: () {
                              widget.scope.selectChild(student.id);
                              context.go('/home?child=${student.id}');
                            },
                          ),
                        );
                      },
                    ),
    );
  }
}
