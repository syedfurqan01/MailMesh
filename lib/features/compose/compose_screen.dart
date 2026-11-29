import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import '../../core/theme/colors.dart';
import '../../data/demo/email_providers.dart';
import '../../shared/widgets/app_scaffold.dart';
import '../../shared/widgets/glass_container.dart';

class ComposeScreen extends ConsumerStatefulWidget {
  const ComposeScreen({super.key});

  @override
  ConsumerState<ComposeScreen> createState() => _ComposeScreenState();
}

class _ComposeScreenState extends ConsumerState<ComposeScreen> {
  final _toController = TextEditingController();
  final _subjectController = TextEditingController();
  final _bodyController = TextEditingController();

  @override
  void dispose() {
    _toController.dispose();
    _subjectController.dispose();
    _bodyController.dispose();
    super.dispose();
  }

  void _saveDraft() {
    ref.read(emailListProvider.notifier).addDraft(
          to: _toController.text.trim().isEmpty
              ? 'unknown@example.com'
              : _toController.text.trim(),
          subject: _subjectController.text.trim(),
          body: _bodyController.text.trim(),
        );
    ScaffoldMessenger.of(context).showSnackBar(
      const SnackBar(content: Text('Draft saved locally (demo)')),
    );
    context.pop();
  }

  void _sendDemo() {
    ScaffoldMessenger.of(context).showSnackBar(
      const SnackBar(
        content: Text('Sending is not available in Phase 1. Draft saved instead.'),
      ),
    );
    _saveDraft();
  }

  @override
  Widget build(BuildContext context) {
    return AppScaffold(
      body: SafeArea(
        child: Column(
          children: [
            Padding(
              padding: const EdgeInsets.fromLTRB(8, 8, 12, 8),
              child: Row(
                children: [
                  IconButton(
                    onPressed: () => context.pop(),
                    icon: const Icon(Icons.close_rounded),
                  ),
                  const Expanded(
                    child: Text(
                      'Compose',
                      style: TextStyle(
                        color: AppColors.textPrimary,
                        fontWeight: FontWeight.w600,
                        fontSize: 18,
                      ),
                    ),
                  ),
                  TextButton(
                    onPressed: _saveDraft,
                    child: const Text('Draft'),
                  ),
                  const SizedBox(width: 4),
                  ElevatedButton(
                    onPressed: _sendDemo,
                    style: ElevatedButton.styleFrom(
                      padding: const EdgeInsets.symmetric(horizontal: 18, vertical: 10),
                    ),
                    child: const Text('Send'),
                  ),
                ],
              ),
            ),
            Expanded(
              child: SingleChildScrollView(
                padding: const EdgeInsets.fromLTRB(20, 8, 20, 40),
                child: Column(
                  children: [
                    GlassContainer(
                      borderRadius: 14,
                      padding: const EdgeInsets.symmetric(horizontal: 4),
                      opacity: 0.06,
                      child: TextField(
                        controller: _toController,
                        decoration: const InputDecoration(
                          labelText: 'To',
                          border: InputBorder.none,
                          enabledBorder: InputBorder.none,
                          focusedBorder: InputBorder.none,
                          filled: false,
                        ),
                        keyboardType: TextInputType.emailAddress,
                        style: const TextStyle(color: AppColors.textPrimary),
                      ),
                    ),
                    const SizedBox(height: 12),
                    GlassContainer(
                      borderRadius: 14,
                      padding: const EdgeInsets.symmetric(horizontal: 4),
                      opacity: 0.06,
                      child: TextField(
                        controller: _subjectController,
                        decoration: const InputDecoration(
                          labelText: 'Subject',
                          border: InputBorder.none,
                          enabledBorder: InputBorder.none,
                          focusedBorder: InputBorder.none,
                          filled: false,
                        ),
                        style: const TextStyle(color: AppColors.textPrimary),
                      ),
                    ),
                    const SizedBox(height: 12),
                    GlassContainer(
                      borderRadius: 14,
                      padding: const EdgeInsets.fromLTRB(4, 8, 4, 8),
                      opacity: 0.06,
                      child: TextField(
                        controller: _bodyController,
                        decoration: const InputDecoration(
                          hintText: 'Write your message…',
                          border: InputBorder.none,
                          enabledBorder: InputBorder.none,
                          focusedBorder: InputBorder.none,
                          filled: false,
                        ),
                        maxLines: 14,
                        minLines: 10,
                        style: const TextStyle(color: AppColors.textPrimary, height: 1.5),
                      ),
                    ),
                    const SizedBox(height: 16),
                    GlassContainer(
                      borderRadius: 12,
                      padding: const EdgeInsets.all(14),
                      opacity: 0.05,
                      child: Row(
                        children: [
                          Icon(Icons.info_outline, size: 16, color: AppColors.accentMuted),
                          const SizedBox(width: 10),
                          Expanded(
                            child: Text(
                              'Phase 1 demo: messages stay on-device only. No network send.',
                              style: Theme.of(context).textTheme.labelSmall?.copyWith(
                                    color: AppColors.textSecondary,
                                  ),
                            ),
                          ),
                        ],
                      ),
                    ),
                  ],
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}
