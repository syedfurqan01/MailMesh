import 'dart:async';
import 'dart:convert';

import 'package:http/http.dart' as http;

import 'api_config.dart';
import 'api_exception.dart';

/// HTTP client for the MailMesh Go API (Phase 2 + Phase 3).
class ApiClient {
  ApiClient({
    required this.config,
    http.Client? httpClient,
    String? sessionToken,
  })  : _http = httpClient ?? http.Client(),
        _sessionToken = sessionToken;

  final ApiConfig config;
  final http.Client _http;
  String? _sessionToken;

  void setSessionToken(String? token) => _sessionToken = token;
  String? get sessionToken => _sessionToken;

  void close() => _http.close();

  Future<Map<String, dynamic>> getHealth() => _get('/health', auth: false);
  Future<Map<String, dynamic>> getReady() => _get('/ready', auth: false);
  Future<Map<String, dynamic>> getVersion() => _get('/api/v1/version', auth: false);
  Future<Map<String, dynamic>> getMe() => _get('/api/v1/me', auth: true);
  Future<Map<String, dynamic>> getAccounts() => _get('/api/v1/accounts', auth: true);
  Future<Map<String, dynamic>> getPreferences() => _get('/api/v1/preferences', auth: true);
  Future<Map<String, dynamic>> putPreferences(Map<String, dynamic> body) =>
      _put('/api/v1/preferences', body, auth: true);

  Future<Map<String, dynamic>> startOAuth({
    required String provider,
    required String purpose,
    String? redirect,
  }) {
    final q = {
      'purpose': purpose,
      if (redirect != null && redirect.isNotEmpty) 'redirect': redirect,
    };
    final path = purpose == 'connect'
        ? '/api/v1/oauth/$provider/connect'
        : '/api/v1/oauth/$provider/start';
    return _get(path, auth: purpose == 'connect', query: q);
  }

  Future<Map<String, dynamic>> logout() => _post('/api/v1/auth/logout', auth: true);

  Future<Map<String, dynamic>> disconnectAccount(String id) =>
      _delete('/api/v1/accounts/$id', auth: true);

  Future<Map<String, dynamic>> getInbox({
    required String accountId,
    String? pageToken,
  }) {
    return _get('/api/v1/mail/inbox', auth: true, query: {
      'account_id': accountId,
      if (pageToken != null && pageToken.isNotEmpty) 'page_token': pageToken,
    });
  }

  Future<Map<String, dynamic>> getMessage({
    required String accountId,
    required String messageId,
  }) {
    return _get('/api/v1/mail/messages/$messageId', auth: true, query: {
      'account_id': accountId,
    });
  }

  Future<Map<String, dynamic>> _get(
    String path, {
    required bool auth,
    Map<String, String>? query,
  }) =>
      _send('GET', path, auth: auth, query: query);

  Future<Map<String, dynamic>> _put(
    String path,
    Map<String, dynamic> body, {
    required bool auth,
  }) =>
      _send('PUT', path, auth: auth, body: body);

  Future<Map<String, dynamic>> _post(String path, {required bool auth}) =>
      _send('POST', path, auth: auth);

  Future<Map<String, dynamic>> _delete(String path, {required bool auth}) =>
      _send('DELETE', path, auth: auth);

  Future<Map<String, dynamic>> _send(
    String method,
    String path, {
    required bool auth,
    Map<String, dynamic>? body,
    Map<String, String>? query,
  }) async {
    if (!config.isConfigured) {
      throw ApiException(
        message: 'API base URL is not configured (demo mode)',
        code: 'not_configured',
      );
    }

    final base = config.baseUrl.replaceAll(RegExp(r'/+$'), '');
    var uri = Uri.parse('$base$path');
    if (query != null && query.isNotEmpty) {
      uri = uri.replace(queryParameters: query);
    }

    final headers = <String, String>{
      'Accept': 'application/json',
      'Content-Type': 'application/json',
    };
    final token = _sessionToken?.isNotEmpty == true ? _sessionToken : config.devToken;
    if (auth && token != null && token.isNotEmpty) {
      headers['Authorization'] = 'Bearer $token';
    }

    try {
      final request = http.Request(method, uri)..headers.addAll(headers);
      if (body != null) {
        request.body = jsonEncode(body);
      }
      final streamed = await _http.send(request).timeout(config.connectTimeout);
      final response =
          await http.Response.fromStream(streamed).timeout(config.receiveTimeout);

      final decoded = response.body.isEmpty
          ? <String, dynamic>{}
          : jsonDecode(response.body) as Map<String, dynamic>;

      if (response.statusCode >= 400) {
        final err = decoded['error'] as Map<String, dynamic>?;
        throw ApiException(
          message: err?['message']?.toString() ?? 'Request failed',
          statusCode: response.statusCode,
          code: err?['code']?.toString(),
        );
      }
      return decoded;
    } on TimeoutException catch (e) {
      throw ApiException(message: 'Request timed out', code: 'timeout', cause: e);
    } on ApiException {
      rethrow;
    } catch (e) {
      throw ApiException(message: 'Network error', code: 'network', cause: e);
    }
  }
}
