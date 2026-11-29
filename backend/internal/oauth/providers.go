package oauth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Provider string

const (
	Google    Provider = "google"
	Microsoft Provider = "microsoft"
)

type Config struct {
	GoogleClientID        string
	GoogleClientSecret    string
	GoogleRedirectURL     string
	MicrosoftClientID     string
	MicrosoftClientSecret string
	MicrosoftRedirectURL  string
	MicrosoftTenant       string // default "common"
	HTTPClient            *http.Client
}

func (c *Config) client() *http.Client {
	if c.HTTPClient != nil {
		return c.HTTPClient
	}
	return &http.Client{Timeout: 20 * time.Second}
}

func (c *Config) Tenant() string {
	if c.MicrosoftTenant == "" {
		return "common"
	}
	return c.MicrosoftTenant
}

type TokenSet struct {
	AccessToken  string
	RefreshToken string
	ExpiresIn    int
	Scope        string
	IDToken      string
	TokenType    string
}

type UserInfo struct {
	Subject string
	Email   string
	Name    string
}

func (c *Config) AuthCodeURL(provider Provider, state, codeChallenge, redirectURI string, scopes []string) (string, error) {
	switch provider {
	case Google:
		q := url.Values{}
		q.Set("client_id", c.GoogleClientID)
		q.Set("redirect_uri", redirectURI)
		q.Set("response_type", "code")
		q.Set("scope", strings.Join(scopes, " "))
		q.Set("state", state)
		q.Set("code_challenge", codeChallenge)
		q.Set("code_challenge_method", "S256")
		q.Set("access_type", "offline")
		q.Set("prompt", "consent")
		return "https://accounts.google.com/o/oauth2/v2/auth?" + q.Encode(), nil
	case Microsoft:
		q := url.Values{}
		q.Set("client_id", c.MicrosoftClientID)
		q.Set("redirect_uri", redirectURI)
		q.Set("response_type", "code")
		q.Set("scope", strings.Join(scopes, " "))
		q.Set("state", state)
		q.Set("code_challenge", codeChallenge)
		q.Set("code_challenge_method", "S256")
		q.Set("response_mode", "query")
		return fmt.Sprintf("https://login.microsoftonline.com/%s/oauth2/v2.0/authorize?", c.Tenant()) + q.Encode(), nil
	default:
		return "", fmt.Errorf("unsupported provider %s", provider)
	}
}

func (c *Config) Exchange(ctx context.Context, provider Provider, code, verifier, redirectURI string) (*TokenSet, error) {
	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("code", code)
	form.Set("redirect_uri", redirectURI)
	form.Set("code_verifier", verifier)

	var endpoint string
	switch provider {
	case Google:
		endpoint = "https://oauth2.googleapis.com/token"
		form.Set("client_id", c.GoogleClientID)
		form.Set("client_secret", c.GoogleClientSecret)
	case Microsoft:
		endpoint = fmt.Sprintf("https://login.microsoftonline.com/%s/oauth2/v2.0/token", c.Tenant())
		form.Set("client_id", c.MicrosoftClientID)
		form.Set("client_secret", c.MicrosoftClientSecret)
		form.Set("scope", strings.Join(MicrosoftLoginScopes(), " "))
	default:
		return nil, fmt.Errorf("unsupported provider")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := c.client().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("token exchange failed: status=%d", resp.StatusCode)
	}
	var raw map[string]any
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, err
	}
	ts := &TokenSet{}
	if v, ok := raw["access_token"].(string); ok {
		ts.AccessToken = v
	}
	if v, ok := raw["refresh_token"].(string); ok {
		ts.RefreshToken = v
	}
	if v, ok := raw["id_token"].(string); ok {
		ts.IDToken = v
	}
	if v, ok := raw["scope"].(string); ok {
		ts.Scope = v
	}
	switch v := raw["expires_in"].(type) {
	case float64:
		ts.ExpiresIn = int(v)
	}
	if ts.AccessToken == "" {
		return nil, fmt.Errorf("token exchange missing access_token")
	}
	return ts, nil
}

func (c *Config) Refresh(ctx context.Context, provider Provider, refreshToken string) (*TokenSet, error) {
	form := url.Values{}
	form.Set("grant_type", "refresh_token")
	form.Set("refresh_token", refreshToken)

	var endpoint string
	switch provider {
	case Google:
		endpoint = "https://oauth2.googleapis.com/token"
		form.Set("client_id", c.GoogleClientID)
		form.Set("client_secret", c.GoogleClientSecret)
	case Microsoft:
		endpoint = fmt.Sprintf("https://login.microsoftonline.com/%s/oauth2/v2.0/token", c.Tenant())
		form.Set("client_id", c.MicrosoftClientID)
		form.Set("client_secret", c.MicrosoftClientSecret)
		form.Set("scope", strings.Join(MicrosoftMailScopes(), " "))
	default:
		return nil, fmt.Errorf("unsupported provider")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := c.client().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("refresh failed: status=%d", resp.StatusCode)
	}
	var raw map[string]any
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, err
	}
	ts := &TokenSet{RefreshToken: refreshToken}
	if v, ok := raw["access_token"].(string); ok {
		ts.AccessToken = v
	}
	if v, ok := raw["refresh_token"].(string); ok && v != "" {
		ts.RefreshToken = v
	}
	switch v := raw["expires_in"].(type) {
	case float64:
		ts.ExpiresIn = int(v)
	}
	if ts.AccessToken == "" {
		return nil, fmt.Errorf("refresh missing access_token")
	}
	return ts, nil
}

func (c *Config) FetchUserInfo(ctx context.Context, provider Provider, accessToken string) (*UserInfo, error) {
	var endpoint string
	switch provider {
	case Google:
		endpoint = "https://openidconnect.googleapis.com/v1/userinfo"
	case Microsoft:
		endpoint = "https://graph.microsoft.com/v1.0/me"
	default:
		return nil, fmt.Errorf("unsupported provider")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	resp, err := c.client().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("userinfo failed: status=%d", resp.StatusCode)
	}
	var raw map[string]any
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, err
	}
	ui := &UserInfo{}
	switch provider {
	case Google:
		ui.Subject, _ = raw["sub"].(string)
		ui.Email, _ = raw["email"].(string)
		ui.Name, _ = raw["name"].(string)
	case Microsoft:
		ui.Subject, _ = raw["id"].(string)
		if v, ok := raw["mail"].(string); ok && v != "" {
			ui.Email = v
		} else if v, ok := raw["userPrincipalName"].(string); ok {
			ui.Email = v
		}
		ui.Name, _ = raw["displayName"].(string)
	}
	if ui.Subject == "" || ui.Email == "" {
		return nil, fmt.Errorf("userinfo incomplete")
	}
	return ui, nil
}

func GoogleLoginScopes() []string {
	return []string{"openid", "email", "profile"}
}

func GoogleMailScopes() []string {
	return []string{
		"openid", "email", "profile",
		"https://www.googleapis.com/auth/gmail.readonly",
	}
}

func MicrosoftLoginScopes() []string {
	return []string{"openid", "email", "profile", "offline_access", "User.Read"}
}

func MicrosoftMailScopes() []string {
	return []string{"openid", "email", "profile", "offline_access", "User.Read", "Mail.Read"}
}

func RedirectFor(c *Config, provider Provider) string {
	switch provider {
	case Google:
		return c.GoogleRedirectURL
	case Microsoft:
		return c.MicrosoftRedirectURL
	default:
		return ""
	}
}

func Configured(c *Config, provider Provider) bool {
	switch provider {
	case Google:
		return c.GoogleClientID != "" && c.GoogleClientSecret != "" && c.GoogleRedirectURL != ""
	case Microsoft:
		return c.MicrosoftClientID != "" && c.MicrosoftClientSecret != "" && c.MicrosoftRedirectURL != ""
	default:
		return false
	}
}
