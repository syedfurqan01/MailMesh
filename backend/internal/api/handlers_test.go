package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/syedfurqan01/MailMesh/backend/internal/models"
)

func TestHealth(t *testing.T) {
	h := &Handler{Version: "test", Started: time.Now().UTC()}
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rr := httptest.NewRecorder()
	h.Health(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status=%d", rr.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["status"] != "ok" {
		t.Fatalf("body=%v", body)
	}
	if ct := rr.Header().Get("Content-Type"); ct == "" {
		t.Fatal("expected content-type")
	}
}

func TestReadyNotReady(t *testing.T) {
	h := &Handler{
		Ready: func(r *http.Request) error {
			return errTest
		},
	}
	req := httptest.NewRequest(http.MethodGet, "/ready", nil)
	rr := httptest.NewRecorder()
	h.CheckReady(rr, req)
	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("status=%d body=%s", rr.Code, rr.Body.String())
	}
	var body map[string]any
	_ = json.Unmarshal(rr.Body.Bytes(), &body)
	if _, ok := body["error"]; !ok {
		t.Fatalf("expected error envelope: %v", body)
	}
}

func TestReadyOK(t *testing.T) {
	h := &Handler{
		Ready: func(r *http.Request) error { return nil },
	}
	req := httptest.NewRequest(http.MethodGet, "/ready", nil)
	rr := httptest.NewRecorder()
	h.CheckReady(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status=%d", rr.Code)
	}
}

func TestVersion(t *testing.T) {
	h := &Handler{Version: "0.2.0-phase2"}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/version", nil)
	rr := httptest.NewRecorder()
	h.GetVersion(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status=%d", rr.Code)
	}
	var body map[string]any
	_ = json.Unmarshal(rr.Body.Bytes(), &body)
	if body["version"] != "0.2.0-phase2" {
		t.Fatalf("body=%v", body)
	}
}

func TestValidatePreferencesTheme(t *testing.T) {
	bad := "neon"
	err := validatePreferences(models.UpdatePreferencesInput{Theme: &bad})
	if err == nil {
		t.Fatal("expected invalid theme error")
	}
	good := "dark"
	if err := validatePreferences(models.UpdatePreferencesInput{Theme: &good}); err != nil {
		t.Fatalf("unexpected: %v", err)
	}
}

func TestMeUnauthorizedWithoutContext(t *testing.T) {
	h := &Handler{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
	rr := httptest.NewRecorder()
	h.Me(rr, req)
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d", rr.Code)
	}
}

var errTest = errString("db down")

type errString string

func (e errString) Error() string { return string(e) }
