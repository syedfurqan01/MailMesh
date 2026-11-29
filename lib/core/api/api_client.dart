import 'dart:async';
import 'dart:convert';

import 'package:http/http.dart' as http;

import 'api_config.dart';
import 'api_exception.dart';

/// Thin HTTP client for the MailMesh Go API.
///
/// Phase 2: health/version/preferences/accounts/me only.
/// Demo inbox data remains local — this client does not replace Phase 1 demo mode.
class ApiClient {
  ApiClient({
    required this.config,
    http.Client? httpClient,
  }) : _http = httpClient ?? http.Client();

  final ApiConfig config;
  final http.Client _http;

  void close() => _http.close();

  Future<Map<String, dynamic>> getHealth() => _get('/health', auth: false);

  Future<Map<String, dynamic>> getReady() => _get('/ready', auth: false);

  Future<Map<String, dynamic>> getVersion() => _get('/api/v1/version', auth: false);

  Future<Map<String, dynamic>> getMe() => _get('/api/v1/me', auth: true);

  Future<Map<String, dynamic>> getAccounts() => _get('/api/v1/accounts', auth: true);

  Future<Map<String, dynamic>> getPreferences() => _get('/api/v1/preferences', auth: true);

  Future<Map<String, dynamic>> putPreferences(Map<String, dynamic> body) =>
      _put('/api/v1/preferences', body, auth: true);

  Future<Map<String, dynamic>> _get(String path, {required bool auth}) async {
    return _send('GET', path, auth: auth);
  }

  Future<Map<String, dynamic>> _put(
    String path,
    Map<String, dynamic> body, {
    required bool auth,
  }) async {
    return _send('PUT', path, auth: auth, body: body);
  }

  Future<Map<String, dynamic>> _send(
    String method,
    String path, {
    required bool auth,
    Map<String, dynamic>? body,
  }) async {
    if (!config.isConfigured) {
      throw ApiException(
        message: 'API base URL is not configured (demo mode)',
        code: 'not_configured',
      );
    }

    final uri = Uri.parse('${config.baseUrl.replaceAll(RegExp(r'/+$'), '')}$path');
    final headers = <String, String>{
      'Accept': 'application/json',
      'Content-Type': 'application/json',
    };
    if (auth && config.devToken.isNotEmpty) {
      headers['Authorization'] = 'Bearer ${config.devToken}';
    }

    try {
      final request = http.Request(method, uri)..headers.addAll(headers);
      if (body != null) {
        request.body = jsonEncode(body);
      }

      final streamed = await _http.send(request).timeout(config.connectTimeout);
      final response = await http.Response.fromStream(streamed)
          .timeout(config.receiveTimeout);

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
