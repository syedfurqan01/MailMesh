package api

import (
	"log/slog"
	"net/http"

	"github.com/syedfurqan01/MailMesh/backend/internal/config"
	"github.com/syedfurqan01/MailMesh/backend/internal/middleware"
	"github.com/syedfurqan01/MailMesh/backend/internal/repository"
)

func NewRouter(cfg *config.Config, repo *repository.Repository, h *Handler, log *slog.Logger) http.Handler {
	mux := http.NewServeMux()

	// Public
	mux.HandleFunc("GET /health", h.Health)
	mux.HandleFunc("GET /ready", h.CheckReady)
	mux.HandleFunc("GET /api/v1/version", h.GetVersion)
	mux.HandleFunc("GET /api/v1/oauth/{provider}/start", h.OAuthStart)
	mux.HandleFunc("GET /api/v1/oauth/{provider}/callback", h.OAuthCallback)

	auth := middleware.Auth(repo, cfg.DevAPIToken, log)
	// Authenticated
	mux.Handle("GET /api/v1/me", auth(http.HandlerFunc(h.Me)))
	mux.Handle("GET /api/v1/accounts", auth(http.HandlerFunc(h.Accounts)))
	mux.Handle("DELETE /api/v1/accounts/{id}", auth(http.HandlerFunc(h.DisconnectAccount)))
	mux.Handle("GET /api/v1/preferences", auth(http.HandlerFunc(h.GetPreferences)))
	mux.Handle("PUT /api/v1/preferences", auth(http.HandlerFunc(h.PutPreferences)))
	mux.Handle("POST /api/v1/auth/logout", auth(http.HandlerFunc(h.Logout)))
	mux.Handle("GET /api/v1/mail/inbox", auth(http.HandlerFunc(h.Inbox)))
	mux.Handle("GET /api/v1/mail/messages/{id}", auth(http.HandlerFunc(h.Message)))
	// OAuth start for connect purpose needs auth — optional layer: client can pass bearer; middleware applied selectively
	mux.Handle("GET /api/v1/oauth/{provider}/connect", auth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		q.Set("purpose", "connect")
		r.URL.RawQuery = q.Encode()
		h.OAuthStart(w, r)
	})))

	var handler http.Handler = mux
	handler = middleware.LimitBody(cfg.MaxBodyBytes)(handler)
	handler = middleware.SecurityHeaders(handler)
	handler = middleware.CORS(cfg.CORSOrigins)(handler)
	handler = middleware.AccessLog(log)(handler)
	handler = middleware.RequestID(handler)
	return handler
}
