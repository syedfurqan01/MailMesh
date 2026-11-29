package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/syedfurqan01/MailMesh/backend/internal/api"
	"github.com/syedfurqan01/MailMesh/backend/internal/config"
	"github.com/syedfurqan01/MailMesh/backend/internal/crypto"
	"github.com/syedfurqan01/MailMesh/backend/internal/database"
	"github.com/syedfurqan01/MailMesh/backend/internal/logger"
	"github.com/syedfurqan01/MailMesh/backend/internal/oauth"
	"github.com/syedfurqan01/MailMesh/backend/internal/providers"
	"github.com/syedfurqan01/MailMesh/backend/internal/repository"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		_, _ = os.Stderr.WriteString("config error: " + err.Error() + "\n")
		os.Exit(1)
	}

	log := logger.New(cfg.LogLevel)
	log.Info("starting mailmesh api", "env", cfg.AppEnv, "addr", cfg.HTTPAddr, "version", cfg.Version)

	ctx := context.Background()
	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Error("database connection failed", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	ups, err := database.LoadUpMigrationsFromFS(database.MigrationsFS)
	if err != nil {
		log.Error("load migrations", "err", err)
		os.Exit(1)
	}
	if err := database.ApplyMigrations(ctx, pool, ups); err != nil {
		log.Error("apply migrations", "err", err)
		os.Exit(1)
	}
	log.Info("migrations applied", "count", len(ups))

	var cipher *crypto.TokenCipher
	if cfg.TokenEncryptionKeyBase64 != "" {
		key, err := crypto.ParseKeyBase64(cfg.TokenEncryptionKeyBase64)
		if err != nil {
			log.Error("token encryption key", "err", err)
			os.Exit(1)
		}
		cipher, err = crypto.NewTokenCipher(key)
		if err != nil {
			log.Error("token cipher", "err", err)
			os.Exit(1)
		}
	} else if cfg.AppEnv == "production" {
		log.Error("TOKEN_ENCRYPTION_KEY required in production")
		os.Exit(1)
	} else {
		log.Warn("TOKEN_ENCRYPTION_KEY not set; account connect will be unavailable")
	}

	oauthCfg := &oauth.Config{
		GoogleClientID:        cfg.GoogleClientID,
		GoogleClientSecret:    cfg.GoogleClientSecret,
		GoogleRedirectURL:     cfg.GoogleRedirectURL,
		MicrosoftClientID:     cfg.MicrosoftClientID,
		MicrosoftClientSecret: cfg.MicrosoftClientSecret,
		MicrosoftRedirectURL:  cfg.MicrosoftRedirectURL,
		MicrosoftTenant:       cfg.MicrosoftTenant,
	}

	repo := repository.New(pool)
	h := &api.Handler{
		Repo:         repo,
		Version:      cfg.Version,
		Started:      time.Now().UTC(),
		OAuth:        oauthCfg,
		Cipher:       cipher,
		Gmail:        &providers.GmailClient{},
		Outlook:      &providers.OutlookClient{},
		PublicAppURL: cfg.PublicAppURL,
		Ready: func(r *http.Request) error {
			c, cancel := context.WithTimeout(r.Context(), 2*time.Second)
			defer cancel()
			return database.Ready(c, pool)
		},
	}

	handler := api.NewRouter(cfg, repo, h, log)
	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       cfg.RequestTimeout,
		WriteTimeout:      cfg.RequestTimeout,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Info("listening", "addr", cfg.HTTPAddr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("server error", "err", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	log.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("shutdown error", "err", err)
		os.Exit(1)
	}
	log.Info("stopped")
}
