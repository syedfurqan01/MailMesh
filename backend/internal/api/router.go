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

	// Authenticated
	auth := middleware.Auth(repo, cfg.DevAPIToken, log)
	mux.Handle("GET /api/v1/me", auth(http.HandlerFunc(h.Me)))
	mux.Handle("GET /api/v1/accounts", auth(http.HandlerFunc(h.Accounts)))
	mux.Handle("GET /api/v1/preferences", auth(http.HandlerFunc(h.GetPreferences)))
	mux.Handle("PUT /api/v1/preferences", auth(http.HandlerFunc(h.PutPreferences)))

	var handler http.Handler = mux
	handler = middleware.LimitBody(cfg.MaxBodyBytes)(handler)
	handler = middleware.SecurityHeaders(handler)
	handler = middleware.CORS(cfg.CORSOrigins)(handler)
	handler = middleware.AccessLog(log)(handler)
	handler = middleware.RequestID(handler)
	return handler
}
