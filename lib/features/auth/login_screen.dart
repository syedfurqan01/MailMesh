import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:url_launcher/url_launcher.dart';

import '../../core/api/api_exception.dart';
import '../../core/api/auth_state.dart';
import '../../core/router/app_router.dart';
import '../../core/theme/colors.dart';
import '../../shared/widgets/app_scaffold.dart';
import '../../shared/widgets/glass_container.dart';

class LoginScreen extends ConsumerStatefulWidget {
  const LoginScreen({super.key});

  @override
  ConsumerState<LoginScreen> createState() => _LoginScreenState();
}

class _LoginScreenState extends ConsumerState<LoginScreen> {
  String? _error;
  bool _loading = false;

  Future<void> _startOAuth(String provider) async {
    final client = ref.read(apiClientProvider);
    if (!client.config.isConfigured) {
      setState(() {
        _error =
            'Backend URL is not configured. Use Demo Mode, or run with --dart-define=MAILMESH_API_BASE=...';
      });
      return;
    }
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final res = await client.startOAuth(provider: provider, purpose: 'login');
      final url = res['authorization_url'] as String?;
      if (url == null || url.isEmpty) {
        throw ApiException(message: 'No authorization URL returned', code: 'oauth');
      }
      final uri = Uri.parse(url);
      final ok = await launchUrl(uri, mode: LaunchMode.externalApplication);
      if (!ok && mounted) {
        setState(() => _error = 'Could not open browser for sign-in');
      }
    } on ApiException catch (e) {
      setState(() => _error = e.message);
    } catch (e) {
      setState(() => _error = 'Sign-in failed');
    } finally {
      if (mounted) setState(() => _loading = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final cfg = ref.watch(apiConfigProvider);

    return AppScaffold(
      body: SafeArea(
        child: Center(
          child: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 440),
            child: SingleChildScrollView(
              padding: const EdgeInsets.symmetric(horizontal: 24, vertical: 32),
              child: Column(
                children: [
                  Container(
                    width: 72,
                    height: 72,
                    decoration: BoxDecoration(
                      borderRadius: BorderRadius.circular(20),
                      gradient: LinearGradient(
                        colors: [
                          AppColors.primary.withValues(alpha: 0.95),
                          const Color(0xFF3B82F6),
                        ],
                      ),
                    ),
                    child: const Icon(Icons.mail_rounded, color: Colors.white, size: 36),
                  ),
                  const SizedBox(height: 20),
                  Text('Sign in to MailMesh', style: Theme.of(context).textTheme.headlineSmall),
                  const SizedBox(height: 8),
                  Text(
                    'Use Google or Microsoft for your MailMesh identity.\nMailbox access is granted separately when you connect accounts.',
                    textAlign: TextAlign.center,
                    style: Theme.of(context).textTheme.bodyMedium,
                  ),
                  const SizedBox(height: 28),
                  if (!cfg.isConfigured)
                    GlassContainer(
                      borderRadius: 14,
                      padding: const EdgeInsets.all(14),
                      opacity: 0.08,
                      child: const Text(
                        'API not configured — OAuth requires MAILMESH_API_BASE and server-side client credentials. Demo Mode remains available.',
                        style: TextStyle(color: AppColors.textSecondary, fontSize: 13),
                      ),
                    ),
                  if (_error != null) ...[
                    const SizedBox(height: 12),
                    Text(_error!, style: const TextStyle(color: AppColors.error, fontSize: 13)),
                  ],
                  const SizedBox(height: 20),
                  SizedBox(
                    width: double.infinity,
                    child: ElevatedButton.icon(
                      onPressed: _loading ? null : () => _startOAuth('google'),
                      icon: const Icon(Icons.g_mobiledata, size: 22),
                      label: const Text('Continue with Google'),
                    ),
                  ),
                  const SizedBox(height: 12),
                  SizedBox(
                    width: double.infinity,
                    child: OutlinedButton.icon(
                      onPressed: _loading ? null : () => _startOAuth('microsoft'),
                      icon: const Icon(Icons.business, size: 18),
                      label: const Text('Continue with Microsoft'),
                      style: OutlinedButton.styleFrom(
                        foregroundColor: AppColors.textPrimary,
                        side: const BorderSide(color: AppColors.border),
                        padding: const EdgeInsets.symmetric(vertical: 14),
                      ),
                    ),
                  ),
                  const SizedBox(height: 20),
                  TextButton(
                    onPressed: () {
                      ref.read(authControllerProvider.notifier).enterDemoMode();
                      context.go(AppRoutes.inbox);
                    },
                    child: const Text('Continue in Demo Mode'),
                  ),
                  if (_loading) ...[
                    const SizedBox(height: 16),
                    const CircularProgressIndicator(strokeWidth: 2),
                  ],
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }
}
