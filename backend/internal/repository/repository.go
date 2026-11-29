package repository

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/syedfurqan01/MailMesh/backend/internal/models"
)

var ErrNotFound = errors.New("not found")

type Repository struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func (r *Repository) GetUserByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT id, email, display_name, status, created_at, updated_at
		FROM users WHERE id=$1`, id)
	var u models.User
	if err := row.Scan(&u.ID, &u.Email, &u.DisplayName, &u.Status, &u.CreatedAt, &u.UpdatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &u, nil
}

func (r *Repository) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT id, email, display_name, status, created_at, updated_at
		FROM users WHERE email=$1`, email)
	var u models.User
	if err := row.Scan(&u.ID, &u.Email, &u.DisplayName, &u.Status, &u.CreatedAt, &u.UpdatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &u, nil
}

func (r *Repository) EnsureBootstrapUser(ctx context.Context, email, displayName string) (*models.User, error) {
	u, err := r.GetUserByEmail(ctx, email)
	if err == nil {
		return u, nil
	}
	if !errors.Is(err, ErrNotFound) {
		return nil, err
	}
	id := uuid.New()
	now := time.Now().UTC()
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `
		INSERT INTO users (id, email, display_name, status, created_at, updated_at)
		VALUES ($1,$2,$3,'active',$4,$4)`, id, email, displayName, now); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO user_preferences (user_id, created_at, updated_at)
		VALUES ($1,$2,$2)`, id, now); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return r.GetUserByID(ctx, id)
}

func (r *Repository) GetPreferences(ctx context.Context, userID uuid.UUID) (*models.Preferences, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT user_id, theme, language, notifications_enabled, timezone, created_at, updated_at
		FROM user_preferences WHERE user_id=$1`, userID)
	var p models.Preferences
	if err := row.Scan(&p.UserID, &p.Theme, &p.Language, &p.NotificationsEnabled, &p.Timezone, &p.CreatedAt, &p.UpdatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &p, nil
}

func (r *Repository) UpdatePreferences(ctx context.Context, userID uuid.UUID, in models.UpdatePreferencesInput) (*models.Preferences, error) {
	current, err := r.GetPreferences(ctx, userID)
	if err != nil {
		return nil, err
	}
	if in.Theme != nil {
		current.Theme = *in.Theme
	}
	if in.Language != nil {
		current.Language = *in.Language
	}
	if in.NotificationsEnabled != nil {
		current.NotificationsEnabled = *in.NotificationsEnabled
	}
	if in.Timezone != nil {
		current.Timezone = *in.Timezone
	}
	now := time.Now().UTC()
	_, err = r.pool.Exec(ctx, `
		UPDATE user_preferences
		SET theme=$2, language=$3, notifications_enabled=$4, timezone=$5, updated_at=$6
		WHERE user_id=$1`,
		userID, current.Theme, current.Language, current.NotificationsEnabled, current.Timezone, now)
	if err != nil {
		return nil, err
	}
	return r.GetPreferences(ctx, userID)
}

func (r *Repository) ListAccounts(ctx context.Context, userID uuid.UUID) ([]models.EmailAccount, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, user_id, provider, email_address, display_name, status, last_error, created_at, updated_at
		FROM email_accounts WHERE user_id=$1 ORDER BY created_at ASC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.EmailAccount
	for rows.Next() {
		var a models.EmailAccount
		if err := rows.Scan(&a.ID, &a.UserID, &a.Provider, &a.EmailAddress, &a.DisplayName, &a.Status, &a.LastError, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (r *Repository) FindSessionByToken(ctx context.Context, token string) (*models.Session, error) {
	hash := HashToken(token)
	row := r.pool.QueryRow(ctx, `
		SELECT id, user_id, token_hash, device_label, user_agent, expires_at, revoked_at, created_at
		FROM sessions
		WHERE token_hash=$1 AND revoked_at IS NULL AND expires_at > now()`, hash)
	var s models.Session
	if err := row.Scan(&s.ID, &s.UserID, &s.TokenHash, &s.DeviceLabel, &s.UserAgent, &s.ExpiresAt, &s.RevokedAt, &s.CreatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &s, nil
}

// CreateSession stores a hashed token. The plaintext token is returned only to the caller once.
func (r *Repository) CreateSession(ctx context.Context, userID uuid.UUID, plaintextToken, device, ua string, ttl time.Duration) (*models.Session, error) {
	id := uuid.New()
	now := time.Now().UTC()
	exp := now.Add(ttl)
	hash := HashToken(plaintextToken)
	_, err := r.pool.Exec(ctx, `
		INSERT INTO sessions (id, user_id, token_hash, device_label, user_agent, expires_at, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7)`, id, userID, hash, device, ua, exp, now)
	if err != nil {
		return nil, fmt.Errorf("create session: %w", err)
	}
	return &models.Session{
		ID: id, UserID: userID, TokenHash: hash, DeviceLabel: device, UserAgent: ua,
		ExpiresAt: exp, CreatedAt: now,
	}, nil
}

// --- Phase 3 OAuth / accounts ---

type OAuthState struct {
	State          string
	Provider       string
	Purpose        string
	UserID         *uuid.UUID
	CodeVerifier   string
	RedirectURI    string
	ClientRedirect string
	ExpiresAt      time.Time
}

func (r *Repository) SaveOAuthState(ctx context.Context, s OAuthState) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO oauth_states (state, provider, purpose, user_id, code_verifier, redirect_uri, client_redirect, expires_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
		s.State, s.Provider, s.Purpose, s.UserID, s.CodeVerifier, s.RedirectURI, s.ClientRedirect, s.ExpiresAt)
	return err
}

func (r *Repository) ConsumeOAuthState(ctx context.Context, state string) (*OAuthState, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	row := tx.QueryRow(ctx, `
		SELECT state, provider, purpose, user_id, code_verifier, redirect_uri, client_redirect, expires_at
		FROM oauth_states WHERE state=$1 FOR UPDATE`, state)
	var s OAuthState
	if err := row.Scan(&s.State, &s.Provider, &s.Purpose, &s.UserID, &s.CodeVerifier, &s.RedirectURI, &s.ClientRedirect, &s.ExpiresAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM oauth_states WHERE state=$1`, state); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	if time.Now().After(s.ExpiresAt) {
		return nil, fmt.Errorf("oauth state expired")
	}
	return &s, nil
}

func (r *Repository) UpsertIdentity(ctx context.Context, userID uuid.UUID, provider, subject, email string) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO user_identities (id, user_id, provider, subject, email)
		VALUES ($1,$2,$3,$4,$5)
		ON CONFLICT (provider, subject) DO UPDATE SET email=EXCLUDED.email`,
		uuid.New(), userID, provider, subject, email)
	return err
}

func (r *Repository) FindUserIDByIdentity(ctx context.Context, provider, subject string) (uuid.UUID, error) {
	var id uuid.UUID
	err := r.pool.QueryRow(ctx, `SELECT user_id FROM user_identities WHERE provider=$1 AND subject=$2`, provider, subject).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, ErrNotFound
	}
	return id, err
}

type AccountCredentials struct {
	ID                    uuid.UUID
	UserID                uuid.UUID
	Provider              string
	EmailAddress          string
	DisplayName           string
	Status                string
	EncryptedAccessToken  []byte
	EncryptedRefreshToken []byte
	TokenExpiresAt        *time.Time
	Scopes                []string
	ExternalAccountID     *string
}

func (r *Repository) UpsertConnectedAccount(ctx context.Context, a AccountCredentials) (uuid.UUID, error) {
	var id uuid.UUID
	err := r.pool.QueryRow(ctx, `
		INSERT INTO email_accounts (
			id, user_id, provider, email_address, display_name, status,
			encrypted_access_token, encrypted_refresh_token, token_expires_at, scopes, external_account_id, updated_at
		) VALUES (
			$1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11, now()
		)
		ON CONFLICT (user_id, provider, email_address) DO UPDATE SET
			display_name=EXCLUDED.display_name,
			status=EXCLUDED.status,
			encrypted_access_token=EXCLUDED.encrypted_access_token,
			encrypted_refresh_token=EXCLUDED.encrypted_refresh_token,
			token_expires_at=EXCLUDED.token_expires_at,
			scopes=EXCLUDED.scopes,
			external_account_id=EXCLUDED.external_account_id,
			updated_at=now(),
			last_error=NULL
		RETURNING id`,
		uuid.New(), a.UserID, a.Provider, a.EmailAddress, a.DisplayName, a.Status,
		a.EncryptedAccessToken, a.EncryptedRefreshToken, a.TokenExpiresAt, a.Scopes, a.ExternalAccountID,
	).Scan(&id)
	return id, err
}

func (r *Repository) GetAccountForUser(ctx context.Context, accountID, userID uuid.UUID) (*AccountCredentials, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT id, user_id, provider, email_address, display_name, status,
			encrypted_access_token, encrypted_refresh_token, token_expires_at, scopes, external_account_id
		FROM email_accounts WHERE id=$1 AND user_id=$2`, accountID, userID)
	var a AccountCredentials
	if err := row.Scan(&a.ID, &a.UserID, &a.Provider, &a.EmailAddress, &a.DisplayName, &a.Status,
		&a.EncryptedAccessToken, &a.EncryptedRefreshToken, &a.TokenExpiresAt, &a.Scopes, &a.ExternalAccountID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &a, nil
}

func (r *Repository) UpdateAccountTokens(ctx context.Context, accountID uuid.UUID, access, refresh []byte, exp *time.Time) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE email_accounts
		SET encrypted_access_token=$2, encrypted_refresh_token=COALESCE($3, encrypted_refresh_token),
		    token_expires_at=$4, updated_at=now()
		WHERE id=$1`, accountID, access, refresh, exp)
	return err
}

func (r *Repository) DisconnectAccount(ctx context.Context, accountID, userID uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, `
		UPDATE email_accounts
		SET status='revoked', encrypted_access_token=NULL, encrypted_refresh_token=NULL, updated_at=now()
		WHERE id=$1 AND user_id=$2`, accountID, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repository) RevokeSessionByHash(ctx context.Context, tokenHash string) error {
	_, err := r.pool.Exec(ctx, `UPDATE sessions SET revoked_at=now() WHERE token_hash=$1 AND revoked_at IS NULL`, tokenHash)
	return err
}
