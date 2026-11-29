# Phase 3 — Real Authentication, Provider Integration & Branding

## What shipped

- Google and Microsoft OIDC login (authorization code + PKCE + state)
- Gmail (`gmail.readonly`) and Microsoft Graph (`Mail.Read`) mailbox connect
- Encrypted provider tokens at rest (AES-256-GCM)
- Session creation / logout / revocation
- Inbox + message detail API backed by live providers
- Flutter login screen, Demo vs Connected mode
- Official MailMesh app icon on Android + Web

## Architecture notes

**Login identity** (who you are in MailMesh) is separate from **connected mailboxes** (Gmail/Outlook accounts).

OAuth flow:
1. `GET /api/v1/oauth/{google|microsoft}/start?purpose=login|connect`
2. User completes provider consent
3. `GET /api/v1/oauth/{provider}/callback` exchanges code, validates state/PKCE
4. Login → session token redirected to `PUBLIC_APP_URL`
5. Connect → encrypted tokens stored on `email_accounts`

## New API endpoints

| Method | Path | Auth |
|--------|------|------|
| GET | `/api/v1/oauth/{provider}/start` | public (login) |
| GET | `/api/v1/oauth/{provider}/connect` | bearer (connect mailbox) |
| GET | `/api/v1/oauth/{provider}/callback` | public (provider redirect) |
| POST | `/api/v1/auth/logout` | bearer |
| DELETE | `/api/v1/accounts/{id}` | bearer |
| GET | `/api/v1/mail/inbox?account_id=` | bearer |
| GET | `/api/v1/mail/messages/{id}?account_id=` | bearer |

## Database migration

`002_phase3_oauth` adds:
- `oauth_states`
- `user_identities`
- encrypted token columns on `email_accounts`

Applied automatically on API startup.

## Required external configuration

### Google Cloud Console
1. Create OAuth Web client
2. Authorized redirect URI = `GOOGLE_REDIRECT_URL`
3. Enable Gmail API
4. Scopes: openid, email, profile, `https://www.googleapis.com/auth/gmail.readonly`

### Microsoft Entra ID
1. App registration (Web)
2. Redirect URI = `MICROSOFT_REDIRECT_URL`
3. API permissions: `User.Read`, `Mail.Read`, offline_access
4. Create client secret

### Encryption
```bash
openssl rand -base64 32   # → TOKEN_ENCRYPTION_KEY
```

## Flutter

```bash
flutter run \
  --dart-define=MAILMESH_API_BASE=http://localhost:8080 \
  --dart-define=MAILMESH_DEV_TOKEN=   # optional; prefer real OAuth session
```

Without `MAILMESH_API_BASE`, the app stays in **Demo Mode** (Phase 1 sample data).

## Security

- Client secrets only in server env
- Tokens encrypted before DB write
- Tokens never returned in JSON account listings
- State + PKCE on every OAuth start
- Production rejects `DEV_API_TOKEN` and requires `TOKEN_ENCRYPTION_KEY`
- Provider errors returned generically (no token leakage in logs)

## Icon

Source: official asset committed under `assets/branding/mailmesh_icon.png`  
Generated: Android mipmap densities + adaptive icon, Web favicon + PWA icons

## Limitations / requires credentials

- Live Google/Microsoft sign-in **requires** configured client IDs/secrets
- Without them, OAuth start returns `oauth_not_configured`
- Demo Mode remains fully usable offline
- Session persistence on device is in-memory for the session unless the app is extended with secure storage wiring for production builds
- No send/reply/delete, no AI features (out of scope)

## Tests

Backend unit tests: config, PKCE/state, encryption round-trip, health handlers  
Provider HTTP calls are not live-tested in CI without credentials
