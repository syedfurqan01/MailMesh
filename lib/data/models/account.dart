import 'package:flutter/foundation.dart';
import 'package:flutter/material.dart';
import '../../core/theme/colors.dart';

enum AccountProvider { gmail, outlook, yahoo, imap, demo }

@immutable
class EmailAccount {
  const EmailAccount({
    required this.id,
    required this.email,
    required this.displayName,
    required this.provider,
    this.isConnected = false,
    this.isDemo = true,
  });

  final String id;
  final String email;
  final String displayName;
  final AccountProvider provider;
  final bool isConnected;
  final bool isDemo;

  Color get brandColor {
    switch (provider) {
      case AccountProvider.gmail:
        return AppColors.gmail;
      case AccountProvider.outlook:
        return AppColors.outlook;
      case AccountProvider.yahoo:
        return AppColors.yahoo;
      case AccountProvider.imap:
        return AppColors.imap;
      case AccountProvider.demo:
        return AppColors.primary;
    }
  }

  String get providerLabel {
    switch (provider) {
      case AccountProvider.gmail:
        return 'Gmail';
      case AccountProvider.outlook:
        return 'Outlook';
      case AccountProvider.yahoo:
        return 'Yahoo';
      case AccountProvider.imap:
        return 'IMAP';
      case AccountProvider.demo:
        return 'Demo';
    }
  }

  IconData get providerIcon {
    switch (provider) {
      case AccountProvider.gmail:
        return Icons.mail_outline;
      case AccountProvider.outlook:
        return Icons.business_center_outlined;
      case AccountProvider.yahoo:
        return Icons.alternate_email;
      case AccountProvider.imap:
        return Icons.dns_outlined;
      case AccountProvider.demo:
        return Icons.science_outlined;
    }
  }
}
