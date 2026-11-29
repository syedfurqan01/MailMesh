package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/syedfurqan01/MailMesh/backend/internal/crypto"
	"github.com/syedfurqan01/MailMesh/backend/internal/middleware"
	"github.com/syedfurqan01/MailMesh/backend/internal/models"
	"github.com/syedfurqan01/MailMesh/backend/internal/oauth"
	"github.com/syedfurqan01/MailMesh/backend/internal/providers"
	"github.com/syedfurqan01/MailMesh/backend/internal/repository"
)

type Handler struct {
	Repo         *repository.Repository
	Version      string
	Ready        func(r *http.Request) error
	Started      time.Time
	OAuth        *oauth.Config
	Cipher       *crypto.TokenCipher
	Gmail        *providers.GmailClient
	Outlook      *providers.OutlookClient
	PublicAppURL string
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":  "ok",
		"service": "mailmesh-api",
		"time":    time.Now().UTC().Format(time.RFC3339),
	})
}

func (h *Handler) CheckReady(w http.ResponseWriter, r *http.Request) {
	if h.Ready != nil {
		if err := h.Ready(r); err != nil {
			writeError(w, http.StatusServiceUnavailable, "not_ready", "database unavailable")
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ready",
	})
}

func (h *Handler) GetVersion(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"version": h.Version,
		"phase":   "2",
		"name":    "mailmesh-api",
	})
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "not authenticated")
		return
	}
	user, err := h.Repo.GetUserByID(r.Context(), userID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "user not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal", "failed to load user")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user": user})
}

func (h *Handler) Accounts(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "not authenticated")
		return
	}
	accounts, err := h.Repo.ListAccounts(r.Context(), userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "failed to list accounts")
		return
	}
	if accounts == nil {
		accounts = []models.EmailAccount{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"accounts": accounts,
		"note":     "No provider OAuth or sync is implemented in Phase 2. Connected accounts will appear here in a later phase.",
	})
}

func (h *Handler) GetPreferences(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "not authenticated")
		return
	}
	prefs, err := h.Repo.GetPreferences(r.Context(), userID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "preferences not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal", "failed to load preferences")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"preferences": prefs})
}

func (h *Handler) PutPreferences(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "not authenticated")
		return
	}
	var in models.UpdatePreferencesInput
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "request body must be valid JSON")
		return
	}
	if err := validatePreferences(in); err != nil {
		writeError(w, http.StatusBadRequest, "validation_error", err.Error())
		return
	}
	prefs, err := h.Repo.UpdatePreferences(r.Context(), userID, in)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "preferences not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal", "failed to update preferences")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"preferences": prefs})
}

func validatePreferences(in models.UpdatePreferencesInput) error {
	if in.Theme != nil {
		t := strings.ToLower(strings.TrimSpace(*in.Theme))
		if t != "dark" && t != "light" && t != "system" {
			return errors.New("theme must be one of: dark, light, system")
		}
		*in.Theme = t
	}
	if in.Language != nil {
		l := strings.TrimSpace(*in.Language)
		if len(l) < 2 || len(l) > 16 {
			return errors.New("language must be 2-16 characters")
		}
		*in.Language = l
	}
	if in.Timezone != nil {
		tz := strings.TrimSpace(*in.Timezone)
		if tz == "" || len(tz) > 64 {
			return errors.New("timezone must be a non-empty string up to 64 characters")
		}
		*in.Timezone = tz
	}
	return nil
}
