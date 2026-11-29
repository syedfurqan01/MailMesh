import 'package:flutter/material.dart';

/// MailMesh Liquid Glass color palette.
/// Dark graphite base with translucent glass surfaces and silver accents.
abstract final class AppColors {
  // Backgrounds
  static const Color background = Color(0xFF0B0C0F);
  static const Color backgroundElevated = Color(0xFF12141A);
  static const Color surface = Color(0xFF16181F);
  static const Color surfaceElevated = Color(0xFF1C1F28);

  // Glass overlays (use with opacity)
  static const Color glassLight = Color(0x33FFFFFF);
  static const Color glassMedium = Color(0x22FFFFFF);
  static const Color glassDark = Color(0x14FFFFFF);
  static const Color glassBorder = Color(0x28FFFFFF);
  static const Color glassHighlight = Color(0x40FFFFFF);

  // Accent / Silver
  static const Color accent = Color(0xFFC0C7D2);
  static const Color accentBright = Color(0xFFE8ECF2);
  static const Color accentMuted = Color(0xFF8B93A1);

  // Semantic
  static const Color primary = Color(0xFF6B8CFF);
  static const Color primarySoft = Color(0xFF4A6AE0);
  static const Color success = Color(0xFF4ADE80);
  static const Color warning = Color(0xFFFBBF24);
  static const Color error = Color(0xFFF87171);
  static const Color info = Color(0xFF60A5FA);

  // Text
  static const Color textPrimary = Color(0xFFF2F4F8);
  static const Color textSecondary = Color(0xFFA0A8B8);
  static const Color textTertiary = Color(0xFF6B7280);
  static const Color textDisabled = Color(0xFF4B5563);

  // Dividers & borders
  static const Color divider = Color(0x1AFFFFFF);
  static const Color border = Color(0x22FFFFFF);

  // Demo provider colors
  static const Color gmail = Color(0xFFEA4335);
  static const Color outlook = Color(0xFF0078D4);
  static const Color yahoo = Color(0xFF6001D2);
  static const Color imap = Color(0xFF64748B);
}
