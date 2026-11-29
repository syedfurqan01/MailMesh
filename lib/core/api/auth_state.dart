import 'package:flutter_riverpod/flutter_riverpod.dart';

import 'api_client.dart';
import 'api_config.dart';

enum AppMode { demo, connected }

class AuthState {
  const AuthState({
    this.mode = AppMode.demo,
    this.sessionToken,
    this.userEmail,
    this.userName,
    this.selectedAccountId,
  });

  final AppMode mode;
  final String? sessionToken;
  final String? userEmail;
  final String? userName;
  final String? selectedAccountId;

  bool get isAuthenticated =>
      mode == AppMode.connected && sessionToken != null && sessionToken!.isNotEmpty;

  AuthState copyWith({
    AppMode? mode,
    String? sessionToken,
    String? userEmail,
    String? userName,
    String? selectedAccountId,
    bool clearSession = false,
  }) {
    return AuthState(
      mode: mode ?? this.mode,
      sessionToken: clearSession ? null : (sessionToken ?? this.sessionToken),
      userEmail: clearSession ? null : (userEmail ?? this.userEmail),
      userName: clearSession ? null : (userName ?? this.userName),
      selectedAccountId: selectedAccountId ?? this.selectedAccountId,
    );
  }
}

class AuthController extends StateNotifier<AuthState> {
  AuthController(this._client) : super(const AuthState());

  final ApiClient _client;

  void enterDemoMode() {
    _client.setSessionToken(null);
    state = const AuthState(mode: AppMode.demo);
  }

  void setSession({
    required String token,
    String? email,
    String? name,
  }) {
    _client.setSessionToken(token);
    state = AuthState(
      mode: AppMode.connected,
      sessionToken: token,
      userEmail: email,
      userName: name,
    );
  }

  void selectAccount(String? accountId) {
    state = state.copyWith(selectedAccountId: accountId);
  }

  Future<void> logout() async {
    try {
      if (state.sessionToken != null) {
        await _client.logout();
      }
    } catch (_) {
      // best-effort
    }
    enterDemoMode();
  }
}

final apiConfigProvider = Provider<ApiConfig>((ref) => ApiConfig.fromEnvironment());

final apiClientProvider = Provider<ApiClient>((ref) {
  final cfg = ref.watch(apiConfigProvider);
  return ApiClient(config: cfg);
});

final authControllerProvider =
    StateNotifierProvider<AuthController, AuthState>((ref) {
  return AuthController(ref.watch(apiClientProvider));
});
