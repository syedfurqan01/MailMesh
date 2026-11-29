# Phase 1 — Foundation

## Completed

1. Flutter project structure (Android + Web) with Riverpod and GoRouter.
2. Liquid Glass design system: graphite backgrounds, glass surfaces, custom typography (Inter), Material 3 theme.
3. Reusable components: `GlassContainer`, `GlassCard`, `GlassButton`, `AppScaffold`, responsive `MainShell`.
4. Screens:
   - Welcome (onboarding entry)
   - Inbox (list, unread badge, star, open detail)
   - Email detail (read, star, archive, delete — demo)
   - Compose (local draft save; send is explicitly unavailable)
   - AI Assistant (static demo dialogs; clear “no inference” messaging)
   - Search (client-side filter over demo data)
   - Accounts (provider placeholders; no OAuth)
   - Settings (theme/privacy/about)
5. Demo dataset of realistic emails and account placeholders.
6. GitHub Actions: web release + Android debug APK.
7. README and this document.

## Explicit non-goals (Phase 1)

- No backend, no OAuth, no email sync.
- No cloud AI / model calls.
- No secrets or API keys.
- No claim that accounts are connected or that AI is functional beyond UI demos.

## Known limitations

- Android local build requires Android SDK + JDK 17; CI provides both.
- Web uses CanvasKit/HTML renderer defaults from Flutter.
- Demo emails live only in memory; refresh resets state.
- Compose “Send” saves a local draft and shows a snackbar; nothing is transmitted.
- AI actions open fixed demo text only.
- Single dark theme; no light mode yet.
- No automated UI/integration tests beyond the default widget test (updated for MailMesh).

## Next (requires approval)

Phase 2 candidates: provider adapter interfaces, secure credential storage design, real (or mock) sync contracts, deeper AI UX with local-only stubs.
