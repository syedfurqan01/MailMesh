# MailMesh

Premium, privacy-focused, AI-powered unified email client for **Android** and **Web**.

Built with Flutter · Riverpod · GoRouter · Material 3 Liquid Glass design.

> **Phase 1 — Foundation** is complete. This release ships a polished demo UI with realistic sample data. No real email accounts, OAuth, sync, or cloud AI are implemented yet.

## Features (Phase 1)

- Liquid Glass design system (dark graphite, translucent surfaces, silver accents)
- Responsive navigation (bottom bar on mobile, navigation rail on desktop/web)
- Screens: Welcome, Inbox, Email detail, Compose, AI Assistant, Search, Accounts, Settings
- Demo inbox with star, archive, delete, mark-read, and local drafts
- Explicit demo labels — nothing pretends to be connected or “smart” beyond UI

## Architecture

```
lib/
  main.dart / app.dart
  core/
    theme/          # colors, typography, AppTheme
    router/         # GoRouter + shell routes
  data/
    models/         # Email, EmailAccount
    demo/           # DemoData + Riverpod notifiers
  features/         # one folder per screen
  shared/widgets/   # GlassContainer, MainShell, AppScaffold
```

State is held in Riverpod providers backed by in-memory demo lists. The shape of `Email` / `EmailAccount` is ready for future Gmail, Outlook, Yahoo, and IMAP adapters without UI rewrites.

## Getting started

### Requirements

- Flutter 3.24+ (stable)
- Chrome (for web)
- Android SDK (for APK)

### Run

```bash
flutter pub get
flutter run -d chrome          # web
flutter run                    # connected device / emulator
```

### Build

```bash
flutter build web --release
flutter build apk --debug
```

## CI

GitHub Actions (`.github/workflows/build.yml`) builds:

- Flutter Web release
- Android debug APK

on push/PR to `main` / `master`.

## Documentation

- [docs/PHASE1.md](docs/PHASE1.md) — completed work and known limitations

## License

MIT — see [LICENSE](LICENSE).
