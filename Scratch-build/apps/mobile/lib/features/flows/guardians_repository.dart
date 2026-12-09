import '../../core/models/models.dart';
import '../../core/network/api_client.dart';

/// Guardians visible to the caller (`GET /api/v1/guardians`). The
/// server scopes the list to the guardians the caller may see, so
/// a parent sees their own record and staff with the permission see
/// the tenant's guardians. The link-child flow shows the caller's
/// own record as step one.
class GuardiansRepository {
  GuardiansRepository({required ApiClient apiClient}) : _api = apiClient;

  final ApiClient _api;

  Future<List<GuardianRecord>> fetchGuardians() async {
    final response = await _api.get(
      '/api/v1/guardians',
      query: {'page': '1', 'page_size': '50'},
    );
    final body = response.body;
    if (body is! Map<String, dynamic>) return const [];
    final data = body['data'];
    if (data is! List) return const [];
    return data
        .whereType<Map<String, dynamic>>()
        .map(GuardianRecord.fromJson)
        .toList(growable: false);
  }
}
