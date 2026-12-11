import 'dart:convert';

import 'package:http/http.dart' as http;

/// A scriptable fake HTTP client. Each test queues the responses its
/// requests should receive, in order, and then asserts on the
/// requests the code under test actually sent.
class FakeHttpClient extends http.BaseClient {
  FakeHttpClient(this._responses);

  final List<http.Response> _responses;
  final List<http.BaseRequest> requests = [];
  final List<String?> requestBodies = [];

  @override
  Future<http.StreamedResponse> send(http.BaseRequest request) async {
    requests.add(request);
    if (request is http.Request) {
      requestBodies.add(request.body);
    } else {
      requestBodies.add(null);
    }
    if (_responses.isEmpty) {
      throw StateError('FakeHttpClient ran out of scripted responses');
    }
    final response = _responses.removeAt(0);
    return http.StreamedResponse(
      Stream.value(utf8.encode(response.body)),
      response.statusCode,
      headers: response.headers,
      reasonPhrase: response.reasonPhrase,
    );
  }
}

http.Response jsonResponse(
  Object body,
  int status, {
  Map<String, String>? headers,
}) {
  return http.Response(
    jsonEncode(body),
    status,
    headers: {'content-type': 'application/json', ...?headers},
  );
}

Map<String, dynamic> errorBody(
  String code,
  String message, {
  String module = 'identity',
}) {
  return {
    'error': {'code': code, 'module': module, 'message': message},
  };
}
