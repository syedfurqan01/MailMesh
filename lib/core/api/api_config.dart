/// Runtime configuration for the MailMesh backend API client.
///
/// Defaults keep the app fully functional offline with Phase 1 demo data.
/// Override [baseUrl] via --dart-define=MAILMESH_API_BASE=http://10.0.2.2:8080
/// (Android emulator) or http://localhost:8080 (web / desktop).
class ApiConfig {
  const ApiConfig({
    this.baseUrl = '',
    this.connectTimeout = const Duration(seconds: 8),
    this.receiveTimeout = const Duration(seconds: 12),
    this.devToken = '',
  });

  /// Empty base URL disables remote calls (demo-only mode).
  final String baseUrl;
  final Duration connectTimeout;
  final Duration receiveTimeout;

  /// Optional development bearer token (must match backend DEV_API_TOKEN).
  final String devToken;

  bool get isConfigured => baseUrl.trim().isNotEmpty;

  static ApiConfig fromEnvironment() {
    const base = String.fromEnvironment('MAILMESH_API_BASE', defaultValue: '');
    const token = String.fromEnvironment('MAILMESH_DEV_TOKEN', defaultValue: '');
    return ApiConfig(baseUrl: base, devToken: token);
  }
}
