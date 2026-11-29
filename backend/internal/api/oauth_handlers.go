package api

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/syedfurqan01/MailMesh/backend/internal/middleware"
	"github.com/syedfurqan01/MailMesh/backend/internal/oauth"
	"github.com/syedfurqan01/MailMesh/backend/internal/repository"
)

func (h *Handler) OAuthStart(w http.ResponseWriter, r *http.Request) {
	provider := oauth.Provider(r.PathValue("provider"))
	if provider != oauth.Google && provider != oauth.Microsoft {
		writeError(w, http.StatusBadRequest, "invalid_provider", "provider must be google or microsoft")
		return
	}
	if h.OAuth == nil || !oauth.Configured(h.OAuth, provider) {
		writeError(w, http.StatusServiceUnavailable, "oauth_not_configured", "provider OAuth is not configured on this server")
		return
	}
	purpose := r.URL.Query().Get("purpose")
	if purpose != "login" && purpose != "connect" {
		writeError(w, http.StatusBadRequest, "validation_error", "purpose must be login or connect")
		return
	}
	clientRedirect := r.URL.Query().Get("redirect")
	if clientRedirect == "" {
		clientRedirect = h.PublicAppURL
	}

	var userID *uuid.UUID
	if purpose == "connect" {
		id, ok := middleware.UserIDFromContext(r.Context())
		if !ok {
			writeError(w, http.StatusUnauthorized, "unauthorized", "connect requires authentication")
			return
		}
		userID = &id
	}

	state, err := oauth.NewState()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "failed to start oauth")
		return
	}
	verifier, challenge, err := oauth.NewPKCE()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "failed to start oauth")
		return
	}
	redirectURI := oauth.RedirectFor(h.OAuth, provider)
	scopes := oauth.GoogleLoginScopes()
	if provider == oauth.Microsoft {
		if purpose == "connect" {
			scopes = oauth.MicrosoftMailScopes()
		} else {
			scopes = oauth.MicrosoftLoginScopes()
		}
	} else if purpose == "connect" {
		scopes = oauth.GoogleMailScopes()
	}

	if err := h.Repo.SaveOAuthState(r.Context(), repository.OAuthState{
		State: state, Provider: string(provider), Purpose: purpose, UserID: userID,
		CodeVerifier: verifier, RedirectURI: redirectURI, ClientRedirect: clientRedirect,
		ExpiresAt: time.Now().UTC().Add(10 * time.Minute),
	}); err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "failed to persist oauth state")
		return
	}

	authURL, err := h.OAuth.AuthCodeURL(provider, state, challenge, redirectURI, scopes)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "failed to build auth url")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"authorization_url": authURL,
		"state":             state,
		"provider":          provider,
		"purpose":           purpose,
	})
}

func (h *Handler) OAuthCallback(w http.ResponseWriter, r *http.Request) {
	provider := oauth.Provider(r.PathValue("provider"))
	code := r.URL.Query().Get("code")
	state := r.URL.Query().Get("state")
	if code == "" || state == "" {
		writeError(w, http.StatusBadRequest, "validation_error", "code and state are required")
		return
	}
	st, err := h.Repo.ConsumeOAuthState(r.Context(), state)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_state", "oauth state is invalid or expired")
		return
	}
	if st.Provider != string(provider) {
		writeError(w, http.StatusBadRequest, "invalid_state", "provider mismatch")
		return
	}

	ts, err := h.OAuth.Exchange(r.Context(), provider, code, st.CodeVerifier, st.RedirectURI)
	if err != nil {
		writeError(w, http.StatusBadGateway, "token_exchange_failed", "provider token exchange failed")
		return
	}
	ui, err := h.OAuth.FetchUserInfo(r.Context(), provider, ts.AccessToken)
	if err != nil {
		writeError(w, http.StatusBadGateway, "userinfo_failed", "failed to fetch provider profile")
		return
	}

	if st.Purpose == "login" {
		userID, err := h.Repo.FindUserIDByIdentity(r.Context(), string(provider), ui.Subject)
		if err == repository.ErrNotFound {
			user, err := h.Repo.EnsureBootstrapUser(r.Context(), ui.Email, ui.Name)
			if err != nil {
				writeError(w, http.StatusInternalServerError, "internal", "failed to create user")
				return
			}
			userID = user.ID
			_ = h.Repo.UpsertIdentity(r.Context(), userID, string(provider), ui.Subject, ui.Email)
		} else if err != nil {
			writeError(w, http.StatusInternalServerError, "internal", "identity lookup failed")
			return
		} else {
			_ = h.Repo.UpsertIdentity(r.Context(), userID, string(provider), ui.Subject, ui.Email)
		}

		plain, err := oauth.RandomToken()
		if err != nil {
			writeError(w, http.StatusInternalServerError, "internal", "session failed")
			return
		}
		if _, err := h.Repo.CreateSession(r.Context(), userID, plain, "oauth", r.UserAgent(), 30*24*time.Hour); err != nil {
			writeError(w, http.StatusInternalServerError, "internal", "session failed")
			return
		}
		// Redirect back to app with token in fragment (not query) when possible
		redir := st.ClientRedirect
		if redir == "" {
			redir = h.PublicAppURL
		}
		u, err := url.Parse(redir)
		if err != nil {
			writeJSON(w, http.StatusOK, map[string]any{"access_token": plain, "token_type": "Bearer"})
			return
		}
		q := u.Query()
		q.Set("access_token", plain)
		q.Set("token_type", "Bearer")
		u.RawQuery = q.Encode()
		http.Redirect(w, r, u.String(), http.StatusFound)
		return
	}

	// purpose=connect
	if st.UserID == nil {
		writeError(w, http.StatusUnauthorized, "unauthorized", "connect requires user")
		return
	}
	if h.Cipher == nil {
		writeError(w, http.StatusServiceUnavailable, "encryption_not_configured", "TOKEN_ENCRYPTION_KEY is required to connect accounts")
		return
	}
	encAccess, err := h.Cipher.Encrypt(ts.AccessToken)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "encrypt failed")
		return
	}
	var encRefresh []byte
	if ts.RefreshToken != "" {
		encRefresh, err = h.Cipher.Encrypt(ts.RefreshToken)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "internal", "encrypt failed")
			return
		}
	}
	var exp *time.Time
	if ts.ExpiresIn > 0 {
		t := time.Now().UTC().Add(time.Duration(ts.ExpiresIn) * time.Second)
		exp = &t
	}
	prov := "gmail"
	if provider == oauth.Microsoft {
		prov = "outlook"
	}
	scopes := strings.Fields(ts.Scope)
	accID, err := h.Repo.UpsertConnectedAccount(r.Context(), repository.AccountCredentials{
		UserID: *st.UserID, Provider: prov, EmailAddress: ui.Email, DisplayName: ui.Name,
		Status: "connected", EncryptedAccessToken: encAccess, EncryptedRefreshToken: encRefresh,
		TokenExpiresAt: exp, Scopes: scopes, ExternalAccountID: &ui.Subject,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "failed to save account")
		return
	}
	redir := st.ClientRedirect
	if redir == "" {
		redir = h.PublicAppURL
	}
	u, err := url.Parse(redir)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"account_id": accID.String(), "status": "connected"})
		return
	}
	q := u.Query()
	q.Set("connected", "1")
	q.Set("account_id", accID.String())
	u.RawQuery = q.Encode()
	http.Redirect(w, r, u.String(), http.StatusFound)
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	header := r.Header.Get("Authorization")
	if strings.HasPrefix(strings.ToLower(header), "bearer ") {
		token := strings.TrimSpace(header[7:])
		_ = h.Repo.RevokeSessionByHash(r.Context(), repository.HashToken(token))
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "logged_out"})
}

func (h *Handler) DisconnectAccount(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "not authenticated")
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "validation_error", "invalid account id")
		return
	}
	if err := h.Repo.DisconnectAccount(r.Context(), id, userID); err != nil {
		if err == repository.ErrNotFound {
			writeError(w, http.StatusNotFound, "not_found", "account not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal", "disconnect failed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "revoked", "account_id": id.String()})
}

// EnsureAccessToken decrypts and refreshes provider tokens as needed.
func (h *Handler) EnsureAccessToken(r *http.Request, acc *repository.AccountCredentials) (string, error) {
	if h.Cipher == nil {
		return "", fmt.Errorf("cipher not configured")
	}
	access, err := h.Cipher.Decrypt(acc.EncryptedAccessToken)
	if err != nil {
		return "", err
	}
	needsRefresh := acc.TokenExpiresAt != nil && time.Now().After(acc.TokenExpiresAt.Add(-2*time.Minute))
	if !needsRefresh {
		return access, nil
	}
	refresh, err := h.Cipher.Decrypt(acc.EncryptedRefreshToken)
	if err != nil || refresh == "" {
		return "", fmt.Errorf("token expired")
	}
	prov := oauth.Google
	if acc.Provider == "outlook" {
		prov = oauth.Microsoft
	}
	ts, err := h.OAuth.Refresh(r.Context(), prov, refresh)
	if err != nil {
		return "", err
	}
	encA, _ := h.Cipher.Encrypt(ts.AccessToken)
	var encR []byte
	if ts.RefreshToken != "" {
		encR, _ = h.Cipher.Encrypt(ts.RefreshToken)
	}
	var exp *time.Time
	if ts.ExpiresIn > 0 {
		t := time.Now().UTC().Add(time.Duration(ts.ExpiresIn) * time.Second)
		exp = &t
	}
	_ = h.Repo.UpdateAccountTokens(r.Context(), acc.ID, encA, encR, exp)
	return ts.AccessToken, nil
}
