package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	AppEnv          string
	HTTPAddr        string
	DatabaseURL     string
	CORSOrigins     []string
	RequestTimeout  time.Duration
	ShutdownTimeout time.Duration
	MaxBodyBytes    int64
	DevAPIToken     string
	LogLevel        string
	Version         string

	// TokenEncryptionKeyBase64 must decode to 32 bytes for AES-GCM.
	TokenEncryptionKeyBase64 string

	GoogleClientID        string
	GoogleClientSecret    string
	GoogleRedirectURL     string
	MicrosoftClientID     string
	MicrosoftClientSecret string
	MicrosoftRedirectURL  string
	MicrosoftTenant       string

	// PublicAppURL is used when building client redirects after OAuth.
	PublicAppURL string
}

func Load() (*Config, error) {
	cfg := &Config{
		AppEnv:                   getEnv("APP_ENV", "development"),
		HTTPAddr:                 getEnv("HTTP_ADDR", ":8080"),
		DatabaseURL:              os.Getenv("DATABASE_URL"),
		RequestTimeout:           getDuration("REQUEST_TIMEOUT", 30*time.Second),
		ShutdownTimeout:          getDuration("SHUTDOWN_TIMEOUT", 10*time.Second),
		MaxBodyBytes:             getInt64("MAX_BODY_BYTES", 1<<20),
		DevAPIToken:              os.Getenv("DEV_API_TOKEN"),
		LogLevel:                 getEnv("LOG_LEVEL", "info"),
		Version:                  getEnv("APP_VERSION", "0.3.0-phase3"),
		TokenEncryptionKeyBase64: os.Getenv("TOKEN_ENCRYPTION_KEY"),
		GoogleClientID:           os.Getenv("GOOGLE_CLIENT_ID"),
		GoogleClientSecret:       os.Getenv("GOOGLE_CLIENT_SECRET"),
		GoogleRedirectURL:        os.Getenv("GOOGLE_REDIRECT_URL"),
		MicrosoftClientID:        os.Getenv("MICROSOFT_CLIENT_ID"),
		MicrosoftClientSecret:    os.Getenv("MICROSOFT_CLIENT_SECRET"),
		MicrosoftRedirectURL:     os.Getenv("MICROSOFT_REDIRECT_URL"),
		MicrosoftTenant:          getEnv("MICROSOFT_TENANT", "common"),
		PublicAppURL:             getEnv("PUBLIC_APP_URL", "http://localhost:3000"),
	}

	origins := getEnv("CORS_ORIGINS", "http://localhost:*,http://127.0.0.1:*")
	for _, o := range strings.Split(origins, ",") {
		o = strings.TrimSpace(o)
		if o != "" {
			cfg.CORSOrigins = append(cfg.CORSOrigins, o)
		}
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (c *Config) Validate() error {
	if c.DatabaseURL == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}
	if c.HTTPAddr == "" {
		return fmt.Errorf("HTTP_ADDR is required")
	}
	if c.MaxBodyBytes < 1024 {
		return fmt.Errorf("MAX_BODY_BYTES must be at least 1024")
	}
	if c.AppEnv == "production" && c.DevAPIToken != "" {
		return fmt.Errorf("DEV_API_TOKEN must not be set when APP_ENV=production")
	}
	if c.AppEnv == "production" && c.TokenEncryptionKeyBase64 == "" {
		return fmt.Errorf("TOKEN_ENCRYPTION_KEY is required in production")
	}
	return nil
}

func (c *Config) IsDevelopment() bool {
	return c.AppEnv == "development" || c.AppEnv == "test"
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getDuration(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return fallback
}

func getInt64(key string, fallback int64) int64 {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			return n
		}
	}
	return fallback
}
