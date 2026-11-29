DROP TABLE IF EXISTS user_identities;
DROP TABLE IF EXISTS oauth_states;
ALTER TABLE email_accounts
  DROP COLUMN IF EXISTS encrypted_access_token,
  DROP COLUMN IF EXISTS encrypted_refresh_token,
  DROP COLUMN IF EXISTS token_expires_at,
  DROP COLUMN IF EXISTS scopes,
  DROP COLUMN IF EXISTS external_account_id;
