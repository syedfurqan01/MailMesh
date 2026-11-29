-- Phase 3: OAuth state, encrypted provider credentials

ALTER TABLE email_accounts
  ADD COLUMN IF NOT EXISTS encrypted_access_token  BYTEA,
  ADD COLUMN IF NOT EXISTS encrypted_refresh_token BYTEA,
  ADD COLUMN IF NOT EXISTS token_expires_at        TIMESTAMPTZ,
  ADD COLUMN IF NOT EXISTS scopes                  TEXT[] NOT NULL DEFAULT '{}',
  ADD COLUMN IF NOT EXISTS external_account_id     TEXT;

CREATE TABLE IF NOT EXISTS oauth_states (
    state           TEXT PRIMARY KEY,
    provider        TEXT NOT NULL CHECK (provider IN ('google', 'microsoft')),
    purpose         TEXT NOT NULL CHECK (purpose IN ('login', 'connect')),
    user_id         UUID REFERENCES users(id) ON DELETE CASCADE,
    code_verifier   TEXT NOT NULL,
    redirect_uri    TEXT NOT NULL,
    client_redirect TEXT NOT NULL DEFAULT '',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at      TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS oauth_states_expires_at_idx ON oauth_states (expires_at);

-- Link MailMesh user to OIDC subject for login providers
CREATE TABLE IF NOT EXISTS user_identities (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    provider        TEXT NOT NULL CHECK (provider IN ('google', 'microsoft')),
    subject         TEXT NOT NULL,
    email           TEXT NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT user_identities_provider_subject UNIQUE (provider, subject)
);

CREATE INDEX IF NOT EXISTS user_identities_user_id_idx ON user_identities (user_id);
