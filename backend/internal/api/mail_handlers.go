package api

import (
	"net/http"

	"github.com/google/uuid"

	"github.com/syedfurqan01/MailMesh/backend/internal/middleware"
	"github.com/syedfurqan01/MailMesh/backend/internal/providers"
	"github.com/syedfurqan01/MailMesh/backend/internal/repository"
)

func (h *Handler) Inbox(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "not authenticated")
		return
	}
	accountID, err := uuid.Parse(r.URL.Query().Get("account_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "validation_error", "account_id is required")
		return
	}
	acc, err := h.Repo.GetAccountForUser(r.Context(), accountID, userID)
	if err != nil {
		if err == repository.ErrNotFound {
			writeError(w, http.StatusNotFound, "not_found", "account not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal", "account lookup failed")
		return
	}
	if acc.Status != "connected" {
		writeError(w, http.StatusConflict, "account_not_connected", "account is not connected")
		return
	}
	token, err := h.EnsureAccessToken(r, acc)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "token_refresh_failed", "provider token refresh failed; reconnect the account")
		return
	}
	page := r.URL.Query().Get("page_token")
	var result *providers.ListResult
	switch acc.Provider {
	case "gmail":
		result, err = h.Gmail.ListInbox(r.Context(), token, page, 25)
	case "outlook":
		result, err = h.Outlook.ListInbox(r.Context(), token, page, 25)
	default:
		writeError(w, http.StatusBadRequest, "unsupported_provider", "provider not supported for mail fetch")
		return
	}
	if err != nil {
		writeError(w, http.StatusBadGateway, "provider_error", "failed to fetch inbox from provider")
		return
	}
	for i := range result.Messages {
		result.Messages[i].AccountID = accountID.String()
		result.Messages[i].Provider = acc.Provider
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *Handler) Message(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "not authenticated")
		return
	}
	msgID := r.PathValue("id")
	accountID, err := uuid.Parse(r.URL.Query().Get("account_id"))
	if err != nil || msgID == "" {
		writeError(w, http.StatusBadRequest, "validation_error", "account_id and message id are required")
		return
	}
	acc, err := h.Repo.GetAccountForUser(r.Context(), accountID, userID)
	if err != nil {
		if err == repository.ErrNotFound {
			writeError(w, http.StatusNotFound, "not_found", "account not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal", "account lookup failed")
		return
	}
	token, err := h.EnsureAccessToken(r, acc)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "token_refresh_failed", "provider token refresh failed")
		return
	}
	var detail *providers.MessageDetail
	switch acc.Provider {
	case "gmail":
		detail, err = h.Gmail.GetMessage(r.Context(), token, msgID)
	case "outlook":
		detail, err = h.Outlook.GetMessage(r.Context(), token, msgID)
	default:
		writeError(w, http.StatusBadRequest, "unsupported_provider", "provider not supported")
		return
	}
	if err != nil {
		writeError(w, http.StatusBadGateway, "provider_error", "failed to fetch message")
		return
	}
	detail.AccountID = accountID.String()
	detail.Provider = acc.Provider
	writeJSON(w, http.StatusOK, map[string]any{"message": detail})
}
