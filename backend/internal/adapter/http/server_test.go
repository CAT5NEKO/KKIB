package httpadapter

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"kkib/backend/internal/config"
)

func newTestServer() http.Handler {
	cfg := config.Config{
		Addr:         "127.0.0.1:0",
		AppEnv:       "test",
		PublicOrigin: "http://127.0.0.1:5173",
	}
	return New(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, nil, nil).Handler()
}

func TestHealth(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()
	newTestServer().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if body["status"] != "ok" {
		t.Fatalf("status = %q, want ok", body["status"])
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("Cache-Control = %q", rec.Header().Get("Cache-Control"))
	}
}

func TestHealthRejectsPost(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/health", strings.NewReader("{}"))
	rec := httptest.NewRecorder()
	newTestServer().ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", rec.Code)
	}
}

func TestDecodeStrictJSONRejectsUnknownField(t *testing.T) {
	type payload struct {
		Title string `json:"title"`
	}
	var target payload
	err := DecodeStrictJSON(strings.NewReader(`{"title":"食費","extra":"x"}`), &target)
	if err == nil {
		t.Fatal("DecodeStrictJSON() error = nil, want error")
	}
}
