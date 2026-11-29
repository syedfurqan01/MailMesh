import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/intl.dart';
import '../../core/router/app_router.dart';
import '../../core/theme/colors.dart';
import '../../data/demo/email_providers.dart';
import '../../data/models/email.dart';
import '../../shared/widgets/app_scaffold.dart';
import '../../shared/widgets/glass_container.dart';

class InboxScreen extends ConsumerWidget {
  const InboxScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final emails = ref.watch(inboxEmailsProvider);
    final unread = ref.watch(unreadCountProvider);

    return AppScaffold(
      body: SafeArea(
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Padding(
              padding: const EdgeInsets.fromLTRB(20, 16, 20, 8),
              child: Row(
                children: [
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(
                          'Inbox',
                          style: Theme.of(context).textTheme.headlineSmall,
                        ),
                        const SizedBox(height: 4),
                        Text(
                          unread == 0
                              ? '${emails.length} messages · Demo data'
                              : '$unread unread · Demo data',
                          style: Theme.of(context).textTheme.bodySmall,
                        ),
                      ],
                    ),
                  ),
                  GlassButton(
                    onPressed: () => context.go(AppRoutes.search),
                    padding: const EdgeInsets.all(12),
                    child: const Icon(Icons.search, size: 22),
                  ),
                ],
              ),
            ),
            Padding(
              padding: const EdgeInsets.symmetric(horizontal: 20, vertical: 8),
              child: GlassContainer(
                borderRadius: 12,
                padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 10),
                opacity: 0.06,
                child: Row(
                  children: [
                    Icon(Icons.info_outline, size: 16, color: AppColors.accentMuted),
                    const SizedBox(width: 10),
                    Expanded(
                      child: Text(
                        'Showing sample emails. Account sync arrives in a later phase.',
                        style: Theme.of(context).textTheme.labelSmall?.copyWith(
                              color: AppColors.textSecondary,
                            ),
                      ),
                    ),
                  ],
                ),
              ),
            ),
            Expanded(
              child: emails.isEmpty
                  ? Center(
                      child: Text(
                        'No messages',
                        style: Theme.of(context).textTheme.bodyLarge?.copyWith(
                              color: AppColors.textTertiary,
                            ),
                      ),
                    )
                  : ListView.separated(
                      padding: const EdgeInsets.fromLTRB(16, 8, 16, 100),
                      itemCount: emails.length,
                      separatorBuilder: (_, __) => const SizedBox(height: 8),
                      itemBuilder: (context, index) {
                        final email = emails[index];
                        return _EmailTile(
                          email: email,
                          onTap: () {
                            ref.read(emailListProvider.notifier).markRead(email.id);
                            context.push('/email/${email.id}');
                          },
                          onStar: () {
                            ref.read(emailListProvider.notifier).toggleStar(email.id);
                          },
                        );
                      },
                    ),
            ),
          ],
        ),
      ),
    );
  }
}

class _EmailTile extends StatelessWidget {
  const _EmailTile({
    required this.email,
    required this.onTap,
    required this.onStar,
  });

  final Email email;
  final VoidCallback onTap;
  final VoidCallback onStar;

  @override
  Widget build(BuildContext context) {
    final time = _formatTime(email.receivedAt);
    final unread = !email.isRead;

    return GlassCard(
      onTap: onTap,
      padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 14),
      borderRadius: 14,
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          CircleAvatar(
            radius: 22,
            backgroundColor: AppColors.primary.withValues(alpha: 0.2),
            child: Text(
              email.from.displayName.isNotEmpty
                  ? email.from.displayName[0].toUpperCase()
                  : '?',
              style: const TextStyle(
                color: AppColors.primary,
                fontWeight: FontWeight.w700,
                fontSize: 16,
              ),
            ),
          ),
          const SizedBox(width: 14),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Row(
                  children: [
                    Expanded(
                      child: Text(
                        email.from.displayName,
                        style: TextStyle(
                          color: AppColors.textPrimary,
                          fontWeight: unread ? FontWeight.w700 : FontWeight.w500,
                          fontSize: 15,
                        ),
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                      ),
                    ),
                    Text(
                      time,
                      style: TextStyle(
                        color: unread ? AppColors.primary : AppColors.textTertiary,
                        fontSize: 12,
                        fontWeight: unread ? FontWeight.w600 : FontWeight.w400,
                      ),
                    ),
                  ],
                ),
                const SizedBox(height: 3),
                Text(
                  email.subject,
                  style: TextStyle(
                    color: AppColors.textPrimary,
                    fontWeight: unread ? FontWeight.w600 : FontWeight.w500,
                    fontSize: 14,
                  ),
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                ),
                const SizedBox(height: 2),
                Text(
                  email.snippet,
                  style: const TextStyle(
                    color: AppColors.textTertiary,
                    fontSize: 13,
                    height: 1.35,
                  ),
                  maxLines: 2,
                  overflow: TextOverflow.ellipsis,
                ),
                if (email.labels.isNotEmpty || email.hasAttachments) ...[
                  const SizedBox(height: 8),
                  Wrap(
                    spacing: 6,
                    runSpacing: 4,
                    children: [
                      if (email.hasAttachments)
                        const Icon(Icons.attach_file, size: 14, color: AppColors.textTertiary),
                      ...email.labels.take(3).map(
                            (l) => Container(
                              padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 2),
                              decoration: BoxDecoration(
                                color: AppColors.glassMedium,
                                borderRadius: BorderRadius.circular(6),
                                border: Border.all(color: AppColors.border),
                              ),
                              child: Text(
                                l,
                                style: const TextStyle(
                                  color: AppColors.textSecondary,
                                  fontSize: 11,
                                  fontWeight: FontWeight.w500,
                                ),
                              ),
                            ),
                          ),
                    ],
                  ),
                ],
              ],
            ),
          ),
          const SizedBox(width: 4),
          IconButton(
            onPressed: onStar,
            icon: Icon(
              email.isStarred ? Icons.star_rounded : Icons.star_outline_rounded,
              color: email.isStarred ? AppColors.warning : AppColors.textTertiary,
              size: 22,
            ),
            visualDensity: VisualDensity.compact,
          ),
        ],
      ),
    );
  }

  String _formatTime(DateTime dt) {
    final now = DateTime.now();
    final diff = now.difference(dt);
    if (diff.inMinutes < 60) return '${diff.inMinutes}m';
    if (diff.inHours < 24 && dt.day == now.day) {
      return DateFormat.jm().format(dt);
    }
    if (diff.inDays < 7) return DateFormat.E().format(dt);
    return DateFormat.MMMd().format(dt);
  }
}
