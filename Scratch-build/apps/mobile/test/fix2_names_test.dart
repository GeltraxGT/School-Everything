import 'package:flutter_test/flutter_test.dart';
import 'package:school_platform/core/network/api_client.dart';
import 'package:school_platform/features/academics/academic_repository.dart';

import 'app_router_test.dart' show LenientFakeClient, studentJson;
import 'chat_repository_test.dart' show pageOf;
import 'test_client.dart';

AcademicRepository _repo(LenientFakeClient http) => AcademicRepository(
  apiClient: ApiClient(
    baseUrl: Uri.parse('http://localhost:8080'),
    httpClient: http,
  ),
);

void main() {
  test(
    'names come from the list, then one by one; unknown ids are left out',
    () async {
      final http = LenientFakeClient({
        '/api/v1/students': (_) => jsonResponse(pageOf([studentJson()]), 200),
        '/api/v1/students/child-2': (_) => jsonResponse(
          studentJson(id: 'child-2', firstName: 'Diya', lastName: 'Rao'),
          200,
        ),
      });
      final names = await _repo(
        http,
      ).fetchStudentNames(['child-1', 'child-2', 'gone', 'child-2']);
      expect(names['child-1'], 'Riya Singh');
      expect(names['child-2'], 'Diya Rao');
      expect(names.containsKey('gone'), isFalse);
      expect(
        http.requests.where((u) => u.path.endsWith('/child-2')),
        hasLength(1),
      );
    },
  );

  test('a refused list gives no names and no error', () async {
    final http = LenientFakeClient({
      '/api/v1/students': (_) =>
          jsonResponse(errorBody('platform.forbidden', 'No access.'), 403),
    });
    expect(await _repo(http).fetchStudentNames(['child-1']), isEmpty);
    expect(http.requests, hasLength(1));
  });
}
