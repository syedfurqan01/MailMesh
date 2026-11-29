import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import '../../core/router/app_router.dart';
import '../../core/theme/colors.dart';
import '../../data/demo/email_providers.dart';
import 'glass_container.dart';

class MainShell extends ConsumerWidget {
  const MainShell({super.key, required this.child});

  final Widget child;

  static const _destinations = [
    _NavItem(label: 'Inbox', icon: Icons.inbox_outlined, selectedIcon: Icons.inbox, path: AppRoutes.inbox),
    _NavItem(label: 'AI', icon: Icons.auto_awesome_outlined, selectedIcon: Icons.auto_awesome, path: AppRoutes.ai),
    _NavItem(label: 'Search', icon: Icons.search, selectedIcon: Icons.search, path: AppRoutes.search),
    _NavItem(label: 'Accounts', icon: Icons.account_circle_outlined, selectedIcon: Icons.account_circle, path: AppRoutes.accounts),
    _NavItem(label: 'Settings', icon: Icons.settings_outlined, selectedIcon: Icons.settings, path: AppRoutes.settings),
  ];

  int _indexForLocation(String location) {
    for (var i = 0; i < _destinations.length; i++) {
      if (location.startsWith(_destinations[i].path)) return i;
    }
    return 0;
  }

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final location = GoRouterState.of(context).uri.toString();
    final selected = _indexForLocation(location);
    final unread = ref.watch(unreadCountProvider);
    final width = MediaQuery.sizeOf(context).width;
    final isWide = width >= 900;

    void onSelect(int index) {
      final path = _destinations[index].path;
      if (location != path) context.go(path);
    }

    if (isWide) {
      return Scaffold(
        backgroundColor: AppColors.background,
        body: Row(
          children: [
            NavigationRail(
              selectedIndex: selected,
              onDestinationSelected: onSelect,
              extended: width >= 1100,
              backgroundColor: AppColors.surface.withValues(alpha: 0.5),
              leading: Padding(
                padding: const EdgeInsets.symmetric(vertical: 24),
                child: Column(
                  children: [
                    Container(
                      width: 40,
                      height: 40,
                      decoration: BoxDecoration(
                        borderRadius: BorderRadius.circular(12),
                        gradient: LinearGradient(
                          colors: [
                            AppColors.primary.withValues(alpha: 0.9),
                            AppColors.primarySoft,
                          ],
                        ),
                      ),
                      child: const Icon(Icons.mail_rounded, color: Colors.white, size: 22),
                    ),
                    if (width >= 1100) ...[
                      const SizedBox(height: 8),
                      const Text(
                        'MailMesh',
                        style: TextStyle(
                          color: AppColors.textPrimary,
                          fontWeight: FontWeight.w700,
                          fontSize: 14,
                          letterSpacing: -0.3,
                        ),
                      ),
                    ],
                  ],
                ),
              ),
              destinations: [
                for (var i = 0; i < _destinations.length; i++)
                  NavigationRailDestination(
                    icon: _BadgeIcon(
                      icon: _destinations[i].icon,
                      showBadge: i == 0 && unread > 0,
                      count: unread,
                    ),
                    selectedIcon: _BadgeIcon(
                      icon: _destinations[i].selectedIcon,
                      showBadge: i == 0 && unread > 0,
                      count: unread,
                      selected: true,
                    ),
                    label: Text(_destinations[i].label),
                  ),
              ],
            ),
            const VerticalDivider(width: 1, color: AppColors.divider),
            Expanded(child: child),
          ],
        ),
        floatingActionButton: FloatingActionButton(
          onPressed: () => context.push(AppRoutes.compose),
          backgroundColor: AppColors.primary,
          child: const Icon(Icons.edit_outlined, color: Colors.white),
        ),
      );
    }

    return Scaffold(
      backgroundColor: AppColors.background,
      body: child,
      floatingActionButton: FloatingActionButton(
        onPressed: () => context.push(AppRoutes.compose),
        backgroundColor: AppColors.primary,
        child: const Icon(Icons.edit_outlined, color: Colors.white),
      ),
      bottomNavigationBar: GlassContainer(
        borderRadius: 0,
        opacity: 0.1,
        borderOpacity: 0.12,
        blur: 24,
        padding: EdgeInsets.only(
          bottom: MediaQuery.paddingOf(context).bottom,
        ),
        child: NavigationBar(
          selectedIndex: selected,
          onDestinationSelected: onSelect,
          height: 64,
          destinations: [
            for (var i = 0; i < _destinations.length; i++)
              NavigationDestination(
                icon: _BadgeIcon(
                  icon: _destinations[i].icon,
                  showBadge: i == 0 && unread > 0,
                  count: unread,
                ),
                selectedIcon: _BadgeIcon(
                  icon: _destinations[i].selectedIcon,
                  showBadge: i == 0 && unread > 0,
                  count: unread,
                  selected: true,
                ),
                label: _destinations[i].label,
              ),
          ],
        ),
      ),
    );
  }
}

class _NavItem {
  const _NavItem({
    required this.label,
    required this.icon,
    required this.selectedIcon,
    required this.path,
  });

  final String label;
  final IconData icon;
  final IconData selectedIcon;
  final String path;
}

class _BadgeIcon extends StatelessWidget {
  const _BadgeIcon({
    required this.icon,
    this.showBadge = false,
    this.count = 0,
    this.selected = false,
  });

  final IconData icon;
  final bool showBadge;
  final int count;
  final bool selected;

  @override
  Widget build(BuildContext context) {
    final iconWidget = Icon(
      icon,
      color: selected ? AppColors.primary : AppColors.textTertiary,
    );
    if (!showBadge) return iconWidget;
    return Badge(
      label: Text(count > 9 ? '9+' : '$count'),
      backgroundColor: AppColors.primary,
      child: iconWidget,
    );
  }
}
