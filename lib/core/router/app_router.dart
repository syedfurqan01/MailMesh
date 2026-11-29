import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import '../../features/welcome/welcome_screen.dart';
import '../../features/auth/login_screen.dart';
import '../../features/inbox/inbox_screen.dart';
import '../../features/email_detail/email_detail_screen.dart';
import '../../features/compose/compose_screen.dart';
import '../../features/ai_assistant/ai_assistant_screen.dart';
import '../../features/search/search_screen.dart';
import '../../features/accounts/accounts_screen.dart';
import '../../features/settings/settings_screen.dart';
import '../../shared/widgets/main_shell.dart';

abstract final class AppRoutes {
  static const welcome = '/welcome';
  static const login = '/login';
  static const inbox = '/inbox';
  static const email = '/email/:id';
  static const compose = '/compose';
  static const ai = '/ai';
  static const search = '/search';
  static const accounts = '/accounts';
  static const settings = '/settings';
}

final _rootKey = GlobalKey<NavigatorState>();
final _shellKey = GlobalKey<NavigatorState>();

GoRouter createRouter({bool seenWelcome = false}) {
  return GoRouter(
    navigatorKey: _rootKey,
    initialLocation: seenWelcome ? AppRoutes.inbox : AppRoutes.welcome,
    routes: [
      GoRoute(
        path: AppRoutes.welcome,
        builder: (context, state) => const WelcomeScreen(),
      ),
      GoRoute(
        path: AppRoutes.login,
        builder: (context, state) => const LoginScreen(),
      ),
      ShellRoute(
        navigatorKey: _shellKey,
        builder: (context, state, child) => MainShell(child: child),
        routes: [
          GoRoute(
            path: AppRoutes.inbox,
            pageBuilder: (context, state) => const NoTransitionPage(
              child: InboxScreen(),
            ),
          ),
          GoRoute(
            path: AppRoutes.ai,
            pageBuilder: (context, state) => const NoTransitionPage(
              child: AiAssistantScreen(),
            ),
          ),
          GoRoute(
            path: AppRoutes.search,
            pageBuilder: (context, state) => const NoTransitionPage(
              child: SearchScreen(),
            ),
          ),
          GoRoute(
            path: AppRoutes.accounts,
            pageBuilder: (context, state) => const NoTransitionPage(
              child: AccountsScreen(),
            ),
          ),
          GoRoute(
            path: AppRoutes.settings,
            pageBuilder: (context, state) => const NoTransitionPage(
              child: SettingsScreen(),
            ),
          ),
        ],
      ),
      GoRoute(
        path: AppRoutes.email,
        parentNavigatorKey: _rootKey,
        builder: (context, state) {
          final id = state.pathParameters['id']!;
          return EmailDetailScreen(emailId: id);
        },
      ),
      GoRoute(
        path: AppRoutes.compose,
        parentNavigatorKey: _rootKey,
        builder: (context, state) => const ComposeScreen(),
      ),
    ],
  );
}
