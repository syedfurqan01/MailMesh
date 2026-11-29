import 'package:flutter/material.dart';
import 'core/router/app_router.dart';
import 'core/theme/app_theme.dart';

class MailMeshApp extends StatelessWidget {
  const MailMeshApp({super.key});

  @override
  Widget build(BuildContext context) {
    final router = createRouter(seenWelcome: false);

    return MaterialApp.router(
      title: 'MailMesh',
      debugShowCheckedModeBanner: false,
      theme: AppTheme.dark,
      routerConfig: router,
    );
  }
}
